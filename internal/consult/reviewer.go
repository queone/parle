package consult

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// timeoutExitCode is recorded when a reviewer call exceeds its limit, as
// timeout(1) reports it.
const timeoutExitCode = 124

// cancelExitCode is recorded when the caller cancels a reviewer call, as a
// shell reports an interrupt.
const cancelExitCode = 130

// archiveLimit bounds one `codex archive` call during retirement, and one
// `--version` probe of a reviewer CLI.
const archiveLimit = 10 * time.Second

// resumeHint ends the error of a reviewer call that passed PARLE_LIMIT_MS.
// It fits ask, whose session stays; Compare puts its own retry in its place.
const resumeHint = "raise PARLE_LIMIT_MS or ask again to resume"

// timeoutError is a reviewer call that passed PARLE_LIMIT_MS.
type timeoutError struct{ err error }

func (e *timeoutError) Error() string { return e.err.Error() }
func (e *timeoutError) Unwrap() error { return e.err }

// claudeReading limits a Claude reviewer to the read tools, with no MCP
// server and no MCP tool, in a new session and in a resumed one.
// --restricted confines those tools to the working folder, the scratch
// folder, and ignores the user's Claude settings files.
var claudeReading = []string{
	"--restricted",
	"--permission-mode", "plan",
	"--tools", "Read,Grep,Glob",
	"--disallowedTools", "mcp__*",
	"--strict-mcp-config",
	"--output-format", "json",
}

// codexProfile names the Codex permission profile parle defines on every
// call; Codex refuses it together with sandbox_mode, so parle passes no -s.
const codexProfile = "parle"

// codexShellNote tells a Codex reviewer which shell to run. Codex runs the
// user's login shell by default, and a login shell outside the system
// folders, such as a Homebrew shell, cannot load its libraries under the
// profile, so the reviewer would lose a turn to the failed start.
const codexShellNote = `If you need a shell command for this read-only review, pass shell "/bin/sh" and login false ` +
	`to exec_command: the user's login shell may not start under this session's file permissions.`

type reviewerCall struct {
	ctx     context.Context
	cfg     Config
	model   string
	dir     string
	scratch string
	id      string
	// bin is the pinned absolute path of the reviewer CLI that parle runs.
	bin     string
	request []byte
	answer  string
	// deadline, when set, stops the call there with a *LimitError.
	deadline     time.Time
	windowReason string
	// afterStart, when set, runs once the reviewer CLI has started, so local
	// setup that fails before it never counts.
	afterStart func() error
	// watch, when set, times the first byte of the CLI's output file.
	watch *byteWatch
}

// firstEventStep is how often parle looks for the first byte of a Codex
// event stream, so first_event_ms can read up to about this much late.
const firstEventStep = 10 * time.Millisecond

// byteWatch times how long after a reviewer CLI's start its output file first
// holds a byte. It only looks at the file's size, so the CLI still writes
// straight to the file and a child that holds stdout open cannot delay or fail
// a finished call. It looks until a byte arrives or the call ends.
type byteWatch struct {
	file  *os.File
	halt  chan struct{}
	done  chan struct{}
	found bool
	after time.Duration
}

// start begins looking. now is the clock that also times the call, and began
// is its reading just before the CLI started.
func (w *byteWatch) start(now func() time.Time, began time.Time) {
	w.halt, w.done = make(chan struct{}), make(chan struct{})
	go func() {
		defer close(w.done)
		tick := time.NewTicker(firstEventStep)
		defer tick.Stop()
		for ended := false; ; {
			if info, err := w.file.Stat(); err == nil && info.Size() > 0 {
				w.found, w.after = true, now().Sub(began)
				return
			}
			if ended {
				return
			}
			select {
			case <-w.halt:
				// One last look, for a byte written since the previous one.
				ended = true
			case <-tick.C:
			}
		}
	}()
}

// stop ends the watch once the call has ended, and waits for its last look.
func (w *byteWatch) stop() {
	close(w.halt)
	<-w.done
}

