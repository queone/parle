package consult

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// OwnerPID returns the caller's own process: $CLAUDE_PID, else the nearest
// ancestor process named codex, else 0.
func OwnerPID() int {
	if v, err := strconv.Atoi(os.Getenv("CLAUDE_PID")); err == nil && v > 0 {
		return v
	}
	pid := os.Getppid()
	for pid > 1 {
		row := psQuery(pid, "-o", "ppid=", "-o", "comm=")
		parent := row
		if sep := strings.IndexAny(row, " \t"); sep >= 0 {
			parent = row[:sep]
			if strings.HasPrefix(filepath.Base(strings.TrimSpace(row[sep:])), "codex") {
				return pid
			}
		}
		next, err := strconv.Atoi(parent)
		if err != nil || next == pid {
			return 0
		}
		pid = next
	}
	return 0
}

// lockFile takes an exclusive OS lock on path without waiting, creating the
// file when needed. held reports that another open file already holds it.
// The OS drops the lock when its process exits.
func lockFile(path string) (release func(), held bool, _ error) {
	return stepObserver{}.lockFile(path)
}

func (s stepObserver) flock(fd, how int) error {
	s.begin("lock")
	defer s.end()
	return syscall.Flock(fd, how)
}

func (s stepObserver) lockFile(path string) (release func(), held bool, _ error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, false, fmt.Errorf("open lock %s: %w", path, err)
	}
	if err := s.flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, true, nil
		}
		return nil, false, fmt.Errorf("lock %s: %w", path, err)
	}
	return func() {
		_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		f.Close()
	}, false, nil
}

// Alive reports whether pid still runs.
func Alive(pid int) bool {
	err := syscall.Kill(pid, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}

// StartTime returns pid's start time as ps reports it, or "" when unknown.
func StartTime(pid int) string {
	return psQuery(pid, "-o", "lstart=")
}

func psQuery(pid int, fields ...string) string {
	out, err := exec.Command("ps", append(fields, "-p", strconv.Itoa(pid))...).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
