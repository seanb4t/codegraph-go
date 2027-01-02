package indexer

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/seanb4t/codegraph-go/internal/indexer/gobuild"
	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
)

// Options configures one Run invocation.
type Options struct {
	// Workers bounds the worker pool of every indexing pass. A value of 0
	// or below means DefaultWorkers().
	Workers int

	// Verbose and Quiet are carried through for the CLI's summary output
	// (Stats already reports Unresolved/Skipped counts regardless of
	// these flags); Run itself does no logging.
	Verbose bool
	Quiet   bool

	// MaxChanged makes Sync return *ErrTooManyChanges, before it writes
	// anything, when more files were added, modified or deleted than it
	// allows. A changed build constraint of a Go file counts as a change of
	// every file. A Sync that must reparse too many files for a sync, and
	// would run a full index of more files than MaxChanged, returns that error
	// too. Zero means no limit. Run ignores it, and so does a Sync that
	// rebuilds a store without the file index.
	MaxChanged int

	// refuseNewerStore makes a full index return a *StoreNewerError for a
	// store with a higher revision than this binary. Sync sets it for
	// the full index that it starts.
	refuseNewerStore bool

	// platform is the platform of the default build. The zero value means
	// the platform of the running binary. Only a test sets another one, so
	// that it does not depend on its machine.
	platform gobuild.Platform
}

// defaultPlatform returns the platform of the default build of a run.
func (o Options) defaultPlatform() gobuild.Platform {
	return cmp.Or(o.platform, gobuild.Host())
}

// ErrTooManyChanges is the error Sync returns when more files changed than
// Options.MaxChanged allows, or when a changed build constraint or too many
// files to reparse need a full index of more files than that. The store is
// unchanged. Match it with errors.As.
type ErrTooManyChanges struct {
	// Changed counts the added, modified and deleted files. It counts every
	// file when Constraint is true. When Reparse is true, it counts the files
	// to reparse that the sync knew when it stopped, so the full count can be
	// higher.
	Changed int
	// Total counts the files discovered in the repository.
	Total int
	// Constraint is true when a changed build constraint of a Go file made
	// the sync count every file as changed. Changed is Total then.
	Constraint bool
	// Reparse is true when the sync had to reparse too many files and would
	// run a full index. Fewer files than Changed can differ then.
	Reparse bool
}

func (e *ErrTooManyChanges) Error() string {
	what := "changed"
	if e.Reparse {
		what = "to reparse"
	}
	return fmt.Sprintf("indexer: %d of %d files %s, more than the sync limit allows", e.Changed, e.Total, what)
}

// Stats summarizes one Run invocation: how many files were discovered, how
// many nodes/edges landed in the committed graph, how many cross-file
// references could not be resolved (D-06a — never silently dropped), how
// many files were skipped outright (parser.ErrSourceTooLarge or a read
// failure, RESEARCH Pitfall 4), and how long the whole run took.
type Stats struct {
	Files      int
	Nodes      int
	Edges      int
	Unresolved int
	Skipped    int
	Duration   time.Duration

	// FilesReparsed, FilesPruned, NodesRemoved, EdgesRemoved, and
	// DependentsRecomputed are Sync-only summary counts (Phase 4 D-01b) —
	// zero-valued for a from-scratch Run. FilesReparsed is the size of the
	// Extract() batch (added ∪ modified ∪ dependent), or every file when the
	// sync ran a full index, which leaves the other counts zero; FilesPruned counts
	// modified+deleted files whose subgraph was pruned via the x/ index;
	// NodesRemoved/EdgesRemoved count the individual n/e records
	// point-deleted during that prune; DependentsRecomputed counts files
	// re-extracted purely because a symbol they referenced was pruned
	// (RESEARCH Pitfall 2), not because their own content changed.
	FilesReparsed        int
	FilesPruned          int
	NodesRemoved         int
	EdgesRemoved         int
	DependentsRecomputed int

	// TooLargeForSync holds the count with which a Sync stopped because it
	// had to reparse too many files (see tooLargeForSync), when the full
	// index that it ran in its place succeeded. It is nil for each other
	// run.
	TooLargeForSync *ReparseCount

	// PriorGenerationErr is the error of a full index that could not read
	// the coverage generation of the store it replaces. The run went on
	// and stamped generation 1. Nil means that the read worked, or that
	// the store was never indexed.
	PriorGenerationErr error

	// AfterReplaceErr is the error of a step of a full index that came
	// after the new store took the place of the old one: the fsync of a
	// parent directory, the release of a lock, or the removal of the
	// scratch directory. The run succeeded and the store holds the new
	// graph, so this error does not fail the run. Nil means that every
	// such step worked.
	AfterReplaceErr error

	// SweepErr is the error of the clean-up of the scratch directories that
	// an earlier run may have left, which a full index does before it
	// builds. It names each directory that stays. In a real .codegraph
	// directory the full index removes a leftover, so a directory there
	// stays only when it could not be removed. Anywhere else, such as beside
	// a store that a link moved, a full index removes nothing and names each
	// directory that has the name of a scratch directory and that no live
	// process holds. The run goes on either way, because a leftover does not
	// change the store. A run that fails after the clean-up returns the
	// stats with SweepErr set, so a command can report it as well. Nil means
	// that nothing stays.
	SweepErr error
}

// ReparseCount is the number of files that a sync had to reparse when it
// stopped, out of the Total source files of the repository. The sync does
// not look for more files after it stops, so Reparse can be lower than the
// number that the whole sync needs.
type ReparseCount struct {
	Reparse, Total int
}

// Run is a full index of the repository at repoRoot into the store at
// storeDir. It builds the new graph in a scratch directory beside the
// store and puts it in the place of the store in one atomic step, so a
// run that fails or stops halfway leaves the store as it was. See run for
// the steps.
func Run(repoRoot, storeDir string, opts Options) (Stats, error) {
	return run(context.Background(), repoRoot, storeDir, opts)
}

// internalError returns the first extraction failure that is a defect of
// the indexer rather than of the source file, such as a provisional id
// that Finalize could not rewrite. A file that does not parse is skipped
// and counted; a file the indexer mishandles fails the run, so the
// defect is seen.
func internalError(results []goextract.FileResult) error {
	for _, r := range results {
		if r.Err != nil && errors.Is(r.Err, goextract.ErrInternal) {
			return fmt.Errorf("extract %s: %w", r.RelPath, r.Err)
		}
	}
	return nil
}
