package graphstore

import (
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/cockroachdb/pebble/v2"
	"google.golang.org/protobuf/proto"

	"github.com/seanb4t/codegraph-go/internal/flock"
	"github.com/seanb4t/codegraph-go/internal/graphstore/lockwait"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

// ErrNotFound is returned by Reader lookups when the requested record does
// not exist. Callers compare against this sentinel rather than importing
// pebble to check pebble.ErrNotFound directly — reaching for the engine's
// own error type outside this package would itself be a D-04a bypass.
var ErrNotFound = errors.New("graphstore: not found")

// ErrClosed is returned by Snapshot, NewWriter, and Export once the store
// has been Closed, instead of letting the call reach pebble's own
// closed-DB panic path (pebble/v2 panics rather than returning an error
// once its *pebble.DB is closed — verified against db.go's NewSnapshot
// and applyInternal). Commit on a Writer obtained just before Close is a
// harder race to close entirely without additional coordination and is
// not guarded by this sentinel.
var ErrClosed = errors.New("graphstore: store is closed")

// metaRecordName is the single well-known meta/ key name under which the
// store's Meta record (schema version, aggregate counts, health) lives.
const metaRecordName = "schema"

// pebbleStore is one caller's handle on a store. It is the sole holder of
// a *pebble.DB in the whole module (D-04). Every other package reaches the
// graph exclusively through the GraphStore/Reader/Writer/EdgeIterator
// interfaces declared in store.go — the depguard rule graphstore-owns-pebble
// in .golangci.yml enforces this (D-04a).
//
// Several pebbleStore values of one process can point at one dbHandle
// (shared.go): each open of a store that this process already has open
// takes the handle of the first open. closed and mu belong to one
// pebbleStore, so a caller that closes its store does not close the store
// of another caller. The Pebble database closes when the last of them
// closes.
//
// mu (WR-01) guards the closed-check-then-Pebble-call sequence in
// Snapshot/NewWriter/Export as one atomic critical section against a
// concurrent Close of the same pebbleStore: Close takes mu's exclusive
// Lock, so it cannot mark the store closed and release its handle while
// any of those three calls is mid-flight holding RLock, and any call
// arriving after Close has released the lock is guaranteed to observe
// closed==true and return ErrClosed before ever touching db again
// (pebble/v2 panics, rather than returning an error, once its *pebble.DB
// is closed).
//
// Commit on a Writer already obtained via NewWriter remains outside mu's
// protection — that race (a Writer whose Commit races a subsequent Close)
// is a harder problem this fix does not attempt, consistent with
// ErrClosed's existing doc.
type pebbleStore struct {
	// db is the database of handle. It is valid until the last user of
	// handle closes.
	db     *pebble.DB
	mu     sync.RWMutex
	closed atomic.Bool

	// handle owns db and the shared swap lock of the store (locks.go).
	// This pebbleStore is one user of it from open to Close.
	handle *dbHandle
}

// The constants below bound the retry of an open that meets a held lock
// (03-REVIEW.md CR-01). Pebble holds an EXCLUSIVE directory LOCK for as
// long as a process has the store open, also for a read. So an open
// collides with every other process that has the store open: a second
// `serve --mcp` session, a `codegraph` query, or a full index in its
// exchange.
//
// The wait before a retry starts at openLockRetryFirstBackoff, doubles up
// to openLockRetryMaxBackoff, and the waits add up to at most
// openLockRetryBudget. Each wait is a random time between half of that
// value and all of it. Without the random part, processes that start
// together retry together, and one of them gets the store on each retry.
// A holder that stays past the budget still surfaces the lock
// error to the caller: this is a retry, never an unbounded block.
//
// An open does not collide with another open of the same process: the two
// share one handle (shared.go). The retry covers one moment inside a
// process, the close of the last user of a handle, during which the
// Pebble lock is still held.
const (
	openLockRetryBudget       = 5 * time.Second
	openLockRetryFirstBackoff = 5 * time.Millisecond
	openLockRetryMaxBackoff   = 100 * time.Millisecond
)

// openLockRetryBackoffs holds the longest wait before each attempt after
// the first one. openLockRetryAttempts is the number of attempts.
var (
	openLockRetryBackoffs = lockRetryBackoffs(openLockRetryFirstBackoff, openLockRetryMaxBackoff, openLockRetryBudget)
	openLockRetryAttempts = len(openLockRetryBackoffs) + 1
)

// lockRetryBackoffs returns waits that start at first, double up to limit,
// and add up to at most budget.
func lockRetryBackoffs(first, limit, budget time.Duration) []time.Duration {
	var waits []time.Duration
	for wait, total := first, time.Duration(0); total+wait <= budget; wait = min(2*wait, limit) {
		waits = append(waits, wait)
		total += wait
	}
	return waits
}

// openLockRetrySleep is Open's between-attempts sleep, hoisted behind an
// unexported package var (03-REVIEW.md IN-02) so open_lock_test.go can
// event-synchronize the holder's release on the retry loop's own attempt
// boundaries instead of racing a wall-clock guess under parallel CI load —
// the same test-only control-seam convention internal/daemon's onSyncStart
// established. Production behavior is unchanged: the var has no exported
// setter.
//
// It defaults to lockwait.Sleep and not to time.Sleep, so that a test of
// another package, which cannot reach this var, can skip the waits of a
// lock that it holds to the end of the retry (locktest.SkipRetryWaits).
var openLockRetrySleep = lockwait.Sleep

// ErrStoreLocked is the exported sentinel for a store that a lock keeps
// out of reach after the bounded retry. The callers (the daemon's flush
// requeue, serve's startup-reconcile downgrade) branch on it with
// errors.Is (03-REVIEW-2.md CR-01/WR-01).
//
// Three holders give it: another process that has the store open (the
// Pebble directory lock), a holder of a flock beside the store (the swap
// lock or the writer lock), and this process while it closes its last
// handle of the store (errHandleClosing).
//
// Classification happens at the call that made the error and nowhere
// else: classifyOpenError on an error from pebble.Open or
// pebble.LockDirectory, classifyFlockError on an error from internal/flock
// — the seams where the error's provenance is unambiguous. So raw
// string/errno sniffing never runs against arbitrary error chains: an
// EACCES propagated up an indexer.Sync chain (unreadable source file,
// WalkDir failure) structurally cannot match this sentinel. The
// platform-specific raw matching lives in isLockHeldOS (locked_unix.go /
// locked_windows.go), build-tagged because pebble's two vfs lock
// implementations fail in entirely different shapes (fcntl EAGAIN + an
// in-process map's message on unix; ERROR_SHARING_VIOLATION from
// CreateFile(share=0) on windows, which has no in-process map at all).
//
// Lives in graphstore, the sole pebble-aware package (D-04a) — no other
// package may reach for pebble's error shapes directly.
var ErrStoreLocked = errors.New("graphstore: store lock held")

// classifyOpenError wraps a failure to take Pebble's directory lock in
// ErrStoreLocked when it matches the running platform's lock-held shape
// (isLockHeldOS) and returns every other error unchanged. It is a
// classifier for retryLocked, with an attempt of pebble.Open or of
// pebble.LockDirectory, which take the same lock and fail in the same
// shapes. The classification is valid solely for errors of those two calls
// — applied to an arbitrary chain (e.g. indexer.Sync's), the raw errno
// matching would misroute filesystem errors into the lock degrade/requeue
// paths (03-REVIEW-2.md WR-01).
func classifyOpenError(err error) error {
	if err == nil {
		return nil
	}
	if isLockHeldOS(err) {
		return fmt.Errorf("%w: %v", ErrStoreLocked, err)
	}
	return err
}

// Open opens (creating if necessary) a pebble/v2-backed GraphStore at dir.
//
// If this process already has the store at dir open, Open returns a store
// on the same Pebble database at once. A reader that takes a snapshot
// during a commit of another user sees the graph from before that commit
// or from after it.
//
// CR-01 (03-REVIEW.md): if another process holds the store, Open retries
// on a bounded backoff (openLockRetryBackoffs, at most openLockRetryBudget)
// before it surfaces the error. A brief wait converts the common transient
// collision (an in-flight incremental sync of another session) into
// success instead of an agent-visible error. Any non-lock error returns
// immediately and unchanged; a lock still held after the final attempt
// surfaces wrapped in ErrStoreLocked (errors.Is-able).
func Open(dir string) (GraphStore, error) {
	s, err := open(dir, false)
	if err != nil {
		return nil, err
	}
	return s, nil
}

// OpenStaging opens (creating if necessary) a store that a full index
// builds and then places with ReplaceStore. It opens with the write-ahead
// log off: a crash discards a staging store anyway, so the log buys
// nothing and costs a second write of every record. The Close of a staging
// store flushes its memtables first, because without the log the
// unflushed data is otherwise lost.
//
// A staging store has one owner, so it never shares a handle: a second
// open of dir under the same spelling in this process fails with
// ErrStoreLocked. Pebble keys its locks of one process by the path it was
// given, so the caller must not open a staging store under two spellings.
func OpenStaging(dir string) (GraphStore, error) {
	s, err := open(dir, true)
	if err != nil {
		return nil, err
	}
	return s, nil
}

// open returns a store on the handle of the store at dir. A staging open
// makes a handle of its own with the write-ahead log off (OpenStaging).
// Every other open uses the shared handle of dir (shared.go).
func open(dir string, staging bool) (*pebbleStore, error) {
	var (
		h   *dbHandle
		err error
	)
	if staging {
		h, err = retryLocked(func() (*dbHandle, error) {
			resolved, err := resolveStorePath(dir)
			if err != nil {
				return nil, fmt.Errorf("graphstore: resolve %s to open the staging store: %w", dir, err)
			}
			h := &dbHandle{staging: true}
			if err := h.open(resolved); err != nil {
				return nil, err
			}
			return h, nil
		}, alreadyClassified)
	} else {
		h, err = openShared(dir)
	}
	if err != nil {
		return nil, err
	}
	return &pebbleStore{db: h.db, handle: h}, nil
}

// retryLocked calls attempt until it succeeds, on the bounded backoff of
// openLockRetryBackoffs. classify turns a
// lock-held error of that attempt into ErrStoreLocked. retryLocked tries
// again while classify returns ErrStoreLocked, and returns every other
// error at once. When the attempts run out, it returns the last classified
// error.
//
// Each caller passes the classifier of its own lock: classifyOpenError for
// Pebble's directory lock, classifyFlockError for an flock, and
// alreadyClassified for an attempt that classifies at its own calls.
func retryLocked[T any](attempt func() (T, error), classify func(error) error) (T, error) {
	var (
		zero    T
		lastErr error
	)
	for n := range openLockRetryAttempts {
		if n > 0 {
			half := openLockRetryBackoffs[n-1] / 2
			openLockRetrySleep(half + rand.N(half+1))
		}
		v, err := attempt()
		if err == nil {
			return v, nil
		}
		lastErr = classify(err)
		if !errors.Is(lastErr, ErrStoreLocked) {
			break
		}
	}
	return zero, lastErr
}

// classifyFlockError wraps a lock-held failure of internal/flock in
// ErrStoreLocked and returns every other error unchanged. It is a
// classifier for retryLocked, valid only for the errors of an flock
// attempt.
func classifyFlockError(err error) error {
	if flock.IsHeld(err) {
		return fmt.Errorf("%w: %v", ErrStoreLocked, err)
	}
	return err
}

// manifestMarkerPrefix is the prefix of the marker file that names the
// current manifest of a Pebble store. A directory without one holds no
// store.
const manifestMarkerPrefix = "marker.manifest."

// OpenExisting opens the store at dir like Open, but it never creates one.
// If dir is missing or holds no store, it returns ErrNotFound and leaves
// the filesystem as it was.
func OpenExisting(dir string) (GraphStore, error) {
	s, err := openExisting(dir)
	if err != nil {
		return nil, err
	}
	return s, nil
}

// openExisting looks for the store before it calls open. Pebble's own
// ErrorIfNotExists does not serve: it creates the directory and its LOCK
// file before it fails.
func openExisting(dir string) (*pebbleStore, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if !slices.ContainsFunc(entries, func(e os.DirEntry) bool {
		return strings.HasPrefix(e.Name(), manifestMarkerPrefix)
	}) {
		return nil, ErrNotFound
	}
	return open(dir, false)
}

// checkpointHook, if not nil, runs while Checkpoint has its source open. A
// test sets it to hold that handle open.
var checkpointHook func()

// Checkpoint copies the store at srcDir into destDir, using hard links
// where the filesystem allows. destDir must not exist. The source is opened
// with Open, so a source that another process holds fails with
// ErrStoreLocked after Open's retries. A missing srcDir is an error, not a
// new empty store.
func Checkpoint(srcDir, destDir string) (err error) {
	if _, err := os.Stat(srcDir); err != nil {
		return err
	}
	src, err := open(srcDir, false)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, src.Close()) }()
	if checkpointHook != nil {
		checkpointHook()
	}
	return src.db.Checkpoint(destDir)
}