// elapsed returns the time to the first byte in whole milliseconds, or nil
// when the watch never started or saw no byte.
func (w *byteWatch) elapsed() *int64 {
	if w.done == nil || !w.found {
		return nil
	}
	ms := w.after.Milliseconds()
	return &ms
}

type result struct {
	id           string
	model        string
	inputTokens  int64
	outputTokens int64
	exitCode     int
	// reason is the error the reviewer reported, such as a usage limit.
	reason string
	// started reports that the reviewer CLI started.
	started bool
	err     error
	// The timing values below stay nil when the CLI did not report them.
	// timeToRequest, api, and turns are Claude's time_to_request_ms,
	// duration_api_ms, and num_turns.
	timeToRequest, api, turns *int64
	// firstEvent is the time to the first byte of a Codex event stream, and
	// commands the number of commands that Codex completed.
	firstEvent, commands *int64
}

// run starts name with args in the scratch folder, feeds it the request, and
// writes its stdout to out and its stderr to the caller's log. started
// reports whether the CLI started. When the time left until the deadline is
// no longer than PARLE_LIMIT_MS, the deadline wins and ends the call with a
// *LimitError.
func (c reviewerCall) run(name string, args []string, out io.Writer) (code int, started bool, _ error) {
	limit, byDeadline := c.cfg.limit(), false
	if !c.deadline.IsZero() {
		if rem := c.deadline.Sub(c.cfg.now()); rem <= limit {
			limit, byDeadline = rem, true
		}
	}
	if limit <= 0 {
		return timeoutExitCode, false, &LimitError{Reason: c.windowReason}
	}
	ctx, cancel := context.WithTimeout(c.ctx, limit)
	defer cancel()
	logf, err := os.OpenFile(filepath.Join(c.dir, logFile), os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		return -1, false, fmt.Errorf("open reviewer log: %w", err)
	}
	defer logf.Close()
	bin := c.bin
	if bin == "" {
		bin = name
		// With a set Env, the name is found on its PATH, not the process's.
		if c.cfg.Env != nil {
			if bin, err = c.cfg.lookPath(name); err != nil {
				return -1, false, fmt.Errorf("start %s: %w; check that it is installed and on PATH", name, err)
			}
		}
	}
	cmd := exec.CommandContext(ctx, bin, args...)
	if c.bin == "" {
		cmd.Args[0] = name
	}
	cmd.Env = c.cfg.environ()
	cmd.Dir = c.scratch
	cmd.Stdin = bytes.NewReader(c.request)
	cmd.Stdout = out
	cmd.Stderr = logf
	// A child the reviewer left behind may hold stdout open after a timeout.
	cmd.WaitDelay = 2 * time.Second
	launched := c.cfg.now()
	if err := cmd.Start(); err != nil {
		return -1, false, fmt.Errorf("start %s: %w; check that it is installed and on PATH", name, err)
	}
	if c.watch != nil {
		c.watch.start(c.cfg.now, launched)
		defer c.watch.stop()
	}
	if c.afterStart != nil {
		err := c.afterStart()
		if err != nil {
			cancel()
			_ = cmd.Wait()
			return -1, true, err
		}
	}
	err = cmd.Wait()
	if c.ctx.Err() != nil {
		return cancelExitCode, true, fmt.Errorf("%s was cancelled; %s", name, seeLog(filepath.Join(c.dir, logFile)))
	}
	if ctx.Err() == context.DeadlineExceeded && byDeadline {
		return timeoutExitCode, true, &LimitError{Reason: c.windowReason}
	}
	if ctx.Err() == context.DeadlineExceeded {
		return timeoutExitCode, true, &timeoutError{fmt.Errorf("%s exceeded its %s limit; %s; %s", name, took(c.cfg.limit()), seeLog(filepath.Join(c.dir, logFile)), resumeHint)}
	}
	if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
		return exitErr.ExitCode(), true, fmt.Errorf("%s stopped with status %d; %s", name, exitErr.ExitCode(), seeLog(filepath.Join(c.dir, logFile)))
	}
	if err != nil {
		return -1, true, fmt.Errorf("wait for %s: %w", name, err)
	}
	return 0, true, nil
}

