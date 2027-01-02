package indexer

import "fmt"

// A sync holds the results of every file that it reparses until its one
// commit, and a full index does not. So a sync above both of these limits
// leaves its work to a full index. Only a test sets them.
var (
	// fullIndexFiles is the number of files that a sync can always reparse,
	// whatever their share of the repository.
	fullIndexFiles = 1000
	// fullIndexPercent is the share of the source files, in percent, that a
	// sync can always reparse, whatever their number.
	fullIndexPercent = 25
)

// tooLargeForSync reports whether a sync that must reparse that many of the
// source files of the repository leaves the work to a full index.
func tooLargeForSync(reparse, files int) bool {
	return reparse > fullIndexFiles && reparse*100 > fullIndexPercent*files
}

// syncTooLargeError is the errStoreNeedsRebuild of a sync that stopped
// because of tooLargeForSync.
type syncTooLargeError struct{ count ReparseCount }

func (e *syncTooLargeError) Error() string {
	return fmt.Sprintf("%v: %d of %d files to reparse", errStoreNeedsRebuild, e.count.Reparse, e.count.Total)
}

func (e *syncTooLargeError) Unwrap() error { return errStoreNeedsRebuild }

// checkReparse returns the error that stops a sync whose next parse brings
// its count of parsed files to reparse, out of total source files. It
// returns nil when the sync goes on.
func (o Options) checkReparse(reparse, total int) error {
	if !tooLargeForSync(reparse, total) {
		return nil
	}
	return o.needFullIndex(total,
		&ErrTooManyChanges{Changed: reparse, Total: total, Reparse: true},
		&syncTooLargeError{ReparseCount{Reparse: reparse, Total: total}})
}

// needFullIndex returns the error of a sync that needs a full index of that
// many files: refusal for a caller that sets Options.MaxChanged below
// files, and rebuild, which makes Sync run the full index, for each other
// caller.
func (o Options) needFullIndex(files int, refusal *ErrTooManyChanges, rebuild error) error {
	if o.MaxChanged > 0 && files > o.MaxChanged {
		return refusal
	}
	return rebuild
}
