package consult

import (
	"bytes"
	"context"
	"encoding/json"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

// keptBase is how a later ask -d names its base in the header and on stderr.
const keptBase = "against the copies that parle kept at this session's last ask -d, and "

// questions is what parle adds to each request that carries a diff.
const questions = "Can each test fail? Which behaviors in the diff did the original request not name?"

// reviewedPath is the folder of the copies that the caller's asks kept.
func (g *gitEnv) reviewedPath() string {
	return filepath.Join(g.cfg.callerDir(g.caller), reviewedDir)
}

// asks is the number of asks that the caller's exchange counts.
func (g *gitEnv) asks() int {
	g.t.Helper()
	b, err := loadBudget(g.cfg.callerDir(g.caller))
	if err != nil {
		g.t.Fatal(err)
	}
	return b.Asks
}

// noDiff fails the test unless the ask reached a reviewer with no diff, for
// the reason that holds want.
func (a diffAsk) noDiff(t *testing.T, want string) {
	t.Helper()
	a.good(t)
	if row := builtRow(a.header); a.diff != "" || !strings.HasPrefix(row, "- "+headerNoDiff) || !strings.Contains(row, want) {
		t.Errorf("want no diff with %q:\n%s\n%s", want, row, a.diff)
	}
}

func TestLaterDiffHoldsOnlyTheEditsSinceTheLastAsk(t *testing.T) {
	t.Parallel()
	for _, commit := range []bool{true, false} {
		name := "a repository with a commit"
		if !commit {
			name = "a repository with no commit"
		}
		t.Run(name, func(t *testing.T) {
			g := newGitEnv(t)
			base := "the empty tree"
			if commit {
				g.write("a.go", "a-old\n")
				g.write("b.go", "b-old\n")
				g.write("c.go", "c-old\n")
				g.commitAll()
				base = "the commit " + g.git("rev-parse", "HEAD")
			} else {
				if err := os.RemoveAll(filepath.Join(g.work, ".git")); err != nil {
					t.Fatal(err)
				}
				g.git("init", "-q", "-b", "main")
			}
			g.write("a.go", "a-new\n")
			g.write("c.go", "c-new\n")
			first := g.ask().good(t)
			if !hasLines(section(first.diff, "a.go"), "+a-new") || !hasLines(section(first.diff, "c.go"), "+c-new") ||
				strings.Contains(builtRow(first.header), "parle kept") {
				t.Fatalf("the first ask -d did not send the full diff:\n%s\n%s", builtRow(first.header), first.diff)
			}

			// An edit outside the first diff, and a revert of one file in it.
			g.write("b.go", "b-new\n")
			if commit {
				g.write("a.go", "a-old\n")
			} else if err := os.Remove(filepath.Join(g.work, "a.go")); err != nil {
				t.Fatal(err)
			}
			second := g.ask().good(t)
			if !hasLines(section(second.diff, "b.go"), "+b-new") || !hasLines(section(second.diff, "a.go"), "-a-new") {
				t.Errorf("the second diff lacks an edit made since the first ask:\n%s", second.diff)
			}
			if commit && !hasLines(section(second.diff, "a.go"), "+a-old") {
				t.Errorf("the second diff does not show the revert against the reviewed copy:\n%s", second.diff)
			}
			if section(second.diff, "c.go") != "" || strings.Count(second.diff, "diff --git ") != 2 {
				t.Errorf("the second diff sends work that the first ask reviewed:\n%s", second.diff)
			}
			want := "the diff of 2 files in the working tree " + realPath(t, g.work) + " " + keptBase + base + " for each other file."
			if row := builtRow(second.header); !strings.Contains(row, want) || !strings.Contains(second.stderr, keptBase+base) {
				t.Errorf("built row = %q, want %q, on stderr too:\n%s", row, want, second.stderr)
			}
			if !strings.Contains(first.body, questions) || second.body != "Review the change.\n\n\n"+wantPreExisting {
				t.Errorf("the first request lacks the test and behavior questions, or the second holds more than the pre-existing mark: %q", second.body)
			}
			if !strings.Contains(first.body, wantPreExisting) || !strings.HasSuffix(first.header+"\n", wantRules) ||
				!strings.HasSuffix(second.header+"\n", wantRules) {
				t.Errorf("an ask -d request lacks the review rules or the pre-existing mark:\n%s\n%q\n%s", first.header, first.body, second.header)
			}

			// parle end clears the exchange, and the next diff is full again.
			if err := End(g.cfg, g.caller, false); err != nil {
				t.Fatal(err)
			}
			if exists(g.reviewedPath()) {
				t.Error("parle end left the kept copies")
			}
			third := g.ask().good(t)
			if !hasLines(section(third.diff, "c.go"), "+c-new") || !hasLines(section(third.diff, "b.go"), "+b-new") ||
				section(third.diff, "a.go") != "" || strings.Contains(builtRow(third.header), "parle kept") {
				t.Errorf("after parle end, the diff is not the full one:\n%s\n%s", builtRow(third.header), third.diff)
			}
		})
	}
}

func TestKeptCopiesLeaveGitAloneAndOutliveOtherAsks(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	g.cfg.Asks = 20
	g.write(".gitattributes", "*.txt filter=cl\n")
	g.write("a.txt", "a-old\n")
	g.write("staged.txt", "staged-old\n")
	g.commitAll()
	g.write("staged.txt", "staged-new\n")
	g.git("add", "staged.txt")
	g.git("stash", "push", "-q", "--keep-index")
	g.write("staged.txt", "staged-new\n")
	g.git("add", "staged.txt")
	program, mark := g.marker("clean")
	g.git("config", "filter.cl.clean", program)
	g.write("a.txt", "a-new\n")
	g.write("new.txt", "new-1\n")
	g.bigFile("big.bin")
	const left = "Left out: big.bin (above 10 MiB)."

	state := func() (map[string]string, string) {
		return gitFiles(t, filepath.Join(g.work, ".git")), g.git("for-each-ref") + "\n" + g.git("stash", "list")
	}
	files, refs := state()
	same := func(when string) {
		t.Helper()
		now, nowRefs := state()
		if len(now) != len(files) || nowRefs != refs || refs == "\n" {
			t.Errorf("%s: git's folder holds %d files and held %d, or its refs and stash changed:\n%s\n%s", when, len(now), len(files), refs, nowRefs)
		}
		for path, was := range files {
			if now[path] != was {
				t.Errorf("%s: %s changed", when, path)
			}
		}
		if exists(mark) {
			t.Errorf("%s: the clean filter ran", when)
		}
	}
	first := g.ask().good(t)
	if !hasLines(section(first.diff, "a.txt"), "+a-new") || !hasLines(section(first.diff, "staged.txt"), "+staged-new") ||
		!hasLines(section(first.diff, "new.txt"), "+new-1") || !strings.Contains(first.header, "- "+left+"\n") {
		t.Fatalf("the first diff lacks a changed file, or names no left-out file:\n%s\n%s", first.header, first.diff)
	}
	same("after the first ask -d")
	kept, err := os.ReadFile(filepath.Join(g.reviewedPath(), reviewedIndex))
	if err != nil {
		t.Fatal(err)
	}

	// None of these asks changes the kept copies: one whose reviewer fails,
	// a plain one, and two that compare no working tree, one with no plan,
	// which stops, and one with a plan.
	g.write("new.txt", "new-2\n")
	g.setenv("FAKE_FAIL_CODEX", "1")
	if a := g.ask(); a.err == nil {
		t.Fatal("the reviewer did not fail")
	}
	g.setenv("FAKE_FAIL_CODEX", "")
	g.cfg.Diff = false
	g.ask().good(t)
	g.cfg.Diff = true
	g.setenv("FAKE_GIT_VERSION", "2.44.9")
	copies := g.keptFiles()
	if a := g.ask(); a.err == nil || a.ran || !strings.Contains(a.err.Error(), "git 2.44.9 is older than") {
		t.Fatalf("an ask -d that git cannot serve, with no plan: ran=%v err=%v", a.ran, a.err)
	}
	if !maps.Equal(g.keptFiles(), copies) {
		t.Error("an ask -d that could attach none of the work changed the kept copies or the record")
	}
	g.cfg.Plan = g.write("../plan.md", "The plan.\n")
	plan := g.ask()
	plan.noDiff(t, "git 2.44.9 is older than")
	g.planOnly(plan)
	g.cfg.Plan = ""
	g.setenv("FAKE_GIT_VERSION", "")
	if now, err := os.ReadFile(filepath.Join(g.reviewedPath(), reviewedIndex)); err != nil || !bytes.Equal(now, kept) {
		t.Errorf("an ask that delivered no compared diff changed the kept copies: %v\n%s\n%s", err, kept, now)
	}
	later := g.ask().good(t)
	if !hasLines(section(later.diff, "new.txt"), "-new-1", "+new-2") || strings.Count(later.diff, "diff --git ") != 1 {
		t.Errorf("the later diff does not compare with the first ask's copies:\n%s", later.diff)
	}
	if !strings.Contains(later.header, "- "+left+"\n") || !strings.Contains(later.header+"\n", "\n"+headerPartial+"\n") {
		t.Errorf("the later ask does not name the left-out file again:\n%s", later.header)
	}
	same("after a later ask -d")
}

func TestFullDiffFormsReplaceTheKeptCopies(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	g.cfg.Asks = 20
	g.write("a.txt", "a-first\n")
	g.write("b.txt", "b-old\n")
	g.commitAll()
	first := g.git("rev-parse", "HEAD")
	g.write("a.txt", "a-old\n")
	g.commitAll()
	head := g.git("rev-parse", "HEAD")
	g.write("a.txt", "a-new\n")
	g.ask().good(t)
	g.write("b.txt", "b-new\n")
	// full checks the diff, and the base that the header and stderr name.
	full := func(a diffAsk, base, id, was string) diffAsk {
		t.Helper()
		a.good(t)
		if !hasLines(section(a.diff, "a.txt"), "-"+was, "+a-new") || !hasLines(section(a.diff, "b.txt"), "-b-old", "+b-new") ||
			!strings.Contains(builtRow(a.header), "against "+base+" "+id+".") ||
			!strings.Contains(a.stderr, "parle: attached "+reviewDiff+": the diff of 2 files in the working tree "+realPath(t, g.work)+" against "+base+" "+id+", ") {
			t.Errorf("want the full diff against %s %s:\n%s\n%s\n%s", base, id, builtRow(a.header), a.stderr, a.diff)
		}
		return a
	}
	const recorded = "the base of this session's earlier ask -d, the commit"
	// --full keeps the base of the exchange, which is the last commit here.
	g.cfg.Full = true
	full(g.ask(), recorded, head, "a-old")
	g.cfg.Full = false
	// The full diff replaced the kept copies, so nothing is new since.
	g.ask().noDiff(t, "no checked file is new or differs from the copies that parle kept at this session's last ask -d, and the commit "+head)
	// A base alone sends the full diff against that commit, and the asks
	// after it compare every other file with that commit.
	g.cfg.Base = first
	chosen := full(g.ask(), "the caller's chosen commit", first, "a-first")
	g.cfg.Base = ""
	g.ask().noDiff(t, "no checked file is new or differs from the copies that parle kept at this session's last ask -d, and the commit "+first)
	// --full alone keeps that base: the reviewer gets the same diff again,
	// not the diff against the last commit.
	g.cfg.Full = true
	if kept := full(g.ask(), recorded, first, "a-first"); kept.diff != chosen.diff {
		t.Errorf("--full after a base sent another diff:\n%s\nwant\n%s", kept.diff, chosen.diff)
	}
	g.cfg.Base = first
	full(g.ask(), "the caller's chosen commit", first, "a-first")

	// A delivered full diff of a clean tree leaves no kept copy, so the next
	// ask -d does not send the reverts.
	g.cfg.Base = head
	g.write("a.txt", "a-old\n")
	g.write("b.txt", "b-old\n")
	g.ask().noDiff(t, "no checked file is new or differs from the caller's chosen commit "+head)
	g.cfg.Base, g.cfg.Full = "", false
	g.ask().noDiff(t, "no checked file is new or differs from the copies that parle kept")

	g.cfg.Diff, g.cfg.Full = false, true
	calls, asks := g.calls("codex"), g.asks()
	if a := g.ask(); a.err == nil || a.ran || !strings.Contains(a.err.Error(), "--full needs ask -d") || g.calls("codex") != calls || g.asks() != asks {
		t.Errorf("--full without -d: ran=%v err=%v", a.ran, a.err)
	}
}

// keptBehindHead leaves an exchange whose kept record holds a base behind the
// last commit: a delivered ask -d compared a-new with first, where the last
// commit holds a-old.
func keptBehindHead(t *testing.T) (g *gitEnv, first, head string) {
	t.Helper()
	g = newGitEnv(t)
	g.write("a.txt", "a-first\n")
	g.commitAll()
	first = g.git("rev-parse", "HEAD")
	g.write("a.txt", "a-old\n")
	g.commitAll()
	head = g.git("rev-parse", "HEAD")
	g.write("a.txt", "a-new\n")
	g.cfg.Base = first
	g.ask().good(t)
	g.cfg.Base = ""
	return g, first, head
}

// attachedAgainst is how stderr names the base of a diff of one file.
func (g *gitEnv) attachedAgainst(base string) string {
	g.t.Helper()
	return "parle: attached " + reviewDiff + ": the diff of 1 file in the working tree " + realPath(g.t, g.work) + " against " + base + ", "
}

// The record of another working tree holds the base of other work, so --full
// compares with the last commit there, also when git can read that base.
func TestFullInAnotherWorkingTreeComparesWithTheLastCommit(t *testing.T) {
	t.Parallel()
	g, first, head := keptBehindHead(t)
	linked := filepath.Join(g.root, "linked")
	g.git("worktree", "add", "-q", "-b", "side", linked)
	if got := g.gitIn(linked, "rev-parse", "HEAD"); got != head || g.gitIn(linked, "cat-file", "-t", first) != "commit" {
		t.Fatalf("the linked tree is at %s, want %s, with the kept base readable", got, head)
	}
	g.cfg.Dir, g.work = linked, linked
	g.write("a.txt", "a-side\n")
	g.cfg.Full = true
	a := g.ask().good(t)
	if !hasLines(section(a.diff, "a.txt"), "-a-old", "+a-side") || strings.Contains(a.diff, "a-first") ||
		!strings.Contains(a.stderr, g.attachedAgainst("the last commit "+head)) {
		t.Errorf("--full in another working tree did not compare with the last commit %s:\n%s\n%s", head, a.stderr, a.diff)
	}
}

// Each stop over the kept copies ends with one hint, and each command that
// the hint names recovers from that stop with the base that the hint gives.
// The mark of an unfinished save is about the copies: --full still keeps the
// base of the record.
func TestStopOverKeptCopiesNamesBothRecoveries(t *testing.T) {
	t.Parallel()
	const hint = "; run parle ask -d --full to send the full diff against the base of this exchange's earlier ask -d, " +
		"or against the last commit when parle cannot use that base; or run parle ask -d -b REV to send it against the commit REV"
	for _, recovery := range []string{"ask -d --full", "ask -d -b REV"} {
		t.Run(recovery, func(t *testing.T) {
			g, first, head := keptBehindHead(t)
			g.write("a.txt", "a-newer\n")
			if err := os.WriteFile(filepath.Join(g.cfg.callerDir(g.caller), reviewedStale), nil, 0o600); err != nil {
				t.Fatal(err)
			}
			calls := g.calls("codex")
			if a := g.ask(); a.err == nil || a.ran || g.calls("codex") != calls || !strings.HasSuffix(a.err.Error(), hint) {
				t.Fatalf("ask -d: ran=%v err=%v, want a stop that ends with %q", a.ran, a.err, hint)
			}
			was, base := "a-first", "the base of this session's earlier ask -d, the commit "+first
			if g.cfg.Full = true; recovery == "ask -d -b REV" {
				g.cfg.Full, g.cfg.Base = false, head
				was, base = "a-old", "the caller's chosen commit "+head
			}
			b := g.ask().good(t)
			if !hasLines(section(b.diff, "a.txt"), "-"+was, "+a-newer") || !strings.Contains(b.stderr, g.attachedAgainst(base)) {
				t.Errorf("%s did not send the full diff against %s:\n%s\n%s", recovery, base, b.stderr, b.diff)
			}
			// The recovery kept new copies, so a plain ask -d works again.
			g.cfg.Full, g.cfg.Base = false, ""
			g.ask().noDiff(t, "the copies that parle kept")
		})
	}
}

// --full reads the record's version, working tree, and base alone. A record
// that it cannot read gives the last commit without a wait, and a git that
// fails on the kept base stops the ask, so no passing fault changes the base.
func TestFullReadsOnlyTheBaseOfTheRecord(t *testing.T) {
	t.Parallel()
	index := func(g *gitEnv) string { return filepath.Join(g.reviewedPath(), reviewedIndex) }
	cases := map[string]struct {
		harm func(g *gitEnv, first string)
		// base is what stderr names; "" when the ask must stop with stop.
		base func(first, head string) string
		stop string
	}{
		"a record with a path that does not decode": {
			harm: func(g *gitEnv, _ string) {
				data, err := os.ReadFile(index(g))
				var record map[string]any
				if err == nil {
					err = json.Unmarshal(data, &record)
				}
				if err != nil {
					g.t.Fatal(err)
				}
				record["paths"] = []any{map[string]any{"path": "%"}}
				if data, err = json.Marshal(record); err == nil {
					err = os.WriteFile(index(g), data, 0o600)
				}
				if err != nil {
					g.t.Fatal(err)
				}
			},
			base: func(first, _ string) string { return "the base of this session's earlier ask -d, the commit " + first },
		},
		"a pipe in the record's place": {
			harm: func(g *gitEnv, _ string) {
				if err := os.Remove(index(g)); err != nil {
					g.t.Fatal(err)
				}
				if err := syscall.Mkfifo(index(g), 0o600); err != nil {
					g.t.Fatal(err)
				}
			},
			base: func(_, head string) string { return "the last commit " + head },
		},
		"a git that fails on the kept base": {
			harm: func(g *gitEnv, first string) { g.setenv("FAKE_GIT_FAIL", first+"^{commit}") },
			stop: "git rev-parse failed in ",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			g, first, head := keptBehindHead(t)
			g.write("a.txt", "a-newer\n")
			tc.harm(g, first)
			g.cfg.Full = true
			calls := g.calls("codex")
			a := g.ask()
			if tc.stop != "" {
				if a.err == nil || a.ran || g.calls("codex") != calls || g.asks() != 1 || !strings.Contains(a.err.Error(), tc.stop) {
					t.Errorf("--full: ran=%v, %d asks counted, err=%v, want a stop with %q", a.ran, g.asks(), a.err, tc.stop)
				}
				return
			}
			if a.good(t); !strings.Contains(a.stderr, g.attachedAgainst(tc.base(first, head))) {
				t.Errorf("--full did not compare with %s:\n%s", tc.base(first, head), a.stderr)
			}
		})
	}
}

