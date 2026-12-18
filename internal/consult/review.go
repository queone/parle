package consult

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// reviewDiff is where the diff that ask -d builds sits in the reviewer's
// working folder.
const reviewDiff = "review/changes.diff"

// The fixed lines of the header part that ask -d adds. checkHeader looks for
// headerBuilt and headerPartial, so the builder and the check cannot drift.
const (
	headerBuilt   = "Diff built by parle:"
	headerNoDiff  = "parle attached no diff: "
	headerPartial = "parle did not attach all of the work. Say so in your answer, and name what you did not see."
	notChecked    = "parle did not check submodules or files that git is told to skip"
)

// defaultBuildLimit bounds the whole build of the diff, git calls and file
// reads alike, so a slow working tree cannot hold the caller's lock for long.
const defaultBuildLimit = 60 * time.Second

const defaultSourceLimit = 100 << 20

type sourceBudget struct {
	limit, remaining int64
}

func (s sourceBudget) exceeded() error {
	return fmt.Errorf("the diff exceeds its %s source read limit; use a plain ask with selected -f files", sizeLimit(s.limit))
}

// consume counts actual disk bytes, including reads used only to check timestamps.
func (s *sourceBudget) consume(r io.Reader, read func(io.Reader) error) error {
	bounded := &io.LimitedReader{R: r, N: s.remaining + 1}
	err := read(bounded)
	s.remaining = bounded.N - 1
	if s.remaining < 0 {
		return s.exceeded()
	}
	return err
}

func (b *diffBuilder) consumeDisk(f *os.File, read func(io.Reader) error) error {
	var r io.Reader = f
	if b.cfg.diskRead != nil {
		r = io.TeeReader(f, b.cfg.diskRead)
	}
	return b.budget.consume(r, read)
}

// Git 2.45 is the oldest git that honors GIT_NO_LAZY_FETCH, which keeps a
// read of the object store from reaching the network.
const minGitMajor, minGitMinor = 2, 45

// Modes that git gives an entry in its raw diff format.
const (
	modeNone    = "000000"
	modeFile    = "100644"
	modeExec    = "100755"
	modeSymlink = "120000"
	modeGitlink = "160000"
)

// buildTimeout is how long one build of the diff may run.
func (cfg Config) buildTimeout() time.Duration {
	if cfg.buildLimit > 0 {
		return cfg.buildLimit
	}
	return defaultBuildLimit
}

// maxDiff is the largest diff that ask -d sends: the limit of a -f file.
func (cfg Config) maxDiff() int64 {
	if cfg.diffLimit > 0 {
		return cfg.diffLimit
	}
	return maxSharedFile
}

// leftOut is one entry of the working tree that the diff does not hold, with
// the reason. path is ready to print: masked, and quoted when it needs it.
type leftOut struct{ path, reason string }

// review is what ask -d built for one ask: the diff, or the reason why there
// is none, and what the diff does not hold.
type review struct {
	// diff is the masked diff; nil when parle attached none.
	diff   []byte
	counts maskCounts
	// files counts the files in the diff.
	files int
	// top is the working tree's top folder, and base names what the files on
	// disk were compared with. Both are ready to print.
	top, base string
	// noDiff says why no diff is attached.
	noDiff string
	// partial marks work that parle knows of and did not attach.
	partial bool
	// maskedOnly lists files whose only change lies inside masked values.
	maskedOnly []string
	left       []leftOut
	// added lists the untracked files in the diff.
	added []string
	// snap is what the ask compared, for a later ask -d of the same exchange;
	// nil when parle compared no working tree.
	snap *reviewedSnap
}

// rows are the lines that the header lists under headerBuilt, and that
// stderr repeats for the caller.
func (r *review) rows() []string {
	var rows []string
	if r.diff != nil {
		rows = append(rows, fmt.Sprintf("%s: the diff of %s in the working tree %s against %s. %s.",
			reviewDiff, plural(r.files, "file"), r.top, r.base, notChecked))
	} else {
		rows = append(rows, headerNoDiff+r.noDiff)
	}
	if len(r.maskedOnly) > 0 {
		rows = append(rows, "Changed only inside masked values, with no line in the diff: "+strings.Join(r.maskedOnly, ", ")+".")
	}
	if len(r.left) > 0 {
		parts := make([]string, len(r.left))
		for i, l := range r.left {
			parts[i] = l.path + " (" + l.reason + ")"
		}
		rows = append(rows, "Left out: "+strings.Join(parts, "; ")+".")
	}
	return rows
}

// report prints what parle built on stderr, before any reviewer starts.
func (cfg Config) reportReview(r *review) {
	for i, row := range r.rows() {
		if i == 0 && r.diff != nil {
			cfg.note("parle: attached %s, %d bytes; %s\n", strings.TrimSuffix(row, ". "+notChecked+"."), len(r.diff), notChecked)
			continue
		}
		cfg.note("parle: %s\n", row)
	}
	if len(r.added) > 0 {
		cfg.note("parle: new files in the diff, which git does not ignore: %s\n", strings.Join(r.added, ", "))
	}
	if r.partial {
		cfg.note("parle: the reviewer is told that parle did not attach all of the work\n")
	}
}

func plural(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return strconv.Itoa(n) + " " + noun + "s"
}

// showPath prints a path of the working tree: masked, as file contents are,
// and quoted when it holds a control character.
func showPath(p string) string {
	masked, _ := maskSecrets([]byte(p))
	return headerPath(string(masked))
}

// gitRunner runs git for one build of the diff. No call carries an inherited
// GIT_ variable, so the caller's environment cannot point git at another
// repository or name a program for it to run.
type gitRunner struct {
	cfg  Config
	ctx  context.Context
	path string
	env  []string
}

func newGitRunner(cfg Config, ctx context.Context, path string) *gitRunner {
	// git gets a private copy, so the filter never changes cfg.Env.
	env := cfg.environ()
	if env == nil {
		env = os.Environ()
	}
	env = slices.DeleteFunc(env, func(kv string) bool { return strings.HasPrefix(kv, "GIT_") })
	// Replacement refs are off, so the base that the header names is the base
	// whose bytes git returns.
	env = append(env, "GIT_NO_LAZY_FETCH=1", "GIT_OPTIONAL_LOCKS=0", "GIT_TERMINAL_PROMPT=0", "GIT_NO_REPLACE_OBJECTS=1")
	return &gitRunner{cfg: cfg, ctx: ctx, path: path, env: env}
}

// command prepares one git call. core.fsmonitor is off for every call, since
// a file monitor is a program that the repository's configuration names.
func (g *gitRunner) command(dir string, extraEnv []string, args ...string) *exec.Cmd {
	g.cfg.hookAt("review-git", strings.Join(args, " "))
	cmd := exec.CommandContext(g.ctx, g.path, append([]string{"--no-pager", "-c", "core.fsmonitor=false"}, args...)...)
	cmd.Dir = dir
	cmd.Env = append(slices.Clone(g.env), extraEnv...)
	cmd.WaitDelay = time.Second
	return cmd
}

