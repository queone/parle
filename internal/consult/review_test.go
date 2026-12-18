package consult

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// fakeGit logs each git call that parle makes, can report an old version,
// hang on one subcommand, or fail a call that holds one word, and otherwise
// runs the real git.
const fakeGit = `#!/bin/sh
echo "$*" >> "$FAKE_LOG/git-calls"
[ -n "$FAKE_GIT_TRACE" ] && export GIT_TRACE="$FAKE_GIT_TRACE"
for a in "$@"; do
	[ "$a" = --is-inside-work-tree ] && [ "$FAKE_GIT_TOP" = outside ] && { echo false; exit 0; }
	[ "$a" = --show-toplevel ] && [ "$FAKE_GIT_TOP" = false-failed ] && { echo false; exit 128; }
	[ "$a" = --show-toplevel ] && [ "$FAKE_GIT_TOP" = mismatch ] && { echo true; echo /; exit 0; }
	[ "$a" = --show-toplevel ] && [ "$FAKE_GIT_TOP" = partial ] && { echo true; exit 0; }
	[ "$a" = --show-toplevel ] && [ "$FAKE_GIT_TOP" = failed ] && { echo true; echo "fatal: root lookup" >&2; exit 128; }
	[ -n "$FAKE_GIT_VERSION" ] && [ "$a" = version ] && { echo "git version $FAKE_GIT_VERSION"; exit 0; }
	[ -n "$FAKE_GIT_SLOW" ] && [ "$a" = "$FAKE_GIT_SLOW" ] && exec sleep 5
	[ -n "$FAKE_GIT_FAIL" ] && [ "$a" = "$FAKE_GIT_FAIL" ] && { echo "fatal: fake failure" >&2; exit "${FAKE_GIT_STATUS:-128}"; }
	[ -n "$FAKE_GIT_QUIET" ] && [ "$a" = "$FAKE_GIT_QUIET" ] && exit 1
	[ -n "$FAKE_GIT_NOISE" ] && [ "$a" = "$FAKE_GIT_NOISE" ] && { "%[1]s" "$@"; s=$?; echo "warning: fake noise" >&2; exit $s; }
done
exec "%[1]s" "$@"
`

// Dummy secrets in the forms that the masker knows.
var (
	dummyToken  = "ghp_" + strings.Repeat("A", 36)
	dummyToken2 = "ghp_" + strings.Repeat("B", 36)
	dummyAWS    = strings.Repeat("Q", 40)
	dummyKey    = "MIIEvQIBADANBgkqhkiG9w0BAQEFAASCBKcwggSjAgEAAoIBAQC7"
	dummyPEM    = "-----BEGIN PRIVATE KEY-----\n" + dummyKey + "\n-----END PRIVATE KEY-----\n"
)

// gitEnv is a fake environment whose work folder is a git repository with
// one commit, and whose asks build the diff.
type gitEnv struct {
	*fakeEnv
	t      *testing.T
	real   string
	stderr *bytes.Buffer
	caller Caller
}

// diffAsk is the outcome of one ask -d: the header and the diff that the
// reviewer got, when one started.
type diffAsk struct {
	err                  error
	ran                  bool
	header, body, stderr string
	diff                 string
	files                []string
	// answer is what the ask wrote to stdout.
	answer string
}

func newGitEnv(t *testing.T) *gitEnv {
	t.Helper()
	real, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git is not on PATH")
	}
	out, err := exec.Command(real, "version").Output()
	if major, minor, _, ok := gitVersion(out); err != nil || !ok || major < minGitMajor || (major == minGitMajor && minor < minGitMinor) {
		t.Skipf("git is older than %d.%d: %s", minGitMajor, minGitMinor, out)
	}
	e := newFakeEnv(t)
	if err := os.WriteFile(filepath.Join(e.bin, "git"), fmt.Appendf(nil, fakeGit, real), 0o755); err != nil {
		t.Fatal(err)
	}
	// git reads the user's own configuration from the home folder that
	// newFakeEnv gave the test.
	g := &gitEnv{fakeEnv: e, t: t, real: real, stderr: &bytes.Buffer{}, caller: mustCaller(t, "claude:d1")}
	g.cfg.Diff = true
	g.cfg.Stderr = g.stderr
	g.git("init", "-q", "-b", "main")
	g.commitAll()
	return g
}

// gitIn runs the real git in dir, as the test's own setup.
func (g *gitEnv) gitIn(dir string, args ...string) string {
	g.t.Helper()
	cmd := exec.Command(g.real, append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "protocol.file.allow=always"}, args...)...)
	cmd.Env = g.cfg.environ()
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		g.t.Fatalf("git %q: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func (g *gitEnv) git(args ...string) string {
	g.t.Helper()
	return g.gitIn(g.work, args...)
}

func (g *gitEnv) commitAll() {
	g.t.Helper()
	g.git("add", "-A")
	g.git("commit", "-q", "--allow-empty", "-m", "base")
}

// write puts content at a path below the work folder.
func (g *gitEnv) write(rel, content string) string {
	g.t.Helper()
	path := filepath.Join(g.work, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		g.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		g.t.Fatal(err)
	}
	return path
}

// ask runs one stdin-form ask of a named Codex reviewer.
func (g *gitEnv) ask(files ...string) diffAsk {
	g.t.Helper()
	return g.askCtx(context.Background(), files...)
}

func (g *gitEnv) askCtx(ctx context.Context, files ...string) diffAsk {
	g.t.Helper()
	return g.askAs(ctx, "codex", files...)
}

// askAs runs one stdin-form ask of the named reviewer.
func (g *gitEnv) askAs(ctx context.Context, reviewer string, files ...string) diffAsk {
	g.t.Helper()
	g.stderr.Reset()
	before := g.calls(reviewer)
	var out bytes.Buffer
	err := AskStream(ctx, g.cfg, g.caller, reviewer, "", []byte("Review the change.\n"), &out, files...)
	res := diffAsk{err: err, stderr: g.stderr.String(), answer: out.String()}
	if g.calls(reviewer) == before {
		return res
	}
	res.ran = true
	stdin, rerr := os.ReadFile(filepath.Join(g.log, fmt.Sprintf("%s-%d.stdin", reviewer, before)))
	if rerr != nil {
		g.t.Fatal(rerr)
	}
	res.header, res.body, _ = strings.Cut(string(stdin), "\n---\n")
	res.files = g.sawFiles(g.t, reviewer, before)
	if diff, derr := os.ReadFile(filepath.Join(g.log, fmt.Sprintf("%s-%d.staged", reviewer, before), reviewDiff)); derr == nil {
		res.diff = string(diff)
	}
	return res
}

// good fails the test unless the ask reached one reviewer.
func (a diffAsk) good(t *testing.T) diffAsk {
	t.Helper()
	if a.err != nil || !a.ran {
		t.Fatalf("ask -d: ran=%v err=%v\nstderr: %s", a.ran, a.err, a.stderr)
	}
	return a
}

// section is the part of a diff that belongs to one file.
func section(diff, path string) string {
	for part := range strings.SplitSeq("\n"+diff, "\ndiff --git ") {
		first, _, _ := strings.Cut(part, "\n")
		if strings.Contains(first, path) {
			return part
		}
	}
	return ""
}

func hasLines(text string, lines ...string) bool {
	for _, l := range lines {
		if !strings.Contains("\n"+text+"\n", "\n"+l+"\n") {
			return false
		}
	}
	return true
}

// builtRow is the first row of the header's built part.
func builtRow(header string) string {
	_, rest, ok := strings.Cut(header+"\n", headerBuilt+"\n")
	if !ok {
		return ""
	}
	row, _, _ := strings.Cut(rest, "\n")
	return row
}

func (g *gitEnv) tempFolders() []string {
	g.t.Helper()
	var found []string
	for _, pattern := range []string{"parle-capture-*", "parle-diff-*"} {
		m, err := filepath.Glob(filepath.Join(g.root, "tmp", pattern))
		if err != nil {
			g.t.Fatal(err)
		}
		found = append(found, m...)
	}
	return found
}

func TestDiffHoldsChangedDeletedAndNewFiles(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	g.write("t.txt", "one\ntwo\nthree\n")
	g.write("del.txt", "gone-1\ngone-2\n")
	g.commitAll()
	g.write("t.txt", "one\n2\nthree\n")
	os.Remove(filepath.Join(g.work, "del.txt"))
	g.write("new1.txt", "fresh-1\n")
	g.write("sub/new2.txt", "fresh-2\n")
	g.cfg.Dir = filepath.Join(g.work, "sub")
	a := g.ask().good(t)
	if !hasLines(section(a.diff, "t.txt"), "-two", "+2", " one", " three") {
		t.Errorf("the changed file's lines are not under its header:\n%s", a.diff)
	}
	if !hasLines(section(a.diff, "del.txt"), "-gone-1", "-gone-2") {
		t.Errorf("the deleted file's lines are missing:\n%s", a.diff)
	}
	if !hasLines(section(a.diff, "new1.txt"), "+fresh-1") || !hasLines(section(a.diff, "sub/new2.txt"), "+fresh-2") {
		t.Errorf("a new file's lines are missing:\n%s", a.diff)
	}
	if strings.Contains(section(a.diff, "new1.txt"), "fresh-2") {
		t.Errorf("one file's lines sit under another file's header:\n%s", a.diff)
	}
}