func TestUnusableKeptCopiesStopTheAsk(t *testing.T) {
	t.Parallel()
	// rewrite changes the record of the kept copies.
	rewrite := func(g *gitEnv, change func(s *reviewedState)) {
		g.t.Helper()
		path := filepath.Join(g.reviewedPath(), reviewedIndex)
		data, err := os.ReadFile(path)
		var s reviewedState
		if err == nil {
			err = json.Unmarshal(data, &s)
		}
		if err != nil {
			g.t.Fatal(err)
		}
		change(&s)
		if data, err = json.Marshal(s); err == nil {
			err = os.WriteFile(path, data, 0o600)
		}
		if err != nil {
			g.t.Fatal(err)
		}
	}
	cases := map[string]struct {
		harm func(g *gitEnv)
		why  string
	}{
		"a damaged record": {func(g *gitEnv) {
			if err := os.WriteFile(filepath.Join(g.reviewedPath(), reviewedIndex), []byte("{"), 0o600); err != nil {
				g.t.Fatal(err)
			}
		}, "the record is damaged"},
		"a record of another version": {func(g *gitEnv) {
			rewrite(g, func(s *reviewedState) { s.Version = reviewedVersion + 1 })
		}, "the record has version 2"},
		"a base that is no commit id": {func(g *gitEnv) {
			rewrite(g, func(s *reviewedState) { s.Base = "--output=x" })
		}, "the record is damaged"},
		"a missing copy": {func(g *gitEnv) {
			if err := os.RemoveAll(filepath.Join(g.reviewedPath(), reviewedFiles)); err != nil {
				g.t.Fatal(err)
			}
		}, "cannot read the copies that the last ask -d kept"},
		"a copy with other bytes": {func(g *gitEnv) {
			rewrite(g, func(s *reviewedState) {
				for _, p := range s.Paths {
					if string(p.Path) != "a.txt" {
						continue
					}
					// The same size as the kept "a-new\n", so only its bytes differ.
					if err := os.WriteFile(filepath.Join(g.reviewedPath(), reviewedFiles, p.File), []byte("x-new\n"), 0o600); err != nil {
						g.t.Fatal(err)
					}
				}
			})
		}, "a kept copy is missing or changed"},
		"a missing copy of a file that is a symlink now": {func(g *gitEnv) {
			if err := os.RemoveAll(filepath.Join(g.reviewedPath(), reviewedFiles)); err != nil {
				g.t.Fatal(err)
			}
			if err := os.Remove(filepath.Join(g.work, "a.txt")); err != nil {
				g.t.Fatal(err)
			}
			if err := os.Symlink("request.md", filepath.Join(g.work, "a.txt")); err != nil {
				g.t.Fatal(err)
			}
		}, "a kept copy is missing or changed"},
		// The diff reads no symlink, and the copy still stops the ask.
		"a copy with other bytes of a file that is a symlink now": {func(g *gitEnv) {
			rewrite(g, func(s *reviewedState) {
				for _, p := range s.Paths {
					if err := os.WriteFile(filepath.Join(g.reviewedPath(), reviewedFiles, p.File), []byte("x-new\n"), 0o600); err != nil {
						g.t.Fatal(err)
					}
				}
			})
			if err := os.Remove(filepath.Join(g.work, "a.txt")); err != nil {
				g.t.Fatal(err)
			}
			if err := os.Symlink("request.md", filepath.Join(g.work, "a.txt")); err != nil {
				g.t.Fatal(err)
			}
		}, "a kept copy is missing or changed"},
		"a save that did not finish": {func(g *gitEnv) {
			if err := os.WriteFile(filepath.Join(g.cfg.callerDir(g.caller), reviewedStale), nil, 0o600); err != nil {
				g.t.Fatal(err)
			}
		}, "did not finish keeping its copies"},
		"a base that names no commit": {func(g *gitEnv) {
			rewrite(g, func(s *reviewedState) { s.Base = strings.Repeat("12", len(s.Base)/2) })
		}, "which names no commit now"},
		"another repository": {func(g *gitEnv) {
			other := filepath.Join(g.root, "other")
			if err := os.MkdirAll(other, 0o755); err != nil {
				g.t.Fatal(err)
			}
			g.gitIn(other, "init", "-q", "-b", "main")
			if err := os.WriteFile(filepath.Join(other, "a.txt"), []byte("a-other\n"), 0o644); err != nil {
				g.t.Fatal(err)
			}
			g.cfg.Dir, g.work = other, other
		}, "of this exchange compared the working tree "},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			g := newGitEnv(t)
			g.write("a.txt", "a-old\n")
			g.commitAll()
			g.write("a.txt", "a-new\n")
			g.ask().good(t)
			g.write("a.txt", "a-newer\n")
			tc.harm(g)
			calls := g.calls("codex")
			a := g.ask()
			if a.err == nil || a.ran || g.calls("codex") != calls || g.asks() != 1 ||
				!strings.Contains(a.err.Error(), tc.why) || !strings.HasSuffix(a.err.Error(), "; "+fullHint) {
				t.Fatalf("ask -d: ran=%v, %d asks counted, err=%v, want a stop with %q that names --full", a.ran, g.asks(), a.err, tc.why)
			}
			if isLimit(a.err) || len(g.tempFolders()) != 0 {
				t.Errorf("the stop is an exchange limit, or temp folders remain: %v %q", a.err, g.tempFolders())
			}
			// --full reads no kept copy, sends the full diff, and keeps new
			// copies. Where a.txt is a symlink now, the diff leaves it out and
			// holds no file, so the asks from here run only with a plan.
			g.cfg.Full = true
			if strings.Contains(name, "symlink") {
				g.cfg.Plan = g.write("../plan.md", "The plan.\n")
			}
			b := g.ask().good(t)
			if (section(b.diff, "a.txt") == "" && !strings.Contains(b.header, "a.txt (a symlink)")) || strings.Contains(builtRow(b.header), "parle kept") {
				t.Errorf("--full did not send the full diff:\n%s\n%s", b.header, b.diff)
			}
			g.cfg.Full = false
			g.ask().noDiff(t, "the copies that parle kept")
		})
	}
}