// Snapshot returns a consistent, point-in-time Reader (INDX-05): Pebble
// snapshots do not pin memtables or block the writer, so this call is
// lock-free with respect to any in-flight Writer. It IS guarded (RLock,
// WR-01) against a concurrent Close.
func (s *pebbleStore) Snapshot() (Reader, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed.Load() {
		return nil, ErrClosed
	}
	return &pebbleReader{snap: s.db.NewSnapshot()}, nil
}

// NewWriter returns a batched Writer. It wraps a plain Pebble Batch, not an
// IndexedBatch: this write path needs no read-your-writes within the
// batch, and an indexed batch is slower for inserts. It IS guarded (RLock,
// WR-01) against a concurrent Close.
func (s *pebbleStore) NewWriter() (Writer, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.closed.Load() {
		return nil, ErrClosed
	}
	return &pebbleWriter{batch: s.db.NewBatch()}, nil
}

// Close ends this caller's use of the store. The Pebble database closes
// when the last caller of its handle closes. Safe to call more than once:
// the first call marks the store closed (so subsequent
// Snapshot/NewWriter/Export calls observe ErrClosed) and releases the
// handle one time; every call after that is a no-op. Takes mu's exclusive
// Lock (WR-01) so it cannot run concurrently with any in-flight
// Snapshot/NewWriter/Export call.
func (s *pebbleStore) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed.Swap(true) {
		return nil
	}
	return s.handle.release()
}