func TestDiffLeavesOutIgnoredFilesAndStagedOnlyLines(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	g.write(".gitignore", "*.log\n")
	g.write("keep.log", "kept-old\n")
	g.git("add", "-f", "keep.log", ".gitignore")
	g.commitAll()
	g.write(".git/info/exclude", "*.tmp\n")
	if err := os.MkdirAll(filepath.Join(g.getenv("HOME"), ".config", "git"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(g.getenv("HOME"), ".config", "git", "ignore"), []byte("*.bak\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	g.write("a.log", "ignored-by-gitignore\n")
	g.write("a.tmp", "ignored-by-exclude\n")
	g.write("a.bak", "ignored-by-user\n")
	g.write("keep.log", "kept-new\n")
	g.write("s.txt", "staged-only\n")
	g.git("add", "s.txt")
	g.write("s.txt", "on-disk\n")
	a := g.ask().good(t)
	for _, absent := range []string{"ignored-by-gitignore", "ignored-by-exclude", "ignored-by-user", "staged-only"} {
		if strings.Contains(a.diff, absent) {
			t.Errorf("the diff holds %q:\n%s", absent, a.diff)
		}
	}
	if !hasLines(section(a.diff, "s.txt"), "+on-disk") {
		t.Errorf("the staged file's lines on disk are missing:\n%s", a.diff)
	}
	if !hasLines(section(a.diff, "keep.log"), "-kept-old", "+kept-new") {
		t.Errorf("a changed tracked file that an ignore pattern matches is missing:\n%s", a.diff)
	}
}

func TestHeaderAndStderrNameTheDiff(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	g.write("t.txt", "one\n")
	g.commitAll()
	head := g.git("rev-parse", "HEAD")
	g.write("t.txt", "two\n")
	g.write("u1.txt", "u\n")
	g.write("u2.txt", "u\n")
	g.write("../note.md", "note\n")
	note := filepath.Join(g.root, "note.md")
	callsAtReport := -1
	g.cfg.Stderr = writerFunc(func(p []byte) (int, error) {
		if bytes.Contains(p, []byte("parle: attached")) {
			callsAtReport = g.calls("codex")
		}
		return g.stderr.Write(p)
	})
	a := g.ask(note).good(t)
	top := realPath(t, g.work)
	want := "- " + reviewDiff + ": the diff of 3 files in the working tree " + top + " against the last commit " + head +
		". parle did not check submodules or files that git is told to skip."
	if got := builtRow(a.header); got != want {
		t.Errorf("built row = %q, want %q", got, want)
	}
	if !slices.Contains(a.files, reviewDiff) || len(a.files) != 2 {
		t.Errorf("the reviewer's folder holds %q, want the diff beside the -f copy", a.files)
	}
	row := regexp.MustCompile(`(?m)^- ` + regexp.QuoteMeta(note) + ` -> (\S+)$`).FindStringSubmatch(a.header)
	if !strings.Contains(a.header, headerFiles+"\n- "+note+" -> ") || row == nil || g.sawContent(t, "codex", 0, row[1]) != "note\n" {
		t.Errorf("the header lost the -f list, or its row does not name the copy:\n%s", a.header)
	}
	if strings.Contains(a.header, headerPartial) || strings.Contains(a.header, headerNoFiles) {
		t.Errorf("the header holds a line that does not apply:\n%s", a.header)
	}
	// AT4: stderr names what parle attached before the reviewer starts.
	wantErr := fmt.Sprintf("parle: attached %s: the diff of 3 files in the working tree %s against the last commit %s, %d bytes; ",
		reviewDiff, top, head, len(a.diff))
	if !strings.Contains(a.stderr, wantErr) || !strings.Contains(a.stderr, "parle: new files in the diff, which git does not ignore: u1.txt, u2.txt\n") {
		t.Errorf("stderr = %q, want %q and both new files", a.stderr, wantErr)
	}
	if callsAtReport != 0 {
		t.Errorf("stderr named the diff when %d reviewer calls had started, want 0", callsAtReport)
	}

	// AT7: the diff alone is a shared file.
	g.caller = mustCaller(t, "claude:d2")
	b := g.ask().good(t)
	if strings.Contains(b.header, headerNoFiles) || strings.Contains(b.header, headerFiles) || !slices.Equal(b.files, []string{reviewDiff}) {
		t.Errorf("with the diff alone, the header or the folder is wrong: %q\n%s", b.files, b.header)
	}
}

type writerFunc func([]byte) (int, error)

func (f writerFunc) Write(p []byte) (int, error) { return f(p) }

// hideGit leaves the fake CLIs and the tools they use on PATH, and no git.
func (g *gitEnv) hideGit() {
	g.t.Helper()
	if err := os.Remove(filepath.Join(g.bin, "git")); err != nil {
		g.t.Fatal(err)
	}
	for _, tool := range []string{"sh", "ls", "grep", "cat", "find", "mkdir", "dirname", "sleep", "sort", "mv"} {
		path, err := exec.LookPath(tool)
		if err != nil {
			g.t.Fatal(err)
		}
		if err := os.Symlink(path, filepath.Join(g.bin, tool)); err != nil {
			g.t.Fatal(err)
		}
	}
	g.setenv("PATH", g.bin)
}

func TestDiffRootUnusualPath(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	root := filepath.Join(g.root, "working tree\twith\nlines\n")
	if err := os.Rename(g.work, root); err != nil {
		t.Fatal(err)
	}
	g.work = root
	g.cfg.Dir = filepath.Join(root, "subdir")
	g.write("subdir/entry", "changed bytes\n")
	r := g.ask().good(t)
	if !strings.Contains(section(r.diff, "subdir/entry"), "+changed bytes") {
		t.Fatalf("missing change in %q", r.diff)
	}
}

func TestDiffRootQueryFailures(t *testing.T) {
	t.Parallel()
	for _, mode := range []string{"partial", "failed", "cancelled", "replaced"} {
		t.Run(mode, func(t *testing.T) {
			g := newGitEnv(t)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			g.setenv("FAKE_GIT_TOP", mode)
			if mode == "cancelled" || mode == "replaced" {
				g.setenv("FAKE_GIT_TOP", "false-failed")
			}
			g.cfg.hook = func(event, _ string) {
				if event != "review-root-result" {
					return
				}
				switch mode {
				case "cancelled":
					cancel()
				case "replaced":
					if err := os.Rename(g.work, g.work+"-original"); err != nil {
						t.Fatal(err)
					}
					if err := os.Mkdir(g.work, 0700); err != nil {
						t.Fatal(err)
					}
				}
			}
			g.cfg.opened = func(name string, _ fs.FileInfo) { t.Errorf("unexpected file read: %q", name) }
			r, err := g.cfg.buildReview(ctx, nil, nil, func(string) { t.Error("created diff scratch after discovery failed") })
			want := map[string]string{
				"partial": "incomplete working tree root", "failed": "fatal: root lookup",
				"cancelled": "context canceled", "replaced": "was replaced while parle read it",
			}
			if r != nil || err == nil || !strings.Contains(err.Error(), want[mode]) {
				t.Fatalf("result %v, error %v, want %q", r, err, want[mode])
			}
		})
	}
}

// An ask -d that git cannot serve stops, unless -p names a plan: then it runs
// with no diff and tells the reviewer that it did not see all of the work.
func TestAskGoesOnWithoutADiffWhenGitCannotServe(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		setup func(g *gitEnv)
		why   string
	}{
		"outside a working tree": {func(g *gitEnv) { g.cfg.Dir = t.TempDir() }, " is not inside a git working tree."},
		"metadata directory":     {func(g *gitEnv) { g.cfg.Dir = filepath.Join(g.work, ".git") }, "as part of its working tree."},
		"bare repository with a .git entry": {func(g *gitEnv) {
			g.cfg.Dir = filepath.Join(g.t.TempDir(), ".git")
			g.gitIn(g.root, "init", "--bare", "-q", g.cfg.Dir)
			queries := 0
			g.cfg.hook = func(event, _ string) {
				if event == "review-root-result" {
					queries++
				}
			}
			g.t.Cleanup(func() {
				if queries != 3 {
					g.t.Errorf("got %d root queries, want one per ask -d", queries)
				}
			})
		}, "as part of its working tree."},
		"false status then Git failure": {func(g *gitEnv) { g.setenv("FAKE_GIT_TOP", "false-failed") }, "as part of its working tree."},
		"bare repository": {func(g *gitEnv) {
			g.cfg.Dir = t.TempDir()
			g.gitIn(g.cfg.Dir, "init", "--bare", "-q")
		}, " is not inside a git working tree."},
		"no git on PATH":        {func(g *gitEnv) { g.hideGit() }, "git is not on PATH."},
		"an old git":            {func(g *gitEnv) { g.setenv("FAKE_GIT_VERSION", "2.44.9") }, "git 2.44.9 is older than 2.45"},
		"outside git's tree":    {func(g *gitEnv) { g.setenv("FAKE_GIT_TOP", "outside") }, "as part of its working tree."},
		"mismatched top folder": {func(g *gitEnv) { g.setenv("FAKE_GIT_TOP", "mismatch") }, "git names / as the top folder"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			g := newGitEnv(t)
			g.write("t.txt", "changed\n")
			tc.setup(g)
			g.cfg.Base = "HEAD"
			if err := g.stopped(strings.TrimSuffix(tc.why, ".")); !strings.HasSuffix(err.Error(), "; "+noBaseHint) {
				t.Errorf("ask -d -b = %v, want it to end with %q", err, noBaseHint)
			}
			g.cfg.Base = ""
			g.noWork(strings.TrimSuffix(tc.why, "."))
			g.cfg.Plan = g.write("../plan.md", "The plan.\n")
			a := g.ask().good(t)
			row := builtRow(a.header)
			if !strings.HasPrefix(row, "- "+headerNoDiff) || !strings.Contains(row, tc.why) {
				t.Errorf("built row = %q, want the reason %q", row, tc.why)
			}
			if strings.Contains(a.body, changeQuestions) {
				t.Errorf("questions about a diff that is not attached: %q", a.body)
			}
			if !strings.Contains(a.stderr, "parle: "+headerNoDiff) || !strings.Contains(a.stderr, tc.why) {
				t.Errorf("stderr = %q, want the reason %q", a.stderr, tc.why)
			}
			if !strings.Contains(a.header+"\n", "\n"+headerPartial+"\n") {
				t.Errorf("the header lacks the partial-work line:\n%s", a.header)
			}
			if a.diff != "" || g.calls("codex") != 1 {
				t.Errorf("want one reviewer call and no diff: calls %d", g.calls("codex"))
			}
			g.planOnly(a)
			// The hint's own command, a plain ask with -f files, runs too.
			g.cfg.Diff, g.cfg.Full, g.cfg.Plan = false, false, ""
			g.ask(filepath.Join(g.work, "t.txt")).good(t)
		})
	}
}

func TestCleanTreeGivesItsReasonAndNoPartialLine(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"a clean tree", "a change in a skip-worktree file only"} {
		t.Run(name, func(t *testing.T) {
			g := newGitEnv(t)
			g.write("skip.txt", "old\n")
			g.commitAll()
			if name != "a clean tree" {
				g.git("update-index", "--skip-worktree", "skip.txt")
				g.write("skip.txt", "new\n")
			}
			head := g.git("rev-parse", "HEAD")
			a := g.ask().good(t)
			want := "- " + headerNoDiff + "no checked file is new or differs from the last commit " + head + ", in the working tree " +
				realPath(t, g.work) + ". parle did not check submodules or files that git is told to skip."
			if got := builtRow(a.header); got != want {
				t.Errorf("built row = %q, want %q", got, want)
			}
			if a.body != "Review the change.\n" {
				t.Errorf("unexpected change questions for a clean tree: %q", a.body)
			}
			if !strings.Contains(a.stderr, "parle: "+strings.TrimPrefix(want, "- ")+"\n") {
				t.Errorf("stderr lacks the clean-tree reason: %q", a.stderr)
			}
			if strings.Contains(a.header, headerPartial) || len(a.files) != 0 || g.calls("codex") != 1 {
				t.Errorf("a clean tree got a partial-work line, a diff, or %d reviewer calls:\n%s", g.calls("codex"), a.header)
			}
			if !strings.Contains(a.header, headerNoFiles) {
				t.Errorf("nothing was shared, and the header does not say so:\n%s", a.header)
			}
		})
	}
}

func TestStagedChangeOfASkippedFileSendsNoByteOnDisk(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	g.write("skip.txt", "old\n")
	g.write("assume.txt", "old\n")
	g.write("t.txt", "one\n")
	g.commitAll()
	g.write("skip.txt", "staged\n")
	g.write("assume.txt", "staged\n")
	g.git("add", "skip.txt", "assume.txt")
	g.git("update-index", "--skip-worktree", "skip.txt")
	g.git("update-index", "--assume-unchanged", "assume.txt")
	g.write("skip.txt", "local-bytes-1\n")
	g.write("assume.txt", "local-bytes-2\n")
	g.write("t.txt", "two\n")
	a := g.ask().good(t)
	if strings.Contains(a.diff, "local-bytes") || strings.Contains(a.diff+a.header, "skip.txt") || strings.Contains(a.diff+a.header, "assume.txt") {
		t.Errorf("the diff or the header holds a file that git is told to skip:\n%s\n%s", a.header, a.diff)
	}
	if !hasLines(section(a.diff, "t.txt"), "-one", "+two") || !strings.Contains(builtRow(a.header), "the diff of 1 file in") || !strings.Contains(builtRow(a.header), notChecked) {
		t.Errorf("the plain change is not alone in the diff:\n%s", a.header)
	}
}

