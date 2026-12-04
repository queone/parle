package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func runParle(t *testing.T, color bool, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	var out, errOut strings.Builder
	code = run(args, &out, &errOut, color)
	return out.String(), errOut.String(), code
}

func TestHelpCommandAndFlagsPrintTheSameHelp(t *testing.T) {
	want, _, code := runParle(t, false, "--help")
	if code != 0 {
		t.Fatalf("--help exited %d", code)
	}
	for _, form := range []string{"help", "-h", "-?"} {
		got, _, code := runParle(t, false, form)
		if code != 0 || got != want {
			t.Errorf("%s exited %d and printed a different help", form, code)
		}
	}
	lines := strings.Split(want, "\n")
	if lines[0] != "parle v"+programVersion || lines[2] != "github.com/queone/parle" || lines[3] != "" || lines[4] != "Usage" {
		t.Errorf("help header = %q", lines[:5])
	}
	if strings.HasSuffix(lines[1], ".") {
		t.Errorf("description ends with a period: %q", lines[1])
	}
	for _, form := range []string{
		"ask [-m MODEL] CALLER [REVIEWER] REQUEST ANSWER", "compare [-o MODEL] [-t MODEL] CALLER REQUEST OUTDIR",
		"-m, --model MODEL", "-o, --own-model MODEL", "-t, --other-model MODEL",
	} {
		if !strings.Contains(want, form) {
			t.Errorf("help does not show %q", form)
		}
	}
	if strings.Contains(want, "\033") {
		t.Error("help without a color terminal carries an escape sequence")
	}
	colored, _, _ := runParle(t, true, "--help")
	if !strings.Contains(colored, "\033[1;38;5;231mparle\033[0m v"+programVersion) {
		t.Errorf("colored help lacks the bold white name: %q", strings.SplitN(colored, "\n", 2)[0])
	}
}

func TestHelpExamplesUseTheAgentsSessionVariables(t *testing.T) {
	help, _, _ := runParle(t, false, "--help")
	for _, caller := range []string{"claude:$CLAUDE_CODE_SESSION_ID", "codex:$CODEX_THREAD_ID"} {
		if !strings.Contains(help, caller) {
			t.Errorf("help examples do not show %q", caller)
		}
	}
	if strings.Contains(help, "$CLAUDE_SESSION_ID") {
		t.Error("help examples use $CLAUDE_SESSION_ID, which Claude Code does not set")
	}
}

func TestVersionCommandAndFlagsPrintTheSameLine(t *testing.T) {
	for _, form := range []string{"version", "-v", "--version"} {
		got, errOut, code := runParle(t, true, form)
		if code != 0 || got != "parle v"+programVersion+"\n" || errOut != "" {
			t.Errorf("%s = %q, %q, %d", form, got, errOut, code)
		}
	}
}

func TestCommandLineRefusesBadUsage(t *testing.T) {
	t.Setenv("PARLE_STATE", t.TempDir())
	cases := [][]string{
		{},
		{"review"},
		{"ask", "claude:s1"},
		{"ask", "claude:s1", "r"},
		{"ask", "claude:s1", "", "r", "a"},
		{"end"},
		{"sweep", "1", "2"},
		{"sweep", "soon"},
	}
	for _, args := range cases {
		if _, errOut, code := runParle(t, false, args...); code != 2 || !strings.HasPrefix(errOut, "parle: ") {
			t.Errorf("%q = %d, %q; want usage error 2", args, code, errOut)
		}
	}
	if _, errOut, code := runParle(t, false, "end", "bad"); code != 1 || !strings.Contains(errOut, "parle end: caller") {
		t.Errorf("end bad caller = %d, %q", code, errOut)
	}
	if _, errOut, code := runParle(t, false, "ask", "nope", "codex", "r", "a"); code != 1 || !strings.Contains(errOut, "parle ask: caller") {
		t.Errorf("ask bad caller = %d, %q", code, errOut)
	}
	t.Setenv("PARLE_LIMIT", "soon")
	if _, errOut, code := runParle(t, false, "sweep"); code != 1 || !strings.Contains(errOut, "PARLE_LIMIT") {
		t.Errorf("bad PARLE_LIMIT = %d, %q", code, errOut)
	}
}