func (cfg Config) limit() time.Duration {
	if cfg.Limit > 0 {
		return cfg.Limit
	}
	return DefaultLimit
}

// claude runs a Claude Code reviewer: a new session with --session-id, or a
// resumed one with --resume.
func (c reviewerCall) claude() result {
	res := result{id: c.id}
	args := append([]string{"-p"}, claudeReading...)
	args = append(args, "--effort", c.cfg.effort("claude"))
	if c.model != "" {
		args = append(args, "--model", c.model)
	}
	if c.id != "" {
		args = append(args, "--resume", c.id)
	} else {
		id, err := newUUID()
		if err != nil {
			res.err = fmt.Errorf("make a Claude session id: %w", err)
			return res
		}
		// Keep the id before the call, so a failed or timed-out ask can be
		// resumed or retired.
		if err := writeLine(filepath.Join(c.dir, idFile), id); err != nil {
			res.err = fmt.Errorf("record session id: %w", err)
			return res
		}
		res.id = id
		args = append(args, "--session-id", id)
	}
	var out bytes.Buffer
	res.exitCode, res.started, res.err = c.run("claude", args, &out)
	parsed, perr := parseClaudeResult(out.Bytes())
	res.model, res.inputTokens, res.outputTokens = parsed.model, parsed.inputTokens, parsed.outputTokens
	res.timeToRequest, res.api, res.turns = parsed.timeToRequest, parsed.api, parsed.turns
	if parsed.isError && strings.TrimSpace(parsed.text) != "" {
		res.reason = strings.TrimSpace(parsed.text)
	}
	if res.err != nil {
		if res.reason != "" && !isLimit(res.err) {
			res.err = withReason(res.err, "claude", res.reason, filepath.Join(c.dir, logFile))
		}
		if c.id != "" && !isLimit(res.err) {
			res.err = fmt.Errorf("%w; the session is kept: if it no longer exists, run parle end and ask again", res.err)
		}
		return res
	}
	if perr != nil {
		res.exitCode = -1
		res.err = perr
		return res
	}
	if err := os.WriteFile(c.answer, []byte(parsed.text), 0o600); err != nil {
		res.err = fmt.Errorf("write answer %s: %w", c.answer, err)
	}
	return res
}

type claudeResult struct {
	text string
	// isError reports that Claude answered with an error, such as a usage
	// limit, in text.
	isError      bool
	model        string
	inputTokens  int64
	outputTokens int64
	// timeToRequest, api, and turns are nil when Claude did not report them.
	timeToRequest, api, turns *int64
}

// reportedCount reads a number that a reviewer CLI reported, rounded to the
// nearest whole number. It returns nil for a missing, null, negative, or
// non-numeric value, so a field parle only records can never fail an ask.
func reportedCount(raw json.RawMessage) *int64 {
	var v *float64
	if len(raw) == 0 || json.Unmarshal(raw, &v) != nil || v == nil || *v < 0 || *v > 1<<53 {
		return nil
	}
	n := int64(math.Round(*v))
	return &n
}

