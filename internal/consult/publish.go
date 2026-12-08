package consult

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

// parlePrefix starts the name of every folder that parle writes answers into.
const parlePrefix = "parle."

// folderHint tells a caller how to make a folder that parle writes into.
const folderHint = "create a new private parle.* folder below a temp folder with mktemp -d /tmp/parle.XXXXXXXXXX (without -t)"

// parleFolderNameProblem explains why a destination name is refused.
func parleFolderNameProblem(name string) string {
	if !strings.HasPrefix(name, parlePrefix) {
		return "is not named parle.*"
	}
	if strings.Contains(name, ".XXXXXX") {
		return "contains an unexpanded mktemp template"
	}
	return ""
}

// Hook events: a folder was inspected and is about to be opened, or the
// parle folder is open and the answer file is about to be created.
const (
	hookOpen   = "open"
	hookCreate = "create"
)

// tempRoot is one folder that parle folders may sit below, by the path it was
// given and the path it resolves to.
type tempRoot struct {
	given, resolved string
	// home marks a root that is the home folder or a parent of it, which
	// parle refuses.
	home bool
}

// roots lists the temp roots: os.TempDir() and /tmp, unless a test replaces
// them. A root that does not resolve is left out.
func (cfg Config) roots() []tempRoot {
	given := cfg.tempRoots
	if given == nil {
		given = []string{os.TempDir(), "/tmp"}
	}
	home := cfg.home
	if home == "" {
		home, _ = os.UserHomeDir()
	}
	if home != "" {
		if r, err := filepath.EvalSymlinks(home); err == nil {
			home = r
		}
		home = filepath.Clean(home)
	}
	var out []tempRoot
	for _, g := range given {
		if !filepath.IsAbs(g) {
			continue
		}
		g = filepath.Clean(g)
		r, err := filepath.EvalSymlinks(g)
		if err != nil {
			continue
		}
		out = append(out, tempRoot{given: g, resolved: r, home: home != "" && below(r, home)})
	}
	return out
}

// belowRel reports whether p is root or a path inside it, and returns p
// relative to root.
func belowRel(root, p string) (string, bool) {
	rel, err := filepath.Rel(root, p)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	return rel, true
}

// below reports whether p is root or a path inside it.
func below(root, p string) bool {
	_, ok := belowRel(root, p)
	return ok
}

// locate finds the temp root that dir sits at or below, by either of the
// root's paths, and returns dir relative to it.
func (cfg Config) locate(dir string) (tempRoot, string, error) {
	roots := cfg.roots()
	for _, r := range roots {
		if r.home {
			continue
		}
		for _, form := range []string{r.given, r.resolved} {
			if rel, ok := belowRel(form, dir); ok {
				return r, rel, nil
			}
		}
	}
	for _, r := range roots {
		if r.home && (below(r.given, dir) || below(r.resolved, dir)) {
			return tempRoot{}, "", fmt.Errorf("%s is below temp root %s, which is the home folder or a parent of it; set TMPDIR to a temp folder, or %s", dir, r.given, folderHint)
		}
	}
	names := make([]string, 0, len(roots))
	for _, r := range roots {
		if !r.home {
			names = append(names, r.given)
		}
	}
	return tempRoot{}, "", fmt.Errorf("%s is not below a temp folder (%s); %s", dir, strings.Join(names, ", "), folderHint)
}

// walked is a folder that parle opened by walking down from a temp root.
type walked struct {
	root  *os.Root
	info  fs.FileInfo
	name  string
	depth int
}

// walk opens dir by walking down from its temp root through folder handles.
// It inspects each folder through its parent's handle, refuses a symlink,
// opens the folder through the same handle, and refuses it when the opened
// folder is not the one it inspected. So the handle it returns is a folder
// that parle inspected, whatever happens to the path meanwhile.
func (cfg Config) walk(dir string) (walked, error) {
	r, rel, err := cfg.locate(dir)
	if err != nil {
		return walked{}, err
	}
	cur, err := os.OpenRoot(r.resolved)
	if err != nil {
		return walked{}, fmt.Errorf("open temp folder %s: %w", r.resolved, err)
	}
	info, err := cur.Stat(".")
	if err != nil {
		cur.Close()
		return walked{}, fmt.Errorf("inspect temp folder %s: %w", r.resolved, err)
	}
	w := walked{root: cur, info: info, name: filepath.Base(r.resolved)}
	if rel == "." {
		return w, nil
	}
	shown := r.resolved
	for c := range strings.SplitSeq(rel, string(filepath.Separator)) {
		shown = filepath.Join(shown, c)
		inspected, err := w.root.Lstat(c)
		if err != nil {
			w.root.Close()
			return walked{}, fmt.Errorf("inspect %s: %w; %s", shown, err, folderHint)
		}
		if inspected.Mode()&fs.ModeSymlink != 0 {
			w.root.Close()
			return walked{}, fmt.Errorf("%s is a symlink, and parle follows no symlink below a temp folder; %s", shown, folderHint)
		}
		if !inspected.IsDir() {
			w.root.Close()
			return walked{}, fmt.Errorf("%s is not a folder; %s", shown, folderHint)
		}
		cfg.hookAt(hookOpen, shown)
		next, err := w.root.OpenRoot(c)
		w.root.Close()
		if err != nil {
			return walked{}, fmt.Errorf("open %s: %w", shown, err)
		}
		opened, err := next.Stat(".")
		if err != nil || !os.SameFile(inspected, opened) {
			next.Close()
			return walked{}, fmt.Errorf("%s changed while parle opened it; retry with a folder that nothing else changes", shown)
		}
		w = walked{root: next, info: opened, name: c, depth: w.depth + 1}
	}
	return w, nil
}

