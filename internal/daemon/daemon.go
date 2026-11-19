package daemon

import (
	"context"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/seanb4t/codegraph-go/internal/graphstore"
	"github.com/seanb4t/codegraph-go/internal/indexdir"
	"github.com/seanb4t/codegraph-go/internal/indexer"
	"github.com/seanb4t/codegraph-go/internal/nofollow"
	"github.com/seanb4t/codegraph-go/internal/watch"
)

// codegraphDirName and storeDirName are the index layout that
// internal/indexdir defines.
const (
	codegraphDirName = indexdir.Name
	storeDirName     = indexdir.StoreName
)

// staleSidecarName mirrors internal/query/status.go's staleSidecarName
// (".sync-pending", D-04a) — duplicated locally per the same precedent:
// internal/query is the READ side (Status/Explore check for its
// presence); internal/daemon is the WRITE side (touch on the first
// pending event, remove on a successful commit).
const staleSidecarName = ".sync-pending"

// ErrNotInitialized mirrors the internal/cli and internal/query sentinels
// of the same name — returned by New when repoRoot has no .codegraph/ yet.
var ErrNotInitialized = errors.New("daemon: not initialized")

// ErrWatcherClosed is returned by Run when the watch loop exits without ctx
// being cancelled — fsnotify's Events/Errors channels closed abnormally
// (03-REVIEW.md IN-07). Without this, Run would keep blocking on
// <-ctx.Done() holding the daemon lockfile with no watcher running: a
// silent zombie lock-holder every other session's RunWithRetry defers to
// forever (pid alive, so isStale never clears it) while the graph silently
// stops auto-updating. It is neither ErrLockLive nor watch.ErrWatchDisabled,
// so RunWithRetry surfaces it immediately and serve's watcher goroutine
// logs it to stderr.
var ErrWatcherClosed = errors.New("daemon: watcher event stream closed unexpectedly")

// flushSentinelPath is a path that names no file. Adding it to the
// Debouncer only arms the timer: indexer.Sync compares the whole repository
// with the stored file records, so the paths of a flush carry no
// information. Run adds it in two places. The first is the requeue of a
// flush that found the store locked, which would otherwise leave the
// .sync-pending sidecar in place until an unrelated event. The second is
// the catch-up flush after the watcher opens. It must never equal a path
// that a watcher can report.
const flushSentinelPath = "\x00codegraph-flush-lock-retry"

// maxFlushLockRequeues bounds consecutive lock-held flush requeues (CR-01 /
// Phase-2 BL-01 lesson: bounded retries only, never an unbounded loop). The
// counter resets on any successful flush AND at exhaustion (the give-up
// branch, 03-REVIEW.md IN-03), so the budget is genuinely per-contention-
// episode, not per-session: a fresh episode hours later gets its own five
// requeues instead of inheriting zero from an old exhausted one. Once
// exhausted, the sidecar stays set and the next organic watcher event or
// session reconcile picks the work back up — the give-up branch never
// requeues, so each episode's chain stays bounded.
const maxFlushLockRequeues = 5

