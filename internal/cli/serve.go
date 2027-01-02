package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/spf13/cobra"

	"github.com/seanb4t/codegraph-go/internal/cli/present"
	"github.com/seanb4t/codegraph-go/internal/daemon"
	"github.com/seanb4t/codegraph-go/internal/gitmeta"
	"github.com/seanb4t/codegraph-go/internal/graphstore"
	"github.com/seanb4t/codegraph-go/internal/indexdir"
	"github.com/seanb4t/codegraph-go/internal/indexer"
	"github.com/seanb4t/codegraph-go/internal/mcp"
	"github.com/seanb4t/codegraph-go/internal/query"
	"github.com/seanb4t/codegraph-go/internal/watch"
	"github.com/seanb4t/codegraph-go/internal/wtindex"
)

// codegraphMCPToolsEnv is the operator NARROWING filter (D-08a, MCP-02): a
// comma-separated list of companion tool names. All eight tools register by
// default; setting this variable narrows the surface to the companions it
// names, plus the always-visible codegraph_explore. Setting it to the empty
// string narrows to codegraph_explore alone.
//
// Read with os.LookupEnv, never os.Getenv — see mcp.ResolveCompanions for
// why "unset" and "set to empty" must answer differently here.
const codegraphMCPToolsEnv = "CODEGRAPH_MCP_TOOLS"

// serveServerPaths resolves the server's roots from start, the caller's
// actual starting directory, which BuildServer receives separately as its
// startPath (CR-01). indexRoot holds the .codegraph directory the startup
// sync and the watcher work on. confineRoot is BuildServer's repoPath, the
// tree a tool call's "path" must stay inside (CR-02). Both are the found
// directory when the upward walk finds the index; when a linked worktree
// borrows its main worktree's index, indexRoot is the main worktree
// and confineRoot is the linked worktree's own root, which still contains
// start. With no index, both are start itself and hasIndex is false
// (MCP-03).
//
// WR-01 (02-REVIEW-2.md): extracted so a test can pin THIS function's
// actual output — the derivation newServeCmd's RunE really performs —
// rather than a hand-built replica living only inside a test file, which
// proves nothing about whether serve.go itself still passes the caller's
// start path through to BuildServer. The re-review reintroduced CR-01 at
// its root cause (BuildServer(hasIndex, allowlist, repoPath, repoPath))
// and the entire suite, golden corpus included, stayed green — because
// nothing exercised serve.go's own wiring. See serve_test.go.
func serveServerPaths(start string) (indexRoot, confineRoot string, hasIndex bool, err error) {
	r, resolveErr := query.ResolveIndex(start)
	switch {
	case resolveErr == nil:
		return r.IndexRoot, r.ConfineRoot, true, nil
	case errors.Is(resolveErr, query.ErrNotInitialized):
		return start, start, false, nil
	default:
		return "", "", false, resolveErr
	}
}

// serveReconcile syncs the index of indexRoot before the server answers its
// first tool call, so the graph includes changes made while no watcher ran.
// It syncs the store path that indexdir.Resolve returns, because a full
// index refuses a store path that is a symbolic link. A store that another
// codegraph process holds is not an error: serveReconcile writes one stderr
// line and returns nil, and that process brings the graph up to date. A
// store that a newer codegraph wrote is not an error either:
// serveReconcile writes one stderr line and returns nil, and the server
// answers from the store as it is. Every other error is returned. A sync that
// ran a full index because it had to reparse too many files gives one stderr
// line too.
func serveReconcile(indexRoot string, stderr io.Writer) error {
	paths, err := indexdir.Resolve(indexRoot)
	if err != nil {
		return err
	}
	stats, err := runAndClearPending(runSync, indexRoot, paths, indexer.Options{Quiet: true}, stderr)
	// The store may be locked after the clean-up ran, so the warnings come
	// before the check for the lock.
	warnFullIndex(stderr, paths.Store, stats, err)
	if err == nil {
		printFullIndexLine(stderr, stats)
		return nil
	}
	switch {
	case errors.Is(err, graphstore.ErrStoreLocked):
		fmt.Fprintf(stderr,
			"codegraph serve: startup reconcile skipped — the graph store is locked by another codegraph process (likely an in-flight sync; the graph will refresh shortly): %v\n", err)
	case errors.Is(err, indexer.ErrStoreNewer):
		fmt.Fprintf(stderr, "codegraph serve: startup reconcile skipped — %v\n", err)
	default:
		return err
	}
	return nil
}

