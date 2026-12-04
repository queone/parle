// Package consult runs one read-only reviewer session per caller session:
// ask starts or resumes it, end retires it, and sweep retires the sessions
// that ended callers left.
package consult

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// DefaultLimit is how long one reviewer call may run.
const DefaultLimit = 5 * time.Minute

// Files inside a caller's state folder.
const (
	reviewerFile      = "reviewer"
	idFile            = "id"
	eventsFile        = "events"
	logFile           = "log"
	pidFile           = "pid"
	pidStartFile      = "pid-start"
	retirePendingFile = "retire-pending"
	modelFile         = "model"
	scratchDir        = "scratch"
	exchangesFile     = "exchanges.jsonl"
)

var callerPattern = regexp.MustCompile(`^(claude|codex):[A-Za-z0-9._-]+$`)

// Caller is the requesting agent's session: its type and session id.
type Caller struct {
	Type string
	ID   string
}

// ParseCaller accepts claude:<session-id> or codex:<session-id>.
func ParseCaller(s string) (Caller, error) {
	if !callerPattern.MatchString(s) {
		return Caller{}, fmt.Errorf("caller %q is not claude:<session-id> or codex:<session-id>; pass the requesting agent's own session id", s)
	}
	typ, id, _ := strings.Cut(s, ":")
	return Caller{Type: typ, ID: id}, nil
}

// key names the caller's state folder, so no caller resumes another's reviewer.
func (c Caller) key() string { return c.Type + "-" + c.ID }

// ValidReviewer reports whether r names a supported reviewer agent.
func ValidReviewer(r string) bool { return r == "claude" || r == "codex" }

// Config holds what a command needs from its environment. Tests replace the
// process functions.
type Config struct {
	StateRoot string
	Limit     time.Duration
	// Dir is the caller's current directory; the reviewer may read it.
	Dir    string
	Stdout io.Writer
	Stderr io.Writer
	Now    func() time.Time
	// OwnerPID returns the caller's own process id, or 0 when unknown.
	OwnerPID func() int
	// Alive reports whether a process id still runs.
	Alive func(pid int) bool
	// StartTime returns a process's start time, or "" when unknown.
	StartTime func(pid int) string
}

// StateRoot picks $PARLE_STATE, else $XDG_STATE_HOME/parle, else
// ~/.local/state/parle.
func StateRoot(getenv func(string) string, home string) string {
	if v := getenv("PARLE_STATE"); v != "" {
		return v
	}
	if v := getenv("XDG_STATE_HOME"); v != "" {
		return filepath.Join(v, "parle")
	}
	return filepath.Join(home, ".local", "state", "parle")
}

// LimitFrom reads $PARLE_LIMIT in whole seconds, else DefaultLimit.
func LimitFrom(getenv func(string) string) (time.Duration, error) {
	v := getenv("PARLE_LIMIT")
	if v == "" {
		return DefaultLimit, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("PARLE_LIMIT %q is not a positive whole number of seconds; fix or unset it", v)
	}
	return time.Duration(n) * time.Second, nil
}

func (cfg Config) callerDir(c Caller) string { return filepath.Join(cfg.StateRoot, c.key()) }

