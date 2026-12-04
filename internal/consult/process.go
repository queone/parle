package consult

import (
	"errors"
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
		comm := psField(pid, "comm=")
		if strings.HasPrefix(filepath.Base(comm), "codex") {
			return pid
		}
		next, err := strconv.Atoi(psField(pid, "ppid="))
		if err != nil || next == pid {
			return 0
		}
		pid = next
	}
	return 0
}

// Alive reports whether pid still runs.
func Alive(pid int) bool {
	err := syscall.Kill(pid, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}

// StartTime returns pid's start time as ps reports it, or "" when unknown.
func StartTime(pid int) string {
	return psField(pid, "lstart=")
}

func psField(pid int, field string) string {
	out, err := exec.Command("ps", "-o", field, "-p", strconv.Itoa(pid)).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