func TestEndAndSweepWithoutSessionsSucceed(t *testing.T) {
	state := t.TempDir()
	t.Setenv("PARLE_STATE", state)
	t.Setenv("PARLE_LIMIT", "")
	if _, errOut, code := runParle(t, false, "end", "claude:s1"); code != 0 {
		t.Errorf("end = %d, %q", code, errOut)
	}
	if _, errOut, code := runParle(t, false, "sweep", "0"); code != 0 {
		t.Errorf("sweep = %d, %q", code, errOut)
	}
	if _, err := os.Stat(filepath.Join(state, "claude-s1")); !os.IsNotExist(err) {
		t.Errorf("end created state: %v", err)
	}
}

// TestMain lets a test start this test binary as the parle command, so signal
// handling in main is exercised in a real process.
func TestMain(m *testing.M) {
	if os.Getenv("PARLE_RUN_MAIN") == "1" {
		main()
		return
	}
	os.Exit(m.Run())
}

const cmdFakeCodex = `#!/bin/sh
if [ "$1" = archive ]; then echo "$2" >> "$FAKE_LOG/archived"; exit 0; fi
echo codex >> "$FAKE_LOG/order"
cat > /dev/null
out=""; prev=""
for a in "$@"; do [ "$prev" = "-o" ] && out=$a; prev=$a; done
echo '{"type":"thread.started","thread_id":"thread-7"}'
if [ "$FAKE_HANG" = 1 ]; then : > "$FAKE_LOG/started"; exec sleep 30; fi
printf 'codex answer' > "$out"
`

const cmdFakeClaude = `#!/bin/sh
echo claude >> "$FAKE_LOG/order"
cat > /dev/null
printf '{"type":"result","is_error":false,"result":"claude answer"}\n'
`

type cmdEnv struct {
	root, log, state, request string
	env                       []string
}