// parseClaudeResult reads `claude -p --output-format json` output.
func parseClaudeResult(data []byte) (claudeResult, error) {
	var raw struct {
		Result  string `json:"result"`
		IsError bool   `json:"is_error"`
		Usage   struct {
			Input         int64 `json:"input_tokens"`
			CacheCreation int64 `json:"cache_creation_input_tokens"`
			CacheRead     int64 `json:"cache_read_input_tokens"`
			Output        int64 `json:"output_tokens"`
		} `json:"usage"`
		ModelUsage    map[string]json.RawMessage `json:"modelUsage"`
		DurationAPI   json.RawMessage            `json:"duration_api_ms"`
		Turns         json.RawMessage            `json:"num_turns"`
		TimeToRequest json.RawMessage            `json:"time_to_request_ms"`
	}
	if err := json.Unmarshal(bytes.TrimSpace(data), &raw); err != nil {
		return claudeResult{}, &retryError{err: fmt.Errorf("read Claude's answer: output is not the expected JSON: %w", err)}
	}
	models := make([]string, 0, len(raw.ModelUsage))
	for m := range raw.ModelUsage {
		models = append(models, m)
	}
	slices.Sort(models)
	res := claudeResult{
		text:         raw.Result,
		isError:      raw.IsError,
		model:        strings.Join(models, ","),
		inputTokens:  raw.Usage.Input + raw.Usage.CacheCreation + raw.Usage.CacheRead,
		outputTokens: raw.Usage.Output,

		timeToRequest: reportedCount(raw.TimeToRequest),
		api:           reportedCount(raw.DurationAPI),
		turns:         reportedCount(raw.Turns),
	}
	if raw.IsError {
		return res, &retryError{err: fmt.Errorf("claude reported an error: %s", raw.Result), resolve: true}
	}
	return res, nil
}

// codex runs a Codex reviewer, a new session or a resumed one, with the
// user's Codex config ignored and parle's permission profile, which lets it
// read only the scratch folder, the system files of `:minimal`, and the
// folders holding the codex binary, and write nothing.
func (c reviewerCall) codex() result {
	res := result{id: c.id}
	profile, err := c.codexFilesystem()
	if err != nil {
		res.err = err
		return res
	}
	var args []string
	if c.id != "" {
		args = []string{"exec", "resume"}
	} else {
		args = []string{"exec", "-C", c.scratch}
	}
	args = append(args, "--ignore-user-config", "--skip-git-repo-check", "--json", "-o", c.answer,
		"-c", "analytics.enabled=false",
		"-c", "model_reasoning_effort="+tomlString(c.cfg.effort("codex")),
		"-c", "default_permissions="+tomlString(codexProfile),
		"-c", "permissions."+codexProfile+".filesystem="+profile,
		"-c", "developer_instructions="+tomlString(codexShellNote))
	if c.model != "" {
		args = append(args, "-m", c.model)
	}
	if c.id != "" {
		args = append(args, c.id)
	}
	args = append(args, "-")
	events, err := os.OpenFile(filepath.Join(c.dir, eventsFile), os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		res.err = fmt.Errorf("open Codex event log: %w", err)
		return res
	}
	// Codex writes straight to the events file; the watch only reads its size.
	c.watch = &byteWatch{file: events}
	res.exitCode, res.started, res.err = c.run("codex", args, events)
	res.firstEvent = c.watch.elapsed()
	events.Close()
	var parsed codexEvents
	if saved, err := os.Open(filepath.Join(c.dir, eventsFile)); err == nil {
		parsed = parseCodexEvents(saved)
		saved.Close()
	}
	res.inputTokens, res.outputTokens = parsed.inputTokens, parsed.outputTokens
	res.commands = parsed.commands
	if res.id == "" {
		res.id = parsed.id
	}
	// Codex writes the reason for a failed turn, such as a usage limit, only
	// to its event stream, so parle reports and records it as it does Claude's.
	res.reason = parsed.failure
	if res.err != nil && res.reason != "" && !isLimit(res.err) {
		res.err = withReason(res.err, "codex", res.reason, filepath.Join(c.dir, logFile))
	}
	if res.err == nil && res.id == "" {
		res.err = &retryError{err: errors.New("codex returned no session ID, so parle discarded any answer from this call")}
	}
	return res
}

// withReason puts a reviewer's own reason for a failed call before the
// reference to its log, so the error still ends with its next step.
func withReason(err error, name, reason, log string) error {
	said := "; " + name + " said: " + reason
	text, ref := err.Error(), "; "+seeLog(log)
	if i := strings.LastIndex(text, ref); i >= 0 {
		return logChecked{err: err, text: text[:i] + said + text[i:]}
	}
	return fmt.Errorf("%w%s", err, said)
}

