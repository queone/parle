package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"

	"github.com/queone/parle/internal/consult"
)

func runParle(t *testing.T, color bool, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	var out, errOut strings.Builder
	if len(args) > 0 && args[0] == "sweep" {
		code = run(args, strings.NewReader(""), &out, &errOut, color, t.TempDir(), t.TempDir())
	} else {
		code = run(args, strings.NewReader(""), &out, &errOut, color)
	}
	return out.String(), errOut.String(), code
}

func TestHelpCommandAndFlagsPrintTheSameHelp(t *testing.T) {
	t.Parallel()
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
		"ask [-c AGENT] [-d [--full] [-b REV]] [-p PLAN] [-m MODEL] [-f PATH]... [CALLER] [REVIEWER] [REQUEST ANSWER]", "compare [-c AGENT] [-o MODEL] [-t MODEL] [-f PATH]... [CALLER] REQUEST OUTDIR", "end [-c AGENT] [-k] [CALLER]", "\n  guide\n", "PARLE_ASKS ", "PARLE_WINDOW_MS ", "PARLE_LIMIT_MS ",
		"Milliseconds per reviewer call. Default 600000.", "Asks per exchange. Default 5.",
		"Milliseconds from the first ask to the exchange deadline. Default 1800000.",
		"within PARLE_WINDOW_MS milliseconds of the first ask", "can take twice PARLE_LIMIT_MS",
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
	if regexp.MustCompile(`\x1b\[[0-9;]*m`).ReplaceAllString(colored, "") != want {
		t.Error("color changes the help text or layout")
	}
	if !strings.Contains(colored, "\033[1;38;5;231mparle\033[0m v"+programVersion) {
		t.Errorf("colored help lacks the bold white name: %q", strings.SplitN(colored, "\n", 2)[0])
	}
}

// commandNames lists the first word of each command row of the full help.
func commandNames() []string {
	var names []string
	for _, row := range helpPage().Commands {
		name, _, _ := strings.Cut(row.Form, " ")
		names = append(names, name)
	}
	return names
}

// tree maps each path under dir to its bytes, so two calls show any change.
func tree(t *testing.T, dir string) map[string]string {
	t.Helper()
	got := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			got[path] = "folder"
			return err
		}
		data, err := os.ReadFile(path)
		got[path] = string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// helpEnv is a command environment in which help must still work and change
// nothing: PARLE_ASKS holds a value that ask refuses, and the state folder
// holds a record.
func helpEnv(t *testing.T) cmdEnv {
	t.Helper()
	e := newCmdEnv(t)
	useEnv(t, e)
	t.Setenv("PARLE_ASKS", "none")
	if err := os.Mkdir(e.state, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(e.state, "exchanges.jsonl"), []byte("{\"exit_code\":0}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, errOut, code := runParleIn(t, strings.NewReader("Review this.\n"), "ask"); code != 1 || !strings.Contains(errOut, "PARLE_ASKS") {
		t.Fatalf("ask under the refused setting = %d, %q; want exit 1 over PARLE_ASKS", code, errOut)
	}
	return e
}

// untouched reports through t when a call started a reviewer or changed the
// state folder or the temp folder since before was taken.
func untouched(t *testing.T, e cmdEnv, before [2]map[string]string) {
	t.Helper()
	if started, _ := os.ReadDir(e.log); len(started) != 0 {
		t.Errorf("a reviewer started: %v", started)
	}
	if !maps.Equal(tree(t, e.state), before[0]) {
		t.Error("the state folder changed")
	}
	if !maps.Equal(tree(t, e.tmp), before[1]) {
		t.Error("the temp folder changed")
	}
}

//gavel:serial sets PATH and other environment variables through useEnv
func TestEachCommandHasItsOwnHelpThatStartsNothing(t *testing.T) {
	e := helpEnv(t)
	before := [2]map[string]string{tree(t, e.state), tree(t, e.tmp)}
	full, _, _ := runParleIn(t, strings.NewReader(""), "--help")
	for _, name := range commandNames() {
		want, errOut, code := runParleIn(t, strings.NewReader(""), "help", name)
		untouched(t, e, before)
		if code != 0 || errOut != "" || want == "" || strings.Contains(want, "\033") {
			t.Errorf("help %s = %d, stderr %q, %d bytes; want exit 0, an empty stderr and a page with no escape sequence", name, code, errOut, len(want))
		}
		if (want == full) != (name == "help") {
			t.Errorf("help %s: the page is the full help = %t", name, want == full)
		}
		for _, option := range []string{"--help", "-h", "-?"} {
			got, errOut, code := runParleIn(t, strings.NewReader(""), name, option)
			untouched(t, e, before)
			if code != 0 || errOut != "" || got != want {
				t.Errorf("%s %s = %d, stderr %q; want exit 0, an empty stderr and the page of help %s", name, option, code, errOut, name)
			}
		}
		colored, _, _ := runParle(t, true, name, "--help")
		untouched(t, e, before)
		if regexp.MustCompile(`\x1b\[[0-9;]*m`).ReplaceAllString(colored, "") != want || !strings.Contains(colored, "\033[1;38;5;231mUsage\033[0m") {
			t.Errorf("%s --help: color changes the text, or colors no heading", name)
		}
	}
}

//gavel:serial sets PATH and other environment variables through useEnv
func TestWrongHelpCallIsAUsageError(t *testing.T) {
	e := helpEnv(t)
	before := [2]map[string]string{tree(t, e.state), tree(t, e.tmp)}
	for _, c := range []struct {
		args []string
		end  string
	}{
		{[]string{"help", "nosuch"}, `unknown command "nosuch"; run parle --help for usage`},
		{[]string{"help", "ask", "more"}, "use parle help [COMMAND]"},
		{[]string{"help", "--help", "more"}, "use parle help [COMMAND]"},
		{[]string{"ask", "--help", "more"}, "run parle ask --help"},
		{[]string{"sweep", "-h", "1"}, "run parle sweep -h"},
		{[]string{"version", "-?", "more"}, "run parle version -?"},
	} {
		out, errOut, code := runParleIn(t, strings.NewReader(""), c.args...)
		untouched(t, e, before)
		if code != 2 || out != "" || !strings.HasPrefix(errOut, "parle: ") || !strings.HasSuffix(errOut, c.end+"\n") {
			t.Errorf("%q = %d, stdout %q, stderr %q; want exit 2, no stdout and an error that ends with %q", c.args, code, out, errOut, c.end)
		}
	}
}

func TestCommandHelpHoldsOnlyItsRowsOfTheFullHelp(t *testing.T) {
	t.Parallel()
	page := helpPage()
	full, _, _ := runParle(t, false, "--help")
	flat := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	fullLines := map[string]bool{}
	for line := range strings.SplitSeq(full, "\n") {
		fullLines[flat(line)] = true
	}
	for _, command := range page.Commands {
		name, _, _ := strings.Cut(command.Form, " ")
		if name == "help" {
			continue
		}
		help, _, _ := runParle(t, false, name, "--help")
		lines := strings.Split(strings.TrimSuffix(help, "\n"), "\n")
		has := func(want string) bool {
			return slices.ContainsFunc(lines, func(line string) bool { return strings.TrimSpace(line) == want })
		}
		if n := len(lines); n < 2 || lines[n-1] != commandHelpEnd || lines[n-2] != "" {
			t.Errorf("%s --help does not end with the fixed line after a blank one: %q", name, lines[max(0, len(lines)-2):])
		}
		for _, word := range []string{"parle guide", "parle --help"} {
			if !strings.Contains(commandHelpEnd, word) {
				t.Errorf("the fixed last line does not name %s", word)
			}
		}
		// Every other line is a line of the full help, but for the program
		// name before the synopsis and the width of a column.
		for _, line := range lines[:len(lines)-1] {
			if !fullLines[flat(strings.Replace(line, "  parle "+command.Form, "  "+command.Form, 1))] {
				t.Errorf("%s --help holds a line that the full help lacks: %q", name, line)
			}
			// The synopsis alone may run past 101 columns, by the program name too.
			width := 101
			if line == "  parle "+command.Form {
				width = 116
			}
			if len(line) > width || strings.TrimRight(line, " \t") != line {
				t.Errorf("%s --help: bad width or trailing space in %q", name, line)
			}
		}
		if !has("parle " + command.Form) {
			t.Errorf("%s --help lacks its synopsis", name)
		}
		for line := range strings.SplitSeq(command.Meaning, "\n") {
			if line != "" && !has(line) {
				t.Errorf("%s --help lacks the meaning line %q", name, line)
			}
		}
		for _, other := range page.Commands {
			first, _, _ := strings.Cut(other.Meaning, "\n")
			if other.Form != command.Form && (has("parle "+other.Form) || has(other.Form) || has(first)) {
				t.Errorf("%s --help holds the command %q", name, other.Form)
			}
		}
		named := optionSpellings(command.Form)
		for _, option := range page.Options {
			mine := slices.ContainsFunc(optionSpellings(option.Form), func(s string) bool { return slices.Contains(named, s) })
			if shown := strings.Count(flat(help), flat(option.Form+" "+option.Meaning)); (shown == 1) != mine || shown > 1 {
				t.Errorf("%s --help shows the option row %q %d times, and its synopsis names it = %t", name, option.Form, shown, mine)
			}
		}
		if !strings.Contains(help, "\n  -h, -?, --help") || strings.Contains(help, "--version") {
			t.Errorf("%s --help lacks the help row, or holds the version row", name)
		}
		for _, example := range page.Examples {
			mine := example == "parle "+name || strings.HasPrefix(example, "parle "+name+" ")
			if has(example) != mine {
				t.Errorf("%s --help shows the example %q = %t, want %t", name, example, !mine, mine)
			}
		}
		for line := range strings.SplitSeq(page.CommandsNote, "\n") {
			if line != "" && has(line) {
				t.Errorf("%s --help holds the note line %q", name, line)
			}
		}
		for _, setting := range page.Extra.Rows {
			if strings.Contains(help, setting.Form) {
				t.Errorf("%s --help holds the setting %s", name, setting.Form)
			}
		}
	}
}

// optionSpellings lists each option that a synopsis or an option row's form
// names, such as -c and --caller.
func optionSpellings(form string) []string {
	var spellings []string
	for _, match := range regexp.MustCompile(`(?:^|[\s\[,])(--?[A-Za-z][A-Za-z-]*)`).FindAllStringSubmatch(form, -1) {
		spellings = append(spellings, match[1])
	}
	return spellings
}

func TestSynopsesAndOptionRowsAgree(t *testing.T) {
	t.Parallel()
	page := helpPage()
	var inSynopses, inRows []string
	for _, command := range page.Commands {
		inSynopses = append(inSynopses, optionSpellings(command.Form)...)
	}
	for _, option := range page.Options {
		spellings := optionSpellings(option.Form)
		if !slices.ContainsFunc(spellings, func(s string) bool { return slices.Contains(inSynopses, s) }) {
			t.Errorf("no synopsis names the option row %q", option.Form)
		}
		inRows = append(inRows, spellings...)
	}
	for _, spelling := range inSynopses {
		if !slices.Contains(inRows, spelling) {
			t.Errorf("a synopsis names %s, which has no option row", spelling)
		}
	}
}

//gavel:serial sets PATH and other environment variables through useEnv
func TestEachUsageErrorEndsWithTheSynopsisOfHelp(t *testing.T) {
	e := newCmdEnv(t)
	useEnv(t, e)
	page := helpPage()
	for _, args := range [][]string{
		{"ask", "--nosuch"},
		{"ask", "--full"},
		{"ask", "-b", "HEAD"},
		{"ask", "-d", "-b", "HEAD", "--base", "main"},
		{"ask", "one", "two", "three", "four", "five"},
		{"ask", "claude:s1", "nosuch"},
		{"compare", "--nosuch"},
		{"compare", "one"},
		{"end", "--nosuch"},
		{"end", "one", "two"},
		{"answer", "--nosuch"},
		{"answer", "one", "two"},
		{"sweep", "1", "2"},
		{"sweep", "soon"},
		{"guide", "more"},
		{"folder", "more"},
		{"help", "ask", "more"},
	} {
		row, _ := page.Command(args[0])
		out, errOut, code := runParleIn(t, strings.NewReader("Review this.\n"), args...)
		if code != 2 || out != "" || !strings.HasPrefix(errOut, "parle: ") || !strings.HasSuffix(errOut, "use parle "+row.Form+"\n") {
			t.Errorf("%q = %d, stdout %q, stderr %q; want exit 2 and an error that ends with the synopsis %q", args, code, out, errOut, row.Form)
		}
	}
	if ask, _ := page.Command("ask"); !strings.Contains(ask.Form, " [-d [--full] [-b REV]] ") {
		t.Errorf("the ask synopsis %q does not hold --full in its -d group", ask.Form)
	}
	// Each command takes the options that its own synopsis names, and no
	// other. The extra arguments end each call in a usage error, before any work.
	for _, name := range []string{"ask", "compare", "end", "answer"} {
		row, _ := page.Command(name)
		named := optionSpellings(row.Form)
		for _, option := range page.Options {
			spellings := optionSpellings(option.Form)
			mine := slices.ContainsFunc(spellings, func(s string) bool { return slices.Contains(named, s) })
			for _, spelling := range spellings {
				args := []string{name, spelling, "one", "two", "three", "four", "five", "six"}
				_, errOut, code := runParleIn(t, strings.NewReader(""), args...)
				if taken := !strings.Contains(errOut, "unknown option"); code != 2 || taken != mine {
					t.Errorf("%s takes %s = %t with exit %d, but its synopsis names that option = %t", name, spelling, taken, code, mine)
				}
			}
		}
	}
	// One source: main.go spells the words that open a synopsis once, in the
	// function that reads the help row.
	source, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(source), `"use parle `); n != 1 {
		t.Errorf("main.go opens a synopsis in %d places, want 1", n)
	}
	if exists(filepath.Join(e.log, "order")) || exists(e.state) {
		t.Error("a refused command started a reviewer or wrote state")
	}
}

// The guide grew from 888 words in v0.26.0 to 1,354 in v0.44.1. The cap stops
// that growth: a new rule must make room by stating another once. The cap rose
// to 1,390 in v0.46.0 for the stops of an ask -d on wrong or missing evidence.
func TestGuideStaysWithinItsWordCap(t *testing.T) {
	t.Parallel()
	guide, _, _ := runParle(t, false, "guide")
	if n := len(strings.Fields(guide)); n > 1390 {
		t.Errorf("the guide holds %d words, want at most 1390", n)
	}
}

func TestScreenLayout(t *testing.T) {
	t.Parallel()
	guide, _, _ := runParle(t, false, "guide")
	help, _, _ := runParle(t, false, "--help")
	check := func(screen string, width int, headings ...string) {
		t.Helper()
		var got []string
		for line := range strings.SplitSeq(screen, "\n") {
			if len(line) > width || strings.TrimRight(line, " \t") != line {
				t.Errorf("bad width or trailing space in %q", line)
			}
			if line != "" && line[0] != ' ' {
				got = append(got, line)
			}
		}
		if !slices.Equal(got, headings) {
			t.Errorf("headings = %q, want %q", got, headings)
		}
	}
	check(guide, 92, "Running parle", "Writing a request", "Reviewing a plan", "Reviewing a change", "Handling the answer")
	_, body, _ := strings.Cut(help, "\n\n")
	// The ask synopsis alone may run past 101 columns, to 110.
	askRow, _ := helpPage().Command("ask")
	if line := "  " + askRow.Form; len(line) > 110 || strings.Count(body, line+"\n") != 1 {
		t.Errorf("the ask synopsis is %d columns wide, or is not one line of help", len(line))
	}
	body = strings.Replace(body, askRow.Form, "ask", 1)
	check(body, 101, "Usage", "Commands", "Options", "Environment", "Examples")
	for _, part := range []string{"\n\n  Use -f PATH", "share an excerpt.\n\n", "\n\n  Give your user one report", "For example,\n    The plan is ready.\n    Consultation · codex"} {
		if !strings.Contains(guide, part) {
			t.Errorf("guide lacks paragraph layout %q", part)
		}
	}
	_, commands, _ := strings.Cut(help, "\nCommands\n")
	for _, command := range helpPage().Commands {
		block, rest, ok := strings.Cut(commands, "\n\n")
		form, description, _ := strings.Cut(block, "\n")
		if !ok || form != "  "+command.Form || description == "" {
			t.Fatalf("bad command layout for %s: %q", command.Form, block)
		}
		for line := range strings.SplitSeq(description, "\n") {
			if len(line)-len(strings.TrimLeft(line, " ")) != 4 {
				t.Errorf("bad description indent: %q", line)
			}
		}
		commands = rest
	}
	for _, part := range []string{
		"-d, --diff               For ask", "\n" + strings.Repeat(" ", 27) + "new files that git",
		"PARLE_EFFORT     Reviewer effort", "\n" + strings.Repeat(" ", 19) + "Choose low",
	} {
		if !strings.Contains(help, part) {
			t.Errorf("help lacks aligned text %q", part)
		}
	}
}