// run returns one git call's output. status is the exit status of a call
// that ran and failed, else 0.
func (g *gitRunner) run(dir string, args ...string) (out []byte, status int, _ error) {
	cmd := g.command(dir, nil, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err == nil {
		return out, 0, nil
	}
	if ctxErr := g.ctx.Err(); ctxErr != nil {
		return nil, 0, ctxErr
	}
	if exit, ok := errors.AsType[*exec.ExitError](err); ok {
		status = exit.ExitCode()
	}
	text := strings.TrimSpace(stderr.String())
	if text == "" {
		text = err.Error()
	}
	return out, status, &gitError{text: fmt.Sprintf("git %s failed in %s: %s", args[0], dir, clip(text, maxRecordedError))}
}

// gitError is a git command that failed. Its type lets buildReview tell one
// that reaches the caller as it is from one that it wraps.
// err, when set, is the error that the text holds.
type gitError struct {
	text string
	err  error
}

func (e *gitError) Error() string { return e.text }
func (e *gitError) Unwrap() error { return e.err }

// baseHint ends the error of a -b revision that names no one commit,
// noBaseHint the error of a -b that git cannot serve at all, and gitHint the
// error of a git command that failed.
const (
	baseHint   = "pass -b a revision that names one commit"
	noBaseHint = "ask without -d, -b and --full, and the review runs with no diff"
	gitHint    = "use a plain ask with selected -f files"
)

// noWorkHint ends the error of an ask -d without -p that could attach none of
// the work. movedHint and orphanHint end the error of an exchange's base that
// the last commit no longer descends from, or that a branch with no commit
// replaced.
const (
	noWorkHint = gitHint + ", or an excerpt of a file over 10 MiB"
	movedHint  = "run parle ask -d -b HEAD to compare with the last commit, or parle ask -d -b REV with the commit " +
		"your work starts from, which later asks of this exchange reuse"
	orphanHint = "run parle end, then parle ask -d"
)

// indexDate dates parle's copy of git's index at second zero. git rereads a
// file's bytes, through the clean filter that the configuration names, only
// for an entry that is not older than the index, and never for an index
// whose time is zero. So git compares by file status alone.
var indexDate = time.Unix(0, 0)

// privateIndex copies git's index into the temp folder, dates the copy, and
// makes every later git call read the copy. It returns the time of the real
// index, which racyChanges needs. The copy holds file names and ids, and no
// file's bytes.
func (g *gitRunner) privateIndex(top, tmp string) (stamp time.Time, _ error) {
	out, _, err := g.run(top, "rev-parse", "--git-path", "index")
	if err != nil {
		return stamp, err
	}
	path := strings.TrimSuffix(string(out), "\n")
	if !filepath.IsAbs(path) {
		path = filepath.Join(top, path)
	}
	private := filepath.Join(tmp, "index")
	g.env = append(g.env, "GIT_INDEX_FILE="+private)
	src, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if errors.Is(err, fs.ErrNotExist) {
		// No index yet: git then reads none, as it would in the repository.
		return stamp, nil
	}
	if err != nil {
		return stamp, fmt.Errorf("read git's index: %w", err)
	}
	defer src.Close()
	info, err := src.Stat()
	if err == nil && !info.Mode().IsRegular() {
		err = fmt.Errorf("%s is not a regular file", path)
	}
	if err != nil {
		return stamp, fmt.Errorf("read git's index: %w", err)
	}
	err = copyExclusive(src, private, func() error { return fmt.Errorf("%s exists twice", private) })
	if err == nil {
		err = os.Chtimes(private, indexDate, indexDate)
	}
	if err != nil {
		return stamp, fmt.Errorf("copy git's index: %w", err)
	}
	// A volume can keep another date than the one it was given, with no
	// error. git reads the seconds as 32 bits, so that is what must be zero.
	if kept, err := os.Stat(private); err != nil || uint32(kept.ModTime().Unix()) != 0 {
		return stamp, fmt.Errorf("the temp folder %s cannot keep the date that parle gives its copy of git's index; point TMPDIR at another volume in the operator setup before starting the agent", tmp)
	}
	return info.ModTime(), nil
}

// indexEntry is one merged entry of git's index. tag is H for an entry that
// git checks against the working tree; another tag marks one that git is
// told to skip.
type indexEntry struct {
	tag      byte
	mode, id string
}

// indexEntries reads the merged entries of git's index, by path.
func (g *gitRunner) indexEntries(top string) (map[string]indexEntry, error) {
	out, _, err := g.run(top, "ls-files", "-v", "--stage", "-z")
	if err != nil {
		return nil, err
	}
	entries := map[string]indexEntry{}
	for entry := range strings.SplitSeq(strings.TrimSuffix(string(out), "\x00"), "\x00") {
		meta, path, ok := strings.Cut(entry, "\t")
		fields := strings.Fields(meta)
		if ok && len(fields) == 4 && len(fields[0]) == 1 && fields[3] == "0" {
			entries[path] = indexEntry{tag: fields[0][0], mode: fields[1], id: fields[2]}
		}
	}
	return entries, nil
}

// blobID is the id that git gives a file's bytes, in the hash that the
// repository's own ids use.
func blobID(like string, size int64, r io.Reader) (string, error) {
	var h hash.Hash = sha1.New()
	if len(like) == sha256.Size*2 {
		h = sha256.New()
	}
	fmt.Fprintf(h, "blob %d\x00", size)
	if _, err := io.Copy(h, r); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// gitVersion reads the two leading numbers of "git version 2.54.0 (...)".
func gitVersion(out []byte) (major, minor int, text string, ok bool) {
	fields := strings.Fields(string(out))
	if len(fields) < 3 || fields[0] != "git" || fields[1] != "version" {
		return 0, 0, "", false
	}
	parts := strings.SplitN(fields[2], ".", 3)
	if len(parts) < 2 {
		return 0, 0, fields[2], false
	}
	major, err1 := strconv.Atoi(parts[0])
	minor, err2 := strconv.Atoi(parts[1])
	return major, minor, fields[2], err1 == nil && err2 == nil
}

// nearestGitEntry is the nearest folder at or above dir that holds a .git
// entry, or "" when there is none.
func nearestGitEntry(dir string) string {
	for d := dir; ; d = filepath.Dir(d) {
		if _, err := os.Lstat(filepath.Join(d, ".git")); err == nil {
			return d
		}
		if filepath.Dir(d) == d {
			return ""
		}
	}
}

// change is one path that git lists as changed or untracked.
type change struct {
	path             string
	oldMode, newMode string
	oldID            string
	untracked        bool
	baseOnly         bool
}

// parseRaw reads the output of git diff-index --raw -z: a line of modes, ids,
// and a status, then the path, each ended by a NUL byte.
func parseRaw(raw []byte) ([]change, []string, error) {
	var changes []change
	var unmerged []string
	fields := strings.Split(strings.TrimSuffix(string(raw), "\x00"), "\x00")
	if len(fields) == 1 && fields[0] == "" {
		return nil, nil, nil
	}
	if len(fields)%2 != 0 {
		return nil, nil, errors.New("git listed the changed files in a form that parle does not know")
	}
	for i := 0; i < len(fields); i += 2 {
		meta := strings.Fields(strings.TrimPrefix(fields[i], ":"))
		if len(meta) != 5 || !strings.HasPrefix(fields[i], ":") {
			return nil, nil, errors.New("git listed the changed files in a form that parle does not know")
		}
		if strings.HasPrefix(meta[4], "U") {
			unmerged = append(unmerged, fields[i+1])
			continue
		}
		changes = append(changes, change{path: fields[i+1], oldMode: meta[0], newMode: meta[1], oldID: meta[2]})
	}
	return changes, unmerged, nil
}

// blobReader reads stored file copies from git's object store through one
// git cat-file process, which runs no filter and reads no file of the
// working tree.
type blobReader struct {
	cmd    *exec.Cmd
	in     io.WriteCloser
	out    *bufio.Reader
	stderr bytes.Buffer
}

func (g *gitRunner) blobs(dir string) (*blobReader, error) {
	cmd := g.command(dir, nil, "cat-file", "--batch-command")
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	b := &blobReader{cmd: cmd, in: in, out: bufio.NewReader(out)}
	cmd.Stderr = &b.stderr
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start git cat-file: %w", err)
	}
	return b, nil
}

// close ends the git process, and reports a failure that the reads did not
// show. It is safe on a reader that never started, and to call twice.
func (b *blobReader) close() error {
	if b == nil || b.cmd == nil {
		return nil
	}
	b.in.Close()
	err := b.cmd.Wait()
	b.cmd = nil
	if err != nil {
		return &gitError{err: err, text: fmt.Sprintf("git cat-file failed while it read the stored file copies: %v %s", err, clip(strings.TrimSpace(b.stderr.String()), maxRecordedError))}
	}
	return nil
}

// read returns the stored bytes of id. reason is set, with no bytes, when
// the copy is missing or above limit.
func (b *blobReader) read(id string, limit int64, budget *sourceBudget) (data []byte, reason string, _ error) {
	fail := func(err error) ([]byte, string, error) {
		return nil, "", fmt.Errorf("read a stored file copy from git: %w", err)
	}
	header := func(command string) ([]string, error) {
		if _, err := io.WriteString(b.in, command+" "+id+"\n"); err != nil {
			return nil, err
		}
		line, err := b.out.ReadString('\n')
		if err != nil {
			return nil, err
		}
		return strings.Fields(line), nil
	}
	info, err := header("info")
	if err != nil {
		return fail(err)
	}
	if len(info) != 3 || info[1] != "blob" {
		return nil, "git lacks its stored copy", nil
	}
	size, err := strconv.ParseInt(info[2], 10, 64)
	if err != nil {
		return fail(err)
	}
	if size > limit {
		return nil, tooLarge, nil
	}
	if size > budget.remaining {
		return nil, "", budget.exceeded()
	}
	if _, err := header("contents"); err != nil {
		return fail(err)
	}
	data = make([]byte, size+1)
	if _, err := io.ReadFull(b.out, data); err != nil {
		return fail(err)
	}
	budget.remaining -= size
	return data[:size], "", nil
}

const tooLarge = "above 10 MiB"

// placeholder finds the marks that the masker leaves, to count them in the
// diff as the reviewer sees it.
var placeholder = regexp.MustCompile(`\[REDACTED:([a-z0-9-]+)\]`)

// buildReview builds the diff of the working tree that holds the caller's
// directory: the net change from the last commit to the files on disk, with
// each untracked file that git does not ignore. It reads the list of changed
// files and the stored copies from git, reads the files on disk itself,
// through the top folder so that no path can lead outside it, masks both
// sides, and only then has git compare the masked copies. So no filter, hook,
// or diff program that a repository names can run, and no unmasked byte
// reaches the diff.
//
// With prior, the copies that the exchange's last delivered ask -d kept, the
// diff holds only the edits since that ask: each kept path is compared with
// its kept copy, and every other path with the base of that ask.
//
// With record, the base in the exchange's kept record, an ask -d --full that
// names no base sends the full diff against that base. It compares with the
// last commit, as an ask with neither does, when the record belongs to
// another working tree or its base names no commit now.
//
// An error means that the ask must stop. A review with noDiff set means that
// the ask goes on without a diff. made learns of the temp folder, so the
// caller can remove it when the build is stuck.
func (cfg Config) buildReview(ctx context.Context, prior *reviewedState, record *recordBase, made func(tmp string)) (_ *review, err error) {
	// A git error that reaches the caller as it is gets the way to ask
	// without git. A wrapped one carries a recovery of its own.
	defer func() {
		if _, ok := err.(*gitError); ok {
			err = fmt.Errorf("%w; %s", err, gitHint)
		}
	}()
	// none ends a build that could look at none of the work. Only a plan
	// review goes on without a diff, since the plan is evidence of its own.
	none := func(format string, args ...any) (*review, error) {
		reason := fmt.Sprintf(format, args...)
		if cfg.Base != "" {
			return nil, fmt.Errorf("cannot compare with base %s: %s; %s",
				showPath(cfg.Base), strings.TrimSuffix(reason, "."), noBaseHint)
		}
		if cfg.Plan == "" {
			return nil, fmt.Errorf("%s%s; %s", headerNoDiff, strings.TrimSuffix(reason, "."), noWorkHint)
		}
		return &review{noDiff: reason, partial: true}, nil
	}
	dir := cfg.Dir
	if dir == "" {
		if dir, err = os.Getwd(); err != nil {
			return nil, fmt.Errorf("read the current directory: %w", err)
		}
	}
	gitPath, err := cfg.lookPath("git")
	if err != nil {
		return none("git is not on PATH.")
	}
	g := newGitRunner(cfg, ctx, gitPath)
	out, _, err := g.run(dir, "version")
	if err != nil {
		return nil, err
	}
	major, minor, version, ok := gitVersion(out)
	if !ok || major < minGitMajor || (major == minGitMajor && minor < minGitMinor) {
		return none("git %s is older than %d.%d, the oldest git that parle reads a working tree with.", version, minGitMajor, minGitMinor)
	}
	nearest := nearestGitEntry(dir)
	if nearest == "" {
		return none("%s is not inside a git working tree.", showPath(dir))
	}
	// The top folder is the nearest folder that holds a .git entry. parle opens
	// it once, before git names or lists anything, and reads every file
	// through it. A folder that takes its place later is never read, and the
	// build stops when the path no longer names the folder that parle opened.
	top := physical(nearest)
	root, err := os.OpenRoot(top)
	if err != nil {
		return nil, fmt.Errorf("open the working tree %s: %w", top, err)
	}
	defer root.Close()
	rootInfo, err := root.Stat(".")
	if err != nil {
		return nil, fmt.Errorf("open the working tree %s: %w", top, err)
	}
	// fail picks the error of a build that stops: the caller's stop first,
	// then a top folder that is no longer the one parle opened, whatever git
	// made of the folder that took its place.
	fail := func(err error) (*review, error) {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if now, serr := os.Stat(top); serr != nil || !os.SameFile(rootInfo, now) {
			return nil, fmt.Errorf("the working tree %s was replaced while parle read it; ask again", top)
		}
		return nil, err
	}
	out, _, err = g.run(dir, "rev-parse", "--is-inside-work-tree", "--show-toplevel")
	cfg.hookAt("review-root-result", dir)
	status, path, complete := strings.Cut(string(out), "\n")
	// Inside .git the first answer is false even when --show-toplevel fails.
	if complete && status == "false" {
		if _, err := fail(nil); err != nil {
			return nil, err
		}
		return none("git does not count %s as part of its working tree.", showPath(dir))
	}
	if err != nil {
		return fail(err)
	}
	path, complete = strings.CutSuffix(path, "\n")
	if status != "true" || !complete || path == "" {
		return fail(fmt.Errorf("git rev-parse returned an incomplete working tree root in %s", showPath(dir)))
	}
	named := physical(path)
	if _, err := fail(nil); err != nil {
		return nil, err
	}
	if named != top {
		return none("git names %s as the top folder, and the nearest folder that holds a .git entry is %s.", showPath(named), showPath(top))
	}
	if prior != nil && string(prior.Top) != top {
		return nil, fmt.Errorf("the last ask -d of this exchange compared the working tree %s, not %s; %s",
			showPath(string(prior.Top)), showPath(top), fullHint)
	}
	if contains(cfg.StateRoot, cfg.tempDir()) {
		return nil, fmt.Errorf("the temp folder %s is inside parle's state folder %s, where retirement could remove the diff; "+
			"point TMPDIR or PARLE_STATE elsewhere in the operator setup before starting the agent", cfg.tempDir(), cfg.StateRoot)
	}
	// git runs in the top folder, so the temp folder's path must not depend
	// on the caller's folder.
	tmp, lock, err := cfg.privateTemp(diffPrefix, "the diff")
	if err != nil {
		return nil, err
	}
	// The lock goes after the folder. When the ask removes the folder of a
	// stuck build itself, the lock stays until this build or the process ends.
	defer removeTemp(tmp, lock)
	made(tmp)
	stamp, err := g.privateIndex(top, tmp)
	if err != nil {
		return fail(err)
	}

	r := &review{top: showPath(top)}
	stop := func(err error) error {
		_, err = fail(err)
		return err
	}
	choice, err := cfg.chooseBase(ctx, g, top, prior, record, stop)
	if err != nil {
		return nil, err
	}
	base, kept := choice.base, choice.kept
	r.base = choice.label
	raw, _, err := g.run(top, "diff-index", "--raw", "--no-renames", "-z", "--no-abbrev", "--ignore-submodules=all", base, "--")
	if err != nil {
		return fail(err)
	}
	changes, unmerged, err := parseRaw(raw)
	if err != nil {
		return nil, err
	}
	others, _, err := g.run(top, "ls-files", "-o", "--exclude-standard", "-z")
	if err != nil {
		return fail(err)
	}
	entries, err := g.indexEntries(top)
	if err != nil {
		return fail(err)
	}
	// git lists a staged change of an entry that it is told to skip, from the
	// index alone. parle reads no such file: the header says so.
	changes = slices.DeleteFunc(changes, func(c change) bool {
		e, ok := entries[c.path]
		return ok && e.tag != 'H'
	})
	listed := map[string]bool{}
	for _, c := range changes {
		listed[c.path] = true
	}
	for _, p := range unmerged {
		if !listed[p] {
			listed[p] = true
			r.left = append(r.left, leftOut{showPath(p), "an unmerged path"})
		}
	}
	untracked := map[string]bool{}
	for p := range strings.SplitSeq(strings.TrimSuffix(string(others), "\x00"), "\x00") {
		untracked[p] = true
		if p != "" && !listed[p] {
			listed[p] = true
			changes = append(changes, change{path: p, oldMode: modeNone, untracked: true})
		}
	}
	// A kept path that equals the base again is no change for git, and is one
	// for the reviewer, who last saw the kept copy.
	if prior != nil {
		for _, p := range prior.Paths {
			path := string(p.Path)
			e, tracked := entries[path]
			if listed[path] || (tracked && e.tag != 'H') {
				continue
			}
			listed[path] = true
			c := change{path: path, oldMode: modeNone, newMode: modeNone}
			if tracked {
				c.newMode = e.mode
			}
			changes = append(changes, c)
		}
	}
	for i, c := range changes {
		_, tracked := entries[c.path]
		changes[i].baseOnly = !tracked && !untracked[c.path]
	}
	b := &diffBuilder{cfg: cfg, ctx: ctx, root: root, tmp: tmp, review: r, prior: prior, names: map[string]bool{}, folds: cfg.foldCase || foldsCase(tmp)}
	limit := cfg.sourceLimit
	if limit == 0 {
		limit = defaultSourceLimit
	}
	b.budget = sourceBudget{limit: limit, remaining: limit}
	if prior != nil {
		if err := prior.verify(&b.budget); err != nil {
			return nil, err
		}
	}
	racy, err := b.racyChanges(entries, stamp, listed)
	if err != nil {
		return nil, err
	}
	changes = append(changes, racy...)
	// parle's own files are no part of the work, tracked or not.
	own, err := cfg.ownFolders(top)
	if err != nil {
		return nil, err
	}
	changes = slices.DeleteFunc(changes, func(c change) bool { return own.holds(filepath.Join(top, c.path)) })
	slices.SortFunc(changes, func(a, b change) int { return strings.Compare(a.path, b.path) })
	if _, err := fail(nil); err != nil {
		return nil, err
	}
	cfg.hookAt("review-listed", top)

	for _, c := range changes {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if err := b.add(g, top, c); err != nil {
			// git's own account of a failed read says more than the read's.
			if cerr := b.blobs.close(); cerr != nil {
				err = cerr
			}
			return fail(err)
		}
	}
	if _, err := fail(b.blobs.close()); err != nil {
		return nil, err
	}
	slices.SortFunc(r.left, func(a, b leftOut) int { return strings.Compare(a.path, b.path) })
	r.partial = len(r.left) > 0
	snap := &reviewedSnap{top: top, base: kept, paths: b.reviewed}
	if r.files == 0 {
		r.snap = snap
		switch {
		case len(r.left) > 0 || len(r.maskedOnly) > 0:
			r.noDiff = fmt.Sprintf("no changed file could go into a diff against %s, in the working tree %s.", r.base, r.top)
			// The work is there and the reviewer would see none of it. The
			// error names each file and its reason, as the header would.
			if cfg.Plan == "" {
				return nil, fmt.Errorf("%s; %s", strings.TrimSuffix(strings.Join(r.rows(), " "), "."), noWorkHint)
			}
		default:
			r.noDiff = fmt.Sprintf("no checked file is new or differs from %s, in the working tree %s. %s.", r.base, r.top, notChecked)
		}
		return r, nil
	}
	if r.diff, err = b.render(g); err != nil {
		return fail(err)
	}
	if _, err := fail(nil); err != nil {
		return nil, err
	}
	r.counts = maskCounts{}
	for _, m := range placeholder.FindAllSubmatch(r.diff, -1) {
		r.counts[string(m[1])]++
	}
	r.snap = snap
	return r, nil
}

// baseChoice is what an ask -d compares with. base is what git compares
// with; kept is the same as a later ask -d needs it, with "" for the empty
// tree; label names it in the header.
type baseChoice struct {
	base, kept, label string
}

// chooseBase picks the base of an ask -d: the copies that the exchange's last
// delivered ask -d kept, with their base for each other file; the commit that
// -b names; the base in the exchange's kept record, for --full; the last
// commit; or the empty tree in a repository with no commit. stop is the
// build's own stop: it puts the caller's stop and a replaced working tree
// before err, and with nil it says whether either happened.
func (cfg Config) chooseBase(ctx context.Context, g *gitRunner, top string, prior *reviewedState, record *recordBase, stop func(error) error) (baseChoice, error) {
	var c baseChoice
	emptyTree := func() error {
		out, _, err := g.run(top, "hash-object", "-t", "tree", os.DevNull)
		c.base = strings.TrimSpace(string(out))
		return err
	}
	// recorded sets the base to the one in the exchange's kept record. ok is
	// false when the ask must compare with the last commit instead: there is
	// no record, it belongs to another working tree, where its base is the
	// base of other work, or its base names no commit now.
	recorded := func() (label string, ok bool, err error) {
		if record == nil || record.top != top {
			return "", false, nil
		}
		if record.commit == "" {
			return "the empty tree", true, emptyTree()
		}
		out, status, err := g.run(top, "rev-parse", "--verify", "-q", record.commit+"^{commit}")
		if err != nil {
			// git exits with 1 for an ID that names no commit. Any other
			// failure stops the ask, so no passing fault changes the base.
			if stopped := stop(nil); stopped != nil || status != 1 {
				return "", false, err
			}
			return "", false, nil
		}
		c.base = strings.TrimSpace(string(out))
		c.kept = c.base
		return "the commit " + c.base, true, nil
	}
	if prior != nil {
		label := "the empty tree"
		if c.kept = prior.Base; c.kept == "" {
			if err := emptyTree(); err != nil {
				return c, stop(err)
			}
		} else {
			out, _, err := g.run(top, "rev-parse", "--verify", c.kept+"^{commit}")
			if err != nil {
				return c, stop(fmt.Errorf("the last ask -d of this exchange compared with %s, which names no commit now: %w; %s", c.kept, err, fullHint))
			}
			c.base = strings.TrimSpace(string(out))
			label = "the commit " + c.base
			if err := descends(ctx, g, top, c.base, stop); err != nil {
				return c, err
			}
		}
		c.label = "the copies that parle kept at this session's last ask -d, and " + label + " for each other file"
	} else if cfg.Base != "" {
		out, _, err := g.run(top, "rev-parse", "--verify", "--end-of-options", cfg.Base)
		if err == nil {
			// rev-parse can echo an exclusion such as ^HEAD as a negated ID.
			id := strings.TrimSpace(string(out))
			if _, parseErr := hex.DecodeString(id); parseErr != nil || (len(id) != sha1.Size*2 && len(id) != sha256.Size*2) {
				return c, fmt.Errorf("cannot resolve base %s to one commit; %s", showPath(cfg.Base), baseHint)
			}
			out, _, err = g.run(top, "rev-parse", "--verify", id+"^{commit}")
		}
		if err != nil {
			return c, stop(fmt.Errorf("cannot resolve base %s to a commit: %w; %s", showPath(cfg.Base), err, baseHint))
		}
		c.base = strings.TrimSpace(string(out))
		c.kept = c.base
		c.label = "the caller's chosen commit " + c.base
	} else if label, ok, err := recorded(); err != nil {
		return c, stop(err)
	} else if ok {
		if c.kept != "" {
			if err := descends(ctx, g, top, c.base, stop); err != nil {
				return c, err
			}
		}
		c.label = "the base of this session's earlier ask -d, " + label
	} else {
		out, status, err := g.run(top, "rev-parse", "--verify", "-q", "HEAD")
		c.base = strings.TrimSpace(string(out))
		switch {
		case err == nil:
			// HEAD names a commit. One that git cannot read stops the ask.
			if out, _, err = g.run(top, "rev-parse", "--verify", "HEAD^{commit}"); err != nil {
				return c, stop(err)
			}
			c.base = strings.TrimSpace(string(out))
			c.kept = c.base
			c.label = "the last commit " + c.base
		case status == 1 && c.base == "" && ctx.Err() == nil:
			// No commit yet: every file on disk is new against the empty tree.
			if err := emptyTree(); err != nil {
				return c, stop(err)
			}
			c.label = "the empty tree, since the repository has no commit"
		default:
			return c, stop(err)
		}
	}
	return c, nil
}

// descends stops an ask -d whose last commit no longer descends from base, the
// commit that the exchange's earlier ask -d compared with, as after a branch
// switch, reset or rebase. The diff would then show changes of other history
// as the caller's work. A branch with no commit stops it too, since every file
// of base would show as deleted.
func descends(ctx context.Context, g *gitRunner, top, base string, stop func(error) error) error {
	out, status, err := g.run(top, "rev-parse", "--verify", "-q", "HEAD")
	head := strings.TrimSpace(string(out))
	if err != nil {
		if status == 1 && head == "" && ctx.Err() == nil {
			return stop(fmt.Errorf("the branch has no commit, and this exchange's earlier ask -d compared with the commit %s; %s", base, orphanHint))
		}
		return stop(err)
	}
	if _, status, err = g.run(top, "merge-base", "--is-ancestor", base, head); err != nil {
		if status == 1 && ctx.Err() == nil {
			return stop(fmt.Errorf("the last commit %s does not descend from %s, the base of this exchange's earlier ask -d, "+
				"so the diff would show changes that are not your work; %s", head, base, movedHint))
		}
		return stop(err)
	}
	return nil
}

// diffBuilder gathers the masked copies of both sides of each changed file
// in a temp folder: a/ holds the stored copies, b/ the files on disk.
type diffBuilder struct {
	budget sourceBudget
	cfg    Config
	ctx    context.Context
	root   *os.Root
	tmp    string
	review *review
	blobs  *blobReader
	// prior holds the copies of the exchange's last delivered ask -d, which
	// take the base's place for their paths; nil for a full diff.
	prior *reviewedState
	// reviewed lists each path that went into the diff, with its masked copy.
	reviewed []reviewedCopy
	// names holds each name used in the temp folder, folded when folds is
	// set, so two paths never share one temp file.
	names map[string]bool
	folds bool
}

// foldsCase reports whether dir sits on a volume that folds case.
func foldsCase(dir string) bool {
	probe := filepath.Join(dir, "Probe")
	if err := os.WriteFile(probe, nil, 0o600); err != nil {
		return false
	}
	defer os.Remove(probe)
	_, err := os.Lstat(filepath.Join(dir, "probe"))
	return err == nil
}

// add reads both sides of one change and, when they differ after masking,
// writes them into the temp folder.
func (b *diffBuilder) add(g *gitRunner, top string, c change) error {
	shown := showPath(c.path)
	leave := func(reason string) error {
		b.review.left = append(b.review.left, leftOut{shown, reason})
		return nil
	}
	if strings.HasSuffix(c.path, "/") {
		return leave("a nested repository")
	}
	if b.prior != nil {
		if kept, ok := b.prior.byPath[c.path]; ok {
			return b.addKept(c, kept, leave)
		}
	}
	for _, mode := range []string{c.oldMode, c.newMode} {
		switch mode {
		case modeSymlink:
			return leave("a symlink")
		case modeGitlink:
			return leave("a submodule")
		}
	}
	var before, after []byte
	hadBefore := c.oldMode != modeNone
	if hadBefore {
		if b.blobs == nil {
			blobs, err := g.blobs(top)
			if err != nil {
				return err
			}
			b.blobs = blobs
		}
		data, reason, err := b.blobs.read(c.oldID, maxSharedFile, &b.budget)
		if err != nil {
			return err
		}
		if reason != "" {
			return leave(reason)
		}
		before = data
	}
	var executable, hasAfter bool
	var reason string
	if !c.baseOnly {
		after, executable, hasAfter, reason = b.readDisk(c.path)
		if b.budget.remaining < 0 {
			return b.budget.exceeded()
		}
	}
	if reason == belowSymlink && !c.untracked && c.newMode == modeNone {
		// git lists a file below a folder that became a symlink as deleted.
		reason, hasAfter = "", false
	}
	if reason != "" {
		return leave(reason)
	}
	oldMode, newMode := c.oldMode, c.newMode
	if !hasAfter {
		newMode = modeNone
	} else if c.untracked || newMode == modeNone {
		newMode = modeFile
		if executable {
			newMode = modeExec
		}
	}
	switch {
	case !hadBefore && !hasAfter:
		return nil
	case hadBefore && hasAfter && oldMode == newMode && bytes.Equal(before, after):
		return nil
	}
	maskedBefore, _ := maskSecrets(before)
	maskedAfter, _ := maskSecrets(after)
	if hadBefore && hasAfter && oldMode == newMode && bytes.Equal(maskedBefore, maskedAfter) {
		b.review.maskedOnly = append(b.review.maskedOnly, shown)
		return nil
	}
	return b.put(c, leave, hadBefore, hasAfter, maskedBefore, maskedAfter, oldMode, newMode)
}

// addKept is add for a path that the exchange's last delivered ask -d kept:
// the kept copy takes the base's place. The copy is masked, so a change that
// lies only inside masked values does not show here.
func (b *diffBuilder) addKept(c change, kept reviewedPath, leave func(reason string) error) error {
	switch c.newMode {
	case modeSymlink:
		return leave("a symlink")
	case modeGitlink:
		return leave("a submodule")
	}
	hadBefore := kept.Mode != ""
	before := b.prior.data[c.path]
	var after []byte
	var executable, hasAfter bool
	var reason string
	// A path that git neither tracks nor lists as untracked is gone or
	// ignored, and parle reads no ignored file.
	if !c.baseOnly {
		after, executable, hasAfter, reason = b.readDisk(c.path)
		if b.budget.remaining < 0 {
			return b.budget.exceeded()
		}
	}
	if reason == belowSymlink && !c.untracked {
		reason, hasAfter = "", false
	}
	if reason != "" {
		return leave(reason)
	}
	newMode := c.newMode
	if !hasAfter {
		newMode = modeNone
	} else if c.untracked || newMode == modeNone {
		newMode = modeFile
		if executable {
			newMode = modeExec
		}
	}
	maskedAfter, _ := maskSecrets(after)
	switch {
	case !hadBefore && !hasAfter:
		return nil
	case hadBefore && hasAfter && kept.Mode == newMode && bytes.Equal(before, maskedAfter):
		return nil
	}
	return b.put(c, leave, hadBefore, hasAfter, before, maskedAfter, kept.Mode, newMode)
}

// put writes the masked copies of one changed path into the temp folder, and
// notes the path as part of the diff.
func (b *diffBuilder) put(c change, leave func(reason string) error, hadBefore, hasAfter bool, maskedBefore, maskedAfter []byte, oldMode, newMode string) error {
	nameBytes, _ := maskSecrets([]byte(c.path))
	name := string(nameBytes)
	key := name
	if b.folds {
		key = strings.ToLower(name)
	}
	if !filepath.IsLocal(name) || b.names[key] {
		return leave("its name matches another file's in parle's temp folder")
	}
	b.names[key] = true
	if hadBefore {
		if err := b.write(filepath.Join("a", name), maskedBefore, oldMode); err != nil {
			return leave("parle could not copy it")
		}
	}
	if hasAfter {
		if err := b.write(filepath.Join("b", name), maskedAfter, newMode); err != nil {
			os.Remove(filepath.Join(b.tmp, "a", name))
			return leave("parle could not copy it")
		}
	}
	b.review.files++
	if c.untracked {
		b.review.added = append(b.review.added, showPath(c.path))
	}
	copy := reviewedCopy{path: c.path}
	if hasAfter {
		copy.mode, copy.data = newMode, maskedAfter
	}
	b.reviewed = append(b.reviewed, copy)
	return nil
}

const belowSymlink = "a folder on its path is a symlink"

// openRegular opens one regular file of the working tree. It walks down from
// the top folder through folder handles, and follows no symlink: it inspects
// each folder through its parent's handle, opens it through the same handle,
// and checks that it opened the folder it inspected. So a folder that is
// swapped meanwhile cannot lead the read to another file. present is false
// for a file that is gone. reason is set for an entry that the diff must
// leave out.
func (b *diffBuilder) openRegular(rel string) (f *os.File, info fs.FileInfo, present bool, reason string) {
	const unreadable, changed = "parle could not read it inside the working tree", "it changed while parle read the working tree"
	dir := b.root
	defer func() {
		if dir != b.root {
			dir.Close()
		}
	}()
	parts := strings.Split(rel, string(filepath.Separator))
	for _, part := range parts[:len(parts)-1] {
		inspected, err := dir.Lstat(part)
		switch {
		case errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR):
			return nil, nil, false, ""
		case err != nil:
			return nil, nil, false, unreadable
		case inspected.Mode()&fs.ModeSymlink != 0:
			return nil, nil, false, belowSymlink
		case !inspected.IsDir():
			// git lists the file below a path that a file took as deleted.
			return nil, nil, false, ""
		}
		next, err := dir.OpenRoot(part)
		if errors.Is(err, fs.ErrPermission) {
			return nil, nil, false, "parle may not read it"
		}
		if err != nil {
			return nil, nil, false, changed
		}
		opened, err := next.Stat(".")
		if dir != b.root {
			dir.Close()
		}
		dir = next
		if err != nil || !os.SameFile(inspected, opened) {
			return nil, nil, false, changed
		}
	}
	leaf := parts[len(parts)-1]
	b.cfg.hookAt("review-walk", rel)
	info, err := dir.Lstat(leaf)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
		return nil, nil, false, ""
	}
	if err != nil {
		return nil, nil, false, unreadable
	}
	switch {
	case info.Mode()&fs.ModeSymlink != 0:
		return nil, nil, false, "a symlink"
	case info.IsDir():
		// git lists the files below a folder that took a file's place.
		return nil, nil, false, ""
	case !info.Mode().IsRegular():
		return nil, nil, false, "not a regular file"
	}
	f, err = dir.OpenFile(leaf, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if errors.Is(err, fs.ErrPermission) {
		return nil, nil, false, "parle may not read it"
	}
	if err != nil {
		return nil, nil, false, unreadable
	}
	opened, err := f.Stat()
	if err == nil && b.cfg.opened != nil {
		b.cfg.opened(rel, opened)
	}
	if err != nil || !opened.Mode().IsRegular() || !os.SameFile(info, opened) {
		f.Close()
		return nil, nil, false, changed
	}
	return f, opened, true, ""
}

