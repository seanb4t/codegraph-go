package daemon

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/seanb4t/codegraph-go/internal/indexer"
)

// TestFlushKeepsAPendingMarkTouchedWhileItRan covers a flush whose sync is
// still running when the next flush touches the stale mark. The mark then
// belongs to the next flush, and the first one must not remove it.
func TestFlushKeepsAPendingMarkTouchedWhileItRan(t *testing.T) {
	root, codegraphDir := fakeFixture(t)
	mark := filepath.Join(codegraphDir, ".sync-pending")
	d := newFakeDaemon(t, root, nil)
	d.syncFn = func(string, string, indexer.Options) (indexer.Stats, error) {
		if err := os.WriteFile(mark, nil, 0o644); err != nil {
			t.Errorf("touch the stale mark: %v", err)
		}
		// The next flush comes a debounce window later.
		later := time.Now().Add(time.Second)
		if err := os.Chtimes(mark, later, later); err != nil {
			t.Errorf("set the time of the touch: %v", err)
		}
		return indexer.Stats{}, nil
	}

	if err := d.flush(nil); err != nil {
		t.Fatalf("flush: %v", err)
	}

	if _, err := os.Lstat(mark); err != nil {
		t.Errorf("Lstat(%s) = %v, want the mark of the next flush", mark, err)
	}
}