//gavel:serial sets PATH and other environment variables through useEnv
func TestFolderAndCallerCommands(t *testing.T) {
	e := newCmdEnv(t)
	useEnv(t, e)
	t.Setenv("CLAUDE_CODE_SESSION_ID", "s1")
	t.Setenv("CODEX_THREAD_ID", "c1")
	checked := func(args ...string) string {
		t.Helper()
		out, msg, code := runParle(t, false, args...)
		if code != 0 {
			t.Fatalf("%q: %d %s", args, code, msg)
		}
		return out
	}
	var first string
	for _, tc := range []struct{ flag, agent, key string }{
		{"-c", "codex", "codex-c1"}, {"--caller", "claude", "claude-s1"},
	} {
		out := checked("folder")
		dir := strings.TrimSuffix(out, "\n")
		if !strings.HasPrefix(dir, "/tmp/parle.") || filepath.Dir(dir) != "/tmp" || out != dir+"\n" || dir == first {
			t.Fatalf("folder printed %q", out)
		}
		t.Cleanup(func() { os.RemoveAll(dir) })
		info, err := os.Stat(dir)
		if err != nil || info.Mode().Perm() != 0o700 || info.Sys().(*syscall.Stat_t).Uid != uint32(os.Getuid()) {
			t.Fatalf("folder stat: %v, %v", info, err)
		}
		entries, err := os.ReadDir(dir)
		if err != nil || len(entries) != 0 || (first == "" && exists(e.state)) {
			t.Fatal("folder created state or returned a nonempty directory")
		}
		first = dir
		checked("ask", tc.flag, tc.agent, "codex", e.request, filepath.Join(dir, "result"))
		if !exists(filepath.Join(e.state, tc.key)) || readFile(filepath.Join(dir, "result")) != "codex answer" {
			t.Fatal("wrong caller or reviewer")
		}
		saved := "saved bytes for " + tc.key + "\n"
		if err := os.WriteFile(filepath.Join(e.state, tc.key+".answer"), []byte(saved), 0o600); err != nil {
			t.Fatal(err)
		}
		for range 2 {
			if got := checked("answer", tc.flag, tc.agent); got != saved {
				t.Fatalf("saved answer %q", got)
			}
		}
		cmp := filepath.Join(e.tmp, "parle.compare-"+tc.agent)
		checked("compare", tc.flag, tc.agent, e.request, cmp)
		if got := readFile(filepath.Join(cmp, "own.md")); got != tc.agent+" answer" {
			t.Fatalf("own: %s", got)
		}
		checked("end", tc.flag, tc.agent)
		if exists(dir) || exists(filepath.Join(e.state, tc.key+".answer")) {
			t.Fatal("end left caller files")
		}
	}
	t.Setenv("CODEX_THREAD_ID", "")
	for _, args := range [][]string{{"folder", "extra"}, {"answer"}, {"answer", "-c", "codex"}, {"answer", "codex:other"},
		{"answer", "-c", "claude", "claude:s1"}, {"answer", "--caller", "claude", "-c", "codex"}} {
		if out, _, code := runParle(t, false, args...); code == 0 || out != "" {
			t.Errorf("%q: %d, %q", args, code, out)
		}
	}
}

func TestHelpExamplesSelectTheInheritedCaller(t *testing.T) {
	t.Parallel()
	help, _, _ := runParle(t, false, "--help")
	for _, caller := range []string{"parle ask -c claude ", "parle ask --caller codex "} {
		if !strings.Contains(help, caller) {
			t.Errorf("help examples do not show %q", caller)
		}
	}
	if strings.Contains(help, "$CLAUDE_SESSION_ID") {
		t.Error("help examples use $CLAUDE_SESSION_ID, which Claude Code does not set")
	}
}

func TestVersionCommandAndFlagsPrintTheSameLine(t *testing.T) {
	t.Parallel()
	for _, form := range []string{"version", "-v", "--version"} {
		got, errOut, code := runParle(t, true, form)
		if code != 0 || got != "parle v"+programVersion+"\n" || errOut != "" {
			t.Errorf("%s = %q, %q, %d", form, got, errOut, code)
		}
	}
}

//gavel:serial sets PARLE_STATE and the time settings
func TestCommandLineRefusesBadUsage(t *testing.T) {
	t.Setenv("PARLE_STATE", t.TempDir())
	cases := [][]string{
		{},
		{"review"},
		{"ask", "claude:s1"},
		{"ask", "claude:s1", "r"},
		{"ask", "claude:s1", "", "r", "a"},
		{"ask", "claude:s1", "codex", "r", "a", "x"},
		{"ask", "-p", "", "claude:s1", "r", "a"},
		{"end", "claude:s1", "x"},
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
	for _, name := range []string{"PARLE_LIMIT", "PARLE_WINDOW", "PARLE_WINDOW_MS"} {
		t.Setenv(name, "")
	}
	t.Setenv("PARLE_LIMIT_MS", "soon")
	for _, args := range [][]string{{"ask", "claude:s1", "codex", "r", "a"}, {"compare", "claude:s1", "r", "o"}} {
		if _, errOut, code := runParle(t, false, args...); code != 1 || !strings.Contains(errOut, "PARLE_LIMIT_MS \"soon\" is not a positive whole number of milliseconds") {
			t.Errorf("%s with a bad PARLE_LIMIT_MS = %d, %q", args[0], code, errOut)
		}
	}
}

// clearTimeSettings clears every time setting, so a test starts from none.
func clearTimeSettings(t *testing.T) {
	t.Helper()
	for _, name := range []string{"PARLE_LIMIT", "PARLE_WINDOW", "PARLE_LIMIT_MS", "PARLE_WINDOW_MS"} {
		t.Setenv(name, "")
	}
}

//gavel:serial sets PATH and other environment variables through useEnv
func TestAskAndCompareRefuseASetOldTimeSetting(t *testing.T) {
	cases := []struct {
		name, value string
		want        []string
		valued      bool
	}{
		{"PARLE_LIMIT", "600", []string{"PARLE_LIMIT is no longer read", "PARLE_LIMIT_MS=600000"}, true},
		{"PARLE_WINDOW", "1800", []string{"PARLE_WINDOW is no longer read", "PARLE_WINDOW_MS=1800000"}, true},
		{"PARLE_LIMIT", "soon", []string{"PARLE_LIMIT is no longer read", "set PARLE_LIMIT_MS in whole milliseconds"}, false},
		{"PARLE_WINDOW", "soon", []string{"PARLE_WINDOW is no longer read", "set PARLE_WINDOW_MS in whole milliseconds"}, false},
	}
	for _, c := range cases {
		t.Run(c.name+"="+c.value, func(t *testing.T) {
			e := newCmdEnv(t)
			useEnv(t, e)
			clearTimeSettings(t)
			t.Setenv(c.name, c.value)
			runs := map[string]func() (string, string, int){
				"ask": func() (string, string, int) {
					return runParleIn(t, strings.NewReader("Review.\n"), "ask", "claude:s1")
				},
				"compare": func() (string, string, int) {
					return runParle(t, false, "compare", "claude:s1", e.request, filepath.Join(e.tmp, "parle.cmp"))
				},
			}
			for op, call := range runs {
				out, errOut, code := call()
				if code != 1 || out != "" || strings.Count(errOut, "\n") != 1 {
					t.Errorf("%s = %d, stdout %q, stderr %q; want exit 1 and one line", op, code, out, errOut)
				}
				for _, part := range c.want {
					if !strings.Contains(errOut, part) {
						t.Errorf("%s stderr %q lacks %q", op, errOut, part)
					}
				}
				if !c.valued && strings.Contains(errOut, "=") {
					t.Errorf("%s stderr %q holds a value for a setting that cannot be converted", op, errOut)
				}
			}
			if exists(filepath.Join(e.log, "order")) || exists(e.state) {
				t.Errorf("a refused command started a reviewer or wrote state")
			}
		})
	}
}

//gavel:serial sets PATH and other environment variables through useEnv
func TestTimeSettingsReachAskFromTheEnvironment(t *testing.T) {
	e := newCmdEnv(t)
	useEnv(t, e)
	clearTimeSettings(t)
	// A 60,000 ms window shows in the time left after the ask: 50 to 59
	// seconds, so a slow machine has ten seconds of room.
	t.Setenv("PARLE_WINDOW_MS", "60000")
	left := regexp.MustCompile(`since the first ask, 0m 5\d\.\d{3}s left\n`)
	if _, errOut, code := runParleIn(t, strings.NewReader("Review.\n"), "ask", "claude:s1"); code != 0 || !left.MatchString(errOut) {
		t.Errorf("ask with a 60,000 ms window = %d, %q", code, errOut)
	}
	// A 1,500 ms limit stops a reviewer that would run for 30 seconds.
	t.Setenv("PARLE_LIMIT_MS", "1500")
	t.Setenv("FAKE_HANG", "1")
	start := time.Now()
	_, errOut, code := runParleIn(t, strings.NewReader("Review.\n"), "ask", "claude:s1")
	if waited := time.Since(start); code != 1 || waited >= 3*time.Second || !strings.Contains(errOut, "exceeded its 0m 1.500s limit") ||
		!strings.Contains(errOut, "raise PARLE_LIMIT_MS or") {
		t.Errorf("ask with a 1,500 ms limit = %d after %s, %q", code, waited, errOut)
	}
}

//gavel:serial sets PATH and other environment variables through useEnv
func TestEndAnswerAndSweepIgnoreTheTimeSettings(t *testing.T) {
	e := newCmdEnv(t)
	useEnv(t, e)
	clearTimeSettings(t)
	if _, errOut, code := runParleIn(t, strings.NewReader("Review.\n"), "ask", "claude:s1"); code != 0 {
		t.Fatalf("ask = %d, %q", code, errOut)
	}
	// An answer that parle could not publish waits beside the caller's folder.
	const saved = "saved bytes\n"
	if err := os.WriteFile(filepath.Join(e.state, "claude-s1.answer"), []byte(saved), 0o600); err != nil {
		t.Fatal(err)
	}
	if out, errOut, code := runParle(t, false, "answer", "claude:s1"); code != 0 || out != saved {
		t.Fatalf("answer = %d, %q, %q", code, out, errOut)
	}
	type result struct {
		out, errOut string
		code        int
	}
	read := func() map[string]result {
		got := map[string]result{}
		for _, args := range [][]string{{"answer", "claude:s1"}, {"sweep"}} {
			out, errOut, code := runParle(t, false, args...)
			got[args[0]] = result{out, errOut, code}
		}
		return got
	}
	plain := read()
	t.Setenv("PARLE_LIMIT", "600")
	t.Setenv("PARLE_WINDOW_MS", "soon")
	for op, with := range read() {
		if with != plain[op] {
			t.Errorf("%s with the time settings = %+v, want %+v as with none", op, with, plain[op])
		}
	}
	out, errOut, code := runParle(t, false, "end", "claude:s1")
	if code != 0 || errOut != "" || !strings.Contains(out, "parle: retired codex session") || !strings.Contains(out, "parle: the exchange took 0m ") {
		t.Errorf("end with the time settings = %d, %q, %q", code, out, errOut)
	}
}

func TestHelpAndGuideNameOnlyTheNewTimeFormAndSettings(t *testing.T) {
	t.Parallel()
	help, _, _ := runParle(t, false, "--help")
	guide, _, _ := runParle(t, false, "guide")
	for name, text := range map[string]string{"help": help, "guide": guide} {
		// What is left once the new names and unit are taken out must hold no old one.
		rest := strings.NewReplacer("PARLE_LIMIT_MS", "", "PARLE_WINDOW_MS", "", "illiseconds", "").Replace(text)
		for _, old := range []string{"2m13s", "PARLE_LIMIT", "PARLE_WINDOW", "Seconds", "seconds"} {
			if strings.Contains(rest, old) {
				t.Errorf("%s still holds %q", name, old)
			}
		}
	}
	// The guide names no time setting at all; only the help page does.
	if strings.Contains(guide, "PARLE_LIMIT") || strings.Contains(guide, "PARLE_WINDOW") {
		t.Error("the guide names a time setting")
	}
	if !strings.Contains(help, "PARLE_LIMIT_MS") || !strings.Contains(help, "PARLE_WINDOW_MS") {
		t.Error("the help page lacks a new time setting")
	}
}

//gavel:serial sets PARLE_STATE and PARLE_LIMIT_MS
func TestEndAndSweepWithoutSessionsSucceed(t *testing.T) {
	state := t.TempDir()
	t.Setenv("PARLE_STATE", state)
	t.Setenv("PARLE_LIMIT_MS", "")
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
	// The agent running the tests may set its own session variable, which
	// the CALLER check would compare every explicit test caller against.
	for _, k := range []string{"CLAUDE_CODE_SESSION_ID", "CODEX_THREAD_ID"} {
		os.Unsetenv(k)
	}
	// No test reads the developer's own config file.
	config, err := os.MkdirTemp("", "parle-config-guard.")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Setenv("XDG_CONFIG_HOME", config)
	code := m.Run()
	os.RemoveAll(config)
	os.Exit(code)
}

const cmdFakeCodex = `#!/bin/sh
if [ "$1" = --version ]; then echo "codex-fake 1.0"; exit 0; fi
if [ "$1" = archive ]; then echo "$2" >> "$FAKE_LOG/archived"; exit 0; fi
echo codex >> "$FAKE_LOG/order"
printf '%s\n' "$*" >> "$FAKE_LOG/codex-args"
ls "$TMPDIR" > "$FAKE_LOG/tmp-during"
cat > "$FAKE_LOG/request"
out=""; prev=""
for a in "$@"; do [ "$prev" = "-o" ] && out=$a; prev=$a; done
if [ "$FAKE_ANSWER_CODEX" != no-id ]; then echo '{"type":"thread.started","thread_id":"thread-7"}'; fi
if [ "$FAKE_HANG" = 1 ]; then echo $$ > "$FAKE_LOG/pid"; : > "$FAKE_LOG/started"; exec sleep 30; fi
if [ "$FAKE_FAIL" = 1 ]; then echo boom >&2; exit 3; fi
case "$FAKE_ANSWER_CODEX" in
missing) ;;
empty) : > "$out" ;;
space) printf ' \n\t\302\240' > "$out" ;;
padded) printf '\n  codex answer\342\200\213 \n' > "$out" ;;
*) printf 'codex answer' > "$out" ;;
esac
`

const cmdFakeClaude = `#!/bin/sh
if [ "$1" = --version ]; then echo "claude-fake 1.0"; exit 0; fi
echo claude >> "$FAKE_LOG/order"
cat > /dev/null
case "$FAKE_ANSWER_CLAUDE" in
missing) result='' ;;
empty) result=',"result":""' ;;
space) result=',"result":" \n\t\u00a0"' ;;
padded) result=',"result":"\n  claude answer\u200b \n"' ;;
*) result=',"result":"claude answer"' ;;
esac
printf '{"type":"result","is_error":false%s}\n' "$result"
`

// The answers that the fake reviewers give for FAKE_ANSWER_CLAUDE and
// FAKE_ANSWER_CODEX. A blank form is no answer; the padded answer holds white
// space around its text, and a zero-width space, which is no white space.
var (
	blankForms   = []string{"missing", "empty", "space"}
	paddedAnswer = map[string]string{"claude": "\n  claude answer\u200b \n", "codex": "\n  codex answer\u200b \n"}
)

// fakeAnswer makes the fake reviewer of one type give the named answer.
func fakeAnswer(t *testing.T, reviewer, form string) {
	t.Helper()
	t.Setenv("FAKE_ANSWER_"+strings.ToUpper(reviewer), form)
}

//gavel:serial sets PATH and other environment variables through useEnv
func TestAskRejectsCodexAnswerWithoutSessionID(t *testing.T) {
	e := newCmdEnv(t)
	useEnv(t, e)
	t.Setenv("CLAUDE_CODE_SESSION_ID", "s1")
	fakeAnswer(t, "codex", "no-id")
	answer := filepath.Join(e.out, "answer.md")
	out, errOut, code := runParle(t, false, "ask", "claude:s1", "codex", e.request, answer)
	const reason = "codex returned no session ID, so parle discarded any answer from this call"
	if code != 1 || out != "" || errOut != "parle ask: "+reason+askRetryEnding ||
		strings.Contains(errOut, "answered by") || strings.Contains(errOut, "answer stands") || strings.Contains(errOut, "next ask") {
		t.Errorf("ask without a session ID = %d, stdout %q, stderr %q", code, out, errOut)
	}
	for _, path := range []string{answer, filepath.Join(e.state, "claude-s1.answer")} {
		if _, err := os.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("answer left at %s: %v", path, err)
		}
	}

	// A new caller that leaves the reviewer unnamed still gets the fallback's answer.
	t.Setenv("CLAUDE_CODE_SESSION_ID", "s2")
	out, errOut, code = runParleIn(t, strings.NewReader("Review this.\n"), "ask")
	if code != 0 || out != "claude answer" || !strings.Contains(errOut, "codex failed its first ask ("+reason+")") ||
		!strings.Contains(errOut, "parle: answered by claude") {
		t.Errorf("automatic ask = %d, stdout %q, stderr %q", code, out, errOut)
	}

	// The command that the error names recovers, once codex gives its session ID.
	fakeAnswer(t, "codex", "")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "s1")
	if _, errOut, code := runParle(t, false, "ask", "claude:s1", "codex", e.request, answer); code != 0 || readFile(answer) != "codex answer" {
		t.Errorf("the same ask again = %d, stderr %q, answer %q", code, errOut, readFile(answer))
	}
}