// Daemon is the long-lived local process (or in-process fallback, D-05)
// that owns a repo's watcher and drives every debounced flush through
// indexer.Sync — the single coordinated writer multiple agent sessions
// share (SYNC-04, INDX-05). Construct with New, then call Run(ctx); Run
// blocks until ctx is cancelled and every spawned goroutine has joined
// (D-07).
type Daemon struct {
	repoRoot string
	// start holds the resolved index paths of New. checkIndex compares
	// every later resolution with it.
	start indexdir.Paths
	opts  indexer.Options

	// syncMu serializes indexer.Sync invocations. The debouncer already
	// guarantees at most one flush is scheduled at a time in the common
	// case, but a Sync that runs longer than the debounce window must
	// never overlap the next debounced flush firing — syncMu is the
	// belt-and-suspenders guarantee behind "exactly one GraphStore.Writer
	// at a time" (INDX-05), independent of debounce timing.
	syncMu sync.Mutex

	// onSync, when non-nil, is invoked after every Sync attempt (success
	// or failure). It is a test-only observability seam (unexported field,
	// no exported setter) so daemon_test.go can synchronize on a sync
	// actually completing instead of racing the debounce timer with
	// time.Sleep. Production callers (Plan 04-08's `codegraph daemon` /
	// serve's in-process fallback) leave it nil.
	onSync func(indexer.Stats, error)

	// onSyncStart, when non-nil, is invoked at the very start of flush,
	// before touchPending or indexer.Sync run. It is a test-only
	// control seam (mirrors onSync) that lets daemon_test.go
	// deterministically hold a flush "in flight" — CR-01's exact
	// untracked-goroutine window — long enough to prove Run's shutdown
	// path genuinely waits for it, rather than racing a real
	// indexer.Sync's typically sub-millisecond duration against a tiny
	// test fixture. Production callers leave it nil.
	onSyncStart func()

	// syncFn, when non-nil, replaces indexer.Sync inside flush. It is a
	// test-only control seam (unexported, no exported setter — mirrors
	// onSync/onSyncStart) letting daemon_test.go inject deterministic
	// Sync outcomes — specifically graphstore.ErrStoreLocked, to force
	// the requeue chain to exhaustion (WR-01) — WITHOUT real Pebble lock
	// contention: a pebble.Open that fails on a held LOCK can leak its
	// disk-health ticker goroutine (the ticker restarts after the Open
	// error path's FS Close when an op is still in flight), which trips
	// this package's goleak TestMain gate. Real ErrStoreLocked
	// propagation through indexer.Sync stays covered by the integration
	// live-sync test. Production callers leave it nil.
	syncFn func(repoRoot, storeDir string, opts indexer.Options) (indexer.Stats, error)

	// onWatchOpen, when non-nil, is called with the watcher right after
	// Run opens it, before the watch loop goroutine starts. It is a
	// test-only control seam (unexported, no exported setter — mirrors
	// onSyncStart). daemon_test.go uses it to close a real watcher's event
	// stream under a running Run, which must then return ErrWatcherClosed
	// (IN-07/WR-01) with the real backend. Production callers leave it nil.
	onWatchOpen func(watcher)

	// openWatcher opens the watcher that Run drives. It is a test-only
	// control seam (unexported, no exported setter): a test sets it to
	// open a fake. Production callers leave it nil, and Run uses openWatch.
	openWatcher func(root string) (watcher, error)

	// getppid, when non-nil, replaces os.Getppid as the watchdog's
	// parent-pid reader. It is a test-only control seam (unexported, no
	// exported setter — mirrors onSync/onSyncStart/syncFn/onWatchOpen)
	// that makes D-13's parent-pid seam per-instance rather than a
	// package-level mutable binding, so two Daemon instances (or two
	// tests) injecting different readers can never race each other
	// structurally — the FIX-08 data race is impossible by construction,
	// not merely serialized by test join discipline. Production callers
	// leave it nil; Run resolves it to os.Getppid.
	getppid func() int

	// watchdogTicks, when non-nil, replaces startWatchdog's internally
	// constructed time.Ticker as the source of "check parent liveness
	// now" signals. It is a test-only control seam (unexported, no
	// exported setter — mirrors getppid above) that lets a test drive the
	// watchdog's poll deterministically by sending on a channel it owns,
	// instead of racing a real 1s wall-clock ticker under load (D-14;
	// WINDOWS #12; GH #17). Production callers leave it nil, and
	// startWatchdog constructs a real ticker at watchdogInterval.
	watchdogTicks <-chan time.Time

	// probe carries the flag-derived watch.Probe inputs (D-01..D-04's
	// NoWatch/ForceWatch) that Run's policy gate (WATCH-03/D-11) checks
	// before ever touching the lockfile. Env/IsWSL are left nil here so
	// they default inside watch.WatchDisabledReason to os.Getenv/DetectWSL
	// — the standalone `codegraph daemon` command (internal/cli/daemon.go,
	// UNCHANGED by this plan) never sets probe, so real env vars and real
	// WSL detection still apply for that path. serve --mcp (03-03) sets
	// probe via WithProbe to carry its own --no-watch/--watch flags.
	probe watch.Probe
}

// Option customizes a Daemon constructed via New. The variadic parameter
// keeps New's existing two-argument call sites (internal/cli/daemon.go)
// source- and binary-compatible — passing zero Options is a no-op.
type Option func(*Daemon)

// WithProbe overrides the Daemon's watch.Probe (see the probe field's doc
// comment).
func WithProbe(p watch.Probe) Option {
	return func(d *Daemon) {
		d.probe = p
	}
}

