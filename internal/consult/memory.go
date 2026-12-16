package consult

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"unicode/utf16"
	"unicode/utf8"
)

// The memory report of ask -d. parle lists the caller's agent memory files
// that are new or changed since the last list that it saved, by name, on
// stderr, so the caller can name them to its user. To build the list, parle
// reads each file's name, size, and modified time, and never a memory file's
// bytes. Nothing of the report reaches a reviewer.

const (
	// memoryRecordFile is the record in the state folder: the last saved
	// list of each memory folder. memoryStagePrefix starts the name of the
	// copy that parle writes first and then renames over the record.
	memoryRecordFile  = "memory.json"
	memoryStagePrefix = ".memory-"
	memoryVersion     = 1
	// maxProjectName is the longest project name that Claude Code builds
	// from a path alone; a longer one gets a suffix that parle does not know.
	maxProjectName = 200
	// maxMemoryRecord bounds the record that parle reads.
	maxMemoryRecord = 64 << 20
	// maxGitFile bounds a .git file or a commondir file that parle reads.
	maxGitFile = 4096
)

// memoryEntry is what parle knows of one memory file.
type memoryEntry struct {
	Size     int64 `json:"size"`
	Modified int64 `json:"modified_ns"`
}

// memoryRecord maps each memory folder, by its path, to its files, by their
// paths below the folder.
type memoryRecord struct {
	Version int                               `json:"version"`
	Folders map[string]map[string]memoryEntry `json:"folders"`
}

// How parle found the file at the record's path.
const (
	recordAbsent = iota
	recordRead
	// recordForeign is a file that parle cannot read as its record. It can be
	// a file of the user's own, so parle never replaces or removes it.
	recordForeign
)

// readRegular reads a regular file of at most limit bytes. It never waits
// on a file that is no regular file, and follows a symlink only when follow
// is set.
func readRegular(path string, limit int64, follow bool) ([]byte, error) {
	flags := os.O_RDONLY | syscall.O_NONBLOCK
	if !follow {
		flags |= syscall.O_NOFOLLOW
	}
	f, err := os.OpenFile(path, flags, 0)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("not a regular file")
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, errors.New("too large")
	}
	return data, nil
}

