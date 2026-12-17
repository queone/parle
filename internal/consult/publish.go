package consult

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

// parlePrefix starts the name of every folder that parle writes answers into.
const parlePrefix = "parle."

// folderHint tells a caller how to make a folder that parle writes into.
const folderHint = "create a private folder with parle folder"

// NewFolder makes an independent request folder without opening caller state.
func NewFolder() (string, error) {
	return os.MkdirTemp("/tmp", parlePrefix)
}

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

// roots lists the temp roots: the system temp folder and /tmp, unless a test
// replaces them. A root that does not resolve is left out.
func (cfg Config) roots() []tempRoot {
	given := cfg.TempRoots
	if given == nil {
		given = []string{cfg.tempDir(), "/tmp"}
	}
	home := cfg.homeDir()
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
	if cfg.reservedOutput(dir) {
		return refuse("overlaps session state")
	}
	if w.depth == 0 || cfg.isTempRoot(dir) {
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
func (cfg Config) checkNewAnswer(path string) (folderClaim, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return folderClaim{}, fmt.Errorf("resolve answer path %s: %w", path, err)
	}
	root, err := cfg.openParleFolder(filepath.Dir(abs))
	if err != nil {
		return folderClaim{}, err
	}
	defer root.Close()
	_, err = root.Lstat(filepath.Base(abs))
	if err == nil {
		return folderClaim{}, fmt.Errorf("%s already exists; pass a new file name for each answer, so an old answer is never read as new", abs)
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return folderClaim{}, fmt.Errorf("inspect %s: %w", abs, err)
	}
	id, err := cfg.rootIdentity(root)
	if err != nil {
		return folderClaim{}, err
	}
	return folderClaim{filepath.Dir(abs), id}, nil
}

// publish writes data to path as a new file in a parle folder. It creates
// the file through the opened folder's handle, exclusively, so it never
// writes over a file or through a symlink, and removes a partly written file.
func (cfg Config) publish(path string, data []byte, expected folderID) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("resolve answer path %s: %w", path, err)
	}
	root, err := cfg.openParleFolder(filepath.Dir(abs))
	if err != nil {
		return err
	}
	defer root.Close()
	id, err := cfg.rootIdentity(root)
	if err != nil {
		return err
	}
	if !id.sameFolder(expected) {
		return errors.New("answer folder changed since registration; use a fresh output folder")
	}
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

// compareKept ends the error of a compare side whose answer did not reach
// OUTDIR. The staged file stays until parle end or a sweep clears it.
func compareKept(staged string) string {
	return fmt.Sprintf("the answer is kept in %s; read it there before parle end, which clears it; parle sweep clears old ones", staged)
}

// publishStaged publishes a compare side's staged answer to path and removes
// the staged file. When publication fails, the staged file stays, and the
// error names it.
func (cfg Config) publishStaged(staged, path string, expected folderID) error {
	data, err := os.ReadFile(staged)
	if err != nil {
		return fmt.Errorf("read the answer: %w", err)
	}
	if err := cfg.publish(path, data, expected); err != nil {
		return fmt.Errorf("%w; %s", err, compareKept(staged))
	}
	_ = os.Remove(staged)
	return nil
}

