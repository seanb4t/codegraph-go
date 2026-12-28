package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/seanb4t/codegraph-go/internal/cli/present"
	"github.com/seanb4t/codegraph-go/internal/query"
)

// newStatusCmd builds `codegraph status` (QRY-09): reports index
// health/counts by scanning the frozen graph (see query.StatusResult's
// doc comment for the full field/key mapping table, D-05).
// The human branch renders D-09's sectioned plain-text layout via
// query.RenderStatusText (CodeGraph Status / Project: / the verbose
// worktree warning when present / Index Statistics: / Nodes by Kind: /
// Edges by Kind: / Files by Language: / the live staleness/reindex
// advisory) — replacing the old terse `backend=… files=… stale=…`
// one-liner. On a real TTY (and NO_COLOR unset), present.RenderStatus
// renders the same content lipgloss-styled instead (TUI-02,
// D-03/D-04/D-05); piped/non-TTY output stays byte-identical to this
// plain path.
// --json emits query.MarshalStatusJSON's StatusResult shape.
// That function body is UNCHANGED by this plan — it is shared with the
// CLI --json contract and the golden test suite (D-16/D-17).
//
// --all-kinds (v0.11.0 Phase 1, D-04) is CLI-ONLY. It densifies
// result.EdgesByKind (the dense-derivation call below) once, before any
// of the three output branches below, so the human, --json and (via
// present.RenderStatus) TTY branches all agree without a density
// parameter reaching any renderer. The MCP `codegraph_status` tool call
// (internal/mcp/tools.go) is argument-less and cannot opt in — it always
// calls query.RenderStatusMarkdown on the raw, undensified Engine.Status
// result, so it emits the sparse form matching this command's flagless
// default (D-05). This plan does not modify internal/mcp/tools.go.
//
// Recorded scope boundary: raising nodesByKind for the same dense
// treatment was considered and deliberately deferred — this milestone's
// D-04 scopes density to edgesByKind only. Not an inconsistency; a
// recorded deferral.
//
// Name rationale: --all-kinds was chosen over --verbose because it names
// what changes (the key set of one breakdown, edgesByKind) rather than
// implying broader chattiness across the whole command.
//
// --skipped is CLI-only too. It adds the list of the source files that the
// index left out. When there is such a file, a line with their number stands
// in the output with and without the flag, and in codegraph_status.
func newStatusCmd() *cobra.Command {
	var path string
	var jsonOut bool
	var allKinds bool
	var skipped bool

	cmd := &cobra.Command{
		Use:   "status",
		Short: "Report index health and counts",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			start, err := resolveStartPath(path)
			if err != nil {
				return err
			}

			eng, closer, err := query.OpenAt(start)
			if err != nil {
				return err
			}
			defer closer.Close()

			result, err := eng.Status(cmd.Context())
			if err != nil {
				return err
			}

			if allKinds {
				result.EdgesByKind = query.DenseEdgesByKind(result)
			}
			if skipped {
				// Status keeps only the counts. This has the list too.
				if result.Skipped, err = eng.SkippedSources(); err != nil {
					return err
				}
			}

			if jsonOut {
				data, err := query.MarshalStatusJSON(result)
				if err != nil {
					return err
				}
				return writeJSONLine(cmd, data)
			}

			mode := resolveColor(cmd)
			if mode.Styled {
				pal, w := present.NewPalette(mode.Dark), mode.Writer(cmd.OutOrStdout())
				if err := present.RenderStatus(result, start, pal, w); err != nil || !skipped {
					return err
				}
				return present.RenderSkipped(result.Skipped, pal, w)
			}

			// RenderStatusText already embeds the verbose worktree warning
			// (from result.WorktreeMismatch, live since plan 02-04) at D-09's
			// structural position — no separate warning print here, which
			// would double it.
			fmt.Fprint(cmd.OutOrStdout(), query.RenderStatusText(result, start))
			if skipped {
				fmt.Fprint(cmd.OutOrStdout(), query.RenderSkippedText(result.Skipped))
			}
			return nil
		},
	}

	cmd.Flags().StringVarP(&path, "path", "p", "", "repo path (default: cwd)")
	cmd.Flags().BoolVarP(&jsonOut, "json", "j", false, "emit JSON output")
	cmd.Flags().BoolVar(&allKinds, "all-kinds", false, "include every RANK_EDGES edge kind in the Edges by Kind breakdown, with explicit zeros")
	cmd.Flags().BoolVar(&skipped, "skipped", false, "list the source files that the index skipped, and count the other skipped paths")

	return cmd
}