// encode is the record as parle writes it.
func (rec memoryRecord) encode() ([]byte, error) {
	data, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

// loadMemoryRecord reads the record at path, and returns its bytes with it.
// Only a file that holds a record byte for byte as parle writes it is
// parle's own. So a file of the user's that merely looks like one, with
// another spelling, order, or layout, or with a key twice, is left alone.
func loadMemoryRecord(path string) (memoryRecord, []byte, int) {
	foreign := func() (memoryRecord, []byte, int) { return memoryRecord{}, nil, recordForeign }
	data, err := readRegular(path, maxMemoryRecord, false)
	if errors.Is(err, fs.ErrNotExist) {
		return memoryRecord{}, nil, recordAbsent
	}
	if err != nil {
		return foreign()
	}
	var rec memoryRecord
	if err := json.Unmarshal(data, &rec); err != nil || rec.Version != memoryVersion || rec.Folders == nil {
		return foreign()
	}
	// A record names only what a scan can list: folders by their full
	// paths, and files that no walk would skip.
	for folder, files := range rec.Folders {
		if files == nil || !filepath.IsAbs(folder) || filepath.Clean(folder) != folder || strings.IndexByte(folder, 0) >= 0 {
			return foreign()
		}
		for name := range files {
			if !listable(name) {
				return foreign()
			}
		}
	}
	if written, err := rec.encode(); err != nil || !bytes.Equal(written, data) {
		return foreign()
	}
	return rec, data, recordRead
}

// listable reports whether a walk can list a file under name: a path below
// the memory folder with no empty part and no part that starts with a dot.
func listable(name string) bool {
	if strings.IndexByte(name, 0) >= 0 {
		return false
	}
	for part := range strings.SplitSeq(name, "/") {
		if part == "" || strings.HasPrefix(part, ".") {
			return false
		}
	}
	return true
}

// What became of one memory folder.
const (
	folderListed = iota
	// folderMissing is a folder that does not exist; its saved list goes.
	folderMissing
	// folderKept is a folder that parle could not list or did not check;
	// its saved list stays as it is.
	folderKept
)

// memoryFolder is one memory folder as one ask found it.
type memoryFolder struct {
	// path is the folder's path, and the record's key.
	path   string
	status int
	// files holds each file that parle listed, by its path below the folder.
	files map[string]memoryEntry
	// kept names each folder below path that parle could not list, whose
	// saved entries stay.
	kept []string
}

// keeps reports whether the saved entry of name stays, since name lies in a
// folder that parle could not list.
func (f memoryFolder) keeps(name string) bool {
	return slices.ContainsFunc(f.kept, func(dir string) bool { return strings.HasPrefix(name, dir+"/") })
}

// memoryScan is the memory report of one ask: the lines for stderr, and what
// to save once the answer is delivered.
type memoryScan struct {
	record  string
	lines   []string
	folders []memoryFolder
	// save is false when parle must not write the record.
	save bool
}

func (s *memoryScan) line(format string, args ...any) {
	s.lines = append(s.lines, fmt.Sprintf(format, args...))
}

const memoryOff = "the agent's memory may be off or kept elsewhere"

// scanMemory lists the memory folders of the caller's own agent type and
// compares them with the record. It writes nothing.
func (cfg Config) scanMemory(caller Caller) *memoryScan {
	s := &memoryScan{record: filepath.Join(cfg.StateRoot, memoryRecordFile)}
	dir := cfg.Dir
	if dir == "" {
		dir, _ = os.Getwd()
	}
	dir = physical(dir)
	top := nearestGitEntry(dir)
	// A file in a working tree's top folder can be the project's own, and the
	// diff of that tree would hold the record. So parle keeps no record
	// there, whichever tree the caller works in, and without a record there
	// is no report.
	if cfg.stateIsTreeTop() {
		s.line("made no memory report: the state folder %s is a working tree's top folder, where a file can be the project's own; "+
			"point PARLE_STATE at another folder", memoryPath(cfg.StateRoot))
		return s
	}
	rec, _, state := loadMemoryRecord(s.record)
	s.save = state != recordForeign
	if state == recordForeign {
		s.line("cannot read the memory record %s, so each memory file is listed; parle leaves that file as it is; remove it to reset the list",
			memoryPath(s.record))
	}
	switch caller.Type {
	case "claude":
		base, parts, problem := cfg.claudeMemory(dir, top)
		if problem != "" {
			s.line("%s", problem)
			return s
		}
		f, lines := cfg.listMemory(base, parts, false)
		if f.status == folderMissing {
			s.line("found no memory folder at %s; %s", memoryPath(f.path), memoryOff)
		}
		s.add(f, lines, rec, false)
	case "codex":
		home := cfg.getenv("CODEX_HOME")
		if home == "" {
			if cfg.homeDir() == "" {
				s.line("found no memory folder: the home folder is unknown")
				return s
			}
			home = filepath.Join(cfg.homeDir(), ".codex")
		}
		base := physical(home)
		var missing []string
		for _, name := range []string{"memories", "memories_v2"} {
			f, lines := cfg.listMemory(base, []string{name}, true)
			if f.status == folderMissing {
				missing = append(missing, memoryPath(f.path))
			}
			s.add(f, lines, rec, true)
		}
		if len(missing) == 2 {
			s.line("found no memory folder at %s or %s; %s", missing[0], missing[1], memoryOff)
		}
	}
	return s
}

// add takes one folder into the report: its problem lines, and the files
// that the record does not hold with the same size and time.
func (s *memoryScan) add(f memoryFolder, problems []string, rec memoryRecord, shared bool) {
	s.folders = append(s.folders, f)
	if f.status == folderListed {
		old := rec.Folders[f.path]
		var changed []string
		for name, e := range f.files {
			if saved, ok := old[name]; !ok || saved != e {
				changed = append(changed, name)
			}
		}
		slices.Sort(changed)
		switch len(changed) {
		case 0:
			s.line("no memory file is new or changed in %s", memoryPath(f.path))
		default:
			count := "1 memory file is"
			if len(changed) > 1 {
				count = fmt.Sprintf("%d memory files are", len(changed))
			}
			note := ""
			if shared {
				note = "; every project that uses this Codex home shares this store"
			}
			s.line("%s new or changed in %s; name each one in your report to your user%s", count, memoryPath(f.path), note)
			for _, name := range changed {
				s.line("  %s", memoryPath(name))
			}
		}
	}
	s.lines = append(s.lines, problems...)
}

// memoryPath prints a path in a memory line. A path that holds a control
// character, or bytes that are no valid UTF-8, is printed Go-quoted, so no
// path can break a line or change the terminal.
func memoryPath(p string) string {
	if !utf8.ValidString(p) {
		return strconv.Quote(p)
	}
	return headerPath(p)
}

// reportMemory prints the memory lines on stderr.
func (cfg Config) reportMemory(s *memoryScan) {
	if s == nil {
		return
	}
	for _, l := range s.lines {
		cfg.note("parle: %s\n", l)
	}
}

// saveMemory records what the ask listed, after the answer is delivered. A
// record that cannot be saved fails no ask: the next ask -d lists the files
// again.
func (cfg Config) saveMemory(s *memoryScan) {
	if s == nil || !s.save || len(s.folders) == 0 {
		return
	}
	if err := cfg.writeMemory(s); err != nil {
		cfg.note("parle: could not save the memory record %s: %s; the next ask -d lists these files again\n", memoryPath(s.record), cause(err))
	}
}

// writeMemory replaces the record whole. It takes each listed folder from
// the scan, and leaves every other folder of the record as it is: one of
// another project or agent, and one that parle could not list. JSON holds
// no name that is not valid UTF-8, so such a folder or file is never saved,
// and each ask lists it again.
func (cfg Config) writeMemory(s *memoryScan) error {
	// The state folder can have become a working tree's top folder since
	// the scan, and that tree's diff would then hold the record.
	if cfg.stateIsTreeTop() {
		return errors.New("the state folder is now a working tree's top folder")
	}
	rec, old, state := loadMemoryRecord(s.record)
	switch state {
	case recordForeign:
		return errors.New("the file there is not parle's record, and parle leaves it as it is")
	case recordAbsent:
		rec = memoryRecord{Version: memoryVersion, Folders: map[string]map[string]memoryEntry{}}
	}
	for _, f := range s.folders {
		if !utf8.ValidString(f.path) {
			continue
		}
		switch f.status {
		case folderMissing:
			delete(rec.Folders, f.path)
		case folderListed:
			files := map[string]memoryEntry{}
			for name, e := range f.files {
				if utf8.ValidString(name) {
					files[name] = e
				}
			}
			for name, e := range rec.Folders[f.path] {
				if _, listed := f.files[name]; !listed && f.keeps(name) {
					files[name] = e
				}
			}
			rec.Folders[f.path] = files
		}
	}
	data, err := rec.encode()
	if err != nil {
		return err
	}
	if len(data) > maxMemoryRecord {
		return fmt.Errorf("the list passes %d MiB", maxMemoryRecord>>20)
	}
	if info, err := os.Lstat(s.record); err == nil && info.Mode().Perm() == 0o600 && bytes.Equal(old, data) {
		return nil
	}
	staged, err := os.CreateTemp(cfg.StateRoot, memoryStagePrefix)
	if err != nil {
		return err
	}
	defer os.Remove(staged.Name())
	if err = staged.Chmod(0o600); err == nil {
		_, err = staged.Write(data)
	}
	if cerr := staged.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	cfg.hookAt("memory-staged", staged.Name())
	if state == recordAbsent {
		// A link puts the first record in place only when no file took the
		// name meanwhile, so parle writes over no file of the user's. On a
		// filesystem without links, parle saves no record.
		return os.Link(staged.Name(), s.record)
	}
	// The rename replaces parle's own record. A file that took its place
	// since the read above is not parle's to replace.
	if _, now, state := loadMemoryRecord(s.record); state != recordRead || !bytes.Equal(now, old) {
		return errors.New("the record changed during the save, and parle leaves it as it is")
	}
	return os.Rename(staged.Name(), s.record)
}

// stateIsTreeTop reports whether the state folder is a working tree's top
// folder: one that holds a .git entry.
func (cfg Config) stateIsTreeTop() bool {
	_, err := os.Lstat(filepath.Join(cfg.StateRoot, ".git"))
	return err == nil
}

// projectDirName is a project name that Claude Code takes from
// $CLAUDE_CODE_PROJECT_DIR_NAME.
var projectDirName = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

// claudeMemory names a Claude caller's memory folder, as Claude Code's own
// documents place it: <config>/projects/<project>/memory. dir is the
// caller's directory, and top its working tree's top folder, or "".
func (cfg Config) claudeMemory(dir, top string) (base string, parts []string, problem string) {
	config := cfg.getenv("CLAUDE_CONFIG_DIR")
	named := config != ""
	if !named {
		if cfg.homeDir() == "" {
			return "", nil, "found no memory folder: the home folder is unknown"
		}
		config = filepath.Join(cfg.homeDir(), ".claude")
	}
	project := ""
	if name := cfg.getenv("CLAUDE_CODE_PROJECT_DIR_NAME"); named && projectDirName.MatchString(name) {
		project = name
	}
	if project == "" {
		from := dir
		if top != "" {
			from = mainWorkTree(top)
		}
		if project = projectName(from); len(project) > maxProjectName {
			return "", nil, fmt.Sprintf("found no memory folder: parle finds none for a path as long as %s", memoryPath(from))
		}
	}
	return physical(config), []string{"projects", project, "memory"}, ""
}

// projectName turns a path into Claude Code's project name: each character
// that is no ASCII letter or digit becomes a hyphen. Claude Code counts
// characters as UTF-16 units, so parle does too.
func projectName(path string) string {
	units := utf16.Encode([]rune(path))
	name := make([]byte, len(units))
	for i, u := range units {
		switch {
		case u >= '0' && u <= '9', u >= 'A' && u <= 'Z', u >= 'a' && u <= 'z':
			name[i] = byte(u)
		default:
			name[i] = '-'
		}
	}
	return string(name)
}

// mainWorkTree is the main working tree of the repository whose working
// tree has the top folder top. A linked worktree holds a .git file that
// names its own git folder, and that folder's commondir file names the main
// repository's git folder. Any other top folder is its own main tree.
func mainWorkTree(top string) string {
	line, ok := readGitFile(filepath.Join(top, ".git"))
	gitDir, found := strings.CutPrefix(line, "gitdir: ")
	if !ok || !found || gitDir == "" {
		return top
	}
	if !filepath.IsAbs(gitDir) {
		gitDir = filepath.Join(top, gitDir)
	}
	common, ok := readGitFile(filepath.Join(gitDir, "commondir"))
	if !ok || common == "" {
		return top
	}
	if !filepath.IsAbs(common) {
		common = filepath.Join(gitDir, common)
	}
	common = physical(common)
	if physical(filepath.Dir(gitDir)) != filepath.Join(common, "worktrees") {
		return top
	}
	// git writes the path of the worktree's .git file into its git folder,
	// in full or from that folder. A .git file that names another worktree's
	// git folder is no proof.
	back, ok := readGitFile(filepath.Join(gitDir, "gitdir"))
	if ok && !filepath.IsAbs(back) {
		back = filepath.Join(gitDir, back)
	}
	if !ok || physical(back) != filepath.Join(top, ".git") {
		return top
	}
	if filepath.Base(common) != ".git" {
		// The repository keeps its git folder apart from any working tree,
		// as a bare one does; that folder stands in.
		return common
	}
	return filepath.Dir(common)
}

// readGitFile reads a small regular file of git's own, without the line
// ends that git drops too.
func readGitFile(path string) (string, bool) {
	data, err := readRegular(path, maxGitFile, true)
	if err != nil {
		return "", false
	}
	return strings.TrimRight(string(data), "\r\n"), true
}

// folderProblem says why parle has no open folder.
type folderProblem struct {
	// status is folderMissing or folderKept.
	status int
	// detail is ready to print.
	detail string
	// unchecked marks a folder that parle did not check, as opposed to one
	// that it could not list.
	unchecked bool
}

// cause is an error without the path that the caller prints itself.
func cause(err error) string {
	if pe, ok := errors.AsType[*fs.PathError](err); ok {
		return pe.Err.Error()
	}
	if le, ok := errors.AsType[*os.LinkError](err); ok {
		return le.Err.Error()
	}
	return err.Error()
}

// descend opens the folder name below parent, whose path is parentPath. It
// looks at the entry through parent's handle, follows no symlink, and checks
// that the folder it opened is the one it looked at. So a folder that
// becomes a symlink between the look and the open is never listed.
func (cfg Config) descend(parent *os.Root, parentPath, name string) (*os.Root, folderProblem) {
	path := filepath.Join(parentPath, name)
	info, err := parent.Lstat(name)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, folderProblem{status: folderMissing}
	case err != nil:
		return nil, folderProblem{status: folderKept, detail: cause(err)}
	case info.Mode()&fs.ModeSymlink != 0:
		return nil, folderProblem{status: folderKept, detail: memoryPath(path) + " is a symlink", unchecked: true}
	case !info.IsDir():
		return nil, folderProblem{status: folderKept, detail: memoryPath(path) + " is not a folder", unchecked: true}
	}
	changed := folderProblem{status: folderKept, detail: memoryPath(path) + " changed while parle looked at it", unchecked: true}
	cfg.hookAt("memory-open", path)
	child, err := parent.OpenRoot(name)
	if err != nil {
		if now, lerr := parent.Lstat(name); lerr != nil || !os.SameFile(info, now) {
			return nil, changed
		}
		return nil, folderProblem{status: folderKept, detail: cause(err)}
	}
	now, err := child.Stat(".")
	if err != nil {
		child.Close()
		return nil, folderProblem{status: folderKept, detail: cause(err)}
	}
	// The open follows a symlink that stays below parent. So the folder is
	// parle's only when it is the one that parle looked at, and its name is
	// still no symlink.
	if again, lerr := parent.Lstat(name); lerr != nil || !again.IsDir() || !os.SameFile(info, again) || !os.SameFile(info, now) {
		child.Close()
		return nil, changed
	}
	return child, folderProblem{}
}