// watcher is the part of *watch.Watcher that Daemon.Run uses. The
// watcher's Run passes each changed path to deb.Add. It returns when ctx is
// cancelled or Close ends the event stream, and it stops deb's pending
// timer before it returns. Close is safe to call more than once, and while
// the watcher's Run runs.
type watcher interface {
	Run(ctx context.Context, deb *watch.Debouncer)
	Close() error
}

// openWatch is the default for Daemon.openWatcher. It returns a nil
// interface on error, never a nil *watch.Watcher inside a non-nil one.
func openWatch(root string) (watcher, error) {
	w, err := watch.Open(root)
	if err != nil {
		return nil, err
	}
	return w, nil
}

// New resolves repoRoot's .codegraph/ layout and returns a Daemon ready to
// Run. It does not touch the lockfile or open the store — those happen
// inside Run, so a not-yet-started Daemon never holds any process-wide
// resource. New fails with ErrNotInitialized if repoRoot has no
// .codegraph/ (mirrors internal/cli's index/sync guidance: run `codegraph
// init` first). opts (WR-04) is threaded through to every debounced
// indexer.Sync call this Daemon drives (flush, below) — e.g. Workers to
// bound the daemon's own extraction pool independently of the CLI's
// one-shot `codegraph sync`/`index` invocations. New returns
// indexdir.Resolve's error when the .codegraph/ or its store resolves
// outside repoRoot, and the Daemon uses the resolved paths indexdir.Resolve
// returns.
func New(repoRoot string, opts indexer.Options, options ...Option) (*Daemon, error) {
	abs, err := filepath.Abs(repoRoot)
	if err != nil {
		return nil, err
	}
	paths, err := indexdir.Resolve(abs)
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(paths.Dir); err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("%w: %s does not exist — run `codegraph init` first", ErrNotInitialized, filepath.Join(abs, codegraphDirName))
		}
		return nil, err
	}
	d := &Daemon{
		repoRoot: abs,
		start:    paths,
		opts:     opts,
	}
	for _, opt := range options {
		opt(d)
	}
	return d, nil
}

