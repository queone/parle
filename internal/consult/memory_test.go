package consult

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// memEnv drives the memory report of ask -d: a Claude caller whose memory
// folder is a folder of the test's own.
type memEnv struct {
	*fakeEnv
	t      *testing.T
	stderr *bytes.Buffer
	caller Caller
	// dir is the Claude memory folder that belongs to the work folder.
	dir string
}

func newMemEnv(t *testing.T) *memEnv {
	t.Helper()
	return memEnvOn(t, newFakeEnv(t))
}

// memEnvOn makes a memEnv of an environment that a test built already.
func memEnvOn(t *testing.T, e *fakeEnv) *memEnv {
	t.Helper()
	m := &memEnv{fakeEnv: e, t: t, stderr: &bytes.Buffer{}, caller: mustCaller(t, "claude:m1")}
	m.cfg.Diff = true
	m.cfg.Asks = 50
	m.cfg.Stderr = m.stderr
	m.dir = claudeDir(e.work)
	mkdirs(t, m.dir)
	return m
}

// claudeDir is the Claude memory folder for a project path, below the
// test's $CLAUDE_CONFIG_DIR.
func claudeDir(project string) string {
	return filepath.Join(physical(os.Getenv("CLAUDE_CONFIG_DIR")), "projects", projectName(physical(project)), "memory")
}

func mkdirs(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
}

// putFile writes one file, with the folders above it.
func putFile(t *testing.T, path, content string) string {
	t.Helper()
	mkdirs(t, filepath.Dir(path))
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// put writes one memory file below the Claude memory folder.
func (m *memEnv) put(rel, content string) string {
	m.t.Helper()
	return putFile(m.t, filepath.Join(m.dir, rel), content)
}

// try runs one stdin-form ask -d of the other agent type, and returns
// parle's own lines.
func (m *memEnv) try(files ...string) (string, error) {
	m.t.Helper()
	m.stderr.Reset()
	var out bytes.Buffer
	reviewer := otherType(m.caller.Type)
	err := AskStream(context.Background(), m.cfg, m.caller, reviewer, "", []byte("Review the change.\n"), &out, files...)
	if err == nil && out.String() != reviewer+" answer" {
		m.t.Fatalf("stdout = %q, want the answer alone", out.String())
	}
	return m.stderr.String(), err
}

// ask is try for an ask that must deliver its answer.
func (m *memEnv) ask() string {
	m.t.Helper()
	stderr, err := m.try()
	if err != nil {
		m.t.Fatalf("ask -d: %v\nstderr: %s", err, stderr)
	}
	return stderr
}

// memoryWords finds a line of the memory report by the words that each kind
// holds. A path that holds "memory" is no match.
var memoryWords = regexp.MustCompile(`memory (files?|folder|record|report)\b`)

// memoryLines are the lines of the memory report in parle's stderr.
func memoryLines(stderr string) []string {
	var lines []string
	for line := range strings.SplitSeq(strings.TrimSuffix(stderr, "\n"), "\n") {
		if memoryWords.MatchString(line) || strings.HasPrefix(line, "parle:   ") {
			lines = append(lines, line)
		}
	}
	return lines
}

// listed are the memory files that stderr names, each on a line of its own.
func listed(stderr string) []string {
	var names []string
	for _, line := range memoryLines(stderr) {
		if name, ok := strings.CutPrefix(line, "parle:   "); ok {
			names = append(names, name)
		}
	}
	return names
}

func (m *memEnv) recordPath() string { return filepath.Join(m.cfg.StateRoot, memoryRecordFile) }

// record reads the saved record, which must be a valid one.
func (m *memEnv) record() memoryRecord {
	m.t.Helper()
	rec, _, state := loadMemoryRecord(m.recordPath())
	if state != recordRead {
		m.t.Fatalf("no valid record at %s: %q", m.recordPath(), m.recordBytes())
	}
	return rec
}

func (m *memEnv) recordBytes() string {
	data, err := os.ReadFile(m.recordPath())
	if err != nil {
		return "<" + err.Error() + ">"
	}
	return string(data)
}

func wantListed(t *testing.T, stderr string, want ...string) {
	t.Helper()
	if got := listed(stderr); !slices.Equal(got, want) {
		t.Errorf("listed %q, want %q\nstderr: %s", got, want, stderr)
	}
}

func entryOf(t *testing.T, path string) memoryEntry {
	t.Helper()
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	return memoryEntry{Size: info.Size(), Modified: info.ModTime().UnixNano()}
}

func skipAsRoot(t *testing.T) {
	t.Helper()
	if os.Getuid() == 0 {
		t.Skip("root reads every folder")
	}
}

const nameEach = "name each one in your report to your user"

//gavel:serial sets PATH and other environment variables through newMemEnv
func TestFirstAskListsEachMemoryFile(t *testing.T) {
	m := newMemEnv(t)
	m.put("MEMORY.md", "index-bytes\n")
	m.put("notes/user.md", "note-bytes\n")
	stderr := m.ask()
	want := []string{
		"parle: 2 memory files are new or changed in " + m.dir + "; " + nameEach,
		"parle:   MEMORY.md",
		"parle:   notes/user.md",
	}
	if got := memoryLines(stderr); !slices.Equal(got, want) {
		t.Errorf("memory lines = %q, want %q", got, want)
	}
}

//gavel:serial sets PATH and other environment variables through newMemEnv
func TestMemoryLinesGoToStderrAfterTheReviewerLine(t *testing.T) {
	m := newMemEnv(t)
	m.put("MEMORY.md", "secret-memory-bytes\n")
	check := func(name, stderr string) {
		t.Helper()
		if strings.Contains(stderr, "secret-memory-bytes") || strings.Contains(stderr, "more-bytes") {
			t.Errorf("%s: stderr holds a memory file's content: %s", name, stderr)
		}
		answered, first := strings.Index(stderr, "parle: answered by codex"), strings.Index(stderr, "memory file")
		if answered < 0 || first < answered {
			t.Errorf("%s: the memory lines do not follow the line that names the reviewer: %s", name, stderr)
		}
	}
	// try fails the test when stdout holds more than the answer.
	check("the stdin form", m.ask())
	m.put("second.md", "more-bytes\n")
	m.stderr.Reset()
	answer := m.answer()
	if err := Ask(context.Background(), m.cfg, m.caller, "codex", "", m.request, answer); err != nil {
		t.Fatal(err)
	}
	check("the file form", m.stderr.String())
	wantListed(t, m.stderr.String(), "second.md")
	if got, err := os.ReadFile(answer); err != nil || string(got) != "codex answer" {
		t.Errorf("ANSWER = %q, %v; want the answer alone", got, err)
	}
}

//gavel:serial sets PATH and other environment variables through newMemEnv
func TestRecordHoldsEachFilesSizeAndTime(t *testing.T) {
	for _, form := range []string{"ANSWER", "stdout"} {
		t.Run(form, func(t *testing.T) {
			m := newMemEnv(t)
			a, b := m.put("MEMORY.md", "index\n"), m.put("deep/er/note.md", "a longer note\n")
			if form == "stdout" {
				m.ask()
			} else if err := Ask(context.Background(), m.cfg, m.caller, "codex", "", m.request, m.answer()); err != nil {
				t.Fatal(err)
			}
			info, err := os.Stat(m.recordPath())
			if err != nil || info.Mode().Perm() != 0o600 {
				t.Fatalf("record mode = %v, %v; want 0600", info, err)
			}
			var raw struct {
				Version int `json:"version"`
			}
			if err := json.Unmarshal([]byte(m.recordBytes()), &raw); err != nil || raw.Version != 1 {
				t.Errorf("record version = %d, %v; want 1", raw.Version, err)
			}
			want := map[string]memoryEntry{"MEMORY.md": entryOf(t, a), "deep/er/note.md": entryOf(t, b)}
			got := m.record().Folders[m.dir]
			if len(got) != 2 || got["MEMORY.md"] != want["MEMORY.md"] || got["deep/er/note.md"] != want["deep/er/note.md"] {
				t.Errorf("record entries = %v, want %v", got, want)
			}
			if want["MEMORY.md"].Size != 6 || want["MEMORY.md"].Modified == 0 {
				t.Errorf("entry = %+v, want the size 6 and a time", want["MEMORY.md"])
			}
			// A record that others can read is made private again, also
			// when the list is the same.
			if err := os.Chmod(m.recordPath(), 0o644); err != nil {
				t.Fatal(err)
			}
			m.ask()
			if info, err := os.Stat(m.recordPath()); err != nil || info.Mode().Perm() != 0o600 {
				t.Errorf("record mode after the next ask = %v, %v; want 0600", info, err)
			}
		})
	}
}

//gavel:serial sets PATH and other environment variables through newMemEnv
func TestUnchangedMemoryIsListedOnce(t *testing.T) {
	m := newMemEnv(t)
	m.put("MEMORY.md", "index\n")
	m.ask()
	none := []string{"parle: no memory file is new or changed in " + m.dir}
	if got := memoryLines(m.ask()); !slices.Equal(got, none) {
		t.Errorf("the next ask of the exchange printed %q, want %q", got, none)
	}
	m.cfg.Stdout = io.Discard
	if err := End(m.cfg, m.caller, false); err != nil {
		t.Fatal(err)
	}
	if got := memoryLines(m.ask()); !slices.Equal(got, none) {
		t.Errorf("the first ask of a new exchange printed %q, want %q", got, none)
	}
}

//gavel:serial sets PATH and other environment variables through newMemEnv
func TestSizeTimeAndNewFilesAreListed(t *testing.T) {
	m := newMemEnv(t)
	size, touched := m.put("size.md", "four"), m.put("time.md", "same-bytes")
	m.put("same.md", "untouched")
	m.ask()
	before := entryOf(t, size)
	old := time.Unix(0, before.Modified)
	putFile(t, size, "four-and-more")
	if err := os.Chtimes(size, old, old); err != nil {
		t.Fatal(err)
	}
	if got := entryOf(t, size); got.Modified != before.Modified || got.Size == before.Size {
		t.Fatalf("fixture: size.md is %+v, was %+v; want a new size and the old time", got, before)
	}
	later := old.Add(time.Hour)
	if err := os.Chtimes(touched, later, later); err != nil {
		t.Fatal(err)
	}
	m.put("new.md", "new")
	wantListed(t, m.ask(), "new.md", "size.md", "time.md")
}

//gavel:serial sets PATH and other environment variables through newMemEnv
func TestRemovedFileThatReturnsIsListed(t *testing.T) {
	m := newMemEnv(t)
	path := m.put("gone.md", "same-bytes")
	m.put("stays.md", "x")
	m.ask()
	before := entryOf(t, path)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	wantListed(t, m.ask())
	putFile(t, path, "same-bytes")
	old := time.Unix(0, before.Modified)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}
	if entryOf(t, path) != before {
		t.Fatalf("fixture: the file did not return with its old size and time")
	}
	wantListed(t, m.ask(), "gone.md")

	// So is each file of a memory folder that was gone during an ask.
	stays := entryOf(t, filepath.Join(m.dir, "stays.md"))
	if err := os.Rename(m.dir, m.dir+".away"); err != nil {
		t.Fatal(err)
	}
	wantListed(t, m.ask())
	if err := os.Rename(m.dir+".away", m.dir); err != nil {
		t.Fatal(err)
	}
	if entryOf(t, path) != before || entryOf(t, filepath.Join(m.dir, "stays.md")) != stays {
		t.Fatalf("fixture: the folder's files did not return with their old sizes and times")
	}
	wantListed(t, m.ask(), "gone.md", "stays.md")
}

