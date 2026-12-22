package daemon

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/seanb4t/codegraph-go/internal/graphstore/storetest"
	"github.com/seanb4t/codegraph-go/internal/indexer"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

// TestDaemonStaysRunningOnANewerStore runs a daemon on a store that a newer
// indexer wrote. Each sync is the real indexer.Sync, which refuses the
// store. The daemon logs one line for each refusal, changes nothing in the
// store, and goes on to the next file change.
func TestDaemonStaysRunningOnANewerStore(t *testing.T) {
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
	var syncs atomic.Int32
	synced := make(chan error, 16)
	d.onSync = func(_ indexer.Stats, err error) {
		syncs.Add(1)
		synced <- err
	}
	opened := watcherOpened(d)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	runErr := startRun(t, ctx, cancel, d)
	waitForLock(t, codegraphDir)
	waitWatcherOpened(t, opened)

	requireRefusal := func(err error, what string) {
		t.Helper()
		if !errors.Is(err, indexer.ErrStoreNewer) {
			t.Fatalf("%s returned %v, want indexer.ErrStoreNewer", what, err)
		}
	}
	requireRefusal(waitCatchUpSync(t, synced), "the catch-up sync")

	writeFixtureFile(t, root, "extra.go", "package main\n\nfunc extra() {}\n")
	requireRefusal(receive(t, synced, "the sync after the first file change"), "the sync after the first file change")

	writeFixtureFile(t, root, "more.go", "package main\n\nfunc more() {}\n")
	requireRefusal(receive(t, synced, "the sync after the second file change"), "the sync after the second file change")

	stopRun(t, cancel, runErr)

	var refusals []string
	for line := range strings.Lines(logged.String()) {
		if strings.Contains(line, "daemon: sync: ") {
			refusals = append(refusals, line)
		}
	}
	if len(refusals) != int(syncs.Load()) {
		t.Errorf("the log holds %d sync lines for %d refused syncs, want one line for each:\n%s", len(refusals), syncs.Load(), logged.String())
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
		t.Error("the refused syncs changed the store")
	}
	if names := nodeNames(t, storeDir); names["extra"] || names["more"] {
		t.Errorf("the graph holds a node of a file that changed after the refusal: %v", names)
	}
}