//gavel:serial changes the working folder
func TestRelativeTempFolderStillServesParlesIndexCopy(t *testing.T) {
	g := newGitEnv(t)
	g.write("skip.txt", "old\n")
	g.write("sub/t.txt", "one\n")
	g.commitAll()
	g.write("skip.txt", "staged\n")
	g.git("add", "skip.txt")
	g.git("update-index", "--skip-worktree", "skip.txt")
	g.write("skip.txt", "local-bytes\n")
	g.write("sub/t.txt", "two\n")
	// TMPDIR is relative to the caller's folder, and git runs in the top one.
	// The second path climbs out of a link, into the folder above its target.
	sub := filepath.Join(g.work, "sub")
	elsewhere := filepath.Join(g.root, "elsewhere")
	for _, dir := range []string{filepath.Join(sub, "reltmp"), filepath.Join(elsewhere, "deep")} {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(filepath.Join(elsewhere, "deep"), filepath.Join(sub, "link")); err != nil {
		t.Fatal(err)
	}
	t.Chdir(sub)
	g.cfg.Dir = sub
	for tmpdir, real := range map[string]string{"reltmp": filepath.Join(sub, "reltmp"), "link" + string(filepath.Separator) + "..": elsewhere} {
		g.setenv("TMPDIR", tmpdir)
		g.caller = mustCaller(t, "claude:"+filepath.Base(real))
		a := g.ask().good(t)
		if strings.Contains(a.diff, "local-bytes") || strings.Contains(a.diff, "skip.txt") || !strings.Contains(builtRow(a.header), "the diff of 1 file in") {
			t.Errorf("TMPDIR=%s: git did not read parle's copy of the index:\n%s\n%s", tmpdir, builtRow(a.header), a.diff)
		}
		if !hasLines(section(a.diff, "sub/t.txt"), "-one", "+two") {
			t.Errorf("TMPDIR=%s: the plain change is missing:\n%s", tmpdir, a.diff)
		}
		for _, dir := range []string{real, sub} {
			if left, _ := filepath.Glob(filepath.Join(dir, "parle-*")); len(left) != 0 {
				t.Errorf("TMPDIR=%s: temp folders remain: %q", tmpdir, left)
			}
		}
	}
}

//gavel:serial changes the package variable indexDate
func TestIndexCopyMustKeepItsDate(t *testing.T) {
	g := newGitEnv(t)
	g.write("t.txt", "changed\n")
	// The copy's date stands in for one that a volume changed without an error.
	was := indexDate
	indexDate = time.Unix(315532800, 0)
	defer func() { indexDate = was }()
	g.stopped("cannot keep the date that parle gives its copy of git's index; point TMPDIR at another volume")
}

func TestUnreadableFileAsNewAsTheIndexIsNamed(t *testing.T) {
	t.Parallel()
	if os.Getuid() == 0 {
		t.Skip("root can read every file")
	}
	for name, lock := range map[string]func(file string) (string, string){
		"the file":   func(file string) (string, string) { return file, "parle may not read it" },
		"its folder": func(file string) (string, string) { return filepath.Dir(file), "parle may not read it" },
	} {
		t.Run(name, func(t *testing.T) { unreadableAsNewAsTheIndex(t, lock) })
	}
}

func unreadableAsNewAsTheIndex(t *testing.T, lock func(file string) (path, reason string)) {
	g := newGitEnv(t)
	g.git("config", "core.trustctime", "false")
	locked := g.write("d/locked.txt", "locked-old\n")
	// The file keeps the size and the time that git's index holds, so git
	// alone would have to read it to learn of a change.
	future := time.Now().Add(time.Hour).Truncate(time.Second)
	if err := os.Chtimes(locked, future, future); err != nil {
		t.Fatal(err)
	}
	g.commitAll()
	g.write("d/locked.txt", "locked-new\n")
	if err := os.Chtimes(locked, future, future); err != nil {
		t.Fatal(err)
	}
	path, reason := lock(locked)
	if err := os.Chmod(path, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(path, 0o700) })
	// With no plan, the ask stops and names the file; with one, it runs.
	g.noWork("Left out: d/locked.txt (" + reason + ")")
	g.cfg.Plan = g.write("../plan.md", "The plan.\n")
	a := g.ask()
	if a.err != nil || !a.ran {
		t.Fatalf("ask -d: ran=%v err=%v", a.ran, a.err)
	}
	if !strings.Contains(a.header, "- Left out: d/locked.txt ("+reason+").\n") || !strings.Contains(a.header+"\n", "\n"+headerPartial+"\n") {
		t.Errorf("the file that parle could not check is not named:\n%s", a.header)
	}
	g.planOnly(a)
}

func TestRepositoryWithNoCommitDiffsAgainstTheEmptyTree(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	if err := os.RemoveAll(filepath.Join(g.work, ".git")); err != nil {
		t.Fatal(err)
	}
	g.git("init", "-q", "-b", "main")
	g.write("edited.txt", "staged-bytes\n")
	g.write("gone.txt", "gone-bytes\n")
	g.git("add", "edited.txt", "gone.txt")
	g.write("edited.txt", "disk-bytes\n")
	os.Remove(filepath.Join(g.work, "gone.txt"))
	g.write("loose.txt", "loose-bytes\n")
	a := g.ask().good(t)
	if !hasLines(section(a.diff, "edited.txt"), "+disk-bytes") || !hasLines(section(a.diff, "loose.txt"), "+loose-bytes") {
		t.Errorf("the diff lacks a file's lines on disk:\n%s", a.diff)
	}
	if strings.Contains(a.diff, "staged-bytes") || strings.Contains(a.diff, "gone") {
		t.Errorf("the diff holds staged bytes that are not on disk:\n%s", a.diff)
	}
	if !strings.Contains(builtRow(a.header), "against the empty tree, since the repository has no commit.") {
		t.Errorf("built row = %q, want the empty tree as the base", builtRow(a.header))
	}
}

// registered reports whether the caller's folder record holds dir.
func (g *gitEnv) registered(dir string) bool {
	g.t.Helper()
	claims, err := readClaims(g.cfg.callerDir(g.caller))
	if err != nil {
		g.t.Fatal(err)
	}
	return slices.ContainsFunc(claims, func(c folderClaim) bool { return physical(c.Path) == physical(dir) })
}

// stopped checks an ask -d that must stop before any reviewer: no call, no
// ask counted, no temp folder, and a file-form ANSWER folder that stays
// registered.
func (g *gitEnv) stopped(want string) error {
	g.t.Helper()
	g.stderr.Reset()
	err := Ask(context.Background(), g.cfg, g.caller, "codex", "", g.request, g.answer())
	if err == nil || !strings.Contains(err.Error(), want) {
		g.t.Fatalf("ask -d = %v, want an error that holds %q", err, want)
	}
	if isLimit(err) {
		g.t.Errorf("the stop is reported as an exchange limit: %v", err)
	}
	if g.calls("codex") != 0 || g.calls("claude") != 0 {
		g.t.Error("a reviewer started")
	}
	budgetUnchanged(g.t, g.fakeEnv, g.caller)
	if left := g.tempFolders(); len(left) != 0 {
		g.t.Errorf("temp folders remain: %q", left)
	}
	if !g.registered(g.out) {
		g.t.Error("the ANSWER folder is no longer registered")
	}
	return err
}

// noWork checks that an ask -d with no plan, which could attach none of the
// work, stops before it prints what it attached, names why, and names the
// plain-ask recovery.
func (g *gitEnv) noWork(why string) error {
	g.t.Helper()
	err := g.stopped(why)
	const recovery = "; use a plain ask with selected -f files, or an excerpt of a file over 10 MiB"
	if !strings.HasPrefix(err.Error(), "parle attached no diff: ") || !strings.HasSuffix(err.Error(), recovery) {
		g.t.Errorf("ask -d = %v, want it to say that parle attached no diff and end with %q", err, recovery)
	}
	if s := g.stderr.String(); strings.Contains(s, "parle: attached") || strings.Contains(s, "parle: "+headerNoDiff) ||
		strings.Contains(s, "did not attach all") {
		g.t.Errorf("the stopped ask printed what it attached: %q", s)
	}
	return err
}

// planOnly checks that an ask -d that attached no diff sent the reviewer the
// plan of ../plan.md alone, with its bytes.
func (g *gitEnv) planOnly(a diffAsk) {
	g.t.Helper()
	if len(a.files) != 1 || !strings.HasSuffix(a.files[0], "/plan.md") ||
		g.sawContent(g.t, "codex", g.calls("codex")-1, a.files[0]) != "The plan.\n" {
		g.t.Errorf("want the plan alone, with its bytes: %q", a.files)
	}
}

func TestGitFailureStopsTheAsk(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	g.write("t.txt", "one\n")
	g.commitAll()
	g.write(".git/index", "not an index")
	// gitStopped is stopped for a git failure, which ends with the way to ask
	// without git.
	gitStopped := func(t *testing.T, g *gitEnv, want string) error {
		t.Helper()
		err := g.stopped(want)
		if !strings.HasSuffix(err.Error(), "; "+gitHint) {
			t.Errorf("ask -d = %v, want it to end with %q", err, gitHint)
		}
		return err
	}
	if err := gitStopped(t, g, "git diff-index failed in "+realPath(t, g.work)+": "); !regexp.MustCompile(`fatal: .*index file`).MatchString(err.Error()) {
		t.Errorf("the error lacks git's own words: %v", err)
	}
	// The hint's own command, a plain ask with a named file, runs.
	g.cfg.Diff = false
	if a := g.ask(filepath.Join(g.work, "t.txt")).good(t); !slices.Contains(a.files, "files/t.txt") {
		t.Errorf("the plain ask shared %q, want files/t.txt", a.files)
	}
	// A git that fails later, or in a way that looks like success, stops the
	// ask as well.
	for name, tc := range map[string]struct{ env, word, want string }{
		"version":                      {"FAKE_GIT_FAIL", "version", "git version failed in "},
		"cat-file":                     {"FAKE_GIT_FAIL", "cat-file", "git cat-file failed while it read the stored file copies: exit status 128 fatal: fake failure"},
		"a render with no file":        {"FAKE_GIT_QUIET", "--no-index", "git diff failed on parle's masked copies: the diff does not hold each changed file"},
		"a render that reports a word": {"FAKE_GIT_NOISE", "--no-index", "git diff failed on parle's masked copies: the diff does not hold each changed file warning: fake noise"},
	} {
		t.Run(name, func(t *testing.T) {
			g := newGitEnv(t)
			g.write("t.txt", "one\n")
			g.commitAll()
			g.write("t.txt", "two\n")
			g.setenv(tc.env, tc.word)
			gitStopped(t, g, tc.want)
		})
	}
	t.Run("a last commit that git cannot read", func(t *testing.T) {
		g := newGitEnv(t)
		g.write("t.txt", "one\n")
		g.commitAll()
		g.write("t.txt", "two\n")
		head := g.git("rev-parse", "HEAD")
		if err := os.Remove(filepath.Join(g.work, ".git", "objects", head[:2], head[2:])); err != nil {
			t.Fatal(err)
		}
		gitStopped(t, g, "git rev-parse failed in "+realPath(t, g.work)+": ")
	})
	t.Run("an index that is no file", func(t *testing.T) {
		g := newGitEnv(t)
		g.write("t.txt", "changed\n")
		index := filepath.Join(g.work, ".git", "index")
		os.Remove(index)
		if err := syscall.Mkfifo(index, 0o644); err != nil {
			t.Fatal(err)
		}
		g.cfg.buildLimit = 5 * time.Second
		g.stopped("read git's index: " + filepath.Join(realPath(t, g.work), ".git", "index") + " is not a regular file")
	})
}

func TestCallerBaseComparesDirectlyWithWorkingTree(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	g.git("switch", "-c", "side")
	g.write("historical", "side only "+dummyToken+"\n")
	g.commitAll()
	id := g.git("rev-parse", "HEAD")
	g.git("tag", "-a", "start", "-m", "annotated")
	g.git("switch", "main")
	g.write("committed", "committed\n")
	g.commitAll()
	g.write("staged", "staged\n")
	g.git("add", "staged")
	g.write("committed", "on disk\n")
	g.write("loose", "new "+dummyToken2+"\n")
	for _, base := range []string{"side", "start", id} {
		g.cfg.Base = base
		a := g.ask().good(t)
		if !strings.Contains(a.header, "caller's chosen commit "+id) ||
			!hasLines(a.diff, "+on disk", "+staged") || !strings.Contains(a.diff, "-side only [REDACTED:") ||
			!strings.Contains(a.diff, "+new [REDACTED:") || strings.Contains(a.diff, dummyToken) || strings.Contains(a.diff, dummyToken2) {
			t.Fatalf("base %s: header %s, diff %s", base, a.header, a.diff)
		}
	}
	g.git("symbolic-ref", "HEAD", "refs/heads/unborn")
	g.cfg.Base = id
	if !strings.Contains(g.ask().good(t).diff, "-side only") {
		t.Fatal("lost chosen base on unborn branch")
	}
}

func TestBaseRevisionFailuresAndCleanComparison(t *testing.T) {
	t.Parallel()
	for _, base := range []string{"missing", "HEAD:request.md", "HEAD^{tree}", "^HEAD"} {
		t.Run(base, func(t *testing.T) {
			g := newGitEnv(t)
			if base == "missing" {
				g.git("symbolic-ref", "HEAD", "refs/heads/unborn")
			}
			g.cfg.Base = base
			if err := g.stopped("cannot resolve base " + base); !strings.HasSuffix(err.Error(), "; "+baseHint) {
				t.Errorf("ask -d -b = %v, want it to end with %q", err, baseHint)
			}
			// The hint's own command, -b with a revision that names one commit, runs.
			g.cfg.Base = "main"
			g.ask().good(t)
		})
	}
	g := newGitEnv(t)
	g.cfg.Base = "-q"
	if a := g.ask(); a.err == nil || a.ran || !strings.Contains(a.err.Error(), "dash") {
		t.Fatalf("invalid base: %+v", a)
	}
	log := filepath.Join(g.log, "git-calls")
	if calls, _ := os.ReadFile(log); len(calls) != 0 {
		t.Fatalf("Git ran before base validation: %s", calls)
	}
	g.cfg.Base = "main"
	a := g.ask().good(t)
	if a.diff != "" || !strings.Contains(a.header, "no checked file is new or differs from the caller's chosen commit") {
		t.Fatal(a.header)
	}
	if calls, err := os.ReadFile(log); err != nil || !bytes.Contains(calls, []byte("rev-parse --verify --end-of-options main")) {
		t.Fatalf("base resolved without --end-of-options: %s, %v", calls, err)
	}
}

