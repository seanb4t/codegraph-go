package daemon

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/seanb4t/codegraph-go/internal/graphstore/storetest"
	"github.com/seanb4t/codegraph-go/internal/indexer"
	"github.com/seanb4t/codegraph-go/internal/schema"
	"github.com/seanb4t/codegraph-go/internal/watch"
)

// TestDaemonStopsOnANewerStore runs a daemon on a store that a newer
// indexer wrote. Its catch-up sync is the real indexer.Sync, which refuses
// the store. Run then returns the refusal with the lock free and the index
// still marked stale, and it changes nothing in the store.
func TestDaemonStopsOnANewerStore(t *testing.T) {
	t.Setenv("CODEGRAPH_DEBOUNCE_MS", "20")

	root, codegraphDir, storeDir := initFixture(t)
	newer := schema.ExtractorRevision + 1
	storetest.SetExtractorRevision(t, storeDir, newer)
	before := storetest.ExportNormalized(t, storeDir, false)

	var logged bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&logged)
	t.Cleanup(func() { log.SetOutput(previous) })

	d, err := New(root, indexer.Options{Quiet: true})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	synced := make(chan error, 16)
	d.onSync = func(_ indexer.Stats, err error) { synced <- err }

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	runErr := startRun(t, ctx, cancel, d)
	if err := waitCatchUpSync(t, synced); !errors.Is(err, indexer.ErrStoreNewer) {
		t.Fatalf("the catch-up sync returned %v, want indexer.ErrStoreNewer", err)
	}

	if err := receive(t, runErr, "Run to stop after the refused sync"); !errors.Is(err, indexer.ErrStoreNewer) {
		t.Fatalf("Run = %v, want indexer.ErrStoreNewer", err)
	}

	if info, held, err := readLock(codegraphDir); err != nil || held {
		t.Errorf("the lock after Run returned: held = %v by %+v, err = %v, want it free", held, info, err)
	}
	if _, err := os.Lstat(filepath.Join(codegraphDir, staleSidecarName)); err != nil {
		t.Errorf("Lstat(%s) = %v, want the index still marked stale", staleSidecarName, err)
	}
	var refusals []string
	for line := range strings.Lines(logged.String()) {
		if strings.Contains(line, "daemon: sync: ") {
			refusals = append(refusals, line)
		}
	}
	if len(refusals) != 1 {
		t.Errorf("the log holds %d sync lines, want one for the refused sync:\n%s", len(refusals), logged.String())
	}
	for _, line := range refusals {
		for _, want := range []string{
			fmt.Sprintf("index revision %d", newer),
			fmt.Sprintf("this codegraph has %d", schema.ExtractorRevision),
			"upgrade codegraph",
			`"codegraph index"`,
		} {
			if !strings.Contains(line, want) {
				t.Errorf("the log line %q does not contain %q", line, want)
			}
		}
	}
	if after := storetest.ExportNormalized(t, storeDir, false); !bytes.Equal(before, after) {
		t.Error("the refused sync changed the store")
	}
}

// moveFixtureFileIn puts the complete file name into root with one rename,
// so that no sync reads a part of it.
func moveFixtureFileIn(t *testing.T, root, name, content string) {
	t.Helper()
	staging := t.TempDir()
	writeFixtureFile(t, staging, name, content)
	if err := os.Rename(filepath.Join(staging, name), filepath.Join(root, name)); err != nil {
		t.Fatalf("move %s into the repository: %v", name, err)
	}
}

// TestSessionTakesOverAfterANewerStoreRefusal runs an older session that
// holds the lock and a newer session that waits for it. The older session
// refuses the store on its first sync after a file change. The newer one
// then gets the lock, and its watcher brings a later edit into the graph.
// One binary has one revision, so syncFn gives the older session the
// refusal that indexer.Sync of an older binary returns.
func TestSessionTakesOverAfterANewerStoreRefusal(t *testing.T) {
	t.Setenv("CODEGRAPH_DEBOUNCE_MS", "20")
	root, codegraphDir, storeDir := initFixture(t)
	noWSL := watch.Probe{IsWSL: func() bool { return false }}

	older, err := New(root, indexer.Options{Quiet: true}, WithProbe(noWSL))
	if err != nil {
		t.Fatalf("New (older session): %v", err)
	}
	var upgraded atomic.Bool
	older.syncFn = func(root, storeDir string, opts indexer.Options) (indexer.Stats, error) {
		if upgraded.Load() {
			return indexer.Stats{}, &indexer.StoreNewerError{Store: schema.ExtractorRevision, Binary: schema.ExtractorRevision - 1}
		}
		return indexer.Sync(root, storeDir, opts)
	}
	olderSynced := make(chan error, 16)
	older.onSync = func(_ indexer.Stats, err error) { olderSynced <- err }

	newer, err := New(root, indexer.Options{Quiet: true}, WithProbe(noWSL))
	if err != nil {
		t.Fatalf("New (newer session): %v", err)
	}
	type syncResult struct {
		stats indexer.Stats
		err   error
	}
	newerSynced := make(chan syncResult, 16)
	newer.onSync = func(stats indexer.Stats, err error) { newerSynced <- syncResult{stats, err} }
	newerOpened := watcherOpened(newer)

	olderCtx, stopOlder := context.WithCancel(t.Context())
	olderErr := make(chan error, 1)
	go func() {
		olderErr <- RunWithRetry(olderCtx, older, time.Millisecond, func() {})
		close(olderErr)
	}()
	joinDaemonRun(t, stopOlder, olderErr)
	if err := waitCatchUpSync(t, olderSynced); err != nil {
		t.Fatalf("the catch-up sync of the older session: %v", err)
	}

	newerCtx, stopNewer := context.WithCancel(t.Context())
	deferred := make(chan struct{}, 1)
	newerErr := make(chan error, 1)
	go func() {
		newerErr <- RunWithRetry(newerCtx, newer, 10*time.Millisecond, func() {
			select {
			case deferred <- struct{}{}:
			default:
			}
		})
		close(newerErr)
	}()
	joinDaemonRun(t, stopNewer, newerErr)
	receive(t, deferred, "the newer session to defer to the older one")

	upgraded.Store(true)
	moveFixtureFileIn(t, root, "during.go", "package main\n\nfunc During() {}\n")

	if err := receive(t, olderErr, "the older session to stop"); !errors.Is(err, indexer.ErrStoreNewer) {
		t.Fatalf("the older session ended with %v, want indexer.ErrStoreNewer", err)
	}
	waitWatcherOpened(t, newerOpened)
	if got := waitCatchUpSync(t, newerSynced); got.err != nil {
		t.Fatalf("the catch-up sync of the newer session: %v", got.err)
	}
	if info, held, err := readLock(codegraphDir); err != nil || !held {
		t.Fatalf("the lock after the takeover: held = %v by %+v, err = %v, want the newer session to hold it", held, info, err)
	}

	moveFixtureFileIn(t, root, "after.go", "package main\n\nfunc After() {}\n")
	for {
		got := receive(t, newerSynced, "the newer session to sync the edit")
		if got.err != nil {
			t.Fatalf("the sync of the edit: %v", got.err)
		}
		if got.stats.FilesReparsed > 0 {
			break
		}
	}

	stopRun(t, stopNewer, newerErr)
	if names := nodeNames(t, storeDir); !names["During"] || !names["After"] {
		t.Errorf("graph = %v, want During, which the older session refused to sync, and After", names)
	}
	if _, err := os.Lstat(filepath.Join(codegraphDir, staleSidecarName)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("Lstat(%s) = %v, want no stale mark after the newer session synced", staleSidecarName, err)
	}
}