// Run acquires the daemon lockfile (single-writer invariant, D-05), opens
// a recursive watcher over repoRoot, and drives every debounced flush
// through indexer.Sync — touching the .sync-pending sidecar on the first
// pending event and removing it on a successful commit (D-04a). Once the
// watch loop has started, Run queues one flush with no event, so an edit
// made before the watcher opened is synced too. Run
// blocks until ctx is cancelled; it releases the lock and returns only
// after the watcher goroutine it spawned has joined (sync.WaitGroup, D-07)
// AND any debounce flush already in flight — including its indexer.Sync
// call — has completed (deb.Wait(), CR-01) — no goroutine outlives Run and
// no Sync is still writing when the lock is released (SYNC-06, INDX-05). If
// another live daemon already holds the lock, Run returns ErrLockLive
// immediately without starting a watcher. If the watch loop exits without
// ctx being cancelled (abnormal fsnotify teardown, IN-07), Run tears down
// through the same join path, releases the lock, and returns
// ErrWatcherClosed instead of holding the lock as a zombie.
//
// Run checks the index (checkIndex) before acquire and before each flush
// (#375). If .codegraph or its store no longer resolves to the paths New
// resolved, Run writes nothing more, stops through the same join path and
// returns the error of checkIndex: an indexdir.ErrIndexRefused refusal, an
// *IndexChangedError, or the resolve error.
//
// Before any of the above, Run enforces watch.WatchDisabledReason as its
// FIRST action (WATCH-03/D-11): a policy-disabled Daemon returns a
// watch.ErrWatchDisabled-wrapped error and never calls acquire(), so a
// disabled watcher never touches the lockfile. This is the single shared
// enforcement point both the in-process `serve --mcp` watcher (03-03) and
// the standalone `codegraph daemon` command (internal/cli/daemon.go,
// unchanged) inherit through this one call.
func (d *Daemon) Run(ctx context.Context) error {
	if reason := watch.WatchDisabledReason(d.repoRoot, d.probe); reason != "" {
		// IN-05: the typed error carries the reason so CLI consumers
		// extract it via errors.As instead of re-deriving it —
		// errors.Is(err, watch.ErrWatchDisabled) still matches.
		return &watch.DisabledError{Reason: reason}
	}
	// #375: a pull between New and this Run, or between two Runs of
	// RunWithRetry, can turn .codegraph into a link that leads elsewhere.
	// acquire writes through d.start.Dir, so check the index first.
	if err := d.checkIndex(); err != nil {
		return err
	}
	if err := acquire(d.start.Dir); err != nil {
		return err
	}
	defer func() {
		if err := d.releaseOwnLock(); err != nil {
			log.Printf("daemon: releasing lock: %v", err)
		}
	}()

	// D-06: registered only AFTER the lock is held — a policy-disabled or
	// lock-contended Run never registers, matching "disabled watcher never
	// touches the lockfile" above. Best-effort, exactly like release():
	// logged, not fatal, and Deregistered via defer in the same shape.
	if err := Register(Record{PID: os.Getpid(), StartedAt: selfStartedAt(), RepoRoot: d.repoRoot}); err != nil {
		log.Printf("daemon: registering: %v", err)
	}
	defer func() {
		if err := Deregister(os.Getpid()); err != nil {
			log.Printf("daemon: deregistering: %v", err)
		}
	}()

	// D-07/D-08: derive a cancellable child ctx so the watchdog can tear
	// Run down itself on parent death; the watch loop/debouncer below run
	// against THIS ctx (reassigned), so a watchdog-triggered cancel flows
	// through the exact same clean-shutdown path as an externally
	// cancelled ctx — no new shutdown path is introduced. cancel() is
	// called explicitly before stop() (not left to defer LIFO ordering)
	// because stop() blocks until the watchdog goroutine has actually
	// observed ctx.Done() and returned (RESEARCH Pitfall 4); calling
	// cancel() first guarantees that happens promptly on every teardown
	// path, including watch.Open failing below before the watch loop ever
	// starts.
	//
	// The cancel carries a cause, and the first cause wins: a changed
	// index (checkIndex in the flush callback) and a watch loop that closed
	// on its own each stop Run through stopWith, and Run returns that
	// cause.
	ctx, cancel := context.WithCancelCause(ctx)
	stopWith := func(err error) { cancel(&runStop{err}) }
	ppid := d.getppid
	if ppid == nil {
		ppid = os.Getppid
	}
	stop := startWatchdog(ctx, func() { cancel(nil) }, watchdogInterval, ppid, d.watchdogTicks)
	defer func() {
		cancel(nil)
		stop()
	}()

	open := d.openWatcher
	if open == nil {
		open = openWatch
	}
	w, err := open(d.repoRoot)
	if err != nil {
		return err
	}
	defer func() {
		if err := w.Close(); err != nil {
			log.Printf("daemon: closing the watcher: %v", err)
		}
	}()

	if d.onWatchOpen != nil {
		d.onWatchOpen(w)
	}

	// CR-01 scenario 2 (03-REVIEW.md): the flush callback is wrapped so a
	// Sync that lost a Pebble LOCK race (another process had the store
	// open past graphstore.Open's own bounded in-call retries)
	// re-arms the debouncer instead of being silently terminal. Bounded by
	// maxFlushLockRequeues (BL-01 lesson: no unbounded loops); the ctx.Err()
	// gate keeps a cancelled shutdown from scheduling one more timer that
	// deb.Wait() below would then have to wait out, and — per the same
	// BL-01 lesson — a cancelled retry exits without recording anything:
	// flush already leaves the .sync-pending sidecar in place on every
	// failure path, so no verdict is ever persisted under a cancelled ctx.
	// deb is captured by the closure before any timer can fire: the callback
	// only runs after an Add, and every Add comes after this assignment, from
	// w.Run or from the catch-up Add below.
	var deb *watch.Debouncer
	var lockRequeues int32
	deb = watch.NewDebouncer(ctx, watch.DebounceDuration(), func(paths map[string]struct{}) {
		// #375: flush writes the sidecar and the store through d.start, so
		// a changed index stops Run before it writes anything.
		if err := d.checkIndex(); err != nil {
			stopWith(err)
			return
		}
		err := d.flush(paths)
		switch {
		case err == nil:
			atomic.StoreInt32(&lockRequeues, 0)
		case errors.Is(err, graphstore.ErrStoreLocked) && ctx.Err() == nil:
			if n := atomic.AddInt32(&lockRequeues, 1); n <= maxFlushLockRequeues {
				deb.Add(flushSentinelPath)
			} else {
				// IN-03: n counts consecutive lock-lost syncs (1 organic +
				// maxFlushLockRequeues requeued), and resetting here — not
				// only on success — keeps the budget per-episode as
				// maxFlushLockRequeues' doc comment promises. The ctx.Err()
				// gate above means a cancelled shutdown never reaches this
				// reset (BL-01: nothing recorded under a cancelled ctx).
				atomic.StoreInt32(&lockRequeues, 0)
				log.Printf("daemon: sync lost the store-lock race %d consecutive times; giving up until the next event (graph stays marked stale via %s)", n, staleSidecarName)
			}
		}
	})

	// IN-07: loopExited lets Run notice the watch loop returning WITHOUT
	// ctx being cancelled (fsnotify's channels closed abnormally). Blocking
	// on <-ctx.Done() alone would leave Run holding the daemon lockfile
	// with no watcher running — a zombie lock-holder other sessions defer
	// to forever while the graph silently stales.
	loopExited := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer close(loopExited)
		w.Run(ctx, deb)
	}()

	// The catch-up flush: one sync with no event, which finds each edit made
	// before the watcher opened. It goes through the debouncer, so it has
	// the sidecar, the lock requeue and the shutdown join of every other
	// flush. Keep this Add on Run's own goroutine and before the select
	// below, so that it always comes before the deb.Stop() that follows
	// wg.Wait(), even when the watch loop has already exited.
	deb.Add(flushSentinelPath)

	select {
	case <-ctx.Done():
	case <-loopExited:
		// A no-op when ctx is already done: the first cause wins.
		stopWith(ErrWatcherClosed)
	}
	wg.Wait()
	// IN-04 belt-and-suspenders: watchLoop's own deb.Stop() ran inside
	// w.Run (joined by wg.Wait() above), but a requeue Add racing
	// cancellation can re-arm the timer after that Stop; this idempotent
	// second Stop cancels it so deb.Wait() below doesn't ride out a dead
	// debounce window. The structural fix is Debouncer.Add's own ctx gate
	// (internal/watch/debounce.go) — this is the caller-side backstop.
	//
	// IN-01 (round 5): both of those defenses are ctx gates. Every path
	// that reaches this point has cancelled ctx, the loopExited path
	// included (stopWith(ErrWatcherClosed) above), so both gates hold on
	// every teardown.
	deb.Stop()
	// CR-01: wg.Wait() only joins the tracked watcher goroutine — it does
	// NOT join a debounce flush that had already started running its
	// indexer.Sync (on the timer's own untracked goroutine) when ctx was
	// cancelled. deb.Stop() (watchLoop's and the backstop above) can
	// only cancel a timer that hasn't fired yet; deb.Wait() is the
	// explicit join for one that has, closing the window where Run
	// released the daemon lock (see the deferred releaseOwnLock above) while a
	// Sync was still mid-commit against the single coordinated Writer
	// (INDX-05, D-07, SYNC-06).
	deb.Wait()
	// Run returns a cause only when Run itself stopped. The end of the
	// parent, whatever its cause, and a watchdog cancel are a clean
	// shutdown.
	if s, ok := errors.AsType[*runStop](context.Cause(ctx)); ok {
		return s.err
	}
	return nil
}