// readDisk reads one file of the working tree, at most the size of a shared
// file.
func (b *diffBuilder) readDisk(rel string) (data []byte, executable, present bool, reason string) {
	b.cfg.hookAt("review-read", rel)
	f, info, present, reason := b.openRegular(rel)
	if !present {
		return nil, false, false, reason
	}
	defer f.Close()
	if info.Size() > maxSharedFile {
		return nil, false, false, tooLarge
	}
	err := b.consumeDisk(f, func(r io.Reader) error {
		var err error
		data, err = io.ReadAll(io.LimitReader(r, maxSharedFile+1))
		return err
	})
	if err != nil {
		return nil, false, false, "parle could not read it"
	}
	if len(data) > maxSharedFile {
		return nil, false, false, tooLarge
	}
	return data, info.Mode()&0o100 != 0, true, ""
}

// racyChanges finds the changes that git cannot see by file status alone: a
// tracked file that changed without a new size, in the same second as the
// index recorded it, or later. git rereads such a file, which can run a
// clean filter; parle's copy of the index switches that off, so parle
// compares the bytes here itself, with no filter. stamp is the time of git's
// own index.
func (b *diffBuilder) racyChanges(entries map[string]indexEntry, stamp time.Time, listed map[string]bool) ([]change, error) {
	var found []change
	for path, e := range entries {
		if e.tag != 'H' || listed[path] || (e.mode != modeFile && e.mode != modeExec) {
			continue
		}
		if err := b.ctx.Err(); err != nil {
			return nil, err
		}
		// A first look by path tells whether the file needs a careful read.
		// A look that fails for another cause than a missing file goes on to
		// the careful read, which names the cause.
		seen, err := b.root.Lstat(path)
		if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
			continue
		}
		if err == nil && (!seen.Mode().IsRegular() || seen.ModTime().Unix() < stamp.Unix()) {
			continue
		}
		// A file that parle cannot read here may have changed. It goes on as a
		// change, and the read of both sides names it as left out.
		f, info, present, reason := b.openRegular(path)
		if !present && reason == "" {
			continue
		}
		if present {
			var id string
			err := b.consumeDisk(f, func(r io.Reader) error {
				var err error
				id, err = blobID(e.id, info.Size(), r)
				return err
			})
			f.Close()
			if b.budget.remaining < 0 {
				return nil, err
			}
			if err == nil && id == e.id {
				continue
			}
		}
		listed[path] = true
		found = append(found, change{path: path, oldMode: e.mode, newMode: e.mode, oldID: e.id})
	}
	return found, nil
}

