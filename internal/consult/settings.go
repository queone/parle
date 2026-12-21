package consult

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// ReviewerSettings holds what the config file sets for one reviewer type. An
// empty field means that the file leaves it out.
type ReviewerSettings struct {
	Model  string
	Effort string
}

// ConfigPath picks $XDG_CONFIG_HOME/parle/config.json, else
// ~/.config/parle/config.json. A relative $XDG_CONFIG_HOME counts as unset, so
// the working folder never supplies the file.
func ConfigPath(getenv func(string) string, home string) string {
	base := getenv("XDG_CONFIG_HOME")
	if !filepath.IsAbs(base) {
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "parle", "config.json")
}

// LoadReviewers reads the config file at path into settings by reviewer type.
// A missing file sets nothing, and neither does a relative path, which a
// relative home folder gives, since the working folder would supply that file.
// Any fault in the file is an error, so a typo never leaves a setting
// silently unused.
func LoadReviewers(path string) (map[string]ReviewerSettings, error) {
	if !filepath.IsAbs(path) {
		return nil, nil
	}
	var data []byte
	info, err := os.Stat(path)
	switch {
	case err != nil:
	case !info.Mode().IsRegular():
		// Reading a named pipe would wait forever.
		err = fmt.Errorf("%s is not a regular file", path)
	default:
		data, err = os.ReadFile(path)
	}
	if errors.Is(err, fs.ErrNotExist) {
		link := brokenLink(path)
		if link == "" {
			return nil, nil
		}
		return nil, fmt.Errorf("read the config file %s: the target of the link %s is missing; fix or remove the link", path, link)
	}
	if err != nil {
		return nil, fmt.Errorf("read the config file: %w; make it a readable file or remove it", err)
	}
	settings, err := parseReviewers(data)
	if err != nil {
		return nil, fmt.Errorf("config file %s: %w; fix or remove the file", path, err)
	}
	return settings, nil
}

// brokenLink returns the part of a missing path that is a link whose target is
// gone, the path itself or a folder above it, or "" when the path is only absent.
func brokenLink(path string) string {
	for {
		if _, err := os.Lstat(path); err == nil {
			if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
				return path
			}
			return ""
		}
		parent := filepath.Dir(path)
		if parent == path {
			return ""
		}
		path = parent
	}
}

// parseReviewers checks the whole config file, a value that a flag or a
// variable overrides included. The decoder refuses a repeated key.
func parseReviewers(data []byte) (map[string]ReviewerSettings, error) {
	var file map[string]map[string]any
	if err := json.Unmarshal(data, &file); err != nil {
		return nil, err
	}
	if file == nil {
		return nil, errors.New("the file must hold a JSON object")
	}
	settings := map[string]ReviewerSettings{}
	for _, reviewer := range slices.Sorted(maps.Keys(file)) {
		if !ValidReviewer(reviewer) {
			return nil, fmt.Errorf("unknown key %q; use claude or codex", reviewer)
		}
		if file[reviewer] == nil {
			return nil, fmt.Errorf("%s must be an object", reviewer)
		}
		var s ReviewerSettings
		for _, key := range slices.Sorted(maps.Keys(file[reviewer])) {
			name := reviewer + "." + key
			if key != "model" && key != "effort" {
				return nil, fmt.Errorf("unknown key %q; use model or effort", name)
			}
			value, ok := file[reviewer][key].(string)
			if !ok {
				return nil, fmt.Errorf("%s must be a string", name)
			}
			if key == "effort" {
				if !slices.Contains(efforts, value) {
					return nil, fmt.Errorf("%s %q is not %s", name, value, strings.Join(efforts, ", "))
				}
				s.Effort = value
				continue
			}
			if strings.TrimSpace(value) == "" {
				return nil, fmt.Errorf("%s is blank", name)
			}
			if err := CheckModel(value); err != nil {
				return nil, fmt.Errorf("%s: %w", name, err)
			}
			// A session stores its model trimmed, so its first call matches a resume.
			s.Model = strings.TrimSpace(value)
		}
		settings[reviewer] = s
	}
	return settings, nil
}

// effort is the effort of a call to this reviewer type: $PARLE_EFFORT, else
// the config file's value, else DefaultEffort.
func (cfg Config) effort(reviewer string) string {
	if cfg.Effort != "" {
		return cfg.Effort
	}
	if v := cfg.Reviewers[reviewer].Effort; v != "" {
		return v
	}
	return DefaultEffort
}

// defaultModel is the model of a new session of this reviewer type when the
// caller names none: the config file's value, else the built-in one.
func (cfg Config) defaultModel(reviewer string) string {
	if v := cfg.Reviewers[reviewer].Model; v != "" {
		return v
	}
	return DefaultModels[reviewer]
}