//gavel:serial sets PATH and other environment variables through useEnv
func TestCallerAndReviewerErrorsEndWithTheirRecovery(t *testing.T) {
	e := newCmdEnv(t)
	useEnv(t, e)
	answer := func(n int) string { return filepath.Join(e.out, fmt.Sprintf("answer-%d.md", n)) }
	fails := func(want string, args ...string) {
		t.Helper()
		if _, errOut, code := runParle(t, false, args...); code == 0 || !strings.HasSuffix(errOut, want+"\n") {
			t.Errorf("%v = %d, stderr %q, want it to end with %q", args, code, errOut, want)
		}
	}
	works := func(args ...string) {
		t.Helper()
		if _, errOut, code := runParle(t, false, args...); code != 0 {
			t.Errorf("%v = %d, stderr %q", args, code, errOut)
		}
	}

	// With no session variable set, -c names no session.
	fails("; pass CALLER as codex:<session-id>", "ask", "-c", "codex", e.request, answer(1))
	works("ask", "codex:c1", e.request, answer(1))

	// With the other agent's variable set, the caller drops -c.
	t.Setenv("CLAUDE_CODE_SESSION_ID", "s1")
	fails("; drop -c to use this session", "ask", "-c", "codex", e.request, answer(2))
	works("ask", e.request, answer(2))

	fails(`reviewer "gemini" is not claude or codex; name claude or codex`, "ask", "claude:s1", "gemini", e.request, answer(3))
	works("ask", "claude:s1", "codex", e.request, answer(3))
}

//gavel:serial sets PATH and other environment variables through useEnv
func TestSavedAnswerBlankRule(t *testing.T) {
	e := newCmdEnv(t)
	useEnv(t, e)
	t.Setenv("CLAUDE_CODE_SESSION_ID", "s1")
	if err := os.Mkdir(e.state, 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(e.state, "claude-s1.answer")
	const space = " \t\n\u00a0"
	const valid = space + "\u200b" + space
	const raw = space + "\xff" + space
	const blankError = "parle answer: saved ask answer is blank; ask again with your request\n"
	for _, tc := range []struct {
		name, saved, stdout, stderr string
		code                        int
	}{
		{"empty", "", "", blankError, 1},
		{"whitespace", space, "", blankError, 1},
		{"zero-width space", valid, valid, "", 0},
		{"invalid UTF-8", raw, raw, "", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := os.WriteFile(path, []byte(tc.saved), 0o600); err != nil {
				t.Fatal(err)
			}
			for range 2 {
				out, errOut, code := runParle(t, false, "answer", "claude:s1")
				if code != tc.code || out != tc.stdout || errOut != tc.stderr {
					t.Fatalf("answer = %d, stdout %q, stderr %q", code, out, errOut)
				}
				if data, err := os.ReadFile(path); err != nil || string(data) != tc.saved {
					t.Fatalf("saved answer after reading = %q, %v", data, err)
				}
			}
		})
	}
	if exists(filepath.Join(e.log, "order")) {
		t.Error("answer started a reviewer")
	}
}

// The error of an ask or a compare whose reviewer gave no answer ends with
// the command that recovers.
const (
	askRetryEnding     = "; run the same parle ask command again\n"
	compareRetryEnding = "\nrun the same parle compare command again with a new OUTDIR\n"
)

//gavel:serial sets PATH and other environment variables through useEnv
func TestBlankAnswerFailsAskInBothForms(t *testing.T) {
	for _, reviewer := range []string{"claude", "codex"} {
		for _, form := range blankForms {
			t.Run(reviewer+"/"+form, func(t *testing.T) {
				e := newCmdEnv(t)
				useEnv(t, e)
				t.Setenv("CLAUDE_CODE_SESSION_ID", "s1")
				fakeAnswer(t, reviewer, form)
				failed := func(name, out, errOut string, code int) {
					t.Helper()
					if code != 1 || out != "" || strings.Contains(errOut, "answered by") ||
						!strings.Contains(errOut, "parle ask: "+reviewer+" gave no answer: ") || !strings.HasSuffix(errOut, askRetryEnding) {
						t.Errorf("%s form = %d, stdout %q, stderr %q, want exit 1, no answer, and the retry last", name, code, out, errOut)
					}
				}
				out, errOut, code := runParleIn(t, strings.NewReader("Review this.\n"), "ask", "claude:s1", reviewer)
				failed("stdin", out, errOut, code)
				answer := filepath.Join(e.out, "answer.md")
				out, errOut, code = runParleIn(t, strings.NewReader(""), "ask", "claude:s1", reviewer, e.request, answer)
				failed("file", out, errOut, code)
				if _, err := os.Lstat(answer); !errors.Is(err, os.ErrNotExist) {
					t.Errorf("ANSWER exists after a blank answer: %v", err)
				}
			})
		}
	}
}

//gavel:serial sets PATH and other environment variables through useEnv
func TestBlankFirstAnswerFallsBackToTheCallersType(t *testing.T) {
	for _, tc := range []struct{ variable, id, own, other string }{
		{"CLAUDE_CODE_SESSION_ID", "s1", "claude", "codex"},
		{"CODEX_THREAD_ID", "c1", "codex", "claude"},
	} {
		for _, form := range blankForms {
			t.Run(tc.other+"/"+form, func(t *testing.T) {
				e := newCmdEnv(t)
				useEnv(t, e)
				t.Setenv(tc.variable, tc.id)
				fakeAnswer(t, tc.other, form)
				out, errOut, code := runParleIn(t, strings.NewReader("Review this.\n"), "ask")
				if code != 0 || out != tc.own+" answer" || !strings.Contains(errOut, "parle: answered by "+tc.own) ||
					!strings.Contains(errOut, "parle: "+tc.other+" failed its first ask ("+tc.other+" gave no answer: ") ||
					!strings.Contains(errOut, "asking a fresh "+tc.own+" session instead") {
					t.Errorf("ask = %d, stdout %q, stderr %q, want the answer of a fresh %s session", code, out, errOut, tc.own)
				}
				if got := readFile(filepath.Join(e.log, "order")); got != tc.other+"\n"+tc.own {
					t.Errorf("reviewer calls = %q, want %s and then %s", got, tc.other, tc.own)
				}
			})
		}
	}
}

//gavel:serial sets PATH and other environment variables through useEnv
func TestCompareWritesNoBlankSide(t *testing.T) {
	for _, tc := range []struct{ side, reviewer string }{{"own", "claude"}, {"other", "codex"}} {
		for _, form := range blankForms {
			t.Run(tc.side+"/"+form, func(t *testing.T) {
				e := newCmdEnv(t)
				useEnv(t, e)
				t.Setenv("CLAUDE_CODE_SESSION_ID", "s1")
				fakeAnswer(t, tc.reviewer, form)
				files := func(dir string) map[string]string {
					return map[string]string{"own": filepath.Join(dir, "own.md"), "other": filepath.Join(dir, "other.md")}
				}
				first := filepath.Join(e.tmp, "parle.cmp")
				_, errOut, code := runParle(t, false, "compare", "claude:s1", e.request, first)
				if code != 1 || !strings.Contains(errOut, "parle compare: "+tc.side+" review ("+tc.reviewer+"): "+tc.reviewer+" gave no answer: ") ||
					!strings.HasSuffix(errOut, compareRetryEnding) {
					t.Errorf("compare = %d, stderr %q, want exit 1, the %s side's failure, and the retry last", code, errOut, tc.side)
				}
				for side, path := range files(first) {
					data, err := os.ReadFile(path)
					if side == tc.side && !errors.Is(err, os.ErrNotExist) {
						t.Errorf("the blank %s side has a file: %q %v", side, data, err)
					}
					if side != tc.side && (err != nil || len(strings.TrimSpace(string(data))) == 0) {
						t.Errorf("the %s side has no answer: %q %v", side, data, err)
					}
				}
				// The command that the error names recovers, once both answer.
				fakeAnswer(t, tc.reviewer, "")
				next := filepath.Join(e.tmp, "parle.cmp2")
				if _, errOut, code := runParle(t, false, "compare", "claude:s1", e.request, next); code != 0 ||
					readFile(files(next)["own"]) != "claude answer" || readFile(files(next)["other"]) != "codex answer" {
					t.Errorf("compare with a new OUTDIR = %d, stderr %q, own %q, other %q", code, errOut,
						readFile(files(next)["own"]), readFile(files(next)["other"]))
				}
			})
		}
	}
}

// reviewerLog matches each reviewer log path that a message names.
var reviewerLog = regexp.MustCompile(`/[^\s;()]+/log\b`)

//gavel:serial sets PATH and other environment variables through useEnv
func TestErrorNamesAReviewerLogOnlyWhileItExists(t *testing.T) {
	const removed = "its log was removed with the failed session"
	for _, failure := range []struct{ name, variable, value string }{
		{"status", "FAKE_FAIL", "1"},
		{"blank", "FAKE_ANSWER_CODEX", "missing"},
	} {
		t.Run(failure.name, func(t *testing.T) {
			e := newCmdEnv(t)
			useEnv(t, e)
			t.Setenv("CLAUDE_CODE_SESSION_ID", "s1")
			t.Setenv(failure.variable, failure.value)
			// check reports a named log that does not exist, and whether the
			// message names one log or says that the log was removed.
			check := func(command, errOut string, named bool) []string {
				t.Helper()
				logs := reviewerLog.FindAllString(errOut, -1)
				for _, log := range logs {
					if !exists(log) {
						t.Errorf("%s names the log %s, which does not exist: %q", command, log, errOut)
					}
				}
				want := 0
				if named {
					want = 1
				}
				if len(logs) != want || named == strings.Contains(errOut, removed) {
					t.Errorf("%s: stderr %q, want %d named log and the removal note = %t", command, errOut, want, !named)
				}
				return logs
			}
			end := func() {
				t.Helper()
				if _, errOut, code := runParle(t, false, "end", "claude:s1"); code != 0 {
					t.Fatalf("end = %d, %q", code, errOut)
				}
			}

			// A plain ask keeps the failed session, so its error names the log.
			_, errOut, code := runParleIn(t, strings.NewReader("Review this.\n"), "ask", "claude:s1", "codex")
			if code != 1 || !strings.Contains(errOut, "parle ask: codex ") {
				t.Fatalf("ask = %d, %q, want the failure of codex", code, errOut)
			}
			logs := check("plain ask", errOut, true)
			if want := map[string]string{"status": "boom", "blank": ""}[failure.name]; len(logs) == 1 && readFile(logs[0]) != want {
				t.Errorf("the named log holds %q, want the reviewer's stderr %q", readFile(logs[0]), want)
			}
			end()

			// A fallback removes the failed session before its note reaches the caller.
			out, errOut, code := runParleIn(t, strings.NewReader("Review this.\n"), "ask")
			if code != 0 || out != "claude answer" || !strings.Contains(errOut, "parle: codex failed its first ask (") {
				t.Fatalf("fallback = %d, stdout %q, stderr %q", code, out, errOut)
			}
			check("fallback", errOut, false)
			end()

			// compare removes each side's session before its error reaches the caller.
			_, errOut, code = runParle(t, false, "compare", "claude:s1", e.request, filepath.Join(e.tmp, "parle.cmp"))
			if code != 1 || !strings.Contains(errOut, "parle compare: other review (codex): codex ") {
				t.Fatalf("compare = %d, %q, want the failure of the other side", code, errOut)
			}
			check("compare", errOut, false)
			if sides, _ := filepath.Glob(filepath.Join(e.state, "claude-s1-compare-*")); len(sides) != 0 {
				t.Errorf("compare kept session state, so its log was not removed: %q", sides)
			}
		})
	}
}

//gavel:serial sets PATH and other environment variables through useEnv
func TestAnswerWithWhiteSpaceAroundItsTextArrivesUnchanged(t *testing.T) {
	for _, reviewer := range []string{"claude", "codex"} {
		t.Run(reviewer, func(t *testing.T) {
			e := newCmdEnv(t)
			useEnv(t, e)
			t.Setenv("CLAUDE_CODE_SESSION_ID", "s1")
			fakeAnswer(t, reviewer, "padded")
			out, errOut, code := runParleIn(t, strings.NewReader("Review this.\n"), "ask", "claude:s1", reviewer)
			if code != 0 || out != paddedAnswer[reviewer] || !strings.Contains(errOut, "parle: answered by "+reviewer) {
				t.Errorf("stdin form = %d, stdout %q, stderr %q, want %q", code, out, errOut, paddedAnswer[reviewer])
			}
			answer := filepath.Join(e.out, "answer.md")
			_, errOut, code = runParleIn(t, strings.NewReader(""), "ask", "claude:s1", reviewer, e.request, answer)
			if data, err := os.ReadFile(answer); code != 0 || err != nil || string(data) != paddedAnswer[reviewer] {
				t.Errorf("file form = %d, ANSWER %q %v, stderr %q, want %q", code, data, err, errOut, paddedAnswer[reviewer])
			}
		})
	}
}

type cmdEnv struct {
	root, log, state, request string
	// tmp is the parle process's TMPDIR, and out a parle folder in it.
	tmp, out string
	env      []string
}

// newCmdEnv puts fake CLIs on a PATH of their own and returns the environment
// for a parle process.
func newCmdEnv(t *testing.T) cmdEnv {
	t.Helper()
	root := t.TempDir()
	e := cmdEnv{root: root, log: filepath.Join(root, "log"), state: filepath.Join(root, "state"), request: filepath.Join(root, "request.md"),
		tmp: filepath.Join(root, "tmp")}
	e.out = filepath.Join(e.tmp, "parle.out")
	bin := filepath.Join(root, "bin")
	for _, d := range []string{bin, e.log, e.tmp} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(e.out, 0o700); err != nil {
		t.Fatal(err)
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
		"XDG_CONFIG_HOME=" + filepath.Join(root, "config"),
		"TMPDIR=" + e.tmp,
		"PARLE_STATE=" + e.state,
		"PARLE_LIMIT_MS=60000",
		"FAKE_LOG=" + e.log,
		// The memory report of ask -d looks only at folders of the test's own.
		"CLAUDE_CONFIG_DIR=" + filepath.Join(root, "claude-config"),
		"CLAUDE_CODE_PROJECT_DIR_NAME=",
		"CODEX_HOME=" + filepath.Join(root, "codex-home"),
	}
	return e
}

func readFile(path string) string {
	data, _ := os.ReadFile(path)
	return strings.TrimSpace(string(data))
}