// getter is satisfied by both *pebble.DB and *pebble.Snapshot; it is the
// minimal shape getProto needs to look up a single key.
type getter interface {
	Get(key []byte) (value []byte, closer io.Closer, err error)
}

// getProto looks up key via g and unmarshals its value into msg. It
// returns ErrNotFound (never the underlying pebble.ErrNotFound) when the
// key is absent, so callers never need to import pebble to interpret a
// miss.
func getProto(g getter, key []byte, msg proto.Message) error {
	val, closer, err := g.Get(key)
	if err != nil {
		if errors.Is(err, pebble.ErrNotFound) {
			return ErrNotFound
		}
		return err
	}
	defer closer.Close()
	return proto.Unmarshal(val, msg)
}

// pebbleReader is the Reader implementation. Every read goes through a
// single Pebble snapshot captured at construction time, so every
// GetX/IterateEdges call on one pebbleReader observes the same consistent,
// point-in-time view (INDX-05).
type pebbleReader struct {
	snap   *pebble.Snapshot
	closed atomic.Bool
}

func (r *pebbleReader) GetNode(id string) (*schema.Node, error) {
	var n schema.Node
	if err := getProto(r.snap, nodeKey(id), &n); err != nil {
		return nil, err
	}
	return &n, nil
}

func (r *pebbleReader) GetFile(path string) (*schema.File, error) {
	var f schema.File
	if err := getProto(r.snap, fileKey(path), &f); err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *pebbleReader) GetMeta() (*schema.Meta, error) {
	var m schema.Meta
	if err := getProto(r.snap, metaKey(metaRecordName), &m); err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *pebbleReader) IterateEdges(srcPrefix string) (EdgeIterator, error) {
	// srcPrefix == "" means "every edge" (D-04 — the reverse-adjacency
	// builder's single full-namespace scan), not "edges whose source is
	// the empty string". edgeSrcPrefix("") length-prefixes an empty src
	// segment, which — being a real, addressable (if never-written)
	// segment value in the appendSegment encoding — would otherwise
	// bound the scan to just that empty-src slice of the keyspace
	// instead of the whole e/ namespace. Mirror IterateNodes/
	// IterateFiles' whole-namespace-prefix pattern for this case.
	var lower []byte
	if srcPrefix == "" {
		lower = []byte{prefixEdge}
	} else {
		lower = edgeSrcPrefix(srcPrefix)
	}
	upper := rangeUpperBound(lower)
	iter, err := r.snap.NewIter(&pebble.IterOptions{LowerBound: lower, UpperBound: upper})
	if err != nil {
		return nil, err
	}
	return &pebbleEdgeIterator{iter: iter}, nil
}