type codexEvents struct {
	id           string
	inputTokens  int64
	outputTokens int64
	// failure is the message of the last turn.failed event, else of the last
	// error event; empty when Codex reported neither.
	failure string
	// commands counts the completed command_execution items. It is nil when a
	// line did not parse or the stream could not be read to its end, since the
	// count could then be too low.
	commands *int64
}

// parseCodexEvents reads `codex exec --json` events: the thread id, the
// summed usage of every completed turn, the reason a turn failed, and the
// number of completed commands.
func parseCodexEvents(r io.Reader) codexEvents {
	var res codexEvents
	var turnFailure, lastError string
	var commands int64
	whole := true
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	for sc.Scan() {
		var ev struct {
			Type     string `json:"type"`
			ThreadID string `json:"thread_id"`
			Message  string `json:"message"`
			Error    struct {
				Message string `json:"message"`
			} `json:"error"`
			Usage struct {
				Input  int64 `json:"input_tokens"`
				Output int64 `json:"output_tokens"`
			} `json:"usage"`
			// Item stays raw, so an item of an unexpected shape cannot make
			// parle skip an event it read before it counted commands.
			Item json.RawMessage `json:"item"`
		}
		// A blank line holds no event, so it hides no command.
		if len(bytes.TrimSpace(sc.Bytes())) == 0 {
			continue
		}
		if json.Unmarshal(sc.Bytes(), &ev) != nil {
			whole = false
			continue
		}
		switch ev.Type {
		case "item.completed":
			var item struct {
				Type *string `json:"type"`
			}
			// A completed item that names no type could be a command.
			if json.Unmarshal(ev.Item, &item) != nil || item.Type == nil {
				whole = false
			} else if *item.Type == "command_execution" {
				commands++
			}
		case "thread.started":
			if res.id == "" {
				res.id = ev.ThreadID
			}
		case "turn.completed":
			res.inputTokens += ev.Usage.Input
			res.outputTokens += ev.Usage.Output
		case "turn.failed":
			if m := strings.TrimSpace(ev.Error.Message); m != "" {
				turnFailure = m
			}
		case "error":
			if m := strings.TrimSpace(ev.Message); m != "" {
				lastError = m
			}
		}
	}
	res.failure = turnFailure
	if res.failure == "" {
		res.failure = lastError
	}
	if whole && sc.Err() == nil {
		res.commands = &commands
	}
	return res
}

// codexFilesystem returns the TOML inline table of parle's Codex permission
// profile: read on `:minimal`, the scratch folder, and the two folders that
// hold the pinned codex binary, the folder of the path parle runs and the
// folder of its link target, never a shared parent; deny on the temp folders.
// It refuses a binary folder that is the root folder, is or holds the home
// folder, or overlaps parle's state or CODEX_HOME, since the grant covers
// every file below the folder.
func (c reviewerCall) codexFilesystem() (string, error) {
	target, err := filepath.EvalSymlinks(c.bin)
	if err != nil {
		return "", fmt.Errorf("resolve the codex binary %s: %w; reinstall codex or fix PATH", c.bin, err)
	}
	folders := []string{filepath.Dir(c.bin), filepath.Dir(target)}
	home := c.cfg.homeDir()
	codexHome := c.cfg.getenv("CODEX_HOME")
	if codexHome == "" && home != "" {
		codexHome = filepath.Join(home, ".codex")
	}
	for _, f := range folders {
		bad := ""
		switch {
		case contains(f, string(filepath.Separator)):
			bad = "is the root folder"
		case home != "" && contains(f, home):
			bad = "is or holds the home folder " + home
		case overlaps(f, c.cfg.StateRoot):
			bad = "overlaps parle's state folder " + c.cfg.StateRoot
		case codexHome != "" && overlaps(f, codexHome):
			bad = "overlaps CODEX_HOME " + codexHome
		case c.cfg.Dir != "" && contains(f, c.cfg.Dir):
			bad = "is or holds the current directory " + c.cfg.Dir
		}
		// A read grant on a denied folder would cancel its deny.
		for _, t := range c.cfg.tempFolders() {
			if bad == "" && contains(f, t) {
				bad = "is or holds the temp folder " + t
			}
		}
		if bad != "" {
			return "", fmt.Errorf("the codex binary folder %s %s, and a Codex reviewer may read every file in it; "+
				"install codex in a folder of its own, such as with brew install codex, and ask again", f, bad)
		}
	}
	entries := [][2]string{{":minimal", "read"}, {c.scratch, "read"}}
	for _, f := range folders {
		entries = append(entries, [2]string{f, "read"})
	}
	// :minimal grants more than system files, such as all of /var/tmp, so the
	// caller's own places are denied outright; the nested scratch and binary
	// grants still apply. A deny on / would block the files a shell needs.
	denies := c.cfg.tempFolders()
	for _, d := range []string{c.cfg.Dir, c.cfg.StateRoot, home, codexHome} {
		if d != "" {
			denies = append(denies, filepath.Clean(d), physical(d))
		}
	}
	for _, d := range denies {
		if d != string(filepath.Separator) {
			entries = append(entries, [2]string{d, "deny"})
		}
	}
	var b strings.Builder
	seen := map[string]bool{}
	b.WriteString("{")
	for _, e := range entries {
		if seen[e[0]] {
			continue
		}
		seen[e[0]] = true
		if len(seen) > 1 {
			b.WriteString(", ")
		}
		b.WriteString(tomlString(e[0]) + "=" + tomlString(e[1]))
	}
	b.WriteString("}")
	return b.String(), nil
}

