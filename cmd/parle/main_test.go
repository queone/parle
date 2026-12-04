package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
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
	if !strings.Contains(want, "ask CALLER [REVIEWER] REQUEST ANSWER") {
		t.Error("help does not show the optional REVIEWER")
	}
	if strings.Contains(want, "\033") {
		t.Error("help without a color terminal carries an escape sequence")
	}
	colored, _, _ := runParle(t, true, "--help")
	if !strings.Contains(colored, "\033[1;38;5;231mparle\033[0m v"+programVersion) {
		t.Errorf("colored help lacks the bold white name: %q", strings.SplitN(colored, "\n", 2)[0])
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
