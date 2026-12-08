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

// archiveLimit bounds one `codex archive` call during retirement.
const archiveLimit = 10 * time.Second

// claudeReading limits a Claude reviewer to the read tools, with no MCP
// server and no MCP tool, in a new session and in a resumed one.
var claudeReading = []string{
	"--permission-mode", "plan",
	"--tools", "Read,Grep,Glob",
	"--disallowedTools", "mcp__*",
	"--strict-mcp-config",
	"--output-format", "json",
}

// codexReadOnly restates the read-only sandbox on resume, since
// `codex exec resume` takes no -s.
const codexReadOnly = `sandbox_mode="read-only"`

type reviewerCall struct {
	ctx     context.Context
	cfg     Config
	model   string
	dir     string
	scratch string
	id      string
	request []byte
	answer  string
	// deadline, when set, stops the call there with a *LimitError.
	deadline     time.Time
	windowReason string
	// afterStart, when set, runs once the reviewer CLI has started, so local
	// setup that fails before it never counts.
	afterStart func() error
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
}

// run starts name with args in the scratch folder, feeds it the request, and
// writes its stdout to out and its stderr to the caller's log. started
// reports whether the CLI started. When the time left until the deadline is
// no longer than PARLE_LIMIT, the deadline wins and ends the call with a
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
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = c.scratch
	cmd.Stdin = bytes.NewReader(c.request)
	cmd.Stdout = out
	cmd.Stderr = logf
	// A child the reviewer left behind may hold stdout open after a timeout.
	cmd.WaitDelay = 2 * time.Second
	if err := cmd.Start(); err != nil {
		return -1, false, fmt.Errorf("start %s: %w; check that it is installed and on PATH", name, err)
	}
	if c.afterStart != nil {
		if err := c.afterStart(); err != nil {
			cancel()
			_ = cmd.Wait()
			return -1, true, err
		}
	}
	err = cmd.Wait()
	if c.ctx.Err() != nil {
		return cancelExitCode, true, fmt.Errorf("%s was cancelled; see %s", name, filepath.Join(c.dir, logFile))
	}
	if ctx.Err() == context.DeadlineExceeded && byDeadline {
		return timeoutExitCode, true, &LimitError{Reason: c.windowReason}
	}
	if ctx.Err() == context.DeadlineExceeded {
		return timeoutExitCode, true, fmt.Errorf("%s exceeded its %s limit; see %s; raise PARLE_LIMIT or ask again to resume", name, c.cfg.limit(), filepath.Join(c.dir, logFile))
	}
	if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
		return exitErr.ExitCode(), true, fmt.Errorf("%s stopped with status %d; see %s", name, exitErr.ExitCode(), filepath.Join(c.dir, logFile))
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
	args = append(args, "--add-dir", c.cfg.Dir, "--effort", c.cfg.effort())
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
	if parsed.isError && strings.TrimSpace(parsed.text) != "" {
		res.reason = strings.TrimSpace(parsed.text)
	}
	if res.err != nil {
		if res.reason != "" && !isLimit(res.err) {
			res.err = fmt.Errorf("%w; claude said: %s", res.err, res.reason)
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
		ModelUsage map[string]json.RawMessage `json:"modelUsage"`
	}
	if err := json.Unmarshal(bytes.TrimSpace(data), &raw); err != nil {
		return claudeResult{}, fmt.Errorf("read Claude's answer: output is not the expected JSON: %w", err)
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
	}
	if raw.IsError {
		return res, fmt.Errorf("claude reported an error: %s", raw.Result)
	}
	return res, nil
}

// codex runs a Codex reviewer: a new session in its read-only sandbox, or a
// resumed one with the sandbox restated.
func (c reviewerCall) codex() result {
	res := result{id: c.id}
	var args []string
	if c.id != "" {
		args = []string{"exec", "resume", "-c", codexReadOnly, "--skip-git-repo-check", "--json", "-o", c.answer}
	} else {
		args = []string{"exec", "-s", "read-only", "--skip-git-repo-check", "--json", "-C", c.scratch, "-o", c.answer}
	}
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
	res.exitCode, res.started, res.err = c.run("codex", args, events)
	events.Close()
	data, _ := os.ReadFile(filepath.Join(c.dir, eventsFile))
	parsed := parseCodexEvents(bytes.NewReader(data))
	res.inputTokens, res.outputTokens = parsed.inputTokens, parsed.outputTokens
	if res.id == "" {
		res.id = parsed.id
	}
	if res.err == nil && res.id == "" {
		res.err = errors.New("codex named no session; its answer stands, but the next ask starts a new session")
	}
	return res
}

type codexEvents struct {
	id           string
	inputTokens  int64
	outputTokens int64
}

// parseCodexEvents reads `codex exec --json` events: the thread id and the
// summed usage of every completed turn.
func parseCodexEvents(r io.Reader) codexEvents {
	var res codexEvents
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	for sc.Scan() {
		var ev struct {
			Type     string `json:"type"`
			ThreadID string `json:"thread_id"`
			Usage    struct {
				Input  int64 `json:"input_tokens"`
				Output int64 `json:"output_tokens"`
			} `json:"usage"`
		}
		if json.Unmarshal(sc.Bytes(), &ev) != nil {
			continue
		}
		switch ev.Type {
		case "thread.started":
			if res.id == "" {
				res.id = ev.ThreadID
			}
		case "turn.completed":
			res.inputTokens += ev.Usage.Input
			res.outputTokens += ev.Usage.Output
		}
	}
	return res
}

// archiveCodex archives one Codex session.
func archiveCodex(id string) error {
	ctx, cancel := context.WithTimeout(context.Background(), archiveLimit)
	defer cancel()
	out, err := exec.CommandContext(ctx, "codex", "archive", id).CombinedOutput()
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
	// RequestSHA256 identifies the exact request bytes the reviewer received.
	RequestSHA256 string `json:"request_sha256"`
	// RequestedModel is the model the caller named, empty when none; Model
	// stays the model the CLI reports.
	RequestedModel string `json:"requested_model"`
	// ComparisonID groups the two exchanges of one parle compare run.
	ComparisonID string `json:"comparison_id,omitempty"`
	// Effort is a Claude reviewer's effort level.
	Effort string `json:"effort,omitempty"`
	// Error is the error the reviewer reported, such as a usage limit.
	Error string `json:"error,omitempty"`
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