// tomlString quotes s as a TOML basic string; JSON string syntax is valid
// TOML.
func tomlString(s string) string {
	q, _ := json.Marshal(s)
	return string(q)
}

// physical resolves the symbolic links of p's longest existing prefix and
// keeps the rest, so two spellings of one folder compare by what they name.
func physical(p string) string {
	p, err := filepath.Abs(p)
	if err != nil {
		return p
	}
	rest := ""
	for {
		if r, err := filepath.EvalSymlinks(p); err == nil {
			return filepath.Join(r, rest)
		}
		parent := filepath.Dir(p)
		if parent == p {
			return filepath.Join(p, rest)
		}
		rest = filepath.Join(filepath.Base(p), rest)
		p = parent
	}
}

// contains reports whether parent is child or one of child's physical
// parents. It compares file identity, so a symbolic link or a different
// spelling on a case-insensitive volume cannot hide the relation. A parent
// that does not exist contains nothing.
func contains(parent, child string) bool {
	pi, err := os.Stat(physical(parent))
	if err != nil {
		return false
	}
	for p := physical(child); ; p = filepath.Dir(p) {
		if ci, err := os.Stat(p); err == nil && os.SameFile(pi, ci) {
			return true
		}
		if filepath.Dir(p) == p {
			return false
		}
	}
}

// overlaps reports whether a contains b or b contains a.
func overlaps(a, b string) bool { return contains(a, b) || contains(b, a) }

// tempFolders lists the temp folders a Codex reviewer may not read.
func (cfg Config) tempFolders() []string {
	return []string{"/tmp", "/private/tmp", physical(cfg.tempDir()), "/var/tmp", "/private/var/tmp"}
}

func (cfg Config) probeVersion(ctx context.Context, bin string) (string, error) {
	return probeVersion(ctx, bin, cfg.probeTimeout(), cfg.environ())
}

// probeVersion runs bin --version within limit, with the environment env,
// and returns its first line. A nil env is the process's. It fails when bin
// fails, prints nothing, runs past the limit, or parent is cancelled.
func probeVersion(parent context.Context, bin string, limit time.Duration, env []string) (string, error) {
	ctx, cancel := context.WithTimeout(parent, limit)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "--version")
	cmd.Env = env
	// A child left behind may hold stdout open after the kill.
	cmd.WaitDelay = 500 * time.Millisecond
	out, err := cmd.Output()
	if parent.Err() != nil {
		return "", fmt.Errorf("%s --version stopped: %w", bin, parent.Err())
	}
	if ctx.Err() == context.DeadlineExceeded {
		return "", fmt.Errorf("%s --version did not finish within %s", bin, took(limit))
	}
	if err != nil {
		return "", fmt.Errorf("%s --version failed: %v", bin, err)
	}
	line, _, _ := strings.Cut(string(out), "\n")
	if line = strings.TrimSpace(line); line == "" {
		return "", fmt.Errorf("%s --version printed nothing", bin)
	}
	return line, nil
}

