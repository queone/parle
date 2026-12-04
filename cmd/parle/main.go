// Command parle sends one read-only review request from a coding agent to a
// separate reviewer agent and writes the reviewer's answer.
package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"time"

	"github.com/queone/parle/internal/consult"
	"github.com/queone/parle/internal/usage"
)

const programVersion = "0.2.0"

const programName = "parle"

func helpPage() usage.Page {
	return usage.Page{
		Name:        programName,
		Version:     programVersion,
		Description: "Send one read-only review request from a coding agent to a separate reviewer agent",
		URL:         "github.com/queone/parle",
		Usage:       []string{"parle COMMAND [ARGUMENTS]"},
		Commands: []usage.Row{
			{Form: "ask CALLER [REVIEWER] REQUEST ANSWER", Meaning: "Send the REQUEST file to CALLER's reviewer and write its answer to ANSWER; writes ANSWER and parle state"},
			{Form: "end CALLER", Meaning: "Retire CALLER's reviewer session; writes parle state"},
			{Form: "sweep [HOURS]", Meaning: "Retire sessions whose caller ended, or unused for HOURS, 24 by default; writes parle state"},
			{Form: "help", Meaning: "Print this help; changes no files"},
			{Form: "version", Meaning: "Print the version; changes no files"},
		},
		CommandsNote: "CALLER is claude:<session-id> or codex:<session-id>. REVIEWER is claude or codex.\n" +
			"Without REVIEWER, parle keeps the caller's current reviewer, else asks the other agent type,\n" +
			"and falls back to the caller's own type when the other is missing or fails its first ask.\n" +
			"The reviewer starts in an empty scratch folder, reads the current directory, and writes nothing.",
		Extra: &usage.Section{
			Title: "Environment",
			Rows: []usage.Row{
				{Form: "PARLE_STATE", Meaning: "State folder; default $XDG_STATE_HOME/parle, else ~/.local/state/parle"},
				{Form: "PARLE_LIMIT", Meaning: "Seconds one reviewer call may run; default 300"},
			},
		},
		Examples: []string{
			"parle ask claude:$CLAUDE_SESSION_ID request.md answer.md",
			"parle ask claude:$CLAUDE_SESSION_ID claude request.md answer.md",
			"parle end claude:$CLAUDE_SESSION_ID",
		},
	}
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, usage.ColorEnabled(os.Stdout)))
}

// run executes one parle command and returns its exit status.
func run(args []string, stdout, stderr io.Writer, color bool) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "parle: missing command; run parle --help for usage")
		return 2
	}
	switch args[0] {
	case "-h", "-?", "--help", "help":
		if err := usage.Render(stdout, helpPage(), color); err != nil {
			return 1
		}
		return 0
	case "-v", "--version", "version":
		fmt.Fprintln(stdout, usage.VersionLine(programName, programVersion))
		return 0
	case "ask", "end", "sweep":
	default:
		fmt.Fprintf(stderr, "parle: unknown command %q; run parle --help for usage\n", args[0])
		return 2
	}

	cfg, err := config(stdout, stderr)
	if err != nil {
		fmt.Fprintf(stderr, "parle: %v\n", err)
		return 1
	}
	switch args[0] {
	case "ask":
		if len(args) != 4 && len(args) != 5 {
			fmt.Fprintln(stderr, "parle: use parle ask CALLER [REVIEWER] REQUEST ANSWER")
			return 2
		}
		caller, err := consult.ParseCaller(args[1])
		if err != nil {
			return fail(stderr, "ask", err)
		}
		reviewer, files := "", args[2:]
		if len(args) == 5 {
			reviewer, files = args[2], args[3:]
			if reviewer == "" {
				fmt.Fprintln(stderr, "parle: REVIEWER is empty; name claude or codex, or leave it out")
				return 2
			}
		}
		return fail(stderr, "ask", consult.Ask(cfg, caller, reviewer, files[0], files[1]))
	case "end":
		if len(args) != 2 {
			fmt.Fprintln(stderr, "parle: use parle end CALLER")
			return 2
		}
		caller, err := consult.ParseCaller(args[1])
		if err != nil {
			return fail(stderr, "end", err)
		}
		return fail(stderr, "end", consult.End(cfg, caller))
	default:
		hours := 24
		if len(args) > 2 {
			fmt.Fprintln(stderr, "parle: use parle sweep [HOURS]")
			return 2
		}
		if len(args) == 2 {
			n, err := strconv.Atoi(args[1])
			if err != nil || n < 0 {
				fmt.Fprintf(stderr, "parle: hours %q is not a whole number; use parle sweep [HOURS]\n", args[1])
				return 2
			}
			hours = n
		}
		return fail(stderr, "sweep", consult.Sweep(cfg, hours))
	}
}

func fail(stderr io.Writer, op string, err error) int {
	if err == nil {
		return 0
	}
	fmt.Fprintf(stderr, "parle %s: %v\n", op, err)
	return 1
}

func config(stdout, stderr io.Writer) (consult.Config, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return consult.Config{}, fmt.Errorf("find the home folder: %w; set PARLE_STATE", err)
	}
	limit, err := consult.LimitFrom(os.Getenv)
	if err != nil {
		return consult.Config{}, err
	}
	dir, err := os.Getwd()
	if err != nil {
		return consult.Config{}, fmt.Errorf("read the current directory: %w", err)
	}
	return consult.Config{
		StateRoot: consult.StateRoot(os.Getenv, home),
		Limit:     limit,
		Dir:       dir,
		Stdout:    stdout,
		Stderr:    stderr,
		Now:       time.Now,
		OwnerPID:  consult.OwnerPID,
		Alive:     consult.Alive,
		StartTime: consult.StartTime,
	}, nil
}