func TestBaseDeletionAndUntrackedReplacement(t *testing.T) {
	t.Parallel()
	for _, base := range []string{"", "HEAD"} {
		g := newGitEnv(t)
		g.write("old", dummyToken+"\n")
		g.commitAll()
		g.git("rm", "--cached", "old")
		g.write("old", "current disk marker\n")
		g.write(".git/info/exclude", "old\n")
		g.cfg.Base = base
		a := g.ask().good(t)
		if !strings.Contains(section(a.diff, "a/old"), "deleted file mode") || strings.Contains(a.diff, "current disk marker") || strings.Contains(a.diff, dummyToken) {
			t.Fatal(a.diff)
		}
		g.write(".git/info/exclude", "")
		if !hasLines(g.ask().good(t).diff, "+current disk marker") {
			t.Fatal("unignored replacement was lost")
		}
	}
}

func TestBaseCaseOnlyRename(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	g.write("Old", "before\n")
	g.commitAll()
	g.cfg.Base = g.git("rev-parse", "HEAD")
	g.git("mv", "Old", "middle")
	g.git("mv", "middle", "old")
	g.write("old", "after\n")
	g.commitAll()
	a := g.ask().good(t)
	if !strings.Contains(section(a.diff, "a/Old"), "deleted file mode") ||
		strings.Contains(section(a.diff, "a/Old"), "+after") ||
		(!strings.Contains(section(a.diff, "b/old"), "+after") && !strings.Contains(a.header, headerPartial)) {
		t.Fatal(a.header, a.diff)
	}
}

func TestBaseWithMissingPromisedObjects(t *testing.T) {
	t.Parallel()
	for _, object := range []string{"HEAD:old", "HEAD^{tree}"} {
		t.Run(object, func(t *testing.T) {
			g := newGitEnv(t)
			g.write("old", "stored content\n")
			g.write("visible", "before "+dummyToken+"\n")
			g.commitAll()
			g.cfg.Base = g.git("rev-parse", "HEAD")
			missing := g.git("rev-parse", object)
			remote := filepath.Join(t.TempDir(), "origin.git")
			g.git("clone", "--bare", "--no-local", ".", remote)
			g.gitIn(remote, "config", "uploadpack.allowFilter", "true")
			g.git("remote", "add", "origin", remote)
			g.git("config", "remote.origin.promisor", "true")
			g.write("old", "different content\n")
			g.write("visible", "after "+dummyToken2+"\n")
			g.commitAll()
			g.write(".git/info/exclude", "private\n")
			g.write("private", "ignored marker\n")
			path := filepath.Join(g.work, ".git", "objects", missing[:2], missing[2:])
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
			trace := filepath.Join(g.log, "trace")
			g.setenv("FAKE_GIT_TRACE", trace)
			if object == "HEAD^{tree}" {
				g.stopped("git diff-index failed")
			} else {
				a := g.ask().good(t)
				if !strings.Contains(a.header, "old (git lacks its stored copy)") || !strings.Contains(a.header, headerPartial) ||
					!strings.Contains(a.diff, "-before [REDACTED:") || !strings.Contains(a.diff, "+after [REDACTED:") ||
					strings.Contains(a.diff, "ignored marker") || strings.Contains(a.diff, dummyToken) || strings.Contains(a.diff, dummyToken2) {
					t.Fatal(a.header, a.diff)
				}
			}
			// The remote can supply this object when lazy fetching is enabled.
			if calls, err := os.ReadFile(trace); err != nil || bytes.Contains(calls, []byte("git fetch")) {
				t.Fatalf("unexpected fetch or missing trace: %s, %v", calls, err)
			}
			if got := g.git("cat-file", "-t", missing); got != "blob" && got != "tree" {
				t.Fatal(got)
			}
		})
	}
}

func TestAggregateSourceLimit(t *testing.T) {
	t.Parallel()
	if defaultSourceLimit != 104857600 {
		t.Fatal(defaultSourceLimit)
	}
	for _, base := range []string{"", "HEAD"} {
		g := newGitEnv(t)
		// The unchanged request is new enough to require timestamp hashing.
		request := "unchanged\n"
		path := g.write("request.md", request)
		future := time.Now().Add(time.Hour)
		if err := os.Chtimes(path, future, future); err != nil {
			t.Fatal(err)
		}
		g.write("changed", "old\n")
		g.commitAll()
		g.write("changed", "now longer\n")
		g.cfg.Base = base
		total := int64(len(request) + len("old\n") + len("now longer\n"))
		g.cfg.sourceLimit = total - 1
		g.stopped("source read limit; use a plain ask with selected -f files")
		g.cfg.sourceLimit = total
		g.ask().good(t)
	}
}