// openParleFolder opens dir as a parle folder: below a temp root, named
// parle.*, owned by the running user, with no group or other permissions.
// Owner and mode are checked on the opened folder.
func (cfg Config) openParleFolder(dir string) (*os.Root, error) {
	w, err := cfg.walk(dir)
	if err != nil {
		return nil, err
	}
	refuse := func(why string) (*os.Root, error) {
		w.root.Close()
		return nil, fmt.Errorf("%s %s; %s", dir, why, folderHint)
	}
	if w.depth == 0 {
		return refuse("is a temp folder itself, not a folder below one")
	}
	if why := parleFolderNameProblem(w.name); why != "" {
		return refuse(why)
	}
	if owner, ok := cfg.ownerOf(w.info); !ok || owner != cfg.userID() {
		return refuse("is not owned by the user running parle")
	}
	if w.info.Mode().Perm()&0o077 != 0 {
		return refuse(fmt.Sprintf("has mode %04o, which lets other users in", w.info.Mode().Perm()))
	}
	return w.root, nil
}

// checkNewAnswer refuses path unless its folder is a parle folder and the
// file does not exist yet.
func (cfg Config) checkNewAnswer(path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("resolve answer path %s: %w", path, err)
	}
	root, err := cfg.openParleFolder(filepath.Dir(abs))
	if err != nil {
		return err
	}
	defer root.Close()
	_, err = root.Lstat(filepath.Base(abs))
	if err == nil {
		return fmt.Errorf("%s already exists; pass a new file name for each answer, so an old answer is never read as new", abs)
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("inspect %s: %w", abs, err)
	}
	return nil
}

// publish writes data to path as a new file in a parle folder. It creates
// the file through the opened folder's handle, exclusively, so it never
// writes over a file or through a symlink, and removes a partly written file.
func (cfg Config) publish(path string, data []byte) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("resolve answer path %s: %w", path, err)
	}
	root, err := cfg.openParleFolder(filepath.Dir(abs))
	if err != nil {
		return err
	}
	defer root.Close()
	base := filepath.Base(abs)
	cfg.hookAt(hookCreate, abs)
	f, err := root.OpenFile(base, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("%s appeared during the ask, and parle never writes over a file", abs)
	}
	if err != nil {
		return fmt.Errorf("create %s: %w", abs, err)
	}
	werr := cfg.writeTo(f, data)
	if cerr := f.Close(); werr == nil {
		werr = cerr
	}
	if werr == nil {
		return nil
	}
	if rerr := root.Remove(base); rerr != nil {
		return fmt.Errorf("write %s: %v; removing the partial file also failed: %v; delete %s without reading it", abs, werr, rerr, abs)
	}
	return fmt.Errorf("write %s: %w", abs, werr)
}

// publishStaged publishes a compare side's staged answer to path and removes
// the staged file. When publication fails, the staged file stays, and the
// error names it.
func (cfg Config) publishStaged(staged, path string) error {
	data, err := os.ReadFile(staged)
	if err != nil {
		return fmt.Errorf("read the answer: %w", err)
	}
	if err := cfg.publish(path, data); err != nil {
		return fmt.Errorf("%w; the answer is kept in %s; read it there, then delete it", err, staged)
	}
	_ = os.Remove(staged)
	return nil
}

// prepareOutDir makes outDir ready for compare: an existing empty parle
// folder, or a new parle.* folder that parle creates with mode 0700 in a
// folder at or below a temp root. It returns outDir as an absolute path.
func (cfg Config) prepareOutDir(outDir string) (string, error) {
	abs, err := filepath.Abs(outDir)
	if err != nil {
		return "", fmt.Errorf("resolve output folder %s: %w", outDir, err)
	}
	name := filepath.Base(abs)
	if why := parleFolderNameProblem(name); why != "" {
		return "", fmt.Errorf("%s %s; %s", abs, why, folderHint)
	}
	parent, err := cfg.walk(filepath.Dir(abs))
	if err != nil {
		return "", err
	}
	_, err = parent.root.Lstat(name)
	if errors.Is(err, fs.ErrNotExist) {
		err = parent.root.Mkdir(name, 0o700)
		if err != nil {
			err = fmt.Errorf("create output folder %s: %w", abs, err)
		}
	} else if err != nil {
		err = fmt.Errorf("inspect %s: %w", abs, err)
	}
	parent.root.Close()
	if err != nil {
		return "", err
	}
	root, err := cfg.openParleFolder(abs)
	if err != nil {
		return "", err
	}
	defer root.Close()
	d, err := root.Open(".")
	if err != nil {
		return "", fmt.Errorf("read output folder %s: %w", abs, err)
	}
	names, _ := d.Readdirnames(1)
	d.Close()
	if len(names) > 0 {
		return "", fmt.Errorf("%s is not empty; pass an empty or new OUTDIR so runs do not mix", abs)
	}
	return abs, nil
}

func (cfg Config) hookAt(event, name string) {
	if cfg.hook != nil {
		cfg.hook(event, name)
	}
}

func (cfg Config) userID() int {
	if cfg.uid != nil {
		return cfg.uid()
	}
	return os.Getuid()
}

func (cfg Config) ownerOf(info fs.FileInfo) (int, bool) {
	if cfg.owner != nil {
		return cfg.owner(info)
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, false
	}
	return int(st.Uid), true
}

func (cfg Config) writeTo(f *os.File, data []byte) error {
	if cfg.write != nil {
		return cfg.write(f, data)
	}
	_, err := f.Write(data)
	return err
}
