// Package wtindex gives a linked git worktree an index of its own, made
// from the index of another working tree of the same repository.
//
// Prepare copies the other index as a pebble checkpoint into a temporary
// directory under the worktree root and syncs the copy with the worktree's
// files, when few enough files differ and the sync needs no full index of
// many files. Otherwise it returns a pending Build,
// whose Finish builds the index later. Either way the finished index is
// renamed to <worktree>/.codegraph, so a reader never opens one that is not
// complete.
package wtindex

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/seanb4t/codegraph-go/internal/graphstore"
	"github.com/seanb4t/codegraph-go/internal/indexer"
	"github.com/seanb4t/codegraph-go/internal/indexer/gobuild"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

// Limits bound the work Prepare does before it returns, and choose how
// Finish builds the index.
type Limits struct {
	// Foreground is the most changed files Prepare syncs before it
	// returns. It must be at least 1. More changed files leave the build
	// to Finish, and so does a sync that needs a full index of more files
	// than that.
	Foreground int
	// SeededFraction is the largest share of Build.Changed out of
	// Build.Total for which Finish syncs the copied index. Above it,
	// Finish indexes the worktree from scratch.
	SeededFraction float64
}

// DefaultLimits are the limits codegraph serve uses.
var DefaultLimits = Limits{Foreground: 50, SeededFraction: 0.15}

// The reasons a Build is pending.
const (
	ReasonTooManyChanges = "too many files differ from the main checkout's index"
	ReasonConstraint     = "the build constraint of a Go file differs from the main checkout's index"
	// ReasonTooManyToReparse is the reason when the files that depend on a
	// few changes bring the sync of the copy above the limits for a full
	// index.
	ReasonTooManyToReparse = "a sync would reparse too many files of the worktree"
	ReasonMainLocked       = "another codegraph process holds the main checkout's index"
	ReasonMainOutdated     = "the main checkout's index needs a full rebuild"
	ReasonOtherDevice      = "the main checkout's index is on another filesystem"
)

// Build is the outcome of Prepare.
type Build struct {
	// Ready reports that <worktree>/.codegraph exists.
	Ready bool
	// Reason says why the build is pending. It is empty when Ready.
	Reason string
	// Changed and Total count the files that differ from the copied index
	// and the worktree's files. Prepare sets them only when it stopped its
	// sync because more than Limits.Foreground files changed, or because the
	// sync needed a full index of more files than that. A changed build
	// constraint counts as a change of every file. With
	// ReasonTooManyToReparse, Changed counts the files to reparse that the
	// sync knew when it stopped.
	Changed, Total int
	// Warnings holds the warning errors of the build: of the full index of
	// Finish, and of each sync, which can fall back to a full index. Only
	// its error fields are set, and a caller prints them with WarningLines.
	//
	//   - SweepErr names the seed directories under the worktree root that
	//     Prepare found with the name of one and left, and the scratch
	//     directories that an index run of the build left. It is kept apart
	//     from the errors of Prepare and Finish: a caller reads it after
	//     Prepare returned, with a Build also when it returned an error, and
	//     after Finish returned, with an error or without.
	//   - AfterReplaceErr is the error of a step that failed after the new
	//     index was in place, such as the removal of the temporary directory
	//     when another index was already there, and the late error of an
	//     index run of the build. The index is good. A caller reads it after
	//     Prepare returned a ready Build, or after Finish returned nil. A
	//     temporary directory that stays after a Finish that its context
	//     ended is not reported at all.
	//   - PriorGenerationErr is the error of a full index of the build that
	//     could not read the coverage generation of the copied store, which
	//     it replaced. The index is good. A caller reads it after Prepare
	//     returned a ready Build, or after Finish returned nil.
	Warnings indexer.Stats

	worktreeRoot string
	lim          Limits
	dir          *seedDir
	seeded       bool
	// rebuilt reports that Finish indexed the worktree from scratch.
	rebuilt bool
	// stopped is closed when Finish's build has stopped and its
	// temporary directory is placed or gone.
	stopped chan struct{}
}

// Prepare gives the worktree at worktreeRoot an index made from the index
// of the working tree at mainRoot, when that takes at most lim.Foreground
// changed files and no full index of more files than that. It returns a ready Build when <worktree>/.codegraph
// exists, and a pending Build when the index is left to Finish. It never
// changes mainRoot's index. An error means no index will be made, and the
// temporary directory is gone or the error says that it stays. With an error,
// Prepare returns a Build that holds only Warnings, so that the caller can
// report the seed directories that Prepare and its sync found.
func Prepare(ctx context.Context, worktreeRoot, mainRoot string, lim Limits) (*Build, error) {
	if _, err := os.Lstat(filepath.Join(worktreeRoot, indexDirName)); err == nil {
		return &Build{Ready: true, worktreeRoot: worktreeRoot}, nil
	}
	warnings := indexer.Stats{SweepErr: sweep(worktreeRoot)}
	fail := func(err error) (*Build, error) {
		return &Build{worktreeRoot: worktreeRoot, Warnings: warnings}, err
	}
	dir, err := newSeedDir(worktreeRoot)
	if err != nil {
		return fail(err)
	}
	b := &Build{worktreeRoot: worktreeRoot, lim: lim, dir: dir, Warnings: warnings}

	reason, err := b.seed(filepath.Join(mainRoot, indexDirName, storeDirName))
	if err != nil {
		return fail(errors.Join(err, dir.remove()))
	}
	if reason != "" {
		b.Reason = reason
		return b, nil
	}

	stats, err := syncIndex(worktreeRoot, dir.storePath(), indexer.Options{Quiet: true, MaxChanged: lim.Foreground})
	warnings = warnings.JoinWarnings(stats)
	b.Warnings = warnings
	var tooMany *indexer.ErrTooManyChanges
	switch {
	case errors.As(err, &tooMany):
		b.Reason = ReasonTooManyChanges
		switch {
		case tooMany.Constraint:
			b.Reason = ReasonConstraint
		case tooMany.Reparse:
			b.Reason = ReasonTooManyToReparse
		}
		b.Changed, b.Total = tooMany.Changed, tooMany.Total
		return b, nil
	case err != nil:
		return fail(errors.Join(err, dir.remove()))
	}
	if err := b.place(ctx); err != nil {
		return fail(err)
	}
	return b, nil
}