func (r *pebbleReader) IterateNodes() (NodeIterator, error) {
	lower := []byte{prefixNode}
	upper := rangeUpperBound(lower)
	iter, err := r.snap.NewIter(&pebble.IterOptions{LowerBound: lower, UpperBound: upper})
	if err != nil {
		return nil, err
	}
	return &pebbleNodeIterator{iter: iter}, nil
}

func (r *pebbleReader) IterateFiles() (FileIterator, error) {
	lower := []byte{prefixFile}
	upper := rangeUpperBound(lower)
	iter, err := r.snap.NewIter(&pebble.IterOptions{LowerBound: lower, UpperBound: upper})
	if err != nil {
		return nil, err
	}
	return &pebbleFileIterator{iter: iter}, nil
}

// IterateExcludedFiles returns an iterator over the whole c/ namespace
// (Phase 10 D-05) — a single contiguous range scan, mirroring
// IterateFiles exactly.
func (r *pebbleReader) IterateExcludedFiles() (ExcludedFileIterator, error) {
	lower := []byte{prefixExcludedFile}
	upper := rangeUpperBound(lower)
	iter, err := r.snap.NewIter(&pebble.IterOptions{LowerBound: lower, UpperBound: upper})
	if err != nil {
		return nil, err
	}
	return &pebbleExcludedFileIterator{iter: iter}, nil
}