// archiveCodex archives one Codex session through the pinned codex binary.
func (cfg Config) archiveCodex(bin, id string) error {
	ctx, cancel := context.WithTimeout(context.Background(), archiveLimit)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "archive", id)
	cmd.Env = cfg.environ()
	out, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg != "" {
			return fmt.Errorf("%w: %s", err, msg)
		}
		return err
	}
	return nil
}

// newUUID returns a random version-4 UUID in lowercase.
func newUUID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

// exchange is one line of exchanges.jsonl. A value the CLI does not report
// stays empty.
type exchange struct {
	Time         string `json:"time"`
	Caller       string `json:"caller"`
	Reviewer     string `json:"reviewer"`
	Kind         string `json:"kind"`
	Model        string `json:"model,omitempty"`
	InputTokens  int64  `json:"input_tokens,omitempty"`
	OutputTokens int64  `json:"output_tokens,omitempty"`
	DurationMS   int64  `json:"duration_ms"`
	ExitCode     int    `json:"exit_code"`
	// Choice is explicit when the caller named REVIEWER, else default.
	Choice string `json:"choice"`
	// Fallback is true for an ask that fell back to the caller's own type.
	Fallback bool `json:"fallback,omitempty"`
	// RequestSHA256 identifies the caller's original request bytes before masking and the header.
	RequestSHA256 string `json:"request_sha256"`
	// RequestedModel is the model parle requested, the caller's or the
	// reviewer type's default, empty for a session started without one; Model
	// stays the model the CLI reports.
	RequestedModel string `json:"requested_model"`
	// ComparisonID groups the two exchanges of one parle compare run.
	ComparisonID string `json:"comparison_id,omitempty"`
	// Effort is the effort level that parle requested from this reviewer.
	Effort string `json:"effort,omitempty"`
	// Error is the error the reviewer reported, such as a usage limit.
	Error string `json:"error,omitempty"`
	// Each timing field below is left out only when its value is unknown; a
	// known zero is written.
	// SetupMS is parle's own time from the start of the ask or compare work to
	// the start of DurationMS. Only the command's first reviewer call has it.
	SetupMS *int64 `json:"setup_ms,omitempty"`
	// TimeToRequestMS, APIMS, and Turns are a Claude reviewer's reported
	// time_to_request_ms, duration_api_ms, and num_turns.
	TimeToRequestMS *int64 `json:"time_to_request_ms,omitempty"`
	APIMS           *int64 `json:"api_ms,omitempty"`
	Turns           *int64 `json:"turns,omitempty"`
	// FirstEventMS is the time from a Codex reviewer's start until parle saw a
	// byte in its event stream, and Commands its completed commands.
	FirstEventMS *int64 `json:"first_event_ms,omitempty"`
	Commands     *int64 `json:"commands,omitempty"`
	// Resumed is true when parle asked the CLI to resume a session and false
	// when it asked for a new one; nil when the CLI did not start.
	Resumed *bool `json:"resumed,omitempty"`
	// CLIVersion is the version line the reviewer CLI printed for this ask.
	CLIVersion string `json:"cli_version,omitempty"`
}

func appendExchange(root string, rec exchange) error {
	line, err := json.Marshal(rec)
	if err != nil {
		return fmt.Errorf("encode exchange record: %w", err)
	}
	path := filepath.Join(root, exchangesFile)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("open exchange record %s: %w", path, err)
	}
	defer f.Close()
	if _, err := f.Write(append(line, '\n')); err != nil {
		return fmt.Errorf("append exchange record %s: %w", path, err)
	}
	return nil
}
