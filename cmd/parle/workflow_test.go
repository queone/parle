package main

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// workflowFakeCodex is a fake Codex reviewer that keeps a copy of what each
// call saw: the folder it runs in, which holds what parle shared, and the
// request. Its answer names the call, so no answer can pass for another. A
// copy that fails ends the call with no answer, so no partial copy passes.
const workflowFakeCodex = `#!/bin/sh
if [ "$1" = --version ]; then echo "codex-fake 1.0"; exit 0; fi
if [ "$1" = archive ]; then exit 0; fi
n=$(ls "$FAKE_LOG" | grep -c '^seen-')
seen="$FAKE_LOG/seen-$n"
mkdir -p "$seen/files" || exit 9
tar cf "$seen/copy.tar" . || exit 9
(cd "$seen/files" && tar xf "$seen/copy.tar") || exit 9
cat > "$seen/request" || exit 9
out=""; prev=""
for a in "$@"; do [ "$prev" = "-o" ] && out=$a; prev=$a; done
echo '{"type":"thread.started","thread_id":"thread-7"}'
if [ "$FAKE_FAIL" = 1 ]; then echo boom >&2; exit 3; fi
printf 'answer %s' "$n" > "$out"
`

// The blocks of questions that the guide says parle adds, in full: the plan
// questions to a first plan ask, and the change questions to each ask with a
// diff until one is answered.
var questionBlocks = map[string]string{
	"plan": "Is the scope right? What are the side effects? Does the plan cover each promise in its summary?\n" +
		"What text could be cut from the plan? Which choices in the plan did the original request not name? If the original request is missing, say so.\n" +
		"Is the plan's cost in proportion to the fault it fixes or the gain it can show? Count new files, mechanisms, runs and review rounds. " +
		"Name what a smaller plan would lose, and whether its result could be told from noise.",
	"change": "Can each test fail? Which behaviors in the diff did the original request not name? If the original request is missing, say so.",
}

// workflow runs parle commands as the guide documents them, and reads what
// the fake reviewer saw at each call.
type workflow struct {
	t    *testing.T
	e    cmdEnv
	repo string
	// calls counts the reviewer calls so far.
	calls int
}

func newWorkflow(t *testing.T) *workflow {
	t.Helper()
	e := newCmdEnv(t)
	useEnv(t, e)
	t.Setenv("CLAUDE_CODE_SESSION_ID", "w1")
	if err := os.WriteFile(filepath.Join(e.root, "bin", "codex"), []byte(workflowFakeCodex), 0o755); err != nil {
		t.Fatal(err)
	}
	// ask -d needs git 2.45 or newer. No git, or an older one, is the one
	// reason to skip; any other git failure fails the test.
	if _, err := exec.LookPath("git"); err != nil {
		t.Skipf("no git on PATH: %v", err)
	}
	var major, minor int
	version, err := exec.Command("git", "version").Output()
	if _, serr := fmt.Sscanf(string(version), "git version %d.%d", &major, &minor); err != nil || serr != nil {
		t.Fatalf("git version: %v %v %q", err, serr, version)
	}
	if major < 2 || (major == 2 && minor < 45) {
		t.Skipf("git %d.%d is older than 2.45, which ask -d needs", major, minor)
	}
	w := &workflow{t: t, e: e, repo: filepath.Join(e.root, "repo")}
	if err := os.Mkdir(w.repo, 0o755); err != nil {
		t.Fatal(err)
	}
	w.git("init", "-q", "-b", "main")
	t.Chdir(w.repo)
	return w
}

