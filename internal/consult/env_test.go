package consult

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// processOnly is set in the process environment only, so a child that sees it
// inherited the process's environment.
const processOnly = "PARLE_TEST_PROCESS_ONLY"

// TestMain points the home folders at one empty throwaway folder before any
// test runs, so a fixture that misses Config.Env cannot write the user's
// files through them, and fails the run if anything lands there.
func TestMain(m *testing.M) {
	guard, err := os.MkdirTemp("", "parle-home-guard.")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	for _, k := range []string{"HOME", "XDG_CONFIG_HOME", "CODEX_HOME", "CLAUDE_CONFIG_DIR"} {
		os.Setenv(k, guard)
	}
	os.Setenv(processOnly, "1")
	code := m.Run()
	if entries, err := os.ReadDir(guard); err != nil || len(entries) != 0 {
		fmt.Fprintf(os.Stderr, "the throwaway home folder %s is not empty after the tests: %v\n", guard, err)
		code = 1
	} else {
		os.Remove(guard)
	}
	os.Exit(code)
}

// envDump writes a program to dir/name that records its environment in a
// file and prints a version line. It returns the program and the file.
func envDump(t *testing.T, dir, name string) (program, record string) {
	t.Helper()
	program, record = filepath.Join(dir, name), filepath.Join(t.TempDir(), "env")
	script := fmt.Sprintf("#!/bin/sh\nenv > %q\necho fake 1.0\n", record)
	if err := os.WriteFile(program, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return program, record
}

// sawEnv reads what a program from envDump recorded.
func sawEnv(t *testing.T, record string) []string {
	t.Helper()
	data, err := os.ReadFile(record)
	if err != nil {
		t.Fatalf("the child recorded no environment: %v", err)
	}
	return strings.Split(strings.TrimSpace(string(data)), "\n")
}

func TestEachChildGetsTheConfigsEnvironment(t *testing.T) {
	t.Parallel()
	bin := t.TempDir()
	env := []string{"PATH=" + bin + ":/usr/bin:/bin", "PARLE_TEST_ENV_ONLY=1", "GIT_DIR=/elsewhere"}
	cfg := Config{Env: env, Limit: 10 * time.Second, Now: time.Now}
	// want is a copy, since env and cfg.Env share one array.
	want := slices.Clone(env)
	check := func(what, record string, git bool) {
		t.Helper()
		got := sawEnv(t, record)
		if !slices.Contains(got, "PARLE_TEST_ENV_ONLY=1") {
			t.Errorf("%s: the child lacks the variable that only Env holds: %q", what, got)
		}
		for _, kv := range got {
			if strings.HasPrefix(kv, processOnly+"=") {
				t.Errorf("%s: the child inherited the process environment: %q", what, got)
			}
		}
		if git == slices.Contains(got, "GIT_DIR=/elsewhere") {
			t.Errorf("%s: GIT_DIR passed = %v, want %v", what, git, !git)
		}
	}
	ctx := context.Background()

	probe, record := envDump(t, bin, "probe")
	if _, err := cfg.probeVersion(ctx, probe); err != nil {
		t.Fatal(err)
	}
	check("version probe", record, false)

	archive, record := envDump(t, bin, "archive")
	if err := cfg.archiveCodex(archive, "id"); err != nil {
		t.Fatal(err)
	}
	check("archive call", record, false)

	// The reviewer is named, not pinned, so the call also finds it on Env's PATH.
	_, record = envDump(t, bin, "parle-test-reviewer")
	dir := t.TempDir()
	call := reviewerCall{ctx: ctx, cfg: cfg, dir: dir, scratch: dir}
	if code, started, err := call.run("parle-test-reviewer", nil, &strings.Builder{}); err != nil || !started || code != 0 {
		t.Fatalf("reviewer call: %d, %v, %v", code, started, err)
	}
	check("reviewer", record, false)

	git, record := envDump(t, bin, "git")
	if _, _, err := newGitRunner(cfg, ctx, git).run(dir, "version"); err != nil {
		t.Fatal(err)
	}
	check("git", record, true)
	if !slices.Equal(cfg.Env, want) {
		t.Errorf("git's filter changed Env: %q", cfg.Env)
	}
}

func TestLookupWithASetEnvSearchesOnlyItsAbsolutePath(t *testing.T) {
	t.Parallel()
	const name = "parle-test-lookup-tool"
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	// Each earlier folder holds a file that the lookup must pass over: one
	// in a relative entry, one that is not executable, and one that only
	// others may run.
	relative, plain, others, runnable := t.TempDir(), t.TempDir(), t.TempDir(), t.TempDir()
	dirs := []string{relative, plain, runnable}
	modes := map[string]os.FileMode{relative: 0o755, plain: 0o644, others: 0o641, runnable: 0o755}
	if os.Geteuid() != 0 {
		// root may run a file that any execute bit allows.
		dirs = []string{relative, plain, others, runnable}
	}
	for dir, mode := range modes {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte("#!/bin/sh\n"), mode); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(path, mode); err != nil {
			t.Fatal(err)
		}
	}
	rel, err := filepath.Rel(wd, relative)
	if err != nil || filepath.IsAbs(rel) {
		t.Fatalf("no relative path to %s: %q, %v", relative, rel, err)
	}
	dirs[0] = rel
	cfg := Config{Env: []string{"PATH=" + strings.Join(dirs, string(os.PathListSeparator))}}
	if got, err := cfg.lookPath(name); err != nil || got != filepath.Join(runnable, name) {
		t.Errorf("lookPath = %q, %v; want %s", got, err, filepath.Join(runnable, name))
	}
	// sh is on the process PATH, but not on this one.
	if got, err := cfg.lookPath("sh"); err == nil {
		t.Errorf("lookPath found sh at %q through the process PATH", got)
	}
}

//gavel:serial sets PATH and a process variable to check the nil-Env path
func TestNilEnvReadsTheProcess(t *testing.T) {
	bin := t.TempDir()
	program, record := envDump(t, bin, "parle-test-nil-env-probe")
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("PARLE_TEST_NIL_ENV", "1")
	cfg := Config{}
	found, err := cfg.lookPath("parle-test-nil-env-probe")
	if err != nil || found != program {
		t.Fatalf("lookPath = %q, %v; want %s", found, err, program)
	}
	if _, err := cfg.probeVersion(context.Background(), found); err != nil {
		t.Fatal(err)
	}
	if got := sawEnv(t, record); !slices.Contains(got, "PARLE_TEST_NIL_ENV=1") {
		t.Errorf("the child lacks the process variable: %q", got)
	}
}
