package graphstore

import (
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/seanb4t/codegraph-go/internal/schema"
)

// setRetrySleepFunc replaces the backoff of retryLocked with sleep for the
// test. It is the one place that swaps the openLockRetrySleep seam.
func setRetrySleepFunc(t *testing.T, sleep func(time.Duration)) {
	t.Helper()
	orig := openLockRetrySleep
	openLockRetrySleep = sleep
	t.Cleanup(func() { openLockRetrySleep = orig })
}

// setRetrySleep is setRetrySleepFunc for a sleep that does not read the
// wait.
func setRetrySleep(t *testing.T, sleep func()) {
	t.Helper()
	setRetrySleepFunc(t, func(time.Duration) { sleep() })
}

// noRetrySleep makes retryLocked's backoff return at once for the test.
func noRetrySleep(t *testing.T) {
	t.Helper()
	setRetrySleep(t, func() {})
}

// countRetrySleeps makes retryLocked's backoff return at once for the test,
// like noRetrySleep, and returns the number of sleeps so far.
func countRetrySleeps(t *testing.T) *atomic.Int64 {
	t.Helper()
	var sleeps atomic.Int64
	setRetrySleep(t, func() { sleeps.Add(1) })
	return &sleeps
}

// TestLockRetryClassifies checks that each classifier turns only the
// lock-held error of its own lock into ErrStoreLocked, and that the helper
// retries only on that error.
func TestLockRetryClassifies(t *testing.T) {
	noRetrySleep(t)
	pebbleHeld := errors.New("lock held by current process")
	for _, tc := range []struct {
		name       string
		errs       []error // one per attempt; the last one repeats
		classify   func(error) error
		wantLocked bool
		wantErr    error
		wantCalls  int
	}{
		{"Pebble lock held, through classifyOpenError", []error{pebbleHeld}, classifyOpenError, true, nil, openLockRetryAttempts},
		{"EWOULDBLOCK, through the flock classifier", []error{syscall.EWOULDBLOCK}, classifyFlockError, true, nil, openLockRetryAttempts},
		{"EACCES, through classifyOpenError", []error{syscall.EACCES}, classifyOpenError, false, syscall.EACCES, 1},
		{"EACCES, through the flock classifier", []error{syscall.EACCES}, classifyFlockError, false, syscall.EACCES, 1},
		{"held once, then free", []error{syscall.EWOULDBLOCK, nil}, classifyFlockError, false, nil, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			got, err := retryLocked(func() (int, error) {
				e := tc.errs[min(calls, len(tc.errs)-1)]
				calls++
				if e != nil {
					return 0, e
				}
				return 42, nil
			}, tc.classify)

			if calls != tc.wantCalls {
				t.Errorf("attempt ran %d times, want %d", calls, tc.wantCalls)
			}
			switch {
			case tc.wantLocked:
				if !errors.Is(err, ErrStoreLocked) {
					t.Errorf("error %v, want ErrStoreLocked", err)
				}
			case tc.wantErr != nil:
				if err != tc.wantErr {
					t.Errorf("error %v, want %v unchanged", err, tc.wantErr)
				}
			default:
				// Positive assertion: a second attempt that succeeds gives its value.
				if err != nil || got != 42 {
					t.Errorf("got %d, %v; want 42 and no error", got, err)
				}
			}
		})
	}
}

// TestLockRetryWaits checks the waits of a retry that never gets the lock.
// They start short and grow, so a short hold costs a short wait.
// They add up to at most the budget. Each one is random inside its range,
// so processes that start together do not retry together.
func TestLockRetryWaits(t *testing.T) {
	var waits []time.Duration
	setRetrySleepFunc(t, func(d time.Duration) { waits = append(waits, d) })

	_, err := retryLocked(func() (int, error) { return 0, syscall.EWOULDBLOCK }, classifyFlockError)
	if !errors.Is(err, ErrStoreLocked) {
		t.Fatalf("error %v, want ErrStoreLocked", err)
	}
	if len(waits) != openLockRetryAttempts-1 {
		t.Fatalf("the retry waited %d times, want %d", len(waits), openLockRetryAttempts-1)
	}

	var total, limits time.Duration
	atMax := make(map[time.Duration]bool)
	for i, w := range waits {
		limit := openLockRetryBackoffs[i]
		if i > 0 && limit < openLockRetryBackoffs[i-1] {
			t.Errorf("the limit of wait %d is %v, shorter than the one before it", i, limit)
		}
		if w < limit/2 || w > limit {
			t.Errorf("wait %d is %v, want it between %v and %v", i, w, limit/2, limit)
		}
		if limit == openLockRetryMaxBackoff {
			atMax[w] = true
		}
		total += w
		limits += limit
	}
	if openLockRetryBackoffs[0] != openLockRetryFirstBackoff {
		t.Errorf("the first limit is %v, want %v", openLockRetryBackoffs[0], openLockRetryFirstBackoff)
	}
	if limits > openLockRetryBudget || limits <= openLockRetryBudget-openLockRetryMaxBackoff {
		t.Errorf("the limits add up to %v, want the last %v of the budget %v", limits, openLockRetryMaxBackoff, openLockRetryBudget)
	}
	if total > limits || total < limits/2 {
		t.Errorf("the waits add up to %v, want between %v and %v", total, limits/2, limits)
	}
	// Most waits have the longest limit. With no random part they are all
	// one value.
	if len(atMax) < 2 {
		t.Errorf("the waits with the limit %v have %d different values, want random waits", openLockRetryMaxBackoff, len(atMax))
	}
}

func TestOpenExistingMissingStore(t *testing.T) {
	t.Run("a missing directory", func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "store")
		if _, err := OpenExisting(dir); err != ErrNotFound {
			t.Fatalf("OpenExisting: %v, want ErrNotFound", err)
		}
		if _, err := os.Lstat(dir); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("Lstat(%s) = %v, want the directory still missing", dir, err)
		}
	})
	t.Run("an empty directory", func(t *testing.T) {
		dir := t.TempDir()
		if _, err := OpenExisting(dir); err != ErrNotFound {
			t.Fatalf("OpenExisting: %v, want ErrNotFound", err)
		}
		entries, err := os.ReadDir(dir)
		if err != nil || len(entries) != 0 {
			t.Fatalf("the directory holds %d entries, %v; want none, so no LOCK file", len(entries), err)
		}
	})
	// Positive assertion: an existing store opens, and its metadata reads.
	t.Run("an existing store", func(t *testing.T) {
		dir := t.TempDir()
		created, err := Open(dir)
		if err != nil {
			t.Fatalf("Open: %v", err)
		}
		w, err := created.NewWriter()
		if err != nil {
			t.Fatalf("NewWriter: %v", err)
		}
		if err := w.PutMeta(&schema.Meta{NodeCount: 7}); err != nil {
			t.Fatalf("PutMeta: %v", err)
		}
		if err := w.Commit(); err != nil {
			t.Fatalf("Commit: %v", err)
		}
		if err := created.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}

		s, err := OpenExisting(dir)
		if err != nil {
			t.Fatalf("OpenExisting: %v", err)
		}
		defer s.Close()
		r, err := s.Snapshot()
		if err != nil {
			t.Fatalf("Snapshot: %v", err)
		}
		defer r.Close()
		meta, err := r.GetMeta()
		if err != nil || meta.GetNodeCount() != 7 {
			t.Fatalf("GetMeta = %v, %v; want node count 7", meta, err)
		}
	})
}
