package daemon

import (
	"bytes"
	"errors"
	"log"
	"strings"
	"testing"

	"github.com/seanb4t/codegraph-go/internal/indexer"
	"github.com/seanb4t/codegraph-go/internal/watch"
)

// TestFlushLogsTheWarningsOfASyncThatRanAFullIndex checks that a flush logs
// the clean-up error and the late error of the full index that a sync can
// run, each with its own wording.
func TestFlushLogsTheWarningsOfASyncThatRanAFullIndex(t *testing.T) {
	root, _ := fakeFixture(t)
	d, err := New(root, indexer.Options{Quiet: true}, WithProbe(watch.Probe{IsWSL: func() bool { return false }}))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	d.syncFn = func(_, _ string, _ indexer.Options) (indexer.Stats, error) {
		return indexer.Stats{SweepErr: errors.New("sweep-err"), AfterReplaceErr: errors.New("after-err")}, nil
	}
	var logged bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&logged)
	t.Cleanup(func() { log.SetOutput(previous) })

	if err := d.flush(nil); err != nil {
		t.Fatalf("flush: %v", err)
	}

	for _, want := range []string{
		"could not clear these scratch directories beside " + d.start.Store + ": sweep-err",
		"the new index is in place at " + d.start.Store + ", but a later step failed: after-err",
	} {
		if !strings.Contains(logged.String(), want) {
			t.Errorf("the log %q does not contain %q", logged.String(), want)
		}
	}
}
