package cli

import (
	"fmt"
	"os"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/seanb4t/codegraph-go/internal/cli/present"
	"github.com/seanb4t/codegraph-go/internal/indexer"
)

// newSyncCmd builds the `codegraph sync` command: the user-facing entry to
// indexer.Sync (INDX-03) — a store-seeded incremental update rather than a
// from-scratch rebuild. Mirrors newIndexCmd exactly: requires .codegraph/
// to already exist (ErrNotInitialized otherwise, directing the user to
// `codegraph init` first), same --quiet/--verbose flags (D-01b).
// runSync is indexer.Sync. A test replaces it to give `sync` and the startup
// sync of `serve` the stats of a sync that left directories and then failed.
var runSync = indexer.Sync

func newSyncCmd() *cobra.Command {
	var quiet, verbose bool
	var workers int

	cmd := &cobra.Command{
		Use:   "sync [path]",
		Short: "Incrementally update the graph from changed files",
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

			// TUI-05/D-07/D-08: same TTY-gated spinner as init.go/index.go,
			// via the shared helper (WR-04 06-REVIEW.md, see
			// progress_cli.go). Stop is deferred so teardown runs even on
			// indexer.Sync error.
			defer startProgress(quiet, "syncing")()

			stats, err := runSync(root, storeDir, indexer.Options{
				Workers: workers,
				Verbose: verbose,
				Quiet:   quiet,
			})
			if err != nil {
				warnSweep(cmd.ErrOrStderr(), stats.SweepErr)
				return err
			}
			warnFullIndex(cmd.ErrOrStderr(), storeDir, stats)
			printSyncSummary(cmd, stats, quiet, verbose)
			return nil
		},
	}

	cmd.Flags().BoolVarP(&quiet, "quiet", "q", false, "suppress progress and summary output")
	cmd.Flags().BoolVarP(&verbose, "verbose", "v", false, "emit per-file/per-pass detail")
	addWorkersFlag(cmd, &workers)

	return cmd
}

// printSyncSummary extends printSummary's default files/nodes/edges/
// duration line with a second, sync-only line (D-01b): files reparsed/
// pruned, nodes/edges removed by pruning, and dependents recomputed purely
// because a symbol they referenced was pruned. Reuses printSummary rather
// than forking a second summary printer — --quiet suppresses both lines
// identically via printSummary's own guard.
func printSyncSummary(cmd *cobra.Command, stats indexer.Stats, quiet, verbose bool) {
	if quiet {
		return
	}
	// Resolved ONCE here and reused for both lines via printSummaryMode
	// (D-11: the dark-background query fires at most once per RunE) —
	// calling the public printSummary would resolve colour a second time.
	mode := resolveColor(cmd)
	printSummaryMode(cmd, mode, stats, quiet, verbose)

	if mode.Styled {
		w := mode.Writer(cmd.OutOrStdout())
		pal := present.NewPalette(mode.Dark)
		fmt.Fprintf(w, "%s%s %s%s %s%s %s%s %s%s\n",
			pal.Label.Render("reparsed="), pal.Count.Render(strconv.Itoa(stats.FilesReparsed)),
			pal.Label.Render("pruned="), pal.Count.Render(strconv.Itoa(stats.FilesPruned)),
			pal.Label.Render("nodesRemoved="), pal.Count.Render(strconv.Itoa(stats.NodesRemoved)),
			pal.Label.Render("edgesRemoved="), pal.Count.Render(strconv.Itoa(stats.EdgesRemoved)),
			pal.Label.Render("dependentsRecomputed="), pal.Count.Render(strconv.Itoa(stats.DependentsRecomputed)),
		)
		return
	}

	fmt.Fprintf(cmd.OutOrStdout(), "reparsed=%d pruned=%d nodesRemoved=%d edgesRemoved=%d dependentsRecomputed=%d\n",
		stats.FilesReparsed, stats.FilesPruned, stats.NodesRemoved, stats.EdgesRemoved, stats.DependentsRecomputed)
}
