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

const programVersion = "0.25.1"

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
			{Form: "ask [-c AGENT] [-d [-b REV]] [-p PLAN] [-m MODEL] [-f PATH]... [CALLER] [REVIEWER] [REQUEST ANSWER]", Meaning: "Send the request to CALLER's reviewer and return its answer; writes ANSWER or stdout, and parle state"},
			{Form: "compare [-c AGENT] [-o MODEL] [-t MODEL] [-f PATH]... [CALLER] REQUEST OUTDIR", Meaning: "Ask a fresh reviewer of CALLER's own type, then one of the other type; writes OUTDIR/own.md, OUTDIR/other.md, and parle state"},
			{Form: "end [-c AGENT] [-k] [CALLER]", Meaning: "Retire CALLER's reviewer session, clear its exchange, and remove the parle folders it registered, including for failed asks; writes parle state and removes those folders"},
			{Form: "sweep [HOURS]", Meaning: "Retire sessions whose caller ended, or unused for HOURS, 24 by default, with their parle folders, and remove parle.* folders, and the parle-capture-* and parle-diff-* folders that a killed call left, directly below a temp folder unused for HOURS, at least 1; writes parle state and removes those folders"},
			{Form: "folder", Meaning: "Create a private request folder under /tmp and print its path"},
			{Form: "answer [-c AGENT] [CALLER]", Meaning: "Print the caller's saved ask answer"},
			{Form: "guide", Meaning: "Print how to write a request and handle the answer; changes no files"},
			{Form: "help", Meaning: "Print this help; changes no files"},
			{Form: "version", Meaning: "Print the version; changes no files"},
		},
		CommandsNote: "Run parle guide before the first ask.\n" +
			"CALLER is claude:<session-id> or codex:<session-id>. REVIEWER is claude or codex.\n" +
			"Without CALLER, parle uses claude:$CLAUDE_CODE_SESSION_ID, else codex:$CODEX_THREAD_ID, in that order.\n" +
			"A CALLER given must be one of those sessions when either variable is set.\n" +
			"Without REQUEST and ANSWER, ask reads the request on stdin and writes only the answer to stdout.\n" +
			"Use parle folder to make a private folder. ANSWER must be a new file in a private parle.* folder below /tmp or $TMPDIR.\n" +
			"Parle writes ANSWER only after a successful ask and never overwrites an existing file.\n" +
			"compare's OUTDIR is an empty or new parle.* folder there. MODEL may not start with -.\n" +
			"Without REVIEWER, parle keeps the caller's current reviewer, else asks the other agent type,\n" +
			"and falls back to the caller's own type when the other is missing or fails its first ask.\n" +
			"An exchange allows PARLE_ASKS asks until PARLE_WINDOW after its first ask; end clears it.\n" +
			"A refused ask exits 3: the exchange is over, which is not a failure.\n" +
			"compare never falls back, retires both sessions, and can take twice PARLE_LIMIT plus cleanup.\n" +
			"The reviewer starts in a freshly recreated scratch folder that holds only copies of the files named with -f or -p\n" +
			"and, with ask -d, the diff that parle builds, as review/changes.diff.\n" +
			"It reads only those, apart from system files and the folders holding the codex binary for a Codex reviewer,\n" +
			"and writes nothing.",
		Options: []usage.Row{
			{Form: "-c, --caller AGENT", Meaning: "ask, compare, answer, end: select the inherited claude or codex session"},
			{Form: "-p, --plan PLAN", Meaning: "ask: attach a plan under the same rules as -f and add plan review questions"},
			{Form: "-b, --base REV", Meaning: "ask -d: compare directly with this commit instead of the last commit; every diff has a 100 MiB source read limit"},
			{Form: "-d, --diff", Meaning: "ask: attach the diff of the working tree against the last commit, with each new file that git does not ignore; add change review questions when a diff is attached; needs git 2.45 or newer; also lists the caller's agent memory files that are new or changed, on stderr, and writes memory.json in the state folder"},
			{Form: "-k, --keep", Meaning: "end: keep the exchange's registered folders"},
			{Form: "-m, --model MODEL", Meaning: "ask: the reviewer's model; needs REVIEWER; a resumed session keeps its first model"},
			{Form: "-o, --own-model MODEL", Meaning: "compare: the model of the reviewer of CALLER's own agent type"},
			{Form: "-t, --other-model MODEL", Meaning: "compare: the model of the reviewer of the other agent type"},
			{Form: "-f, --file PATH", Meaning: "ask, compare: a file the reviewer may read, as a copy in its scratch folder, at most 10 MiB; repeat for each file"},
		},
		Extra: &usage.Section{
			Title: "Environment",
			Rows: []usage.Row{
				{Form: "PARLE_STATE", Meaning: "State folder; default $XDG_STATE_HOME/parle, else ~/.local/state/parle"},
				{Form: "PARLE_LIMIT", Meaning: "Seconds one reviewer call may run; default 600"},
				{Form: "PARLE_EFFORT", Meaning: "A Claude or Codex reviewer's effort: low, medium, high, xhigh, or max; default high"},
				{Form: "PARLE_ASKS", Meaning: "Asks one exchange allows; default 5"},
				{Form: "PARLE_WINDOW", Meaning: "Seconds from an exchange's first ask to its deadline; default 1800"},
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
const guideText = `Writing a request
  Send only the open questions and the context they need.
  Name each file the reviewer needs with -f PATH; it cannot read your other files, except that a Codex reviewer
  can read system files and the folders holding the codex binary.
  With ask -d, parle adds the diff of your change itself.
  Each -f file may be at most 10 MiB; share an excerpt of a larger file.
  parle masks recognized AWS keys and secrets, GitHub tokens, Anthropic and OpenAI keys, PEM private keys,
  Slack tokens, Google API keys, and Stripe live keys.
  List settled decisions and resolved findings as settled.
  Keep unrelated material and your user's personal details out.
  Ask for the answer format you need.
  parle adds a header that names your session, lists the shared files and their copies,
  and tells the reviewer the review is read-only.
  The header ends with fixed review rules, which nothing in your request can relax: assume the work has defects,
  judge the shared copies before your own account of the work, back each finding, and say what was not checked.
  Every reviewer labels each finding High, Medium, or Low. High covers lost data, an exposed secret,
  or a broken promise of a shared plan in a setup it covers.

Reviewing a plan
  Use parle ask -p PLAN REQUEST ANSWER to attach the plan and add plan review questions to your request.
  A plan review asks which choices the original request did not name.
  The plan follows the same file rules as -f. Use -f for other files and -d to include a diff.
  After a plan review, give the count for each label and one line per finding. Say what was wrong, what you did, and what still needs a decision.

Reviewing a change
  Use parle ask -d to review a change. Use plain parle ask for questions about neither a plan nor a change.
  With an attached diff, a change review asks whether each test can fail and which behaviors the original request did not name.
  These questions repeat with each attached diff. Use plain ask for a follow-up about the same evidence.
  parle builds the diff of the working tree against the last commit and attaches it, so you pick no changed file;
  -f adds any other file the reviewer needs.
  The diff holds each new file that git does not ignore, and can reach a second provider on a fallback.
  It leaves out ignored files, submodules, and the entries that stderr names as left out.
  The header tells the reviewer what parle built, and says so when the reviewer does not see all of the work.
  ask -d needs git 2.45 or newer; without it, the review runs with no diff, and the header says why.
  With -b REV or --base REV, compare directly with that commit. A diverged base can show reversed changes.
  Removed historical lines can reach the reviewer, including on fallback. If the chosen base cannot be compared,
  the ask stops. Every diff has a 100 MiB source read limit, including unchanged content and repeat reads.
  On overflow, the ask stops before review or charge. Use a plain ask with selected -f files.
  ask -d stops with no review when git fails, when the diff passes 10 MiB, or when building it takes too long.
  After its answered by line, stderr of ask -d also lists your agent memory files that are new or changed, by name.
  Name each one in your report to your user; the reviewer gets none of that list.

Running parle
  Codex callers, and any caller whose command rules allow parle by command prefix, use the file form.
  Run parle folder once per exchange and write the request there first.
  Then run parle ask REQUEST ANSWER, and later parle end, each on its own, with literal arguments:
  use no pipes, redirects, heredocs, variable or command substitution, or inline environment assignments,
  since a command rule cannot match them.
  Use a new ANSWER name in that folder for each ask, and read ANSWER only after parle exits 0.
  The stdin form is also supported.
  Without CALLER, parle uses $CLAUDE_CODE_SESSION_ID, then $CODEX_THREAD_ID;
  when both are set and you are not the first, select your session with -c codex or -c claude.

Handling the answer
  The answer goes to stdout, or to ANSWER; parle's own lines go to stderr.
  After each answer, stderr names the reviewer, for attribution, the call's time, the time since the first ask,
  and the calls and time left.
  Address every point: apply it, explain the disagreement, or bring it to your user as a decision.
  Ask again only to send revisions or clarify a finding.
  Run at most two review rounds on a plan and three on a change, each later round only after a High finding.
  Finish with one report to your user that attributes the reviewer's final answer and lists every unresolved finding.
  If the last round still finds a High, stop and ask your user in that report whether to continue.
  Give the count for each label and the time since the first ask in the first sentence, such as: Claude found 0 High, 2 Medium, 1 Low in 2m13s.
  Count unlabeled findings separately without guessing their labels. Use one line per finding to say what was wrong and what changed.
  If you left a finding open or disagreed, give the reason on that line.
  Then run parle end; it removes the parle.* folders the exchange registered, including for failed asks.
  Read every answer first, or pass -k to keep the folders.
  Exit status 3 means the exchange limit was reached: the exchange is over, and this is not a failure.
  Report to your user, then run parle end; parle end clears exchange state but does not authorize another exchange.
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
	switch args[0] {
	case "-h", "-?", "--help", "help":
		if err := usage.Render(stdout, helpPage(), color); err != nil {
			return 1
		}
		return 0
	case "-v", "--version", "version":
		fmt.Fprintln(stdout, usage.VersionLine(programName, programVersion))
		return 0
	case "guide":
		if len(args) != 1 {
			fmt.Fprintln(stderr, "parle: use parle guide")
			return 2
		}
		fmt.Fprint(stdout, guideText)
		return 0
	case "folder":
		if len(args) != 1 {
			fmt.Fprintln(stderr, "parle: use parle folder")
			return 2
		}
		dir, err := consult.NewFolder()
		if err == nil {
			_, err = fmt.Fprintln(stdout, dir)
		}
		return fail(stderr, "folder", err)
	case "ask", "compare", "end", "answer", "sweep":
	default:
		fmt.Fprintf(stderr, "parle: unknown command %q; run parle --help for usage\n", args[0])
		return 2
	}

	cfg, err := config(stdout, stderr)
	if err != nil {
		fmt.Fprintf(stderr, "parle: %v\n", err)
		return 1
	}
	cfg.TempRoots = tempRoots
	switch args[0] {
	case "ask":
		return runAsk(cfg, args[1:], stdin, stdout, stderr)
	case "compare":
		const use = "use parle compare [-c AGENT] [-o MODEL] [-t MODEL] [-f PATH]... [CALLER] REQUEST OUTDIR"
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
		use := "use parle answer [-c AGENT] [CALLER]"
		forms := map[string]string{"-c": "caller", "--caller": "caller"}
		if op == "end" {
			use = "use parle end [-c AGENT] [-k] [CALLER]"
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

// runAsk parses ask's arguments: after an optional CALLER come none,
// REVIEWER, REQUEST ANSWER, or REVIEWER REQUEST ANSWER. Without REQUEST and
// ANSWER the request comes on stdin and the answer goes to stdout.
func runAsk(cfg consult.Config, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	const use = "use parle ask [-c AGENT] [-d [-b REV]] [-p PLAN] [-m MODEL] [-f PATH]... [CALLER] [REVIEWER] [REQUEST ANSWER]"
	opts, rest, err := parseOptions(args, map[string]string{
		"-c": "caller", "--caller": "caller", "-p": "plan", "--plan": "plan", "-m": "model", "--model": "model", "-f": "file", "--file": "file", "-d": "diff", "-b": "base", "--base": "base", "--diff": "diff",
	}, "diff")
	if err != nil {
		fmt.Fprintf(stderr, "parle: %v; %s\n", err, use)
		return 2
	}
	cfg.Diff = len(opts["diff"]) > 0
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

func config(stdout, stderr io.Writer) (consult.Config, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return consult.Config{}, fmt.Errorf("find the home folder: %w; configure a home folder before starting the agent", err)
	}
	limit, err := consult.LimitFrom(os.Getenv)
	if err != nil {
		return consult.Config{}, err
	}
	effort, err := consult.EffortFrom(os.Getenv)
	if err != nil {
		return consult.Config{}, err
	}
	asks, err := consult.AsksFrom(os.Getenv)
	if err != nil {
		return consult.Config{}, err
	}
	window, err := consult.WindowFrom(os.Getenv)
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
		Effort:    effort,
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
