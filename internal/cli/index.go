package cli

import (
	"errors"
	"fmt"
	"io"
	"os"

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
			stats, err := runAndClearPending(runFullIndex, root, paths, indexer.Options{
				Workers: workers,
				Verbose: verbose,
				Quiet:   quiet,
			}, cmd.ErrOrStderr())
			// The store may be locked after the clean-up ran, so the
			// warnings come before the check for the lock.
			warnFullIndex(cmd.ErrOrStderr(), storeDir, stats, err)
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

// warnFullIndex prints a warning to w for each line that WarningLines returns
// for a full index: the problems that it met and survived, one line for each
// directory or error. runErr is the error of the run. When the run failed,
// only the clean-up lines print. The command calls it once, before it
// handles the error of the run. A full index can also run inside sync, which
// falls back to one. The lines go through the display sanitizer.
func warnFullIndex(w io.Writer, storeDir string, stats indexer.Stats, runErr error) {
	for _, line := range stats.WarningLines(storeDir, runErr != nil) {
		fmt.Fprintf(w, "warning: %s\n", sanitizePathForDisplay(line))
	}
}
