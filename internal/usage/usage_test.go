package usage

import (
	"os"
	"strings"
	"testing"
)

func samplePage() Page {
	return Page{
		Name:         "tool",
		Version:      "1.2.3",
		Description:  "Do one thing",
		URL:          "example.com/tool",
		Usage:        []string{"tool COMMAND"},
		Commands:     []Row{{"run FILE", "Run FILE\n\nMore detail."}, {"x", "Short"}},
		CommandsNote: "A note.\n\nMore.",
		Options:      []Row{{"-f FILE", "Read FILE.\n\nUse once."}, {"-q", "\nQuiet."}},
		Extra:        &Section{Title: "Environment", Rows: []Row{{"TOOL_HOME", "Home\nDefault."}}},
		Examples:     []string{"tool run a.txt"},
	}
}

func TestRenderPlainLayout(t *testing.T) {
	t.Parallel()
	var b strings.Builder
	if err := Render(&b, samplePage(), false); err != nil {
		t.Fatal(err)
	}
	want := `tool v1.2.3
Do one thing
example.com/tool

Usage
  tool COMMAND

Commands
  run FILE
    Run FILE

    More detail.

  x
    Short

  A note.

  More.

Options
  -f FILE         Read FILE.

                  Use once.
  -q
                  Quiet.
  -v, --version   Print the version. Change no files.
  -h, -?, --help  Print this help. Change no files.

Environment
  TOOL_HOME  Home
             Default.

Examples
  tool run a.txt
`
	if b.String() != want {
		t.Errorf("plain help:\n%s\nwant:\n%s", b.String(), want)
	}
}

func TestRenderColorsNameDescriptionURLAndHeadings(t *testing.T) {
	t.Parallel()
	var b strings.Builder
	if err := Render(&b, samplePage(), true); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"\033[1;38;5;231mtool\033[0m v1.2.3\n",
		"\033[38;5;245mDo one thing\033[0m\n",
		"\033[38;5;242mexample.com/tool\033[0m\n",
		"\n\033[1;38;5;231mOptions\033[0m\n",
	} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("colored help lacks %q", want)
		}
	}
}

//gavel:serial sets NO_COLOR and TERM
func TestColorEnabledNeedsATerminal(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "out")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "xterm-256color")
	if ColorEnabled(f) {
		t.Error("a regular file counts as a color terminal")
	}
	t.Setenv("NO_COLOR", "1")
	if ColorEnabled(os.Stdout) {
		t.Error("NO_COLOR did not turn color off")
	}
	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "dumb")
	if ColorEnabled(os.Stdout) {
		t.Error("TERM=dumb did not turn color off")
	}
	if got := VersionLine("tool", "1.2.3"); got != "tool v1.2.3" {
		t.Errorf("VersionLine = %q", got)
	}
}
