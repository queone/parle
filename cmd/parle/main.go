// Command parle sends one read-only review request from a coding agent to a
// separate reviewer agent and writes the reviewer's answer.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/queone/parle/internal/consult"
	"github.com/queone/parle/internal/usage"
)

const programVersion = "0.54.1"

const programName = "parle"

// limitStatus is the exit status of an ask refused by the exchange limit,
// which ends the exchange and is not a failure.
const limitStatus = 3

func helpPage() usage.Page {
	return usage.Page{
		Name:        programName,
		Version:     programVersion,
		Description: "Send one read-only review request from a coding agent to a separate reviewer agent",
		URL:         "github.com/queone/parle",
		Usage:       []string{"parle COMMAND [ARGUMENTS]"},
		Commands: []usage.Row{
			{Form: "ask [-c AGENT] [-d [--full] [-b REV]] [-p PLAN] [-m MODEL] [-f PATH]... [CALLER] [REVIEWER] [REQUEST ANSWER]", Meaning: "Send the request to CALLER's reviewer. Write the answer to ANSWER or stdout.\nUpdate parle state."},
			{Form: "compare [-c AGENT] [-o MODEL] [-t MODEL] [-f PATH]... [CALLER] REQUEST OUTDIR", Meaning: "Ask a fresh reviewer of CALLER's type, then one of the other type.\nWrite OUTDIR/own.md and OUTDIR/other.md and update parle state."},
			{Form: "end [-c AGENT] [-k] [CALLER]", Meaning: "Retire CALLER's reviewer session and clear its exchange in parle state.\nRemove registered folders, including those from failed asks.\nAlso remove CALLER's saved compare answers, even with -k."},
			{Form: "sweep [HOURS]", Meaning: "Retire sessions whose caller ended or that sat idle for HOURS (default 24).\nUpdate parle state and remove their registered folders.\nAlso remove old parle.* folders and leftover parle-capture-* and parle-diff-*\nfolders from killed calls directly under a temp folder. The age threshold for\nthis cleanup is HOURS, with a minimum of one hour.\nThe same threshold applies to saved compare answers of every caller."},
			{Form: "folder", Meaning: "Create a private request folder under /tmp and print its path."},
			{Form: "answer [-c AGENT] [CALLER]", Meaning: "Print CALLER's saved ask answer."},
			{Form: "guide", Meaning: "Print how to write a request and handle the answer. Change no files."},
			{Form: "help [COMMAND]", Meaning: "Print this help, or the help of COMMAND. Change no files."},
			{Form: "version", Meaning: "Print the version. Change no files."},
		},
		CommandsNote: `Run parle guide before the first ask.

CALLER is claude:<session-id> or codex:<session-id>. REVIEWER is claude or codex.
Without CALLER, parle tries claude:$CLAUDE_CODE_SESSION_ID, then codex:$CODEX_THREAD_ID.
If either variable is set, an explicit CALLER must match one of those sessions.

Without REQUEST and ANSWER, ask reads stdin and writes only the answer to stdout.
Use parle folder to create a private folder.
ANSWER must be a new file in a private parle.* folder under /tmp or $TMPDIR.
parle writes ANSWER only on success and never overwrites an existing file.
For compare, use a new or empty parle.* folder there as OUTDIR.
MODEL cannot start with a dash.

The optional file $XDG_CONFIG_HOME/parle/config.json, else ~/.config/parle/config.json,
sets the default model and effort of each reviewer type for ask and compare.

Without REVIEWER, parle keeps the current reviewer. If there is none, it tries
the other agent type.
If that agent is missing or its first ask fails, parle falls back to CALLER's type.

An exchange allows PARLE_ASKS asks within PARLE_WINDOW_MS milliseconds of the first ask.
end clears the exchange. An ask refused at the limit exits 3. The exchange is over.
This is not a failure.
compare never falls back. It retires both sessions and can take twice PARLE_LIMIT_MS
plus cleanup time.

Each review starts in a fresh scratch folder with copies of files named by -f or -p.
With ask -d, parle adds the diff as review/changes.diff.
The reviewer reads only these files and writes nothing. A Codex reviewer can also
read system files and the folders holding the codex binary.`,
		Options: []usage.Row{
			{Form: "-c, --caller AGENT", Meaning: "For ask, compare, answer or end, select the inherited\nclaude or codex session."},
			{Form: "-p, --plan PLAN", Meaning: "For ask, attach a plan under the -f rules and add plan review questions."},
			{Form: "-b, --base REV", Meaning: "For ask -d, compare directly with this commit instead of the last commit.\nEach diff can read up to 100 MiB of source data."},
			{Form: "-d, --diff", Meaning: "For ask, attach the working tree diff against the last commit, including\nnew files that git does not ignore. Requires git 2.45 or newer.\nAn attached diff adds change review questions.\nList the caller's new or changed agent memory files on stderr.\nWrite memory.json in the state folder.\nA later ask -d of an exchange attaches only the edits since the last one.\nKeep masked copies of the reviewed files in the state folder."},
			{Form: "--full", Meaning: "For ask -d, send the full diff again in a later ask of an exchange.\nA base set with -b does the same."},
			{Form: "-k, --keep", Meaning: "For end, keep the exchange's registered folders."},
			{Form: "-m, --model MODEL", Meaning: "For ask, set the reviewer's model. Requires REVIEWER.\nDefault claude-opus-5-5 for claude, gpt-6.2-astra for codex.\nThe config file can name another default.\nA resumed session keeps its original model."},
			{Form: "-o, --own-model MODEL", Meaning: "For compare, set the model for the reviewer of CALLER's type."},
			{Form: "-t, --other-model MODEL", Meaning: "For compare, set the model for the other reviewer."},
			{Form: "-f, --file PATH", Meaning: "For ask or compare, share a copy in the reviewer's scratch folder.\nRepeat for each file. Limit each file to 10 MiB."},
		},
		Extra: &usage.Section{
			Title: "Environment",
			Rows: []usage.Row{
				{Form: "PARLE_STATE", Meaning: "State folder. Default $XDG_STATE_HOME/parle, then ~/.local/state/parle."},
				{Form: "PARLE_LIMIT_MS", Meaning: "Milliseconds per reviewer call. Default 600000."},
				{Form: "PARLE_EFFORT", Meaning: "Reviewer effort for Claude or Codex. Default high.\nChoose low, medium, high, xhigh or max. Overrides the config file."},
				{Form: "PARLE_ASKS", Meaning: "Asks per exchange. Default 5."},
				{Form: "PARLE_WINDOW_MS", Meaning: "Milliseconds from the first ask to the exchange deadline. Default 1800000."},
			},
		},
		Examples: []string{
			"parle ask /tmp/parle.a1b2/request.md /tmp/parle.a1b2/answer-1.md",
			"parle ask -c claude /tmp/parle.a1b2/request.md /tmp/parle.a1b2/answer-2.md",
			"parle ask --caller codex /tmp/parle.a1b2/request.md /tmp/parle.a1b2/answer-3.md",
			"parle ask -m sonnet claude /tmp/parle.a1b2/request.md /tmp/parle.a1b2/answer-4.md",
			"parle ask -f plan.md -f internal/app.go /tmp/parle.a1b2/request.md /tmp/parle.a1b2/answer-5.md",
			"parle ask -d /tmp/parle.a1b2/request.md /tmp/parle.a1b2/answer-6.md",
			"parle answer",
			"parle compare -o opus -t gpt-5.5 /tmp/parle.a1b2/request.md /tmp/parle.a1b2/parle.compare-1",
			"parle end",
		},
	}
}