//gavel:serial sets PATH and other environment variables through newMemEnv
func TestChangeDuringTheReviewIsListedByTheNextAsk(t *testing.T) {
	m := newMemEnv(t)
	path := m.put("MEMORY.md", "the first bytes of the index\n")
	m.ask()
	// The fake reviewer rewrites the file while it runs.
	t.Setenv("FAKE_MUTATE", path)
	wantListed(t, m.ask())
	t.Setenv("FAKE_MUTATE", "")
	if readTrim(path) != "changed" {
		t.Fatal("fixture: the reviewer did not change the file")
	}
	wantListed(t, m.ask(), "MEMORY.md")
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("stdout is closed") }

//gavel:serial sets PATH and other environment variables through newMemEnv
func TestFailedAskListsTheFilesAndKeepsTheRecord(t *testing.T) {
	m := newMemEnv(t)
	path := m.put("MEMORY.md", "one\n")
	m.ask()
	saved := m.recordBytes()
	putFile(t, path, "one and two\n")
	check := func(name string, err error, want string) {
		t.Helper()
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: err = %v, want %q", name, err, want)
		}
		if !strings.Contains(m.stderr.String(), "parle: answered by codex") == (want != "codex stopped with status 3") {
			t.Errorf("%s: the reviewer's line is where it should not be: %s", name, m.stderr.String())
		}
		wantListed(t, m.stderr.String(), "MEMORY.md")
		if got := m.recordBytes(); got != saved {
			t.Errorf("%s: the record changed:\n%s", name, got)
		}
	}
	t.Setenv("FAKE_FAIL_CODEX", "1")
	_, err := m.try()
	check("a reviewer that fails", err, "codex stopped with status 3")
	t.Setenv("FAKE_FAIL_CODEX", "")

	failing := m.cfg
	failing.write = func(*os.File, []byte) error { return errors.New("disk full") }
	m.stderr.Reset()
	err = Ask(context.Background(), failing, m.caller, "codex", "", m.request, m.answer())
	check("an ANSWER that cannot be written", err, "disk full")

	m.stderr.Reset()
	err = AskStream(context.Background(), m.cfg, m.caller, "codex", "", []byte("Review.\n"), failingWriter{})
	check("a stdout that cannot be written", err, "stdout is closed")

	wantListed(t, m.ask(), "MEMORY.md")
	if m.recordBytes() == saved {
		t.Error("the delivered ask did not save the record")
	}
}

//gavel:serial sets PATH and other environment variables through newMemEnv
func TestFallbackPrintsTheMemoryLinesOnce(t *testing.T) {
	m := newMemEnv(t)
	path := m.put("MEMORY.md", "the bytes before any reviewer started\n")
	before := entryOf(t, path)
	old := time.Unix(0, before.Modified).Add(-time.Hour)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}
	before = entryOf(t, path)
	t.Setenv("FAKE_FAIL_CODEX", "1")
	t.Setenv("FAKE_MUTATE", path)
	var out bytes.Buffer
	if err := AskStream(context.Background(), m.cfg, m.caller, "", "", []byte("Review.\n"), &out); err != nil {
		t.Fatal(err)
	}
	stderr := m.stderr.String()
	if m.calls("codex") != 1 || m.calls("claude") != 1 || out.String() != "claude answer" {
		t.Fatalf("fixture: want a failed codex and a claude that answers: %s", stderr)
	}
	if n := strings.Count(stderr, nameEach); n != 1 {
		t.Errorf("the count line printed %d times, want once: %s", n, stderr)
	}
	wantListed(t, stderr, "MEMORY.md")
	if entryOf(t, path) == before {
		t.Fatal("fixture: the reviewer did not change the file")
	}
	if got := m.record().Folders[m.dir]["MEMORY.md"]; got != before {
		t.Errorf("record entry = %+v, want the file as it was before the first reviewer, %+v", got, before)
	}
}

//gavel:serial sets PATH, HOME and other environment variables through newGitEnv
func TestAskThatStartsNoReviewerPrintsNoMemoryLine(t *testing.T) {
	g := newGitEnv(t)
	m := memEnvOn(t, g.fakeEnv)
	path := m.put("MEMORY.md", "one\n")
	m.ask()
	saved := m.recordBytes()
	putFile(t, path, "one and two\n")
	check := func(name string, cfg Config, caller Caller, reviewer, want string, files ...string) {
		t.Helper()
		calls := m.calls("codex") + m.calls("claude")
		m.stderr.Reset()
		err := AskStream(context.Background(), cfg, caller, reviewer, "", []byte("Review.\n"), io.Discard, files...)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: err = %v, want %q", name, err, want)
		}
		if lines := memoryLines(m.stderr.String()); len(lines) != 0 {
			t.Errorf("%s: memory lines %q, want none", name, lines)
		}
		if got := m.recordBytes(); got != saved {
			t.Errorf("%s: the record changed:\n%s", name, got)
		}
		if got := m.calls("codex") + m.calls("claude"); got != calls {
			t.Errorf("%s: a reviewer started", name)
		}
	}
	limited := m.cfg
	limited.Asks = 1
	check("the exchange limit", limited, m.caller, "codex", "1 of 1 asks used")

	release, held, err := lockFile(filepath.Join(m.cfg.StateRoot, m.caller.key()+lockSuffix))
	if err != nil || held {
		t.Fatalf("fixture: lock: %v, held %v", err, held)
	}
	check("a held lock", m.cfg, m.caller, "codex", "still running")
	release()

	check("a missing -f file", m.cfg, m.caller, "codex", "missing.md", "missing.md")

	t.Setenv("FAKE_GIT_FAIL", "diff-index")
	check("a stop in the diff build", m.cfg, m.caller, "codex", "git diff-index failed")
	t.Setenv("FAKE_GIT_FAIL", "")

	for _, name := range []string{"claude", "codex"} {
		if err := os.Remove(filepath.Join(m.bin, name)); err != nil {
			t.Fatal(err)
		}
	}
	check("no reviewer on PATH", m.cfg, mustCaller(t, "claude:fresh"), "", "neither codex nor claude is on PATH")
}