// IterateFileIndex bounds a scan to exactly path's own x/ file-index
// entries — both its node and edge sub-ranges together (Phase 4 D-02).
func (r *pebbleReader) IterateFileIndex(path string) (FileIndexIterator, error) {
	lower := fileIndexPrefix(path)
	upper := rangeUpperBound(lower)
	iter, err := r.snap.NewIter(&pebble.IterOptions{LowerBound: lower, UpperBound: upper})
	if err != nil {
		return nil, err
	}
	return &pebbleFileIndexIterator{iter: iter}, nil
}

// Close releases the underlying Pebble snapshot. Safe to call more than
// once: *pebble.Snapshot.Close() panics on a second invocation, so repeat
// calls after the first are a no-op.
func (r *pebbleReader) Close() error {
	if r.closed.Swap(true) {
		return nil
	}
	return r.snap.Close()
}

// pebbleEdgeIterator adapts a *pebble.Iterator ranging over one edge
// namespace prefix to the EdgeIterator interface.
type pebbleEdgeIterator struct {
	iter    *pebble.Iterator
	started bool
	cur     *schema.Edge
	err     error
}

func (it *pebbleEdgeIterator) Next() bool {
	if it.err != nil {
		return false
	}
	var ok bool
	if !it.started {
		it.started = true
		ok = it.iter.First()
	} else {
		ok = it.iter.Next()
	}
	if !ok {
		if err := it.iter.Error(); err != nil {
			it.err = err
		}
		return false
	}
	var e schema.Edge
	if err := proto.Unmarshal(it.iter.Value(), &e); err != nil {
		it.err = err
		return false
	}
	it.cur = &e
	return true
}

