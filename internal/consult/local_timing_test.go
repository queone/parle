package consult

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Record boundaries only while timing. Do the accounting after the call.
type boundary struct {
	name string
	at   time.Time
}

type timings map[string]time.Duration

// Each step owns only its own time, except that the entire reviewer call
// includes the concurrent budget update. Its duration is reported separately.
func splitTiming(start, stop time.Time, events []boundary, ask bool) (timings, error) {
	d := timings{"total": stop.Sub(start)}
	var stack []boundary
	var recorded time.Duration
	previous := start
	for _, event := range events {
		if event.at.Before(previous) || event.at.After(stop) {
			return nil, fmt.Errorf("boundary outside the remaining time: %v", event)
		}
		previous = event.at
		if event.name != "" {
			stack = append(stack, event)
			continue
		}
		if len(stack) == 0 {
			return nil, fmt.Errorf("unmatched end")
		}
		step := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		elapsed := event.at.Sub(step.at)
		d[step.name] += elapsed
		if step.name == "call" {
			if _, seen := d["before"]; seen || !ask || len(stack) != 0 {
				return nil, fmt.Errorf("unexpected reviewer call")
			}
			d["before"], d["after"] = step.at.Sub(start), stop.Sub(event.at)
		} else if len(stack) == 0 {
			recorded += elapsed
		} else if parent := stack[len(stack)-1].name; parent != "call" {
			d[parent] -= elapsed
		}
	}
	_, called := d["call"]
	if len(stack) != 0 || called != ask {
		return nil, fmt.Errorf("missing timing boundary")
	}
	d["local"] = d["total"] - d["call"]
	d["other"] = d["local"] - recorded
	if d["other"] < 0 {
		return nil, fmt.Errorf("negative time remaining")
	}
	return d, nil
}

type localSample struct {
	times [3]timings // first, resumed, end
	owner [2]bool    // one ps lookup per ask
}

func medians(samples []localSample) (result [3]timings, complete int, failures [2]int) {
	var values [3]map[string][]time.Duration
	for i := range values {
		values[i] = make(map[string][]time.Duration)
	}
	for _, s := range samples {
		for i, ok := range s.owner {
			if !ok {
				failures[i]++
			}
		}
		if !s.owner[0] || !s.owner[1] {
			continue
		}
		complete++
		for i, times := range s.times {
			for step, value := range times {
				values[i][step] = append(values[i][step], value)
			}
		}
	}
	for i, series := range values {
		result[i] = timings{}
		for step, v := range series {
			slices.Sort(v)
			mid := len(v) / 2
			value := v[mid]
			if len(v)%2 == 0 {
				value = v[mid-1] + (value-v[mid-1])/2
			}
			result[i][step] = value
		}
	}
	return result, complete, failures
}

func TestLocalTimingSplit(t *testing.T) {
	at := func(n int) time.Time { return time.Unix(int64(n), 0) }
	events := []boundary{
		{"lock", at(1)}, {"", at(2)}, {"capture", at(2)}, {"file mask", at(3)},
		{"", at(5)}, {"lock", at(6)}, {"", at(8)}, {"", at(9)},
		{"call", at(10)}, {"budget", at(11)}, {"", at(14)}, {"", at(20)},
		{"parse", at(21)}, {"", at(23)},
	}
	got, err := splitTiming(at(0), at(25), events, true)
	want := timings{
		"total": 25, "before": 10, "call": 10, "after": 5, "local": 15, "other": 5,
		"lock": 3, "capture": 3, "file mask": 2, "budget": 3, "parse": 2,
	}
	for step := range want {
		want[step] *= time.Second
	}
	if err != nil || !maps.Equal(got, want) {
		t.Fatalf("split = %v, %v, want %v", got, err, want)
	}
	for _, broken := range [][]boundary{nil, events[:13], events[1:], events[8:10], append(slices.Clone(events), events[8:]...)} {
		if _, err := splitTiming(at(0), at(25), broken, true); err == nil {
			t.Fatalf("accepted malformed trace %v", broken)
		}
	}
	if _, err := splitTiming(at(1), at(0), nil, false); err == nil {
		t.Fatal("accepted negative remainder")
	}
	if _, err := splitTiming(at(0), at(25), events, false); err == nil {
		t.Fatal("accepted a reviewer call inside end")
	}
}

func TestLocalTimingMedians(t *testing.T) {
	samples := make([]localSample, 21)
	for i := range samples {
		s := &samples[i]
		s.owner = [2]bool{true, true}
		a := time.Duration(i)
		for j := range s.times {
			s.times[j] = timings{"before": a, "after": a, "local": 2 * a, "lock": 0}
		}
		// Eleven zeroes for each part, but only one zero for their sum.
		s.times[0]["before"] = max(0, a-10)
		s.times[0]["after"] = max(0, 10-a)
		s.times[0]["local"] = s.times[0]["before"] + s.times[0]["after"]
	}
	got, n, missed := medians(samples)
	first := timings{"before": 0, "after": 0, "local": 5, "lock": 0}
	rest := timings{"before": 10, "after": 10, "local": 20, "lock": 0}
	if n != 21 || missed != [2]int{} || !maps.Equal(got[0], first) || !maps.Equal(got[1], rest) || !maps.Equal(got[2], rest) {
		t.Fatalf("medians = %v, complete = %d, failures = %v", got, n, missed)
	}
	samples[0].owner[1] = false
	for i := range samples[0].times {
		samples[0].times[i]["failed only"] = time.Hour
	}
	got, n, missed = medians(samples)
	rest["local"] = 21
	if n != 20 || missed != [2]int{0, 1} || !maps.Equal(got[0], first) || !maps.Equal(got[1], rest) || !maps.Equal(got[2], rest) {
		t.Fatalf("incomplete sample counted: %v, %d, failures = %v", got, n, missed)
	}
}

