package daemon

import (
	"bytes"
	"errors"
	"log"
	"strconv"
	"strings"
	"testing"

	"github.com/seanb4t/codegraph-go/internal/indexer"
	"github.com/seanb4t/codegraph-go/internal/watch"
)

// TestFlushLogsTheWarningsOfASyncThatRanAFullIndex checks that a flush logs
// one record for each warning line of the full index that a sync can run,
// the lines that the CLI prints, quoted.
func TestFlushLogsTheWarningsOfASyncThatRanAFullIndex(t *testing.T) {
	root, _ := fakeFixture(t)
	d, err := New(root, indexer.Options{Quiet: true}, WithProbe(watch.Probe{IsWSL: func() bool { return false }}))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	d.syncFn = func(_, _ string, _ indexer.Options) (indexer.Stats, error) {
		return indexer.Stats{PriorGenerationErr: errors.New("prior-err"), SweepErr: errors.Join(errors.New("dir\x1b[31m-one"), errors.New("dir-two")), AfterReplaceErr: errors.New("after-err")}, nil
	}
	var logged bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&logged)
	t.Cleanup(func() { log.SetOutput(previous) })

	if err := d.flush(nil); err != nil {
		t.Fatalf("flush: %v", err)
	}

	if strings.ContainsRune(logged.String(), 0x1b) || strings.Count(logged.String(), "daemon: sync: ") != 4 {
		t.Errorf("the log holds a raw escape character or not four records: %q", logged.String())
	}
	// One record for each line that WarningLines returns, quoted.
	for _, want := range []string{
		strconv.Quote("could not read prior coverage generation from " + d.start.Store + " (prior-err); rebuilding with floor 0"),
		strconv.Quote("dir\x1b[31m-one"),
		strconv.Quote("dir-two"),
		strconv.Quote("the new index is in place at " + d.start.Store + ", but a later step failed: after-err"),
	} {
		if !strings.Contains(logged.String(), want) {
			t.Errorf("the log %q does not contain %q", logged.String(), want)
		}
	}
}

// TestFlushLogsOnlyTheCleanUpOfASyncThatFailed checks that a sync that failed
// logs the clean-up lines of its full index and nothing about an index that is
// in place.
func TestFlushLogsOnlyTheCleanUpOfASyncThatFailed(t *testing.T) {
	root, _ := fakeFixture(t)
	d, err := New(root, indexer.Options{Quiet: true}, WithProbe(watch.Probe{IsWSL: func() bool { return false }}))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	errSync := errors.New("injected sync error")
	d.syncFn = func(_, _ string, _ indexer.Options) (indexer.Stats, error) {
		return indexer.Stats{PriorGenerationErr: errors.New("prior-err"), SweepErr: errors.New("dir-one"), AfterReplaceErr: errors.New("after-err")}, errSync
	}
	var logged bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&logged)
	t.Cleanup(func() { log.SetOutput(previous) })

	if err := d.flush(nil); !errors.Is(err, errSync) {
		t.Fatalf("flush = %v, want the error of the sync", err)
	}

	out := logged.String()
	if !strings.Contains(out, strconv.Quote("dir-one")) || strings.Contains(out, "prior-err") || strings.Contains(out, "after-err") {
		t.Errorf("the log %q, want the clean-up line and no line about an index in place", out)
	}
}

// TestFlushLogsAFullIndex checks that a flush logs one line for a sync that
// left its work to a full index, and none for another sync or for one that
// failed.
func TestFlushLogsAFullIndex(t *testing.T) {
	const line = "daemon: sync: 3000 of 4761 files to reparse, so a full index ran\n"
	errSync := errors.New("injected sync error")
	for _, tc := range []struct {
		name  string
		stats indexer.Stats
		err   error
		want  string
	}{
		{"A sync above the limits", indexer.Stats{TooLargeForSync: &indexer.ReparseCount{Reparse: 3000, Total: 4761}}, nil, line},
		{"A sync that stayed one", indexer.Stats{FilesReparsed: 3}, nil, ""},
		{"A full index that failed", indexer.Stats{Files: 4761, TooLargeForSync: &indexer.ReparseCount{Reparse: 3000, Total: 4761}}, errSync, "daemon: sync: injected sync error\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, _ := fakeFixture(t)
			d, err := New(root, indexer.Options{Quiet: true}, WithProbe(watch.Probe{IsWSL: func() bool { return false }}))
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			d.syncFn = func(_, _ string, _ indexer.Options) (indexer.Stats, error) { return tc.stats, tc.err }
			var logged bytes.Buffer
			previous, flags := log.Writer(), log.Flags()
			log.SetOutput(&logged)
			log.SetFlags(0)
			t.Cleanup(func() {
				log.SetOutput(previous)
				log.SetFlags(flags)
			})

			if err := d.flush(nil); !errors.Is(err, tc.err) {
				t.Fatalf("flush = %v, want %v", err, tc.err)
			}
			if logged.String() != tc.want {
				t.Errorf("the log is %q, want %q", logged.String(), tc.want)
			}
		})
	}
}
