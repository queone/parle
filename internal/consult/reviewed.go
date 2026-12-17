package consult

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
)

// The copies that a delivered ask -d keeps sit in the caller's state folder:
// reviewedIndex names each path, and reviewedFiles holds one masked copy for
// each path that was on disk. reviewedOpen is the next record while parle
// writes it. reviewedStale is a file that marks the kept copies as out of
// date: it is there from the start of an ask -d whose reviewer could answer,
// until that ask's copies have taken the record's place.
const (
	reviewedDir     = "reviewed"
	reviewedOpen    = reviewedDir + ".new"
	reviewedStale   = reviewedDir + ".stale"
	reviewedIndex   = "index.json"
	reviewedFiles   = "files"
	reviewedVersion = 1
	// fullHint ends each error of an ask that cannot use the kept copies. It
	// names both commands that send the full diff, each with its base.
	fullHint = "run parle ask -d --full to send the full diff against the base of this exchange's earlier ask -d, " +
		"or against the last commit when parle cannot use that base; " +
		"or run parle ask -d -b REV to send it against the commit REV"
)

// reviewedSnap is what one ask -d compared: the working tree, the base, and each
// path that went into its diff, as the reviewer got it.
type reviewedSnap struct {
	// top is the working tree's top folder in its physical form.
	top string
	// base is the commit that the files were compared with; "" is the empty
	// tree of a repository with no commit.
	base  string
	paths []reviewedCopy
}

// reviewedCopy is one path of a diff. mode is "" when the diff showed the
// file's removal; data is the masked copy of the file on disk otherwise.
type reviewedCopy struct {
	path, mode string
	data       []byte
}

// reviewedState is the record of the copies that the caller's last delivered
// ask -d kept. A later ask -d compares each of its paths with the kept copy
// and every other path with Base.
type reviewedState struct {
	Version int            `json:"version"`
	Top     []byte         `json:"top"`
	Base    string         `json:"base"`
	Paths   []reviewedPath `json:"paths"`

	dir    string
	byPath map[string]reviewedPath
	// data holds each kept copy by path, once verify has read it.
	data map[string][]byte
}

// reviewedPath is one kept path. JSON holds Path as base64, since a path
// need not be valid UTF-8. Mode, File, Size, and Sum are empty for a removed
// file; Size and Sum are those of the kept copy.
type reviewedPath struct {
	Path []byte `json:"path"`
	Mode string `json:"mode,omitempty"`
	File string `json:"file,omitempty"`
	Size int64  `json:"size,omitempty"`
	Sum  string `json:"sha256,omitempty"`
}