func (it *pebbleEdgeIterator) Edge() *schema.Edge { return it.cur }
func (it *pebbleEdgeIterator) Err() error         { return it.err }
func (it *pebbleEdgeIterator) Close() error       { return it.iter.Close() }

// pebbleNodeIterator adapts a *pebble.Iterator ranging over the whole n/
// namespace to the NodeIterator interface.
type pebbleNodeIterator struct {
	iter    *pebble.Iterator
	started bool
	cur     *schema.Node
	err     error
}

func (it *pebbleNodeIterator) Next() bool {
	if it.err != nil {
		return false
	}
	var ok bool
	if !it.started {
		it.started = true
		ok = it.iter.First()
	} else {
		ok = it.iter.Next()
	}
	if !ok {
		if err := it.iter.Error(); err != nil {
			it.err = err
		}
		return false
	}
	var n schema.Node
	if err := proto.Unmarshal(it.iter.Value(), &n); err != nil {
		it.err = err
		return false
	}
	it.cur = &n
	return true
}

func (it *pebbleNodeIterator) Node() *schema.Node { return it.cur }
func (it *pebbleNodeIterator) Err() error         { return it.err }
func (it *pebbleNodeIterator) Close() error       { return it.iter.Close() }

// pebbleFileIterator adapts a *pebble.Iterator ranging over the whole f/
// namespace to the FileIterator interface.
type pebbleFileIterator struct {
	iter    *pebble.Iterator
	started bool
	cur     *schema.File
	err     error
}

func (it *pebbleFileIterator) Next() bool {
	if it.err != nil {
		return false
	}
	var ok bool
	if !it.started {
		it.started = true
		ok = it.iter.First()
	} else {
		ok = it.iter.Next()
	}
	if !ok {
		if err := it.iter.Error(); err != nil {
			it.err = err
		}
		return false
	}
	var f schema.File
	if err := proto.Unmarshal(it.iter.Value(), &f); err != nil {
		it.err = err
		return false
	}
	it.cur = &f
	return true
}

func (it *pebbleFileIterator) File() *schema.File { return it.cur }

// RawKey returns the underlying Pebble iterator's current key, valid until
// the next Next/Close call (FileIterator.RawKey's doc comment, Phase 10
// CR-01).
func (it *pebbleFileIterator) RawKey() []byte { return it.iter.Key() }
func (it *pebbleFileIterator) Err() error     { return it.err }
func (it *pebbleFileIterator) Close() error   { return it.iter.Close() }

// pebbleExcludedFileIterator adapts a *pebble.Iterator ranging over the
// whole c/ namespace to the ExcludedFileIterator interface (Phase 10
// D-05) — a renamed copy of pebbleFileIterator's shape, unmarshaling
// schema.ExcludedFile instead of schema.File.
type pebbleExcludedFileIterator struct {
	iter    *pebble.Iterator
	started bool
	cur     *schema.ExcludedFile
	err     error
}

func (it *pebbleExcludedFileIterator) Next() bool {
	if it.err != nil {
		return false
	}
	var ok bool
	if !it.started {
		it.started = true
		ok = it.iter.First()
	} else {
		ok = it.iter.Next()
	}
	if !ok {
		if err := it.iter.Error(); err != nil {
			it.err = err
		}
		return false
	}
	var x schema.ExcludedFile
	if err := proto.Unmarshal(it.iter.Value(), &x); err != nil {
		it.err = err
		return false
	}
	it.cur = &x
	return true
}