func (w *workflow) git(args ...string) string {
	w.t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
	cmd.Dir = w.repo
	out, err := cmd.CombinedOutput()
	if err != nil {
		w.t.Fatalf("git %q: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func (w *workflow) write(name, content string) {
	w.t.Helper()
	if err := os.WriteFile(filepath.Join(w.repo, name), []byte(content), 0o644); err != nil {
		w.t.Fatal(err)
	}
}

// commit commits every change and returns the new commit.
func (w *workflow) commit() string {
	w.t.Helper()
	w.git("add", "-A")
	w.git("commit", "-q", "-m", "c")
	return w.git("rev-parse", "HEAD")
}

// folder runs parle folder and writes the request in the folder it made.
func (w *workflow) folder() (dir, request string) {
	w.t.Helper()
	out, errOut, code := runParleIn(w.t, strings.NewReader(""), "folder")
	dir = strings.TrimSpace(out)
	if code != 0 || !strings.HasPrefix(filepath.Base(dir), "parle.") {
		w.t.Fatalf("parle folder = %d, stdout %q, stderr %s", code, out, errOut)
	}
	request = filepath.Join(dir, "request.md")
	if err := os.WriteFile(request, []byte("Review this.\n"), 0o600); err != nil {
		w.t.Fatal(err)
	}
	return dir, request
}

// seen is what one reviewer call received.
type seen struct {
	// files maps each shared file, by its path in the reviewer's folder, to
	// its bytes.
	files map[string]string
	// questions names the blocks of questions in the request, in order.
	questions []string
}

// ask runs one parle command that starts one reviewer call, and returns its
// exit code, its stderr, and what the reviewer saw.
func (w *workflow) ask(args ...string) (int, string, seen) {
	w.t.Helper()
	_, errOut, code := runParleIn(w.t, strings.NewReader(""), args...)
	dir := filepath.Join(w.e.log, fmt.Sprintf("seen-%d", w.calls))
	request, err := os.ReadFile(filepath.Join(dir, "request"))
	if err != nil {
		w.t.Fatalf("%q started no reviewer: exit %d, stderr %s", args, code, errOut)
	}
	w.calls++
	s := seen{files: map[string]string{}}
	root := filepath.Join(dir, "files")
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		rel, _ := filepath.Rel(root, path)
		s.files[rel] = string(data)
		return err
	})
	if err != nil {
		w.t.Fatal(err)
	}
	// Each whole block counts once for each time it appears, so a repeated
	// one shows twice. A first question with no whole block after it, as in
	// a cut or stray block, shows as part of one.
	for _, name := range []string{"plan", "change"} {
		block := questionBlocks[name]
		whole := strings.Count(string(request), block)
		for range whole {
			s.questions = append(s.questions, name)
		}
		first, _, _ := strings.Cut(block, "?")
		if strings.Count(string(request), first+"?") != whole {
			s.questions = append(s.questions, "part of "+name)
		}
	}
	return code, errOut, s
}

// answered checks that an ask exited 0 and wrote the answer of its own
// reviewer call to answer.
func (w *workflow) answered(args []string, code int, errOut, answer string) {
	w.t.Helper()
	if got := readFile(answer); code != 0 || got != fmt.Sprintf("answer %d", w.calls-1) {
		w.t.Fatalf("%q = %d, ANSWER %q, want answer %d\n%s", args, code, got, w.calls-1, errOut)
	}
}

// blobIDs are the blob IDs of an index line, which name parle's masked copies.
var blobIDs = regexp.MustCompile(`(?m)^index [0-9a-f]+\.\.[0-9a-f]+`)

// patch is a diff with ID in place of its blob IDs. Every other byte, the
// modes and hunk headers included, stays. The old side of a file header may
// read a/ or b/: parle writes b/ for a new file today, and the guide promises
// neither.
func patch(diff string) string {
	diff = blobIDs.ReplaceAllString(diff, "index ID..ID")
	var b strings.Builder
	for line := range strings.Lines(diff) {
		if rest, ok := strings.CutPrefix(line, "diff --git b/"); ok {
			line = "diff --git a/" + rest
		}
		b.WriteString(line)
	}
	return b.String()
}