//gavel:serial sets PATH, HOME and other environment variables through newGitEnv
func TestClaudeFolderComesFromTheMainWorkingTree(t *testing.T) {
	g := newGitEnv(t)
	m := memEnvOn(t, g.fakeEnv)
	m.put("MEMORY.md", "index\n")
	if base := filepath.Base(filepath.Dir(m.dir)); !regexp.MustCompile(`^[A-Za-z0-9-]+$`).MatchString(base) ||
		len(base) != len(realPath(t, m.work)) {
		t.Errorf("project name %q is not the path %q with each other character as a hyphen", base, realPath(t, m.work))
	}
	if got := projectName("/a b/c_d.e/F9/é"); got != "-a-b-c-d-e-F9--" {
		t.Errorf("projectName = %q", got)
	}
	// A linked worktree shares the main working tree's folder.
	linked := filepath.Join(m.root, "linked")
	g.git("worktree", "add", "-q", linked)
	m.cfg.Dir = filepath.Join(linked, "sub")
	mkdirs(t, m.cfg.Dir)
	stderr := m.ask()
	if !strings.Contains(stderr, "parle: 1 memory file is new or changed in "+m.dir+"; "+nameEach) {
		t.Errorf("from a linked worktree: %s", stderr)
	}
	// Without $CLAUDE_CONFIG_DIR, the folder is below ~/.claude.
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	m.cfg.home = filepath.Join(m.root, "home")
	inHome := filepath.Join(realPath(t, m.root), "home", ".claude", "projects", projectName(realPath(t, m.work)), "memory")
	putFile(t, filepath.Join(inHome, "home.md"), "x")
	stderr = m.ask()
	if !strings.Contains(stderr, " new or changed in "+inHome+"; ") {
		t.Errorf("without $CLAUDE_CONFIG_DIR: %s", stderr)
	}
	wantListed(t, stderr, "home.md")
}

//gavel:serial sets PATH and other environment variables through newMemEnv
func TestClaudeFolderOutsideGitAndByName(t *testing.T) {
	m := newMemEnv(t)
	m.cfg.Dir = filepath.Join(m.work, "sub")
	mkdirs(t, m.cfg.Dir)
	here := claudeDir(m.cfg.Dir)
	putFile(t, filepath.Join(here, "here.md"), "x")
	if stderr := m.ask(); !strings.Contains(stderr, " new or changed in "+here+"; ") {
		t.Errorf("outside git, the folder does not come from the current directory: %s", stderr)
	}
	for _, name := range []string{"my_proj-1", "con", strings.Repeat("n", 64)} {
		t.Setenv("CLAUDE_CODE_PROJECT_DIR_NAME", name)
		named := filepath.Join(filepath.Dir(filepath.Dir(here)), name, "memory")
		putFile(t, filepath.Join(named, "named.md"), "x")
		stderr := m.ask()
		if !strings.Contains(stderr, " new or changed in "+named+"; ") {
			t.Errorf("the name %q is not the project: %s", name, stderr)
		}
		wantListed(t, stderr, "named.md")
	}
}

//gavel:serial sets PATH and other environment variables through newMemEnv
func TestProjectNameVariableIsIgnoredWhenItMayNotApply(t *testing.T) {
	m := newMemEnv(t)
	m.put("derived.md", "x")
	projects := filepath.Dir(filepath.Dir(m.dir))
	for i, name := range []string{"../x", "two words", strings.Repeat("n", 65)} {
		t.Setenv("CLAUDE_CODE_PROJECT_DIR_NAME", name)
		m.put(fmt.Sprintf("new-%d.md", i), "x")
		if stderr := m.ask(); !strings.Contains(stderr, " new or changed in "+m.dir+"; ") {
			t.Errorf("the name %q was not ignored: %s", name, stderr)
		}
	}
	// A valid name counts only with $CLAUDE_CONFIG_DIR set.
	t.Setenv("CLAUDE_CODE_PROJECT_DIR_NAME", "valid")
	putFile(t, filepath.Join(projects, "valid", "memory", "named.md"), "x")
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	m.cfg.home = filepath.Join(m.root, "home")
	home := filepath.Join(realPath(t, m.root), "home", ".claude", "projects")
	putFile(t, filepath.Join(home, "valid", "memory", "named.md"), "x")
	derived := filepath.Join(home, projectName(realPath(t, m.work)), "memory")
	putFile(t, filepath.Join(derived, "derived.md"), "x")
	stderr := m.ask()
	if !strings.Contains(stderr, " new or changed in "+derived+"; ") {
		t.Errorf("without $CLAUDE_CONFIG_DIR, the name was not ignored: %s", stderr)
	}
	wantListed(t, stderr, "derived.md")
}

//gavel:serial sets PATH and other environment variables through newMemEnv
func TestPathTooLongForAProjectName(t *testing.T) {
	m := newMemEnv(t)
	m.put("MEMORY.md", "x")
	m.cfg.Dir = filepath.Join(m.work, strings.Repeat("a", 120), strings.Repeat("b", 120))
	mkdirs(t, m.cfg.Dir)
	lines := memoryLines(m.ask())
	if len(lines) != 1 || !strings.Contains(lines[0], "parle finds none for a path as long as "+realPath(t, m.cfg.Dir)) {
		t.Errorf("memory lines = %q, want one line on the long path", lines)
	}
}

//gavel:serial sets PATH and other environment variables through newMemEnv
func TestMissingMemoryFolderIsNamed(t *testing.T) {
	m := newMemEnv(t)
	if err := os.Remove(m.dir); err != nil {
		t.Fatal(err)
	}
	want := []string{"parle: found no memory folder at " + m.dir + "; the agent's memory may be off or kept elsewhere"}
	if got := memoryLines(m.ask()); !slices.Equal(got, want) {
		t.Errorf("memory lines = %q, want %q", got, want)
	}
}

// codexEnv turns the environment into one of a Codex caller, and returns the
// two stores of its Codex home.
func (m *memEnv) codexEnv() (v1, v2 string) {
	m.t.Helper()
	m.caller = mustCaller(m.t, "codex:c1")
	home := physical(os.Getenv("CODEX_HOME"))
	return filepath.Join(home, "memories"), filepath.Join(home, "memories_v2")
}