//gavel:serial signals child processes
func TestCompareSignalStopsAndCleansUp(t *testing.T) {
	for _, sig := range []syscall.Signal{syscall.SIGINT, syscall.SIGTERM} {
		t.Run(sig.String(), func(t *testing.T) {
			e := newCmdEnv(t)
			cmd := exec.Command(os.Args[0], "compare", "codex:c1", e.request, filepath.Join(e.tmp, "parle.cmp"))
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

//gavel:serial sets PATH and other environment variables from newCmdEnv
func TestComparePrintsTheIDAndAnswerPaths(t *testing.T) {
	e := newCmdEnv(t)
	for _, kv := range e.env {
		k, v, _ := strings.Cut(kv, "=")
		t.Setenv(k, v)
	}
	outDir := filepath.Join(e.tmp, "parle.cmp")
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

//gavel:serial sets PARLE_STATE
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
	if err != nil || last(opts["model"]) != "a" || len(rest) != 2 || rest[0] != "-b" {
		t.Errorf("parseOptions = %v, %q, %v", opts, rest, err)
	}
	forms := map[string]string{"-m": "model", "-f": "file", "--file": "file"}
	opts, rest, err = parseOptions([]string{"-f", "a.md", "--file=sub/b.md", "-m", "x", "-f", "a.md", "r"}, forms)
	if err != nil || !slices.Equal(opts["file"], []string{"a.md", "sub/b.md", "a.md"}) || last(opts["model"]) != "x" ||
		!slices.Equal(rest, []string{"r"}) {
		t.Errorf("repeated -f = %v, %q, %v; want every value in order", opts, rest, err)
	}
	if _, errOut, code := runParle(t, false, "ask", "-m", "x", "claude:s1", "r", "a"); code != 1 || !strings.Contains(errOut, "needs a named REVIEWER") {
		t.Errorf("model without REVIEWER = %d, %q", code, errOut)
	}
}

func runParleIn(t *testing.T, stdin io.Reader, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	var out, errOut strings.Builder
	code = run(args, stdin, &out, &errOut, false)
	return out.String(), errOut.String(), code
}

// useEnv applies a command environment to this process, with no session
// variables unless a test sets them.
func useEnv(t *testing.T, e cmdEnv) {
	t.Helper()
	for _, kv := range e.env {
		k, v, _ := strings.Cut(kv, "=")
		t.Setenv(k, v)
	}
	for _, k := range []string{"CLAUDE_CODE_SESSION_ID", "CODEX_THREAD_ID", "PARLE_ASKS", "PARLE_WINDOW_MS", "PARLE_LIMIT", "PARLE_WINDOW", "PARLE_EFFORT", "FAKE_HANG", "FAKE_FAIL"} {
		t.Setenv(k, "")
	}
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

//gavel:serial sets PATH and other environment variables through useEnv
func TestCallerComesFromTheSessionVariablesAtTheCommandLine(t *testing.T) {
	e := newCmdEnv(t)
	useEnv(t, e)
	piped := func() io.Reader { return strings.NewReader("Review this.\n") }

	t.Setenv("CLAUDE_CODE_SESSION_ID", "s1")
	if _, errOut, code := runParleIn(t, piped(), "ask"); code != 0 || !exists(filepath.Join(e.state, "claude-s1")) {
		t.Errorf("ask from CLAUDE_CODE_SESSION_ID = %d, %q", code, errOut)
	}
	if _, errOut, code := runParle(t, false, "end"); code != 0 || exists(filepath.Join(e.state, "claude-s1")) {
		t.Errorf("end from CLAUDE_CODE_SESSION_ID = %d, %q", code, errOut)
	}
	if _, errOut, code := runParle(t, false, "compare", e.request, filepath.Join(e.tmp, "parle.cmp")); code != 0 {
		t.Errorf("compare from CLAUDE_CODE_SESSION_ID = %d, %q", code, errOut)
	}
	if got := readFile(filepath.Join(e.log, "order")); got != "codex\nclaude\ncodex" {
		t.Errorf("compare for a claude caller asked %q", got)
	}

	t.Setenv("CODEX_THREAD_ID", "t1")
	if _, _, code := runParleIn(t, piped(), "ask"); code != 0 || !exists(filepath.Join(e.state, "claude-s1")) || exists(filepath.Join(e.state, "codex-t1")) {
		t.Errorf("with both variables set, Claude's did not win: %d", code)
	}
	if _, _, code := runParle(t, false, "ask", "codex:t1", "claude", e.request, filepath.Join(e.out, "a.md")); code != 0 || !exists(filepath.Join(e.state, "codex-t1")) {
		t.Errorf("an explicit CALLER that the environment names did not win: %d", code)
	}
	t.Setenv("CLAUDE_CODE_SESSION_ID", "")
	if _, _, code := runParleIn(t, piped(), "ask", "claude"); code != 0 || !exists(filepath.Join(e.state, "codex-t1")) {
		t.Errorf("ask from CODEX_THREAD_ID = %d", code)
	}

	t.Setenv("CODEX_THREAD_ID", "a b")
	if _, errOut, code := runParle(t, false, "end"); code != 1 || !strings.Contains(errOut, "CODEX_THREAD_ID") {
		t.Errorf("malformed variable = %d, %q", code, errOut)
	}
	t.Setenv("CODEX_THREAD_ID", "")
	for _, args := range [][]string{{"ask"}, {"compare", e.request, filepath.Join(e.tmp, "parle.cmp2")}, {"end"}} {
		_, errOut, code := runParleIn(t, piped(), args...)
		for _, part := range []string{"CLAUDE_CODE_SESSION_ID", "CODEX_THREAD_ID", "claude:<session-id>", "codex:<session-id>"} {
			if code != 1 || !strings.Contains(errOut, part) {
				t.Errorf("%q with no variables = %d, %q; want %s", args, code, errOut, part)
			}
		}
	}
}

//gavel:serial sets PATH and other environment variables through useEnv
func TestAskReadsStdinAndWritesOnlyTheAnswer(t *testing.T) {
	e := newCmdEnv(t)
	useEnv(t, e)
	out, errOut, code := runParleIn(t, strings.NewReader("Review this.\n"), "ask", "claude:s1")
	if code != 0 || out != "codex answer" {
		t.Errorf("stdin ask = %d, stdout %q, stderr %q", code, out, errOut)
	}
	if !strings.Contains(errOut, "parle: answered by codex; model requested \"gpt-6.2-astra\"; effort requested \"high\"; call 1 of 5 took ") || !strings.Contains(errOut, "Then run parle end") ||
		!strings.Contains(errOut, "Report the outcome to your user, then this final-review line, no period:\n"+
			"Consultation · REVIEWER MODEL EFFORT · <H> High, <M> Medium, <L> Low · elapsed TOTAL\n"+
			"then a line per finding: what was wrong, what changed or why it stays open.") ||
		strings.Contains(errOut, "then, for the final review only") || strings.Contains(errOut, "Open your report") ||
		!strings.Contains(errOut, "TOTAL: the last answered by line's time since the first ask; if your workflow joins earlier "+
			"exchanges, add theirs. Round once, to the second.") ||
		strings.Contains(errOut, "call CALL") || strings.Contains(errOut, "exchange TOTAL") || strings.Contains(errOut, "Take both times") ||
		!strings.Contains(errOut, "Add ', <U> unlabeled' after Low if any; never guess a label.") ||
		!strings.Contains(errOut, "'no findings' only for a complete review with none of any kind.") ||
		strings.Contains(errOut, "Start with REVIEWER") || strings.Contains(errOut, "sentence of its own") ||
		strings.Contains(errOut, "PARLE_") || strings.Contains(errOut, "econds") {
		t.Errorf("stderr lacks the answer guidance: %q", errOut)
	}
	devNull, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer devNull.Close()
	for name, stdin := range map[string]io.Reader{"whitespace": strings.NewReader(" \n\t\n"), "terminal": devNull} {
		_, errOut, code := runParleIn(t, stdin, "ask", "claude:s2")
		if code != 2 || !strings.Contains(errOut, "pass REQUEST ANSWER") {
			t.Errorf("%s stdin = %d, %q", name, code, errOut)
		}
	}
	if _, errOut, code := runParleIn(t, strings.NewReader("Review this.\n"), "ask", ""); code != 2 || !strings.Contains(errOut, "REVIEWER is empty") {
		t.Errorf("empty REVIEWER with a piped request = %d, %q", code, errOut)
	}
	if got := readFile(filepath.Join(e.log, "order")); got != "codex" {
		t.Errorf("refused asks reached a reviewer: %q", got)
	}
}

//gavel:serial sets PATH and other environment variables through useEnv
func TestSixthAskExitsThreeWithTheRefusalLine(t *testing.T) {
	e := newCmdEnv(t)
	useEnv(t, e)
	for i := range 5 {
		if _, errOut, code := runParleIn(t, strings.NewReader("Review.\n"), "ask", "claude:s1"); code != 0 {
			t.Fatalf("ask %d = %d, %q", i+1, code, errOut)
		}
	}
	out, errOut, code := runParleIn(t, strings.NewReader("Review.\n"), "ask", "claude:s1")
	want := "parle ask: exchange limit reached (5 of 5 asks used); this is not a failure; report to your user, then run parle end; " +
		"parle end clears exchange state but does not authorize another exchange\n"
	if code != 3 || errOut != want || out != "" {
		t.Errorf("sixth ask = %d, %q, %q; want 3 and %q", code, out, errOut, want)
	}
	if _, _, code := runParle(t, false, "end", "claude:s1"); code != 0 {
		t.Fatal("end failed")
	}
	if _, errOut, code := runParleIn(t, strings.NewReader("Review.\n"), "ask", "claude:s1"); code != 0 || !strings.Contains(errOut, "call 1 of 5") {
		t.Errorf("ask after end = %d, %q", code, errOut)
	}
	t.Setenv("PARLE_ASKS", "x")
	if _, errOut, code := runParle(t, false, "sweep"); code != 1 || !strings.Contains(errOut, "PARLE_ASKS") {
		t.Errorf("bad PARLE_ASKS = %d, %q", code, errOut)
	}
	t.Setenv("PARLE_ASKS", "")
	t.Setenv("PARLE_WINDOW_MS", "0")
	if _, errOut, code := runParleIn(t, strings.NewReader("Review.\n"), "ask", "claude:s1"); code != 1 || !strings.Contains(errOut, "PARLE_WINDOW_MS \"0\" is not a positive whole number of milliseconds") {
		t.Errorf("bad PARLE_WINDOW_MS = %d, %q", code, errOut)
	}
}

//gavel:serial sets PATH and other environment variables through useEnv and signals child processes
func TestPausedAskHoldsTheLockUntilItsProcessEnds(t *testing.T) {
	e := newCmdEnv(t)
	useEnv(t, e)
	cmd := exec.Command(os.Args[0], "ask", "codex:c1", "codex", e.request, filepath.Join(e.out, "answer.md"))
	cmd.Env = append(e.env, "PARLE_RUN_MAIN=1", "FAKE_HANG=1")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	stop := func() {
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		_ = cmd.Wait()
	}
	deadline := time.Now().Add(10 * time.Second)
	for !exists(filepath.Join(e.log, "started")) {
		if time.Now().After(deadline) {
			stop()
			t.Fatal("the paused ask never reached its reviewer")
		}
		time.Sleep(20 * time.Millisecond)
	}
	for _, args := range [][]string{{"ask", "codex:c1", "codex", e.request, filepath.Join(e.out, "b.md")}, {"end", "codex:c1"}} {
		if _, errOut, code := runParle(t, false, args...); code != 1 || !strings.Contains(errOut, "still running") {
			t.Errorf("%q during the paused ask = %d, %q", args[0], code, errOut)
		}
	}
	// The sweep scans two fixture roots; the second holds the paused ask's
	// folder, aged past the stale age, which its claim must protect.
	// An equally old unclaimed folder beside it proves that sweep scans that root.
	loose := filepath.Join(e.tmp, "parle.loose")
	if err := os.Mkdir(loose, 0o700); err != nil {
		t.Fatal(err)
	}
	then := time.Now().Add(-2 * time.Hour)
	for _, p := range []string{e.out, loose} {
		if err := os.Chtimes(p, then, then); err != nil {
			t.Fatal(err)
		}
	}
	var sweepOut, sweepErr strings.Builder
	if code := run([]string{"sweep", "0"}, strings.NewReader(""), &sweepOut, &sweepErr, false, t.TempDir(), e.tmp); code != 0 ||
		!exists(filepath.Join(e.state, "codex-c1")) || !exists(e.out) || exists(loose) ||
		!strings.Contains(sweepOut.String(), "parle: removed "+loose+"\n") ||
		!strings.Contains(sweepErr.String(), "parle: kept "+e.out+": another caller still claims this folder\n") {
		t.Errorf("sweep during the paused ask = %d, %q, %q", code, sweepOut.String(), sweepErr.String())
	}
	stop()
	if _, errOut, code := runParle(t, false, "ask", "codex:c1", "codex", e.request, filepath.Join(e.out, "c.md")); code != 0 || !strings.Contains(errOut, "call 2 of 5") ||
		readFile(filepath.Join(e.out, "c.md")) != "codex answer" {
		t.Errorf("ask after the paused process ended = %d, %q", code, errOut)
	}
	if !exists(filepath.Join(e.state, "codex-c1.lock")) {
		t.Error("the lock file is not in the state root")
	}
}

//gavel:serial sets PARLE_STATE
func TestGuidePrintsBothPartsAndChangesNoFiles(t *testing.T) {
	state := t.TempDir()
	t.Setenv("PARLE_STATE", state)
	guide, errOut, code := runParle(t, false, "guide")
	if code != 0 || errOut != "" {
		t.Fatalf("guide = %d, %q", code, errOut)
	}
	for _, part := range []string{
		"parle masks recognized AWS keys and secrets, GitHub tokens, Anthropic and OpenAI keys,",
		"PEM private keys, Slack tokens, Google API keys and Stripe live keys.",
		"Each -f file can be up to 10 MiB. For a larger file, share an excerpt.",
		"Writing a request", "Send only open questions and the context needed to answer them.",
		"Use -f PATH for each file the reviewer needs. The reviewer cannot read your other files.",
		"A Codex reviewer can also read system files and the folders that hold the codex binary.",
		"lists shared files and their copies",
		"Leave out your user's personal details. Say how you want the answer formatted.",
		"Handling the answer", "Apply it, explain why you disagree or ask your user to decide.",
		"Ask again only to send revisions or clarify a finding.",
		"Run at most two review rounds on a plan and three on a change.",
		"Each later round requires a High finding, and on a change a High that the\n  change introduced, exposed or left unfixed.",
		"Report a pre-existing finding to your user as a follow-up. It starts no round.",
		"If another round would repeat a finding without new evidence, stop and report\n  the risk and its trigger. " +
			"Within the round limit, use plain ask for one\n  unresolved question, or ask -d for a specific fix.",
		"With an attached diff, reviewers also mark as pre-existing each finding that\n  the change did not introduce or expose.",
		"parle adds these questions once in an exchange, until an ask -p gets its answer.",
		"If the last round still finds a High, stop and ask in that report whether to continue.",
		"List every unresolved finding.", "Then run parle end.",
		"Give your user one report: the outcome, then one line on the final review, with\n" +
			"  no period, then one line per finding. For example,\n    The plan is ready.\n" +
			"    Consultation · codex gpt-6.2-astra high · 1 High, 2 Medium, 0 Low · elapsed 9m 43s\n",
		"Elapsed is the time since the first ask on the last answered by line, including\n" +
			"  your work between asks. If your workflow counts earlier exchanges in this review,\n" +
			"  add each one's elapsed. Round once at the end: 10.400s and 20.400s make 0m 31s.",
		"parle end prints the total time and each saved ask time, summing two or more,\n  for your user.",
		"Effort is always the requested setting, and so is a Codex model.",
		"Count unlabeled findings separately, as \", 2 unlabeled\" after Low, and only when\n  there are any. Never guess a label.",
		"Identify failed or incomplete reviews.",
		"stdout", "stderr", "Exit status 3", "not a failure", "does not authorize another exchange",
	} {
		if !strings.Contains(guide, part) {
			t.Errorf("guide lacks %q", part)
		}
	}
	// The one-line report replaced the three-sentence report.
	// The report line shows one time, elapsed, and follows the outcome.
	for _, gone := range []string{"sentence of its own", "requested-only", "The exchange took", "· call ", "· exchange ", "Take both",
		"End with one line", "Open it with one line"} {
		if strings.Contains(guide, gone) {
			t.Errorf("guide still holds %q", gone)
		}
	}
	outcome, line, findings := strings.Index(guide, "    The plan is ready."), strings.Index(guide, "    Consultation · "),
		strings.Index(guide, "Say what was wrong and what changed.")
	if outcome < 0 || line < outcome || findings < line || strings.Count(guide, "    Consultation · ") != 1 {
		t.Errorf("the guide does not give the outcome, one example line, then the findings: %d, %d, %d", outcome, line, findings)
	}
	// The order of a request; it replaced a line that only marked settled items.
	order := "Write the request in this order. First your user's own words, without personal details. " +
		"Then each relevant settled decision and resolved finding, marked as settled. " +
		"Then the open question and its evidence, with the path of each shared file. " +
		"Last, your own claims, each labeled as yours."
	_, writing, _ := strings.Cut(guide, "\nWriting a request\n")
	writing, _, _ = strings.Cut(writing, "\nReviewing a plan\n")
	if flat := strings.Join(strings.Fields(writing), " "); !strings.Contains(flat, order) ||
		strings.Contains(guide, "Mark settled decisions and resolved findings as settled.") {
		t.Errorf("Writing a request lacks the request order %q, or the guide keeps the line it replaced", order)
	}
	if entries, _ := os.ReadDir(state); len(entries) != 0 {
		t.Errorf("guide wrote %v", entries)
	}
	help, _, _ := runParle(t, false, "help")
	for _, text := range []string{help, guide} {
		if m := frameworkWordIn(text); m != "" {
			t.Errorf("user-facing text says %q", m)
		}
	}
}

// frameworkWord finds a governance-framework word in user-facing text.
var frameworkWord = regexp.MustCompile(`(?i)gavel|govna|\bconsult|\bdirector\b|project rules`)

// reportLabel is the report line's label, the one framework word
// allowed in user-facing text.
const reportLabel = "Consultation · "

// frameworkWordIn returns the first framework word in text, after it drops
// each report-line label.
func frameworkWordIn(text string) string {
	return frameworkWord.FindString(strings.ReplaceAll(text, reportLabel, ""))
}

func TestFrameworkWordMatchesBothNames(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"GaVeL", "GoVnA", "Consult", "consultant", "a Consultation"} {
		if frameworkWordIn(name) == "" {
			t.Errorf("framework check missed %q", name)
		}
	}
	if m := frameworkWordIn(reportLabel + "codex"); m != "" {
		t.Errorf("framework check refuses the report line's label: %q", m)
	}
}

//gavel:serial sets PATH and other environment variables through useEnv
func TestRefusedArgumentsExitOneWithoutState(t *testing.T) {
	e := newCmdEnv(t)
	useEnv(t, e)
	t.Setenv("CODEX_THREAD_ID", "t1")
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"ask", e.request, filepath.Join(e.root, "answer.md")}, "parle folder"},
		{[]string{"ask", "claude:t1", "claude", e.request, filepath.Join(e.out, "a.md")}, "not this session"},
		{[]string{"ask", "codex:t2", "claude", e.request, filepath.Join(e.out, "a.md")}, "not this session"},
		{[]string{"compare", "codex:t2", e.request, filepath.Join(e.tmp, "parle.cmp")}, "not this session"},
		{[]string{"end", "claude:t1"}, "not this session"},
		{[]string{"ask", "-m", "--x", "claude", e.request, filepath.Join(e.out, "a.md")}, "starts with -"},
		{[]string{"compare", "-t", "-x", e.request, filepath.Join(e.tmp, "parle.cmp")}, "starts with -"},
	} {
		if _, errOut, code := runParle(t, false, tc.args...); code != 1 || !strings.Contains(errOut, tc.want) {
			t.Errorf("%q = %d, %q; want exit 1 and %q", tc.args, code, errOut, tc.want)
		}
	}
	if exists(e.state) || exists(filepath.Join(e.tmp, "parle.cmp")) || exists(filepath.Join(e.out, "a.md")) {
		t.Error("a refused call changed state or wrote a file")
	}
	if got := readFile(filepath.Join(e.log, "order")); got != "" {
		t.Errorf("a refused call reached a reviewer: %q", got)
	}
	if _, errOut, code := runParle(t, false, "ask", "codex:t1", "claude", e.request, filepath.Join(e.out, "a.md")); code != 0 {
		t.Errorf("ask as this session = %d, %q", code, errOut)
	}
	if _, errOut, code := runParle(t, false, "end", "codex:t1"); code != 0 {
		t.Errorf("end as this session = %d, %q", code, errOut)
	}
}

//gavel:serial sets PATH and other environment variables through useEnv
func TestCallerIDsContainingCompareChangeNoState(t *testing.T) {
	e := newCmdEnv(t)
	useEnv(t, e)
	for _, args := range [][]string{
		{"ask", "claude:x-compare-y-own", "claude", e.request, filepath.Join(e.out, "a.md")},
		{"compare", "claude:x-compare-y-own", e.request, filepath.Join(e.tmp, "parle.cmp")},
		{"end", "claude:x-compare-y-own"},
	} {
		if _, errOut, code := runParle(t, false, args...); code != 1 || !strings.Contains(errOut, "reserves for comparison sessions") {
			t.Errorf("%q = %d, %q; want exit 1 and the -compare- refusal", args, code, errOut)
		}
	}
	t.Setenv("CLAUDE_CODE_SESSION_ID", "x-compare-y")
	if _, errOut, code := runParle(t, false, "end"); code != 1 || !strings.Contains(errOut, "CLAUDE_CODE_SESSION_ID") {
		t.Errorf("end with a -compare- session variable = %d, %q", code, errOut)
	}
	if exists(e.state) || exists(filepath.Join(e.tmp, "parle.cmp")) || exists(filepath.Join(e.out, "a.md")) {
		t.Error("a refused -compare- caller changed state or wrote a file")
	}
}

func TestGuideTellsPrefixRuleCallersHowToRunParle(t *testing.T) {
	t.Parallel()
	guide, _, _ := runParle(t, false, "guide")
	fileForm := "Codex callers and callers with command prefix rules use this file form."
	stdinForm := "The stdin form is also supported."
	for _, part := range []string{
		"Running parle", fileForm, stdinForm,
		"Run parle folder once per exchange",
		"Write the request in that folder first.",
		"Run parle ask REQUEST ANSWER with a new ANSWER name in that folder for each ask.",
		"Read ANSWER only after parle exits 0. Run parle end when finished.",
		"Run each command on its own with literal arguments. Command rules cannot match",
		"pipes, redirects, heredocs, variable or command substitution, or inline\n  environment assignments.",
		"$CLAUDE_CODE_SESSION_ID first, then $CODEX_THREAD_ID",
	} {
		if !strings.Contains(guide, part) {
			t.Errorf("guide lacks %q", part)
		}
	}
	// A caller that reads only the first lines must meet the file form, since
	// Codex chose a heredoc when the stdin form came first. The guide leads
	// with its commands, and names who must use them right after.
	if !strings.HasPrefix(guide, "Running parle\n  Run parle folder once per exchange. Write the request in that folder first.\n"+
		"  Run parle ask REQUEST ANSWER with a new ANSWER name in that folder for each ask.\n") ||
		!strings.Contains(guide, "Run parle end when finished.\n  "+fileForm+"\n") ||
		strings.Index(guide, stdinForm) < strings.Index(guide, fileForm) {
		t.Error("the guide does not open with Running parle and its file form")
	}
	help, _, _ := runParle(t, false, "help")
	examples := help[strings.Index(help, "parle ask /tmp/parle."):]
	if strings.ContainsAny(examples, "<>|$;\x60") || strings.Contains(guide, "mktemp") {
		t.Error("help or guide contains a shell recipe")
	}
	for line := range strings.SplitSeq(examples, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 || fields[0] != "parle" || fields[1] != "ask" || strings.Contains(line, "<") {
			continue
		}
		answer := fields[len(fields)-1]
		if strings.Contains(line, ">") || !strings.HasPrefix(filepath.Base(filepath.Dir(answer)), "parle.") {
			t.Errorf("help example %q does not put ANSWER in a parle.* folder", line)
		}
	}
}

//gavel:serial sets PATH and other environment variables through useEnv
func TestCallerInstructionsUseLiteralCommands(t *testing.T) {
	e := newCmdEnv(t)
	useEnv(t, e)
	t.Setenv("CODEX_THREAD_ID", "c1")
	quick := docSection(t, "README.md", "## Quick Start")
	for _, want := range []string{"\nparle folder\n", "\nparle ask ", "\nparle end\n"} {
		if !strings.Contains(quick, want) {
			t.Errorf("README.md Quick Start lacks %q", strings.TrimSpace(want))
		}
	}
	usage := quick + "\n" + docSection(t, "arch.md", "## Behavior")
	commands := append([]string{}, helpPage().Examples...)
	for _, block := range regexp.MustCompile("(?s)```bash\n(.*?)\n```").FindAllStringSubmatch(usage, -1) {
		commands = append(commands, strings.Split(block[1], "\n")...)
	}
	for _, match := range regexp.MustCompile("`(parle [^`\n]+)`").FindAllStringSubmatch(usage, -1) {
		commands = append(commands, match[1])
	}
	rules := docSection(t, "README.md", "## Codex Rules") + "\n" + docSection(t, "README.md", "## Claude Code Rules")
	for _, match := range regexp.MustCompile(`"(?:Bash\()?(parle [^")]+)`).FindAllStringSubmatch(rules, -1) {
		commands = append(commands, match[1])
	}
	bad := regexp.MustCompile(`[<>|$` + "\x60" + `]|&&|\bmktemp\b|(?:^|\s)[A-Za-z_][A-Za-z_0-9]*=`)
	for _, cmd := range commands {
		if !strings.HasPrefix(cmd, "parle ") || bad.MatchString(cmd) || strings.Contains(cmd, ";") {
			t.Errorf("command needs shell setup: %q", cmd)
		}
	}
	// Guide and error prose can name settings. Inspect each line that gives a command.
	lines := strings.Split(guideText, "\n")
	for _, args := range [][]string{{"ask"}, {"ask", e.request, filepath.Join(e.root, "bad-answer")}, {"compare", e.request, e.root}} {
		_, msg, code := runParle(t, false, args...)
		if code == 0 {
			t.Fatalf("expected a usage or path refusal for %q", args)
		}
		lines = append(lines, msg)
	}
	command := regexp.MustCompile(`\bparle (ask|end|folder|answer|compare|sweep|guide)\b`)
	for _, line := range lines {
		if strings.Contains(line, "mktemp") || (command.MatchString(line) && bad.MatchString(line)) {
			t.Errorf("command guidance needs shell setup: %q", line)
		}
	}
}

//gavel:serial sets PATH and other environment variables through useEnv
func TestBadEffortStopsEveryStateCommand(t *testing.T) {
	e := newCmdEnv(t)
	useEnv(t, e)
	t.Setenv("PARLE_EFFORT", "extreme")
	if _, errOut, code := runParle(t, false, "sweep"); code != 1 || !strings.Contains(errOut, "PARLE_EFFORT") {
		t.Errorf("bad PARLE_EFFORT = %d, %q", code, errOut)
	}
	help, _, _ := runParle(t, false, "help")
	if !strings.Contains(help, "PARLE_EFFORT     Reviewer effort for Claude or Codex. Default high.") {
		t.Error("help does not list PARLE_EFFORT and its default")
	}
}

// writeConfig writes parle's config file below the config folder base.
func writeConfig(t *testing.T, base, body string) string {
	t.Helper()
	path := filepath.Join(base, "parle", "config.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// requested returns "reviewer model effort" for each recorded reviewer call.
func requested(t *testing.T, e cmdEnv) []string {
	t.Helper()
	var calls []string
	for line := range strings.Lines(readFile(filepath.Join(e.state, "exchanges.jsonl"))) {
		var rec struct {
			Reviewer string `json:"reviewer"`
			Model    string `json:"requested_model"`
			Effort   string `json:"effort"`
		}
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			t.Fatal(err)
		}
		calls = append(calls, rec.Reviewer+" "+rec.Model+" "+rec.Effort)
	}
	return calls
}

const bothReviewers = `{"claude": {"model": "claude-file", "effort": "low"}, "codex": {"model": "gpt-file", "effort": "xhigh"}}`

//gavel:serial sets PATH and other environment variables through useEnv
func TestFlagsAndEnvironmentWinOverTheConfigFile(t *testing.T) {
	builtin := func(reviewer string) string { return reviewer + " " + consult.DefaultModels[reviewer] + " high" }
	for _, c := range []struct {
		name, file, effort string
		args               []string
		want               []string
	}{
		{"file", bothReviewers, "", []string{"ask", "claude:s1", "codex"}, []string{"codex gpt-file xhigh"}},
		{"-m", bothReviewers, "", []string{"ask", "-m", "gpt-flag", "claude:s1", "codex"}, []string{"codex gpt-flag xhigh"}},
		{"PARLE_EFFORT", bothReviewers, "high", []string{"ask", "claude:s1", "codex"}, []string{"codex gpt-file high"}},
		{"compare file", bothReviewers, "", []string{"compare", "claude:s1"}, []string{"claude claude-file low", "codex gpt-file xhigh"}},
		{"-o", bothReviewers, "", []string{"compare", "-o", "own", "claude:s1"}, []string{"claude own low", "codex gpt-file xhigh"}},
		{"-t", bothReviewers, "", []string{"compare", "-t", "other", "claude:s1"}, []string{"claude claude-file low", "codex other xhigh"}},
		{"compare PARLE_EFFORT", bothReviewers, "high", []string{"compare", "claude:s1"}, []string{"claude claude-file high", "codex gpt-file high"}},
		{"model only", `{"codex": {"model": "gpt-file"}}`, "", []string{"compare", "claude:s1"}, []string{builtin("claude"), "codex gpt-file high"}},
		{"effort only", `{"codex": {"effort": "low"}}`, "", []string{"compare", "claude:s1"},
			[]string{builtin("claude"), "codex " + consult.DefaultModels["codex"] + " low"}},
		{"no file", "", "", []string{"compare", "claude:s1"}, []string{builtin("claude"), builtin("codex")}},
	} {
		t.Run(c.name, func(t *testing.T) {
			e := newCmdEnv(t)
			useEnv(t, e)
			t.Setenv("PARLE_EFFORT", c.effort)
			if c.file != "" {
				writeConfig(t, os.Getenv("XDG_CONFIG_HOME"), c.file)
			}
			out := filepath.Join(e.out, "answer.md")
			if c.args[0] == "compare" {
				out = filepath.Join(e.tmp, "parle.cmp")
			}
			if _, errOut, code := runParle(t, false, append(slices.Clone(c.args), e.request, out)...); code != 0 {
				t.Fatalf("%q = %d, %q", c.args, code, errOut)
			}
			if got := requested(t, e); !slices.Equal(got, c.want) {
				t.Errorf("requested %q, want %q", got, c.want)
			}
		})
	}
}

//gavel:serial sets PATH and other environment variables through useEnv
func TestConfigFileFaultStopsOnlyAskAndCompare(t *testing.T) {
	for name, c := range map[string]struct{ body, fault string }{
		"unknown key":         {`{"codex": {"speed": "fast"}}`, "codex.speed"},
		"overridden effort":   {`{"codex": {"effort": "extreme"}}`, "codex.effort"},
		"overridden model":    {`{"codex": {"model": "-c"}}`, "codex.model"},
		"unused reviewer":     {`{"claude": {"effort": "extreme"}}`, "claude.effort"},
		"broken JSON":         {`{"codex": `, "EOF"},
		"unreadable (folder)": {"", "not a regular file"},
	} {
		t.Run(name, func(t *testing.T) {
			e := newCmdEnv(t)
			useEnv(t, e)
			t.Setenv("PARLE_EFFORT", "high")
			path := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "parle", "config.json")
			if c.body != "" {
				writeConfig(t, os.Getenv("XDG_CONFIG_HOME"), c.body)
			} else if err := os.MkdirAll(path, 0o700); err != nil {
				t.Fatal(err)
			}
			ask := []string{"ask", "-m", "gpt-flag", "claude:s1", "codex", e.request, filepath.Join(e.out, "answer.md")}
			compare := []string{"compare", "-o", "own", "-t", "other", "claude:s1", e.request, filepath.Join(e.tmp, "parle.cmp")}
			for _, args := range [][]string{ask, compare} {
				if _, errOut, code := runParle(t, false, args...); code != 1 || !strings.Contains(errOut, path) || !strings.Contains(errOut, c.fault) {
					t.Errorf("%s = %d, %q; want 1, the path and %q", args[0], code, errOut, c.fault)
				}
			}
			// parle makes the state folder before it probes or starts a reviewer.
			if exists(filepath.Join(e.log, "order")) || exists(e.state) {
				t.Error("parle went on to a reviewer despite the bad file")
			}
			if err := os.RemoveAll(path); err != nil {
				t.Fatal(err)
			}
			writeConfig(t, os.Getenv("XDG_CONFIG_HOME"), bothReviewers)
			if _, errOut, code := runParle(t, false, ask...); code != 0 {
				t.Errorf("ask after the fix = %d, %q", code, errOut)
			}
		})
	}
}

//gavel:serial sets PATH and other environment variables through useEnv
func TestCleanupIgnoresABrokenConfigFile(t *testing.T) {
	results := map[bool][]string{}
	for _, broken := range []bool{false, true} {
		e := newCmdEnv(t)
		useEnv(t, e)
		if _, errOut, code := runParle(t, false, "ask", "claude:s1", "codex", e.request, filepath.Join(e.out, "answer.md")); code != 0 {
			t.Fatalf("ask = %d, %q", code, errOut)
		}
		// An answer that parle could not publish waits beside the caller's folder.
		if err := os.WriteFile(filepath.Join(e.state, "claude-s1.answer"), []byte("saved bytes\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if broken {
			writeConfig(t, os.Getenv("XDG_CONFIG_HOME"), `{"codex": `)
		}
		for _, args := range [][]string{{"answer", "claude:s1"}, {"sweep"}, {"end", "claude:s1"}} {
			out, errOut, code := runParle(t, false, args...)
			result := strings.ReplaceAll(fmt.Sprint(args[0], code, out, errOut), e.root, "ROOT")
			results[broken] = append(results[broken], regexp.MustCompile(`\d+m \d+\.\d+s`).ReplaceAllString(result, "TIME"))
		}
	}
	if !strings.Contains(results[true][0], "saved bytes") || !slices.Equal(results[false], results[true]) {
		t.Errorf("with a broken file %q, without a file %q", results[true], results[false])
	}
}

//gavel:serial sets the working folder, PATH and other environment variables
func TestConfigFileIsFoundOutsideTheWorkingFolder(t *testing.T) {
	const trap = `{"codex": {"model": "gpt-trap"}}`
	for _, c := range []struct{ value, home, want string }{
		{"", "", "gpt-file xhigh"}, {"conf", "", "gpt-file xhigh"}, {"", ".", consult.DefaultModels["codex"] + " high"},
	} {
		e := newCmdEnv(t)
		useEnv(t, e)
		work := t.TempDir()
		t.Chdir(work)
		t.Setenv("XDG_CONFIG_HOME", c.value)
		if c.home != "" {
			t.Setenv("HOME", c.home)
		}
		writeConfig(t, filepath.Join(work, "conf"), trap)
		writeConfig(t, filepath.Join(work, ".config"), trap)
		writeConfig(t, filepath.Join(e.root, ".config"), bothReviewers)
		if _, errOut, code := runParle(t, false, "ask", "claude:s1", "codex", e.request, filepath.Join(e.out, "answer.md")); code != 0 {
			t.Fatalf("ask = %d, %q", code, errOut)
		}
		if got := requested(t, e); !slices.Equal(got, []string{"codex " + c.want}) {
			t.Errorf("XDG_CONFIG_HOME=%q HOME=%q requested %q, want %s", c.value, c.home, got, c.want)
		}
	}
}

//gavel:serial sets PATH and other environment variables through useEnv
func TestResumedAskReadsTheConfigFileAgain(t *testing.T) {
	e := newCmdEnv(t)
	useEnv(t, e)
	for i, body := range []string{bothReviewers, `{"codex": {"model": "gpt-new", "effort": "low"}}`} {
		writeConfig(t, os.Getenv("XDG_CONFIG_HOME"), body)
		answer := filepath.Join(e.out, fmt.Sprintf("answer-%d.md", i))
		if _, errOut, code := runParle(t, false, "ask", "claude:s1", "codex", e.request, answer); code != 0 {
			t.Fatalf("ask %d = %d, %q", i, code, errOut)
		}
	}
	if got := requested(t, e); !slices.Equal(got, []string{"codex gpt-file xhigh", "codex gpt-file low"}) {
		t.Errorf("requested %q, want the stored model and the new effort", got)
	}
}

func TestHelpAndReadmeDescribeTheConfigFile(t *testing.T) {
	t.Parallel()
	help, _, _ := runParle(t, false, "help")
	settings := docSection(t, "README.md", "## Settings")
	for name, text := range map[string]string{"help": help, "README.md Settings": settings} {
		if !strings.Contains(text, "$XDG_CONFIG_HOME/parle/config.json") || !strings.Contains(text, "~/.config/parle/config.json") {
			t.Errorf("%s does not name the config file", name)
		}
	}
	_, rest, _ := strings.Cut(settings, "```json\n")
	example, _, _ := strings.Cut(rest, "```")
	got, err := consult.LoadReviewers(writeConfig(t, t.TempDir(), example))
	want := map[string]consult.ReviewerSettings{}
	for reviewer, model := range consult.DefaultModels {
		want[reviewer] = consult.ReviewerSettings{Model: model, Effort: consult.DefaultEffort}
	}
	if err != nil || !maps.Equal(got, want) {
		t.Errorf("README.md example = %v, %v; want the built-in defaults %v", got, err, want)
	}
}

func TestHelpAndGuideDescribeNamedFiles(t *testing.T) {
	t.Parallel()
	help, _, code := runParle(t, false, "help")
	if code != 0 {
		t.Fatalf("help = %d", code)
	}
	flat := strings.Join(strings.Fields(help), " ")
	for _, want := range []string{
		"ask [-c AGENT] [-d [--full] [-b REV]] [-p PLAN] [-m MODEL] [-f PATH]...", "compare [-c AGENT] [-o MODEL] [-t MODEL] [-f PATH]...",
		"-f, --file PATH For ask or compare, share a copy in the reviewer's scratch folder.",
		"Repeat for each file. Limit each file to 10 MiB.",
		"Reviewer effort for Claude or Codex",
		"Each review starts in a fresh scratch folder with copies of files named by -f or -p. " +
			"With ask -d, parle adds the diff as review/changes.diff. " +
			"The reviewer reads only these files and writes nothing. A Codex reviewer can also " +
			"read system files and the folders holding the codex binary.",
	} {
		if !strings.Contains(flat, want) {
			t.Errorf("help lacks %q", want)
		}
	}
	if strings.Contains(help, "reads the current directory") || strings.Contains(help, "empty scratch folder") {
		t.Error("help keeps the old scratch-folder note")
	}
	guide, _, _ := runParle(t, false, "guide")
	flat = strings.Join(strings.Fields(guide), " ")
	if !strings.Contains(flat, "Use -f PATH for each file the reviewer needs. The reviewer cannot read your other files. "+
		"A Codex reviewer can also read system files and the folders that hold the codex binary.") {
		t.Errorf("guide lacks the -f instruction:\n%s", guide)
	}
	if strings.Contains(guide, "Name each file by its path instead of pasting it.") {
		t.Error("guide keeps the old file instruction")
	}
}

// startAsk runs parle ask in dir with the given environment and waits until
// the fake codex has started; it returns the command and its stderr.
func startAsk(t *testing.T, e cmdEnv, env []string, stdin string, args ...string) (*exec.Cmd, *strings.Builder) {
	t.Helper()
	cmd := exec.Command(os.Args[0], append([]string{"ask"}, args...)...)
	cmd.Dir = e.root
	cmd.Env = append(append([]string{}, e.env...), append(env, "PARLE_RUN_MAIN=1")...)
	cmd.Stdin = strings.NewReader(stdin)
	errOut := &strings.Builder{}
	cmd.Stderr = errOut
	_ = os.Remove(filepath.Join(e.log, "started"))
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(10 * time.Second)
	for !exists(filepath.Join(e.log, "started")) {
		if time.Now().After(deadline) {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
			t.Fatalf("the reviewer never started: %s", errOut)
		}
		time.Sleep(20 * time.Millisecond)
	}
	return cmd, errOut
}

//gavel:serial signals child processes
func TestAskSignalStopsAndRemovesTheCapture(t *testing.T) {
	for _, form := range []string{"stdin", "file"} {
		t.Run(form, func(t *testing.T) {
			e := newCmdEnv(t)
			if err := os.WriteFile(filepath.Join(e.root, "a.md"), []byte("a"), 0o644); err != nil {
				t.Fatal(err)
			}
			args := []string{"-f", "a.md", "claude:c1", "codex"}
			if form == "file" {
				args = append(args, e.request, filepath.Join(e.out, "answer.md"))
			}
			cmd, errOut := startAsk(t, e, []string{"FAKE_HANG=1"}, "Review this.\n", args...)
			if during := readFile(filepath.Join(e.log, "tmp-during")); !strings.Contains(during, "parle-capture-") {
				t.Fatalf("no capture folder during the call: %q", during)
			}
			start := time.Now()
			if err := cmd.Process.Signal(syscall.SIGINT); err != nil {
				t.Fatal(err)
			}
			err := cmd.Wait()
			if exitErr, ok := errors.AsType[*exec.ExitError](err); !ok || exitErr.ExitCode() == 0 {
				t.Errorf("parle exited with %v, want a non-zero status; stderr %q", err, errOut)
			}
			if waited := time.Since(start); waited > 10*time.Second {
				t.Errorf("parle took %s to stop", waited)
			}
			left, _ := filepath.Glob(filepath.Join(e.tmp, "parle-capture-*"))
			if len(left) != 0 {
				t.Errorf("capture folders left: %q", left)
			}
		})
	}
}

//gavel:serial sets PATH and other environment variables through useEnv and signals child processes
func TestSweepRemovesTheCaptureOfAKilledAsk(t *testing.T) {
	e := newCmdEnv(t)
	if err := os.WriteFile(filepath.Join(e.root, "a.md"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd, errOut := startAsk(t, e, []string{"FAKE_HANG=1"}, "Review this.\n", "-f", "a.md", "claude:c1", "codex")
	// The reviewer outlives the killed ask, and holds no lock of its own.
	reviewer, err := strconv.Atoi(readFile(filepath.Join(e.log, "pid")))
	if err != nil {
		t.Fatalf("no reviewer process id: %v", err)
	}
	t.Cleanup(func() { _ = syscall.Kill(reviewer, syscall.SIGKILL) })
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	left, _ := filepath.Glob(filepath.Join(e.tmp, "parle-capture-*"))
	if len(left) != 1 || !exists(filepath.Join(left[0], "files", "a.md")) {
		t.Fatalf("the killed ask left %q, want one capture folder with its copy; stderr %q", left, errOut)
	}
	if err := syscall.Kill(reviewer, 0); err != nil {
		t.Fatalf("the reviewer ended with the ask: %v", err)
	}
	then := unix.NsecToTimeval(time.Now().Add(-2 * time.Hour).UnixNano())
	err = filepath.WalkDir(left[0], func(p string, _ fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		return unix.Lutimes(p, []unix.Timeval{then, then})
	})
	if err != nil {
		t.Fatal(err)
	}
	useEnv(t, e)
	var out, sweepErr strings.Builder
	code := run([]string{"sweep", "1"}, strings.NewReader(""), &out, &sweepErr, false, e.tmp)
	if code != 0 || exists(left[0]) || !strings.Contains(out.String(), "parle: removed "+left[0]+"\n") {
		t.Errorf("sweep 1 = %d, folder left = %v, stdout %q, stderr %q", code, exists(left[0]), out.String(), sweepErr.String())
	}
}

//gavel:serial sets PATH and other environment variables through useEnv and signals child processes
func TestInterruptedFirstAskKeepsTheDefaultReviewersSession(t *testing.T) {
	e := newCmdEnv(t)
	cmd, errOut := startAsk(t, e, []string{"FAKE_HANG=1"}, "Review this.\n", "claude:c1")
	if err := cmd.Process.Signal(syscall.SIGINT); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err == nil {
		t.Fatalf("interrupted ask succeeded; stderr %q", errOut)
	}
	if got := readFile(filepath.Join(e.log, "order")); got != "codex" {
		t.Errorf("reviewers run = %q, want no fallback", got)
	}
	if exists(filepath.Join(e.log, "archived")) {
		t.Errorf("archived %q, want nothing", readFile(filepath.Join(e.log, "archived")))
	}
	if got := readFile(filepath.Join(e.state, "claude-c1", "id")); got != "thread-7" {
		t.Errorf("kept session id = %q, want thread-7", got)
	}
	useEnv(t, e)
	out, errText, code := runParleIn(t, strings.NewReader("Review again.\n"), "ask", "claude:c1")
	if code != 0 || out != "codex answer" {
		t.Fatalf("next ask = %d, %q, %q", code, out, errText)
	}
	calls := strings.Split(readFile(filepath.Join(e.log, "codex-args")), "\n")
	if last := calls[len(calls)-1]; !strings.Contains(last, "exec resume") || !strings.Contains(last, "thread-7") {
		t.Errorf("next ask ran %q, want a resume of thread-7", last)
	}
}

//gavel:serial sets PATH and other environment variables through useEnv
func TestEndKeepOptionsPreserveRegisteredOutput(t *testing.T) {
	help, _, _ := runParle(t, false, "help")
	guide, _, _ := runParle(t, false, "guide")
	for _, row := range []string{
		"end [-c AGENT] [-k] [CALLER] Retire CALLER's reviewer session and clear its exchange in parle state. " +
			"Remove registered folders, including those from failed asks. " +
			"Also remove CALLER's saved compare answers, even with -k.",
		"sweep [HOURS] Retire sessions whose caller ended or that sat idle for HOURS (default 24). " +
			"Update parle state and remove their registered folders. " +
			"Also remove old parle.* folders and leftover parle-capture-* and parle-diff-* folders from killed calls " +
			"directly under a temp folder. The age threshold for this cleanup is HOURS, with a minimum of one hour. " +
			"The same threshold applies to saved compare answers of every caller.",
		"-k, --keep For end, keep the exchange's registered folders.",
	} {
		if !strings.Contains(strings.Join(strings.Fields(help), " "), row) {
			t.Errorf("help lacks the row %s", row)
		}
	}
	want := "Then run parle end. Read every answer first or use -k to keep the folders. " +
		"By default, parle end removes registered parle.* folders, even for failed asks."
	if !strings.Contains(strings.Join(strings.Fields(guide), " "), want) {
		t.Fatal("missing cleanup guidance")
	}
	for _, flag := range []string{"-k", "--keep"} {
		t.Run(flag, func(t *testing.T) {
			e := newCmdEnv(t)
			useEnv(t, e)
			if _, msg, code := runParle(t, false, "ask", "claude:s", "codex", e.request, filepath.Join(e.out, "answer")); code != 0 {
				t.Fatal(msg)
			}
			out, msg, code := runParle(t, false, "end", flag, "claude:s")
			if code != 0 || !strings.Contains(out, "kept "+e.out) || !exists(filepath.Join(e.out, "answer")) || exists(filepath.Join(e.state, "claude-s")) {
				t.Fatal(out, msg)
			}
		})
	}
	if _, _, code := runParle(t, false, "end", "--unknown"); code != 2 {
		t.Fatal("accepted unknown option")
	}
}

// docSection returns one "## " section of a Markdown file in the repository.
func docSection(t *testing.T, file, heading string) string {
	t.Helper()
	_, rest, found := strings.Cut(readFile(filepath.Join("..", "..", file)), "\n"+heading+"\n")
	if !found {
		t.Fatalf("%s has no %q section", file, heading)
	}
	section, _, _ := strings.Cut(rest, "\n## ")
	return section
}

// docSubsection returns one "### " subsection of a "## " section.
func docSubsection(t *testing.T, file, heading, sub string) string {
	t.Helper()
	_, rest, found := strings.Cut(docSection(t, file, heading), "\n"+sub+"\n")
	if !found {
		t.Fatalf("%s %s has no %q subsection", file, heading, sub)
	}
	section, _, _ := strings.Cut(rest, "\n### ")
	return section
}

// between returns the text of s from start up to end, and fails the test
// when either marker is missing.
func between(t *testing.T, name, s, start, end string) string {
	t.Helper()
	_, rest, found := strings.Cut(s, start)
	if !found {
		t.Fatalf("%s has no %q", name, start)
	}
	part, _, found := strings.Cut(rest, end)
	if !found {
		t.Fatalf("%s has no %q after %q", name, end, start)
	}
	return part
}

func TestReadmeCoversTheBasics(t *testing.T) {
	t.Parallel()
	var headings []string
	fenced := false
	for line := range strings.SplitSeq(readFile(filepath.Join("..", "..", "README.md")), "\n") {
		if strings.HasPrefix(line, "```") {
			fenced = !fenced
		} else if !fenced && strings.HasPrefix(line, "#") {
			headings = append(headings, line)
		}
	}
	want := []string{"# parle", "## Why", "## Install", "## Quick Start", "## Commands", "## Ask Options", "## Settings",
		"## Safety", "## Limits And Risks", "## Codex Rules", "## Claude Code Rules", "## More"}
	if !slices.Equal(headings, want) {
		t.Errorf("README.md headings = %q, want %q", headings, want)
	}
	page := helpPage()
	commands := docSection(t, "README.md", "## Commands")
	for _, row := range page.Commands {
		name, _, _ := strings.Cut(row.Form, " ")
		if !strings.Contains(commands, "\n| `parle "+name+"` |") {
			t.Errorf("README.md Commands has no row for %q", name)
		}
	}
	if n := strings.Count(commands, "\n| `parle "); n != len(page.Commands) {
		t.Errorf("README.md Commands has %d rows, want %d", n, len(page.Commands))
	}
	options := docSection(t, "README.md", "## Ask Options")
	askOptions := 0
	for _, row := range page.Options {
		if strings.HasPrefix(row.Meaning, "For ask") {
			askOptions++
			if !strings.Contains(options, "\n| `"+row.Form+"` |") {
				t.Errorf("README.md Ask Options has no row for %q", row.Form)
			}
		}
	}
	if n := strings.Count(options, "\n| `-"); n != askOptions {
		t.Errorf("README.md Ask Options has %d rows, want %d", n, askOptions)
	}
	settings := docSection(t, "README.md", "## Settings")
	// defaultCell returns the Default cell of the settings row whose first cell is name.
	defaultCell := func(name string) string {
		_, line, found := strings.Cut(settings, "\n| "+name+" | ")
		if !found {
			t.Errorf("README.md Settings has no row for %s", name)
			return ""
		}
		cell, _, _ := strings.Cut(line, " | ")
		return cell
	}
	for _, row := range page.Extra.Rows {
		_, def, ok := strings.Cut(row.Meaning, "Default ")
		if !ok {
			t.Errorf("help gives no default for %s", row.Form)
			continue
		}
		def, _, _ = strings.Cut(def, "\n")
		def = strings.TrimSuffix(def, ".")
		var parts []string
		for part := range strings.SplitSeq(def, ", then ") {
			parts = append(parts, "`"+part+"`")
		}
		want := strings.Join(parts, ", else ")
		if ms, err := strconv.Atoi(def); err == nil && strings.HasSuffix(row.Form, "_MS") {
			want += fmt.Sprintf(" (%d minutes)", ms/60000)
		}
		if cell := defaultCell("`" + row.Form + "`"); cell != want {
			t.Errorf("README.md Settings default for %s = %q, want %q", row.Form, cell, want)
		}
	}
	var models []string
	for _, reviewer := range []string{"claude", "codex"} {
		models = append(models, "`"+consult.DefaultModels[reviewer]+"` for "+strings.ToUpper(reviewer[:1])+reviewer[1:])
	}
	if want, cell := strings.Join(models, ", "), defaultCell("`-m`"); cell != want {
		t.Errorf("README.md Settings default for -m = %q, want %q", cell, want)
	}
	// arch.md ends with the Behavior part, in this order.
	if arch := readFile(filepath.Join("..", "..", "arch.md")); strings.LastIndex(arch, "\n## ") != strings.Index(arch, "\n## Behavior\n") {
		t.Error("arch.md does not end with its Behavior section")
	}
	var subs []string
	for line := range strings.SplitSeq(docSection(t, "arch.md", "## Behavior"), "\n") {
		if strings.HasPrefix(line, "#") {
			subs = append(subs, line)
		}
	}
	wantSubs := []string{"### Help", "### Masking", "### Files", "### Diffs", "### Memory Report", "### Answers And Folders",
		"### Callers And Reviewers", "### Exchanges", "### Compare", "### Cleanup", "### Reviewer Limits", "### Records"}
	if !slices.Equal(subs, wantSubs) {
		t.Errorf("arch.md Behavior subsections = %q, want %q", subs, wantSubs)
	}
}

//gavel:serial sets PARLE_STATE
func TestGuideAndDocsNameTheReviewRules(t *testing.T) {
	t.Setenv("PARLE_STATE", t.TempDir())
	guide, errOut, code := runParle(t, false, "guide")
	if code != 0 || errOut != "" {
		t.Fatalf("guide = %d, %q", code, errOut)
	}
	if !strings.Contains(guide, "It ends with fixed rules\n  your request cannot relax.") {
		t.Error("the guide does not name the review rules")
	}
	// oneLine undoes a section's line wrapping, so a sentence can be found whole.
	oneLine := func(section string) string { return strings.Join(strings.Fields(section), " ") }
	controls := oneLine(docSubsection(t, "arch.md", "## Behavior", "### Reviewer Limits"))
	flow := oneLine(docSection(t, "arch.md", "## Data And Control Flow"))
	notes := oneLine(docSection(t, "arch.md", "## Architecture Notes"))
	for name, text := range map[string]string{"guide": oneLine(guide), "architecture": flow} {
		high := "High covers lost data, an exposed secret, or a broken promise of a shared plan in a setup it covers."
		if name == "guide" {
			high = "High covers lost data, an exposed secret or a broken promise of a shared plan in a setup it covers."
		}
		for _, rule := range []string{high,
			"which choices the original request did not name", "whether each test can fail and which behaviors the original request did not name"} {
			if !strings.Contains(text, rule) {
				t.Errorf("%s lacks %q", name, rule)
			}
		}
	}
	for _, part := range []string{"The fixed review rules also tell the reviewer to back each finding with the file, the line, and the effect",
		`to say "no issues" plainly, with what it tried, when no finding holds up.`} {
		if !strings.Contains(controls, part) {
			t.Errorf("arch.md Behavior Reviewer Limits lacks %q", part)
		}
	}
	for _, part := range []string{"The header ends with fixed review rules that parle owns: no option and no caller text turns them off",
		"a reviewer call for a request without the full header is refused before any CLI starts"} {
		if !strings.Contains(flow, part) {
			t.Errorf("arch.md Data And Control Flow lacks %q", part)
		}
	}
	// Architecture Notes names a framework on purpose in other sentences, so
	// only the sentence this change wrote is checked there.
	const owns = "parle owns the review rules, so every review asks for the same rigor."
	if !strings.Contains(notes, owns) {
		t.Error("arch.md Architecture Notes does not say that parle owns the review rules")
	}
	for name, text := range map[string]string{"arch.md Behavior Reviewer Limits": controls, "arch.md Data And Control Flow": flow, "arch.md note": owns} {
		if m := frameworkWordIn(text); m != "" {
			t.Errorf("%s says %q", name, m)
		}
	}
}

// newRepoEnv is newCmdEnv with a git repository as the current directory,
// which holds one changed file.
func newRepoEnv(t *testing.T) cmdEnv {
	t.Helper()
	e := newCmdEnv(t)
	useEnv(t, e)
	repo := filepath.Join(e.root, "repo")
	if err := os.Mkdir(repo, 0o755); err != nil {
		t.Fatal(err)
	}
	git := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
		cmd.Dir = repo
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Skipf("git %q: %v\n%s", args, err, out)
		}
	}
	git("init", "-q", "-b", "main")
	if err := os.WriteFile(filepath.Join(repo, "t.txt"), []byte("one\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	git("add", "-A")
	git("commit", "-q", "-m", "base")
	if err := os.WriteFile(filepath.Join(repo, "t.txt"), []byte("two\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(repo)
	return e
}

//gavel:serial sets PATH and other environment variables through useEnv and changes the working folder
func TestPlanOptionInBothRequestForms(t *testing.T) {
	for _, flag := range []string{"-p", "--plan"} {
		for _, form := range []string{"file", "stdin"} {
			t.Run(flag+"/"+form, func(t *testing.T) {
				e := newCmdEnv(t)
				useEnv(t, e)
				t.Chdir(e.root)
				token := "ghp_" + strings.Repeat("A", 36)
				plan := "plan.md"
				if form == "stdin" {
					plan = "-"
				}
				if err := os.WriteFile(plan, []byte(token), 0o600); err != nil {
					t.Fatal(err)
				}
				// Return the plan bytes from the reviewer's scratch folder.
				fake := strings.Replace(cmdFakeCodex, "printf 'codex answer' >", "cat files/"+plan+" >", 1)
				if err := os.WriteFile(filepath.Join(e.root, "bin", "codex"), []byte(fake), 0o755); err != nil {
					t.Fatal(err)
				}
				args := []string{"ask", flag, "missing", flag, plan, "claude:plan"}
				answer := filepath.Join(e.out, "answer")
				if form == "file" {
					args = append(args, e.request, answer)
				}
				out, stderr, code := runParleIn(t, strings.NewReader("Review this."), args...)
				if form == "file" {
					out = readFile(answer)
				}
				if code != 0 || out != "[REDACTED:github-token]" {
					t.Fatalf("code %d, answer %q, stderr %s", code, out, stderr)
				}
				request := readFile(filepath.Join(e.log, "request"))
				if !strings.Contains(request, "Review the plan in files/"+plan+".\nIs the scope right?") {
					t.Fatalf("reviewer did not receive the plan questions: %q", request)
				}
			})
		}
	}
}

//gavel:serial sets PATH and other environment variables through useEnv
func TestEmptyRequestsWithPlan(t *testing.T) {
	e := newCmdEnv(t)
	useEnv(t, e)
	if err := os.WriteFile(e.request, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for i, flags := range [][]string{nil, {"-p", e.request}} {
		args := append([]string{"ask"}, flags...)
		args = append(args, "claude:empty")
		before := readFile(filepath.Join(e.log, "order"))
		if _, _, code := runParleIn(t, strings.NewReader(""), args...); code != 2 || readFile(filepath.Join(e.log, "order")) != before {
			t.Fatalf("empty stdin with %v: code %d or reviewer started", flags, code)
		}
		args = append(args, e.request, filepath.Join(e.out, fmt.Sprintf("answer-%d", i)))
		if _, stderr, code := runParleIn(t, strings.NewReader(""), args...); code != 0 || readFile(filepath.Join(e.log, "order")) != strings.TrimSpace(before+"\ncodex") {
			t.Fatalf("empty file with %v: code %d, stderr %s", flags, code, stderr)
		}
	}
}

//gavel:serial sets PATH and other environment variables through newRepoEnv and changes the working folder
func TestGuideNamesTheStderrLinesOfAPartialDiff(t *testing.T) {
	newRepoEnv(t)
	t.Setenv("CLAUDE_CODE_SESSION_ID", "s1")
	const notAll, masked = "the reviewer is told that parle did not attach all of the work", "Changed only inside masked values"
	flatten := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	guide, _, _ := runParle(t, false, "guide")
	instruction := `After each ask -d, check stderr for "` + notAll + `" and for "` + masked + `". ` +
		"Either means the reviewer may have missed part of the change. Tell your user what stderr names: the files it missed, or why parle attached no diff."
	if !strings.Contains(flatten(guide), instruction) {
		t.Fatalf("the guide lacks %q", instruction)
	}
	// A committed file whose only change lies inside a masked value, and a
	// symlink that the diff leaves out, beside the change to t.txt.
	if err := os.WriteFile("cfg.txt", []byte("token = ghp_"+strings.Repeat("A", 36)+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"add", "cfg.txt"}, {"commit", "-q", "-m", "cfg"}} {
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %q: %v\n%s", args, err, out)
		}
	}
	if err := os.WriteFile("cfg.txt", []byte("token = ghp_"+strings.Repeat("B", 36)+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("t.txt", "link"); err != nil {
		t.Fatal(err)
	}
	_, errOut, code := runParleIn(t, strings.NewReader("Review this.\n"), "ask", "-d")
	if strings.Contains(errOut, "is older than") {
		t.Skip("the git on the test PATH is too old for ask -d")
	}
	for _, want := range []string{"parle: " + notAll + "\n", "parle: Left out: link (a symlink).\n", "parle: " + masked + ", with no line in the diff: cfg.txt.\n"} {
		if code != 0 || !strings.Contains(errOut, want) {
			t.Errorf("ask -d = %d, stderr lacks %q:\n%s", code, want, errOut)
		}
	}
}

//gavel:serial sets PATH and other environment variables through newRepoEnv
func TestAskDiffWorksInEveryFormOfAsk(t *testing.T) {
	e := newRepoEnv(t)
	t.Setenv("CLAUDE_CODE_SESSION_ID", "s1")
	const attached = "parle: attached review/changes.diff: the diff of 1 file in the working tree "
	out, errOut, code := runParleIn(t, strings.NewReader("Review this.\n"), "ask", "-d")
	if strings.Contains(errOut, "is older than") {
		t.Skip("the git on the test PATH is too old for ask -d")
	}
	if code != 0 || out != "codex answer" || !strings.Contains(errOut, attached) {
		t.Errorf("stdin form = %d, stdout %q, stderr %q", code, out, errOut)
	}
	// A later ask -d of the exchange sends only the edits since the last one,
	// and the tree has none. --full sends the whole diff again.
	const since = "parle: parle attached no diff: no checked file is new or differs from the copies that parle kept at this session's last ask -d"
	later := filepath.Join(e.out, "answer-later.md")
	if _, errOut, code := runParleIn(t, strings.NewReader(""), "ask", "-d", e.request, later); code != 0 || !strings.Contains(errOut, since) || strings.Contains(errOut, attached) {
		t.Errorf("a later ask -d = %d, stderr %q, want no diff since the last ask", code, errOut)
	}
	for i, args := range [][]string{
		{"ask", "-d", "--full", e.request},
		{"ask", "--full", "-d", "codex", e.request},
		{"ask", "--diff", "--full", "claude:s1", "codex", e.request},
	} {
		answer := filepath.Join(e.out, fmt.Sprintf("answer-%d.md", i))
		out, errOut, code := runParleIn(t, strings.NewReader(""), append(args, answer)...)
		if code != 0 || out != "" || readFile(answer) != "codex answer" || !strings.Contains(errOut, attached) ||
			!strings.Contains(errOut, "parle: answered by codex") {
			t.Errorf("%q = %d, stdout %q, answer %q, stderr %q", args, code, out, readFile(answer), errOut)
		}
	}
	if got := readFile(filepath.Join(e.log, "order")); got != "codex\ncodex\ncodex\ncodex\ncodex" {
		t.Errorf("reviewer calls = %q, want five of codex", got)
	}
	// --full names a form of the diff, so it needs -d, like a base.
	for _, args := range [][]string{{"ask", "--full", e.request, later}, {"ask", "-d", "--full=1", e.request, later}} {
		if _, errOut, code := runParleIn(t, strings.NewReader(""), args...); code != 2 || !strings.Contains(errOut, "--full") {
			t.Errorf("%q = %d, stderr %q, want a refusal that names --full", args, code, errOut)
		}
	}
	if got := readFile(filepath.Join(e.log, "order")); got != "codex\ncodex\ncodex\ncodex\ncodex" {
		t.Errorf("a refused --full started a reviewer: %q", got)
	}
	// A Codex caller that names its reviewer gets the diff the same way.
	t.Setenv("CLAUDE_CODE_SESSION_ID", "")
	t.Setenv("CODEX_THREAD_ID", "c1")
	answer := filepath.Join(e.out, "answer-claude.md")
	_, errOut, code = runParleIn(t, strings.NewReader(""), "ask", "-d", "codex:c1", "claude", e.request, answer)
	if code != 0 || readFile(answer) != "claude answer" || !strings.Contains(errOut, attached) || !strings.Contains(errOut, "parle: answered by claude") {
		t.Errorf("a Codex caller's ask -d = %d, answer %q, stderr %q", code, readFile(answer), errOut)
	}
}

//gavel:serial sets PATH and other environment variables through newRepoEnv
func TestAskBaseReachesDiffBuilder(t *testing.T) {
	for _, flag := range []string{"-b", "--base"} {
		t.Run(flag, func(t *testing.T) {
			newRepoEnv(t)
			base, err := exec.Command("git", "rev-parse", "HEAD").Output()
			if err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command("git", "-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-qam", "later")
			if msg, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("%v: %s", err, msg)
			}
			_, stderr, code := runParleIn(t, strings.NewReader("review"), "ask", "-d", flag, "HEAD~1", "claude:s1")
			if strings.Contains(stderr, "is older than") {
				t.Skip("the git on the test PATH is too old for ask -d")
			}
			if code != 0 || !strings.Contains(stderr, "attached review/changes.diff") ||
				!strings.Contains(stderr, "caller's chosen commit "+strings.TrimSpace(string(base))) {
				t.Fatalf("ask %s: exit %d, %s", flag, code, stderr)
			}
			// --full alone keeps that base. The tree is clean against the last
			// commit, so a diff against it would attach nothing.
			_, stderr, code = runParleIn(t, strings.NewReader("review"), "ask", "-d", "--full", "claude:s1")
			if code != 0 || !strings.Contains(stderr, "attached review/changes.diff") ||
				!strings.Contains(stderr, "against the base of this session's earlier ask -d, the commit "+strings.TrimSpace(string(base))+", ") {
				t.Fatalf("ask -d --full after %s: exit %d, %s", flag, code, stderr)
			}
		})
	}
}

//gavel:serial sets PATH and other environment variables through newRepoEnv
func TestAskDiffExitStatuses(t *testing.T) {
	e := newRepoEnv(t)
	t.Setenv("PARLE_ASKS", "1")
	_, first, code := runParleIn(t, strings.NewReader("Review this.\n"), "ask", "-d", "claude:s1")
	if strings.Contains(first, "is older than") {
		t.Skip("the git on the test PATH is too old for ask -d")
	}
	if code != 0 {
		t.Fatalf("the first ask -d = %d, %q", code, first)
	}
	if _, errOut, code := runParleIn(t, strings.NewReader("Review this.\n"), "ask", "-d", "claude:s1"); code != 3 || !strings.Contains(errOut, "1 of 1 asks used") {
		t.Errorf("ask -d past the ask count = %d, %q; want exit 3", code, errOut)
	}
	// A git call that fails is an error of the ask, with git's own words.
	if err := os.WriteFile(filepath.Join(".git", "index"), []byte("not an index"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, errOut, code := runParleIn(t, strings.NewReader("Review this.\n"), "ask", "-d", "claude:s2")
	if code != 1 || !strings.HasPrefix(errOut, "parle ask: git diff-index failed in ") || !strings.Contains(errOut, "fatal: ") {
		t.Errorf("ask -d with a broken index = %d, %q; want exit 1 with git's words", code, errOut)
	}
	if got := readFile(filepath.Join(e.log, "order")); got != "codex" {
		t.Errorf("reviewer calls = %q, want the first ask alone", got)
	}
}

//gavel:serial sets PATH and other environment variables through newRepoEnv
func TestAskDiffRefusalsStartNoReviewer(t *testing.T) {
	e := newRepoEnv(t)
	plainOut, plainErr, plainCode := runParleIn(t, strings.NewReader(" \n"), "ask", "claude:s1")
	out, errOut, code := runParleIn(t, strings.NewReader(" \n"), "ask", "-d", "claude:s1")
	if code != 2 || code != plainCode || errOut != plainErr || out != plainOut || !strings.Contains(errOut, "no request on stdin") {
		t.Errorf("ask -d with an empty stdin = %d, %q; a plain ask = %d, %q", code, errOut, plainCode, plainErr)
	}
	for _, args := range [][]string{
		{"compare", "-d", "claude:s1", e.request, filepath.Join(e.tmp, "parle.cmp")},
		{"compare", "--diff", "claude:s1", e.request, filepath.Join(e.tmp, "parle.cmp")},
		{"ask", "--diff=yes", "claude:s1", e.request, filepath.Join(e.out, "a.md")},
		{"ask", "-b", "HEAD"},
		{"ask", "-d", "-b"},
		{"ask", "-d", "--base="},
		{"ask", "-d", "-b", ""},
		{"ask", "-d", "--base=-q"},
		{"ask", "-d", "-b", "-q"},
		{"ask", "-d", "-b", "HEAD", "--base", "main"},
	} {
		_, errOut, code := runParleIn(t, strings.NewReader(""), args...)
		if code != 2 || !strings.HasPrefix(errOut, "parle: ") || !strings.Contains(errOut, "; use parle "+args[0]+" ") {
			t.Errorf("%q = %d, %q; want exit 2 with the usage line", args, code, errOut)
		}
	}
	if exists(filepath.Join(e.log, "order")) || exists(e.state) {
		t.Error("a refused command started a reviewer or wrote state")
	}
	opts, rest, err := parseOptions([]string{"-d", "-f", "a.md", "--diff", "r"}, map[string]string{"-d": "diff", "--diff": "diff", "-f": "file"}, "diff")
	if err != nil || len(opts["diff"]) != 2 || !slices.Equal(opts["file"], []string{"a.md"}) || !slices.Equal(rest, []string{"r"}) {
		t.Errorf("parseOptions with a flag = %v, %q, %v", opts, rest, err)
	}
}

func TestHelpGuideAndDocsDescribeAskDiff(t *testing.T) {
	t.Parallel()
	word := regexp.MustCompile(frameworkWord.String() + `|\bACs?[0-9]*\b`)
	flatten := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	check := func(name, text string, wants ...string) {
		t.Helper()
		flat := flatten(text)
		for _, want := range wants {
			if !strings.Contains(flat, want) {
				t.Errorf("%s lacks %q", name, want)
			}
		}
	}
	help, _, _ := runParle(t, false, "help")
	check("help", help,
		"-b, --base REV", "Each diff can read up to 100 MiB of source data.",
		"-p, --plan PLAN For ask, attach a plan under the -f rules and add plan review questions.",
		"ask [-c AGENT] [-d [--full] [-b REV]] [-p PLAN] [-m MODEL] [-f PATH]... [CALLER] [REVIEWER] [REQUEST ANSWER]",
		"-d, --diff For ask, attach the working tree diff against the last commit, including new files that git does not ignore. Requires git 2.45 or newer. An attached diff adds change review questions.",
		"parle ask -d /tmp/parle.a1b2/request.md /tmp/parle.a1b2/answer-6.md",
		"with copies of files named by -f or -p. With ask -d, parle adds the diff as review/changes.diff.")
	guide, _, _ := runParle(t, false, "guide")
	_, section, ok := strings.Cut(guide, "\nReviewing a change\n")
	// The report rules, label counts included, sit once in Handling the answer.
	check("plan guide", guide, "parle ask -p PLAN REQUEST ANSWER",
		"Give the final reviewer's name, model and effort, and the count for each label.",
		"List every unresolved finding.")
	section, _, ok2 := strings.Cut(section, "\nHandling the answer\n")
	if !ok || !ok2 {
		t.Fatalf("guide lacks the section on reviewing a change:\n%s", guide)
	}
	check("the guide's section", section,
		"Use -b REV or --base REV", "A diverged base can show reversed changes.",
		"A diff that reads over 100 MiB of source data, counting unchanged content and repeat reads, stops the ask before review or charge.",
		"If the base that -b names cannot be compared, the ask stops. Pass -b a revision that names one commit, "+
			"or ask without -d, -b and --full for a review with no diff.",
		"Use parle ask -d to review a change. parle compares the working tree with the last commit and attaches the diff.",
		"attaches the diff. You do not select changed files. Use -f for any other files the reviewer needs.",
		"The diff includes new files that git does not ignore.", "On fallback, a second provider can receive the diff.",
		"It excludes ignored files, submodules and entries listed as omitted on stderr.",
		"ask -d needs git 2.45 or newer. An ask -d that can attach none of the work stops and names why. "+
			"With -p and no -b, it runs with no diff and the header says why.",
		"If the last commit does not descend from the base of the exchange's earlier ask -d, as after a reset or rebase, "+
			"the ask stops and names its recovery.",
		"The first attached diff of an exchange adds questions about whether each test can fail and which behaviors the original request did not name. "+
			"parle adds them once, until an ask with a diff gets its answer.",
		"A renamed file shows as one pair with only its changed lines.")
	// Each text names --full, and the guide says which form each round uses.
	check("help", help, "--full For ask -d, send the full diff again in a later ask of an exchange. A base set with -b does the same.",
		"A later ask -d of an exchange attaches only the edits since the last one.")
	check("the guide's section", section,
		"The first ask -d of each exchange sends the full diff. That holds after parle end, and after the time window or the ask limit ended the last exchange.",
		"Each later ask -d sends only the edits since the last answered ask -d, in any file.",
		"Use ask -d --full when the reviewer must get the whole change again. It compares with the base of the exchange's earlier ask -d, "+
			"or with the last commit when parle cannot use that base. Use -b REV or --base REV to compare with the commit REV instead.",
		"If parle cannot use the copies it kept, the ask stops and names ask -d --full and ask -d -b REV.",
		"Use plain parle ask to clarify an answer, or for questions about neither a plan nor a change. "+
			"It attaches no diff, and the reviewer gets only the files that this ask names with -f or -p.")
	if strings.Contains(flatten(guide), "follow up on the same evidence") {
		t.Error("the guide still says that a plain ask follows up on the same evidence")
	}
	check("README Ask Options", docSection(t, "README.md", "## Ask Options"),
		"| `--full` | With `-d`, sends the full diff again. A later `ask -d` of an exchange sends only the edits since the last one. |")
	check("the guide", guide, "The reviewer cannot read your other files. A Codex reviewer can also read system files and the folders "+
		"that hold the codex binary.", "Use parle ask -d to review a change. parle compares the working tree with the last commit and attaches the diff.")
	check("README Quick Start", docSection(t, "README.md", "## Quick Start"),
		"parle ask -c codex -d /tmp/parle.a1b2/request.md /tmp/parle.a1b2/change.md",
		"parle ask -p plan.md /tmp/parle.a1b2/request.md /tmp/parle.a1b2/plan.md")
	check("README Ask Options", docSection(t, "README.md", "## Ask Options"),
		"| `-d, --diff` | Attaches the working tree's diff against the last commit and adds change review questions. |",
		"| `-b, --base REV` | With `-d`, compares with this commit instead. |")
	limits := docSection(t, "README.md", "## Limits And Risks")
	check("README Limits And Risks", limits,
		"The diff of `ask -d` covers the whole working tree, so each new file that git does not ignore can reach the reviewer, and a second provider on fallback",
		"With `-b`, a diverged base can show reversed changes, and removed historical lines can reach a reviewer, a fallback included.")
	diffs := docSubsection(t, "arch.md", "## Behavior", "### Diffs")
	check("arch.md Behavior Diffs", diffs, "100 MiB source read limit", "files that git is told to skip",
		"With the default base in a repository with no commit, every file is new.")
	rules := docSection(t, "README.md", "## Codex Rules")
	check("README Codex Rules", rules, "The `ask` rule also allows `parle ask -d`, which sends the reviewer each new file that git does not ignore.")
	check("arch.md Major Components", docSection(t, "arch.md", "## Major Components"), "the diff builder of `ask -d`")
	check("arch.md Core Files", docSection(t, "arch.md", "## Core Files"), "`internal/consult/review.go`: the diff builder of `ask -d`")
	flow := docSection(t, "arch.md", "## Data And Control Flow")
	check("arch.md Data And Control Flow", flow, "With `ask -d`, parle then builds the diff of the working tree itself",
		"The diff joins the captured files as `review/changes.diff`")
	flowPart := between(t, "arch.md Data And Control Flow", flow, "With `ask -d`, parle then builds", "Exchange records hash")
	for name, text := range map[string]string{"help": help, "the guide": guide, "README Limits And Risks": limits,
		"arch.md Behavior Diffs": diffs, "arch.md's -d part": flowPart} {
		if m := word.FindString(strings.ReplaceAll(text, reportLabel, "")); m != "" {
			t.Errorf("%s says %q", name, m)
		}
	}
}

//gavel:serial sets PATH and other environment variables through newRepoEnv
func TestAskDiffListsMemoryFilesOnStderr(t *testing.T) {
	e := newRepoEnv(t)
	t.Setenv("CLAUDE_CODE_PROJECT_DIR_NAME", "proj")
	dir := filepath.Join(e.root, "claude-config", "projects", "proj", "memory")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "MEMORY.md")
	if err := os.WriteFile(file, []byte("memory-bytes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	record := filepath.Join(e.state, "memory.json")
	out, errOut, code := runParleIn(t, strings.NewReader("Review this.\n"), "ask", "-d", "claude:s1")
	if strings.Contains(errOut, "is older than") {
		t.Skip("the git on the test PATH is too old for ask -d")
	}
	answered := strings.Index(errOut, "parle: answered by codex")
	count := strings.Index(errOut, "parle: 1 memory file is new or changed in ")
	name := strings.Index(errOut, "\nparle:   MEMORY.md\n")
	if code != 0 || out != "codex answer" || answered < 0 || count < answered || name < count ||
		!strings.Contains(errOut, "/claude-config/projects/proj/memory; name each one in your report to your user\n") {
		t.Errorf("ask -d = %d, stdout %q, stderr %q; want the memory lines after the reviewer's line", code, out, errOut)
	}
	if strings.Contains(out+errOut, "memory-bytes") {
		t.Errorf("a memory file's content was printed: %q %q", out, errOut)
	}
	if info, err := os.Stat(record); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("record = %v, %v; want a file of mode 0600", info, err)
	}
	saved := readFile(record)
	if err := os.WriteFile(file, []byte("memory-bytes, and more\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// A refused command line stops before parle looks at a memory file.
	_, errOut, code = runParleIn(t, strings.NewReader("Review this.\n"), "ask", "-d", "--bogus", "claude:s1")
	if code != 2 || strings.Contains(errOut, "memory") || readFile(record) != saved {
		t.Errorf("a refused command line = %d, %q; want exit 2, no memory line, and the record as it was", code, errOut)
	}
	// A reviewer that fails: the memory lines come before the error line.
	t.Setenv("FAKE_FAIL", "1")
	_, errOut, code = runParleIn(t, strings.NewReader("Review this.\n"), "ask", "-d", "claude:s1")
	name, failed := strings.Index(errOut, "\nparle:   MEMORY.md\n"), strings.Index(errOut, "\nparle ask: ")
	if code != 1 || name < 0 || failed < name || readFile(record) != saved {
		t.Errorf("a failed ask -d = %d, %q; want the memory lines before the error line, and the record as it was", code, errOut)
	}
}

func TestGuideHelpAndDocsCoverTheMemoryReport(t *testing.T) {
	t.Parallel()
	flatten := func(s string) string { return strings.Join(strings.Fields(s), " ") }
	check := func(name, text string, wants ...string) {
		t.Helper()
		flat := flatten(text)
		for _, want := range wants {
			if !strings.Contains(flat, want) {
				t.Errorf("%s lacks %q", name, want)
			}
		}
	}
	help, _, _ := runParle(t, false, "help")
	check("the help's note for -d", help,
		"List the caller's new or changed agent memory files on stderr. Write memory.json in the state folder.")
	guide, _, _ := runParle(t, false, "guide")
	_, section, _ := strings.Cut(guide, "\nReviewing a change\n")
	section, _, ok := strings.Cut(section, "\nHandling the answer\n")
	if !ok {
		t.Fatal("the guide's section on reviewing a change does not end at Handling the answer")
	}
	check("the guide's section on reviewing a change", section,
		"After the answered by line, ask -d lists your new or changed agent memory files on stderr.",
		"Name each file in your report to your user. The reviewer never gets that list.")
	part := docSubsection(t, "arch.md", "## Behavior", "### Memory Report")
	flow := docSection(t, "arch.md", "## Data And Control Flow")
	flowPart := between(t, "arch.md Data And Control Flow", flow, "With `ask -d`, parle also builds a memory report", "Exchange records hash")
	for name, text := range map[string]string{"arch.md": flowPart} {
		check(name+"'s memory part", text,
			// Where parle looks for each agent's memory.
			"`<config>/projects/<project>/memory`", "`$CLAUDE_CONFIG_DIR`, else `~/.claude`",
			"`memories` and `memories_v2` below `$CODEX_HOME`, else `~/.codex`",
			// What new or changed means, and what it can miss.
			"size", "modified time", "written again with no change", "misses an edit that keeps both",
			// The report goes to the caller only.
			"to the caller only",
			// Where the record lives.
			"`memory.json` in the state folder", "never replaces a `memory.json` that it cannot read as its own list",
			// A state folder at the working tree's top folder gets no report.
			"state folder at a working tree's top folder", "no memory report and keeps no list",
			// How parle names a Claude project.
			"no ASCII letter or digit as a hyphen", "outside git", "a valid `$CLAUDE_CODE_PROJECT_DIR_NAME` is `<project>`")
		if m := frameworkWordIn(text); m != "" {
			t.Errorf("%s's memory part says %q", name, m)
		}
	}
	check("arch.md Behavior Memory Report", part, "The first `ask -d` lists every file.",
		"makes no first list on a file system without hard links",
		"`memory.json` holds each file that parle found in each memory folder, not only the files of the last report: its folder, path, size, and modified time.",
		"It lists a file whose name is not valid UTF-8 on every ask",
		"`raw_memories.md`, `phase2_workspace_diff.md`, and `rollout_summaries`")
	if m := frameworkWordIn(part); m != "" {
		t.Errorf("arch.md Behavior Memory Report says %q", m)
	}
	check("arch.md's memory part", flowPart, "`<config>` and the Codex home may be symlinks; no folder below them may be.",
		"holds no entry for it with the same size and time", "puts a first list in place only when no file took that name",
		"to name in its report to its user")
	check("arch.md Major Components", docSection(t, "arch.md", "## Major Components"), "the memory report of `ask -d`")
	check("arch.md Core Files", docSection(t, "arch.md", "## Core Files"), "`internal/consult/memory.go`: the memory report of `ask -d`")
}
