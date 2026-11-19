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
// the prior-generation, clean-up and late errors of the full index that a
// sync can run, each with its own wording.
func TestFlushLogsTheWarningsOfASyncThatRanAFullIndex(t *testing.T) {
	root, _ := fakeFixture(t)
	d, err := New(root, indexer.Options{Quiet: true}, WithProbe(watch.Probe{IsWSL: func() bool { return false }}))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	d.syncFn = func(_, _ string, _ indexer.Options) (indexer.Stats, error) {
		return indexer.Stats{PriorGenerationErr: errors.New("prior-err"), SweepErr: errors.New("sweep\x1b[31m-err"), AfterReplaceErr: errors.New("after-err")}, nil
	}
	var logged bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&logged)
	t.Cleanup(func() { log.SetOutput(previous) })

	if err := d.flush(nil); err != nil {
		t.Fatalf("flush: %v", err)
	}

	if strings.ContainsRune(logged.String(), 0x1b) {
		t.Errorf("the log holds a raw escape character: %q", logged.String())
	}
	for _, want := range []string{
		"a full index of " + strconv.Quote(d.start.Store) + ` left scratch directories: "sweep\x1b[31m-err"`,
		"could not read the prior coverage generation of " + strconv.Quote(d.start.Store) + `: "prior-err"; rebuilding with floor 0`,
		"the new index is in place at " + strconv.Quote(d.start.Store) + `, but a later step failed: "after-err"`,
	} {
		if !strings.Contains(logged.String(), want) {
			t.Errorf("the log %q does not contain %q", logged.String(), want)
		}
	}
}