// problemLine is the stderr line for a folder that parle has no list of.
func problemLine(path string, p folderProblem) string {
	if p.unchecked {
		return fmt.Sprintf("did not check the memory folder %s: %s", memoryPath(path), p.detail)
	}
	return fmt.Sprintf("could not list the memory folder %s: %s", memoryPath(path), p.detail)
}

// listMemory lists the memory folder at base/parts..., and returns it with
// its problem lines. base may lie below a symlink; no part may be one.
func (cfg Config) listMemory(base string, parts []string, codex bool) (memoryFolder, []string) {
	f := memoryFolder{path: filepath.Join(append([]string{base}, parts...)...), status: folderKept}
	cfg.hookAt("memory-open", base)
	root, err := os.OpenRoot(base)
	if errors.Is(err, fs.ErrNotExist) {
		f.status = folderMissing
		return f, nil
	}
	if err != nil {
		return f, []string{problemLine(f.path, folderProblem{detail: cause(err)})}
	}
	path := base
	for _, part := range parts {
		child, problem := cfg.descend(root, path, part)
		root.Close()
		if child == nil {
			if f.status = problem.status; f.status == folderMissing {
				return f, nil
			}
			return f, []string{problemLine(f.path, problem)}
		}
		root, path = child, filepath.Join(path, part)
	}
	defer root.Close()
	w := &memoryWalk{cfg: cfg, codex: codex, base: f.path, files: map[string]memoryEntry{}}
	if !w.walk(root, "") {
		return f, w.lines
	}
	f.status, f.files, f.kept = folderListed, w.files, w.kept
	return f, w.lines
}