func reviewedSum(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// validRecordBase reports whether a record names a working tree, and a base
// that is safe to hand to git: a commit ID, or "" for the empty tree.
func validRecordBase(top []byte, base string) bool {
	id, err := hex.DecodeString(base)
	return len(top) != 0 && err == nil && (len(id) == 0 || len(id) == 20 || len(id) == 32)
}

// recordBase is the base in an exchange's kept record: the working tree's top
// folder in its physical form, and the commit that its files were compared
// with, where "" is the empty tree of a repository with no commit.
type recordBase struct{ top, commit string }

// loadRecordBase reads the base in the caller's kept record, for an ask -d
// --full that names no base. It returns nil when the exchange has no record
// or the record cannot be read, so that the ask compares with the last commit
// and never waits or stops here. It reads the record's version, working tree,
// and base, and no path or copy.
//
// The mark of openReviewed does not count: it is about the copies. A record
// is replaced whole, so one that can be read holds a base that a delivered
// ask -d of this exchange used.
func loadRecordBase(callerDir string) *recordBase {
	// A pipe in the record's place must not hold the ask.
	f, err := os.OpenFile(filepath.Join(callerDir, reviewedDir, reviewedIndex), os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil
	}
	defer f.Close()
	if info, err := f.Stat(); err != nil || !info.Mode().IsRegular() {
		return nil
	}
	data, err := io.ReadAll(f)
	if err != nil {
		return nil
	}
	var s struct {
		Version int    `json:"version"`
		Top     []byte `json:"top"`
		Base    string `json:"base"`
	}
	if json.Unmarshal(data, &s) != nil || s.Version != reviewedVersion || !validRecordBase(s.Top, s.Base) {
		return nil
	}
	return &recordBase{top: string(s.Top), commit: s.Base}
}

// loadReviewed reads the copies that the caller's last delivered ask -d kept.
// It returns nil when the exchange holds none. An error names --full, which
// sends the full diff and keeps new copies. Every kept copy must be there in
// its recorded size; verify checks the bytes of each one.
func loadReviewed(callerDir string) (*reviewedState, error) {
	dir := filepath.Join(callerDir, reviewedDir)
	if _, err := os.Lstat(filepath.Join(callerDir, reviewedStale)); !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("an earlier ask -d did not finish keeping its copies in %s, so the reviewer may have seen more than they hold; %s",
			showPath(dir), fullHint)
	}
	if _, err := os.Lstat(dir); errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	bad := func(why any) (*reviewedState, error) {
		return nil, fmt.Errorf("cannot read the copies that the last ask -d kept in %s: %v; %s", showPath(dir), why, fullHint)
	}
	data, err := os.ReadFile(filepath.Join(dir, reviewedIndex))
	if err != nil {
		return bad(cause(err))
	}
	s := &reviewedState{dir: dir, byPath: map[string]reviewedPath{}}
	if err := json.Unmarshal(data, s); err != nil {
		return bad("the record is damaged")
	}
	if s.Version != reviewedVersion {
		return bad(fmt.Sprintf("the record has version %d, and this parle reads version %d", s.Version, reviewedVersion))
	}
	if !validRecordBase(s.Top, s.Base) {
		return bad("the record is damaged")
	}
	for _, p := range s.Paths {
		_, twice := s.byPath[string(p.Path)]
		removed := p.Mode == "" && p.File == "" && p.Size == 0 && p.Sum == ""
		kept := (p.Mode == modeFile || p.Mode == modeExec) && p.File != "" && p.File == filepath.Base(p.File) && p.Size >= 0 && len(p.Sum) == sha256.Size*2
		if _, err := strconv.ParseUint(p.File, 10, 32); kept && err != nil {
			kept = false
		}
		if len(p.Path) == 0 || twice || (!removed && !kept) {
			return bad("the record is damaged")
		}
		if kept {
			if info, err := os.Lstat(filepath.Join(dir, reviewedFiles, p.File)); err != nil || !info.Mode().IsRegular() || info.Size() != p.Size {
				return bad("a kept copy is missing or changed")
			}
		}
		s.byPath[string(p.Path)] = p
	}
	return s, nil
}

// verify reads every kept copy and checks its size and SHA-256, whatever the
// working tree holds at its path now, so no diff is built on a record with a
// missing or changed copy. It counts each copy once as source data that the
// diff read, and reads no more of a copy than its recorded size and one byte.
func (s *reviewedState) verify(budget *sourceBudget) error {
	s.data = map[string][]byte{}
	for _, p := range s.Paths {
		if p.File == "" {
			continue
		}
		if p.Size > budget.remaining {
			return budget.exceeded()
		}
		var data []byte
		f, err := os.Open(filepath.Join(s.dir, reviewedFiles, p.File))
		if err == nil {
			data, err = io.ReadAll(io.LimitReader(f, p.Size+1))
			f.Close()
		}
		if err == nil && (int64(len(data)) != p.Size || reviewedSum(data) != p.Sum) {
			err = errors.New("a kept copy is missing or changed")
		}
		if err != nil {
			return fmt.Errorf("cannot read the copies that the last ask -d kept in %s: %s; %s", showPath(s.dir), cause(err), fullHint)
		}
		budget.remaining -= p.Size
		s.data[string(p.Path)] = data
	}
	return nil
}