// A save that fails after the answer is delivered must not leave the older
// copies in use: the reviewer has seen the newer file, so a revert to the
// older copy would show as no edit.
func TestFailedSaveMakesTheNextAskStop(t *testing.T) {
	t.Parallel()
	if os.Getuid() == 0 {
		t.Skip("root can remove a file from a folder that it may not write")
	}
	g := newGitEnv(t)
	g.write("a.txt", "a-old\n")
	g.commitAll()
	g.write("a.txt", "a-1\n")
	g.ask().good(t)
	g.write("a.txt", "a-2\n")
	// The old record cannot be removed, so the new one cannot take its place.
	files := filepath.Join(g.reviewedPath(), reviewedFiles)
	g.cfg.hook = func(event, _ string) {
		if event == "keep-reviewed" {
			if err := os.Chmod(files, 0o500); err != nil {
				t.Error(err)
			}
		}
	}
	second := g.ask().good(t)
	if !hasLines(section(second.diff, "a.txt"), "-a-1", "+a-2") || !strings.Contains(second.stderr, "parle: could not keep the reviewed copies in ") {
		t.Fatalf("the second ask did not send its edit, or did not report the failed save:\n%s\n%s", second.diff, second.stderr)
	}
	g.cfg.hook = nil
	if err := os.Chmod(files, 0o700); err != nil {
		t.Fatal(err)
	}
	g.write("a.txt", "a-1\n")
	a := g.ask()
	if a.err == nil || a.ran || g.asks() != 2 || !strings.Contains(a.err.Error(), "did not finish keeping its copies") || !strings.HasSuffix(a.err.Error(), "; "+fullHint) {
		t.Fatalf("after a failed save: ran=%v, %d asks counted, err=%v, want a stop that names --full", a.ran, g.asks(), a.err)
	}
	g.cfg.Full = true
	if b := g.ask().good(t); !hasLines(section(b.diff, "a.txt"), "-a-old", "+a-1") {
		t.Errorf("--full did not send the full diff:\n%s", b.diff)
	}
	g.cfg.Full = false
	g.ask().noDiff(t, "no checked file is new or differs from the copies that parle kept")
}