//gavel:serial sets PATH and other environment variables through newMemEnv
func TestFolderThatParleMayNotList(t *testing.T) {
	skipAsRoot(t)
	// locked is the folder that parle may not list, with the mode that keeps
	// parle out, and open a changed file in the folder beside it.
	run := func(t *testing.T, m *memEnv, key, locked string, mode os.FileMode, lockedFile, open, openName string) {
		putFile(t, filepath.Join(locked, lockedFile), "kept")
		putFile(t, open, "one")
		m.ask()
		rel, _ := filepath.Rel(key, filepath.Join(locked, lockedFile))
		saved, ok := m.record().Folders[key][rel]
		if !ok {
			t.Fatalf("fixture: the record lacks %s: %s", rel, m.recordBytes())
		}
		if err := os.Chmod(locked, mode); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { os.Chmod(locked, 0o755) })
		putFile(t, open, "one and two")
		stderr := m.ask()
		if n := strings.Count(stderr, "parle: could not list the memory folder "+locked+": permission denied\n"); n != 1 {
			t.Errorf("want one line with the folder and the error: %s", stderr)
		}
		wantListed(t, stderr, openName)
		if got, ok := m.record().Folders[key][rel]; !ok || got != saved {
			t.Errorf("the record did not keep %s below the unlisted folder as it was: %s", rel, m.recordBytes())
		}
	}
	t.Run("a Codex store", func(t *testing.T) {
		m := newMemEnv(t)
		v1, v2 := m.codexEnv()
		putFile(t, filepath.Join(v2, "open.md"), "x")
		run(t, m, v1, v1, 0, "a.md", filepath.Join(v2, "open.md"), "open.md")
	})
	t.Run("a folder below a Codex store", func(t *testing.T) {
		m := newMemEnv(t)
		v1, _ := m.codexEnv()
		run(t, m, v1, filepath.Join(v1, "locked"), 0, "deep/a.md", filepath.Join(v1, "open", "b.md"), "open/b.md")
	})
	t.Run("a folder that opens and takes no look", func(t *testing.T) {
		// Without search permission the folder opens, and the next look at it fails.
		m := newMemEnv(t)
		run(t, m, m.dir, filepath.Join(m.dir, "locked"), 0o444, "deep/a.md", filepath.Join(m.dir, "open", "b.md"), "open/b.md")
	})
	// closes takes a folder's read permission away once parle has opened it,
	// and before parle lists it.
	closes := func(t *testing.T, m *memEnv, dir string) {
		looks := 0
		m.cfg.hook = func(event, path string) {
			if event != "memory-open" || path != dir {
				return
			}
			// The first look opens the folder, and the second lists it.
			if looks++; looks == 2 {
				if err := os.Chmod(dir, 0); err != nil {
					t.Error(err)
				}
			}
		}
		t.Cleanup(func() { os.Chmod(dir, 0o755) })
	}
	t.Run("a store that closes after parle opened it", func(t *testing.T) {
		m := newMemEnv(t)
		m.put("a.md", "one")
		m.ask()
		saved := m.recordBytes()
		m.put("a.md", "one and two")
		closes(t, m, m.dir)
		stderr := m.ask()
		if n := strings.Count(stderr, "parle: could not list the memory folder "+m.dir+": permission denied\n"); n != 1 || len(memoryLines(stderr)) != 1 {
			t.Errorf("want one line with the folder and the error, and no other memory line: %s", stderr)
		}
		if got := m.recordBytes(); got != saved {
			t.Errorf("the record did not keep the folder's entries: %s", got)
		}
	})
	t.Run("a folder below a store that closes after parle opened it", func(t *testing.T) {
		m := newMemEnv(t)
		m.put("locked/deep/a.md", "kept")
		m.put("open/b.md", "one")
		m.ask()
		m.put("open/b.md", "one and two")
		locked := filepath.Join(m.dir, "locked")
		closes(t, m, locked)
		stderr := m.ask()
		if n := strings.Count(stderr, "parle: could not list the memory folder "+locked+": permission denied\n"); n != 1 {
			t.Errorf("want one line with the folder and the error: %s", stderr)
		}
		wantListed(t, stderr, "open/b.md")
		if _, ok := m.record().Folders[m.dir]["locked/deep/a.md"]; !ok {
			t.Errorf("the record lost the entry below the unlisted folder: %s", m.recordBytes())
		}
	})
}

//gavel:serial sets PATH and other environment variables through newMemEnv
func TestSymlinkedMemoryFolderIsNotChecked(t *testing.T) {
	project := func(m *memEnv) string { return filepath.Dir(m.dir) }
	projects := func(m *memEnv) string { return filepath.Dir(filepath.Dir(m.dir)) }
	// move puts a symlink where a folder was.
	move := func(t *testing.T, dir string) {
		t.Helper()
		if err := os.Rename(dir, dir+".real"); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(filepath.Base(dir)+".real", dir); err != nil {
			t.Fatal(err)
		}
	}
	cases := map[string]func(t *testing.T, m *memEnv){
		"the memory folder":   func(t *testing.T, m *memEnv) { move(t, m.dir) },
		"the project folder":  func(t *testing.T, m *memEnv) { move(t, project(m)) },
		"the projects folder": func(t *testing.T, m *memEnv) { move(t, projects(m)) },
		"a swap for a folder beside it": func(t *testing.T, m *memEnv) {
			// The symlink stays inside the project folder, so the open follows it.
			putFile(t, filepath.Join(project(m), "beside", "theirs.md"), "x")
			m.cfg.hook = func(event, path string) {
				if event == "memory-open" && path == m.dir {
					if err := os.Rename(m.dir, m.dir+".real"); err != nil {
						t.Error(err)
					}
					if err := os.Symlink("beside", m.dir); err != nil {
						t.Error(err)
					}
				}
			}
		},
		"a swap for a symlink to the folder itself": func(t *testing.T, m *memEnv) {
			m.cfg.hook = func(event, path string) {
				if event == "memory-open" && path == m.dir {
					move(t, m.dir)
				}
			}
		},
		"a swap after the look": func(t *testing.T, m *memEnv) {
			// The folder becomes a symlink to another project's memory once
			// parle has looked at it, and before parle opens it.
			other := putFile(t, filepath.Join(projects(m), "other", "memory", "theirs.md"), "x")
			m.cfg.hook = func(event, path string) {
				if event == "memory-open" && path == m.dir {
					if err := os.Rename(m.dir, m.dir+".real"); err != nil {
						t.Error(err)
					}
					if err := os.Symlink(filepath.Dir(other), m.dir); err != nil {
						t.Error(err)
					}
				}
			}
		},
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			m := newMemEnv(t)
			path := m.put("MEMORY.md", "one")
			m.ask()
			saved := m.record().Folders[m.dir]["MEMORY.md"]
			putFile(t, path, "one and two")
			change(t, m)
			lines := memoryLines(m.ask())
			if len(lines) != 1 || !strings.HasPrefix(lines[0], "parle: did not check the memory folder "+m.dir+": ") {
				t.Errorf("memory lines = %q, want one line that says parle did not check the folder", lines)
			}
			if got, ok := m.record().Folders[m.dir]["MEMORY.md"]; !ok || got != saved {
				t.Errorf("the record did not keep the folder's entry: %s", m.recordBytes())
			}
		})
	}
}

const sharedStore = "every project that uses this Codex home shares this store"

//gavel:serial sets PATH and other environment variables through newMemEnv
func TestCodexStoresAreListedAsShared(t *testing.T) {
	m := newMemEnv(t)
	v1, v2 := m.codexEnv()
	putFile(t, filepath.Join(v1, "MEMORY.md"), "x")
	putFile(t, filepath.Join(v2, "MEMORY.md"), "x")
	putFile(t, filepath.Join(v2, "second.md"), "x")
	m.put("claude.md", "x")
	stderr := m.ask()
	want := []string{
		"parle: 1 memory file is new or changed in " + v1 + "; " + nameEach + "; " + sharedStore,
		"parle:   MEMORY.md",
		"parle: 2 memory files are new or changed in " + v2 + "; " + nameEach + "; " + sharedStore,
		"parle:   MEMORY.md",
		"parle:   second.md",
	}
	if got := memoryLines(stderr); !slices.Equal(got, want) {
		t.Errorf("memory lines = %q, want %q", got, want)
	}
	if strings.Contains(strings.Join(memoryLines(stderr), "\n"), "claude-config") {
		t.Errorf("a Codex caller got a line on a Claude folder: %s", stderr)
	}
	// Without $CODEX_HOME, the stores are below ~/.codex.
	t.Setenv("CODEX_HOME", "")
	m.cfg.home = filepath.Join(m.root, "home")
	inHome := filepath.Join(realPath(t, m.root), "home", ".codex", "memories")
	putFile(t, filepath.Join(inHome, "home.md"), "x")
	if stderr := m.ask(); !strings.Contains(stderr, "parle: 1 memory file is new or changed in "+inHome+"; ") {
		t.Errorf("without $CODEX_HOME: %s", stderr)
	}
}

//gavel:serial sets PATH and other environment variables through newMemEnv
func TestMissingCodexStores(t *testing.T) {
	m := newMemEnv(t)
	v1, v2 := m.codexEnv()
	want := []string{"parle: found no memory folder at " + v1 + " or " + v2 + "; the agent's memory may be off or kept elsewhere"}
	if got := memoryLines(m.ask()); !slices.Equal(got, want) {
		t.Errorf("with both stores missing: %q, want %q", got, want)
	}
	for _, store := range []string{v1, v2} {
		putFile(t, filepath.Join(store, "MEMORY.md"), "x")
		stderr := m.ask()
		other := v1
		if store == v1 {
			other = v2
		}
		if len(memoryLines(stderr)) != 2 || !strings.Contains(stderr, " new or changed in "+store+"; ") || strings.Contains(stderr, other+";") ||
			strings.Contains(stderr, "found no memory folder") {
			t.Errorf("with %s missing, the lines do not cover %s alone: %s", other, store, stderr)
		}
		if err := os.RemoveAll(store); err != nil {
			t.Fatal(err)
		}
	}
	// A Claude caller gets no line on a Codex store.
	putFile(t, filepath.Join(v1, "MEMORY.md"), "x")
	m.caller = mustCaller(t, "claude:m1")
	m.put("claude.md", "x")
	stderr := m.ask()
	if lines := strings.Join(memoryLines(stderr), "\n"); strings.Contains(lines, "codex-home") || strings.Contains(lines, "Codex home") {
		t.Errorf("a Claude caller got a line on a Codex store: %s", stderr)
	}
	wantListed(t, stderr, "claude.md")
}

