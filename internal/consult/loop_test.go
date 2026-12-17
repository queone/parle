package consult

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// gitArgs records the arguments of each git call that the diff build makes.
func (g *gitEnv) gitArgs() func() []string {
	var mu sync.Mutex
	var calls []string
	g.cfg.hook = func(event, name string) {
		if event == "review-git" {
			mu.Lock()
			calls = append(calls, name)
			mu.Unlock()
		}
	}
	return func() []string {
		mu.Lock()
		defer mu.Unlock()
		return append([]string(nil), calls...)
	}
}

// numbered is a file of n lines that each start with prefix.
func numbered(prefix string, n int) string {
	var b strings.Builder
	for i := 1; i <= n; i++ {
		fmt.Fprintf(&b, "%s line %d\n", prefix, i)
	}
	return b.String()
}

func (g *gitEnv) rename(from, to string) {
	g.t.Helper()
	if err := os.Rename(filepath.Join(g.work, from), filepath.Join(g.work, to)); err != nil {
		g.t.Fatal(err)
	}
}

// A renamed file shows as one pair with only its changed lines. The pairing
// runs on parle's masked copies: the call that reads the repository still
// asks for no renames, and no filter of the repository runs.
func TestRenamedFileShowsOnlyItsChangedLines(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	g.write(".gitattributes", "*.go filter=cl\n")
	old := numbered("old", 30) + "token = " + dummyToken + "\n" + "change me\n" + numbered("more", 30)
	g.write("old.go", old)
	g.commitAll()
	program, mark := g.marker("clean")
	g.git("config", "filter.cl.clean", program)
	g.rename("old.go", "new.go")
	g.write("new.go", strings.Replace(old, "change me\n", "changed\n", 1))
	calls := g.gitArgs()

	a := g.ask().good(t)
	pair := section(a.diff, "old.go")
	if strings.Count(a.diff, "diff --git ") != 1 || !hasLines(pair, "rename from a/old.go", "rename to b/new.go", "-change me", "+changed") {
		t.Fatalf("the renamed file is not one pair with its changed line:\n%s", a.diff)
	}
	if strings.Contains(a.diff, "+old line 1\n") || strings.Contains(a.diff, "-old line 1\n") {
		t.Errorf("the pair shows an unchanged line as added or removed:\n%s", a.diff)
	}
	if strings.Contains(a.diff, dummyToken) || !hasLines(pair, " token = [REDACTED:github-token]") {
		t.Errorf("the pair shows a secret, or lacks its masked line:\n%s", a.diff)
	}
	if exists(mark) {
		t.Error("the clean filter ran")
	}
	var listed, rendered bool
	for _, call := range calls() {
		listed = listed || (strings.HasPrefix(call, "diff-index ") && strings.Contains(call, " --no-renames "))
		rendered = rendered || (strings.HasPrefix(call, "diff --no-index ") && strings.Contains(call, " --find-renames "))
	}
	if !listed || !rendered {
		t.Errorf("want no renames in the call that reads the repository, and pairing in the one on the copies: %q", calls())
	}
}

// Above its file limit git pairs only exact copies and warns. The diff then
// goes out with no pair, and with each file that parle wrote.
func TestDiffAboveGitsPairingLimitGoesOutUnpaired(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	g.cfg.renameLimit = 1
	g.write("same.txt", numbered("same", 20))
	g.write("old-x.txt", numbered("x", 40))
	g.write("old-y.txt", numbered("y", 40))
	g.commitAll()
	g.rename("same.txt", "moved.txt")
	for _, n := range []string{"x", "y"} {
		g.rename("old-"+n+".txt", "new-"+n+".txt")
		g.write("new-"+n+".txt", numbered(n, 40)+"added\n")
	}
	calls := g.gitArgs()

	a := g.ask().good(t)
	if strings.Count(a.diff, "diff --git ") != 6 || strings.Contains(a.diff, "rename from") ||
		!hasLines(section(a.diff, "same.txt"), "-same line 1") || !hasLines(section(a.diff, "new-y.txt"), "+y line 1", "+added") {
		t.Errorf("want six unpaired files in the diff:\n%s", a.diff)
	}
	var renders []string
	for _, call := range calls() {
		if strings.HasPrefix(call, "diff --no-index ") {
			renders = append(renders, call)
		}
	}
	if len(renders) != 2 || !strings.Contains(renders[0], " --find-renames -l1 ") || !strings.Contains(renders[1], " --no-renames ") {
		t.Errorf("the fixture is wrong: want one call that pairs and one that does not: %q", renders)
	}
}