// The mark is there while a reviewer reads a later diff. An ask whose
// reviewer gives no answer takes its mark back, so the kept copies stay in
// use, and a delivered ask removes it once its own copies are kept.
func TestMarkOfAnOpenAskGoesWithAFailedReviewer(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	g.write("a.txt", "a-old\n")
	g.commitAll()
	g.write("a.txt", "a-1\n")
	g.ask().good(t)
	mark := filepath.Join(g.cfg.callerDir(g.caller), reviewedStale)
	// The fake reviewer notes whether the mark is there while it runs.
	g.setenv("FAKE_CHECK", mark)
	sawMark := func(call int) bool { return exists(filepath.Join(g.log, "codex-"+strconv.Itoa(call)+".saw-answer")) }
	g.write("a.txt", "a-2\n")
	g.setenv("FAKE_FAIL_CODEX", "1")
	call := g.calls("codex")
	if a := g.ask(); a.err == nil || !sawMark(call) || exists(mark) {
		t.Fatalf("a failed reviewer: err=%v, mark during the review=%v, mark left=%v", a.err, sawMark(call), exists(mark))
	}
	g.setenv("FAKE_FAIL_CODEX", "")
	call = g.calls("codex")
	if b := g.ask().good(t); !hasLines(section(b.diff, "a.txt"), "-a-1", "+a-2") || !sawMark(call) || exists(mark) {
		t.Errorf("the ask after a failed reviewer: mark during the review=%v, mark left=%v, diff:\n%s", sawMark(call), exists(mark), b.diff)
	}
}