// runStop marks a cause that Run set itself, so Run can tell it from a
// cause of the parent context without comparing the two.
type runStop struct{ err error }

func (s *runStop) Error() string { return s.err.Error() }
func (s *runStop) Unwrap() error { return s.err }

// RunWithRetry drives d.Run(ctx) in a loop, converging concurrent
// serve --mcp sessions on a single writer (WATCH-04/D-14): defer-and-retry
// replaces the prior defer-once behavior, so a session that lost the race
// for the lock does not give up forever — it retries on a jittered cadence
// until either it acquires the lock (a surviving session becomes the sole
// writer once the holder exits) or ctx is cancelled.
//
// On ErrLockLive, onDeferred is invoked once per retry (the caller logs the
// "deferring to it" line and may no-op subsequent calls) and the loop then
// sleeps jitter(interval), honoring ctx.Done() so a cancellation during the
// sleep returns ctx.Err() promptly rather than waiting out the interval.
// Any other outcome — nil (clean shutdown), watch.ErrWatchDisabled, or a
// genuine non-ErrLockLive error — returns immediately without ever calling
// onDeferred: policy is terminal (it doesn't change mid-session) and a
// genuine error is not something retrying can fix.
//
// D-16 confirms acquire() (lock.go) self-heals a stale lock on every
// independent call — a crashed holder is detected and cleared the very
// next retry's acquire(), not by any new liveness/staleness machinery
// added here. This loop is therefore nothing more than "call Run again":
// no poll, no wait-for-pid, no watch-for-exit.
func RunWithRetry(ctx context.Context, d *Daemon, interval time.Duration, onDeferred func()) error {
	for {
		err := d.Run(ctx)
		if err == nil || !errors.Is(err, ErrLockLive) {
			return err
		}
		onDeferred()
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(jitter(interval)):
		}
	}
}