func readTrim(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func writeLine(path, value string) error {
	return os.WriteFile(path, []byte(value+"\n"), 0o600)
}

func touch(path string) {
	now := time.Now()
	_ = os.Chtimes(path, now, now)
}

// Choices recorded in exchanges.jsonl: REVIEWER was named, parle picked it,
// or parle compare asked it.
const (
	choiceExplicit = "explicit"
	choiceDefault  = "default"
	choiceCompare  = "compare"
)

// otherType names the agent type that is not t.
func otherType(t string) string {
	if t == "claude" {
		return "codex"
	}
	return "claude"
}

// onPath reports whether the reviewer CLI can be started.
func onPath(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

// readRequest reads the request file once, so every reviewer gets the same bytes.
func readRequest(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return nil, fmt.Errorf("no request file %s; write the request to a file and pass its path", path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read request file %s: %w", path, err)
	}
	return data, nil
}

// askSpec is one ask of one named reviewer.
type askSpec struct {
	ctx          context.Context
	dir          string
	reviewer     string
	model        string
	request      []byte
	answer       string
	choice       string
	fallback     bool
	comparisonID string
}

// Ask sends the request file to the caller's reviewer and writes its answer.
// The caller's first ask starts the reviewer session; each later ask resumes it.
// An empty reviewer picks one: the type of the caller's existing session, else
// the other agent type, else a fresh session of the caller's own type. When
// the other type is missing or fails its first ask, Ask retires that failed
// session and falls back to the caller's own type. A model needs a named
// reviewer, since a model name belongs to one agent type.
func Ask(cfg Config, caller Caller, reviewer, model, requestPath, answerPath string) error {
	if model != "" && reviewer == "" {
		return errors.New("a model needs a named REVIEWER, since a model name belongs to one agent type; pass claude or codex")
	}
	if reviewer != "" && !ValidReviewer(reviewer) {
		return fmt.Errorf("reviewer %q is not claude or codex", reviewer)
	}
	request, err := readRequest(requestPath)
	if err != nil {
		return err
	}
	dir := cfg.callerDir(caller)
	spec := askSpec{ctx: context.Background(), dir: dir, reviewer: reviewer, model: model, request: request, answer: answerPath, choice: choiceExplicit}
	if reviewer != "" {
		_, err := askOnce(cfg, caller, spec)
		return err
	}
	spec.choice = choiceDefault
	if prev := readTrim(filepath.Join(dir, reviewerFile)); prev != "" {
		spec.reviewer = prev
		_, err := askOnce(cfg, caller, spec)
		return err
	}
	other, own := otherType(caller.Type), caller.Type
	if !onPath(other) {
		if !onPath(own) {
			return fmt.Errorf("neither %s nor %s is on PATH; install one of them, or pass REVIEWER", other, own)
		}
		cfg.note("parle: %s is not on PATH; asking a fresh %s session instead\n", other, own)
		spec.reviewer, spec.fallback = own, true
		_, err := askOnce(cfg, caller, spec)
		return err
	}
	spec.reviewer = other
	ran, err := askOnce(cfg, caller, spec)
	if err == nil || !ran || !onPath(own) {
		return err
	}
	if rerr := cfg.retire(dir); rerr != nil {
		return fmt.Errorf("%w; retiring the failed %s session also failed: %v; no fallback was tried", err, other, rerr)
	}
	cfg.note("parle: %s failed its first ask (%v); asking a fresh %s session instead\n", other, err, own)
	spec.reviewer, spec.fallback = own, true
	_, err = askOnce(cfg, caller, spec)
	return err
}

// Comparison names the outcome of one parle compare run.
type Comparison struct {
	ID        string
	OwnPath   string
	OtherPath string
}

// Compare sends one request to a fresh reviewer of the caller's own agent type
// and then to a fresh reviewer of the other type, each in a state folder of
// its own, and retires both sessions. It never falls back to another type. It
// runs the second review even when the first fails, and stops further reviews
// when ctx is cancelled, still retiring each started session.
func Compare(ctx context.Context, cfg Config, caller Caller, ownModel, otherModel, requestPath, outDir string) (Comparison, error) {
	own, other := caller.Type, otherType(caller.Type)
	for _, name := range []string{own, other} {
		if !onPath(name) {
			return Comparison{}, fmt.Errorf("%s is not on PATH; parle compare needs both claude and codex", name)
		}
	}
	request, err := readRequest(requestPath)
	if err != nil {
		return Comparison{}, err
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return Comparison{}, fmt.Errorf("create output folder %s: %w", outDir, err)
	}
	cmp := Comparison{OwnPath: filepath.Join(outDir, "own.md"), OtherPath: filepath.Join(outDir, "other.md")}
	for _, path := range []string{cmp.OwnPath, cmp.OtherPath} {
		if _, err := os.Lstat(path); err == nil {
			return Comparison{}, fmt.Errorf("%s already exists; pass an empty or new OUTDIR so runs do not mix", path)
		}
	}
	if cmp.ID, err = newUUID(); err != nil {
		return Comparison{}, fmt.Errorf("make a comparison id: %w", err)
	}
	sides := []struct{ label, reviewer, model, answer string }{
		{"own", own, ownModel, cmp.OwnPath},
		{"other", other, otherModel, cmp.OtherPath},
	}
	var errs []error
	for _, side := range sides {
		if ctx.Err() != nil {
			errs = append(errs, fmt.Errorf("comparison cancelled before the %s review", side.label))
			break
		}
		dir := filepath.Join(cfg.StateRoot, caller.key()+"-compare-"+cmp.ID+"-"+side.label)
		spec := askSpec{ctx: ctx, dir: dir, reviewer: side.reviewer, model: side.model, request: request,
			answer: side.answer, choice: choiceCompare, comparisonID: cmp.ID}
		if _, err := askOnce(cfg, caller, spec); err != nil {
			errs = append(errs, fmt.Errorf("%s review (%s): %w", side.label, side.reviewer, err))
		}
		if _, err := os.Stat(dir); err == nil {
			if err := cfg.retire(dir); err != nil {
				errs = append(errs, fmt.Errorf("retire the %s review session: %w", side.label, err))
			}
		}
	}
	return cmp, errors.Join(errs...)
}

// note writes one line to stderr, when the config has one.
func (cfg Config) note(format string, args ...any) {
	if cfg.Stderr != nil {
		fmt.Fprintf(cfg.Stderr, format, args...)
	}
}

// askOnce asks one named reviewer. ran reports whether the reviewer CLI was
// called, so a failed check before the call never triggers a fallback.
func askOnce(cfg Config, caller Caller, spec askSpec) (ran bool, _ error) {
	if !ValidReviewer(spec.reviewer) {
		return false, fmt.Errorf("reviewer %q is not claude or codex", spec.reviewer)
	}
	answerPath, err := filepath.Abs(spec.answer)
	if err != nil {
		return false, fmt.Errorf("resolve answer path: %w", err)
	}
	dir := spec.dir
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return false, fmt.Errorf("create state folder %s: %w; check that the state folder is writable", dir, err)
	}
	for _, d := range []string{cfg.StateRoot, dir} {
		if err := os.Chmod(d, 0o700); err != nil {
			return false, fmt.Errorf("restrict state folder %s: %w", d, err)
		}
	}
	who := caller.Type + ":" + caller.ID
	if _, err := os.Stat(filepath.Join(dir, retirePendingFile)); err == nil {
		return false, fmt.Errorf("retirement is pending for %s; run parle end %s before asking again", who, who)
	}
	prev := readTrim(filepath.Join(dir, reviewerFile))
	if prev != "" && prev != spec.reviewer {
		return false, fmt.Errorf("%s already has a %s reviewer; run parle end %s first", who, prev, who)
	}
	model := spec.model
	if prev != "" {
		stored := readTrim(filepath.Join(dir, modelFile))
		if model != "" && model != stored {
			have := stored
			if have == "" {
				have = "the CLI's default model"
			}
			return false, fmt.Errorf("%s's %s session runs %s, not %s; run parle end %s first to change the model", who, prev, have, model, who)
		}
		model = stored
	} else if model != "" {
		if err := writeLine(filepath.Join(dir, modelFile), model); err != nil {
			return false, fmt.Errorf("record model: %w", err)
		}
	}
	if err := writeLine(filepath.Join(dir, reviewerFile), spec.reviewer); err != nil {
		return false, fmt.Errorf("record reviewer: %w", err)
	}
	id := readTrim(filepath.Join(dir, idFile))
	if spec.reviewer == "codex" && id == "" {
		id = recoverCodexID(dir)
	}
	cfg.recordOwner(dir)
	scratch := filepath.Join(dir, scratchDir)
	if err := os.MkdirAll(scratch, 0o700); err != nil {
		return false, fmt.Errorf("create scratch folder %s: %w", scratch, err)
	}
	touch(dir)

	ctx := spec.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	call := reviewerCall{ctx: ctx, cfg: cfg, model: model, dir: dir, scratch: scratch, id: id, request: spec.request, answer: answerPath}
	start := cfg.Now()
	var res result
	if spec.reviewer == "claude" {
		res = call.claude()
	} else {
		res = call.codex()
	}
	if res.id != "" {
		if err := writeLine(filepath.Join(dir, idFile), res.id); err != nil && res.err == nil {
			res.err = fmt.Errorf("record session id: %w", err)
		}
	}
	touch(dir)
	sum := sha256.Sum256(spec.request)
	rec := exchange{
		Time:           start.UTC().Format(time.RFC3339),
		Caller:         caller.Type,
		Reviewer:       spec.reviewer,
		Kind:           kindOf(caller.Type, spec.reviewer),
		Model:          res.model,
		InputTokens:    res.inputTokens,
		OutputTokens:   res.outputTokens,
		DurationMS:     cfg.Now().Sub(start).Milliseconds(),
		ExitCode:       res.exitCode,
		Choice:         spec.choice,
		Fallback:       spec.fallback,
		RequestSHA256:  hex.EncodeToString(sum[:]),
		RequestedModel: model,
		ComparisonID:   spec.comparisonID,
	}
	if err := appendExchange(cfg.StateRoot, rec); err != nil && res.err == nil {
		return true, err
	}
	return true, res.err
}

// kindOf names the reviewer kind: a fresh session of the caller's own type,
// or a different agent type.
func kindOf(callerType, reviewer string) string {
	if callerType == reviewer {
		return "same"
	}
	return "different"
}

// recordOwner keeps the caller's process id and start time, so sweep can tell
// when the caller has ended or its process id was reused.
func (cfg Config) recordOwner(dir string) {
	if cfg.OwnerPID == nil {
		return
	}
	pid := cfg.OwnerPID()
	if pid <= 0 {
		return
	}
	_ = writeLine(filepath.Join(dir, pidFile), strconv.Itoa(pid))
	if cfg.StartTime != nil {
		if s := cfg.StartTime(pid); s != "" {
			_ = writeLine(filepath.Join(dir, pidStartFile), s)
		}
	}
}

// End retires the caller's reviewer session, if it has one.
func End(cfg Config, caller Caller) error {
	dir := cfg.callerDir(caller)
	if _, err := os.Stat(dir); errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return cfg.retire(dir)
}

// retire archives a Codex session, leaves a Claude session unresumed, and
// removes the caller's folder. A failed archive keeps the folder marked for
// the next sweep.
func (cfg Config) retire(dir string) error {
	kind := readTrim(filepath.Join(dir, reviewerFile))
	id := readTrim(filepath.Join(dir, idFile))
	if kind == "codex" && id == "" {
		id = recoverCodexID(dir)
		if id != "" {
			_ = writeLine(filepath.Join(dir, idFile), id)
		}
	}
	if kind == "codex" && id != "" {
		if err := archiveCodex(id); err != nil {
			_ = writeLine(filepath.Join(dir, retirePendingFile), "")
			return fmt.Errorf("could not archive Codex session %s: %v; state kept for the next parle sweep", id, err)
		}
	}
	if err := os.RemoveAll(dir); err != nil {
		return fmt.Errorf("remove state folder %s: %w", dir, err)
	}
	if id != "" && cfg.Stdout != nil {
		fmt.Fprintf(cfg.Stdout, "parle: retired %s session %s\n", kind, id)
	}
	return nil
}

// Sweep retires every caller folder that is marked for retirement, whose
// caller process ended or was replaced, or that has no recorded process and
// went unused for longer than hours.
func Sweep(cfg Config, hours int) error {
	entries, err := os.ReadDir(cfg.StateRoot)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read state folder %s: %w", cfg.StateRoot, err)
	}
	var failed int
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		dir := filepath.Join(cfg.StateRoot, e.Name())
		if !cfg.stale(dir, hours) {
			continue
		}
		if err := cfg.retire(dir); err != nil {
			failed++
			if cfg.Stderr != nil {
				fmt.Fprintf(cfg.Stderr, "parle: %v\n", err)
			}
		}
	}
	if failed > 0 {
		return fmt.Errorf("%d session(s) could not be retired; run parle sweep again later", failed)
	}
	return nil
}

func (cfg Config) stale(dir string, hours int) bool {
	if _, err := os.Stat(filepath.Join(dir, retirePendingFile)); err == nil {
		return true
	}
	if pid, err := strconv.Atoi(readTrim(filepath.Join(dir, pidFile))); err == nil && pid > 0 {
		if cfg.Alive != nil && !cfg.Alive(pid) {
			return true
		}
		recorded := readTrim(filepath.Join(dir, pidStartFile))
		if recorded != "" && cfg.StartTime != nil {
			if now := cfg.StartTime(pid); now != "" && now != recorded {
				return true
			}
		}
		return false
	}
	info, err := os.Stat(dir)
	if err != nil {
		return false
	}
	return cfg.Now().Sub(info.ModTime()) > time.Duration(hours)*time.Hour
}

// recoverCodexID reads the thread id from a Codex event log that a failed or
// interrupted ask left behind.
func recoverCodexID(dir string) string {
	data, err := os.ReadFile(filepath.Join(dir, eventsFile))
	if err != nil {
		return ""
	}
	return parseCodexEvents(bytes.NewReader(data)).id
}