// edited is the patch of a one-line file whose line changed from old to new.
func edited(file, old, new string) string {
	return "diff --git a/" + file + " b/" + file + "\nindex ID..ID 100644\n--- a/" + file + "\n+++ b/" + file +
		"\n@@ -1 +1 @@\n-" + old + "\n+" + new + "\n"
}

// added is the patch of a new one-line file.
func added(file, line string) string {
	return "diff --git a/" + file + " b/" + file + "\nnew file mode 100644\nindex ID..ID\n--- /dev/null\n+++ b/" + file +
		"\n@@ -0,0 +1 @@\n+" + line + "\n"
}

func keys(m map[string]string) []string {
	k := make([]string, 0, len(m))
	for name := range m {
		k = append(k, name)
	}
	slices.Sort(k)
	return k
}

// check compares what a reviewer call saw with the files, the diff, and the
// question blocks that the guide promises for it. An empty diff checks none.
func (w *workflow) check(step string, s seen, files []string, diff string, questions []string) {
	w.t.Helper()
	if got := keys(s.files); !slices.Equal(got, files) {
		w.t.Errorf("%s: the reviewer saw files %q, want %q", step, got, files)
	}
	if got := patch(s.files["review/changes.diff"]); diff != "" && got != diff {
		w.t.Errorf("%s: the diff is\n%s\nwant\n%s", step, got, diff)
	}
	if !slices.Equal(s.questions, questions) {
		w.t.Errorf("%s: question blocks %q, want %q", step, s.questions, questions)
	}
}

// ended runs parle end and checks that it removed the folder and counted the
// exchange's asks.
// ended runs parle end, and checks that it reports asks used and the time
// of each of the delivered asks.
func (w *workflow) ended(dir string, asks, delivered int) {
	w.t.Helper()
	out, errOut, code := runParleIn(w.t, strings.NewReader(""), "end")
	want := regexp.MustCompile(fmt.Sprintf(` and used %d asks; delivered asks took \d+m \d+\.\d{3}s(, \d+m \d+\.\d{3}s){%d}\n$`, asks, delivered-1))
	if code != 0 || exists(dir) || !want.MatchString(out) {
		w.t.Fatalf("parle end = %d, folder left %v, stdout %q, stderr %s", code, exists(dir), out, errOut)
	}
}