// write puts one masked copy into the temp folder, as a new file.
func (b *diffBuilder) write(rel string, data []byte, mode string) error {
	path := filepath.Join(b.tmp, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	perm := fs.FileMode(0o600)
	if mode == modeExec {
		perm = 0o700
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		// A umask must not hide the executable bit, which the diff shows.
		err = os.Chmod(path, perm)
	}
	if err != nil {
		os.Remove(path)
		return err
	}
	b.cfg.hookAt("review-write", path)
	return nil
}

// render has git compare the two folders of masked copies. git reads no
// configuration for this call and finds no repository, so the output is in
// git's default format whatever the caller's settings are. git pairs a
// removed copy with an added one that is much like it, so a renamed file
// shows only its changed lines. Above its file limit git pairs only some
// files and says so on stderr; the diff then goes out with no pair.
func (b *diffBuilder) render(g *gitRunner) ([]byte, error) {
	pair := []string{"--find-renames"}
	if b.cfg.renameLimit > 0 {
		pair = append(pair, "-l"+strconv.Itoa(b.cfg.renameLimit))
	}
	diff, warned, err := b.compare(g, pair...)
	if err == nil && warned != "" {
		diff, warned, err = b.compare(g, "--no-renames")
	}
	// git also exits 1 when it cannot read a folder, so the diff must hold
	// each file that parle wrote, and git must report nothing. A pair holds
	// two files below one header.
	if err == nil {
		lines := append([]byte("\n"), diff...)
		if warned != "" || bytes.Count(lines, []byte("\ndiff --git "))+bytes.Count(lines, []byte("\nrename from ")) != b.review.files {
			err = errors.New("the diff does not hold each changed file")
		}
	}
	if err != nil {
		return nil, &gitError{err: err, text: fmt.Sprintf("git diff failed on parle's masked copies: %v %s", err, clip(strings.TrimSpace(warned), maxRecordedError))}
	}
	return diff, nil
}

// compare runs git diff on the two folders of masked copies, with renames
// set as the caller says. warned is each byte that git wrote to stderr.
func (b *diffBuilder) compare(g *gitRunner, renames ...string) (diff []byte, warned string, _ error) {
	for _, side := range []string{"a", "b"} {
		if err := os.MkdirAll(filepath.Join(b.tmp, side), 0o700); err != nil {
			return nil, "", err
		}
	}
	ceiling := []string{filepath.Dir(b.tmp), filepath.Dir(physical(b.tmp))}
	env := []string{
		"GIT_CONFIG_GLOBAL=" + os.DevNull, "GIT_CONFIG_SYSTEM=" + os.DevNull, "GIT_CONFIG_NOSYSTEM=1", "GIT_ATTR_NOSYSTEM=1",
		"GIT_CEILING_DIRECTORIES=" + strings.Join(ceiling, string(os.PathListSeparator)),
		// A path with a colon breaks the list above, so git is also told of a
		// repository that does not exist, and then looks for no other.
		"GIT_DIR=" + filepath.Join(b.tmp, "no-repository"),
		// The user's own attributes file could hide a file's lines as binary.
		"GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=core.attributesFile", "GIT_CONFIG_VALUE_0=" + os.DevNull,
	}
	args := append([]string{"diff", "--no-index", "--no-color", "--no-ext-diff", "--no-textconv"}, renames...)
	cmd := g.command(b.tmp, env, append(args, "--no-prefix", "a", "b")...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, "", err
	}
	if err := cmd.Start(); err != nil {
		return nil, "", fmt.Errorf("start git diff: %w", err)
	}
	limit := b.cfg.maxDiff()
	diff, readErr := io.ReadAll(io.LimitReader(out, limit+1))
	if int64(len(diff)) > limit {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return nil, "", fmt.Errorf("the diff of the working tree is above the %s limit for a shared file; "+
			"commit, stash, or ignore the work that this review does not cover", sizeLimit(limit))
	}
	err = cmd.Wait()
	// git diff --no-index exits 1 when the two sides differ.
	if exit, ok := errors.AsType[*exec.ExitError](err); ok && exit.ExitCode() == 1 {
		err = nil
	}
	if err == nil {
		err = readErr
	}
	return diff, stderr.String(), err
}

// sizeLimit prints a byte limit: whole MiB when it is one, else bytes.
func sizeLimit(n int64) string {
	if n >= 1<<20 && n%(1<<20) == 0 {
		return fmt.Sprintf("%d MiB", n>>20)
	}
	return fmt.Sprintf("%d-byte", n)
}

// ownFolders lists the folders that hold parle's own files: its state, and
// each folder that an exchange registered for requests and answers.
type ownFolders struct {
	dirs  []string
	roots []string
	// state is the state folder, whose kept copies of an ask -d are told by
	// name.
	state string
}

// ownFolders gathers parle's own folders. A folder that holds the whole
// working tree is no part of the list, since the tree is then the work. A
// folder record that cannot be read stops the build when a temp folder holds
// the tree or lies in it, since parle then cannot tell its files from the work.
func (cfg Config) ownFolders(top string) (ownFolders, error) {
	var own ownFolders
	add := func(dir string) {
		if dir = physical(dir); !below(dir, top) {
			own.dirs = append(own.dirs, dir)
		}
	}
	add(cfg.StateRoot)
	// The kept copies of an ask -d are parle's own even when the state folder
	// holds the whole tree: their record names paths unmasked. They are told
	// by name, so a record that git holds and the disk lacks stays out too,
	// and so does a whole tree that lies inside them.
	own.state = physical(cfg.StateRoot)
	near := false
	for _, r := range append(cfg.roots(), tempRoot{resolved: physical(cfg.tempDir())}) {
		near = near || below(top, r.resolved) || below(r.resolved, top)
		if !ownTemp(r.resolved, top) {
			own.roots = append(own.roots, r.resolved)
		}
	}
	entries, err := os.ReadDir(cfg.StateRoot)
	if err != nil && !errors.Is(err, fs.ErrNotExist) && near {
		return own, fmt.Errorf("read parle's state folder: %w; parle cannot tell its own folders from the work in %s", err, top)
	}
	for _, e := range entries {
		if !isCallerKey(e.Name()) || !e.IsDir() {
			continue
		}
		claims, err := readClaims(filepath.Join(cfg.StateRoot, e.Name()))
		if err != nil && near {
			return own, fmt.Errorf("%w; parle cannot tell its own folders from the work in %s", err, top)
		}
		for _, c := range claims {
			add(c.Path)
		}
	}
	return own, nil
}

// holds reports whether path, given in its physical form, lies in one of
// parle's own folders, or in a capture or diff folder that parle made
// directly below a temp folder.
func (o ownFolders) holds(path string) bool {
	if keptCopies(o.state, path) {
		return true
	}
	for _, dir := range o.dirs {
		if below(dir, path) {
			return true
		}
	}
	for _, root := range o.roots {
		if ownTemp(root, path) {
			return true
		}
	}
	return false
}

// keptCopies reports whether path is, or lies in, the kept copies of an
// ask -d, their next record, or their mark, in a caller's folder below the
// state folder. The name alone decides, with or without a file on disk, and
// in any letter case, since git may spell a folder of a volume that folds
// case in another way than parle does.
func keptCopies(state, path string) bool {
	rel, ok := belowRel(state, path)
	if !ok {
		return false
	}
	parts := strings.SplitN(rel, string(filepath.Separator), 3)
	if len(parts) < 2 || !isCallerKey(strings.ToLower(parts[0])) {
		return false
	}
	for _, name := range []string{reviewedDir, reviewedOpen, reviewedStale} {
		if strings.EqualFold(parts[1], name) {
			return true
		}
	}
	return false
}

// ownTemp reports whether path lies in a capture or diff folder that parle
// made directly below the temp folder root.
func ownTemp(root, path string) bool {
	rel, ok := belowRel(root, path)
	if !ok {
		return false
	}
	first, _, _ := strings.Cut(rel, string(filepath.Separator))
	return strings.HasPrefix(first, capturePrefix) || strings.HasPrefix(first, diffPrefix)
}