type localCase struct {
	reviewer string
	file     bool
}

var localCases = []localCase{{"claude", false}, {"claude", true}, {"codex", false}, {"codex", true}}

func (c localCase) String() string {
	if c.file {
		return c.reviewer + "/64KiB"
	}
	return c.reviewer + "/plain"
}

func (c localCase) checkSteps(t testing.TB, phase int, events []boundary) {
	t.Helper()
	var got []string
	for _, e := range events {
		got = append(got, e.name)
	}
	// Check both boundaries. For example, the budget must be fully
	// inside the call or the local total could count it a second time.
	var want []string
	steps := func(names ...string) {
		for _, name := range names {
			want = append(want, name, "")
		}
	}
	steps("lock", "lock")
	if phase == 2 {
		want = append(want, "cleanup")
		if c.reviewer == "codex" {
			steps("version", "archive")
		}
		steps("lock", "lock")
		want = append(want, "")
	} else {
		if c.file {
			want = append(want, "capture")
			steps("lock", "lock", "file mask")
			want = append(want, "")
		}
		steps("request mask", "version")
		want = append(want, "owner", "ps", "", "")
		steps("stage")
		want = append(want, "call", "budget", "", "")
		steps("parse")
		if c.reviewer == "claude" {
			steps("save")
		}
		steps("log", "publish", "cleanup", "cleanup")
	}
	if !slices.Equal(got, want) {
		t.Fatalf("%s phase %d: steps %q, want %q", c, phase, got, want)
	}
}

// Tests advance the measurement clock between calls. The benchmark uses
// time.Now without a gap. A nil clock exercises the default, unobserved path.
func (c localCase) sample(t testing.TB, clock func() time.Time, idle func()) localSample {
	t.Helper()
	e := newFakeEnv(t)
	cfg := e.cfg
	caller := Caller{Type: otherType(c.reviewer), ID: "local-test"}
	t.Setenv("CLAUDE_PID", strconv.Itoa(os.Getpid()))
	cfg.OwnerPID = OwnerPID
	cfg.Stdout, cfg.Stderr = io.Discard, io.Discard
	var sample localSample
	lookups := 0
	cfg.StartTime = func(pid int) string {
		cfg.steps.begin("ps")
		stamp := StartTime(pid)
		cfg.steps.end()
		sample.owner[lookups] = stamp != "" && pid == os.Getpid()
		lookups++
		return stamp
	}
	var files []string
	const name = "sample.txt"
	content := strings.Repeat("a line of text.\n", 4096)
	if c.file {
		if err := os.WriteFile(filepath.Join(e.work, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		files = []string{name}
	}
	events := make([]boundary, 0, 64)
	var out, notes bytes.Buffer
	reads := 0
	if clock != nil {
		cfg.steps.now = clock
		cfg.steps.record = func(name string, at time.Time) {
			events = append(events, boundary{name, at})
		}
	} else {
		cfg.steps.now = func() time.Time { reads++; return time.Now() }
		cfg.Stdout, cfg.Stderr = &out, &notes
	}
	measure := func(phase int, run func() error) {
		t.Helper()
		if clock == nil {
			if err := run(); err != nil {
				t.Fatal(err)
			}
			return
		}
		events = events[:0]
		start := clock()
		err := run()
		stop := clock()
		if err != nil {
			t.Fatal(err)
		}
		c.checkSteps(t, phase, events)
		sample.times[phase], err = splitTiming(start, stop, events, phase < 2)
		if err != nil {
			t.Fatal(err)
		}
	}
	dir := cfg.callerDir(caller)
	var id string
	for i := range 2 {
		answer := e.answer()
		measure(i, func() error {
			return Ask(context.Background(), cfg, caller, c.reviewer, "", e.request, answer, files...)
		})
		data, err := os.ReadFile(answer)
		if err != nil || lookups != i+1 || string(data) != c.reviewer+" answer" {
			t.Fatalf("ask %d: %d lookups, answer %q, %v", i, lookups, data, err)
		}
		current := readTrim(filepath.Join(dir, idFile))
		args, _ := e.call(t, c.reviewer, i)
		if i == 0 {
			id = current
			if id == "" || slices.Contains(args, "--resume") || slices.Contains(args, "resume") ||
				c.reviewer == "claude" && !containsRun(args, "--session-id", id) {
				t.Fatalf("expected new session, got %q, %q", id, args)
			}
		} else if current != id || c.reviewer == "claude" && !containsRun(args, "--resume", id) ||
			c.reviewer == "codex" && !(containsRun(args, "exec", "resume") && containsRun(args, id, "-")) {
			t.Fatalf("did not resume %s: %q, %q", id, current, args)
		}
		seen := e.sawFiles(t, c.reviewer, i)
		if len(seen) != len(files) || c.file && (seen[0] != "files/"+name || e.sawContent(t, c.reviewer, i, seen[0]) != content) {
			t.Fatalf("ask %d saw wrong files or contents: %q", i, seen)
		}
		if clock == nil {
			want := []string{budgetFile, foldersFile, idFile, logFile, pidFile, pinFile, reviewerFile, scratchDir}
			if c.reviewer == "codex" {
				want = append(want, eventsFile)
			}
			if sample.owner[0] || sample.owner[1] {
				want = append(want, pidStartFile)
			}
			checkLocalFiles(t, dir, want...)
			checkLocalFiles(t, cfg.StateRoot, caller.key(), caller.key()+lockSuffix, exchangesFile)
		}
	}
	if idle != nil {
		idle()
	}
	measure(2, func() error { return End(cfg, caller, false) })
	for _, path := range []string{dir, e.out} {
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatalf("expected removal of %s: %v", path, err)
		}
	}
	archived := readTrim(filepath.Join(e.log, "archived"))
	if c.reviewer == "codex" && archived != id || c.reviewer == "claude" && archived != "" {
		t.Fatalf("unexpected archive for %s: %q", c, archived)
	}
	if clock == nil {
		if reads != 0 || strings.Count(notes.String(), "parle: answered by "+c.reviewer) != 2 ||
			strings.Count(notes.String(), "\n") != 4 || strings.Count(out.String(), "\n") != 3 ||
			!strings.Contains(out.String(), "and used 2 asks") {
			t.Fatalf("%d timing reads, stdout %q, stderr %q", reads, &out, &notes)
		}
		checkLocalFiles(t, cfg.StateRoot, caller.key()+lockSuffix, exchangesFile)
		c.checkRecords(t, cfg.StateRoot)
	}
	return sample
}

func checkLocalFiles(t testing.TB, root string, want ...string) {
	t.Helper()
	files, err := os.ReadDir(root)
	var got []string
	for _, f := range files {
		got = append(got, f.Name())
	}
	slices.Sort(want)
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("state in %s: %v, %v, want %v", root, got, err, want)
	}
}