func TestSourceBudgetBoundsDiskAndBlobReads(t *testing.T) {
	t.Parallel()
	reader := strings.NewReader(strings.Repeat("x", 100))
	budget := sourceBudget{limit: 5, remaining: 5}
	if err := budget.consume(io.LimitReader(reader, 2), func(r io.Reader) error {
		_, err := io.Copy(io.Discard, r)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	err := budget.consume(reader, func(r io.Reader) error {
		_, err := io.Copy(io.Discard, r)
		return err
	})
	if err == nil || reader.Len() != 94 {
		t.Fatalf("consumed %d with limit 5: %v", 100-reader.Len(), err)
	}
	var cmds strings.Builder
	b := blobReader{in: nopWriteCloser{&cmds}, out: bufio.NewReader(strings.NewReader("abc blob 7\n"))}
	budget = sourceBudget{limit: 5, remaining: 5}
	if _, _, err := b.read("abc", maxSharedFile, &budget); err == nil || cmds.String() != "info abc\n" {
		t.Fatalf("blob read beyond budget: commands %q, err %v", cmds.String(), err)
	}
}

type nopWriteCloser struct{ io.Writer }

func (nopWriteCloser) Close() error { return nil }

func TestGrowingFileDuringTimestampCheckStopsAsk(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	// Keep the unchanged request out of the timestamp check.
	if err := os.Chtimes(g.request, indexDate, indexDate); err != nil {
		t.Fatal(err)
	}
	path := g.write("changing", "small")
	future := time.Now().Add(time.Hour)
	if err := os.Chtimes(path, future, future); err != nil {
		t.Fatal(err)
	}
	g.commitAll()
	opens := 0
	g.cfg.opened = func(rel string, _ fs.FileInfo) {
		if rel == "changing" {
			opens++
			g.write("changing", strings.Repeat("x", 2048))
		}
	}
	g.cfg.sourceLimit = 1024
	var reads bytes.Buffer
	g.cfg.diskRead = &reads
	g.stopped("source read limit")
	if opens != 1 || reads.Len() != 1025 {
		t.Fatalf("opened growing file %d times and read %d disk bytes", opens, reads.Len())
	}
}

func TestChangedTimestampCandidateChargesBothDiskReads(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	if err := os.Chtimes(g.request, indexDate, indexDate); err != nil {
		t.Fatal(err)
	}
	path := g.write("candidate", "first")
	future := time.Now().Add(time.Hour)
	if err := os.Chtimes(path, future, future); err != nil {
		t.Fatal(err)
	}
	g.commitAll()
	g.cfg.opened = func(rel string, _ fs.FileInfo) {
		if rel == "candidate" {
			g.write("candidate", "later")
		}
	}
	var reads bytes.Buffer
	g.cfg.diskRead = &reads
	// Five bytes each for hashing, the old blob, and the final disk copy.
	g.cfg.sourceLimit = 14
	g.stopped("source read limit")
	if reads.String() != "laterlater" {
		t.Fatalf("disk reads = %q", reads.String())
	}
}

func TestReplacementRefsDoNotChangeTheBase(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	g.write("t.txt", "base-line\n")
	g.commitAll()
	other := g.write("other.txt", "replaced-line\n")
	g.git("replace", g.git("rev-parse", "HEAD:t.txt"), g.git("hash-object", "-w", other))
	os.Remove(other)
	g.write("t.txt", "new-line\n")
	a := g.ask().good(t)
	if !hasLines(section(a.diff, "t.txt"), "-base-line", "+new-line") || strings.Contains(a.diff, "replaced-line") {
		t.Errorf("the diff is not against the commit that the header names:\n%s", a.diff)
	}
}

func TestTopFolderMustBeTheNearestGitEntry(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"another folder", "the parent folder"} {
		t.Run(name, func(t *testing.T) {
			g := newGitEnv(t)
			g.write("t.txt", "one\n")
			g.commitAll()
			g.write("t.txt", "two\n")
			other := filepath.Join(g.root, "other")
			outside := filepath.Join(other, "t.txt")
			if err := os.MkdirAll(other, 0o755); err != nil {
				t.Fatal(err)
			}
			worktree := other
			if name == "the parent folder" {
				worktree, outside = g.root, filepath.Join(g.root, "outside.txt")
			}
			if err := os.WriteFile(outside, []byte("outside-bytes\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			g.git("config", "core.worktree", worktree)
			opened := 0
			g.cfg.opened = func(string, fs.FileInfo) { opened++ }
			g.noWork(headerNoDiff)
			g.cfg.Plan = g.write("../plan.md", "The plan.\n")
			a := g.ask().good(t)
			if !strings.HasPrefix(builtRow(a.header), "- "+headerNoDiff) || !strings.Contains(a.header, headerPartial) {
				t.Errorf("want no diff and the partial-work line:\n%s", a.header)
			}
			g.planOnly(a)
			if opened != 0 || strings.Contains(a.header+a.diff, "outside-bytes") {
				t.Errorf("parle opened %d files of a tree that is not the checkout", opened)
			}
		})
	}
}

// marker writes a program that leaves a file when it runs, then acts as cat.
func (g *gitEnv) marker(name string) (program, mark string) {
	g.t.Helper()
	mark = filepath.Join(g.root, "ran-"+name)
	program = filepath.Join(g.root, "prog-"+name)
	if err := os.WriteFile(program, []byte("#!/bin/sh\n: > '"+mark+"'\nexec cat\n"), 0o755); err != nil {
		g.t.Fatal(err)
	}
	return program, mark
}

func TestNoConfiguredProgramRuns(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	sub := filepath.Join(g.root, "subsrc")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	g.gitIn(sub, "init", "-q", "-b", "main")
	if err := os.WriteFile(filepath.Join(sub, "s.txt"), []byte("s\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	g.gitIn(sub, "add", "-A")
	g.gitIn(sub, "commit", "-q", "-m", "sub")
	g.git("submodule", "add", "-q", sub, "sub")
	g.write(".gitattributes", "*.txt diff=conv filter=cl\n*.md filter=pr\n")
	g.write("a.txt", "a-old\n")
	g.write("b.md", "b-old\n")
	// Each file keeps the size and the time that git's index holds for it, and
	// that time is not older than the index. git then rereads the bytes to
	// learn of a change, through the clean filter.
	g.git("config", "core.trustctime", "false")
	// The time is the latest that git's index can hold, so no date of parle's
	// copy of the index is later.
	future := time.Unix(1<<32-1, 0)
	sameTime := func() {
		for _, f := range []string{"a.txt", "b.md"} {
			if err := os.Chtimes(filepath.Join(g.work, f), future, future); err != nil {
				t.Fatal(err)
			}
		}
	}
	sameTime()
	g.commitAll()

	var marks []string
	set := func(dir, key, name string) {
		program, mark := g.marker(name)
		g.gitIn(dir, "config", key, program)
		marks = append(marks, mark)
	}
	set(g.work, "core.fsmonitor", "monitor")
	set(g.work, "diff.external", "external")
	set(g.work, "diff.conv.textconv", "textconv")
	set(g.work, "filter.cl.clean", "clean")
	set(g.work, "filter.pr.process", "process")
	set(filepath.Join(g.work, "sub"), "core.fsmonitor", "sub-monitor")
	g.write("a.txt", "a-new\n")
	g.write("b.md", "b-new\n")
	sameTime()
	g.write("sub/s.txt", "dirty\n")

	a := g.ask().good(t)
	for _, mark := range marks {
		if exists(mark) {
			t.Errorf("a configured program ran: %s", filepath.Base(mark))
		}
	}
	if !hasLines(section(a.diff, "a.txt"), "-a-old", "+a-new") || !hasLines(section(a.diff, "b.md"), "-b-old", "+b-new") {
		t.Errorf("the diff lacks a changed file's lines:\n%s", a.diff)
	}
}

func TestCallersGitSettingsDoNotChangeTheDiff(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	g.write("t.txt", "above\nmine-old\nbelow\n")
	g.commitAll()
	g.write("t.txt", "above\nmine-new\nbelow\n")
	other := filepath.Join(g.root, "other")
	if err := os.MkdirAll(other, 0o755); err != nil {
		t.Fatal(err)
	}
	g.gitIn(other, "init", "-q", "-b", "main")
	if err := os.WriteFile(filepath.Join(other, "theirs.txt"), []byte("theirs\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	program, mark := g.marker("env-external")
	if err := os.WriteFile(filepath.Join(g.getenv("HOME"), ".gitconfig"), []byte("[diff]\n\tnoprefix = true\n\tcontext = 0\n[color]\n\tdiff = always\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	g.setenv("GIT_DIR", filepath.Join(other, ".git"))
	g.setenv("GIT_WORK_TREE", other)
	// The user's own attributes file would show the file as binary.
	attributes := filepath.Join(g.getenv("HOME"), ".config", "git", "attributes")
	if err := os.MkdirAll(filepath.Dir(attributes), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(attributes, []byte("*.txt -diff\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	g.setenv("GIT_CONFIG_COUNT", "2")
	g.setenv("GIT_CONFIG_KEY_0", "diff.external")
	g.setenv("GIT_CONFIG_VALUE_0", program)
	g.setenv("GIT_CONFIG_KEY_1", "diff.context")
	g.setenv("GIT_CONFIG_VALUE_1", "0")
	a := g.ask().good(t)
	if !strings.Contains(a.diff, "diff --git a/t.txt b/t.txt\n") || !hasLines(a.diff, "--- a/t.txt", "+++ b/t.txt", " above", "-mine-old", "+mine-new", " below") {
		t.Errorf("the diff is not the caller's repository in git's default format:\n%q", a.diff)
	}
	if strings.Contains(a.diff, "\x1b") || strings.Contains(a.diff, "theirs") || exists(mark) {
		t.Errorf("the caller's settings reached the diff, or a program ran:\n%q", a.diff)
	}
}

func TestRenderFindsNoRepositoryAroundTheTempFolder(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	g.write("t.txt", "above\nmine-old\nbelow\n")
	g.commitAll()
	g.write("t.txt", "above\nmine-new\nbelow\n")
	g.git("config", "diff.context", "0")
	// A colon splits git's list of folders to stop at.
	tmp := filepath.Join(g.work, "tm:p")
	if err := os.Mkdir(tmp, 0o700); err != nil {
		t.Fatal(err)
	}
	g.setenv("TMPDIR", tmp)
	a := g.ask().good(t)
	if !hasLines(section(a.diff, "t.txt"), " above", "-mine-old", "+mine-new", " below") || !strings.Contains(builtRow(a.header), "the diff of 1 file in") {
		t.Errorf("the repository's settings reached the diff:\n%s\n%s", builtRow(a.header), a.diff)
	}
}

// gitFiles reads each file below dir with its bytes and modified time.
func gitFiles(t *testing.T, dir string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		files[path] = fmt.Sprintf("%x %d", sha256.Sum256(data), info.ModTime().UnixNano())
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func TestAskLeavesGitsOwnFoldersAsTheyWere(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	g.write("t.txt", "one\n")
	g.commitAll()
	linked := filepath.Join(g.root, "linked")
	g.git("worktree", "add", "-q", "-b", "side", linked)
	dotGit := func() string {
		info, err := os.Lstat(filepath.Join(linked, ".git"))
		data, rerr := os.ReadFile(filepath.Join(linked, ".git"))
		if err != nil || rerr != nil || !info.Mode().IsRegular() {
			t.Fatalf("the linked tree's .git entry is no file: %v %v", err, rerr)
		}
		return fmt.Sprintf("%x %d", sha256.Sum256(data), info.ModTime().UnixNano())
	}
	for name, dir := range map[string]string{"the main working tree": g.work, "a linked working tree": linked} {
		t.Run(name, func(t *testing.T) {
			entry := dotGit()
			if err := os.WriteFile(filepath.Join(dir, "t.txt"), []byte("two\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "new.txt"), []byte("new\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			// A file touched after the index was written makes git want to
			// refresh the index, which a careless call would write back.
			later := time.Now().Add(time.Hour)
			os.Chtimes(filepath.Join(dir, "request.md"), later, later)
			before := gitFiles(t, filepath.Join(g.work, ".git"))
			g.cfg.Dir = dir
			g.caller = mustCaller(t, "claude:"+filepath.Base(dir))
			a := g.ask().good(t)
			if !hasLines(section(a.diff, "t.txt"), "-one", "+two") {
				t.Fatalf("no diff of the working tree:\n%s", a.diff)
			}
			after := gitFiles(t, filepath.Join(g.work, ".git"))
			if len(after) != len(before) {
				t.Errorf("git's folder holds %d files, and held %d", len(after), len(before))
			}
			for path, was := range before {
				if after[path] != was {
					t.Errorf("%s changed", path)
				}
			}
			if dotGit() != entry {
				t.Error("the linked tree's .git file changed")
			}
		})
	}
}

// secretsFixture makes changes that hold each dummy secret, and returns the
// secrets that no output may hold.
func secretsFixture(g *gitEnv) []string {
	g.t.Helper()
	g.write("sec.txt", dummyToken+"\nfirst\naws_secret_access_key = \""+dummyAWS+"\"\nplain\nlast\n")
	g.commitAll()
	g.write("sec.txt", "first\naws_secret_access_key = \""+dummyAWS+"\"\nplain changed\nlast\n")
	g.write("key.pem", dummyPEM)
	g.write(dummyToken2+".txt", "named\n")
	if err := os.Symlink("sec.txt", filepath.Join(g.work, dummyToken2+".link")); err != nil {
		g.t.Fatal(err)
	}
	return []string{dummyToken, dummyToken2, dummyAWS, dummyKey}
}

func TestDiffMasksSecretsInLinesAndNames(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	secrets := secretsFixture(g)
	var written []string
	g.cfg.hook = func(event, name string) {
		if event == "review-write" {
			data, err := os.ReadFile(name)
			if err != nil {
				t.Errorf("read %s: %v", name, err)
			}
			written = append(written, string(data), name)
		}
	}
	a := g.ask().good(t)
	holds := func(where, text string) {
		t.Helper()
		for _, s := range secrets {
			if strings.Contains(text, s) {
				t.Errorf("%s holds a dummy secret %q", where, s[:12])
			}
		}
	}
	holds("the diff", a.diff)
	holds("the header", a.header)
	holds("stderr", a.stderr)
	sec := section(a.diff, "sec.txt")
	if !hasLines(sec, "-[REDACTED:github-token]", "-plain", "+plain changed", " last") || !strings.Contains(sec, "[REDACTED:aws-secret]") {
		t.Errorf("the changed file's section is wrong:\n%s", sec)
	}
	if !strings.Contains(section(a.diff, "key.pem"), "[REDACTED:private-key]") {
		t.Errorf("the new key file is not masked:\n%s", a.diff)
	}
	// The counts are those of the diff that the reviewer got.
	tokens := strings.Count(a.diff, "[REDACTED:github-token]")
	counts := fmt.Sprintf(`"%s" (1 aws-secret, %d github-token, 1 private-key)`, reviewDiff, tokens)
	if tokens < 2 || strings.Count(a.diff, "[REDACTED:aws-secret]") != 1 || strings.Count(a.diff, "[REDACTED:private-key]") != 1 ||
		!strings.Contains(a.header, counts) || !strings.Contains(a.stderr, counts) {
		t.Errorf("the masked counts of the diff are missing or wrong, want %s:\n%s", counts, a.header)
	}

	// AT15: a secret in a name is masked wherever parle prints the name.
	if !strings.Contains(a.diff, "b/[REDACTED:github-token].txt") || !strings.Contains(a.stderr, "new files in the diff, which git does not ignore: [REDACTED:github-token].txt, key.pem") {
		t.Errorf("the changed file's name is not masked in the diff and on stderr:\n%s\n%s", a.diff, a.stderr)
	}
	leftRow := "Left out: [REDACTED:github-token].link (a symlink)."
	if !strings.Contains(a.header, "- "+leftRow+"\n") || !strings.Contains(a.stderr, "parle: "+leftRow+"\n") || strings.Contains(a.diff, ".link") {
		t.Errorf("the left-out name is not masked in the header and on stderr, or it is in the diff:\n%s", a.header)
	}

	// AT16: no unmasked byte is written anywhere, and nothing stays behind.
	if !slices.ContainsFunc(written, func(s string) bool {
		return strings.HasSuffix(s, filepath.Join(string(filepath.Separator), "a", "sec.txt"))
	}) ||
		!slices.ContainsFunc(written, func(s string) bool { return strings.HasSuffix(s, reviewDiff) }) {
		t.Fatalf("the write hook did not see the masked copies and the diff: %q", written)
	}
	holds("a temp file or its name", strings.Join(written, "\n"))
	for path, content := range snapshot(t, g.cfg.StateRoot) {
		holds("the state file "+path, content+path)
	}
	for path, content := range snapshot(t, filepath.Join(g.log, "codex-0.staged")) {
		holds("the reviewer's copy "+path, content+path)
	}
	if left := g.tempFolders(); len(left) != 0 {
		t.Errorf("temp folders remain: %q", left)
	}
}

func TestChangeInsideAMaskedValueIsNamed(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	g.write("cfg.txt", "token = "+dummyToken+"\n")
	g.commitAll()
	g.write("cfg.txt", "token = "+dummyToken2+"\n")
	// With no plan, the ask stops and names the file; with one, it runs.
	g.noWork("Changed only inside masked values, with no line in the diff: cfg.txt")
	g.cfg.Plan = g.write("../plan.md", "The plan.\n")
	a := g.ask().good(t)
	if !strings.Contains(a.header, "- Changed only inside masked values, with no line in the diff: cfg.txt.\n") {
		t.Errorf("the header does not name the file:\n%s", a.header)
	}
	if strings.Contains(a.header, "no checked file is new or differs") {
		t.Errorf("the header calls the tree clean:\n%s", a.header)
	}
	g.planOnly(a)
}

func TestDiffAboveTheLimitStopsTheAsk(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	line := strings.Repeat("x", 63) + "\n"
	for _, name := range []string{"big1.txt", "big2.txt"} {
		g.write(name, strings.Repeat(line, 6<<20/len(line)))
	}
	g.stopped("the diff of the working tree is above the 10 MiB limit for a shared file; commit, stash, or ignore")
}

func TestDiffLimitIsExact(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	g.write("t.txt", "one\n")
	g.commitAll()
	g.write("t.txt", "two\n")
	g.cfg.Full = true
	size := int64(len(g.ask().good(t).diff))
	g.cfg.diffLimit = size
	if a := g.ask().good(t); int64(len(a.diff)) != size {
		t.Errorf("a diff of exactly the limit was not staged: %d bytes, limit %d", len(a.diff), size)
	}
	g.cfg.diffLimit = size - 1
	calls := g.calls("codex")
	if a := g.ask(); a.err == nil || a.ran || g.calls("codex") != calls || !strings.Contains(a.err.Error(), "is above the") {
		t.Errorf("a diff one byte above the limit: ran=%v err=%v", a.ran, a.err)
	}
}

// bigFile makes a file one byte above the limit of a shared file.
func (g *gitEnv) bigFile(rel string) {
	g.t.Helper()
	path := g.write(rel, "big\n")
	if err := os.Truncate(path, maxSharedFile+1); err != nil {
		g.t.Fatal(err)
	}
}

func TestFileAboveTheLimitIsLeftOutAndNamed(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	g.bigFile("shrunk.bin")
	g.bigFile("deleted.bin")
	g.bigFile("unchanged.bin")
	g.write("grown.bin", "small\n")
	g.write("small.txt", "old\n")
	g.commitAll()
	g.write("shrunk.bin", "small now\n")
	os.Remove(filepath.Join(g.work, "deleted.bin"))
	g.bigFile("grown.bin")
	g.bigFile("new.bin")
	wantLeft := "Left out: deleted.bin (above 10 MiB); grown.bin (above 10 MiB); new.bin (above 10 MiB); shrunk.bin (above 10 MiB)."
	check := func(a diffAsk) {
		t.Helper()
		if !strings.Contains(a.header, "- "+wantLeft+"\n") || !strings.Contains(a.stderr, "parle: "+wantLeft+"\n") {
			t.Errorf("the large files are not named with the reason:\n%s\n%s", a.header, a.stderr)
		}
		if !strings.Contains(a.header+"\n", "\n"+headerPartial+"\n") || strings.Contains(a.header, "unchanged.bin") {
			t.Errorf("the header lacks the partial-work line, or names an unchanged file:\n%s", a.header)
		}
	}
	// With large files alone and no plan, the ask stops and names them; with
	// a plan, it runs.
	g.noWork(strings.TrimSuffix(wantLeft, "."))
	g.cfg.Plan = g.write("../plan.md", "The plan.\n")
	a := g.ask().good(t)
	check(a)
	if strings.Contains(a.header, "no checked file is new or differs") {
		t.Errorf("with large files alone, the tree is called clean:\n%s", a.header)
	}
	g.planOnly(a)
	g.cfg.Plan = ""
	g.write("small.txt", "new\n")
	b := g.ask().good(t)
	check(b)
	if !hasLines(section(b.diff, "small.txt"), "-old", "+new") || strings.Contains(b.diff, ".bin") {
		t.Errorf("the small file is not alone in the diff:\n%.400s", b.diff)
	}
}

func TestEntriesThatAreNoPlainFilesAreLeftOut(t *testing.T) {
	t.Parallel()
	if os.Getuid() == 0 {
		t.Skip("root can read every file")
	}
	g := newGitEnv(t)
	g.write("t.txt", "one\n")
	g.write("piped.txt", "was a file\n")
	if err := os.Symlink("t.txt", filepath.Join(g.work, "tracked-link")); err != nil {
		t.Fatal(err)
	}
	g.commitAll()
	g.write("t.txt", "two\n")
	fifo := filepath.Join(g.root, "fifo")
	for _, p := range []string{fifo, filepath.Join(g.work, "piped.txt")} {
		os.Remove(p)
		if err := syscall.Mkfifo(p, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	os.Remove(filepath.Join(g.work, "tracked-link"))
	for link, target := range map[string]string{"tracked-link": "request.md", "loose-link": "t.txt", "pipe-link": fifo} {
		if err := os.Symlink(target, filepath.Join(g.work, link)); err != nil {
			t.Fatal(err)
		}
	}
	g.write("nested/inner.txt", "inner-bytes\n")
	g.gitIn(filepath.Join(g.work, "nested"), "init", "-q")
	secret := g.write("locked.txt", "locked-bytes\n")
	if err := os.Chmod(secret, 0); err != nil {
		t.Fatal(err)
	}
	done := make(chan diffAsk, 1)
	go func() { done <- g.ask() }()
	var a diffAsk
	select {
	case a = <-done:
	case <-time.After(20 * time.Second):
		t.Fatal("ask -d hangs on an entry that is no plain file")
	}
	a.good(t)
	want := "Left out: locked.txt (parle may not read it); loose-link (a symlink); nested/ (a nested repository); " +
		"pipe-link (a symlink); piped.txt (not a regular file); tracked-link (a symlink)."
	if !strings.Contains(a.header, "- "+want+"\n") || !strings.Contains(a.stderr, "parle: "+want+"\n") {
		t.Errorf("the entries are not named as left out:\n%s\n%s", a.header, a.stderr)
	}
	if !strings.Contains(a.header+"\n", "\n"+headerPartial+"\n") {
		t.Errorf("the header lacks the partial-work line:\n%s", a.header)
	}
	if !hasLines(section(a.diff, "t.txt"), "+two") || strings.Contains(a.diff, "inner-bytes") || strings.Contains(a.diff, "locked-bytes") {
		t.Errorf("the diff lacks the plain change, or holds a left-out entry:\n%s", a.diff)
	}
}

func TestFolderSwappedForALinkYieldsNoOutsideByte(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	g.write("t.txt", "one\n")
	g.write("d/tracked.txt", "inside-old\n")
	g.commitAll()
	g.write("t.txt", "two\n")
	g.write("d/tracked.txt", "inside-new\n")
	g.write("d/loose.txt", "inside-loose\n")
	outside := filepath.Join(g.root, "outside")
	for _, name := range []string{"tracked.txt", "loose.txt"} {
		if err := os.MkdirAll(outside, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(outside, name), []byte("outside-"+name+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var later []string
	swapped := false
	g.cfg.hook = func(event, name string) {
		switch {
		case event == "review-listed":
			if err := os.Rename(filepath.Join(g.work, "d"), filepath.Join(g.root, "d-moved")); err != nil {
				t.Error(err)
			}
			if err := os.Symlink(outside, filepath.Join(g.work, "d")); err != nil {
				t.Error(err)
			}
			swapped = true
		case event == "review-git" && swapped:
			later = append(later, name)
		}
	}
	var opened []fs.FileInfo
	g.cfg.opened = func(_ string, info fs.FileInfo) { opened = append(opened, info) }
	a := g.ask().good(t)
	if !swapped {
		t.Fatal("the hook never swapped the folder")
	}
	want := "Left out: d/loose.txt (a folder on its path is a symlink); d/tracked.txt (a folder on its path is a symlink)."
	if !strings.Contains(a.header, "- "+want+"\n") || !strings.Contains(a.header+"\n", "\n"+headerPartial+"\n") {
		t.Errorf("the swapped files are not named as left out:\n%s", a.header)
	}
	if strings.Contains(a.diff, "outside-") || !hasLines(section(a.diff, "t.txt"), "+two") {
		t.Errorf("the diff holds a line of an outside file, or lacks the plain change:\n%s", a.diff)
	}
	for _, name := range []string{"tracked.txt", "loose.txt"} {
		out, err := os.Stat(filepath.Join(outside, name))
		if err != nil {
			t.Fatal(err)
		}
		if slices.ContainsFunc(opened, func(info fs.FileInfo) bool { return os.SameFile(info, out) }) {
			t.Errorf("parle opened the outside file %s", name)
		}
	}
	if len(opened) == 0 || len(later) == 0 {
		t.Fatalf("the hooks saw %d opened files and %d later git calls", len(opened), len(later))
	}
	for _, call := range later {
		if !strings.HasPrefix(call, "cat-file ") && !strings.HasPrefix(call, "diff --no-index ") {
			t.Errorf("after the swap, parle ran git %s", call)
		}
	}
}

func TestTreeReplacedWhileParleReadsStopsTheAsk(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	g.write("t.txt", "one\n")
	g.commitAll()
	// The outside folder is a repository with the same commit, so git serves
	// it as well as the real one.
	outside := filepath.Join(g.root, "outside")
	g.gitIn(g.root, "clone", "-q", g.work, outside)
	g.write("t.txt", "two\n")
	for _, name := range []string{"t.txt", "loose.txt"} {
		if err := os.WriteFile(filepath.Join(outside, name), []byte("outside-bytes\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	swapped := false
	g.cfg.hook = func(event, _ string) {
		if event != "review-listed" {
			return
		}
		if err := os.Rename(g.work, filepath.Join(g.root, "work-moved")); err != nil {
			t.Error(err)
		}
		if err := os.Symlink(outside, g.work); err != nil {
			t.Error(err)
		}
		swapped = true
	}
	var opened []fs.FileInfo
	g.cfg.opened = func(_ string, info fs.FileInfo) { opened = append(opened, info) }
	a := g.ask()
	if !swapped || a.err == nil || a.ran || !strings.Contains(a.err.Error(), "was replaced while parle read it; ask again") {
		t.Fatalf("ask -d = %v, ran %v, swapped %v; want a stop that names the replaced tree", a.err, a.ran, swapped)
	}
	for _, name := range []string{"t.txt", "loose.txt"} {
		out, err := os.Stat(filepath.Join(outside, name))
		if err != nil {
			t.Fatal(err)
		}
		if slices.ContainsFunc(opened, func(info fs.FileInfo) bool { return os.SameFile(info, out) }) {
			t.Errorf("parle opened the outside file %s", name)
		}
	}
	if len(opened) == 0 {
		t.Error("the hook saw no opened file")
	}
	if left := g.tempFolders(); len(left) != 0 {
		t.Errorf("temp folders remain: %q", left)
	}
}

func TestFolderSwappedAfterTheWalkDoesNotMoveTheRead(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	g.write("d/tracked.txt", "inside-old\n")
	g.write("e/tracked.txt", "other-bytes\n")
	g.commitAll()
	// The new size makes git list the file, so parle walks to it once.
	g.write("d/tracked.txt", "inside-new, and longer\n")
	swapped := false
	g.cfg.hook = func(event, name string) {
		if event != "review-walk" || name != "d/tracked.txt" || swapped {
			return
		}
		if err := os.Rename(filepath.Join(g.work, "d"), filepath.Join(g.work, "d-moved")); err != nil {
			t.Error(err)
		}
		if err := os.Symlink("e", filepath.Join(g.work, "d")); err != nil {
			t.Error(err)
		}
		swapped = true
	}
	a := g.ask().good(t)
	if !swapped {
		t.Fatal("the hook never swapped the folder")
	}
	if strings.Contains(a.diff, "other-bytes") || !hasLines(section(a.diff, "d/tracked.txt"), "-inside-old", "+inside-new, and longer") {
		t.Errorf("the read moved to the folder that the link names:\n%s", a.diff)
	}
}

func TestTrackedFolderReplacedByALinkIsADeletion(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	g.write("d/tracked.txt", "inside-old\n")
	g.write("e/tracked.txt", "other-bytes\n")
	g.commitAll()
	if err := os.RemoveAll(filepath.Join(g.work, "d")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("e", filepath.Join(g.work, "d")); err != nil {
		t.Fatal(err)
	}
	a := g.ask().good(t)
	gone := section(a.diff, "d/tracked.txt")
	if !hasLines(gone, "-inside-old") || !strings.Contains(gone, "deleted file mode") || strings.Contains(a.diff, "other-bytes") {
		t.Errorf("the file below the replaced folder is not a deletion:\n%s", a.diff)
	}
	if !strings.Contains(a.header, "- Left out: d (a symlink).\n") {
		t.Errorf("the link is not named as left out:\n%s", a.header)
	}
}

func TestNamesThatDifferOnlyInCaseShareNoTempFile(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	// Both names go into the commit by its index, since a volume that folds
	// case cannot hold both files.
	id := g.git("hash-object", "-w", "request.md")
	g.git("update-index", "--add", "--cacheinfo", "100644,"+id+",Foo")
	g.git("update-index", "--add", "--cacheinfo", "100644,"+id+",foo")
	g.git("commit", "-q", "-m", "both")
	g.cfg.foldCase = true
	a := g.ask().good(t)
	if !strings.Contains(a.header, "- Left out: foo (its name matches another file's in parle's temp folder).\n") ||
		!strings.Contains(a.header+"\n", "\n"+headerPartial+"\n") {
		t.Errorf("the second name is not left out:\n%s", a.header)
	}
	if !strings.Contains(builtRow(a.header), "the diff of 1 file in") || section(a.diff, "a/Foo") == "" || section(a.diff, "a/foo") != "" {
		t.Errorf("want one of the two files in the diff:\n%s\n%s", builtRow(a.header), a.diff)
	}
}

func TestBinaryRenamedAndExecutableFiles(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	g.write("old-name.txt", "moved-line\n")
	g.write("run.sh", "#!/bin/sh\n")
	g.commitAll()
	g.write("blob.bin", "binary-bytes\x00more\n")
	if err := os.Rename(filepath.Join(g.work, "old-name.txt"), filepath.Join(g.work, "new-name.txt")); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Join(g.work, "run.sh"), 0o755); err != nil {
		t.Fatal(err)
	}
	a := g.ask().good(t)
	bin := section(a.diff, "blob.bin")
	if !regexp.MustCompile(`(?m)^Binary files .* differ$`).MatchString(bin) || strings.Contains(a.diff, "binary-bytes") {
		t.Errorf("the binary file shows its bytes, or no binary line:\n%q", bin)
	}
	if !hasLines(section(a.diff, "old-name.txt"), "similarity index 100%", "rename from a/old-name.txt", "rename to b/new-name.txt") ||
		strings.Contains(a.diff, "moved-line") {
		t.Errorf("the rename is not one pair with no line:\n%s", a.diff)
	}
	if !hasLines(section(a.diff, "run.sh"), "old mode 100644", "new mode 100755") {
		t.Errorf("the executable bit's change is missing:\n%s", a.diff)
	}
}

func TestNamesWithLineBreaksCannotEndTheHeader(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	name := "x\n---\ny"
	g.write(name, "odd-name-line\n")
	if err := os.Symlink("request.md", filepath.Join(g.work, "l\n---\nz")); err != nil {
		t.Fatal(err)
	}
	a := g.ask().good(t)
	if !hasLines(section(a.diff, `x\n---\ny`), "+odd-name-line") {
		t.Errorf("the file is not in the diff:\n%s", a.diff)
	}
	if !strings.Contains(a.stderr, `which git does not ignore: "x\n---\ny"`+"\n") {
		t.Errorf("stderr does not quote the name:\n%s", a.stderr)
	}
	if !strings.Contains(a.header, `- Left out: "l\n---\nz" (a symlink).`+"\n") {
		t.Errorf("the header does not quote the left-out name:\n%s", a.header)
	}
	if a.body != "Review the change.\n\n\n"+wantChangeQuestions+"\n"+wantPreExisting || !rulesBeforeEnd(a.header+"\n---\n") {
		t.Errorf("the header's first --- line is not the real one: body %q", a.body)
	}
}

func TestParlesOwnFilesStayOutOfTheDiff(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	tmp := filepath.Join(g.work, "tmp")
	out := filepath.Join(tmp, "deep", "parle.x")
	if err := os.MkdirAll(out, 0o700); err != nil {
		t.Fatal(err)
	}
	g.setenv("TMPDIR", tmp)
	g.cfg.StateRoot = filepath.Join(g.work, "state")
	g.cfg.TempRoots = []string{tmp}
	request := filepath.Join(out, "request.md")
	if err := os.WriteFile(request, []byte("own-request-bytes\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	g.write("shared.md", "shared-bytes\n")
	g.write("state/tracked.txt", "state-old-bytes\n")
	g.write("tmp/parle-diff-stale/a/x.md", "stale-diff-old\n")
	g.commitAll()
	g.write("tmp/parle-diff-stale/a/x.md", "stale-diff-new\n")
	g.write("tmp/ordinary.txt", "ordinary-bytes\n")
	g.write("tmp/parle-capture-stale/files/x.md", "stale-capture-bytes\n")
	g.cfg.Diff = false
	if err := Ask(context.Background(), g.cfg, g.caller, "codex", "", request, filepath.Join(out, "answer-1.md")); err != nil {
		t.Fatal(err)
	}
	// A tracked file in one of parle's folders is no part of the work either.
	g.write("state/tracked.txt", "state-new-bytes\n")
	if err := os.WriteFile(request, []byte("own-request-changed\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	g.cfg.Diff = true
	if err := Ask(context.Background(), g.cfg, g.caller, "codex", "", request, filepath.Join(out, "answer-2.md"), "shared.md"); err != nil {
		t.Fatal(err)
	}
	diff := g.sawContent(t, "codex", 1, reviewDiff)
	if !hasLines(section(diff, "tmp/ordinary.txt"), "+ordinary-bytes") {
		t.Errorf("an ordinary new file below TMPDIR is missing:\n%s", diff)
	}
	for _, own := range []string{"state/", "parle.x", "parle-capture-", "own-request-", "codex answer", "stale-capture-bytes", "state-", "stale-diff-", "parle-diff-"} {
		if strings.Contains(diff, own) {
			t.Errorf("the diff holds parle's own file or bytes %q:\n%s", own, diff)
		}
	}
	if !strings.Contains(g.stderr.String(), "the diff of 1 file in") {
		t.Errorf("stderr = %q, want one file in the diff", g.stderr.String())
	}

	// A folder record that parle cannot read stops the ask, since parle then
	// cannot tell its own folders from the work.
	other := g.cfg.callerDir(mustCaller(t, "claude:other"))
	if err := os.MkdirAll(other, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(other, foldersFile), []byte("no record"), 0o600); err != nil {
		t.Fatal(err)
	}
	calls := g.calls("codex")
	if a := g.ask(); a.err == nil || a.ran || g.calls("codex") != calls || !strings.Contains(a.err.Error(), "parle cannot tell its own folders from the work in ") {
		t.Errorf("ask -d with an unreadable folder record = %v, ran %v; want a stop", a.err, a.ran)
	}
}

func TestRegisteredFolderThatHoldsTheTreeHidesNoWork(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"a registered folder", "a folder with the name of parle's temp folders"} {
		t.Run(name, func(t *testing.T) { treeBelowParlesFolder(t, name == "a registered folder") })
	}
}

func treeBelowParlesFolder(t *testing.T, registered bool) {
	g := newGitEnv(t)
	repo := filepath.Join(g.out, "repo")
	if !registered {
		repo = filepath.Join(g.root, "tmp", "parle-capture-kept", "repo")
	}
	if err := os.MkdirAll(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	g.gitIn(repo, "init", "-q", "-b", "main")
	for name, content := range map[string]string{"t.txt": "one\n", "new.txt": ""} {
		if err := os.WriteFile(filepath.Join(repo, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		if name == "t.txt" {
			g.gitIn(repo, "add", "-A")
			g.gitIn(repo, "commit", "-q", "-m", "base")
		}
	}
	for name, content := range map[string]string{"t.txt": "two\n", "new.txt": "fresh\n"} {
		if err := os.WriteFile(filepath.Join(repo, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	g.cfg.Dir = repo
	if err := Ask(context.Background(), g.cfg, g.caller, "codex", "", g.request, g.answer()); err != nil {
		t.Fatal(err)
	}
	if !g.registered(g.out) {
		t.Fatal("the ANSWER folder is not registered")
	}
	diff := g.sawContent(t, "codex", 0, reviewDiff)
	if !hasLines(section(diff, "t.txt"), "-one", "+two") || !hasLines(section(diff, "new.txt"), "+fresh") {
		t.Errorf("the work in a repository below a registered folder is missing:\n%s", diff)
	}
}

// gitCalls counts the git calls that parle has made.
func (g *gitEnv) gitCalls() int {
	data, _ := os.ReadFile(filepath.Join(g.log, "git-calls"))
	return strings.Count(string(data), "\n")
}

func TestRefusedAskBuildsNoDiff(t *testing.T) {
	t.Parallel()
	t.Run("the ask count is spent", func(t *testing.T) {
		g := newGitEnv(t)
		g.cfg.Asks = 1
		g.cfg.Diff = false
		g.ask().good(t)
		g.cfg.Diff = true
		a := g.ask()
		if !isLimit(a.err) || !strings.Contains(a.err.Error(), "1 of 1 asks used") || a.ran || g.gitCalls() != 0 {
			t.Errorf("ask -d = %v, ran %v, git calls %d; want the exchange limit and no git call", a.err, a.ran, g.gitCalls())
		}
	})
	t.Run("the deadline has passed with asks left", func(t *testing.T) {
		g := newGitEnv(t)
		now, set := fixedClock(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC))
		g.cfg.Now = now
		g.cfg.Diff = false
		g.ask().good(t)
		set(now().Add(DefaultWindow))
		g.cfg.Diff = true
		a := g.ask()
		if !isLimit(a.err) || !strings.Contains(a.err.Error(), "since the first ask") || a.ran || g.gitCalls() != 0 {
			t.Errorf("ask -d = %v, ran %v, git calls %d; want the deadline and no git call", a.err, a.ran, g.gitCalls())
		}
		if b := readBudget(t, g.fakeEnv, g.caller); b.Asks != 1 {
			t.Errorf("the exchange counts %d asks, want 1", b.Asks)
		}
	})
	t.Run("an ask without the option runs no git", func(t *testing.T) {
		g := newGitEnv(t)
		g.write("t.txt", "changed\n")
		g.cfg.Diff = false
		a := g.ask().good(t)
		if g.gitCalls() != 0 || strings.Contains(a.header, headerBuilt) || len(a.files) != 0 || a.header+"\n---\n" != wantHeader(g.caller) {
			t.Errorf("a plain ask ran git %d times, or its header changed:\n%s", g.gitCalls(), a.header)
		}
	})
}

func TestBuildStillRunningAtTheDeadlineEndsTheExchange(t *testing.T) {
	t.Parallel()
	for name, limit := range map[string]time.Duration{"the deadline comes first": 0, "both limits end together": 300 * time.Millisecond} {
		t.Run(name, func(t *testing.T) {
			g := newGitEnv(t)
			g.write("t.txt", "changed\n")
			g.cfg.Window = 300 * time.Millisecond
			g.cfg.buildLimit = limit
			g.cfg.hook = func(event, _ string) {
				if event == "review-read" {
					time.Sleep(600 * time.Millisecond)
				}
			}
			a := g.ask()
			if !isLimit(a.err) || a.ran || g.calls("codex") != 0 {
				t.Fatalf("ask -d = %v, ran %v; want the exchange limit and no reviewer", a.err, a.ran)
			}
			budgetUnchanged(t, g.fakeEnv, g.caller)
			if left := g.tempFolders(); len(left) != 0 {
				t.Errorf("temp folders remain: %q", left)
			}
		})
	}
}

//gavel:serial times build limits of 0.2s to 1s, which the load of parallel tests can pass
func TestBuildPastItsTimeLimitStopsTheAsk(t *testing.T) {
	t.Run("in a file read", func(t *testing.T) {
		g := newGitEnv(t)
		g.write("t.txt", "changed\n")
		g.cfg.buildLimit = 200 * time.Millisecond
		g.cfg.hook = func(event, _ string) {
			if event == "review-read" {
				time.Sleep(500 * time.Millisecond)
			}
		}
		g.stopped("building the diff of the working tree passed its 0m 0.200s limit")
	})
	t.Run("in a read that stalls with the file open", func(t *testing.T) {
		g := newGitEnv(t)
		g.write("t.txt", "changed\n")
		g.cfg.buildLimit = time.Second
		release := make(chan struct{})
		var reached atomic.Bool
		g.cfg.opened = func(string, fs.FileInfo) {
			reached.Store(true)
			<-release
		}
		// The read ends by itself only after the ask must have returned.
		late := time.AfterFunc(4*time.Second, func() { close(release) })
		start := time.Now()
		a := g.ask()
		took := time.Since(start)
		// The build is still stuck, and its temp folder is gone already.
		if left := g.tempFolders(); !reached.Load() || len(left) != 0 {
			t.Errorf("the read stalled: %v; temp folders at the stop: %q", reached.Load(), left)
		}
		if late.Stop() {
			close(release)
		}
		if a.err == nil || a.ran || isLimit(a.err) || !strings.Contains(a.err.Error(), "passed its 0m 1.000s limit") || took > 3*time.Second {
			t.Errorf("ask -d = %v after %s, ran %v; want a stop at the limit", a.err, took, a.ran)
		}
		// The stalled build ends once the read returns, and removes its folder.
		for end := time.Now().Add(5 * time.Second); len(g.tempFolders()) != 0; time.Sleep(10 * time.Millisecond) {
			if time.Now().After(end) {
				t.Fatalf("temp folders remain: %q", g.tempFolders())
			}
		}
	})
	t.Run("in a git call", func(t *testing.T) {
		g := newGitEnv(t)
		g.write("t.txt", "changed\n")
		g.cfg.buildLimit = 300 * time.Millisecond
		g.setenv("FAKE_GIT_SLOW", "ls-files")
		start := time.Now()
		g.stopped("building the diff of the working tree passed its 0m 0.300s limit")
		if took := time.Since(start); took > 4*time.Second {
			t.Errorf("the stop took %s, so git was not stopped at the limit", took)
		}
	})
	t.Run("the real limit is named to the millisecond", func(t *testing.T) {
		if got := took((Config{}).buildTimeout()); got != "1m 0.000s" {
			t.Errorf("the default limit prints as %q, want 1m 0.000s", got)
		}
	})
	t.Run("an interrupt", func(t *testing.T) {
		g := newGitEnv(t)
		g.write("t.txt", "changed\n")
		ctx, cancel := context.WithCancel(context.Background())
		g.cfg.hook = func(event, _ string) {
			if event == "review-listed" {
				cancel()
			}
		}
		a := g.askCtx(ctx)
		if a.err == nil || a.ran || isLimit(a.err) || !strings.Contains(a.err.Error(), "stopped while building the diff") {
			t.Fatalf("ask -d = %v, ran %v; want a stop while building", a.err, a.ran)
		}
		if !strings.HasSuffix(a.err.Error(), "; "+askRetry) {
			t.Errorf("ask -d = %v, want it to end with %q", a.err, askRetry)
		}
		budgetUnchanged(t, g.fakeEnv, g.caller)
		if left := g.tempFolders(); len(left) != 0 {
			t.Errorf("temp folders remain: %q", left)
		}
		// The command that the error names recovers.
		g.cfg.hook = nil
		g.ask().good(t)
	})
}

func TestDiffAskResumesAndAFallbackGetsTheSameDiff(t *testing.T) {
	t.Parallel()
	t.Run("resume", func(t *testing.T) {
		g := newGitEnv(t)
		g.write("t.txt", "changed\n")
		g.cfg.Diff = false
		g.ask().good(t)
		g.cfg.Diff = true
		a := g.ask().good(t)
		if args, _ := g.call(t, "codex", 1); !containsRun(args, "exec", "resume") || !containsRun(args, "thread-1", "-") || a.diff == "" {
			t.Errorf("the ask -d did not resume the session with a diff: %q", args)
		}
		// AT31: the next plain ask finds no diff of an earlier ask.
		g.cfg.Diff = false
		if b := g.ask().good(t); len(b.files) != 0 || strings.Contains(b.header, headerBuilt) {
			t.Errorf("a plain ask after an ask -d found %q in the reviewer's folder", b.files)
		}
	})
	t.Run("fallback", func(t *testing.T) {
		g := newGitEnv(t)
		g.write("t.txt", "one\n")
		g.commitAll()
		tracked := g.write("t.txt", "first-diff-line\n")
		g.setenv("FAKE_FAIL_CODEX", "1")
		g.setenv("FAKE_MUTATE", tracked)
		var out bytes.Buffer
		if err := AskStream(context.Background(), g.cfg, g.caller, "", "", []byte("Review the change.\n"), &out); err != nil {
			t.Fatal(err)
		}
		if got := readTrim(tracked); got != "changed" {
			t.Fatalf("the hook did not change the tracked file: %q", got)
		}
		first, second := g.sawContent(t, "codex", 0, reviewDiff), g.sawContent(t, "claude", 0, reviewDiff)
		if first != second || !hasLines(first, "+first-diff-line") {
			t.Errorf("the fallback reviewer got another diff:\n%s\n%s", first, second)
		}
		// AT34: each attempt carries the rules once, before the first --- line.
		for _, f := range []string{"codex-0.stdin", "claude-0.stdin"} {
			if stdin, _ := os.ReadFile(filepath.Join(g.log, f)); !rulesBeforeEnd(string(stdin)) || !strings.Contains(string(stdin), headerBuilt) {
				t.Errorf("%s lacks the rules or the built part", f)
			}
		}
	})
}

func TestEveryDiffRequestPassesTheHeaderCheck(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	g.cfg.Full = true
	g.write("t.txt", "changed\n")
	if err := os.Symlink("t.txt", filepath.Join(g.work, "link")); err != nil {
		t.Fatal(err)
	}
	if err := Ask(context.Background(), g.cfg, g.caller, "codex", "", g.request, g.answer()); err != nil {
		t.Fatal(err)
	}
	g.ask(filepath.Join(g.work, "request.md")).good(t)
	var valid []byte
	for i := range 2 {
		stdin, err := os.ReadFile(filepath.Join(g.log, fmt.Sprintf("codex-%d.stdin", i)))
		if err != nil {
			t.Fatal(err)
		}
		if !rulesBeforeEnd(string(stdin)) || checkHeader(stdin) != nil || !strings.Contains(string(stdin), headerBuilt+"\n- "+reviewDiff) ||
			!strings.Contains(string(stdin), "\n"+headerPartial+"\n") {
			t.Errorf("request %d is not a complete header with the built part: %v\n%s", i, checkHeader(stdin), stdin)
		}
		valid = stdin
	}
	// With a named file, no left-out entry, and a tree whose name holds an
	// arrow, the diff's row looks like one more named file.
	if err := os.Remove(filepath.Join(g.work, "link")); err != nil {
		t.Fatal(err)
	}
	g.ask(filepath.Join(g.work, "request.md")).good(t)
	plain, err := os.ReadFile(filepath.Join(g.log, "codex-2.stdin"))
	if err != nil {
		t.Fatal(err)
	}
	arrow := bytes.ReplaceAll(plain, []byte(realPath(t, g.work)), []byte("/x -> y"))
	if err := checkHeader(arrow); err != nil || bytes.Equal(arrow, plain) || bytes.Contains(arrow, []byte(headerPartial)) {
		t.Fatalf("the fixture with an arrow in the tree's name is not a complete header: %v\n%s", err, arrow)
	}
	bad := map[string][]byte{
		"no lead line":                          bytes.Replace(valid, []byte(headerBuilt+"\n"), nil, 1),
		"a lead line and no row":                bytes.Replace(valid, []byte(headerBuilt+"\n"+"- "+reviewDiff), []byte(headerBuilt+"\n"+reviewDiff), 1),
		"no lead line, and a row with an arrow": bytes.Replace(arrow, []byte(headerBuilt+"\n"), nil, 1),
	}
	for name, request := range bad {
		t.Run(name, func(t *testing.T) {
			if bytes.Equal(request, valid) || bytes.Equal(request, arrow) {
				t.Fatal("the fixture did not change the header")
			}
			e := newFakeEnv(t)
			caller := mustCaller(t, "codex:b1")
			spec := askSpec{
				ctx: context.Background(), dir: e.cfg.callerDir(caller), reviewer: "claude", request: request,
				answer:   filepath.Join(e.root, "answer.md"),
				countAsk: func() error { t.Error("the refused call counted an ask"); return nil },
			}
			ran, err := askOnce(e.cfg, caller, spec)
			if err == nil || ran || !strings.Contains(err.Error(), "this is a parle defect") || e.calls("claude") != 0 {
				t.Fatalf("askOnce = %v, %v, want a refusal as a parle defect", ran, err)
			}
		})
	}
}

func TestDiffTextNamesNoFramework(t *testing.T) {
	t.Parallel()
	word := regexp.MustCompile(frameworkWord.String() + `|\bACs?[0-9]*\b`)
	r := &review{noDiff: "x.", partial: true, maskedOnly: []string{"m"}, left: []leftOut{{"l", tooLarge}}}
	texts := append(r.rows(), (&review{diff: []byte("d"), top: "/t", base: "the last commit c"}).rows()...)
	texts = append(texts, headerBuilt, headerNoDiff, headerPartial, notChecked, noWorkHint, movedHint, orphanHint)
	// The real lines of three asks: one with a diff and a left-out entry, and
	// two that git cannot serve, one with no plan and one with a plan. The
	// test's own folder names are no part.
	g := newGitEnv(t)
	g.write("t.txt", "changed\n")
	if err := os.Symlink("t.txt", filepath.Join(g.work, "link")); err != nil {
		t.Fatal(err)
	}
	a := g.ask().good(t)
	g.cfg.Dir = t.TempDir()
	c := g.ask()
	if c.err == nil || c.ran {
		t.Fatalf("an ask -d with no diff and no plan ran: %v", c.err)
	}
	g.cfg.Plan = g.write("../plan.md", "The plan.\n")
	b := g.ask().good(t)
	if !strings.Contains(a.stderr, "parle: attached") || !strings.Contains(a.stderr, "parle: Left out: ") || !strings.Contains(b.stderr, "parle: "+headerNoDiff) {
		t.Fatalf("the asks did not print the lines to check:\n%s\n%s", a.stderr, b.stderr)
	}
	real := a.stderr + a.header + b.stderr + b.header + c.err.Error() + "\n"
	for _, dir := range []string{realPath(t, g.root), g.root, realPath(t, g.cfg.Dir), g.cfg.Dir} {
		real = strings.ReplaceAll(real, dir, "DIR")
	}
	for line := range strings.Lines(real) {
		if strings.HasPrefix(line, "parle: ") || strings.HasPrefix(line, "- ") || strings.HasPrefix(line, headerNoDiff) {
			texts = append(texts, line)
		}
	}
	for _, text := range texts {
		if m := word.FindString(text); m != "" {
			t.Errorf("%q holds the word %q", text, m)
		}
	}
}

func TestSweepKeepsTheFoldersOfARunningDiffAsk(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	g.setenv("TMPDIR", g.root)
	g.write("t.txt", "one\n")
	g.commitAll()
	g.write("t.txt", "two\n")
	signal := filepath.Join(g.root, "resume")
	g.setenv("FAKE_WAIT", signal)
	sweeper := g.cfg
	// only gives the one folder of a kind that the ask holds now.
	only := func(prefix string) string {
		found, _ := filepath.Glob(filepath.Join(g.root, prefix+"*"))
		if len(found) != 1 {
			t.Errorf("%s folders during the ask: %q", prefix, found)
			return ""
		}
		return found[0]
	}
	// The diff folder is checked while the build writes into it.
	var sawDiff atomic.Bool
	g.cfg.hook = func(event, name string) {
		if event != "review-write" || !strings.Contains(name, string(filepath.Separator)+diffPrefix) || sawDiff.Swap(true) {
			return
		}
		if dir := only(diffPrefix); dir != "" {
			keptInUse(t, sweeper, dir)
		}
	}
	done := make(chan diffAsk, 1)
	go func() { done <- g.ask() }()
	deadline := time.After(20 * time.Second)
	for !exists(filepath.Join(g.log, "codex-0.started")) {
		select {
		case a := <-done:
			t.Fatalf("the ask ended early: %v\n%s", a.err, a.stderr)
		case <-deadline:
			t.Fatal("the reviewer never started")
		case <-time.After(5 * time.Millisecond):
		}
	}
	// The capture folder holds no shared file, only the diff. It is checked
	// while the reviewer runs.
	if dir := only(capturePrefix); dir != "" {
		keptInUse(t, sweeper, dir)
	}
	if err := writeLine(signal, "resume"); err != nil {
		t.Fatal(err)
	}
	a := <-done
	if a.err != nil || !a.ran || !strings.Contains(a.diff, "+two") {
		t.Errorf("the ask: ran=%v err=%v, diff:\n%s", a.ran, a.err, a.diff)
	}
	if !sawDiff.Load() {
		t.Error("no sweep ran against the diff folder")
	}
	for _, prefix := range []string{diffPrefix, capturePrefix} {
		if left, _ := filepath.Glob(filepath.Join(g.root, prefix+"*")); len(left) != 0 {
			t.Errorf("the ask left %q", left)
		}
	}
}

func TestCallStopsWhenItCannotLockItsFolder(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	g.write("t.txt", "one\n")
	g.commitAll()
	g.write("t.txt", "two\n")
	shared := filepath.Join(g.root, "notes.md")
	if err := os.WriteFile(shared, []byte("notes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Each case fails the lock of one kind of folder: the capture of a shared
	// file, the diff folder, and the capture that an ask -d makes for its diff.
	cases := []struct {
		name, prefix string
		diff         bool
		files        []string
	}{
		{"shared file", capturePrefix, false, []string{shared}},
		{"diff folder", diffPrefix, true, nil},
		{"capture of the diff", capturePrefix, true, nil},
	}
	for _, c := range cases {
		g.cfg.Diff = c.diff
		g.cfg.tempLock = func(dir *os.File) error {
			if strings.HasPrefix(filepath.Base(dir.Name()), c.prefix) {
				return fmt.Errorf("no locks here")
			}
			return syscall.Flock(int(dir.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		}
		a := g.ask(c.files...)
		if a.err == nil || a.ran || !strings.Contains(a.err.Error(), "no locks here; point TMPDIR at another volume") {
			t.Errorf("%s: ran=%v err=%v, want a stop that names TMPDIR", c.name, a.ran, a.err)
		}
		if left := g.tempFolders(); len(left) != 0 {
			t.Errorf("%s: the stopped ask left %q", c.name, left)
		}
	}
}