func TestKeptCopyReadsCountAsSourceData(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	g.write("a.txt", "")
	g.commitAll()
	g.write("a.txt", strings.Repeat("1", 4000)+"\n")
	g.cfg.sourceLimit = 6000
	g.ask().good(t)
	g.write("a.txt", strings.Repeat("2", 4000)+"\n")
	calls := g.calls("codex")
	if a := g.ask(); a.err == nil || a.ran || g.calls("codex") != calls || !strings.Contains(a.err.Error(), "source read limit") {
		t.Errorf("a kept copy and a file on disk above the limit together: ran=%v err=%v", a.ran, a.err)
	}
}

// With the state folder at the tree's top, parle's files are the project's
// own and enter the diff. The kept copies stay out: their record holds each
// path unmasked, in a form that the masker does not read.
func TestKeptCopiesStayOutOfTheDiff(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	g.cfg.StateRoot = g.work
	g.cfg.Full = true
	g.write(dummyToken+".txt", "named-1\n")
	g.ask().good(t)
	if !exists(filepath.Join(g.reviewedPath(), reviewedIndex)) {
		t.Fatal("the first ask kept no copies")
	}
	a := g.ask().good(t)
	if strings.Contains(a.diff, "/"+reviewedDir+"/") || strings.Contains(a.diff, reviewedIndex) || strings.Contains(a.diff, dummyToken) {
		t.Errorf("the kept copies or an unmasked name reached the diff:\n%.2000s", a.diff)
	}
	if !strings.Contains(a.diff, "/"+budgetFile) || !hasLines(section(a.diff, "[REDACTED:github-token].txt"), "+named-1") {
		t.Errorf("the fixture is wrong: the diff lacks parle's other state files, or the named file:\n%.2000s", a.diff)
	}
	// The name decides, so the record of a caller whose folder is gone from
	// disk, and that a commit holds, stays out as well.
	g.write("claude-gone/"+reviewedDir+"/"+reviewedIndex, "record\n")
	g.write("claude-gone/"+reviewedOpen+"/"+reviewedIndex, "record\n")
	g.write("claude-gone/"+reviewedStale, "mark\n")
	g.write("claude-gone/other.txt", "other\n")
	// git may hold the names in another letter case.
	g.write("CODEX-up/REVIEWED/"+reviewedIndex, "record\n")
	g.commitAll()
	for _, dir := range []string{"claude-gone", "CODEX-up"} {
		if err := os.RemoveAll(filepath.Join(g.work, dir)); err != nil {
			t.Fatal(err)
		}
	}
	// --full alone would keep the base from before that commit.
	g.cfg.Base = "HEAD"
	b := g.ask().good(t)
	if strings.Contains(b.diff, "claude-gone/"+reviewedDir) || strings.Contains(b.diff, "REVIEWED") {
		t.Errorf("a removed caller's kept copies reached the diff:\n%.2000s", b.diff)
	}
	if !hasLines(section(b.diff, "claude-gone/other.txt"), "-other") {
		t.Errorf("the fixture is wrong: the diff lacks the removed caller's other file:\n%.2000s", b.diff)
	}
}

