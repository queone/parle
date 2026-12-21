package consult

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

// twoReviewers gives each reviewer type settings of its own, none a default.
var twoReviewers = map[string]ReviewerSettings{
	"claude": {Model: "claude-file", Effort: "low"},
	"codex":  {Model: "gpt-file", Effort: "xhigh"},
}

// sentSettings reports whether a reviewer CLI's arguments carry the model and effort.
func sentSettings(reviewer string, args []string, model, effort string) bool {
	if reviewer == "claude" {
		return containsRun(args, "--model", model) && containsRun(args, "--effort", effort)
	}
	return containsRun(args, "-m", model) && containsRun(args, "-c", fmt.Sprintf("model_reasoning_effort=%q", effort))
}

func checkRecord(t *testing.T, rec exchange, reviewer, model, effort string) {
	t.Helper()
	if rec.Reviewer != reviewer || rec.RequestedModel != model || rec.Effort != effort {
		t.Errorf("record = %s %q %q, want %s %q %q", rec.Reviewer, rec.RequestedModel, rec.Effort, reviewer, model, effort)
	}
}

func TestEachReviewerTypeUsesItsOwnFileSettings(t *testing.T) {
	t.Parallel()
	for _, reviewer := range []string{"claude", "codex"} {
		want := twoReviewers[reviewer]
		t.Run("ask "+reviewer, func(t *testing.T) {
			t.Parallel()
			e := newFakeEnv(t)
			var errOut bytes.Buffer
			e.cfg.Stderr, e.cfg.Reviewers = &errOut, twoReviewers
			if err := Ask(context.Background(), e.cfg, mustCaller(t, "claude:s1"), reviewer, "", e.request, e.answer()); err != nil {
				t.Fatal(err)
			}
			if args, _ := e.call(t, reviewer, 0); !sentSettings(reviewer, args, want.Model, want.Effort) {
				t.Errorf("args %q lack %v", args, want)
			}
			checkRecord(t, readExchanges(t, e.cfg.StateRoot)[0], reviewer, want.Model, want.Effort)
			if !strings.Contains(errOut.String(), fmt.Sprintf("effort requested %q", want.Effort)) {
				t.Errorf("stderr = %q", errOut.String())
			}
		})
	}
	t.Run("fallback", func(t *testing.T) {
		t.Parallel()
		e := newFakeEnv(t)
		var errOut bytes.Buffer
		e.cfg.Stderr, e.cfg.Reviewers = &errOut, twoReviewers
		e.setenv("FAKE_FAIL_CODEX", "1")
		if err := Ask(context.Background(), e.cfg, mustCaller(t, "claude:s1"), "", "", e.request, e.answer()); err != nil {
			t.Fatal(err)
		}
		recs := readExchanges(t, e.cfg.StateRoot)
		if len(recs) != 2 {
			t.Fatalf("%d records, want 2", len(recs))
		}
		for i, reviewer := range []string{"codex", "claude"} {
			want := twoReviewers[reviewer]
			if args, _ := e.call(t, reviewer, 0); !sentSettings(reviewer, args, want.Model, want.Effort) {
				t.Errorf("%s args %q lack %v", reviewer, args, want)
			}
			checkRecord(t, recs[i], reviewer, want.Model, want.Effort)
		}
		if !strings.Contains(errOut.String(), "answered by claude;") || !strings.Contains(errOut.String(), `effort requested "low"`) {
			t.Errorf("stderr = %q, want the answering type's effort", errOut.String())
		}
	})
	t.Run("compare", func(t *testing.T) {
		t.Parallel()
		e := newFakeEnv(t)
		e.cfg.Reviewers = twoReviewers
		if _, err := Compare(context.Background(), e.cfg, mustCaller(t, "claude:s1"), "", "", e.request, filepath.Join(e.root, "parle.cmp")); err != nil {
			t.Fatal(err)
		}
		recs := readExchanges(t, e.cfg.StateRoot)
		for i, reviewer := range []string{"claude", "codex"} {
			want := twoReviewers[reviewer]
			if args, _ := e.call(t, reviewer, 0); !sentSettings(reviewer, args, want.Model, want.Effort) {
				t.Errorf("%s args %q lack %v", reviewer, args, want)
			}
			checkRecord(t, recs[i], reviewer, want.Model, want.Effort)
		}
	})
}

// A resumed session keeps its stored model and takes the effort of the new file.
func TestResumedAskKeepsItsModelAndTakesTheNewEffort(t *testing.T) {
	t.Parallel()
	for _, reviewer := range []string{"claude", "codex"} {
		t.Run(reviewer, func(t *testing.T) {
			t.Parallel()
			e := newFakeEnv(t)
			for n, s := range []ReviewerSettings{{Model: "first-m", Effort: "low"}, {Model: "second-m", Effort: "max"}} {
				e.cfg.Reviewers = map[string]ReviewerSettings{reviewer: s}
				if err := Ask(context.Background(), e.cfg, mustCaller(t, "claude:s1"), reviewer, "", e.request, e.answer()); err != nil {
					t.Fatal(err)
				}
				args, _ := e.call(t, reviewer, n)
				if !sentSettings(reviewer, args, "first-m", s.Effort) || slices.Contains(args, "second-m") {
					t.Errorf("call %d args %q, want first-m at %s", n, args, s.Effort)
				}
			}
		})
	}
}

