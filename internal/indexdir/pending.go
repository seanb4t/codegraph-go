package indexdir

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/seanb4t/codegraph-go/internal/nofollow"
)

// PendingName is the file in the .codegraph directory that marks the index
// as stale. Daemons of released versions write this name, so it cannot
// change.
const PendingName = ".sync-pending"

// TouchPending marks the index in dir, a resolved .codegraph directory, as
// stale. It creates the mark or sets its modification time to now. A mark
// that is a symbolic link gives a *nofollow.SymlinkError.
func TouchPending(dir string) error {
	return nofollow.WriteFile(filepath.Join(dir, PendingName), nil, 0o644)
}

// PendingMark is the stale mark of an index as ReadPending found it, or its
// absence.
type PendingMark struct {
	path string
	info fs.FileInfo
	err  error
}

// ReadPending reads the stale mark of the index in dir, a resolved
// .codegraph directory. Call it before a sync or a full index, and Clear
// after its success. Clear returns the error of a read that failed.
func ReadPending(dir string) PendingMark {
	path := filepath.Join(dir, PendingName)
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		err = nil
	}
	return PendingMark{path: path, info: info, err: err}
}

// Clear removes the mark that ReadPending found. It leaves a mark that was
// created, touched or replaced since then: a daemon does that for a file
// change, and the run between ReadPending and Clear can have missed that
// change. A mark that is a symbolic link is removed, and its target is not
// touched.
func (m PendingMark) Clear() error {
	if m.err != nil || m.info == nil {
		return m.err
	}
	now, err := os.Lstat(m.path)
	if err == nil && os.SameFile(m.info, now) && m.info.ModTime().Equal(now.ModTime()) {
		err = os.Remove(m.path)
	}
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}