// codegraphNoWorktreeIndexEnv turns the worktree index off when it is set
// to exactly "1", like the --no-worktree-index flag.
const codegraphNoWorktreeIndexEnv = "CODEGRAPH_NO_WORKTREE_INDEX"

// worktreeIndexOff reports whether the flag or the environment turns the
// worktree index off.
func worktreeIndexOff(flag bool) bool {
	return flag || os.Getenv(codegraphNoWorktreeIndexEnv) == "1"
}

// servePrepareIndex resolves the server's roots as serveServerPaths does.
// When start is in a git worktree that borrows another working tree's
// index, and optOut is false, it first gives the worktree an index of its
// own with wtindex.Prepare and resolves the roots again. A build that
// Prepare leaves pending is returned for serveWatchStart to finish, and
// the roots stay borrowed meanwhile. When Prepare fails, one stderr line
// says why, one warning line follows for each seed directory that it found
// and did not remove, and the roots stay borrowed.
func servePrepareIndex(ctx context.Context, start string, optOut bool, lim wtindex.Limits, stderr io.Writer) (indexRoot, confineRoot string, hasIndex bool, pending *wtindex.Build, err error) {
	indexRoot, confineRoot, hasIndex, err = serveServerPaths(start)
	if err != nil || !hasIndex || optOut {
		return indexRoot, confineRoot, hasIndex, nil, err
	}
	m := gitmeta.DetectIndexMismatch(ctx, start, indexRoot)
	if m == nil {
		return indexRoot, confineRoot, hasIndex, nil, nil
	}
	b, prepErr := wtindex.Prepare(ctx, m.WorktreeRoot, indexRoot, lim)
	if prepErr != nil {
		var sweepErr error
		if b != nil {
			sweepErr = b.Warnings.SweepErr
		}
		warnWorktreeFailure(stderr, m.WorktreeRoot, indexRoot, prepErr, sweepErr)
		return indexRoot, confineRoot, hasIndex, nil, nil
	}
	if !b.Ready {
		return indexRoot, confineRoot, hasIndex, b, nil
	}
	warnWorktreeBuild(stderr, b)
	indexRoot, confineRoot, hasIndex, err = serveServerPaths(start)
	return indexRoot, confineRoot, hasIndex, nil, err
}

// warnWorktreeFailure prints a line that says why no index was made for the
// worktree at worktree, and that the index in using stays in use: one line
// for each error that err joins. The paths and the text of the error go
// through the display sanitizer. Then it prints one warning for each seed
// directory that Prepare found and did not remove (sweepErr).
func warnWorktreeFailure(stderr io.Writer, worktree, using string, err, sweepErr error) {
	for _, e := range indexer.Leaves(err) {
		fmt.Fprintf(stderr, "codegraph serve: could not make an index for the worktree %s, using the index in %s: %s\n",
			sanitizePathForDisplay(worktree), sanitizePathForDisplay(using), sanitizePathForDisplay(e.Error()))
	}
	warnFullIndex(stderr, filepath.Join(worktree, indexdir.Name, indexdir.StoreName), indexer.Stats{SweepErr: sweepErr}, err)
}

// warnWorktreeBuild prints the warnings of a worktree index that is in
// place: the directories that Prepare left, and the failed steps after the
// index was in place. A pending build prints them after Finish, so a
// warning appears once.
func warnWorktreeBuild(stderr io.Writer, b *wtindex.Build) {
	store := filepath.Join(b.WorktreeRoot(), indexdir.Name, indexdir.StoreName)
	warnFullIndex(stderr, store, b.Warnings, nil)
}

// watchRetryInterval is the base cadence (before jitter) serveWatchStart's
// background goroutine waits between daemon.RunWithRetry's ErrLockLive
// retries (D-14/WATCH-04) — a slow-enough cadence to avoid needlessly
// hammering a live lock holder, fast enough that a session converges to
// sole-writer status well within a typical human interaction window once the
// holder exits. Jitter is applied inside daemon.RunWithRetry itself.
const watchRetryInterval = 30 * time.Second

