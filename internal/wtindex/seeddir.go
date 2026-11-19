package wtindex

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/seanb4t/codegraph-go/internal/scratchdir"
)

const (
	indexDirName = ".codegraph"
	storeDirName = "store"
	seedPrefix   = ".codegraph.seed-"
	lockName     = scratchdir.LockName
)

// ErrIndexExists is returned by place when the root already holds an index.
// The seed directory is gone by then, or, when its removal failed, the
// error that place returns also carries that failure.
var ErrIndexExists = errors.New("wtindex: the worktree already has an index")

// indexExistsError is the error of place for a root that already holds an
// index. It matches ErrIndexExists, and it wraps the error of the removal of
// the seed directory, which is nil when the removal worked.
type indexExistsError struct{ removal error }

func (e *indexExistsError) Error() string { return ErrIndexExists.Error() }

func (e *indexExistsError) Is(target error) bool { return target == ErrIndexExists }

func (e *indexExistsError) Unwrap() error { return e.removal }

// seedDir is a temporary index directory under a worktree root. The build
// holds the lock of its scratch directory for as long as the directory
// exists, so a sweep never removes a build in progress.
type seedDir struct {
	*scratchdir.Dir
}

// newSeedDir creates <root>/.codegraph.seed-<random>/ with its lock held.
// It asks for the .gitignore, because the directory sits in the worktree
// root, where git would otherwise see it.
func newSeedDir(root string) (*seedDir, error) {
	d, err := scratchdir.New(root, seedPrefix, true)
	if err != nil {
		return nil, err
	}
	return &seedDir{d}, nil
}

func (d *seedDir) storePath() string {
	return filepath.Join(d.Path(), storeDirName)
}

// remove deletes the directory, then releases its lock.
func (d *seedDir) remove() error {
	return d.Remove()
}

// sweep looks for the seed directories under root that no build holds. The
// root of a worktree holds the files of the repository, so it removes
// nothing: it returns an error that names each directory that has the name
// of a seed directory and that no live build holds.
func sweep(root string) error {
	return scratchdir.Sweep(root, seedPrefix, scratchdir.SharedParent)
}

// place renames d to <root>/.codegraph. os.Rename refuses a target that is
// an existing directory, so when root already holds an index, place
// removes d and returns an error that matches ErrIndexExists. Any other
// rename failure removes d and returns the error. The error of the removal
// is part of what place returns in both cases.
func place(d *seedDir, root string) error {
	target := filepath.Join(root, indexDirName)
	if err := os.Rename(d.Path(), target); err != nil {
		removeErr := d.remove()
		if _, statErr := os.Lstat(target); statErr == nil {
			return &indexExistsError{removal: removeErr}
		}
		return errors.Join(fmt.Errorf("wtindex: placing the index: %w", err), removeErr)
	}
	os.Remove(filepath.Join(target, lockName))
	return d.Unlock()
}