func (it *pebbleExcludedFileIterator) ExcludedFile() *schema.ExcludedFile { return it.cur }

// RawKey mirrors pebbleFileIterator.RawKey (Phase 10 CR-01).
func (it *pebbleExcludedFileIterator) RawKey() []byte { return it.iter.Key() }
func (it *pebbleExcludedFileIterator) Err() error     { return it.err }
func (it *pebbleExcludedFileIterator) Close() error   { return it.iter.Close() }

// pebbleFileIndexIterator adapts a *pebble.Iterator ranging over one
// file's x/ index prefix to the FileIndexIterator interface. Unlike the
// other iterators above, the x/ namespace stores no value payload — every
// field of the decoded FileIndexEntry comes straight from the key bytes
// (decodeFileIndexKey), since the key itself is the reference (Phase 4
// D-02, mirrors pebbleNodeIterator's started/err/Next() discipline).
type pebbleFileIndexIterator struct {
	iter    *pebble.Iterator
	started bool
	cur     FileIndexEntry
	err     error
}

func (it *pebbleFileIndexIterator) Next() bool {
	if it.err != nil {
		return false
	}
	var ok bool
	if !it.started {
		it.started = true
		ok = it.iter.First()
	} else {
		ok = it.iter.Next()
	}
	if !ok {
		if err := it.iter.Error(); err != nil {
			it.err = err
		}
		return false
	}
	entry, err := decodeFileIndexKey(it.iter.Key())
	if err != nil {
		it.err = err
		return false
	}
	it.cur = entry
	return true
}

func (it *pebbleFileIndexIterator) Entry() FileIndexEntry { return it.cur }
func (it *pebbleFileIndexIterator) Err() error            { return it.err }
func (it *pebbleFileIndexIterator) Close() error          { return it.iter.Close() }

// decodeFileIndexKey reconstructs a FileIndexEntry from a raw x/ namespace
// key: [prefixFileIndex][path segment][marker byte][node-id segment |
// src/kind/dst segments]. The path segment's value is not decoded into
// the result — IterateFileIndex's caller already supplied path as the
// scan bound — only skipped over to reach the marker byte.
func decodeFileIndexKey(key []byte) (FileIndexEntry, error) {
	if len(key) == 0 || key[0] != prefixFileIndex {
		return FileIndexEntry{}, fmt.Errorf("graphstore: file-index key missing prefixFileIndex: %x", key)
	}
	_, offset, err := decodeSegment(key, 1)
	if err != nil {
		return FileIndexEntry{}, fmt.Errorf("graphstore: decode file-index path segment: %w", err)
	}
	if offset >= len(key) {
		return FileIndexEntry{}, fmt.Errorf("graphstore: file-index key missing marker byte: %x", key)
	}
	marker := key[offset]
	offset++

	switch marker {
	case fileIndexKindNode:
		nodeID, _, err := decodeSegment(key, offset)
		if err != nil {
			return FileIndexEntry{}, fmt.Errorf("graphstore: decode file-index node id: %w", err)
		}
		return FileIndexEntry{IsNode: true, NodeID: nodeID}, nil
	case fileIndexKindEdge:
		src, offset, err := decodeSegment(key, offset)
		if err != nil {
			return FileIndexEntry{}, fmt.Errorf("graphstore: decode file-index edge source: %w", err)
		}
		kind, offset, err := decodeSegment(key, offset)
		if err != nil {
			return FileIndexEntry{}, fmt.Errorf("graphstore: decode file-index edge kind: %w", err)
		}
		dst, _, err := decodeSegment(key, offset)
		if err != nil {
			return FileIndexEntry{}, fmt.Errorf("graphstore: decode file-index edge target: %w", err)
		}
		return FileIndexEntry{Source: src, Kind: kind, Target: dst}, nil
	default:
		return FileIndexEntry{}, fmt.Errorf("graphstore: unknown file-index marker byte %#x", marker)
	}
}
