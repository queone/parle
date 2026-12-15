package consult

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/queone/parle/internal/consult/testdata/maskref"
)

// Report observations individually so callers can recompute medians and ranges.
func observeLocal(t *testing.T, label string, fn func()) {
	t.Helper()
	start := time.Now()
	fn()
	t.Logf("%s %.3f ms", label, float64(time.Since(start).Nanoseconds())/1e6)
}

func profileInput(token bool) ([]byte, []byte) {
	data := bytes.Repeat([]byte("a line of text.\n"), 4096)
	if !token {
		return data, data
	}
	copy(data, dummyToken+" ")
	return data, bytes.Replace(data, []byte(dummyToken), []byte("[REDACTED:github-token]"), 1)
}

func TestLocalMaskFixture(t *testing.T) {
	for _, token := range []bool{false, true} {
		data, want := profileInput(token)
		got, counts := maskSecrets(data)
		if !bytes.Equal(got, want) || (counts["github-token"] == 1) != token {
			t.Fatal("unexpected masked fixture")
		}
	}
}

func BenchmarkLocalMask(b *testing.B) {
	for _, token := range []bool{false, true} {
		b.Run(fmt.Sprintf("token=%t", token), func(b *testing.B) {
			data, _ := profileInput(token)
			b.ReportAllocs()
			b.SetBytes(int64(len(data)))
			for b.Loop() {
				maskSecrets(data)
			}
		})
	}
}

// Both source-like fixtures are exactly 64 KiB. Replace complete lines at
// fixed offsets so credentials have the same boundaries on every machine.
func comparisonMaskInput(name string) ([]byte, maskCounts) {
	switch name {
	case "short":
		return bytes.Repeat([]byte(" A g r s x"), 64), maskCounts{}
	case "contract":
		return []byte("sk-proj-" + strings.Repeat("q", 65536-len("sk-proj-"))), maskCounts{"openai-key": 1}
	case "clean", "single":
		data, _ := profileInput(name == "single")
		if name == "single" {
			return data, maskCounts{"github-token": 1}
		}
		return data, maskCounts{}
	}
	line := "  endpoint_url := config.Get(\"api_url\"); // sk-test and ghp_short\n"
	data := bytes.Repeat([]byte(line), (65536+len(line)-1)/len(line))[:65536]
	if name == "late" {
		copy(data[len(data)-len(" // success"):], " // success")
		return data, maskCounts{}
	}
	if name == "source" {
		return data, maskCounts{}
	}
	for i, token := range []string{"SecretAccessKey=" + dummyAWS, dummyToken, "ASIA" + strings.Repeat("Q", 16), "xoxb-" + strings.Repeat("q", 12)} {
		copy(data[(10+200*i)*len(line):], " "+token+"\n")
	}
	return data, maskCounts{"aws-secret": 1, "github-token": 1, "aws-key": 1, "slack-token": 1}
}

func TestComparisonMaskInputs(t *testing.T) {
	for _, workload := range []string{"clean", "single", "source", "mixed", "contract", "late", "short"} {
		data, want := comparisonMaskInput(workload)
		_, counts := compareMaskers(t, data)
		size := 65536
		if workload == "short" {
			size = 640
		}
		if len(data) != size || !maps.Equal(counts, want) {
			t.Fatalf("%s: %d bytes, counts %v, want %v", workload, len(data), counts, want)
		}
	}
}

func BenchmarkMaskComparison(b *testing.B) {
	for _, version := range []string{"old", "go"} {
		for _, workload := range []string{"clean", "single", "source", "mixed", "contract", "late", "short"} {
			b.Run(version+"/"+workload, func(b *testing.B) {
				data, _ := comparisonMaskInput(workload)
				mask := maskSecrets
				if version == "old" {
					mask = func(data []byte) ([]byte, maskCounts) {
						out, counts := maskref.MaskSecrets(data)
						return out, maskCounts(counts)
					}
				}
				mask(data) // warm-up outside the timer
				b.ReportAllocs()
				b.SetBytes(int64(len(data)))
				for b.Loop() {
					mask(data)
				}
			})
		}
	}
}

// Compare only storage after masking. add and stage use the real private copy
// and exclusive scratch writer. Each input buffer is owned by one snapshot.
type localSnapshot struct {
	disk      capture
	memory    map[string][]byte
	remaining int
}

func (s *localSnapshot) add(cfg Config, name string, masked []byte) error {
	if len(masked) > s.remaining {
		return s.disk.add(cfg, name, masked, nil)
	}
	s.remaining -= len(masked)
	s.memory[name] = masked
	return nil
}