// A repository inside a caller's kept copies holds only parle's own files.
func TestTreeInsideTheKeptCopiesSendsNothing(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	g.cfg.StateRoot = filepath.Join(g.root, "state")
	inside := filepath.Join(g.cfg.StateRoot, "claude-in", reviewedDir)
	if err := os.MkdirAll(inside, 0o755); err != nil {
		t.Fatal(err)
	}
	g.gitIn(inside, "init", "-q", "-b", "main")
	if err := os.WriteFile(filepath.Join(inside, reviewedIndex), []byte("record\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	g.cfg.Dir, g.work = inside, inside
	g.ask().noDiff(t, "no checked file is new or differs from ")
}

func TestKeptCopiesAreMaskedAndFollowTheFileOnDisk(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	g.cfg.Asks = 20
	g.write(".gitignore", "*.log\n")
	g.write("mode.sh", "run\n")
	g.commitAll()
	g.write("sec.txt", "token = "+dummyToken+"\nline-1\n")
	g.write("mode.sh", "run-new\n")
	g.write("gone.txt", "gone-1\n")
	g.write("later.log.txt", "later-1\n")
	g.ask().good(t)
	// The state folder holds masked copies only.
	found := 0
	err := filepath.WalkDir(g.reviewedPath(), func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		if bytes.Contains(data, []byte(dummyToken)) {
			t.Errorf("%s holds an unmasked secret", path)
		}
		if bytes.Contains(data, []byte("[REDACTED:")) {
			found++
		}
		return err
	})
	if err != nil || found != 1 {
		t.Fatalf("want one kept copy with a masked value, got %d: %v", found, err)
	}

	// A new line beside the secret shows, a new mode shows, a removed file
	// shows as removed, and a file that git now ignores is not read.
	g.write("sec.txt", "token = "+dummyToken+"\nline-2\n")
	if err := os.Chmod(filepath.Join(g.work, "mode.sh"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(g.work, "gone.txt")); err != nil {
		t.Fatal(err)
	}
	g.write(".gitignore", "*.log\n*.log.txt\n")
	g.write("later.log.txt", "ignored-bytes\n")
	g.cfg.opened = func(rel string, _ fs.FileInfo) {
		if rel == "later.log.txt" {
			t.Error("parle read a file that git ignores")
		}
	}
	a := g.ask().good(t)
	if !hasLines(section(a.diff, "sec.txt"), " token = [REDACTED:github-token]", "-line-1", "+line-2") || strings.Contains(a.diff, dummyToken) {
		t.Errorf("the masked file's edit is wrong:\n%s", a.diff)
	}
	if !hasLines(section(a.diff, "mode.sh"), "old mode 100644", "new mode 100755") || strings.Contains(section(a.diff, "mode.sh"), "run") {
		t.Errorf("the mode change is not alone in its part:\n%s", section(a.diff, "mode.sh"))
	}
	if !hasLines(section(a.diff, "gone.txt"), "deleted file mode 100644", "-gone-1") {
		t.Errorf("the removed file is not shown as removed:\n%s", a.diff)
	}
	if !hasLines(section(a.diff, "later.log.txt"), "-later-1") || strings.Contains(a.diff, "ignored-bytes") {
		t.Errorf("the ignored file's new bytes reached the diff, or its removal is missing:\n%s", a.diff)
	}
	// The removal was reviewed, so a file that comes back is new, and it is
	// the only edit since.
	g.cfg.opened = nil
	g.write("gone.txt", "gone-2\n")
	b := g.ask().good(t)
	if !hasLines(section(b.diff, "gone.txt"), "new file mode 100644", "+gone-2") || strings.Count(b.diff, "diff --git ") != 1 {
		t.Errorf("the third diff holds more than the file that came back:\n%s", b.diff)
	}
	// The file form keeps its copies too, once ANSWER is published.
	g.write("gone.txt", "gone-3\n")
	if err := Ask(context.Background(), g.cfg, g.caller, "codex", "", g.request, g.answer()); err != nil {
		t.Fatal(err)
	}
	g.ask().noDiff(t, "no checked file is new or differs from the copies that parle kept")
}

// The recoveries that a stop on moved history names, written out here so a
// change to the error's own text cannot pass unseen.
const (
	movedRecovery = "; run parle ask -d -b HEAD to compare with the last commit, or parle ask -d -b REV with the commit " +
		"your work starts from, which later asks of this exchange reuse"
	orphanRecovery = "; run parle end, then parle ask -d"
)

// keptFiles is each file below the caller's kept copies, record included, by
// path, with its bytes.
func (g *gitEnv) keptFiles() map[string]string {
	g.t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(g.reviewedPath(), func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := os.ReadFile(path)
		files[path] = string(data)
		return err
	})
	if err != nil || len(files) < 2 {
		g.t.Fatalf("cannot read the kept copies and record: %v, %d files", err, len(files))
	}
	return files
}

// movedStop checks that an ask -d stops on a last commit that does not
// descend from the exchange's base: no reviewer starts, no ask is counted,
// nothing about the diff is printed, the kept copies and record keep their
// bytes, and the error holds want and ends with recovery.
func (g *gitEnv) movedStop(want, recovery string) {
	g.t.Helper()
	calls, asks, before := g.calls("codex"), g.asks(), g.keptFiles()
	a := g.ask()
	if a.err == nil || a.ran || g.calls("codex") != calls || g.asks() != asks ||
		!strings.Contains(a.err.Error(), want) || !strings.HasSuffix(a.err.Error(), recovery) {
		g.t.Fatalf("ask -d: ran=%v, %d asks counted, err=%v, want a stop with %q that ends with %q", a.ran, g.asks(), a.err, want, recovery)
	}
	if isLimit(a.err) || len(g.tempFolders()) != 0 || strings.Contains(a.stderr, "parle: attached") {
		g.t.Errorf("the stop is an exchange limit, left temp folders, or printed what it attached: %v %q %q", a.err, g.tempFolders(), a.stderr)
	}
	if now := g.keptFiles(); !maps.Equal(now, before) || exists(filepath.Join(g.cfg.callerDir(g.caller), reviewedStale)) {
		g.t.Error("the stop changed the kept copies or the record")
	}
}

// An ask -d whose last commit no longer descends from the exchange's base, as
// after a reset to other history, stops; so does --full, which reads the base
// in the record. -b HEAD compares with the last commit, and later asks of the
// exchange compare with the copies that it kept.
func TestMovedHeadStopsTheAsk(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	start := g.git("rev-parse", "HEAD")
	g.write("a.txt", "a-old\n")
	g.commitAll()
	g.write("a.txt", "a-new\n")
	g.ask().good(t)
	g.git("reset", "-q", start)
	g.write("other.txt", "other\n")
	g.git("add", "other.txt")
	g.git("commit", "-q", "-m", "other")
	head := g.git("rev-parse", "HEAD")
	want := "the last commit " + head + " does not descend from "
	g.movedStop(want, movedRecovery)
	g.cfg.Full = true
	g.movedStop(want, movedRecovery)
	g.cfg.Full = false
	g.cfg.Base = "HEAD"
	a := g.ask().good(t)
	if !strings.Contains(builtRow(a.header), "the caller's chosen commit "+head) || !hasLines(section(a.diff, "a.txt"), "+a-new") ||
		section(a.diff, "other.txt") != "" {
		t.Errorf("-b HEAD did not compare with the last commit:\n%s\n%s", a.header, a.diff)
	}
	g.cfg.Base = ""
	g.write("a.txt", "a-newer\n")
	b := g.ask().good(t)
	if !hasLines(section(b.diff, "a.txt"), "-a-new", "+a-newer") || strings.Count(b.diff, "diff --git ") != 1 {
		t.Errorf("the next ask -d does not compare with the copies that -b HEAD kept:\n%s", b.diff)
	}
}

// After a rebase rewrites the exchange's base and the work is committed on
// top, the ask stops; -b with the new commit that the work starts from
// attaches the committed edit, and the next plain ask -d reuses that base.
func TestRebasedBaseRecoversWithTheCommitTheWorkStartsFrom(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	g.write("up.txt", "up-1\n")
	g.commitAll()
	g.write("a.txt", "a-new\n")
	g.ask().good(t)
	g.write("up.txt", "up-2\n")
	g.git("add", "up.txt")
	g.git("commit", "-q", "--amend", "-m", "upstream")
	base := g.git("rev-parse", "HEAD")
	g.git("add", "a.txt")
	g.git("commit", "-q", "-m", "work")
	g.movedStop(" does not descend from ", movedRecovery)
	g.cfg.Base = base
	a := g.ask().good(t)
	if !hasLines(section(a.diff, "a.txt"), "+a-new") || section(a.diff, "up.txt") != "" {
		t.Errorf("-b with the new base did not attach the committed edit alone:\n%s", a.diff)
	}
	g.cfg.Base = ""
	g.write("a.txt", "a-newer\n")
	b := g.ask().good(t)
	if !hasLines(section(b.diff, "a.txt"), "-a-new", "+a-newer") || !strings.Contains(builtRow(b.header), "the commit "+base) {
		t.Errorf("the next ask -d does not reuse the chosen base:\n%s\n%s", b.header, b.diff)
	}
}

// A branch with no commit stops the ask and names parle end; after parle end,
// an ask -d compares with the empty tree.
func TestOrphanBranchStopsTheAsk(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	g.write("a.txt", "a-new\n")
	g.ask().good(t)
	g.git("checkout", "-q", "--orphan", "fresh")
	g.movedStop("the branch has no commit", orphanRecovery)
	if err := End(g.cfg, g.caller, false); err != nil {
		t.Fatal(err)
	}
	a := g.ask().good(t)
	if !hasLines(section(a.diff, "a.txt"), "+a-new") || !strings.Contains(builtRow(a.header), "the empty tree") {
		t.Errorf("after parle end, the ask did not compare with the empty tree:\n%s\n%s", a.header, a.diff)
	}
}

// A new commit on top of the exchange's base runs as before: the diff holds
// the edits since the last ask.
func TestNewCommitOnTopRunsAsBefore(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	g.write("a.txt", "a-old\n")
	g.commitAll()
	g.write("a.txt", "a-new\n")
	g.ask().good(t)
	g.commitAll()
	g.write("a.txt", "a-newer\n")
	b := g.ask().good(t)
	if !hasLines(section(b.diff, "a.txt"), "-a-new", "+a-newer") {
		t.Errorf("the later diff does not hold the edit since the last ask:\n%s", b.diff)
	}
	// --full compares with the exchange's base, not the new commit.
	g.cfg.Full = true
	if c := g.ask().good(t); !hasLines(section(c.diff, "a.txt"), "-a-old", "+a-newer") {
		t.Errorf("--full does not compare with the exchange's base:\n%s", c.diff)
	}
}