// One kind of questions does not use up the other, in either order.
func TestEachKindOfQuestionsGoesOnItsOwn(t *testing.T) {
	t.Parallel()
	for _, planFirst := range []bool{true, false} {
		t.Run(fmt.Sprintf("plan first %v", planFirst), func(t *testing.T) {
			t.Parallel()
			g := newGitEnv(t)
			g.cfg.Asks = 20
			g.write("plan.md", "The plan.\n")
			g.write("a.txt", "a-old\n")
			g.commitAll()
			edits := 0
			// ask sends a plan with no diff, or a diff with no plan.
			ask := func(plan bool) string {
				t.Helper()
				g.cfg.Diff, g.cfg.Plan = !plan, ""
				if plan {
					g.cfg.Plan = "plan.md"
				}
				edits++
				g.write("a.txt", fmt.Sprintf("a-%d\n", edits))
				return g.ask().good(t).body
			}
			holds := func(body string) [3]bool {
				return [3]bool{strings.Contains(body, wantPlanQuestions), strings.Contains(body, wantChangeQuestions), strings.Contains(body, wantPreExisting)}
			}
			first, second := holds(ask(planFirst)), holds(ask(!planFirst))
			plan, change := first, second
			if !planFirst {
				plan, change = second, first
			}
			if plan != [3]bool{true, false, false} || change != [3]bool{false, true, true} {
				t.Errorf("the first ask of each kind: the plan ask holds %v and the diff ask %v, as plan questions, change questions, mark", plan, change)
			}
			if again := holds(ask(true)); again != [3]bool{false, false, false} {
				t.Errorf("the second plan ask holds %v", again)
			}
			if again := holds(ask(false)); again != [3]bool{false, false, true} {
				t.Errorf("the second diff ask holds %v", again)
			}
		})
	}
}

// parle's questions go once in an exchange for each kind, on the first
// delivered ask. The pre-existing mark goes with every attached diff.
func TestQuestionsGoOnceAndTheMarkWithEachDiff(t *testing.T) {
	t.Parallel()
	g := newGitEnv(t)
	g.cfg.Asks = 20
	g.cfg.Plan = "plan.md"
	g.write("plan.md", "The plan.\n")
	g.write("a.txt", "a-old\n")
	g.commitAll()
	edits := 0
	// ask sends one more edit, and reports which of parle's texts the request holds.
	ask := func(when string, wantPlan, wantChange, wantMark bool) {
		t.Helper()
		edits++
		g.write("a.txt", fmt.Sprintf("a-%d\n", edits))
		a := g.ask().good(t)
		plan, change, mark := strings.Contains(a.body, wantPlanQuestions), strings.Contains(a.body, wantChangeQuestions), strings.Contains(a.body, wantPreExisting)
		if plan != wantPlan || change != wantChange || mark != wantMark {
			t.Fatalf("%s: plan questions=%v, change questions=%v, pre-existing mark=%v in %q", when, plan, change, mark, a.body)
		}
		if g.cfg.Plan != "" && !strings.Contains(a.body, "\n\nReview the plan in files/plan.md.") {
			t.Errorf("%s: the request does not name the plan: %q", when, a.body)
		}
	}

	g.setenv("FAKE_FAIL_CODEX", "1")
	g.write("a.txt", "a-failed\n")
	if a := g.ask(); a.err == nil || !a.ran || !strings.Contains(a.body, wantChangeQuestions) {
		t.Fatalf("the fixture is wrong: want a reviewer that got the questions and gave no answer: ran=%v err=%v", a.ran, a.err)
	}
	g.setenv("FAKE_FAIL_CODEX", "")
	ask("after a reviewer that gave no answer", true, true, true)
	ask("the second delivered ask", false, false, true)

	// An ask with no attached diff carries no mark, and uses up no change questions.
	if err := End(g.cfg, g.caller, false); err != nil {
		t.Fatal(err)
	}
	g.cfg.Diff, g.cfg.Plan = false, ""
	if a := g.ask().good(t); a.body != "Review the change.\n" {
		t.Errorf("a plain ask: body %q", a.body)
	}
	g.cfg.Diff, g.cfg.Plan = true, "plan.md"
	ask("after parle end and a plain ask", true, true, true)
	ask("the next ask", false, false, true)

	// A record of an earlier release has neither note.
	dir := g.cfg.callerDir(g.caller)
	b, err := loadBudget(dir)
	if err != nil || !b.Plan || !b.Diff {
		t.Fatalf("the record does not note both kinds: %+v %v", b, err)
	}
	record := fmt.Sprintf(`{"first":%q,"asks":%d}`+"\n", b.First.Format("2006-01-02T15:04:05.999999999Z07:00"), b.Asks)
	if err := os.WriteFile(filepath.Join(dir, budgetFile), []byte(record), 0o600); err != nil {
		t.Fatal(err)
	}
	ask("with a record that lacks the notes", true, true, true)
	if got := g.asks(); got != b.Asks+1 {
		t.Errorf("the older record did not load: %d asks counted, want %d", got, b.Asks+1)
	}
}