func (s *localSnapshot) stage(dir string) error {
	if err := s.disk.stage(dir); err != nil {
		return err
	}
	for name, data := range s.memory {
		err := copyExclusive(bytes.NewReader(data), filepath.Join(dir, name), func() error {
			return fmt.Errorf("duplicate %s", name)
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func TestLocalSnapshot(t *testing.T) {
	e := newFakeEnv(t)
	names := []string{"one", "two"}
	want := []string{"1 [REDACTED:github-token]\n", "2 [REDACTED:github-token]\n"}
	size := len(want[0])
	for _, budget := range []int{0, size - 1, size, 2*size - 1, 2 * size, 2*size + 1} {
		s := localSnapshot{remaining: budget, memory: make(map[string][]byte)}
		for i, name := range names {
			input := []byte(fmt.Sprintf("%d %s\n", i+1, dummyToken))
			data, _ := maskSecrets(input)
			if err := s.add(e.cfg, name, data); err != nil {
				t.Fatal(err)
			}
			clear(input)
		}
		if len(s.memory) != min(budget/size, 2) || s.remaining != budget-size*len(s.memory) ||
			len(s.disk.files) != 2-len(s.memory) {
			t.Fatal("budget or spill")
		}
		scratch := t.TempDir()
		for range 2 {
			if err := s.stage(scratch); err != nil {
				t.Fatal(err)
			}
			for i, name := range names {
				data, err := os.ReadFile(filepath.Join(scratch, name))
				if err != nil || string(data) != want[i] {
					t.Fatal("changed snapshot")
				}
			}
		}
		dir := s.disk.dir
		s.disk.remove()
		if dir != "" {
			if _, err := os.Stat(dir); !os.IsNotExist(err) {
				t.Fatal("capture survived cleanup")
			}
		}
	}
}

func BenchmarkLocalSnapshot(b *testing.B) {
	e := newFakeEnv(b)
	for _, files := range []int{1, 16} {
		parts := make([][]byte, files)
		names := make([]string, files)
		for i := range parts {
			parts[i] = bytes.Repeat([]byte("x"), 65536/files)
			names[i] = fmt.Sprintf("files/f%02d", i)
		}
		for _, budget := range []int{0, 32768, 65536} {
			if files == 1 && budget == 32768 {
				continue
			}
			for _, stages := range []int{1, 2} {
				b.Run(fmt.Sprintf("files=%d/budget=%d/stages=%d", files, budget, stages), func(b *testing.B) {
					scratch := b.TempDir()
					b.ReportAllocs()
					for b.Loop() {
						s := localSnapshot{remaining: budget, memory: make(map[string][]byte)}
						for i, data := range parts {
							if err := s.add(e.cfg, names[i], data); err != nil {
								b.Fatal(err)
							}
						}
						for range stages {
							if err := s.stage(scratch); err != nil {
								b.Fatal(err)
							}
						}
						s.disk.remove()
					}
				})
			}
		}
	}
}

func TestLocalManyAttachments(t *testing.T) {
	e := newFakeEnv(t)
	var names []string
	data := bytes.Repeat([]byte("a line of text.\n"), 256)
	for i := range 16 {
		name := fmt.Sprintf("f%02d", i)
		if err := os.WriteFile(filepath.Join(e.work, name), data, 0600); err != nil {
			t.Fatal(err)
		}
		names = append(names, name)
	}
	var maskStart time.Time
	var masking time.Duration
	e.cfg.steps.now = time.Now
	e.cfg.steps.record = func(name string, at time.Time) {
		if name == "file mask" {
			maskStart = at
		}
		if name == "" && !maskStart.IsZero() {
			masking += at.Sub(maskStart)
			maskStart = time.Time{}
		}
	}
	var c *capture
	var err error
	observeLocal(t, "many capture with masking", func() { c, err = e.cfg.captureFiles(names) })
	if err != nil {
		t.Fatal(err)
	}
	defer c.remove()
	t.Logf("many masking %.3f ms", float64(masking.Nanoseconds())/1e6)
	dir := t.TempDir()
	observeLocal(t, "many stage", func() { err = c.stage(dir) })
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		got, err := os.ReadFile(filepath.Join(dir, "files", name))
		if err != nil || !bytes.Equal(got, data) {
			t.Fatal("wrong staged data")
		}
	}
}

func BenchmarkLocalBudget(b *testing.B) {
	dir := b.TempDir()
	want := budget{First: time.Now().UTC(), Asks: 2}
	for b.Loop() {
		if err := writeBudget(dir, want); err != nil {
			b.Fatal(err)
		}
		got, err := loadBudget(dir)
		if err != nil || got != want {
			b.Fatal("budget round trip")
		}
	}
}

func TestLocalDiffAndLock(t *testing.T) {
	g := newGitEnv(t)
	// Use Git directly. The test helper normally puts a logging shell in front of it.
	if err := os.Remove(filepath.Join(g.bin, "git")); err != nil {
		t.Fatal(err)
	}
	trace := filepath.Join(g.root, "git-times")
	git := filepath.Join(g.bin, "git")
	if os.Getenv("PARLE_PROFILE_GIT_TIMES") == "1" {
		t.Setenv("PARLE_TEST_TRACE", trace)
		t.Setenv("PARLE_TEST_GIT", g.real)
		if err := os.WriteFile(git, []byte("#!/bin/sh\nexport GIT_TRACE2_EVENT=\"$PARLE_TEST_TRACE\"\nexec \"$PARLE_TEST_GIT\" \"$@\"\n"), 0700); err != nil {
			t.Fatal(err)
		}
	} else if err := os.Symlink(g.real, git); err != nil {
		t.Fatal(err)
	}
	content := strings.Repeat("setting = default\n", 1024)
	g.write("config.txt", content)
	g.commitAll()
	g.write("config.txt", strings.Replace(content, "default", "changed", 1))
	g.write("new.txt", dummyToken+"\n")
	calls, roots := 0, 0
	g.cfg.hook = func(event, args string) {
		if event == "review-git" {
			calls++
			if args == "rev-parse --is-inside-work-tree --show-toplevel" {
				roots++
			}
		}
	}
	c := &capture{}
	defer c.remove()
	var result *review
	var err error
	observeLocal(t, "diff including capture", func() { result, err = g.cfg.review(context.Background(), c, time.Minute, "test") })
	if err != nil {
		t.Fatal(err)
	}
	diff := string(result.diff)
	if !strings.Contains(diff, "+setting = changed") || !strings.Contains(diff, "+[REDACTED:github-token]") ||
		strings.Contains(diff, dummyToken) {
		t.Fatal("unexpected diff")
	}
	if roots != 1 || calls != 10 {
		t.Fatalf("got %d root queries and %d total Git calls, want 1 and 10", roots, calls)
	}
	scratch := t.TempDir()
	observeLocal(t, "diff staging", func() { err = c.stage(scratch) })
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(scratch, reviewDiff))
	if err != nil || !bytes.Equal(got, result.diff) {
		t.Fatal("diff staging mismatch")
	}
	t.Logf("git calls %d, rendered bytes %d", calls, len(got))
	// Isolate storing the already-generated diff from the cost of building it.
	replay := &capture{}
	defer replay.remove()
	observeLocal(t, "store generated diff", func() { err = replay.add(g.cfg, reviewDiff, result.diff, result.counts) })
	if err != nil {
		t.Fatal(err)
	}
	if os.Getenv("PARLE_PROFILE_GIT_TIMES") == "1" {
		data, err := os.ReadFile(trace)
		if err != nil {
			t.Fatal(err)
		}
		var total float64
		exits := 0
		for line := range bytes.SplitSeq(bytes.TrimSpace(data), []byte("\n")) {
			var event struct {
				Event, Sid string
				Elapsed    float64 `json:"t_abs"`
			}
			if err := json.Unmarshal(line, &event); err != nil {
				t.Fatal(err)
			}
			if event.Event == "exit" && !strings.Contains(event.Sid, "/") {
				total += event.Elapsed
				exits++
			}
		}
		if exits != calls {
			t.Fatalf("got %d Git exit events for %d calls", exits, calls)
		}
		t.Logf("Git internal lifetimes %.3f ms", total*1000)
	}
	path := filepath.Join(g.work, "held.lock")
	release, held, err := lockFile(path)
	if err != nil || held {
		t.Fatal("initial lock")
	}
	defer release()
	observeLocal(t, "held lock refusal", func() { _, held, err = lockFile(path) })
	if err != nil || !held {
		t.Fatal("second lock succeeded")
	}
	if os.Getenv("PARLE_PROFILE_DISCOVERY") == "1" {
		g.cfg.hook = nil
		runner := newGitRunner(g.cfg, context.Background(), g.real)
		query := func(args ...string) string {
			out, _, err := runner.run(g.work, append([]string{"rev-parse"}, args...)...)
			if err != nil {
				t.Errorf("root query: %v", err)
				return ""
			}
			return string(out)
		}
		old := func() string { return query("--is-inside-work-tree") + query("--show-toplevel") }
		combined := func() string { return query("--is-inside-work-tree", "--show-toplevel") }
		compareDiscovery(t, "git", "true\n"+physical(g.work)+"\n", old, combined)
	}
}

// Time one pair at a time. Report correctness failures outside the timers.
func compareDiscovery[T comparable](t *testing.T, label string, want T, old, current func() T) {
	t.Helper()
	measure := func(query func() T) (T, time.Duration) {
		start := time.Now()
		got := query()
		return got, time.Since(start)
	}
	for i := range 8 {
		first, second := old, current
		if i%2 == 1 {
			first, second = current, old
		}
		a, before := measure(first)
		b, after := measure(second)
		if a != want || b != want {
			t.Errorf("%s pair %d invalid: got %v and %v, want %v", label, i+1, a, b, want)
			continue
		}
		if i%2 == 1 {
			before, after = after, before
		}
		t.Logf("%s pair %d old %.3f new %.3f saved %.3f ms (%.2f%%)", label, i+1,
			before.Seconds()*1000, after.Seconds()*1000, (before-after).Seconds()*1000, 100*float64(before-after)/float64(before))
	}
}

// Previous successful discovery sequence for the measured two-level process tree.
func separateOwnerQueries() int {
	if pid, err := strconv.Atoi(os.Getenv("CLAUDE_PID")); err == nil && pid > 0 {
		return pid
	}
	for pid := os.Getppid(); pid > 1; {
		comm := psQuery(pid, "-o", "comm=")
		if comm == "" {
			return 0
		}
		if strings.HasPrefix(filepath.Base(comm), "codex") {
			return pid
		}
		next, err := strconv.Atoi(psQuery(pid, "-o", "ppid="))
		if err != nil || next == pid {
			return 0
		}
		pid = next
	}
	return 0
}

func TestLocalOwnerChain(t *testing.T) {
	if os.Getenv("PARLE_TEST_PARENT_PID") == "parent" {
		t.Setenv("PARLE_TEST_PARENT_PID", strconv.Itoa(os.Getpid()))
		cmd := exec.Command("/bin/sh", "-c", `"$1" -test.run "^TestLocalOwnerChain$" -test.v; exit $?`, "sh", os.Getenv("PARLE_TEST_WORKER"))
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		t.Log(strings.TrimSpace(string(out)))
		return
	}
	if pid := os.Getenv("PARLE_TEST_PARENT_PID"); pid != "" {
		want, err := strconv.Atoi(pid)
		if err != nil {
			t.Fatal(err)
		}
		observeLocal(t, "OwnerPID walk", func() {
			if got := OwnerPID(); got != want {
				t.Fatalf("owner %d want %d", got, want)
			}
		})
		trace := strings.Split(readTrim(os.Getenv("PARLE_TEST_PS_LOG")), "\n")
		if len(trace) != 2 || trace[0] != fmt.Sprintf("-o ppid= -o comm= -p %d", os.Getppid()) ||
			trace[1] != fmt.Sprintf("-o ppid= -o comm= -p %d", want) {
			t.Fatalf("unexpected ps calls: %q", trace)
		}
		t.Setenv("PATH", "/usr/bin:/bin")
		if os.Getenv("PARLE_PROFILE_DISCOVERY") == "1" {
			compareDiscovery(t, "ps", want, separateOwnerQueries, OwnerPID)
		}
		t.Setenv("CLAUDE_PID", strconv.Itoa(os.Getpid()))
		mine := os.Getpid()
		observeLocal(t, "10000 PID shortcuts", func() {
			for range 10000 {
				if OwnerPID() != mine {
					t.Fatal("shortcut")
				}
			}
		})
		return
	}
	if StartTime(os.Getpid()) == "" {
		t.Skip("real ps unavailable")
	}
	root := t.TempDir()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	parent := filepath.Join(root, "codex-parent")
	image, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(parent, image, 0700); err != nil {
		t.Fatal(err)
	}
	// The extra shell keeps a known nonmatching ancestor in the walk.
	t.Setenv("PARLE_TEST_PARENT_PID", "parent")
	t.Setenv("PARLE_TEST_WORKER", exe)
	t.Setenv("CLAUDE_PID", "")
	log := filepath.Join(root, "queries")
	t.Setenv("PARLE_TEST_PS_LOG", log)
	wrapper := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> \"$PARLE_TEST_PS_LOG\"\nexec /bin/ps \"$@\"\n"
	if err = os.WriteFile(filepath.Join(root, "ps"), []byte(wrapper), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", root+":/usr/bin:/bin")
	cmd := exec.Command(parent, "-test.run", "^TestLocalOwnerChain$", "-test.v")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v: %s", err, out)
	}

	t.Log(strings.TrimSpace(string(out)))
}

// The only opt-in case with an installed reviewer runs its version probe.
// The prebuilt CLI is passed explicitly; all requests go through a private PATH.
func TestLocalExecutable(t *testing.T) {
	cli := os.Getenv("PARLE_PROFILE_CLI")
	if cli == "" {
		t.Skip("set PARLE_PROFILE_CLI to the prebuilt parle executable")
	}
	if !filepath.IsAbs(cli) {
		t.Fatal("absolute CLI path required")
	}
	t.Setenv("HOME", t.TempDir())
	type probe struct{ name, path string }
	var probes []probe
	for _, name := range []string{"claude", "codex"} {
		start := time.Now()
		path, err := exec.LookPath(name)
		elapsed := time.Since(start)
		if err != nil {
			t.Logf("%s unavailable: %v", name, err)
			continue
		}
		probes = append(probes, probe{name, path})
		t.Logf("lookup %s %s %v", name, path, elapsed)
	}
	e := newFakeEnv(t)
	t.Setenv("PARLE_STATE", e.cfg.StateRoot)
	t.Setenv("CLAUDE_PID", strconv.Itoa(os.Getpid()))
	t.Setenv("CLAUDE_CODE_SESSION_ID", "")
	t.Setenv("CODEX_THREAD_ID", "offline-profile")
	t.Setenv("PARLE_EFFORT", "high")
	for pair := range 7 {
		for _, p := range probes {
			var version string
			var err error
			start := time.Now()
			version, err = e.cfg.probeVersion(context.Background(), p.path)
			elapsed := time.Since(start)
			if err != nil {
				t.Logf("%s unavailable: %v", p.name, err)
			} else {
				t.Logf("%s version %.3f ms (%s)", p.name, float64(elapsed.Nanoseconds())/1e6, version)
			}
		}
		runLocalCommands(t, cli, e, pair)
	}
}

func runLocalCommands(t *testing.T, cli string, e *fakeEnv, pair int) {
	t.Helper()
	run := func(label string, args ...string) string {
		cmd := exec.Command(cli, args...)
		cmd.Dir = e.work
		var out bytes.Buffer
		cmd.Stdout = &out
		var notes bytes.Buffer
		cmd.Stderr = &notes
		var err error
		observeLocal(t, label, func() { err = cmd.Run() })
		if err != nil {
			t.Fatalf("%s: %v %s", label, err, &notes)
		}
		return out.String()
	}
	if !strings.HasPrefix(run("startup", "--version"), "parle v") {
		t.Fatal("unexpected CLI version")
	}
	folder, err := os.MkdirTemp(os.TempDir(), "parle.")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(folder) })
	for i, label := range []string{"first ask", "resumed ask"} {
		answer := filepath.Join(folder, fmt.Sprintf("answer-%d", i))
		run(label, "ask", "claude", e.request, answer)
		if readTrim(answer) != "claude answer" {
			t.Fatal("missing stand-in answer")
		}
	}
	run("end", "end")
	if _, err := os.Stat(folder); !os.IsNotExist(err) {
		t.Fatal("answer folder survived end")
	}
	rows := readExchanges(t, e.cfg.StateRoot)
	if len(rows) != 2*(pair+1) {
		t.Fatal("expected exactly two new exchanges")
	}
	if _, err := os.Stat(e.cfg.callerDir(Caller{Type: "codex", ID: "offline-profile"})); !os.IsNotExist(err) {
		t.Fatal("session survived end")
	}
	rows = rows[len(rows)-2:]
	if rows[0].Resumed == nil || *rows[0].Resumed || rows[1].Resumed == nil || !*rows[1].Resumed ||
		rows[0].Reviewer != "claude" || rows[1].Reviewer != "claude" {
		t.Fatal("invalid exchanges")
	}
	t.Logf("review intervals %d %d ms", rows[0].DurationMS, rows[1].DurationMS)
}