// runDaemonWithRetry is daemon.RunWithRetry. A test replaces it to make
// the watcher of serveWatchStart stop with a chosen error.
var runDaemonWithRetry = daemon.RunWithRetry

// serveWatchStart is WATCH-02's off-handshake-path seam (D-06/D-08),
// mirroring serveServerPaths's WR-01 precedent above: extracted so a test
// can pin THIS function's actual behavior — the watcher startup newServeCmd's
// RunE genuinely defers — rather than a hand-built replica living only in a
// test file. It spawns exactly one goroutine and returns (cancel, done)
// BEFORE that goroutine performs any of daemon.New, the watch-policy check
// (inside daemon.Run), lock acquisition, or watch.Open's recursive fsnotify
// walk. Moving any of that work back above this function's goroutine
// boundary — the literal WATCH-02 regression — is the exact mutation
// TestServeWatchStartDeferred (serve_test.go) must catch.
//
// A no-op (cancel, already-closed done) pair is returned when !hasIndex
// (MCP-03: no watcher, but RunE's control flow stays uniform — the caller
// always defers cancel()/<-done unconditionally). hasIndex is a
// startup-time snapshot (IN-09, deliberate): an index created mid-session
// (`codegraph init` while serve is running) is served live by per-call
// query resolution but does NOT retroactively start the watcher —
// auto-sync begins on the next serve --mcp session, and the D-04a
// stale/mtime fallback keeps staleness observable meanwhile.
//
// pending, when non-nil, is a worktree index that servePrepareIndex left
// to build in the background. The goroutine finishes it before daemon.New,
// with a stderr line when the build starts and one when the index is
// ready, and then watches the worktree instead of repoPath. When the build
// fails, the goroutine says why on stderr and starts no watcher.
//
// onWatchWorkStart, when non-nil, is invoked at the very start of the
// goroutine's real work, before daemon.New runs — a test-only control seam
// mirroring daemon.Daemon's onSyncStart convention (internal/daemon/daemon.go
// lines 67-75), letting a test deterministically observe "the goroutine's
// real work has started" without a sleep/timeout race. Production callers
// pass nil.
func serveWatchStart(
	repoPath string,
	hasIndex bool,
	pending *wtindex.Build,
	noWatch bool,
	forceWatch bool,
	opts indexer.Options,
	stderr io.Writer,
	onWatchWorkStart func(),
) (cancel func(), done <-chan struct{}) {
	if !hasIndex {
		noop := make(chan struct{})
		close(noop)
		return func() {}, noop
	}

	watchCtx, cancelWatch := context.WithCancel(context.Background())
	watchDone := make(chan struct{})

	go func() {
		defer close(watchDone)

		if onWatchWorkStart != nil {
			onWatchWorkStart()
		}

		if pending != nil {
			fmt.Fprintf(stderr, "codegraph serve: building an index for the worktree %s in the background (%s)\n", pending.WorktreeRoot(), pending.Cause())
			if err := pending.Finish(watchCtx); err != nil {
				if !errors.Is(err, context.Canceled) {
					warnWorktreeFailure(stderr, pending.WorktreeRoot(), repoPath, err, pending.Warnings.SweepErr)
				}
				return
			}
			fmt.Fprintf(stderr, "codegraph serve: the index for the worktree %s is ready\n", pending.WorktreeRoot())
			warnWorktreeBuild(stderr, pending)
			repoPath = pending.WorktreeRoot()
		}

		probe := watch.Probe{NoWatch: noWatch, ForceWatch: forceWatch}

		d, err := daemon.New(repoPath, opts, daemon.WithProbe(probe))
		if err != nil {
			fmt.Fprintf(stderr, "codegraph serve: watcher: %v\n", err)
			return
		}

		logOnce := sync.OnceFunc(func() {
			fmt.Fprintln(stderr, "codegraph serve: a daemon is already running, deferring to it")
		})

		runErr := runDaemonWithRetry(watchCtx, d, watchRetryInterval, logOnce)
		var de *watch.DisabledError
		switch {
		case runErr == nil, errors.Is(runErr, context.Canceled):
			// Clean shutdown (RunE returned and cancelled watchCtx) — either
			// mid-watch (d.Run returns nil on ctx.Done()) or mid-retry-sleep
			// (RunWithRetry returns ctx.Err()). Neither is an error worth
			// surfacing.
		case errors.As(runErr, &de):
			// D-12/D-13: the documented disabled message, stderr-only
			// (model-invisible). Its exact wording is a fixed contract,
			// asserted by serve_test.go — do not "improve" it here.
			// Terminal — no retry: policy doesn't change
			// mid-session (Pitfall 2: --no-watch must still print this).
			// IN-05: the reason is extracted from the typed error
			// daemon.Run returned — the exact string its own policy gate
			// saw — never re-derived with a fresh WatchDisabledReason call
			// that could desynchronize.
			// IN-02 (round 5): the case itself is gated on errors.As, not
			// errors.Is(watch.ErrWatchDisabled) — symmetric with
			// cli/daemon.go — so a bare or fmt.Errorf-wrapped sentinel from
			// some future producer falls through to default (which renders
			// DisabledError.Error()'s reason-embedding text via %v) instead
			// of printing a malformed "disabled — ." line with an empty
			// reason. The malformed shape is unreachable by construction.
			fmt.Fprintf(stderr, "[CodeGraph MCP] File watcher disabled — %s. "+
				"The graph will not auto-update; run `codegraph sync` "+
				"(or install the git sync hooks via `codegraph init`) to refresh.\n", de.Reason)
		case errors.Is(runErr, indexer.ErrStoreNewer):
			// Terminal, like the disabled watcher: a retry would take the
			// lock from a newer session for each sync that it refuses.
			fmt.Fprintf(stderr, "codegraph serve: watcher stopped, and auto-sync stays off until this server restarts — %v\n", runErr)
		default:
			fmt.Fprintf(stderr, "codegraph serve: watcher: %v\n", runErr)
		}
	}()

	return cancelWatch, watchDone
}

