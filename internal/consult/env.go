package consult

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/sys/unix"
)

// The helpers below read Config.Env. A nil Env reads the process with the
// same calls parle always made, so parle itself behaves as before; a set Env
// is the whole environment, which lets tests run side by side.

// getenv returns one variable. In a set Env the last entry for a key wins,
// as it does for a child process.
func (cfg Config) getenv(key string) string {
	if cfg.Env == nil {
		return os.Getenv(key)
	}
	value := ""
	for _, kv := range cfg.Env {
		if k, v, ok := strings.Cut(kv, "="); ok && k == key {
			value = v
		}
	}
	return value
}

// environ returns the environment for a child: nil, so the child inherits
// the process's, or a private copy of Env.
func (cfg Config) environ() []string {
	if cfg.Env == nil {
		return nil
	}
	return slices.Clone(cfg.Env)
}

// tempDir is the system temp folder: $TMPDIR, else /tmp.
func (cfg Config) tempDir() string {
	if cfg.Env == nil {
		return os.TempDir()
	}
	if dir := cfg.getenv("TMPDIR"); dir != "" {
		return dir
	}
	return "/tmp"
}

// lookPath finds an executable as exec.LookPath does. With a set Env it
// searches that PATH and skips a relative entry, which would name another
// place from another folder.
func (cfg Config) lookPath(name string) (string, error) {
	if cfg.Env == nil {
		return exec.LookPath(name)
	}
	if strings.Contains(name, "/") {
		if executable(name) {
			return name, nil
		}
		return "", &exec.Error{Name: name, Err: exec.ErrNotFound}
	}
	for _, dir := range filepath.SplitList(cfg.getenv("PATH")) {
		if !filepath.IsAbs(dir) {
			continue
		}
		if path := filepath.Join(dir, name); executable(path) {
			return path, nil
		}
	}
	return "", &exec.Error{Name: name, Err: exec.ErrNotFound}
}

// onPath reports whether the reviewer CLI can be started.
func (cfg Config) onPath(name string) bool {
	_, err := cfg.lookPath(name)
	return err == nil
}

// executable reports whether path is a file that this user may run, checked
// as exec.LookPath checks it.
func executable(path string) bool {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() {
		return false
	}
	return unix.Faccessat(unix.AT_FDCWD, path, unix.X_OK, unix.AT_EACCESS) == nil
}
