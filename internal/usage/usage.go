// Package usage renders a utility's help page in the layout that
// govna/development-guidelines.md ## CLI Usage Formatting sets.
package usage

import (
	"fmt"
	"io"
	"os"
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

// Render writes the help page to w, with color only when color is true.
func Render(w io.Writer, p Page, color bool) error {
	paint := func(seq, s string) string {
		if !color {
			return s
		}
		return seq + s + reset
	}
	var b strings.Builder
	b.WriteString(paint(boldWhite, p.Name) + " v" + p.Version + "\n")
	b.WriteString(paint(gray, p.Description) + "\n")
	b.WriteString(paint(darkGray, p.URL) + "\n")

	heading := func(title string) {
		b.WriteString("\n" + paint(boldWhite, title) + "\n")
	}
	heading("Usage")
	for _, line := range p.Usage {
		b.WriteString("  " + line + "\n")
	}
	if len(p.Commands) > 0 {
		heading("Commands")
		writeRows(&b, p.Commands)
		writeParagraph(&b, p.CommandsNote)
	}
	heading("Options")
	options := append(append([]Row{}, p.Options...),
		Row{"-v, --version", "Print the version; changes no files"},
		Row{"-h, -?, --help", "Print this help; changes no files"},
	)
	writeRows(&b, options)
	if p.Extra != nil {
		heading(p.Extra.Title)
		writeRows(&b, p.Extra.Rows)
		writeParagraph(&b, p.Extra.Paragraph)
	}
	if len(p.Examples) > 0 {
		heading("Examples")
		for _, line := range p.Examples {
			b.WriteString("  " + line + "\n")
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// writeRows aligns each meaning two spaces past the longest form.
func writeRows(b *strings.Builder, rows []Row) {
	width := 0
	for _, r := range rows {
		width = max(width, len(r.Form))
	}
	for _, r := range rows {
		fmt.Fprintf(b, "  %-*s  %s\n", width, r.Form, r.Meaning)
	}
}

func writeParagraph(b *strings.Builder, text string) {
	if text == "" {
		return
	}
	b.WriteString("\n")
	for line := range strings.SplitSeq(text, "\n") {
		b.WriteString("  " + line + "\n")
	}
}
