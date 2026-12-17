// Package usage renders a utility's help page in the layout that
// gavel/development-guidelines.md ## CLI Usage Formatting sets.
package usage

import (
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

// Color sequences: bold white for the name and headings, gray for the
// description, and dark gray for the URL.
const (
	boldWhite = "\033[1;38;5;231m"
	gray      = "\033[38;5;245m"
	darkGray  = "\033[38;5;242m"
	reset     = "\033[0m"
)

// Row is one form and its meaning in a section body.
type Row struct {
	Form    string
	Meaning string
}

// Section is one optional utility-specific section, placed after Options.
type Section struct {
	Title     string
	Rows      []Row
	Paragraph string
}

// Page holds everything a help page shows. Render appends the version and
// help rows to Options.
type Page struct {
	Name        string
	Version     string
	Description string
	URL         string
	Usage       []string
	Commands    []Row
	// CommandsNote is the indented paragraph that ends the Commands section.
	CommandsNote string
	Options      []Row
	Extra        *Section
	Examples     []string
}

// VersionLine returns the exact --version output line, without its newline.
func VersionLine(name, version string) string {
	return name + " v" + version
}

// ColorEnabled reports whether f is a color terminal: NO_COLOR is unset,
// TERM is not dumb, and f is a character device.
func ColorEnabled(f *os.File) bool {
	if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		return false
	}
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

// helpRow is the help option's row, the last of Options on every page.
var helpRow = Row{"-h, -?, --help", "Print this help. Change no files."}

// text builds one page, with color only when color is true.
type text struct {
	strings.Builder
	color bool
}

func (t *text) paint(seq, s string) string {
	if !t.color {
		return s
	}
	return seq + s + reset
}

// header writes the three lines that open every page.
func (t *text) header(p Page) {
	t.WriteString(t.paint(boldWhite, p.Name) + " v" + p.Version + "\n")
	t.WriteString(t.paint(gray, p.Description) + "\n")
	t.WriteString(t.paint(darkGray, p.URL) + "\n")
}

func (t *text) heading(title string) {
	t.WriteString("\n" + t.paint(boldWhite, title) + "\n")
}

func (t *text) examples(lines []string) {
	if len(lines) == 0 {
		return
	}
	t.heading("Examples")
	for _, line := range lines {
		t.WriteString("  " + line + "\n")
	}
}

// Render writes the help page to w, with color only when color is true.
func Render(w io.Writer, p Page, color bool) error {
	b := &text{color: color}
	b.header(p)
	b.heading("Usage")
	for _, line := range p.Usage {
		b.WriteString("  " + line + "\n")
	}
	if len(p.Commands) > 0 {
		b.heading("Commands")
		for i, command := range p.Commands {
			if i > 0 {
				b.WriteByte('\n')
			}
			fmt.Fprintf(b, "  %s\n", command.Form)
			writeIndented(&b.Builder, command.Meaning, "    ")
		}
		writeParagraph(&b.Builder, p.CommandsNote)
	}
	b.heading("Options")
	options := append(append([]Row{}, p.Options...),
		Row{"-v, --version", "Print the version. Change no files."},
		helpRow,
	)
	writeRows(&b.Builder, options)
	if p.Extra != nil {
		b.heading(p.Extra.Title)
		writeRows(&b.Builder, p.Extra.Rows)
		writeParagraph(&b.Builder, p.Extra.Paragraph)
	}
	b.examples(p.Examples)
	_, err := io.WriteString(w, b.String())
	return err
}

// Command returns the row of the command called name, which is the first
// word of the row's form.
func (p Page) Command(name string) (Row, bool) {
	for _, row := range p.Commands {
		if first, _, _ := strings.Cut(row.Form, " "); first == name {
			return row, true
		}
	}
	return Row{}, false
}

// optionNames lists each option spelling in a synopsis or an option row's
// form, such as -c and --caller in "-c, --caller AGENT".
func optionNames(form string) []string {
	var names []string
	for _, word := range strings.FieldsFunc(form, func(r rune) bool { return strings.ContainsRune(" [],.", r) }) {
		if strings.HasPrefix(word, "-") {
			names = append(names, word)
		}
	}
	return names
}

// RenderCommand writes the help of one command of p: the page header, the
// command's row, each option row that its synopsis names, and each example
// that runs the command, then end as the last line. Every line but end comes
// from p, so the full help and this page cannot differ in their words.
func RenderCommand(w io.Writer, p Page, command Row, end string, color bool) error {
	b := &text{color: color}
	b.header(p)
	b.heading("Usage")
	fmt.Fprintf(b, "  %s %s\n", p.Name, command.Form)
	writeIndented(&b.Builder, command.Meaning, "    ")

	named := optionNames(command.Form)
	var options []Row
	for _, row := range p.Options {
		if slices.ContainsFunc(optionNames(row.Form), func(name string) bool { return slices.Contains(named, name) }) {
			options = append(options, row)
		}
	}
	b.heading("Options")
	writeRows(&b.Builder, append(options, helpRow))

	name, _, _ := strings.Cut(command.Form, " ")
	run := p.Name + " " + name
	var examples []string
	for _, line := range p.Examples {
		if line == run || strings.HasPrefix(line, run+" ") {
			examples = append(examples, line)
		}
	}
	b.examples(examples)
	b.WriteString("\n" + end + "\n")
	_, err := io.WriteString(w, b.String())
	return err
}

// writeRows aligns each meaning two spaces past the longest form.
func writeRows(b *strings.Builder, rows []Row) {
	width := 0
	for _, r := range rows {
		width = max(width, len(r.Form))
	}
	indent := strings.Repeat(" ", width+4)
	for _, r := range rows {
		first, rest, more := strings.Cut(r.Meaning, "\n")
		if first == "" {
			fmt.Fprintf(b, "  %s\n", r.Form)
		} else {
			fmt.Fprintf(b, "  %-*s  %s\n", width, r.Form, first)
		}
		if more {
			writeIndented(b, rest, indent)
		}
	}
}

func writeParagraph(b *strings.Builder, text string) {
	if text == "" {
		return
	}
	b.WriteString("\n")
	writeIndented(b, text, "  ")
}

func writeIndented(b *strings.Builder, text, indent string) {
	for line := range strings.SplitSeq(text, "\n") {
		if line != "" {
			b.WriteString(indent)
			b.WriteString(line)
		}
		b.WriteByte('\n')
	}
}
