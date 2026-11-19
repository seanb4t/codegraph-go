package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/seanb4t/codegraph-go/internal/graphstore"
	"github.com/seanb4t/codegraph-go/internal/indexer"
)

// newIndexCmd builds the `codegraph index` command: a deterministic
// from-scratch rebuild against an already-initialized .codegraph/
// (INDX-02). Requires .codegraph/ to already exist — ErrNotInitialized
// otherwise, directing the user to `codegraph init` first (D-01a).
// --force rebuilds without prompting; without --force the user must
// confirm interactively, since a from-scratch rebuild replaces the
// existing store outright rather than layering on top of it. The store
// is replaced only when the rebuild succeeds: a rebuild that fails or
// stops halfway leaves the previous graph in place.
func newIndexCmd() *cobra.Command {
	var force, quiet, verbose bool
	var workers int

	cmd := &cobra.Command{
		Use:   "index [path]",
		Short: "Deterministically rebuild the graph from scratch",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			root, err := targetRoot(args)
			if err != nil {
				return err
			}

			codegraphDir, paths, err := indexDirs(root)
			if err != nil {
				return err
			}
			storeDir := paths.Store
			if _, err := os.Stat(paths.Dir); os.IsNotExist(err) {
				return fmt.Errorf("%w: %s does not exist — run `codegraph init` first", ErrNotInitialized, sanitizePathForDisplay(codegraphDir))
			} else if err != nil {
				return err
			}

			if !force {
				ok, err := confirm(cmd, fmt.Sprintf("Rebuild the graph at %s from scratch?", sanitizePathForDisplay(codegraphDir)))
				if err != nil {
					return err
				}
				if !ok {
					fmt.Fprintln(cmd.OutOrStdout(), "aborted (pass --force to rebuild without confirming)")
					return nil
				}
			}

			// TUI-05/D-07/D-08: same TTY-gated spinner as init.go, via the
			// shared helper (WR-04 06-REVIEW.md, see progress_cli.go). Stop
			// is deferred so teardown runs even on indexer.Run error.
			defer startProgress(quiet, "indexing")()

			// indexer.Run builds the new graph beside the store and puts
			// it in the place of the store only when it succeeds, so this
			// command no longer deletes the store first. Run also reads
			// the prior coverage generation and takes the locks itself.
			stats, err := runFullIndex(root, storeDir, indexer.Options{
				Workers: workers,
				Verbose: verbose,
				Quiet:   quiet,
			})
			if err != nil {
				// The store may be locked after the clean-up ran, so the
				// warning comes before the check for the lock.
				warnSweep(cmd.ErrOrStderr(), stats.SweepErr)
			}
			if errors.Is(err, graphstore.ErrStoreLocked) {
				// Another process holds the store open or writes to it
				// (D-10): name the holder and the two live remedies.
				// `codegraph daemon unlock` is the live verb (Phase 3
				// VERB-04, D-08). The store did not change.
				return fmt.Errorf("%w: another process holds %s open — stop it first with `codegraph daemon stop`, or run `codegraph daemon unlock` once it has exited", err, sanitizePathForDisplay(storeDir))
			}
			if err != nil {
				return err
			}
			warnFullIndex(cmd.ErrOrStderr(), storeDir, stats)
			printSummary(cmd, stats, quiet, verbose)
			return nil
		},
	}

	cmd.Flags().BoolVarP(&force, "force", "f", false, "rebuild without prompting for confirmation")
	cmd.Flags().BoolVarP(&quiet, "quiet", "q", false, "suppress progress and summary output")
	cmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "emit per-file/per-pass detail")
	addWorkersFlag(cmd, &workers)

	return cmd
}

// warnFullIndex prints a warning to w for each problem that a full index met
// and survived, one line for each directory or error that it joined. The
// index is good, so the command succeeds. A full index can also run inside
// sync, which falls back to one.
func warnFullIndex(w io.Writer, storeDir string, stats indexer.Stats) {
	store := sanitizePathForDisplay(storeDir)
	for _, e := range leaves(stats.PriorGenerationErr) {
		// A store that is corrupt or cannot be read: the run could not
		// read its prior coverage generation, so it started again from 0.
		// `--force` is the sanctioned way to repair exactly this case.
		fmt.Fprintf(w, "warning: could not read prior coverage generation from %s (%s); rebuilding with floor 0\n", store, sanitizePathForDisplay(e.Error()))
	}
	warnSweep(w, stats.SweepErr)
	for _, e := range leaves(stats.AfterReplaceErr) {
		fmt.Fprintf(w, "warning: the new index is in place at %s, but a later step failed: %s\n", store, sanitizePathForDisplay(e.Error()))
	}
}

// warnSweep prints one warning to w for each scratch directory that a full
// index left or could not clear. The errors name the directory, so they
// serve a run that failed as well as one that succeeded.
func warnSweep(w io.Writer, sweepErr error) {
	for _, e := range leaves(sweepErr) {
		fmt.Fprintf(w, "warning: %s\n", sanitizePathForDisplay(e.Error()))
	}
}

// leaves returns the errors that err joins with errors.Join, flattened, or
// err itself when it joins nothing. It returns nothing for a nil error. A
// printer uses it to give each error a line of its own, because the
// sanitizer escapes the newline that a joined error holds.
func leaves(err error) []error {
	if err == nil {
		return nil
	}
	wrapper, ok := err.(interface{ Unwrap() []error })
	if !ok || !isJoin(err, wrapper.Unwrap()) {
		return []error{err}
	}
	var out []error
	for _, e := range wrapper.Unwrap() {
		out = append(out, leaves(e)...)
	}
	return out
}

// isJoin reports whether err, which wraps children, is an errors.Join: its
// text is the texts of the children, one on each line. An error that wraps
// several errors with fmt.Errorf prints them in one sentence and is not a
// join. The test never splits a text at a newline, so a newline inside an
// error text cannot make a line of its own.
func isJoin(err error, children []error) bool {
	texts := make([]string, len(children))
	for i, c := range children {
		if c == nil {
			return false
		}
		texts[i] = c.Error()
	}
	return err.Error() == strings.Join(texts, "\n")
}