// guideText is what parle guide prints.
const guideText = `Running parle
  Run parle folder once per exchange. Write the request in that folder first.
  Run parle ask REQUEST ANSWER with a new ANSWER name in that folder for each ask.
  Read ANSWER only after parle exits 0. Run parle end when finished.
  Codex callers and callers with command prefix rules use this file form.

  Run each command on its own with literal arguments. Command rules cannot match
  pipes, redirects, heredocs, variable or command substitution, or inline
  environment assignments. The stdin form is also supported.

  Without CALLER, parle checks $CLAUDE_CODE_SESSION_ID first, then $CODEX_THREAD_ID.
  If both are set and the first is not yours, use -c codex or -c claude.

Writing a request
  Send only open questions and the context needed to answer them.

  Use -f PATH for each file the reviewer needs. The reviewer cannot read your other files.
  A Codex reviewer can also read system files and the folders that hold the codex binary.
  Each -f file can be up to 10 MiB. For a larger file, share an excerpt.

  parle masks recognized AWS keys and secrets, GitHub tokens, Anthropic and OpenAI keys,
  PEM private keys, Slack tokens, Google API keys and Stripe live keys.

  Write the request in this order. First your user's own words, without
  personal details. Then each relevant settled decision and resolved finding,
  marked as settled. Then the open question and its evidence, with the path of
  each shared file. Last, your own claims, each labeled as yours.
  Leave out your user's personal details. Say how you want the answer formatted.

  The request header names your session, lists shared files and their copies,
  and tells the reviewer the review is read-only. It ends with fixed rules
  your request cannot relax. The reviewer must assume the work has defects,
  judge the copies before your account, support each finding and say what went unchecked.

  Reviewers label each finding High, Medium or Low. High covers lost data,
  an exposed secret or a broken promise of a shared plan in a setup it covers.
  With an attached diff, reviewers also mark as pre-existing each finding that
  the change did not introduce or expose.

Reviewing a plan
  Use parle ask -p PLAN REQUEST ANSWER to attach the plan and add plan review questions.
  The reviewer checks which choices the original request did not name.
  parle adds these questions once in an exchange, until an ask -p gets its answer.
  The same file rules apply to -p and -f. Add other files with -f and a diff with -d.

Reviewing a change
  Use parle ask -d to review a change. parle compares the working tree with the
  last commit and attaches the diff. You do not select changed files. Use -f for
  any other files the reviewer needs. The diff includes new files that git does
  not ignore. It excludes ignored files, submodules and entries listed as omitted
  on stderr. A renamed file shows as one pair with only its changed lines.
  On fallback, a second provider can receive the diff. The header describes the
  diff and any omissions.
  The first attached diff of an exchange adds questions about whether each test
  can fail and which behaviors the original request did not name. parle adds
  them once, until an ask with a diff gets its answer.

  After each ask -d, check stderr for "the reviewer is told that parle did not
  attach all of the work" and for "Changed only inside masked values". Either
  means the reviewer may have missed part of the change. Tell your user what
  stderr names: the files it missed, or why parle attached no diff.

  The first ask -d of each exchange sends the full diff. That holds after parle end,
  and after the time window or the ask limit ended the last exchange.
  Each later ask -d sends only the edits since the last answered ask -d, in any file.
  The header names that base. Use it to send revisions.
  Use ask -d --full when the reviewer must get the whole change again. It compares
  with the base of the exchange's earlier ask -d, or with the last commit when
  parle cannot use that base. Use -b REV or --base REV to compare with the commit
  REV instead. A diverged base can show reversed changes. Deleted historical lines
  can reach the reviewer, including on fallback.

  If parle cannot use the copies it kept, the ask stops and names ask -d --full
  and ask -d -b REV.
  If the base that -b names cannot be compared, the ask stops. Pass -b a revision
  that names one commit, or ask without -d, -b and --full for a review with no diff.
  A diff that reads over 100 MiB of source data, counting unchanged content and
  repeat reads, stops the ask before review or charge. Use plain ask with selected
  -f files instead.
  If git fails, the diff exceeds 10 MiB or building it takes too long, the ask stops
  without a review.
  ask -d needs git 2.45 or newer. An ask -d that can attach none of the work
  stops and names why. With -p and no -b, it runs with no diff and the header
  says why.
  If the last commit does not descend from the base of the exchange's earlier
  ask -d, as after a reset or rebase, the ask stops and names its recovery.

  After the answered by line, ask -d lists your new or changed agent memory files on stderr.
  Name each file in your report to your user. The reviewer never gets that list.

  Use plain parle ask to clarify an answer, or for questions about neither a plan
  nor a change. It attaches no diff, and the reviewer gets only the files that
  this ask names with -f or -p.

Handling the answer
  The answer goes to stdout or ANSWER. parle writes its own messages to stderr.
  After each answer, stderr names the reviewer and shows the call duration,
  time since the first ask, and calls and time left.

  Address every point. Apply it, explain why you disagree or ask your user to decide.
  Ask again only to send revisions or clarify a finding.
  Run at most two review rounds on a plan and three on a change.
  Each later round requires a High finding, and on a change a High that the
  change introduced, exposed or left unfixed.
  Report a pre-existing finding to your user as a follow-up. It starts no round.
  If another round would repeat a finding without new evidence, stop and report
  the risk and its trigger. Within the round limit, use plain ask for one
  unresolved question, or ask -d for a specific fix.

  Give your user one report: the outcome, then one line on the final review, with
  no period, then one line per finding. For example,
    The plan is ready.
    Consultation · codex gpt-6.2-astra high · 1 High, 2 Medium, 0 Low · elapsed 9m 43s
  Give the final reviewer's name, model and effort, and the count for each label.
  Elapsed is the time since the first ask on the last answered by line, including
  your work between asks. If your workflow counts earlier exchanges in this review,
  add each one's elapsed. Round once at the end: 10.400s and 20.400s make 0m 31s.
  Effort is always the requested setting, and so is a Codex model.
  Say "unknown model" when no model is available. Use "no findings" in place of the
  counts only for a complete review with no findings of any kind.
  Count unlabeled findings separately, as ", 2 unlabeled" after Low, and only when
  there are any. Never guess a label.
  Say what was wrong and what changed. List every unresolved finding. Explain any
  disagreement or open item on its line. Identify failed or incomplete reviews.
  If the last round still finds a High, stop and ask in that report whether to continue.

  Then run parle end. Read every answer first or use -k to keep the folders.
  By default, parle end removes registered parle.* folders, even for failed asks.
  parle end prints the total time and each saved ask time, summing two or more,
  for your user.
  Exit status 3 is not a failure: the exchange reached its limit and is over.
  After exit status 3, report to your user, then run parle end.
  Clearing exchange state does not authorize another exchange.
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, usage.ColorEnabled(os.Stdout)))
}

// run executes one parle command and returns its exit status.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer, color bool, tempRoots ...string) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "parle: missing command; run parle --help for usage")
		return 2
	}
	// Help comes before every setting and all state, so it works whatever
	// they hold and changes nothing.
	page := helpPage()
	_, known := page.Command(args[0])
	switch {
	case helpOption(args[0]), args[0] == "help" && (len(args) == 1 || len(args) == 2 && (args[1] == "help" || helpOption(args[1]))):
		if err := usage.Render(stdout, page, color); err != nil {
			return 1
		}
		return 0
	case args[0] == "help":
		if len(args) > 2 {
			fmt.Fprintln(stderr, "parle: "+synopsis("help"))
			return 2
		}
		return commandHelp(page, args[1], stdout, stderr, color)
	case known && len(args) > 1 && helpOption(args[1]):
		if len(args) > 2 {
			fmt.Fprintf(stderr, "parle: a help option takes no other argument; run parle %s %s\n", args[0], args[1])
			return 2
		}
		return commandHelp(page, args[0], stdout, stderr, color)
	}
	switch args[0] {
	case "-v", "--version", "version":
		fmt.Fprintln(stdout, usage.VersionLine(programName, programVersion))
		return 0
	case "guide":
		if len(args) != 1 {
			fmt.Fprintln(stderr, "parle: "+synopsis("guide"))
			return 2
		}
		fmt.Fprint(stdout, guideText)
		return 0
	case "folder":
		if len(args) != 1 {
			fmt.Fprintln(stderr, "parle: "+synopsis("folder"))
			return 2
		}
		dir, err := consult.NewFolder()
		if err == nil {
			_, err = fmt.Fprintln(stdout, dir)
		}
		return fail(stderr, "folder", err)
	case "ask", "compare", "end", "answer", "sweep":
	default:
		fmt.Fprintln(stderr, unknownCommand(args[0]))
		return 2
	}

	// Only ask and compare use the time settings and the config file. The others
	// neither read nor check them, so a saved answer and a cleanup stay in reach
	// whatever they hold.
	cfg, err := config(stdout, stderr, args[0] == "ask" || args[0] == "compare")
	if err != nil {
		fmt.Fprintf(stderr, "parle: %v\n", err)
		return 1
	}
	cfg.TempRoots = tempRoots
	switch args[0] {
	case "ask":
		return runAsk(cfg, args[1:], stdin, stdout, stderr)
	case "compare":
		use := synopsis("compare")
		opts, rest, err := parseOptions(args[1:], map[string]string{
			"-c": "caller", "--caller": "caller", "-o": "own", "--own-model": "own", "-t": "other", "--other-model": "other", "-f": "file", "--file": "file",
		})
		if err != nil {
			fmt.Fprintf(stderr, "parle: %v; %s\n", err, use)
			return 2
		}
		explicit := len(rest) == 3 || (len(rest) > 0 && consult.HasCallerPrefix(rest[0]))
		paths := rest
		if explicit {
			paths = rest[1:]
		}
		if len(paths) != 2 {
			fmt.Fprintln(stderr, "parle: "+use)
			return 2
		}
		caller, err := resolveCaller(rest, explicit, opts["caller"])
		if err != nil {
			return fail(stderr, "compare", err)
		}
		rest = paths
		ctx, stop := signalContext()
		defer stop()
		cmp, err := consult.Compare(ctx, cfg, caller, last(opts["own"]), last(opts["other"]), rest[0], rest[1], opts["file"]...)
		if cmp.ID != "" {
			fmt.Fprintf(stdout, "comparison %s\nown: %s\nother: %s\n", cmp.ID, cmp.OwnPath, cmp.OtherPath)
		}
		return fail(stderr, "compare", err)
	case "end", "answer":
		op := args[0]
		use := synopsis(op)
		forms := map[string]string{"-c": "caller", "--caller": "caller"}
		if op == "end" {
			forms["-k"], forms["--keep"] = "keep", "keep"
		}
		opts, rest, err := parseOptions(args[1:], forms, "keep")
		if err != nil {
			fmt.Fprintf(stderr, "parle: %v; %s\n", err, use)
			return 2
		}
		if len(rest) > 1 {
			fmt.Fprintln(stderr, "parle: "+use)
			return 2
		}
		caller, err := resolveCaller(rest, len(rest) == 1, opts["caller"])
		if err != nil {
			return fail(stderr, op, err)
		}
		if op == "answer" {
			return fail(stderr, op, consult.Answer(cfg, caller, stdout))
		}
		return fail(stderr, op, consult.End(cfg, caller, len(opts["keep"]) > 0))
	default:
		hours := 24
		if len(args) > 2 {
			fmt.Fprintln(stderr, "parle: "+synopsis("sweep"))
			return 2
		}
		if len(args) == 2 {
			n, err := strconv.Atoi(args[1])
			if err != nil || n < 0 {
				fmt.Fprintf(stderr, "parle: hours %q is not a whole number; %s\n", args[1], synopsis("sweep"))
				return 2
			}
			hours = n
		}
		return fail(stderr, "sweep", consult.Sweep(cfg, hours))
	}
}

// commandHelpEnd is the last line of each command's help. It keeps the one
// instruction of the full help's notes that costs a caller a run to miss.
const commandHelpEnd = "Run parle guide before the first ask, and parle --help for the notes and settings."

// helpOption reports whether arg asks for help.
func helpOption(arg string) bool {
	return arg == "-h" || arg == "-?" || arg == "--help"
}

func unknownCommand(name string) string {
	return fmt.Sprintf("parle: unknown command %q; run parle --help for usage", name)
}

// synopsis is the usage line that ends a command's usage errors. It comes
// from the command's row of the full help, so the two cannot differ.
func synopsis(command string) string {
	row, _ := helpPage().Command(command)
	return "use parle " + row.Form
}

// commandHelp prints the help of the one command called name.
func commandHelp(page usage.Page, name string, stdout, stderr io.Writer, color bool) int {
	command, ok := page.Command(name)
	if !ok {
		fmt.Fprintln(stderr, unknownCommand(name))
		return 2
	}
	if err := usage.RenderCommand(stdout, page, command, commandHelpEnd, color); err != nil {
		return 1
	}
	return 0
}

// runAsk parses ask's arguments: after an optional CALLER come none,
// REVIEWER, REQUEST ANSWER, or REVIEWER REQUEST ANSWER. Without REQUEST and
// ANSWER the request comes on stdin and the answer goes to stdout.
func runAsk(cfg consult.Config, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	use := synopsis("ask")
	opts, rest, err := parseOptions(args, map[string]string{
		"-c": "caller", "--caller": "caller", "-p": "plan", "--plan": "plan", "-m": "model", "--model": "model", "-f": "file", "--file": "file", "-d": "diff", "-b": "base", "--base": "base", "--diff": "diff", "--full": "full",
	}, "diff", "full")
	if err != nil {
		fmt.Fprintf(stderr, "parle: %v; %s\n", err, use)
		return 2
	}
	cfg.Diff = len(opts["diff"]) > 0
	cfg.Full = len(opts["full"]) > 0
	cfg.Base = last(opts["base"])
	if len(opts["base"]) > 1 {
		fmt.Fprintln(stderr, "parle: repeated base option; "+use)
		return 2
	}
	if err := cfg.CheckBase(); err != nil {
		fmt.Fprintf(stderr, "parle: %v; %s\n", err, use)
		return 2
	}
	if len(rest) > 4 {
		fmt.Fprintln(stderr, "parle: "+use)
		return 2
	}
	explicit := len(rest) == 4 || (len(rest) > 0 && consult.HasCallerPrefix(rest[0]))
	callerArgs := rest
	if explicit {
		rest = rest[1:]
	}
	reviewer, files := "", []string(nil)
	switch len(rest) {
	case 1:
		reviewer = rest[0]
	case 2:
		files = rest
	case 3:
		reviewer, files = rest[0], rest[1:]
	}
	if (len(rest) == 1 || len(rest) == 3) && reviewer == "" {
		fmt.Fprintln(stderr, "parle: REVIEWER is empty; name claude or codex, or leave it out")
		return 2
	}
	caller, err := resolveCaller(callerArgs, explicit, opts["caller"])
	if err != nil {
		return fail(stderr, "ask", err)
	}
	model, shared := last(opts["model"]), opts["file"]
	cfg.Plan = last(opts["plan"])
	if files != nil {
		ctx, stop := signalContext()
		defer stop()
		return askResult(stderr, consult.Ask(ctx, cfg, caller, reviewer, model, files[0], files[1], shared...))
	}
	if reviewer != "" && !consult.ValidReviewer(reviewer) {
		fmt.Fprintf(stderr, "parle: REVIEWER %q is not claude or codex; %s\n", reviewer, use)
		return 2
	}
	request, ok := readStdin(stdin)
	if !ok {
		fmt.Fprintln(stderr, "parle: no request on stdin; pass REQUEST ANSWER")
		return 2
	}
	// The signal context starts after stdin is read, so a signal still stops
	// a parle that waits on a pipe that never closes.
	ctx, stop := signalContext()
	defer stop()
	return askResult(stderr, consult.AskStream(ctx, cfg, caller, reviewer, model, request, stdout, shared...))
}

// signalContext is cancelled by an interrupt or termination signal, so parle
// stops the reviewer and still cleans up.
func signalContext() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
}

// readStdin reads a piped request. A terminal or a whitespace-only request
// is no request.
func readStdin(stdin io.Reader) ([]byte, bool) {
	if f, ok := stdin.(*os.File); ok {
		if info, err := f.Stat(); err == nil && info.Mode()&os.ModeCharDevice != 0 {
			return nil, false
		}
	}
	data, err := io.ReadAll(stdin)
	if err != nil || len(strings.TrimSpace(string(data))) == 0 {
		return nil, false
	}
	return data, true
}

// resolveCaller takes CALLER from args[0] when explicit, refusing one that is
// not a session the environment names, else from the agent's session variable.
func resolveCaller(args []string, explicit bool, selected []string) (consult.Caller, error) {
	if len(selected) != 0 {
		if explicit || len(selected) != 1 {
			return consult.Caller{}, errors.New("choose one caller with -c or CALLER")
		}
		return consult.SelectCaller(selected[0], os.Getenv)
	}
	if explicit {
		c, err := consult.ParseCaller(args[0])
		if err != nil {
			return consult.Caller{}, err
		}
		return c, consult.CheckCaller(c, os.Getenv)
	}
	return consult.CallerFromEnv(os.Getenv)
}

// askResult reports an ask's outcome: an exchange limit exits limitStatus.
func askResult(stderr io.Writer, err error) int {
	if le, ok := errors.AsType[*consult.LimitError](err); ok {
		fmt.Fprintf(stderr, "parle ask: %s\n", le.Error())
		return limitStatus
	}
	return fail(stderr, "ask", err)
}

// parseOptions takes the options before a command's positional arguments.
// forms maps each accepted spelling to its key; every option takes a value,
// given as the next argument or after "=", except a key listed in flags,
// which takes none. Each key keeps its values in order; a single-valued
// option uses its last one, through last.
func parseOptions(args []string, forms map[string]string, flags ...string) (map[string][]string, []string, error) {
	opts := map[string][]string{}
	for len(args) > 0 && strings.HasPrefix(args[0], "-") {
		if args[0] == "--" {
			return opts, args[1:], nil
		}
		name, value, inline := strings.Cut(args[0], "=")
		key, ok := forms[name]
		if !ok {
			return nil, nil, fmt.Errorf("unknown option %s", name)
		}
		if slices.Contains(flags, key) {
			if inline {
				return nil, nil, fmt.Errorf("option %s takes no value", name)
			}
			opts[key], args = append(opts[key], "set"), args[1:]
			continue
		}
		if inline {
			args = args[1:]
		} else {
			if len(args) < 2 {
				return nil, nil, fmt.Errorf("option %s needs a value", name)
			}
			value, args = args[1], args[2:]
		}
		if value == "" {
			return nil, nil, fmt.Errorf("option %s needs a non-empty value", name)
		}
		opts[key] = append(opts[key], value)
	}
	return opts, args, nil
}

// last is the last value of a single-valued option, or "" when it is absent.
func last(values []string) string {
	if len(values) == 0 {
		return ""
	}
	return values[len(values)-1]
}

func fail(stderr io.Writer, op string, err error) int {
	if err == nil {
		return 0
	}
	fmt.Fprintf(stderr, "parle %s: %v\n", op, err)
	return 1
}

// config reads what a command needs from its environment. reviews says that the
// command asks a reviewer, so it uses the time settings and the config file;
// without it the defaults stand unread.
func config(stdout, stderr io.Writer, reviews bool) (consult.Config, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return consult.Config{}, fmt.Errorf("find the home folder: %w; configure a home folder before starting the agent", err)
	}
	var limit, window time.Duration
	var reviewers map[string]consult.ReviewerSettings
	if reviews {
		if limit, err = consult.LimitFrom(os.Getenv); err != nil {
			return consult.Config{}, err
		}
	}
	effort, err := consult.EffortFrom(os.Getenv)
	if err != nil {
		return consult.Config{}, err
	}
	asks, err := consult.AsksFrom(os.Getenv)
	if err != nil {
		return consult.Config{}, err
	}
	// The settings in the environment are checked before the config file.
	if reviews {
		if window, err = consult.WindowFrom(os.Getenv); err != nil {
			return consult.Config{}, err
		}
		if reviewers, err = consult.LoadReviewers(consult.ConfigPath(os.Getenv, home)); err != nil {
			return consult.Config{}, err
		}
	}
	dir, err := os.Getwd()
	if err != nil {
		return consult.Config{}, fmt.Errorf("read the current directory: %w", err)
	}
	return consult.Config{
		StateRoot: consult.StateRoot(os.Getenv, home),
		Limit:     limit,
		Effort:    effort,
		Reviewers: reviewers,
		Asks:      asks,
		Window:    window,
		Dir:       dir,
		Stdout:    stdout,
		Stderr:    stderr,
		Now:       time.Now,
		OwnerPID:  consult.OwnerPID,
		Alive:     consult.Alive,
		StartTime: consult.StartTime,
	}, nil
}