func (c localCase) checkRecords(t testing.TB, root string) {
	t.Helper()
	want := strings.Fields("caller choice cli_version duration_ms effort exit_code input_tokens kind output_tokens request_sha256 requested_model resumed reviewer setup_ms time")
	if c.reviewer == "claude" {
		want = append(want, "model")
	} else {
		want = append(want, "commands", "first_event_ms")
	}
	slices.Sort(want)
	lines := strings.Split(readTrim(filepath.Join(root, exchangesFile)), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected two records, got %d", len(lines))
	}
	for _, line := range lines {
		var record map[string]json.RawMessage
		if err := json.Unmarshal([]byte(line), &record); err != nil || !slices.Equal(slices.Sorted(maps.Keys(record)), want) {
			t.Fatalf("unexpected exchange fields: %s, %v", line, err)
		}
	}
}

func TestLocalExchange(t *testing.T) {
	for _, c := range localCases {
		t.Run(c.String(), func(t *testing.T) {
			var now time.Time
			tick := func() time.Time {
				now = now.Add(time.Millisecond)
				return now
			}
			s := c.sample(t, tick, func() { now = now.Add(time.Hour) })
			// One tick per boundary and one more to return. Four locks,
			// cleanup, and (for Codex only) the probe and archive.
			want := 11 * time.Millisecond
			if c.reviewer == "codex" {
				want += 4 * time.Millisecond
			}
			if d := s.times[2]; d["total"] != want || d["local"] != want {
				t.Fatalf("end after an hour idle: %v, want %s", d, want)
			}
			c.sample(t, nil, nil)
		})
	}
}

func BenchmarkLocalExchange(b *testing.B) {
	for _, c := range localCases {
		b.Run(c.String(), func(b *testing.B) {
			samples := make([]localSample, b.N)
			for i := range samples {
				samples[i] = c.sample(b, time.Now, nil)
			}
			b.StopTimer()
			// Go's automatic rate would include fixture setup and checks.
			b.ReportMetric(0, "ns/op")
			result, n, missed := medians(samples)
			b.Logf("%s samples %d/%d, ps calls %d, failed first/resumed %v", c, n, b.N, 2*b.N, missed)
			if n < 21 || n != b.N {
				b.Log("incomplete: no baseline, use -benchtime=21x with working ps")
				return
			}
			for i, phase := range []string{"first", "resumed", "end"} {
				var line strings.Builder
				for _, step := range slices.Sorted(maps.Keys(result[i])) {
					fmt.Fprintf(&line, " %s=%.6f", step, float64(result[i][step])/float64(time.Millisecond))
				}
				b.Logf("%s ms:%s", phase, line.String())
			}
		})
	}
}