// memoryWalk lists the regular files of one memory folder, at any depth.
type memoryWalk struct {
	cfg   Config
	codex bool
	base  string
	files map[string]memoryEntry
	kept  []string
	lines []string
}

// Codex writes these files of its store by itself, on its own schedule, so a
// change to one is no change that the caller made.
var codexOwnFiles = []string{"raw_memories.md", "phase2_workspace_diff.md"}

const codexOwnFolder = "rollout_summaries"

// walk lists the folder that root holds, rel below the memory folder. It
// stats each file through the folder's handle and opens folders only. It
// reports whether it could list the folder itself.
func (w *memoryWalk) walk(root *os.Root, rel string) bool {
	path := filepath.Join(w.base, rel)
	w.cfg.hookAt("memory-open", path)
	names, err := readNames(root)
	if err != nil {
		w.lines = append(w.lines, problemLine(path, folderProblem{detail: cause(err)}))
		return false
	}
	for _, name := range names {
		if strings.HasPrefix(name, ".") {
			continue
		}
		info, err := root.Lstat(name)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			// parle cannot tell what the folder holds, so its saved list stays.
			w.lines = append(w.lines, problemLine(path, folderProblem{detail: cause(err)}))
			return false
		}
		sub, top := name, rel == ""
		if !top {
			sub = rel + "/" + name
		}
		switch {
		case info.Mode().IsRegular():
			if w.codex && top && slices.Contains(codexOwnFiles, name) {
				continue
			}
			w.files[sub] = memoryEntry{Size: info.Size(), Modified: info.ModTime().UnixNano()}
		case info.IsDir():
			if w.codex && top && name == codexOwnFolder {
				continue
			}
			child, problem := w.cfg.descend(root, path, name)
			if child == nil {
				if problem.status == folderKept {
					w.kept = append(w.kept, sub)
					w.lines = append(w.lines, problemLine(filepath.Join(path, name), problem))
				}
				continue
			}
			if !w.walk(child, sub) {
				// The saved list of the whole folder stays, so no file
				// that the walk found before it failed may replace an entry.
				w.kept = append(w.kept, sub)
				maps.DeleteFunc(w.files, func(file string, _ memoryEntry) bool { return strings.HasPrefix(file, sub+"/") })
			}
			child.Close()
		}
	}
	return true
}

// readNames lists the names in the folder that root holds, sorted.
func readNames(root *os.Root) ([]string, error) {
	f, err := root.Open(".")
	if err != nil {
		return nil, err
	}
	defer f.Close()
	names, err := f.Readdirnames(-1)
	if err != nil {
		return nil, err
	}
	slices.Sort(names)
	return names, nil
}