// jitter returns interval plus a bounded pseudo-random positive amount (up
// to ~20% of interval) so concurrent RunWithRetry loops retrying against
// the same contended lockfile do not thunder-herd on a synchronized
// cadence. Not crypto-grade — math/rand is sufficient for a scheduling
// stagger. Always >= interval (never negative, never less than interval).
func jitter(interval time.Duration) time.Duration {
	spread := interval / 5
	if spread <= 0 {
		return interval
	}
	return interval + time.Duration(rand.Int63n(int64(spread)))
}

// flush is the debouncer's callback (RESEARCH Pattern 3/7): it runs in the
// debounce timer's own goroutine. indexer.Sync itself re-diffs the whole
// repo (stat pre-filter -> content-hash confirm, D-01a) rather than being
// scoped to the specific changed paths the debouncer coalesced, so the
// path set argument carries no information Sync needs — it exists purely
// to prove to the caller that a change was observed. The sidecar is
// touched BEFORE syncing (so a concurrent Status()/Explore() read reports
// stale for the whole sync duration, not just the debounce window) and
// cleared only after a successful commit; a failed sync leaves the
// sidecar in place so the next successful sync (or the no-daemon mtime
// fallback, D-04a) is the only thing that clears staleness.
//
// flush returns Sync's error so Run's requeue wrapper (CR-01) can branch on
// graphstore.ErrStoreLocked (via errors.Is — the sentinel is only ever
// attached inside graphstore.Open, so a non-lock filesystem error in Sync's
// chain can never trigger a requeue); the error is already logged here, so
// the wrapper never double-reports it.
func (d *Daemon) flush(_ map[string]struct{}) error {
	if d.onSyncStart != nil {
		d.onSyncStart()
	}

	if err := d.touchPending(); err != nil {
		log.Printf("daemon: touching pending sidecar: %v", err)
	}

	syncFn := indexer.Sync
	if d.syncFn != nil {
		syncFn = d.syncFn
	}
	d.syncMu.Lock()
	stats, err := syncFn(d.repoRoot, d.start.Store, d.opts)
	d.syncMu.Unlock()

	if stats.PriorGenerationErr != nil {
		log.Printf("daemon: sync: could not read the prior coverage generation of %q: %q; rebuilding with floor 0", d.start.Store, stats.PriorGenerationErr.Error())
	}
	if stats.SweepErr != nil {
		log.Printf("daemon: sync: a full index of %q left scratch directories: %q", d.start.Store, stats.SweepErr.Error())
	}
	if stats.AfterReplaceErr != nil {
		log.Printf("daemon: sync: the new index is in place at %q, but a later step failed: %q", d.start.Store, stats.AfterReplaceErr.Error())
	}
	if err != nil {
		log.Printf("daemon: sync: %v", err)
	} else if clearErr := d.clearPending(); clearErr != nil {
		log.Printf("daemon: clearing pending sidecar: %v", clearErr)
	}

	if d.onSync != nil {
		d.onSync(stats, err)
	}
	return err
}

func (d *Daemon) touchPending() error {
	return nofollow.WriteFile(filepath.Join(d.start.Dir, staleSidecarName), nil, 0o644)
}

func (d *Daemon) clearPending() error {
	err := os.Remove(filepath.Join(d.start.Dir, staleSidecarName))
	if err != nil && os.IsNotExist(err) {
		return nil
	}
	return err
}