// ownFiles are the files that Codex writes by itself, and others are files
// that parle lists in any store.
var (
	ownFiles = []string{"raw_memories.md", "phase2_workspace_diff.md", "rollout_summaries/a.md", "rollout_summaries/deep/b.md"}
	others   = []string{"MEMORY.md", "memory_summary.md", "notes.md", "skills/deploy/SKILL.md", "skills/raw_memories.md"}
)

//gavel:serial sets PATH and other environment variables through newMemEnv
func TestCodexStoreSkipsWhatCodexWritesItself(t *testing.T) {
	m := newMemEnv(t)
	v1, v2 := m.codexEnv()
	for _, store := range []string{v1, v2} {
		for _, name := range slices.Concat(ownFiles, others) {
			putFile(t, filepath.Join(store, name), "x")
		}
	}
	want := slices.Sorted(slices.Values(others))
	wantListed(t, m.ask(), slices.Concat(want, want)...)
}

//gavel:serial sets PATH and other environment variables through newMemEnv
func TestListingTakesRegularFilesAtAnyDepth(t *testing.T) {
	m := newMemEnv(t)
	outside := putFile(t, filepath.Join(m.root, "outside.md"), "outside-bytes")
	for _, name := range slices.Concat(ownFiles, others, []string{"a/b/c/d/deep.md", ".hidden.md", ".git/config", "a/.cache/x.md"}) {
		m.put(name, "x")
	}
	if err := os.Symlink(outside, filepath.Join(m.dir, "link.md")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(m.root, filepath.Join(m.dir, "linked-folder")); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(filepath.Join(m.dir, "pipe.md"), 0o644); err != nil {
		t.Fatal(err)
	}
	want := slices.Sorted(slices.Values(slices.Concat(ownFiles, others, []string{"a/b/c/d/deep.md"})))
	wantListed(t, m.ask(), want...)
}

//gavel:serial sets PATH and other environment variables through newMemEnv
func TestListingOpensNoMemoryFile(t *testing.T) {
	skipAsRoot(t)
	m := newMemEnv(t)
	files := []string{m.put("MEMORY.md", "12345"), m.put("deep/note.md", "1234567")}
	for _, f := range files {
		if err := os.Chmod(f, 0); err != nil {
			t.Fatal(err)
		}
	}
	var opened []string
	m.cfg.hook = func(event, path string) {
		if event == "memory-open" {
			opened = append(opened, path)
		}
	}
	stderr := m.ask()
	wantListed(t, stderr, "MEMORY.md", "deep/note.md")
	if strings.Contains(stderr, "could not") || strings.Contains(stderr, "did not check") || strings.Contains(stderr, "denied") {
		t.Errorf("a line reports an error: %s", stderr)
	}
	rec := m.record().Folders[m.dir]
	if rec["MEMORY.md"].Size != 5 || rec["deep/note.md"].Size != 7 {
		t.Errorf("record sizes = %v, want 5 and 7", rec)
	}
	if !slices.Contains(opened, m.dir) || !slices.Contains(opened, filepath.Join(m.dir, "deep")) {
		t.Errorf("the hook did not see each folder that the listing opened: %q", opened)
	}
	for _, path := range opened {
		if info, err := os.Stat(path); err != nil || !info.IsDir() {
			t.Errorf("the listing tried to open %s, which is no folder", path)
		}
	}
}

// everyKind drives m through each kind of memory line that a Claude caller
// can get outside a working tree, and returns each kind's stderr.
func everyKind(t *testing.T, m *memEnv, file string) map[string]string {
	t.Helper()
	kinds := map[string]string{}
	m.put(file, "x")
	kinds["count"] = m.ask()
	kinds["none"] = m.ask()
	putFile(t, m.recordPath(), "not a record")
	kinds["unreadable record"] = m.ask()
	if err := os.Remove(m.recordPath()); err != nil {
		t.Fatal(err)
	}
	m.cfg.hook = func(event, path string) {
		if event == "memory-staged" {
			os.Remove(path)
		}
	}
	kinds["unsaved record"] = m.ask()
	m.cfg.hook = nil
	if os.Getuid() != 0 {
		if err := os.Chmod(m.dir, 0); err != nil {
			t.Fatal(err)
		}
		kinds["unlisted"] = m.ask()
		if err := os.Chmod(m.dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Rename(m.dir, m.dir+".real"); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("memory.real", m.dir); err != nil {
		t.Fatal(err)
	}
	kinds["unchecked"] = m.ask()
	if err := os.Remove(m.dir); err != nil {
		t.Fatal(err)
	}
	kinds["missing"] = m.ask()
	for kind, stderr := range kinds {
		if len(memoryLines(stderr)) == 0 {
			t.Fatalf("fixture: no memory line of the kind %q: %s", kind, stderr)
		}
	}
	return kinds
}

//gavel:serial sets PATH, HOME and other environment variables through newGitEnv
func TestControlCharactersAreQuoted(t *testing.T) {
	e := newFakeEnv(t)
	config := filepath.Join(e.root, "con\nfig")
	t.Setenv("CLAUDE_CONFIG_DIR", config)
	e.cfg.StateRoot = filepath.Join(e.root, "sta\nte")
	m := memEnvOn(t, e)
	quoted := strconv.Quote(m.dir)
	for kind, stderr := range everyKind(t, m, "a\tb.md") {
		for line := range strings.SplitSeq(strings.TrimSuffix(stderr, "\n"), "\n") {
			if !strings.HasPrefix(line, "parle: ") {
				t.Errorf("%s: a line broke in two: %q", kind, stderr)
			}
		}
		named := quoted
		if strings.Contains(kind, "record") {
			named = strconv.Quote(m.recordPath())
		}
		if !strings.Contains(stderr, named) {
			t.Errorf("%s: stderr lacks the quoted path %s: %s", kind, named, stderr)
		}
		if kind == "count" && !slices.Equal(listed(stderr), []string{`"a\tb.md"`}) {
			t.Errorf("the file's name is not quoted: %s", stderr)
		}
	}
	// A working tree's top folder whose path holds a line break.
	g := newGitEnv(t)
	top := filepath.Join(g.root, "to\np")
	mkdirs(t, top)
	g.gitIn(top, "init", "-q", "-b", "main")
	w := memEnvOn(t, g.fakeEnv)
	w.cfg.Dir, w.cfg.StateRoot = top, top
	stderr := w.ask()
	if lines := memoryLines(stderr); len(lines) != 1 || !strings.Contains(lines[0], "the state folder "+strconv.Quote(top)+" is a working tree's top folder") {
		t.Errorf("the top folder's line does not quote its path: %s", stderr)
	}
}

//gavel:serial sets PATH and other environment variables through newMemEnv
func TestSixtyMemoryFilesAreAllNamed(t *testing.T) {
	m := newMemEnv(t)
	var want []string
	for i := range 60 {
		want = append(want, fmt.Sprintf("note-%02d.md", i))
		m.put(want[i], "x")
	}
	stderr := m.ask()
	wantListed(t, stderr, want...)
	if !strings.Contains(stderr, "parle: 60 memory files are new or changed in ") {
		t.Errorf("stderr lacks the count of 60: %s", stderr)
	}
}

// reviewerInputs is every byte that parle gave a reviewer or wrote to the
// exchange log: each command line, each request, each scratch file with its
// path, the diff included, and exchanges.jsonl.
func reviewerInputs(t *testing.T, e *fakeEnv) string {
	t.Helper()
	var all strings.Builder
	for path, content := range snapshot(t, e.log) {
		if strings.HasSuffix(path, ".stdin") || strings.HasSuffix(path, ".files") || strings.HasSuffix(path, ".args") ||
			strings.Contains(path, ".staged"+string(filepath.Separator)) {
			all.WriteString(path + "\n" + content)
		}
	}
	log, err := os.ReadFile(filepath.Join(e.cfg.StateRoot, exchangesFile))
	if err != nil {
		t.Fatal(err)
	}
	all.Write(log)
	return all.String()
}

//gavel:serial sets PATH, HOME and other environment variables through newGitEnv
func TestMemoryReportReachesNoReviewer(t *testing.T) {
	g := newGitEnv(t)
	g.write("work.txt", "changed-work-bytes\n")
	g.cfg.StateRoot = filepath.Join(g.work, "state")
	m := memEnvOn(t, g.fakeEnv)
	m.put("zq-unique-memory-name.md", "zq-unique-memory-bytes\n")
	wantListed(t, m.ask(), "zq-unique-memory-name.md")
	m.put("zq-second-memory-name.md", "zq-unique-memory-bytes\n")
	wantListed(t, m.ask(), "zq-second-memory-name.md")
	if m.calls("codex") != 2 {
		t.Fatalf("fixture: want two delivered asks, got %d", m.calls("codex"))
	}
	inputs := reviewerInputs(t, m.fakeEnv)
	if !strings.Contains(inputs, "changed-work-bytes") {
		t.Fatalf("fixture: the reviewer's inputs lack the diff:\n%s", inputs)
	}
	for _, private := range []string{"zq-unique-memory-name", "zq-second-memory-name", "zq-unique-memory-bytes", m.dir, filepath.Base(filepath.Dir(m.dir)),
		"modified_ns", memoryRecordFile, memoryStagePrefix} {
		if strings.Contains(inputs, private) {
			t.Errorf("a reviewer input or the exchange log holds %q", private)
		}
	}
}

//gavel:serial sets PATH, HOME and other environment variables through newGitEnv
func TestStateFolderAtATreesTopGetsNoMemoryReport(t *testing.T) {
	// own is a file of the project's that holds a record byte for byte.
	const own = "{\n  \"version\": 1,\n  \"folders\": {}\n}\n"
	if _, _, state := loadMemoryRecord(putFile(t, filepath.Join(t.TempDir(), memoryRecordFile), own)); state != recordRead {
		t.Fatal("fixture: the project's file is no record as parle writes it")
	}
	const ownStaged = "project-staged-bytes \n"
	noReport := func(t *testing.T, m *memEnv) {
		t.Helper()
		lines := memoryLines(m.ask())
		if len(lines) != 1 || !strings.Contains(lines[0], "parle: made no memory report: the state folder "+m.cfg.StateRoot+
			" is a working tree's top folder") {
			t.Errorf("memory lines = %q, want one line that says parle made no report", lines)
		}
	}
	for _, existing := range []bool{false, true} {
		t.Run(fmt.Sprintf("the caller's tree, existing=%v", existing), func(t *testing.T) {
			g := newGitEnv(t)
			g.cfg.StateRoot = g.work
			m := memEnvOn(t, g.fakeEnv)
			m.put("MEMORY.md", "x")
			// A file with the record's name, and one with the name of its
			// staged copy, are the project's own here.
			if existing {
				g.write(memoryRecordFile, own)
				g.write(memoryStagePrefix+"x", ownStaged)
			}
			noReport(t, m)
			noReport(t, m)
			if !existing {
				if _, err := os.Lstat(m.recordPath()); !os.IsNotExist(err) {
					t.Errorf("parle made a record in the tree's top folder: %v", err)
				}
				return
			}
			if got := m.recordBytes(); got != own {
				t.Errorf("the project's memory.json changed: %q", got)
			}
			if got, err := os.ReadFile(filepath.Join(g.work, memoryStagePrefix+"x")); err != nil || string(got) != ownStaged {
				t.Errorf("the project's %sx changed: %q, %v", memoryStagePrefix, got, err)
			}
			diff := g.sawContent(t, "codex", 1, reviewDiff)
			if !hasLines(section(diff, memoryRecordFile), "+{", `+  "version": 1,`, `+  "folders": {}`) || !hasLines(section(diff, memoryStagePrefix+"x"), "+project-staged-bytes ") {
				t.Errorf("the diff lacks the project's own files:\n%s", diff)
			}
		})
	}
	// The state folder is the top folder of another working tree. A record
	// there would hold this caller's memory file names, and that tree's diff
	// would carry them to a reviewer.
	t.Run("another tree", func(t *testing.T) {
		g := newGitEnv(t)
		other := filepath.Join(g.root, "other-tree")
		mkdirs(t, other)
		g.gitIn(other, "init", "-q", "-b", "main")
		g.cfg.StateRoot = other
		m := memEnvOn(t, g.fakeEnv)
		m.put("MEMORY.md", "x")
		noReport(t, m)
		if _, err := os.Lstat(m.recordPath()); !os.IsNotExist(err) {
			t.Errorf("parle made a record in another tree's top folder: %v", err)
		}
		for path, content := range snapshot(t, other) {
			if strings.Contains(path+content, "MEMORY.md") {
				t.Errorf("%s in the other tree holds a memory file's name", path)
			}
		}
	})
}

//gavel:serial sets PATH and other environment variables through newMemEnv
func TestRecordThatParleCannotReadIsLeftAlone(t *testing.T) {
	for name, content := range map[string]string{
		"not JSON":              "these are a project's own bytes\n",
		"another version":       `{"version":2,"folders":{}}` + "\n",
		"no version":            `{"folders":{}}` + "\n",
		"another shape":         `{"version":1,"entries":[]}` + "\n",
		"more than one":         `{"version":1,"folders":{}} {"version":1,"folders":{}}` + "\n",
		"an empty file":         "",
		"a folder list":         `{"version":1,"folders":[]}` + "\n",
		"no folders at all":     `{"version":1}` + "\n",
		"an entry with no time": `{"version":1,"folders":{"/x":{"note.md":{"size":42}}}}` + "\n",
		"an entry with no size": `{"version":1,"folders":{"/x":{"note.md":{"modified_ns":42}}}}` + "\n",
		"an entry with more":    `{"version":1,"folders":{"/x":{"note.md":{"size":1,"modified_ns":2,"hash":"x"}}}}` + "\n",
		"a null entry":          `{"version":1,"folders":{"/x":{"note.md":null}}}` + "\n",
		"a null folder":         `{"version":1,"folders":{"/x":null}}` + "\n",
		// The next ones have the layout that parle writes.
		"capital keys":                    "{\n  \"Version\": 1,\n  \"Folders\": {}\n}\n",
		"a key twice":                     "{\n  \"version\": 1,\n  \"version\": 1,\n  \"folders\": {}\n}\n",
		"another order":                   "{\n  \"folders\": {},\n  \"version\": 1\n}\n",
		"no last line end":                "{\n  \"version\": 1,\n  \"folders\": {}\n}",
		"a second line end":               "{\n  \"version\": 1,\n  \"folders\": {}\n}\n\n",
		"a laid out null":                 "{\n  \"version\": 1,\n  \"folders\": {\n    \"/x\": null\n  }\n}\n",
		"a laid out half":                 "{\n  \"version\": 1,\n  \"folders\": {\n    \"/x\": {\n      \"n.md\": {\n        \"size\": 42\n      }\n    }\n  }\n}\n",
		"a dot file":                      "{\n  \"version\": 1,\n  \"folders\": {\n    \"/x\": {\n      \".keep\": {\n        \"size\": 1,\n        \"modified_ns\": 2\n      }\n    }\n  }\n}\n",
		"a file in a dot folder":          "{\n  \"version\": 1,\n  \"folders\": {\n    \"/x\": {\n      \"a/.git/b\": {\n        \"size\": 1,\n        \"modified_ns\": 2\n      }\n    }\n  }\n}\n",
		"an empty name":                   "{\n  \"version\": 1,\n  \"folders\": {\n    \"/x\": {\n      \"\": {\n        \"size\": 1,\n        \"modified_ns\": 2\n      }\n    }\n  }\n}\n",
		"a rooted name":                   "{\n  \"version\": 1,\n  \"folders\": {\n    \"/x\": {\n      \"/etc/x\": {\n        \"size\": 1,\n        \"modified_ns\": 2\n      }\n    }\n  }\n}\n",
		"a NUL in a file name":            "{\n  \"version\": 1,\n  \"folders\": {\n    \"/x\": {\n      \"dir/a\\u0000b\": {\n        \"size\": 1,\n        \"modified_ns\": 2\n      }\n    }\n  }\n}\n",
		"a NUL in a folder path":          "{\n  \"version\": 1,\n  \"folders\": {\n    \"/x\\u0000y\": {}\n  }\n}\n",
		"an unclean absolute folder path": "{\n  \"version\": 1,\n  \"folders\": {\n    \"/x/../y\": {}\n  }\n}\n",
		"a folder with no root":           "{\n  \"version\": 1,\n  \"folders\": {\n    \"x\": {}\n  }\n}\n",
		"an entry key twice":              "{\n  \"version\": 1,\n  \"folders\": {\n    \"/x\": {\n      \"n.md\": {\n        \"size\": 1,\n        \"size\": 1,\n        \"modified_ns\": 2\n      }\n    }\n  }\n}\n",
	} {
		t.Run(name, func(t *testing.T) {
			m := newMemEnv(t)
			m.put("MEMORY.md", "x")
			m.put("second.md", "x")
			putFile(t, m.recordPath(), content)
			for range 2 {
				stderr := m.ask()
				wantListed(t, stderr, "MEMORY.md", "second.md")
				if n := strings.Count(stderr, "parle: cannot read the memory record "+m.recordPath()+", so each memory file is listed; "+
					"parle leaves that file as it is; remove it to reset the list\n"); n != 1 {
					t.Errorf("want one line on the record: %s", stderr)
				}
				if len(memoryLines(stderr)) != 4 {
					t.Errorf("want the record's line, the count, and two files, and no other memory line: %s", stderr)
				}
				if data, err := os.ReadFile(m.recordPath()); err != nil || string(data) != content {
					t.Errorf("the file changed: %q, %v", data, err)
				}
			}
			if left, _ := filepath.Glob(filepath.Join(m.cfg.StateRoot, memoryStagePrefix+"*")); len(left) != 0 {
				t.Errorf("parle staged a record: %q", left)
			}
		})
	}
}

//gavel:serial sets PATH and other environment variables through newMemEnv
func TestRecordPathThatIsNoRegularFileIsLeftAlone(t *testing.T) {
	m := newMemEnv(t)
	m.put("MEMORY.md", "x")
	// A valid record elsewhere, which a symlink at the record's path names.
	m.ask()
	elsewhere := filepath.Join(m.root, "elsewhere.json")
	if err := os.Rename(m.recordPath(), elsewhere); err != nil {
		t.Fatal(err)
	}
	target, err := os.ReadFile(elsewhere)
	if err != nil {
		t.Fatal(err)
	}
	for name, place := range map[string]func() error{
		"a symlink": func() error { return os.Symlink(elsewhere, m.recordPath()) },
		"a pipe":    func() error { return syscall.Mkfifo(m.recordPath(), 0o600) },
		"a folder":  func() error { return os.Mkdir(m.recordPath(), 0o700) },
	} {
		if err := place(); err != nil {
			t.Fatal(err)
		}
		placed, err := os.Lstat(m.recordPath())
		if err != nil {
			t.Fatal(err)
		}
		m.put("new.md", "x")
		stderr := m.ask()
		wantListed(t, stderr, "MEMORY.md", "new.md")
		if !strings.Contains(stderr, "parle: cannot read the memory record "+m.recordPath()) || strings.Contains(stderr, "could not save") {
			t.Errorf("%s: want the line on the record, and no save: %s", name, stderr)
		}
		if got, err := os.ReadFile(elsewhere); err != nil || !bytes.Equal(got, target) {
			t.Errorf("%s: the file that the symlink names changed: %v", name, err)
		}
		if now, err := os.Lstat(m.recordPath()); err != nil || !os.SameFile(placed, now) || now.Mode().Type() != placed.Mode().Type() {
			t.Errorf("%s: the entry at the record's path is gone or changed: %v", name, err)
		}
		if err := os.Remove(m.recordPath()); err != nil {
			t.Fatal(err)
		}
	}
}

//gavel:serial sets PATH and other environment variables through newMemEnv
func TestFileThatTakesTheRecordsNameIsNotReplaced(t *testing.T) {
	m := newMemEnv(t)
	m.put("MEMORY.md", "x")
	const theirs = "a file that appeared during the ask\n"
	m.cfg.hook = func(event, path string) {
		if event == "memory-staged" {
			putFile(t, m.recordPath(), theirs)
		}
	}
	stderr := m.ask()
	if n := strings.Count(stderr, "parle: could not save the memory record "+m.recordPath()+": file exists; "); n != 1 {
		t.Errorf("want one line that says a file is there: %s", stderr)
	}
	if got := m.recordBytes(); got != theirs {
		t.Errorf("parle replaced the file that took the record's name: %q", got)
	}
	if left, _ := filepath.Glob(filepath.Join(m.cfg.StateRoot, memoryStagePrefix+"*")); len(left) != 0 {
		t.Errorf("a staged copy is left: %q", left)
	}
}

//gavel:serial sets PATH and other environment variables through newMemEnv
func TestRecordReplacedDuringTheSaveIsLeftAlone(t *testing.T) {
	m := newMemEnv(t)
	path := m.put("MEMORY.md", "one")
	m.ask()
	// A restore puts another record in place while parle saves.
	const restored = "{\n  \"version\": 1,\n  \"folders\": {}\n}\n"
	putFile(t, path, "one and two")
	m.cfg.hook = func(event, _ string) {
		if event == "memory-staged" {
			putFile(t, m.recordPath(), restored)
		}
	}
	stderr := m.ask()
	if n := strings.Count(stderr, "parle: could not save the memory record "+m.recordPath()+": the record changed during the save"); n != 1 {
		t.Errorf("want one line that says the record changed: %s", stderr)
	}
	if got := m.recordBytes(); got != restored {
		t.Errorf("parle replaced the record that was put in place during the save: %q", got)
	}
}

//gavel:serial sets PATH and other environment variables through newMemEnv
func TestStateFolderThatBecomesATreesTopGetsNoRecord(t *testing.T) {
	m := newMemEnv(t)
	m.put("MEMORY.md", "x")
	m.ask()
	saved := m.recordBytes()
	m.put("second.md", "x")
	// The fake reviewer makes a .git entry in the state folder while it runs.
	t.Setenv("FAKE_MUTATE", filepath.Join(m.cfg.StateRoot, ".git"))
	stderr := m.ask()
	wantListed(t, stderr, "second.md")
	if n := strings.Count(stderr, "parle: could not save the memory record "+m.recordPath()+": the state folder is now a working tree's top folder"); n != 1 {
		t.Errorf("want one line that says why parle saved no record: %s", stderr)
	}
	if got := m.recordBytes(); got != saved {
		t.Errorf("the record changed: %s", got)
	}
}

func TestMainWorkTreeFollowsGitsOwnFiles(t *testing.T) {
	t.Parallel()
	root := realPath(t, t.TempDir())
	main, linked := filepath.Join(root, "main"), filepath.Join(root, "linked")
	admin := filepath.Join(main, ".git", "worktrees", "linked")
	mkdirs(t, admin)
	mkdirs(t, linked)
	gitFile := putFile(t, filepath.Join(linked, ".git"), "gitdir: "+admin+"\r\n")
	putFile(t, filepath.Join(admin, "gitdir"), gitFile+"\n")
	// git reads commondir through a symlink, and so does parle.
	putFile(t, filepath.Join(root, "commondir"), "../..\n")
	if err := os.Symlink(filepath.Join(root, "commondir"), filepath.Join(admin, "commondir")); err != nil {
		t.Fatal(err)
	}
	if got := mainWorkTree(linked); got != main {
		t.Errorf("mainWorkTree = %q, want %q", got, main)
	}
	if got := mainWorkTree(main); got != main {
		t.Errorf("a main working tree is %q, want itself", got)
	}
	// git can write the link back from the worktree's git folder.
	putFile(t, filepath.Join(admin, "gitdir"), "../../../../linked/.git\n")
	if got := mainWorkTree(linked); got != main {
		t.Errorf("with a relative link back, mainWorkTree = %q, want %q", got, main)
	}
	// A .git file that names the git folder of another worktree proves nothing.
	planted := filepath.Join(root, "planted")
	putFile(t, filepath.Join(planted, ".git"), "gitdir: "+admin+"\n")
	if got := mainWorkTree(planted); got != planted {
		t.Errorf("a planted .git file gave %q, want the folder itself", got)
	}
	for name, content := range map[string]string{"no space": "gitdir:" + admin + "\n", "no path": "gitdir: \n", "other text": "not a git file\n"} {
		putFile(t, gitFile, content)
		if got := mainWorkTree(linked); got != linked {
			t.Errorf("a .git file with %s gave %q, want the folder itself", name, got)
		}
	}
}

//gavel:serial sets PATH and other environment variables through newMemEnv
func TestNameThatIsNotValidUTF8IsListedByEachAsk(t *testing.T) {
	m := newMemEnv(t)
	m.put("plain.md", "x")
	if err := os.WriteFile(filepath.Join(m.dir, "bad\xff.md"), []byte("x"), 0o644); err != nil {
		t.Skipf("this filesystem takes no such name: %v", err)
	}
	wantListed(t, m.ask(), strconv.Quote("bad\xff.md"), "plain.md")
	wantListed(t, m.ask(), strconv.Quote("bad\xff.md"))
	if rec := m.record().Folders[m.dir]; len(rec) != 1 {
		t.Errorf("the record holds %v, want plain.md alone", rec)
	}
}

//gavel:serial sets PATH and other environment variables through newMemEnv
func TestRecordThatCannotBePutInPlaceFailsNoAsk(t *testing.T) {
	m := newMemEnv(t)
	path := m.put("MEMORY.md", "one")
	m.ask()
	saved := m.recordBytes()
	putFile(t, path, "one and two")
	staged := 0
	m.cfg.hook = func(event, path string) {
		if event == "memory-staged" {
			staged++
			if err := os.Remove(path); err != nil {
				t.Error(err)
			}
		}
	}
	stderr := m.ask()
	if staged != 1 || strings.Count(stderr, "parle: could not save the memory record "+m.recordPath()+": ") != 1 {
		t.Errorf("staged %d times; want one line on the record: %s", staged, stderr)
	}
	if got := m.recordBytes(); got != saved {
		t.Errorf("the record changed:\n%s", got)
	}
	m.cfg.hook = nil
	wantListed(t, m.ask(), "MEMORY.md")
	if left, _ := filepath.Glob(filepath.Join(m.cfg.StateRoot, memoryStagePrefix+"*")); len(left) != 0 {
		t.Errorf("a staged copy is left: %q", left)
	}
}

//gavel:serial sets PATH and other environment variables through newMemEnv
func TestOtherCommandsLeaveTheRecordAlone(t *testing.T) {
	for _, existing := range []bool{true, false} {
		t.Run(fmt.Sprintf("existing=%v", existing), func(t *testing.T) {
			m := newMemEnv(t)
			var stdout bytes.Buffer
			m.cfg.Stdout = &stdout
			path := m.put("MEMORY.md", "one")
			saved := "<none>"
			if existing {
				m.ask()
				saved = m.recordBytes()
				putFile(t, path, "one and two")
			}
			m.stderr.Reset()
			check := func(name string, err error) {
				t.Helper()
				if err != nil {
					t.Errorf("%s: %v", name, err)
				}
				if lines := memoryLines(m.stderr.String() + stdout.String()); len(lines) != 0 {
					t.Errorf("%s: memory lines %q, want none", name, lines)
				}
				got := "<none>"
				if _, err := os.Lstat(m.recordPath()); err == nil {
					got = m.recordBytes()
				}
				if got != saved {
					t.Errorf("%s: the record is now %q", name, got)
				}
			}
			plain := m.cfg
			plain.Diff = false
			check("an ask without -d", AskStream(context.Background(), plain, m.caller, "codex", "", []byte("Review.\n"), io.Discard))
			_, err := Compare(context.Background(), plain, mustCaller(t, "claude:cmp"), "", "", m.request, filepath.Join(m.root, "parle.cmp"))
			check("a compare", err)
			check("an end", End(plain, m.caller, false))
			if strings.Contains(stdout.String(), "no session") {
				t.Errorf("fixture: the end closed no exchange: %s", stdout.String())
			}
			second := mustCaller(t, "claude:m2")
			check("a second ask without -d", AskStream(context.Background(), plain, second, "codex", "", []byte("Review.\n"), io.Discard))
			check("a sweep", Sweep(plain, 0))
			if _, err := os.Stat(plain.callerDir(second)); !os.IsNotExist(err) {
				t.Errorf("fixture: the sweep retired no session: %v", err)
			}
		})
	}
}

//gavel:serial sets PATH and other environment variables through newMemEnv
func TestCallersShareOneRecord(t *testing.T) {
	m := newMemEnv(t)
	m.put("MEMORY.md", "x")
	wantListed(t, m.ask(), "MEMORY.md")
	m.caller = mustCaller(t, "claude:m2")
	if got := memoryLines(m.ask()); !slices.Equal(got, []string{"parle: no memory file is new or changed in " + m.dir}) {
		t.Errorf("a second caller's first ask printed %q, want no file", got)
	}
}

//gavel:serial sets PATH and other environment variables through newMemEnv
func TestRecordKeepsTheFoldersOfOtherCallers(t *testing.T) {
	m := newMemEnv(t)
	m.put("claude.md", "x")
	claude := m.caller
	wantListed(t, m.ask(), "claude.md")
	v1, v2 := m.codexEnv()
	codex := m.caller
	putFile(t, filepath.Join(v1, "one.md"), "x")
	putFile(t, filepath.Join(v2, "two.md"), "x")
	wantListed(t, m.ask(), "one.md", "two.md")
	// Another project's folder stays too.
	m.caller = claude
	m.cfg.Dir = filepath.Join(m.work, "other")
	mkdirs(t, m.cfg.Dir)
	putFile(t, filepath.Join(claudeDir(m.cfg.Dir), "other.md"), "x")
	wantListed(t, m.ask(), "other.md")
	m.cfg.Dir = m.work
	for _, caller := range []Caller{claude, codex} {
		m.caller = caller
		wantListed(t, m.ask())
	}
	if n := len(m.record().Folders); n != 4 {
		t.Errorf("the record holds %d folders, want 4: %s", n, m.recordBytes())
	}
}

//gavel:serial sets PATH, HOME and other environment variables through newMemEnv and newGitEnv
func TestMemoryLinesUsePlainWords(t *testing.T) {
	m := newMemEnv(t)
	var lines []string
	for _, stderr := range everyKind(t, m, "notes.md") {
		lines = append(lines, memoryLines(stderr)...)
	}
	m.cfg.Dir = filepath.Join(m.work, strings.Repeat("a", 120), strings.Repeat("b", 120))
	mkdirs(t, m.cfg.Dir)
	lines = append(lines, memoryLines(m.ask())...)
	m.cfg.Dir = m.work
	v1, v2 := m.codexEnv()
	lines = append(lines, memoryLines(m.ask())...)
	putFile(t, filepath.Join(v1, "notes.md"), "x")
	putFile(t, filepath.Join(v2, "notes.md"), "x")
	lines = append(lines, memoryLines(m.ask())...)
	// No home folder, and no variable that names a folder.
	t.Setenv("HOME", "")
	t.Setenv("CODEX_HOME", "")
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	lines = append(lines, memoryLines(m.ask())...)
	m.caller = mustCaller(t, "claude:m1")
	lines = append(lines, memoryLines(m.ask())...)
	if n := len(lines); n < 2 || lines[n-1] != "parle: found no memory folder: the home folder is unknown" || lines[n-2] != lines[n-1] {
		t.Errorf("without a home folder, the last lines are %q", lines[max(0, n-2):])
	}
	g := newGitEnv(t)
	g.cfg.StateRoot = g.work
	lines = append(lines, memoryLines(memEnvOn(t, g.fakeEnv).ask())...)
	wants := []string{"could not list the memory folder"}
	if os.Getuid() == 0 {
		// Root can list every folder, so the fixture makes no such line.
		wants = nil
	}
	for _, want := range append(wants, "new or changed in", "no memory file is new", "cannot read the memory record", "could not save the memory record",
		"did not check the memory folder", "found no memory folder at", "parle finds none for a path as long as", sharedStore, " or ", "made no memory report") {
		if !slices.ContainsFunc(lines, func(l string) bool { return strings.Contains(l, want) }) {
			t.Errorf("fixture: no memory line holds %q", want)
		}
	}
	for _, line := range lines {
		if word := frameworkWord.FindString(line); word != "" {
			t.Errorf("a memory line says %q: %s", word, line)
		}
	}
	// A file's own name is printed as it is.
	c := newMemEnv(t)
	c.put("gavel-director-consult.md", "x")
	c.put("govna-director-consult.md", "x")
	wantListed(t, c.ask(), "gavel-director-consult.md", "govna-director-consult.md")
}