// Cause returns the reason of a pending build for a message, with the number
// of files that changed or that a sync would reparse when that number is the
// reason.
func (b *Build) Cause() string {
	if b.Reason != ReasonTooManyChanges && b.Reason != ReasonTooManyToReparse {
		return b.Reason
	}
	return fmt.Sprintf("%s: %d of %d files", b.Reason, b.Changed, b.Total)
}

// WorktreeRoot is the root of the worktree the index is for.
func (b *Build) WorktreeRoot() string {
	return b.worktreeRoot
}

// seed checkpoints mainStore into the build's directory. It returns the
// reason the copy cannot be used, or "" when it can.
func (b *Build) seed(mainStore string) (string, error) {
	same, err := sameDevice(mainStore, b.worktreeRoot)
	if err != nil {
		return "", err
	}
	if !same {
		return ReasonOtherDevice, nil
	}
	store := b.dir.storePath()
	if err := graphstore.Checkpoint(mainStore, store); err != nil {
		if errors.Is(err, graphstore.ErrStoreLocked) {
			return ReasonMainLocked, nil
		}
		return "", err
	}
	usable, err := seedUsable(store)
	if err != nil {
		return "", err
	}
	if !usable {
		return ReasonMainOutdated, os.RemoveAll(store)
	}
	b.seeded = true
	return "", nil
}

// seedUsable reports whether an incremental sync can use the store at
// storeDir: the store has every record a sync needs, this build's
// schema version, this build's indexer revision and this machine's system.
func seedUsable(storeDir string) (bool, error) {
	full, err := indexer.NeedsFullIndex(storeDir)
	if err != nil || full {
		return false, err
	}
	store, err := graphstore.Open(storeDir)
	if err != nil {
		return false, err
	}
	defer store.Close()
	r, err := store.Snapshot()
	if err != nil {
		return false, err
	}
	defer r.Close()
	meta, err := r.GetMeta()
	if err != nil {
		return false, err
	}
	return schema.IsCurrentSchemaVersion(meta) && schema.IsCurrentExtractorRevision(meta) &&
		schema.IsForPlatform(meta, gobuild.Host().String()), nil
}

// Finish builds a pending index and places it. It syncs the copied index
// when Changed is at most lim.SeededFraction of Total, and
// indexes the worktree from scratch otherwise. It returns ctx's error,
// without placing the index, when ctx ends first. Another index that
// appears at the worktree root first wins, and Finish discards its own.
func (b *Build) Finish(ctx context.Context) error {
	if b.Ready {
		return nil
	}
	b.stopped = make(chan struct{})
	done := make(chan error, 1)
	go func() { done <- b.build() }()
	select {
	case err := <-done:
		defer close(b.stopped)
		if err != nil {
			return errors.Join(err, b.dir.remove())
		}
		return b.place(ctx)
	case <-ctx.Done():
		go func() {
			defer close(b.stopped)
			// The caller has its answer, the error of ctx, so the build
			// error and a directory that stays are not reported. A later
			// Prepare names the directory while the worktree has no index.
			_ = errors.Join(<-done, b.dir.remove())
		}()
		return ctx.Err()
	}
}

func (b *Build) build() error {
	store := b.dir.storePath()
	if b.seeded && float64(b.Changed) <= b.lim.SeededFraction*float64(b.Total) {
		stats, err := syncIndex(b.worktreeRoot, store, indexer.Options{Quiet: true})
		b.Warnings = b.Warnings.JoinWarnings(stats)
		return err
	}
	b.rebuilt = true
	// A full index replaces the copied store in one step, so the copy
	// needs no removal first.
	stats, err := fullIndex(b.worktreeRoot, store, indexer.Options{Quiet: true})
	b.Warnings = b.Warnings.JoinWarnings(stats)
	return err
}

// fullIndex is the full index that build runs. A test replaces it to give
// the build a warning.
var fullIndex = indexer.Run

// syncIndex is the sync that Prepare and a seeded build run on the copied
// index. A test replaces it to choose the result of that sync.
var syncIndex = indexer.Sync

// place moves the build's directory into place, unless ctx has ended. An
// index already at the worktree root counts as placed.
func (b *Build) place(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return errors.Join(err, b.dir.remove())
	}
	if err := place(b.dir, b.worktreeRoot); err != nil {
		var exists *indexExistsError
		if !errors.As(err, &exists) {
			return err
		}
		b.Warnings.AfterReplaceErr = errors.Join(b.Warnings.AfterReplaceErr, exists.removal)
	}
	b.Ready, b.Reason, b.dir = true, "", nil
	return nil
}