// The guide's workflow, run as a caller runs it, gives the reviewer what the
// guide promises at each step: the plan and its questions, the whole diff
// and the change questions until an answer, then the edits since, a revert,
// the whole change again with --full, the change against -b REV, and a plain
// ask's named file alone.
//
//gavel:serial sets PATH and other environment variables through useEnv
func TestGuideWorkflowGivesTheReviewerWhatTheGuidePromises(t *testing.T) {
	w := newWorkflow(t)
	diffOnly := []string{"review/changes.diff"}

	// The first exchange: a plan, a failed ask -d and the same ask again, an
	// edit, and a revert to the base's bytes.
	w.write("t.txt", "one\n")
	w.commit()
	w.write("t.txt", "two\n")
	dir, request := w.folder()
	plan := filepath.Join(dir, "plan.md")
	if err := os.WriteFile(plan, []byte("The plan.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	args := []string{"ask", "-p", plan, request, filepath.Join(dir, "answer-1.md")}
	code, errOut, s := w.ask(args...)
	w.answered(args, code, errOut, args[4])
	// A plan outside the working folder sits below external/, at its full path.
	staged := "external/" + strings.TrimPrefix(plan, "/")
	w.check("ask -p", s, []string{staged}, "", []string{"plan"})
	if s.files[staged] != "The plan.\n" {
		t.Errorf("ask -p: the reviewer saw the plan as %q, want its bytes", s.files[staged])
	}

	whole := edited("t.txt", "one", "two")
	t.Setenv("FAKE_FAIL", "1")
	args = []string{"ask", "-d", request, filepath.Join(dir, "answer-2.md")}
	code, errOut, failed := w.ask(args...)
	if code == 0 || exists(args[3]) {
		t.Fatalf("a failed ask -d = %d, ANSWER written %v\n%s", code, exists(args[3]), errOut)
	}
	w.check("the failed ask -d", failed, diffOnly, whole, []string{"change"})
	t.Setenv("FAKE_FAIL", "")
	code, errOut, s = w.ask(args...)
	w.answered(args, code, errOut, args[3])
	w.check("the same ask -d again", s, diffOnly, whole, []string{"change"})
	if s.files["review/changes.diff"] != failed.files["review/changes.diff"] {
		t.Errorf("the same ask -d again shared another diff:\n%s\nwant\n%s", s.files["review/changes.diff"], failed.files["review/changes.diff"])
	}

	w.write("t.txt", "three\n")
	args = []string{"ask", "-d", request, filepath.Join(dir, "answer-3.md")}
	code, errOut, s = w.ask(args...)
	w.answered(args, code, errOut, args[3])
	w.check("ask -d after an edit", s, diffOnly, edited("t.txt", "two", "three"), nil)

	w.write("t.txt", "one\n")
	args = []string{"ask", "-d", request, filepath.Join(dir, "answer-4.md")}
	code, errOut, s = w.ask(args...)
	w.answered(args, code, errOut, args[3])
	// The file is back at the base's bytes: the diff runs from the last
	// answered content to them.
	w.check("ask -d after a revert", s, diffOnly, edited("t.txt", "three", "one"), nil)
	w.ended(dir, 5, 4)

	// The second exchange: commits A and B, two changed files, a commit C on
	// top of the exchange's base, then --full, -b A, and a plain ask.
	w.write("t.txt", "a\n")
	a := w.commit()
	w.write("t.txt", "b\n")
	w.write("u.txt", "u-b\n")
	w.commit()
	w.write("t.txt", "w\n")
	w.write("u.txt", "u-w\n")
	dir, request = w.folder()
	args = []string{"ask", "-d", request, filepath.Join(dir, "answer-1.md")}
	code, errOut, s = w.ask(args...)
	w.answered(args, code, errOut, args[3])
	w.check("the second exchange's first ask -d", s, diffOnly, edited("t.txt", "b", "w")+edited("u.txt", "u-b", "u-w"), []string{"change"})

	// Commit C holds t.txt, and u.txt changes again, so the whole change
	// against B differs from a diff against C, from the edits since, and from
	// the diff that the last ask sent.
	w.git("add", "t.txt")
	w.git("commit", "-q", "-m", "c")
	w.write("u.txt", "u-w2\n")
	args = []string{"ask", "-d", "--full", request, filepath.Join(dir, "answer-2.md")}
	code, errOut, s = w.ask(args...)
	w.answered(args, code, errOut, args[4])
	w.check("ask -d --full", s, diffOnly, edited("t.txt", "b", "w")+edited("u.txt", "u-b", "u-w2"), nil)

	args = []string{"ask", "-d", "-b", a, request, filepath.Join(dir, "answer-3.md")}
	code, errOut, s = w.ask(args...)
	w.answered(args, code, errOut, args[5])
	w.check("ask -d -b A", s, diffOnly, edited("t.txt", "a", "w")+added("u.txt", "u-w2"), nil)
	if !strings.Contains(errOut, "the caller's chosen commit "+a) {
		t.Errorf("ask -d -b A: stderr does not name A %s:\n%s", a, errOut)
	}

	args = []string{"ask", "-f", "t.txt", request, filepath.Join(dir, "answer-4.md")}
	code, errOut, s = w.ask(args...)
	w.answered(args, code, errOut, args[4])
	w.check("a plain ask -f", s, []string{"files/t.txt"}, "", nil)
	if s.files["files/t.txt"] != "w\n" {
		t.Errorf("a plain ask -f shared %q, want the file's bytes", s.files["files/t.txt"])
	}
	w.ended(dir, 4, 4)
}