// newServeCmd builds `codegraph serve --mcp` (MCP-01 command surface,
// D-08a): runs the stdio MCP server built in 03-07 (internal/mcp).
// --mcp is required — stdio is the only transport v1 ships (HTTP/SSE is
// v2, SERVER-01) but the flag makes the transport selection explicit and
// future-proof. Unlike every other query command, an absent .codegraph/
// is NOT an error here (MCP-03): the server still starts and completes
// MCP init, advertising zero tools, so agents fall back to built-ins
// gracefully instead of the connection being refused.
func newServeCmd() *cobra.Command {
	var path string
	var mcpMode bool
	var forceWatch bool
	var noWatch bool
	var noWorktreeIndex bool

	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Run the codegraph MCP server",
		Long: `Run the codegraph MCP server over stdio.

All eight tools are exposed by default: codegraph_explore plus the seven
companions (node, search, callers, callees, impact, files, status).

Set CODEGRAPH_MCP_TOOLS to expose fewer — a smaller tool surface leaves more
of an agent's context for the work. It is a NARROWING filter, not an
allowlist: leaving it unset gives you all eight, and setting it removes every
companion it does not name. Unrecognized names are ignored with a warning on
stderr. codegraph_explore is always present and cannot be filtered out.

A repository with no .codegraph/ index exposes zero tools; the server still
starts and completes the MCP handshake, so agents fall back to their built-ins
instead of the connection being refused. Run codegraph init to fix that — the
tools appear on the next request, with no client restart.

In a linked git worktree with no index of its own, the server makes one from
the main checkout's index. When few files differ, the index is ready before
the first request. When many files differ, or a few changes reach many files,
the server builds the index in the background. Until it is ready, tool calls
use the main checkout's index, and each result says so in a notice.
--no-worktree-index or
CODEGRAPH_NO_WORKTREE_INDEX=1 turns this off. The server then uses the main
checkout's index.`,
		Example: `  # all eight tools (the default)
  codegraph serve --mcp

  # explore + node + status only
  CODEGRAPH_MCP_TOOLS=node,status codegraph serve --mcp

  # codegraph_explore alone
  CODEGRAPH_MCP_TOOLS= codegraph serve --mcp`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if !mcpMode {
				return fmt.Errorf("codegraph serve: --mcp is required (stdio is the only supported transport)")
			}

			start, err := resolveStartPath(path)
			if err != nil {
				return err
			}

			indexRoot, confineRoot, hasIndex, pending, err := servePrepareIndex(
				cmd.Context(), start, worktreeIndexOff(noWorktreeIndex), wtindex.DefaultLimits, cmd.ErrOrStderr(),
			)
			if err != nil {
				return err
			}

			if hasIndex {
				if err := serveReconcile(indexRoot, cmd.ErrOrStderr()); err != nil {
					return err
				}
			}

			// D-01/D-06/D-08: watcher startup is now default-ON whenever an
			// index exists — no `if watchMode` gate here. serveWatchStart
			// spawns the background goroutine and returns immediately;
			// hasIndex is the ONLY gate (MCP-03: no index, no watcher), and
			// it lives inside serveWatchStart itself so this call site stays
			// unconditional. WR-04's Quiet mirrors the reconcile Sync call
			// above.
			//
			// The watcher's stderr banners are the ONLY writer this file
			// ever wraps — stdout (the MCP JSON-RPC stream) is never
			// touched, and resolveColorStderr never queries the terminal
			// (T-04-22, T-04-25).
			watchStderr := cmd.ErrOrStderr()
			if mode := resolveColorStderr(cmd); mode.Styled {
				watchStderr = present.NewLineWriter(mode.Writer(cmd.ErrOrStderr()), present.NewPalette(true), present.RoleWarning)
			}
			cancelWatchStart, watchStartDone := serveWatchStart(
				indexRoot, hasIndex, pending, noWatch, forceWatch,
				indexer.Options{Quiet: true}, watchStderr, nil,
			)
			defer func() {
				cancelWatchStart()
				<-watchStartDone
			}()

			// os.LookupEnv, not os.Getenv: an UNSET variable means "register
			// all eight tools" while a variable SET to the empty string means
			// "register codegraph_explore alone". os.Getenv returns "" for
			// both, so reading it here would silently reinstate the
			// pre-inversion explore-only default for every user on earth.
			rawFilter, filterSet := os.LookupEnv(codegraphMCPToolsEnv)
			companions, unknown := mcp.ResolveCompanions(rawFilter, filterSet)
			mcp.WarnToolFilterTo(cmd.ErrOrStderr(), unknown, companions)

			// CR-01: confineRoot is the confinement root; start (the
			// caller's actual cwd) must ALSO survive to BuildServer as the
			// handlers' default path — a literal recurrence of Phase-1
			// CR-02 otherwise, since passing one root for both collapses
			// startPath == repoRoot and every worktree-mismatch check
			// silently short-circuits to nil on every production call. See
			// mcp.BuildServer's doc comment.
			//
			// SDK-02: bootstraps entirely through the mcp.Server seam —
			// this file names no MCP SDK package. cmd.ErrOrStderr() is
			// already this file's stderr idiom (mcp.WarnToolFilterTo
			// above uses it too); VRFY-03's always-on session line rides
			// the same writer.
			s := mcp.NewStdioServer(hasIndex, companions, confineRoot, start, cmd.ErrOrStderr())
			return s.ServeStdio()
		},
	}

	cmd.Flags().StringVarP(&path, "path", "p", "", "repo path (default: cwd)")
	cmd.Flags().BoolVar(&mcpMode, "mcp", false, "run the stdio MCP server")
	cmd.Flags().BoolVar(&forceWatch, "watch", false, "Force the file watcher on, overriding the WSL2/slow-filesystem auto-off (the CLI twin of CODEGRAPH_FORCE_WATCH=1)")
	cmd.Flags().BoolVar(&noWatch, "no-watch", false, "Disable the file watcher (no auto-sync; useful on slow filesystems like WSL2 /mnt drives)")
	cmd.MarkFlagsMutuallyExclusive("no-watch", "watch")
	cmd.Flags().BoolVar(&noWorktreeIndex, "no-worktree-index", false, "In a linked git worktree with no index, use the main checkout's index instead of making one (the CLI twin of CODEGRAPH_NO_WORKTREE_INDEX=1)")

	return cmd
}