// openReviewed marks the caller's kept copies as out of date before a
// reviewer gets a diff that they do not hold. The mark stays until the ask's
// own copies have taken their place, so an ask that ends between the
// reviewer's answer and the end of that save makes the next ask -d stop, not
// compare with copies that the reviewer has moved past. opened is false when
// there is nothing to mark, or when an earlier ask left the mark.
func openReviewed(callerDir string) (opened bool, _ error) {
	if _, err := os.Lstat(filepath.Join(callerDir, reviewedDir)); errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	f, err := os.OpenFile(filepath.Join(callerDir, reviewedStale), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, fs.ErrExist) {
		return false, nil
	}
	if err == nil {
		err = f.Close()
	}
	if err != nil {
		return false, fmt.Errorf("mark the kept copies in %s as out of date: %w", showPath(filepath.Join(callerDir, reviewedDir)), err)
	}
	return true, nil
}

// saveReviewed keeps what a delivered ask -d compared. With prior, the ask
// compared with the kept copies: its paths replace theirs, and every other
// kept path stays. Without, the ask sent the full diff, and its paths replace
// the whole record. The new record is complete before it takes the old one's
// place. Only then does the mark of openReviewed go, and no earlier step
// touches it, so a save that fails or ends at any step leaves the older
// copies marked as out of date.
func saveReviewed(callerDir string, prior *reviewedState, snap *reviewedSnap) error {
	dir, next := filepath.Join(callerDir, reviewedDir), filepath.Join(callerDir, reviewedOpen)
	if err := os.RemoveAll(next); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(next, reviewedFiles), 0o700); err != nil {
		return err
	}
	state := reviewedState{Version: reviewedVersion, Top: []byte(snap.top), Base: snap.base}
	file := func() string { return strconv.Itoa(len(state.Paths)) }
	if prior != nil {
		state.Top, state.Base = prior.Top, prior.Base
		again := map[string]bool{}
		for _, c := range snap.paths {
			again[c.path] = true
		}
		for _, p := range prior.Paths {
			if again[string(p.Path)] {
				continue
			}
			if p.File != "" {
				// The bytes are the ones that verify checked, not a new read.
				p.File = file()
				if err := os.WriteFile(filepath.Join(next, reviewedFiles, p.File), prior.data[string(p.Path)], 0o600); err != nil {
					return err
				}
			}
			state.Paths = append(state.Paths, p)
		}
	}
	for _, c := range snap.paths {
		p := reviewedPath{Path: []byte(c.path), Mode: c.mode}
		if c.mode != "" {
			p.File, p.Size, p.Sum = file(), int64(len(c.data)), reviewedSum(c.data)
			if err := os.WriteFile(filepath.Join(next, reviewedFiles, p.File), c.data, 0o600); err != nil {
				return err
			}
		}
		state.Paths = append(state.Paths, p)
	}
	data, err := json.Marshal(state)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(next, reviewedIndex), append(data, '\n'), 0o600); err != nil {
		return err
	}
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	if err := os.Rename(next, dir); err != nil {
		return err
	}
	if err := os.Remove(filepath.Join(callerDir, reviewedStale)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// keepReviewed saves the copies of a delivered ask -d that compared a working
// tree. A save that fails stops no ask. It leaves the kept copies marked as
// out of date when the caller has any, so the next ask -d stops and names
// --full; with no kept copies, the next ask -d sends the full diff.
func (cfg Config) keepReviewed(callerDir string, prior *reviewedState, built *review) {
	if built == nil || built.snap == nil {
		return
	}
	cfg.hookAt("keep-reviewed", callerDir)
	if err := saveReviewed(callerDir, prior, built.snap); err != nil {
		cfg.note("parle: could not keep the reviewed copies in %s: %s; the next ask -d sends the full diff, or stops and names --full\n",
			showPath(filepath.Join(callerDir, reviewedDir)), cause(err))
	}
}