// prepareOutDir makes outDir ready for compare: an existing empty parle
// folder, or a new parle.* folder that parle creates with mode 0700 in a
// folder at or below a temp root. It returns outDir as an absolute path.
func (cfg Config) prepareOutDir(outDir string) (string, *os.File, error) {
	abs, err := filepath.Abs(outDir)
	if err != nil {
		return "", nil, fmt.Errorf("resolve output folder %s: %w", outDir, err)
	}
	if cfg.reservedOutput(abs) || cfg.isTempRoot(abs) {
		return "", nil, fmt.Errorf("%s overlaps a temp root or session state; %s", abs, folderHint)
	}
	name := filepath.Base(abs)
	if why := parleFolderNameProblem(name); why != "" {
		return "", nil, fmt.Errorf("%s %s; %s", abs, why, folderHint)
	}
	parent, err := cfg.walk(filepath.Dir(abs))
	if err != nil {
		return "", nil, err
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
		return "", nil, err
	}
	root, err := cfg.openParleFolder(abs)
	if err != nil {
		return "", nil, err
	}
	defer root.Close()
	d, err := root.Open(".")
	if err != nil {
		return "", nil, fmt.Errorf("read output folder %s: %w", abs, err)
	}
	// An exclusive lease keeps a second comparison, and cleanup, out of OUTDIR.
	if err := unix.Flock(int(d.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		d.Close()
		return "", nil, fmt.Errorf("%s is in use by another parle call (%v); pass a new OUTDIR", abs, err)
	}
	names, err := d.Readdirnames(1)
	if err != nil && !errors.Is(err, io.EOF) {
		d.Close()
		return "", nil, fmt.Errorf("inspect %s: %w", abs, err)
	}
	if len(names) > 0 {
		d.Close()
		return "", nil, fmt.Errorf("%s is not empty; pass an empty or new OUTDIR so runs do not mix", abs)
	}
	return abs, d, nil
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

// fileKey names a file by device and inode, across path spellings. A claim
// protects every folder with its key, even one whose birth time differs.
type fileKey struct {
	Device uint64
	Inode  uint64
}

// folderID identifies an opened directory across path spellings. Birth tells
// a folder from a later one that reuses its inode.
type folderID struct {
	Device uint64
	Inode  uint64
	// Birth is the birth time in nanoseconds since the epoch; 0 means the
	// filesystem reported none.
	Birth int64
}

func (id folderID) key() fileKey { return fileKey{id.Device, id.Inode} }

// sameFolder reports whether id and want name one folder for publication: the
// same device and inode, and the same birth time when both have one.
func (id folderID) sameFolder(want folderID) bool {
	if id.key() != want.key() {
		return false
	}
	return id.Birth == 0 || want.Birth == 0 || id.Birth == want.Birth
}

// recordedFolder explains why cleanup may not treat id as the folder recorded
// as want, or returns "" when it may.
func (id folderID) recordedFolder(want folderID) string {
	if id.key() != want.key() {
		return "recorded folder was replaced"
	}
	if id.Birth == 0 || want.Birth == 0 {
		return "the filesystem reports no birth time, so parle cannot tell the recorded folder from a replacement"
	}
	if id.Birth != want.Birth {
		return "recorded folder was replaced"
	}
	return ""
}

type folderClaim struct {
	Path string
	ID   folderID
}

// identity gives a file's device and inode, without a birth time.
func identity(info fs.FileInfo) folderID {
	st := info.Sys().(*syscall.Stat_t)
	return folderID{Device: uint64(st.Dev), Inode: uint64(st.Ino)}
}

// fileIdentity identifies an open folder, birth time included.
func (cfg Config) fileIdentity(f *os.File) (folderID, error) {
	info, err := f.Stat()
	if err != nil {
		return folderID{}, err
	}
	id := identity(info)
	if cfg.birth != nil {
		id.Birth = cfg.birth(f)
	} else {
		id.Birth = birthTime(f)
	}
	return id, nil
}

// rootIdentity identifies the folder that root has open.
func (cfg Config) rootIdentity(root *os.Root) (folderID, error) {
	f, err := root.Open(".")
	if err != nil {
		return folderID{}, err
	}
	defer f.Close()
	return cfg.fileIdentity(f)
}

func (cfg Config) isTempRoot(path string) bool {
	for _, r := range cfg.roots() {
		if contains(path, r.resolved) {
			return true
		}
	}
	return false
}

// reservedOutput protects the state root and the subtrees used by retirement.
// A state root may itself be a private temp root with ordinary outputs beside sessions.
func (cfg Config) reservedOutput(path string) bool {
	if contains(path, cfg.StateRoot) {
		return true
	}
	for dir := physical(path); ; dir = filepath.Dir(dir) {
		if isCallerKey(strings.ToLower(filepath.Base(dir))) && sameDirectory(filepath.Dir(dir), cfg.StateRoot) {
			return true
		}
		if filepath.Dir(dir) == dir {
			return false
		}
	}
}

func sameDirectory(a, b string) bool {
	ai, err := os.Stat(a)
	if err != nil {
		return false
	}
	bi, err := os.Stat(b)
	return err == nil && os.SameFile(ai, bi)
}

// incompleteError reports a cleanup that stopped after deletion began. It
// wraps no cause, so no caller mistakes it for a folder that was already gone.
type incompleteError struct{ msg string }

func (e incompleteError) Error() string { return e.msg }

func incomplete(format string, args ...any) error {
	return incompleteError{fmt.Sprintf(format, args...)}
}

// cleanFolder checks all entries before the first unlink, and each entry
// again just before its unlink. The final rmdir operates through the
// inspected parent and can only remove an empty directory.
func (cfg Config) cleanFolder(path string, expected *folderID, claims map[fileKey]bool, cutoff *time.Time) error {
	root, err := cfg.openParleFolder(path)
	if err != nil {
		return err
	}
	defer root.Close()
	dir, err := root.Open(".")
	if err != nil {
		return err
	}
	defer dir.Close()
	info, err := dir.Stat()
	if err != nil {
		return err
	}
	id, err := cfg.fileIdentity(dir)
	if err != nil {
		return err
	}
	if expected != nil {
		if why := id.recordedFolder(*expected); why != "" {
			return errors.New(why)
		}
	}
	if claims[id.key()] {
		return errors.New("another caller still claims this folder")
	}
	err = unix.Flock(int(dir.Fd()), unix.LOCK_EX|unix.LOCK_NB)
	if err != nil {
		return fmt.Errorf("folder is in use: %w", err)
	}
	if cutoff != nil && !info.ModTime().Before(*cutoff) {
		return nil
	}
	entries, err := dir.ReadDir(-1)
	if err != nil {
		return err
	}
	// Each file stays open until its unlink, so its inode cannot be reused
	// by a replacement before the recheck.
	files := make([]fs.FileInfo, len(entries))
	held := make([]*os.File, 0, len(entries))
	defer func() {
		for _, f := range held {
			f.Close()
		}
	}()
	for i, entry := range entries {
		file, err := root.Lstat(entry.Name())
		if err != nil {
			return err
		}
		if !file.Mode().IsRegular() {
			return fmt.Errorf("%s is not a regular file", entry.Name())
		}
		if cutoff != nil && !file.ModTime().Before(*cutoff) {
			return nil
		}
		f, err := root.OpenFile(entry.Name(), os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
		if err != nil {
			return fmt.Errorf("open %s: %w", entry.Name(), err)
		}
		held = append(held, f)
		opened, err := f.Stat()
		if err != nil {
			return err
		}
		if !opened.Mode().IsRegular() || !os.SameFile(file, opened) {
			return fmt.Errorf("%s changed during cleanup", entry.Name())
		}
		files[i] = opened
	}
	parent, err := cfg.walk(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer parent.root.Close()
	parentDir, err := parent.root.Open(".")
	if err != nil {
		return err
	}
	defer parentDir.Close()
	base := filepath.Base(path)
	checkName := func() error {
		named, err := parent.root.Lstat(base)
		if err != nil {
			return err
		}
		if !os.SameFile(info, named) {
			return errors.New("folder changed during cleanup")
		}
		return nil
	}
	if err := checkName(); err != nil {
		return err
	}
	for i, entry := range entries {
		cfg.hookAt("before-unlink", filepath.Join(path, entry.Name()))
		now, err := root.Lstat(entry.Name())
		if err != nil {
			return incomplete("incomplete cleanup at %s: %v", entry.Name(), err)
		}
		if !now.Mode().IsRegular() || !os.SameFile(files[i], now) {
			return incomplete("incomplete cleanup: %s changed during cleanup", entry.Name())
		}
		if err := unix.Unlinkat(int(dir.Fd()), entry.Name(), 0); err != nil {
			return incomplete("incomplete cleanup at %s: %v", entry.Name(), err)
		}
		cfg.hookAt("unlinked", filepath.Join(path, entry.Name()))
	}
	cfg.hookAt("before-rmdir", path)
	if err := checkName(); err != nil {
		return incomplete("incomplete cleanup: %v", err)
	}
	if err := unix.Unlinkat(int(parentDir.Fd()), base, unix.AT_REMOVEDIR); err != nil {
		return incomplete("incomplete cleanup: %v", err)
	}
	cfg.folderLine("removed", path)
	return nil
}

// ownTempName reports whether name is one that privateTemp gives a capture
// or diff folder: its prefix, then digits only.
func ownTempName(name string) bool {
	for _, prefix := range []string{capturePrefix, diffPrefix} {
		digits, ok := strings.CutPrefix(name, prefix)
		if ok && digits != "" && strings.Trim(digits, "0123456789") == "" {
			return true
		}
	}
	return false
}

// deviceOf gives the device that holds a file.
func (cfg Config) deviceOf(info fs.FileInfo) uint64 {
	if cfg.device != nil {
		return cfg.device(info)
	}
	return identity(info).Device
}

// oldTemp is an old capture or diff folder that sweep holds open and locked.
type oldTemp struct {
	path   string
	parent walked
	root   *os.Root
	dir    *os.File
	info   fs.FileInfo
	device uint64
}

func (o *oldTemp) close() {
	if o.dir != nil {
		o.dir.Close()
	}
	if o.root != nil {
		o.root.Close()
	}
	o.parent.root.Close()
}

// cleanTemp removes path, a capture or diff folder that a call left directly
// below a temp root, with all that it holds. It checks, locks, and empties
// one opened folder, and removes the folder's name only while the name still
// points at that folder. A live call holds the folder's lock, so its folder
// stays. kept says why a folder stays; an entry that is not yet old, or that
// holds an entry that is not, stays with no reason.
//
// The lock of the state folder is held only while the folder is checked and
// locked, so no call waits for it while sweep reads and removes a tree.
func (cfg Config) cleanTemp(path string, cutoff time.Time) (kept, failed error) {
	var old *oldTemp
	failed = cfg.withFolderLock(func() error {
		old, kept = cfg.lockOldTemp(path, cutoff)
		return nil
	})
	if failed != nil || old == nil {
		return kept, failed
	}
	defer old.close()
	return cfg.removeOldTemp(old, cutoff), nil
}

// lockOldTemp opens the entry at path, checks it, and locks it. It returns
// no folder, and no error, for an entry that is not yet old.
func (cfg Config) lockOldTemp(path string, cutoff time.Time) (old *oldTemp, err error) {
	parent, err := cfg.walk(filepath.Dir(path))
	if err != nil {
		return nil, err
	}
	o := &oldTemp{path: path, parent: parent}
	defer func() {
		if old == nil {
			o.close()
		}
	}()
	base := filepath.Base(path)
	named, err := parent.root.Lstat(base)
	if err != nil {
		return nil, err
	}
	// A new folder is never locked here, so the call that just made it can
	// take its own lock without waiting.
	if !named.ModTime().Before(cutoff) {
		return nil, nil
	}
	if named.Mode()&fs.ModeSymlink != 0 {
		return nil, errors.New("it is a symlink, and parle follows none")
	}
	if !named.IsDir() {
		return nil, errors.New("it is not a folder")
	}
	if o.root, err = parent.root.OpenRoot(base); err != nil {
		return nil, err
	}
	if o.dir, err = o.root.Open("."); err != nil {
		return nil, err
	}
	if o.info, err = o.dir.Stat(); err != nil {
		return nil, err
	}
	if !os.SameFile(named, o.info) {
		return nil, errors.New("folder changed while parle opened it")
	}
	if owner, ok := cfg.ownerOf(o.info); !ok || owner != cfg.userID() {
		return nil, errors.New("it is not owned by the user running parle")
	}
	if o.info.Mode().Perm()&0o077 != 0 {
		return nil, fmt.Errorf("it has mode %04o, which lets other users in", o.info.Mode().Perm())
	}
	if cfg.reservedOutput(path) {
		return nil, errors.New("it overlaps session state")
	}
	if cfg.isTempRoot(path) {
		return nil, errors.New("it is or holds a temp folder")
	}
	if o.device = cfg.deviceOf(o.info); o.device != cfg.deviceOf(parent.info) {
		return nil, errors.New("it is on another device than its temp folder")
	}
	cfg.hookAt("before-temp-lock", path)
	if err := unix.Flock(int(o.dir.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		return nil, fmt.Errorf("folder is in use: %w", err)
	}
	// A call that died while it removed the folder changed it after the age
	// was read above, and gave up the lock. The age that counts is the one
	// that the folder has under sweep's lock.
	if now, err := o.dir.Stat(); err != nil || !now.ModTime().Before(cutoff) {
		return nil, err
	}
	return o, nil
}

// removeOldTemp empties a folder that sweep holds locked, and removes it,
// when each entry below it is old and may go.
func (cfg Config) removeOldTemp(o *oldTemp, cutoff time.Time) error {
	if old, err := cfg.oldTree(o.root, ".", o.device, cutoff); err != nil || !old {
		return err
	}
	entries, err := o.dir.ReadDir(-1)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if err := o.root.RemoveAll(entry.Name()); err != nil {
			return incomplete("incomplete cleanup at %s: %v", entry.Name(), err)
		}
	}
	parentDir, err := o.parent.root.Open(".")
	if err != nil {
		return incomplete("incomplete cleanup: %v", err)
	}
	defer parentDir.Close()
	base := filepath.Base(o.path)
	cfg.hookAt("before-rmdir", o.path)
	if now, err := o.parent.root.Lstat(base); err != nil || !os.SameFile(o.info, now) {
		return incomplete("incomplete cleanup: folder changed during cleanup")
	}
	if err := unix.Unlinkat(int(parentDir.Fd()), base, unix.AT_REMOVEDIR); err != nil {
		return incomplete("incomplete cleanup: %v", err)
	}
	cfg.folderLine("removed", o.path)
	return nil
}

// oldTree reports whether each entry below rel, at any depth, is older than
// cutoff. It fails on an entry that is neither a folder nor a regular file,
// or that sits on another device than the folder, such as a mount. It reads
// each entry through root, and follows no symlink.
func (cfg Config) oldTree(root *os.Root, rel string, device uint64, cutoff time.Time) (bool, error) {
	f, err := root.Open(rel)
	if err != nil {
		return false, err
	}
	entries, err := f.ReadDir(-1)
	f.Close()
	if err != nil {
		return false, err
	}
	for _, entry := range entries {
		name := filepath.Join(rel, entry.Name())
		info, err := root.Lstat(name)
		if err != nil {
			return false, err
		}
		switch {
		case !info.ModTime().Before(cutoff):
			return false, nil
		case !info.IsDir() && !info.Mode().IsRegular():
			return false, fmt.Errorf("it holds %s, which is neither a folder nor a regular file", name)
		case cfg.deviceOf(info) != device:
			return false, fmt.Errorf("it holds %s, which is on another device", name)
		}
		if info.IsDir() {
			if old, err := cfg.oldTree(root, name, device, cutoff); err != nil || !old {
				return false, err
			}
		}
	}
	return true, nil
}

func (cfg Config) folderLine(action, path string) {
	if cfg.Stdout != nil {
		fmt.Fprintf(cfg.Stdout, "parle: %s %s\n", action, path)
	}
}