func TestConfigPathIsNeverRelativeToTheWorkingFolder(t *testing.T) {
	t.Parallel()
	for value, want := range map[string]string{
		"/x":     "/x/parle/config.json",
		"":       "/home/u/.config/parle/config.json",
		"conf":   "/home/u/.config/parle/config.json",
		"./conf": "/home/u/.config/parle/config.json",
	} {
		if got := ConfigPath(func(string) string { return value }, "/home/u"); got != want {
			t.Errorf("XDG_CONFIG_HOME=%q gives %s, want %s", value, got, want)
		}
	}
}

func TestLoadReviewers(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "config.json")
	if got, err := LoadReviewers(path); err != nil || len(got) != 0 {
		t.Errorf("no file = %v, %v", got, err)
	}
	for body, want := range map[string]map[string]ReviewerSettings{
		`{}`:                              {},
		`{"codex": {}}`:                   {"codex": {}},
		`{"codex": {"model": "gpt-x"}}`:   {"codex": {Model: "gpt-x"}},
		`{"codex": {"model": " gpt-x "}}`: {"codex": {Model: "gpt-x"}},
		`{"claude": {"effort": "max"}}`:   {"claude": {Effort: "max"}},
	} {
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if got, err := LoadReviewers(path); err != nil || fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("%s = %v, %v; want %v", body, got, err, want)
		}
	}
	for body, fault := range map[string]string{
		``:                                     "EOF",
		`{"codex": `:                           "EOF",
		`null`:                                 "JSON object",
		`[]`:                                   "array",
		`{} {}`:                                "after top-level value",
		`{"gemini": {}}`:                       `"gemini"`,
		`{"Codex": {}}`:                        `"Codex"`,
		`{"codex": null}`:                      "codex must be an object",
		`{"codex": "gpt-x"}`:                   "/codex",
		`{"codex": {"speed": "fast"}}`:         `"codex.speed"`,
		`{"codex": {"Model": "gpt-x"}}`:        `"codex.Model"`,
		`{"codex": {"model": null}}`:           "codex.model must be a string",
		`{"codex": {"model": 6}}`:              "codex.model must be a string",
		`{"codex": {"model": " "}}`:            "codex.model is blank",
		`{"codex": {"model": " -c"}}`:          "codex.model",
		`{"claude": {"effort": "extreme"}}`:    `claude.effort "extreme"`,
		`{"claude": {"effort": ""}}`:           `claude.effort ""`,
		`{"codex": {"model":"a","model":"b"}}`: "duplicate",
	} {
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadReviewers(path); err == nil || !strings.Contains(err.Error(), fault) || !strings.Contains(err.Error(), path) {
			t.Errorf("%s: error %v, want %q and the path", body, err, fault)
		}
	}
	pipe := filepath.Join(t.TempDir(), "config.json")
	if err := unix.Mkfifo(pipe, 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "config.json")
	if err := os.Symlink(filepath.Join(t.TempDir(), "gone"), link); err != nil {
		t.Fatal(err)
	}
	for _, unreadable := range []string{link, pipe, t.TempDir()} {
		if _, err := LoadReviewers(unreadable); err == nil || !strings.Contains(err.Error(), unreadable) {
			t.Errorf("unreadable %s: %v", unreadable, err)
		}
	}
}

// A dotfiles folder that moved leaves a broken link above the file. That stops
// the command, while a good link to a folder with no file does not.
func TestLoadReviewersFollowsFolderLinks(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	target := filepath.Join(root, "dotfiles")
	link := filepath.Join(root, "config")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(link, "parle", "config.json")
	if _, err := LoadReviewers(path); err == nil || !strings.Contains(err.Error(), path) || !strings.Contains(err.Error(), "target of the link "+link+" is missing") {
		t.Errorf("broken folder link: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(target, "parle"), 0o700); err != nil {
		t.Fatal(err)
	}
	if got, err := LoadReviewers(path); err != nil || len(got) != 0 {
		t.Errorf("good link and no file = %v, %v", got, err)
	}
	if err := os.WriteFile(path, []byte(`{"codex": {"model": "gpt-x"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := LoadReviewers(path); err != nil || got["codex"].Model != "gpt-x" {
		t.Errorf("good link and a file = %v, %v", got, err)
	}
}

func TestLoadReviewersNamesAPermissionFault(t *testing.T) {
	t.Parallel()
	if os.Geteuid() == 0 {
		t.Skip("root reads every file")
	}
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{}`), 0o000); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadReviewers(path); err == nil || !strings.Contains(err.Error(), path) || !strings.Contains(err.Error(), "permission denied") {
		t.Errorf("unreadable file: %v", err)
	}
}