// newCmdEnv puts fake CLIs on a PATH of their own and returns the environment
// for a parle process.
func newCmdEnv(t *testing.T) cmdEnv {
	t.Helper()
	root := t.TempDir()
	e := cmdEnv{root: root, log: filepath.Join(root, "log"), state: filepath.Join(root, "state"), request: filepath.Join(root, "request.md")}
	bin := filepath.Join(root, "bin")
	for _, d := range []string{bin, e.log} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for name, body := range map[string]string{"codex": cmdFakeCodex, "claude": cmdFakeClaude} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(e.request, []byte("Review this.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	e.env = []string{
		"PATH=" + bin + ":/usr/bin:/bin",
		"HOME=" + root,
		"PARLE_STATE=" + e.state,
		"PARLE_LIMIT=60",
		"FAKE_LOG=" + e.log,
	}
	return e
}

func readFile(path string) string {
	data, _ := os.ReadFile(path)
	return strings.TrimSpace(string(data))
}

func TestCompareSignalStopsAndCleansUp(t *testing.T) {
	for _, sig := range []syscall.Signal{syscall.SIGINT, syscall.SIGTERM} {
		t.Run(sig.String(), func(t *testing.T) {
			e := newCmdEnv(t)
			cmd := exec.Command(os.Args[0], "compare", "codex:c1", e.request, filepath.Join(e.root, "cmp"))
			cmd.Env = append(e.env, "PARLE_RUN_MAIN=1", "FAKE_HANG=1")
			var errOut strings.Builder
			cmd.Stderr = &errOut
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			deadline := time.Now().Add(10 * time.Second)
			for {
				if _, err := os.Stat(filepath.Join(e.log, "started")); err == nil {
					break
				}
				if time.Now().After(deadline) {
					_ = cmd.Process.Kill()
					t.Fatal("the first review never started")
				}
				time.Sleep(20 * time.Millisecond)
			}
			start := time.Now()
			if err := cmd.Process.Signal(sig); err != nil {
				t.Fatal(err)
			}
			err := cmd.Wait()
			if exitErr, ok := errors.AsType[*exec.ExitError](err); !ok || exitErr.ExitCode() == 0 {
				t.Errorf("parle exited with %v, want a non-zero status", err)
			}
			if waited := time.Since(start); waited > 10*time.Second {
				t.Errorf("parle took %s to stop", waited)
			}
			if got := readFile(filepath.Join(e.log, "order")); got != "codex" {
				t.Errorf("reviews run = %q, want only the first", got)
			}
			if got := readFile(filepath.Join(e.log, "archived")); got != "thread-7" {
				t.Errorf("archived = %q, want the started Codex session", got)
			}
			entries, _ := os.ReadDir(e.state)
			for _, entry := range entries {
				if entry.Name() != "exchanges.jsonl" {
					t.Errorf("state keeps %s after cancellation", entry.Name())
				}
			}
			if !strings.Contains(errOut.String(), "cancelled") {
				t.Errorf("stderr = %q, want the cancellation", errOut.String())
			}
		})
	}
}

func TestComparePrintsTheIDAndAnswerPaths(t *testing.T) {
	e := newCmdEnv(t)
	for _, kv := range e.env {
		k, v, _ := strings.Cut(kv, "=")
		t.Setenv(k, v)
	}
	outDir := filepath.Join(e.root, "cmp")
	out, errOut, code := runParle(t, false, "compare", "-o", "opus", "--other-model=gpt-x", "claude:s1", e.request, outDir)
	if code != 0 {
		t.Fatalf("compare = %d, %q", code, errOut)
	}
	lines := strings.Split(strings.TrimSpace(out), "\n")
	var id string
	for _, line := range lines {
		if rest, ok := strings.CutPrefix(line, "comparison "); ok {
			id = rest
		}
	}
	if len(id) != 36 || !strings.Contains(out, "own: "+filepath.Join(outDir, "own.md")) || !strings.Contains(out, "other: "+filepath.Join(outDir, "other.md")) {
		t.Errorf("compare printed %q", out)
	}
	if readFile(filepath.Join(outDir, "own.md")) != "claude answer" || readFile(filepath.Join(outDir, "other.md")) != "codex answer" {
		t.Error("answers missing")
	}
}

func TestOptionsAreParsedBeforeArguments(t *testing.T) {
	t.Setenv("PARLE_STATE", t.TempDir())
	for _, args := range [][]string{
		{"ask", "-m"},
		{"ask", "--model=", "claude:s1", "claude", "r", "a"},
		{"ask", "-x", "v", "claude:s1", "r", "a"},
		{"compare", "-o", "m", "claude:s1", "r"},
		{"compare", "--model", "m", "claude:s1", "r", "o"},
	} {
		if _, errOut, code := runParle(t, false, args...); code != 2 || !strings.HasPrefix(errOut, "parle: ") {
			t.Errorf("%q = %d, %q; want usage error 2", args, code, errOut)
		}
	}
	opts, rest, err := parseOptions([]string{"-m", "a", "--", "-b", "c"}, map[string]string{"-m": "model"})
	if err != nil || opts["model"] != "a" || len(rest) != 2 || rest[0] != "-b" {
		t.Errorf("parseOptions = %v, %q, %v", opts, rest, err)
	}
	if _, errOut, code := runParle(t, false, "ask", "-m", "x", "claude:s1", "r", "a"); code != 1 || !strings.Contains(errOut, "needs a named REVIEWER") {
		t.Errorf("model without REVIEWER = %d, %q", code, errOut)
	}
}
