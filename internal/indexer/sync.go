package indexer

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"sort"
	"sync"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/seanb4t/codegraph-go/internal/graphstore"
	"github.com/seanb4t/codegraph-go/internal/indexer/discover"
	"github.com/seanb4t/codegraph-go/internal/indexer/gobuild"
	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/indexer/nodeid"
	"github.com/seanb4t/codegraph-go/internal/indexer/resolve"
	"github.com/seanb4t/codegraph-go/internal/indexer/symbols"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

// syncBeforeCommitHook, if not nil, runs in Sync just before its one
// commit, while Sync has the store open. A test sets it to read the store
// at that moment.
var syncBeforeCommitHook func()

// syncBeforeLockHook, if not nil, runs in Sync after its first read of the
// metadata and before it takes the writer lock, on the incremental path
// and on the path of a full index. A test sets it to change the store in
// that gap.
var syncBeforeLockHook func()

// syncReparsedHook, if not nil, gets the paths of the files that an
// incremental sync reparsed, in path order, just before its commit. Sync
// does not call it when no file changed. A test sets it to see which files
// an edit reaches.
var syncReparsedHook func(paths []string)

// ErrStoreNewer is the sentinel of the error that Sync returns for a store
// that a newer indexer wrote. errors.Is matches a *StoreNewerError against
// it.
var ErrStoreNewer = errors.New("a newer codegraph wrote this index")

// StoreNewerError is the refusal of Sync to write to a store whose
// revision is higher than the revision of this binary.
type StoreNewerError struct {
	// Store is the revision that the store records, and Binary is
	// schema.ExtractorRevision.
	Store, Binary uint32
}

func (e *StoreNewerError) Error() string {
	return fmt.Sprintf("%v (index revision %d, this codegraph has %d): %s",
		ErrStoreNewer, e.Store, e.Binary, schema.NewerIndexAdvice)
}

// Is reports whether target is ErrStoreNewer.
func (e *StoreNewerError) Is(target error) bool { return target == ErrStoreNewer }

// refuseNewerStore returns a *StoreNewerError for a metadata record with a
// higher revision than this binary, and nil for each other record.
func refuseNewerStore(meta *schema.Meta) error {
	if store := meta.GetExtractorRevision(); store > schema.ExtractorRevision {
		return &StoreNewerError{Store: store, Binary: schema.ExtractorRevision}
	}
	return nil
}

// errStoreNeedsRebuild is what syncIncremental returns when it needs a full
// index: for a store that it cannot use when the writer lock is held, for a
// file with a new build constraint, and, as a *syncTooLargeError, for a sync
// that must reparse too many files.
var errStoreNeedsRebuild = errors.New("the store needs a full index")

// needsRebuild reports whether an incremental sync cannot use the store
// that meta describes: an older indexer or a binary of another platform
// wrote it, or it lacks a flag that stampCapabilities sets.
func needsRebuild(meta *schema.Meta, platform gobuild.Platform) bool {
	return meta.GetExtractorRevision() < schema.ExtractorRevision || !schema.IsForPlatform(meta, platform.String()) ||
		!meta.GetHasFileIndex() || !meta.GetHasUnresolvedNames() || !meta.GetHasDeclaredModuleKeys() ||
		!meta.GetHasMethodSpecs() || !meta.GetHasGroupedVars() || !meta.GetHasUniqueDeclIds() ||
		!meta.GetHasDataSymbols() || !meta.GetHasCPrototypes()
}

// Sync performs an incremental update of the graph at storeDir against the
// current on-disk state of repoRoot (INDX-03): only content-hash-changed
// files, plus their direct call-graph dependents, the files waiting on
// a symbol this sync adds, and the files whose edges depend on a fact of
// another file that this sync changes (sync_bindings.go, sync_owners.go,
// sync_methods.go and sync_includes.go), are reparsed;
// a changed build constraint of a Go file, a store of another platform, and
// a reparse of too many files (tooLargeForSync) run a full index instead;
// changed/deleted files' subgraphs are pruned via the x/ file-owned
// secondary index (D-02); and the whole prune+write lands in exactly ONE
// atomic Writer commit (D-01b — never per-symbol). One routine, three
// callers: `codegraph sync`, the debounced daemon cycle, and MCP-reconnect
// reconcile — see 04-RESEARCH.md Pattern 1 for the algorithm this
// implements.
//
// Sync mirrors Run's open-once/Close-on-every-path lifecycle (D-04), but
// performs a store-seeded incremental resolve instead of a from-scratch
// one: the global symbol index is seeded from the store's own committed
// nodes (loadStoreView's symbols), not just the reparse batch, so a
// reference into an unchanged file still resolves (RESEARCH Pitfall 1).
func Sync(repoRoot, storeDir string, opts Options) (Stats, error) {
	start := time.Now()

	rebuild, err := needsFileIndexBackfill(storeDir, opts.defaultPlatform())
	if err != nil {
		return Stats{}, err
	}
	if syncBeforeLockHook != nil {
		syncBeforeLockHook()
	}
	var tooLarge *syncTooLargeError
	if !rebuild {
		stats, err := syncIncremental(repoRoot, storeDir, opts, start)
		if !errors.Is(err, errStoreNeedsRebuild) {
			return stats, err
		}
		tooLarge, _ = errors.AsType[*syncTooLargeError](err)
	}
	// The sync needs a full index, by the check above or by a check of
	// syncIncremental under the writer lock. Sync delegates to the
	// from-scratch code path of Run, which stamps each capability flag
	// and the revision, so a later Sync can use the store. The full index
	// refuses a store whose revision went above this binary since the
	// last check.
	opts.refuseNewerStore = true
	stats, err := run(context.Background(), repoRoot, storeDir, opts)
	stats.FilesReparsed = stats.Files
	stats.Duration = time.Since(start)
	if err == nil && tooLarge != nil {
		stats.TooLargeForSync = &tooLarge.count
	}
	return stats, err
}

// syncIncremental is the incremental path of Sync. When the change needs a
// full index, it writes nothing and returns errStoreNeedsRebuild. It counts
// the files to reparse before each parse, because the count grows with the
// files that depend on the parsed ones. Its caller runs the full index
// after this function released the lock, because the full index takes the
// lock itself.
func syncIncremental(repoRoot, storeDir string, opts Options, start time.Time) (Stats, error) {
	// A sync is a writer of the store, so it holds the writer lock from
	// here to its end. A full index holds the same lock for its whole
	// run, so a sync during a full index returns ErrStoreLocked, which
	// the callers of Sync already handle. The lock comes after the
	// backfill check, because the backfill is a full index and takes the
	// lock itself.
	writerLock, err := graphstore.LockWriter(storeDir)
	if err != nil {
		return Stats{}, err
	}
	defer writerLock.Close()

	// ENG-04/D-05: resolve HEAD exactly once for this Sync invocation,
	// before either of the two write sites below construct Meta. HEAD can
	// move mid-run (a rebase, a checkout, a concurrent commit), and this
	// call's two write sites are mutually exclusive per invocation (the
	// mtime-refresh-only early return below, or the incremental path
	// further down) — so resolving once here, rather than at each site,
	// both satisfies "resolved once per operation" and avoids adding a
	// subprocess to the mtime-refresh-only path, which otherwise does no
	// process work at all.
	headCommitSHA := resolveHeadCommitSHA(repoRoot)

	store, err := graphstore.Open(storeDir)
	if err != nil {
		return Stats{}, err
	}
	defer store.Close()

	r0, err := store.Snapshot()
	if err != nil {
		return Stats{}, err
	}
	defer r0.Close()

	meta, err := r0.GetMeta()
	if err != nil {
		return Stats{}, err
	}
	// The wait for the writer lock can outlast a write by another binary,
	// so the metadata is judged again under the lock.
	if err := refuseNewerStore(meta); err != nil {
		return Stats{}, err
	}
	platform := opts.defaultPlatform()
	if needsRebuild(meta, platform) {
		return Stats{}, errStoreNeedsRebuild
	}

	workers := opts.Workers
	if workers <= 0 {
		workers = DefaultWorkers()
	}

	// Phase 10 D-07: DiscoverAll's exclusion-reason list (discovery.Excluded)
	// feeds the c/ namespace diff below (loadStoredExclusions +
	// diffExclusions), the same walk result Files/ModulePath come from.
	discovery, err := discover.DiscoverAll(repoRoot)
	if err != nil {
		return Stats{}, err
	}
	files, modulePath := discovery.Files, discovery.ModulePath

	discovered := make(map[string]discover.DiscoveredFile, len(files))
	for _, f := range files {
		discovered[f.RelPath] = f
	}

	// Stat pre-filter -> content-hash confirm (D-01a).
	var added, modified []discover.DiscoveredFile
	// mtimeRefresh (WR-03) collects files whose stat metadata (mtime/size)
	// differs from the stored File record but whose recomputed content
	// hash still matches — a touch, a git checkout with no real content
	// change, or a mtime-only editor save. These are NOT reparsed for
	// their content (it is unchanged), though one can be reparsed as a
	// dependent. The stored File record's stale
	// mtime/size must still be refreshed to the current on-disk values;
	// otherwise every subsequent Sync re-fails this cheap stat check for
	// the same file, forever, and pays the full contentHash read+hash cost
	// again each time.
	var mtimeRefresh []*schema.File
	for _, f := range files {
		stored, err := r0.GetFile(f.RelPath)
		if err != nil {
			if err != graphstore.ErrNotFound {
				return Stats{}, err
			}
			added = append(added, f)
			continue
		}
		if stored.GetMtimeUnixNs() == f.MtimeUnixNs && stored.GetSizeBytes() == f.SizeBytes {
			continue
		}
		hash, err := contentHash(f.AbsPath)
		if err != nil {
			return Stats{}, err
		}
		if hash == stored.GetContentHash() {
			refreshed := proto.Clone(stored).(*schema.File)
			refreshed.MtimeUnixNs = f.MtimeUnixNs
			refreshed.SizeBytes = f.SizeBytes
			mtimeRefresh = append(mtimeRefresh, refreshed)
			continue
		}
		modified = append(modified, f)
	}

	// Deleted: a stored File whose path is no longer discovered.
	var deleted []string
	fit, err := r0.IterateFiles()
	if err != nil {
		return Stats{}, err
	}
	for fit.Next() {
		p := fit.File().GetPath()
		if _, ok := discovered[p]; !ok {
			deleted = append(deleted, p)
		}
	}
	if ferr := fit.Err(); ferr != nil {
		fit.Close()
		return Stats{}, ferr
	}
	fit.Close()

	if changed := len(added) + len(modified) + len(deleted); opts.MaxChanged > 0 && changed > opts.MaxChanged {
		return Stats{}, &ErrTooManyChanges{Changed: changed, Total: len(files)}
	}
	if err := opts.checkReparse(len(added)+len(modified), len(files)); err != nil {
		return Stats{}, err
	}

	// Phase 10 D-07: diff the c/ namespace exactly like the `deleted`
	// diff above compares stored File records against the freshly
	// discovered file set — upsert what is absent/changed, prune what is
	// gone. coverageDirty extends the no-op gate below so an
	// exclusion-only change (a new excluded file appears; an excluded
	// file disappears) is never mistaken for "nothing changed", and so a
	// pre-Phase-10 graph (has_coverage unset) is backfilled by the very
	// next Sync even when no file on disk changed at all.
	storedExcl, err := loadStoredExclusions(r0)
	if err != nil {
		return Stats{}, err
	}
	exclUpserts, exclPrunes := diffExclusions(storedExcl, discovery.Excluded)
	coverageDirty := len(exclUpserts) > 0 || len(exclPrunes) > 0 || !meta.GetHasCoverage()

	if len(added) == 0 && len(modified) == 0 && len(deleted) == 0 {
		if len(mtimeRefresh) == 0 && !coverageDirty {
			// Fully no-op sync: nothing changed on disk AND coverage is
			// already recorded.
			return Stats{
				Files:    len(files),
				Nodes:    int(meta.GetNodeCount()),
				Edges:    int(meta.GetEdgeCount()),
				Duration: time.Since(start),
			}, nil
		}
		// WR-03 / Phase 10 D-07: no content actually changed, but either
		// at least one File record's stored mtime/size is stale relative
		// to disk, or the c/ namespace has upserts/prunes to stage, or
		// coverage was never recorded — persist the refresh/diff in its
		// own small commit so the stat pre-filter's fast path is
		// restored on the next Sync. NodeCount/EdgeCount are untouched
		// (nothing was reparsed or pruned).
		w, err := store.NewWriter()
		if err != nil {
			return Stats{}, err
		}
		for _, f := range mtimeRefresh {
			if err := w.PutFile(f); err != nil {
				w.Close()
				return Stats{}, err
			}
		}
		if err := stageExclusionDiff(w, exclUpserts, exclPrunes); err != nil {
			w.Close()
			return Stats{}, err
		}
		newMeta := schema.NewMeta()
		stampCapabilities(newMeta, platform)
		newMeta.LastSyncUnixMs = time.Now().UnixMilli()
		newMeta.NodeCount = meta.GetNodeCount()
		newMeta.EdgeCount = meta.GetEdgeCount()
		newMeta.CommitSha = syncCommitSHA(headCommitSHA, meta)
		// Phase 10 D-07: every meta-write site stamps HasCoverage
		// independently (Pitfall 3) — this commit's batch always
		// includes the exclusion diff computed above (even an empty
		// one, when the only reason we are here is coverage never having
		// been recorded), so it genuinely HAS coverage by the time this
		// Commit lands.
		newMeta.HasCoverage = true
		// WR-01 (iteration 2): read-modify-write the prior generation from
		// the SAME meta this function already read (r0.GetMeta() at the
		// top of Sync), incrementing by exactly 1 — a monotonic counter
		// cannot alias within the same wall-clock millisecond the way
		// LastSyncUnixMs can.
		newMeta.CoverageGeneration = meta.GetCoverageGeneration() + 1
		if err := w.PutMeta(newMeta); err != nil {
			w.Close()
			return Stats{}, err
		}
		if syncBeforeCommitHook != nil {
			syncBeforeCommitHook()
		}
		if err := w.Commit(); err != nil {
			return Stats{}, err
		}
		return Stats{
			Files:    len(files),
			Nodes:    int(newMeta.NodeCount),
			Edges:    int(newMeta.EdgeCount),
			Duration: time.Since(start),
		}, nil
	}

	w, err := store.NewWriter()
	if err != nil {
		return Stats{}, err
	}

	nodesRemoved := 0
	edgesRemoved := 0
	goneIDs := make(map[string]struct{})

	prunePaths := make([]string, 0, len(modified)+len(deleted))
	for _, f := range modified {
		prunePaths = append(prunePaths, f.RelPath)
	}
	prunePaths = append(prunePaths, deleted...)
	sort.Strings(prunePaths)

	// deletedIDs holds the ids of goneIDs that a deleted file owned. A
	// modified file can emit its nodes again, and a deleted file cannot.
	deletedIDs := make(map[string]struct{})
	for _, path := range prunePaths {
		owned := make(map[string]struct{})
		if err := pruneFileSubgraph(r0, w, path, owned, &nodesRemoved, &edgesRemoved); err != nil {
			w.Close()
			return Stats{}, err
		}
		maps.Copy(goneIDs, owned)
		if slices.Contains(deleted, path) {
			maps.Copy(deletedIDs, owned)
		}
		if err := w.DeleteFileSubgraph(path); err != nil {
			w.Close()
			return Stats{}, err
		}
	}

	// Dependent detection (D-02a): a file with an edge targeting a
	// now-gone node id must be re-extracted so its Unresolved refs
	// regenerate against the current graph state (RESEARCH Pitfall 2).
	//
	// WR-05: changedSet also includes `deleted` (not just added/modified)
	// — a now-deleted file that used to call a pruned symbol would
	// otherwise be added to dependentPaths too, running through
	// pruneOwnedEdgesOnly redundantly (a harmless no-op against records
	// pruneFileSubgraph's DeleteFileSubgraph already range-deleted for
	// that same path above) before being silently dropped from
	// batchFiles anyway (it is absent from `discovered`, since it no
	// longer exists on disk) — unnecessary churn on every sync that
	// deletes a file with outgoing edges, not a correctness bug (the
	// redundant work is idempotent).
	changedSet := make(map[string]struct{}, len(added)+len(modified)+len(deleted))
	for _, f := range added {
		changedSet[f.RelPath] = struct{}{}
	}
	for _, f := range modified {
		changedSet[f.RelPath] = struct{}{}
	}
	for _, p := range deleted {
		changedSet[p] = struct{}{}
	}

	// The reverse adjacency of the stored graph is one scan of every
	// edge, so the sync builds it once, at the first of the moments that
	// need it: the dependents of a pruned node, here, the files that
	// emit a shared node, or the importers of a package node, below. A
	// sync with none of them builds none. It holds the calls, contains,
	// references, imports and inheritance edges and the edges to the type
	// of a value, and each reader keeps to its own kinds.
	var revCache map[string][]*schema.Edge
	reverse := func() (map[string][]*schema.Edge, error) {
		if revCache == nil {
			rev, err := buildReverseAdjacency(r0, goextract.RefKindCalls, goextract.RefKindContains, goextract.RefKindReferences, goextract.RefKindImports,
				goextract.RefKindEmbeds, goextract.EdgeKindExtends, goextract.EdgeKindImplements,
				goextract.RefKindReturns, goextract.RefKindTypeOf, goextract.RefKindInstantiates)
			if err != nil {
				return nil, err
			}
			revCache = rev
		}
		return revCache, nil
	}

	dependentPaths := make(map[string]struct{})
	if len(goneIDs) > 0 {
		rev, err := reverse()
		if err != nil {
			w.Close()
			return Stats{}, err
		}
		for id := range goneIDs {
			_, deletedFile := deletedIDs[id]
			for _, edge := range rev[id] {
				if !dependsOnTarget(edge, deletedFile) {
					continue
				}
				srcNode, err := r0.GetNode(edge.Source)
				if err != nil {
					if err == graphstore.ErrNotFound {
						continue
					}
					w.Close()
					return Stats{}, err
				}
				paths := []string{srcNode.GetFilePath()}
				if paths[0] == "" {
					// A shared node owns the edge, so each file that
					// emits the node is a dependent.
					if paths, err = sharedIDEmitters(r0, rev, edge.Source); err != nil {
						w.Close()
						return Stats{}, err
					}
				}
				for _, path := range paths {
					if _, already := changedSet[path]; !already {
						dependentPaths[path] = struct{}{}
					}
				}
			}
		}
	}

	// A method's file owns its contains edge from a type declared in
	// another file, since resolving the method's file makes it. When this
	// sync removes the type's node, those files are dependents, so their
	// edges follow the type: remade if it still exists, dropped if not.
	for _, id := range sortedKeys(goneIDs) {
		methodFiles, err := containedMethodFiles(r0, id)
		if err != nil {
			w.Close()
			return Stats{}, err
		}
		for _, mf := range methodFiles {
			if _, already := changedSet[mf]; !already {
				dependentPaths[mf] = struct{}{}
			}
		}
	}

	// Narrow-prune dependents: only their owned OUTGOING edges — their
	// own nodes/File record stay (content unchanged, RESEARCH Pattern 1
	// step 8).
	for path := range dependentPaths {
		if err := pruneOwnedEdgesOnly(r0, w, path, &edgesRemoved); err != nil {
			w.Close()
			return Stats{}, err
		}
	}

	// Extract batch = added ∪ modified ∪ dependent.
	batchFiles := make([]discover.DiscoveredFile, 0, len(added)+len(modified)+len(dependentPaths))
	batchFiles = append(batchFiles, added...)
	batchFiles = append(batchFiles, modified...)
	for path := range dependentPaths {
		if f, ok := discovered[path]; ok {
			batchFiles = append(batchFiles, f)
		}
	}
	sort.Slice(batchFiles, func(i, j int) bool { return batchFiles[i].RelPath < batchFiles[j].RelPath })

	if err := opts.checkReparse(len(batchFiles), len(files)); err != nil {
		w.Close()
		return Stats{}, err
	}
	results, err := Extract(batchFiles, workers)
	if err == nil {
		err = internalError(results)
	}
	if err != nil {
		w.Close()
		return Stats{}, err
	}

	// A new build constraint changes which references of the other files see
	// this one, also through types that no edge names, so it rebuilds the
	// store. The limit on the changed files counts it as a change of all.
	changes, err := changesConstraint(r0, results)
	if err != nil || changes {
		w.Close()
		if err != nil {
			return Stats{}, err
		}
		refusal := &ErrTooManyChanges{Changed: len(files), Total: len(files), Constraint: true}
		return Stats{}, opts.needFullIndex(len(files), refusal, errStoreNeedsRebuild)
	}

	// A node id that several files emit, such as a C# partial type, is a
	// shared id: its node has no file. The sync merges the copies of a
	// shared id as a full index does, so it must reparse every file that
	// emits one that it touches (design D11). The shared ids of the cycle
	// come from the results of the reparse, and from the store for a part
	// that left its type or was deleted.
	prunedParts := make([]string, 0, len(prunePaths))
	prunedParts = append(prunedParts, prunePaths...)
	shared, err := sharedIDsOfCycle(r0, results, prunedParts)
	if err != nil {
		w.Close()
		return Stats{}, err
	}
	// emitters returns the files that emit a shared id of the cycle and
	// are not in the reparse yet.
	inBatch := make(map[string]bool, len(batchFiles))
	for _, f := range batchFiles {
		inBatch[f.RelPath] = true
	}
	emittersOf := make(map[string][]string)
	emitters := func() ([]string, error) {
		if len(shared) == 0 {
			return nil, nil
		}
		rev, err := reverse()
		if err != nil {
			return nil, err
		}
		var out []string
		for _, id := range sortedBoolKeys(shared) {
			paths, err := sharedIDEmitters(r0, rev, id)
			if err != nil {
				return nil, err
			}
			emittersOf[id] = paths
			for _, p := range paths {
				if _, ok := discovered[p]; ok && !inBatch[p] {
					out = append(out, p)
				}
			}
		}
		sort.Strings(out)
		return slices.Compact(out), nil
	}

	// A file that waits on a name is re-extracted when this sync adds the
	// name, and also when it removes a type of the name. For Rust, it is
	// re-extracted too when the sync removes any declaration of the name or
	// changes its visibility. Its owned edges are pruned like a
	// dependent's, before any edge below is staged.
	addedNames, err := newNames(r0, results)
	if err != nil {
		w.Close()
		return Stats{}, err
	}
	if err := addGoneNames(r0, goneIDs, results, addedNames); err != nil {
		w.Close()
		return Stats{}, err
	}
	waiting, err := filesWaitingOn(r0, addedNames, changedSet, dependentPaths)
	if err != nil {
		w.Close()
		return Stats{}, err
	}
	more, err := emitters()
	if err != nil {
		w.Close()
		return Stats{}, err
	}
	// A sync can also change a candidate set that already resolves: a
	// new overload can fit a call better, or the old winner can be gone.
	// The files that own an edge into a changed set are reparsed the same
	// way, so their references resolve as in a fresh index (design D11).
	outbid, err := filesResolvingToChangedSets(r0, discovered, results, changedSet, dependentPaths, emittersOf)
	if err != nil {
		w.Close()
		return Stats{}, err
	}
	reparsed := make([]string, 0, len(batchFiles)+len(deleted))
	for _, f := range batchFiles {
		reparsed = append(reparsed, f.RelPath)
	}
	reparsed = append(reparsed, deleted...)
	// A deleted file was pruned in full above, so it must not come back
	// as a reader: a second prune would count its edges twice.
	for _, p := range deleted {
		inBatch[p] = true
	}
	// One scan of r0 serves every dependency pass of the waves of a round.
	deps := newStoreIndex(r0, discovered)
	// A file that includes a reparsed, added or deleted C or C++ file,
	// directly or not, is reparsed too, so its bare calls look through the
	// include graph that the sync leaves.
	includers, err := includeDependents(deps, reparsed, inBatch)
	if err != nil {
		w.Close()
		return Stats{}, err
	}
	// A file that refers to a member through a class whose owner chain the
	// reparse can change is reparsed too, so the reference follows the
	// members and subclasses that the chain now has.
	owners, err := memberDependents(deps, results, reparsed, inBatch)
	if err != nil {
		w.Close()
		return Stats{}, err
	}
	waiting = mergeSortedPaths(waiting, outbid, more, includers, owners)
	// The reparse grows in rounds. A round adds waves of files until a wave
	// leads to no other file, and then resolves the batch. The resolved
	// graph shows which binding facts change. The files outside the batch
	// that refer to an affected symbol start the next round. When there is
	// no such file, the round is the last one.
	var (
		stored *storeView
		view   symbols.View
		g      resolve.Graph
	)
	for resolved := false; !resolved; {
		// The next wave holds the files that include a file of this wave,
		// directly or not, the files that refer to a member whose owner
		// chain this wave changes, and the files that emit a shared id that
		// this wave adds to the cycle.
		for len(waiting) > 0 {
			waitingFiles := make([]discover.DiscoveredFile, 0, len(waiting))
			for _, path := range waiting {
				if inBatch[path] {
					continue
				}
				if err := pruneOwnedEdgesOnly(r0, w, path, &edgesRemoved); err != nil {
					w.Close()
					return Stats{}, err
				}
				dependentPaths[path] = struct{}{}
				// A path that is not in discovered joins inBatch too: a pass
				// can return it again if not, and then the loops do not end.
				inBatch[path] = true
				if f, ok := discovered[path]; ok {
					waitingFiles = append(waitingFiles, f)
				}
			}
			if err := opts.checkReparse(len(batchFiles)+len(waitingFiles), len(files)); err != nil {
				w.Close()
				return Stats{}, err
			}
			wave, err := Extract(waitingFiles, workers)
			if err == nil {
				err = internalError(wave)
			}
			if err != nil {
				w.Close()
				return Stats{}, err
			}
			batchFiles = append(batchFiles, waitingFiles...)
			results = append(results, wave...)

			before := len(shared)
			for _, r := range wave {
				addSharedIDs(shared, r)
			}
			wavePaths := make([]string, 0, len(waitingFiles))
			for _, f := range waitingFiles {
				wavePaths = append(wavePaths, f.RelPath)
			}
			if waiting, err = includeDependents(deps, wavePaths, inBatch); err != nil {
				w.Close()
				return Stats{}, err
			}
			// A file of a wave did not change, but a supertype that it names
			// can resolve now. The pass gets the results of every wave, because
			// an earlier wave can hold the new supertype.
			owners, err := memberDependents(deps, results, wavePaths, inBatch)
			if err != nil {
				w.Close()
				return Stats{}, err
			}
			waiting = mergeSortedPaths(waiting, owners)
			if len(shared) != before {
				more, err := emitters()
				if err != nil {
					w.Close()
					return Stats{}, err
				}
				waiting = mergeSortedPaths(waiting, more)
			}
		}
		// A later wave appends its files out of path order, and the merge of
		// a shared node takes its copies in the order of the declarations.
		sort.SliceStable(results, func(i, j int) bool { return results[i].RelPath < results[j].RelPath })

		// This reads the loaded index, so it comes before the index is
		// replaced.
		before, err := storedBindingFacts(deps, inBatch)
		if err != nil {
			w.Close()
			return Stats{}, err
		}
		// The index and the view are both large. The empty index frees the
		// loaded one while the batch resolves, and a pass that needs the
		// index loads it again.
		deps = newStoreIndex(r0, discovered)
		// The view takes from the store no file of the batch, whose symbols
		// the results replace, and no deleted file, so that a deleted symbol
		// does not resolve (RESEARCH Pitfall 1).
		builder := symbols.NewBuilder()
		builder.SetPlatform(platform)
		if stored, err = loadStoreView(r0, discovered, inBatch, shared, builder); err != nil {
			w.Close()
			return Stats{}, err
		}
		builder.AddResults(declarationsOf(results))
		stored.addOutsideMembers(builder)
		view = builder.Freeze()
		if g, err = resolveGraph(results, modulePath, view); err != nil {
			w.Close()
			return Stats{}, err
		}

		// A file that calls through a data symbol is reparsed too when the
		// batch changes what the symbol holds, so its derived calls follow
		// the writes.
		if waiting, err = bindingDependents(deps, reverse, before, resolvedBindingFacts(view, g, results), inBatch); err != nil {
			w.Close()
			return Stats{}, err
		}
		resolved = len(waiting) == 0
	}
	nodes, packageNodes, edges, fileRecords, unresolvedCount := g.Nodes, g.PackageNodes, g.Edges, g.Files, g.Unresolved

	nodeFilePath := make(map[string]string, len(nodes))
	for _, n := range nodes {
		nodeFilePath[n.Id] = n.FilePath
	}

	// The path of an overload set follows its members: it is their file, or
	// "" when they span files. So an edit of one file can move or dissolve a
	// set that the index of another file names, and no prune reaches that
	// entry when the other file did not change (design D14). The sync
	// removes here the entry of each path that a stored set leaves, and each
	// stored set that this resolve does not declare.
	for _, id := range slices.Sorted(maps.Keys(stored.setPaths)) {
		// The prune of the file of the set deleted and counted it already,
		// with the whole index of that file.
		if _, pruned := goneIDs[id]; pruned {
			continue
		}
		oldPath := stored.setPaths[id]
		newPath, live := nodeFilePath[id]
		if live && newPath == oldPath {
			continue
		}
		if oldPath != "" {
			if err := w.DeleteFileIndexNode(oldPath, id); err != nil {
				w.Close()
				return Stats{}, err
			}
		}
		if !live {
			if err := w.DeleteNode(id); err != nil {
				w.Close()
				return Stats{}, err
			}
			nodesRemoved++
		}
	}
	// A package node belongs to no file, so no prune above removed it. The
	// sync deletes each stored package node that a pruned file imported
	// and that this resolve does not mint, when no file outside the
	// pruned set still imports it: a fresh index would not make it.
	pruned := make(map[string]struct{}, len(prunePaths)+len(dependentPaths))
	for _, p := range prunePaths {
		pruned[p] = struct{}{}
	}
	maps.Copy(pruned, dependentPaths)
	removedPackages, err := prunePackageNodes(r0, w, pruned, packageNodes, reverse)
	if err != nil {
		w.Close()
		return Stats{}, err
	}
	nodesRemoved += removedPackages
	// Link collapsed the edges in each unit, and a triple has all its
	// candidates in one unit, so no triple repeats here.
	collapsedEdges := edges

	// The edges of a shared id that have no owner file have no entry in
	// the file index, so no prune above removed them. The sync deletes
	// them here for each shared id of the cycle, and the merged reparse
	// stages the ones that still hold. A shared node that no file emits
	// any more goes too, after its edges.
	if len(shared) > 0 {
		rev, err := reverse()
		if err != nil {
			w.Close()
			return Stats{}, err
		}
		for _, id := range sortedBoolKeys(shared) {
			removed, err := deleteNoFileEdges(r0, w, rev, id)
			if err != nil {
				w.Close()
				return Stats{}, err
			}
			edgesRemoved += removed
			if _, emitted := nodeFilePath[id]; emitted {
				continue
			}
			if _, err := r0.GetNode(id); err == nil {
				if err := w.DeleteNode(id); err != nil {
					w.Close()
					return Stats{}, err
				}
				nodesRemoved++
			} else if err != graphstore.ErrNotFound {
				w.Close()
				return Stats{}, err
			}
		}
	}

	// The resolve above synthesized implements and overrides over the
	// whole graph. A synthesized edge an unchanged file already stores is
	// skipped, and a stored one the synthesis did not produce is deleted,
	// so Meta.EdgeCount counts each change once.
	kept := make(map[resolve.EdgeTriple]bool)
	writes := make([]*schema.Edge, 0, len(collapsedEdges))
	for _, e := range collapsedEdges {
		k := resolve.EdgeTriple{Source: e.Source, Kind: e.Kind, Target: e.Target}
		if storedOwner, ok := stored.synthesized[k]; ok && isSynthesizedEdge(e) {
			// The stored edge stays only if its owner file is the same.
			// The owner of a set edge changes when an overload set that
			// spanned files comes to live in one file, or the reverse.
			// The edge is then deleted with the entry of its old owner
			// below, and written again with the entry of its new one.
			if storedOwner == g.OwnerPath(e) {
				kept[k] = true
				continue
			}
		}
		writes = append(writes, e)
	}
	collapsedEdges = writes
	for _, k := range sortedTriples(stored.synthesized) {
		if kept[k] {
			continue
		}
		if err := deleteOwnedEdge(w, stored.synthesized[k], k); err != nil {
			w.Close()
			return Stats{}, err
		}
		edgesRemoved++
	}

	// A type has a contains edge to each member that no overload set holds.
	// When an edit of one file adds an overload, the set takes the place of
	// the edges to the members in the unchanged files too.
	for _, e := range replacedMemberEdges(view.StoredEdges(), edges) {
		if err := deleteOwnedEdge(w, g.OwnerPath(e), resolve.EdgeTriple{Source: e.Source, Kind: e.Kind, Target: e.Target}); err != nil {
			w.Close()
			return Stats{}, err
		}
		edgesRemoved++
	}

	// CR-03: the owner of an edge is not always in the files that this
	// cycle reparses: a synthesized implements or override edge can start
	// at a node in an unchanged file. The owner path below comes from
	// g.OwnerPath, which reads the view. The view holds the stored nodes
	// of the unchanged files too, so such an edge still gets its entry in
	// the x/ index, and a later prune finds it.

	// nodesAdded counts only node ids that are GENUINELY new to the
	// committed graph after this Sync: either they were just pruned above
	// (goneIDs — a node id is stable across a content-unrelated edit
	// elsewhere in its file: nodeid.DeclID depends only on kind,
	// qualified name, file path and signature key, and nodeid.OrdinalID
	// adds the ordinal of a repeated declaration, so "pruned then
	// re-added with the same id" nets to zero) or they never existed in
	// the base graph at all (a genuinely new symbol, or a
	// dependent/package node getting re-staged with an id that already
	// existed and was NOT pruned — that case must NOT be double-counted
	// as an addition).
	//
	// An id that appears twice is stored once, so it is counted once.
	nodesAdded := 0
	counted := make(map[string]struct{}, len(nodes)+len(packageNodes))
	for _, n := range slices.Concat(nodes, packageNodes) {
		if _, seen := counted[n.Id]; seen {
			continue
		}
		counted[n.Id] = struct{}{}
		if _, gone := goneIDs[n.Id]; gone {
			nodesAdded++
			continue
		}
		if _, err := r0.GetNode(n.Id); err != nil {
			if err != graphstore.ErrNotFound {
				w.Close()
				return Stats{}, err
			}
			nodesAdded++
		}
	}

	staged := resolve.Graph{Nodes: nodes, PackageNodes: packageNodes, Files: fileRecords, Edges: collapsedEdges}
	if err := stage(w, staged, g.OwnerPath); err != nil {
		w.Close()
		return Stats{}, err
	}
	// WR-03: also persist the mtime/size-only refresh for any file whose
	// stat metadata was stale but content hash matched. A file that this
	// sync reparsed as a dependent is in fileRecords: its staged record
	// holds the current stat metadata and its new unresolved names, and
	// the refresh must not replace it.
	stagedPaths := make(map[string]struct{}, len(fileRecords))
	for _, f := range fileRecords {
		stagedPaths[f.GetPath()] = struct{}{}
	}
	for _, f := range mtimeRefresh {
		if _, ok := stagedPaths[f.GetPath()]; ok {
			continue
		}
		if err := w.PutFile(f); err != nil {
			w.Close()
			return Stats{}, err
		}
	}

	if err := stageExclusionDiff(w, exclUpserts, exclPrunes); err != nil {
		w.Close()
		return Stats{}, err
	}

	newMeta := schema.NewMeta()
	stampCapabilities(newMeta, platform)
	newMeta.LastSyncUnixMs = time.Now().UnixMilli()
	newMeta.NodeCount = meta.GetNodeCount() - int64(nodesRemoved) + int64(nodesAdded)
	newMeta.EdgeCount = meta.GetEdgeCount() - int64(edgesRemoved) + int64(len(collapsedEdges))
	newMeta.CommitSha = syncCommitSHA(headCommitSHA, meta)
	// Phase 10 D-07: every meta-write site stamps HasCoverage
	// independently (Pitfall 3) — this commit's batch always stages the
	// exclusion diff computed above (via stageExclusionDiff, just before
	// this write), so it genuinely HAS coverage by the time this Commit
	// lands, mirroring HasFileIndex's own precedent (D-06).
	newMeta.HasCoverage = true
	// WR-01 (iteration 2): read-modify-write the prior generation from the
	// SAME meta this function already read (r0.GetMeta() at the top of
	// Sync), incrementing by exactly 1 — see the sibling small-commit
	// write site above for the full rationale.
	newMeta.CoverageGeneration = meta.GetCoverageGeneration() + 1
	if err := w.PutMeta(newMeta); err != nil {
		w.Close()
		return Stats{}, err
	}

	if syncReparsedHook != nil {
		paths := make([]string, len(results))
		for i, r := range results {
			paths[i] = r.RelPath
		}
		syncReparsedHook(paths)
	}
	if syncBeforeCommitHook != nil {
		syncBeforeCommitHook()
	}
	if err := w.Commit(); err != nil {
		return Stats{}, err
	}

	skipped := 0
	for _, r := range results {
		if r.Err != nil {
			skipped++
		}
	}

	return Stats{
		Files:                len(files),
		Nodes:                int(newMeta.NodeCount),
		Edges:                int(newMeta.EdgeCount),
		Unresolved:           unresolvedCount,
		Skipped:              skipped,
		FilesReparsed:        len(batchFiles),
		FilesPruned:          len(modified) + len(deleted),
		NodesRemoved:         nodesRemoved,
		EdgesRemoved:         edgesRemoved,
		DependentsRecomputed: len(dependentPaths),
		Duration:             time.Since(start),
	}, nil
}

// buildReverseAdjacency builds an in-memory reverse-adjacency map of the
// stored graph, keyed by edge.Target, over the edges of the given kinds.
// It is a variant of internal/query.BuildReverseAdjacency that takes the
// edge kinds: query keeps its own, which holds the calls edges only. This
// package cannot call that one, because the white-box tests of
// internal/query import internal/indexer to build their fixtures, and an
// import of internal/query here is then an import cycle for that test
// binary (D-02a). Issue #274 tracks one shared builder for this map and
// for the other full-scan edge indexes of internal/query.
//
// A sync builds the map at most once, through the cached builder of Sync,
// and each reader of it keeps to the edge kinds that it needs.
func buildReverseAdjacency(r graphstore.Reader, kinds ...string) (map[string][]*schema.Edge, error) {
	it, err := r.IterateEdges("")
	if err != nil {
		return nil, err
	}
	defer it.Close()

	rev := make(map[string][]*schema.Edge)
	for it.Next() {
		e := it.Edge()
		if !slices.Contains(kinds, e.Kind) {
			continue
		}
		rev[e.Target] = append(rev[e.Target], e)
	}
	if err := it.Err(); err != nil {
		return nil, err
	}
	return rev, nil
}

// dependsOnTarget reports whether a sync must parse the file of the
// source of e again after it pruned the target of e. A caller and a
// reader always depend on the target. A type with a declared supertype, and
// a declaration that names a type or makes a value of it, depend on it when
// deletedFile is true, which says that a deleted file owned the target: the
// type is gone. A type of a modified file comes back with the same id, and
// filesResolvingToChangedSets finds the files that refer to one that does
// not. A contains edge into a pruned method adds
// no dependent, and a synthesized edge has no reference in a file to
// resolve again.
func dependsOnTarget(e *schema.Edge, deletedFile bool) bool {
	switch e.Kind {
	case goextract.RefKindCalls, goextract.RefKindReferences:
		return true
	case goextract.RefKindEmbeds, goextract.EdgeKindExtends, goextract.EdgeKindImplements,
		goextract.RefKindReturns, goextract.RefKindTypeOf, goextract.RefKindInstantiates:
		return deletedFile && !isSynthesizedEdge(e)
	}
	return false
}

// addSharedIDs adds to shared each node id of r that has no file: an id
// that several files can emit.
func addSharedIDs(shared map[string]bool, r goextract.FileResult) {
	for _, en := range r.Nodes {
		if en.Node.FilePath == "" && en.Node.Kind != goextract.KindFile {
			shared[en.Node.Id] = true
		}
	}
}

// sharedIDsOfCycle returns the shared ids that a sync touches at its
// start. The first source is the results of its reparse. The second is the
// store: a shared node that a stored contains edge from the file node of a
// pruned file targets. A pruned file counts, modified or deleted, because
// a part can leave its type: it drops `partial`, takes another name or
// moves to another namespace, and then only the store names the id.
func sharedIDsOfCycle(r0 graphstore.Reader, results []goextract.FileResult, pruned []string) (map[string]bool, error) {
	shared := make(map[string]bool)
	for _, r := range results {
		addSharedIDs(shared, r)
	}
	for _, path := range pruned {
		fileID := nodeid.NodeID(goextract.KindFile, path, path)
		it, err := r0.IterateEdges(fileID)
		if err != nil {
			return nil, err
		}
		var targets []string
		for it.Next() {
			if e := it.Edge(); e.Source == fileID && e.Kind == goextract.RefKindContains {
				targets = append(targets, e.Target)
			}
		}
		err = it.Err()
		it.Close()
		if err != nil {
			return nil, err
		}
		for _, id := range targets {
			n, err := r0.GetNode(id)
			if err == graphstore.ErrNotFound {
				continue
			}
			if err != nil {
				return nil, err
			}
			if n.FilePath == "" && n.Kind != goextract.KindOverloadSet {
				shared[id] = true
			}
		}
	}
	return shared, nil
}

// sharedIDEmitters returns the paths of the files that emit the shared id,
// by the store: the files whose file node has a contains edge to it. It
// reads only the contains entries of rev. A calls edge into the id comes
// from a file that names the id, not from one that emits it.
func sharedIDEmitters(r0 graphstore.Reader, rev map[string][]*schema.Edge, id string) ([]string, error) {
	var paths []string
	for _, e := range rev[id] {
		if e.Kind != goextract.RefKindContains {
			continue
		}
		src, err := r0.GetNode(e.Source)
		if err == graphstore.ErrNotFound {
			continue
		}
		if err != nil {
			return nil, err
		}
		if src.Kind == goextract.KindFile {
			paths = append(paths, src.FilePath)
		}
	}
	sort.Strings(paths)
	return slices.Compact(paths), nil
}

// deleteNoFileEdges stages the delete of each stored edge that the shared
// id owns, and returns their number. A shared node has no file, so these
// edges have no entry in the file index. There are two groups. The first
// is the edges from id of every kind but contains: its base edges. The
// second is the contains edges into id, such as the one from the file node
// of each part, because the owner of a contains edge is its target. A
// contains edge from id belongs to its target, a member or an overload
// set, and stays with that owner.
func deleteNoFileEdges(r0 graphstore.Reader, w graphstore.Writer, rev map[string][]*schema.Edge, id string) (int, error) {
	var owned []*schema.Edge
	it, err := r0.IterateEdges(id)
	if err != nil {
		return 0, err
	}
	for it.Next() {
		if e := it.Edge(); e.Source == id && e.Kind != goextract.RefKindContains {
			owned = append(owned, e)
		}
	}
	err = it.Err()
	it.Close()
	if err != nil {
		return 0, err
	}
	for _, e := range rev[id] {
		if e.Kind == goextract.RefKindContains {
			owned = append(owned, e)
		}
	}
	for _, e := range owned {
		if err := w.DeleteEdge(e.Source, e.Kind, e.Target); err != nil {
			return 0, err
		}
	}
	return len(owned), nil
}

// prunePackageNodes stages the delete of each stored package node that
// satisfies three conditions, and returns their number. A file in pruned
// has an imports edge to it. The minted nodes do not include it. No file
// outside pruned has an imports edge to it. It reads the reverse
// adjacency through reverse, and only when a candidate remains, so a sync
// with no such candidate scans no edge.
func prunePackageNodes(r0 graphstore.Reader, w graphstore.Writer, pruned map[string]struct{}, minted []*schema.Node, reverse func() (map[string][]*schema.Edge, error)) (int, error) {
	candidates := make(map[string]struct{})
	for _, path := range sortedKeys(pruned) {
		it, err := r0.IterateFileIndex(path)
		if err != nil {
			return 0, err
		}
		for it.Next() {
			if e := it.Entry(); !e.IsNode && e.Kind == goextract.RefKindImports {
				candidates[e.Target] = struct{}{}
			}
		}
		err = it.Err()
		it.Close()
		if err != nil {
			return 0, err
		}
	}
	for _, n := range minted {
		delete(candidates, n.Id)
	}
	for id := range candidates {
		n, err := r0.GetNode(id)
		if errors.Is(err, graphstore.ErrNotFound) || (err == nil && n.Kind != resolve.KindPackage) {
			delete(candidates, id)
		} else if err != nil {
			return 0, err
		}
	}
	if len(candidates) == 0 {
		return 0, nil
	}

	rev, err := reverse()
	if err != nil {
		return 0, err
	}
	removed := 0
	for _, id := range sortedKeys(candidates) {
		imported := false
		for _, e := range rev[id] {
			if e.Kind != goextract.RefKindImports {
				continue
			}
			src, err := r0.GetNode(e.Source)
			if errors.Is(err, graphstore.ErrNotFound) {
				continue
			}
			if err != nil {
				return 0, err
			}
			if _, gone := pruned[src.GetFilePath()]; !gone {
				imported = true
				break
			}
		}
		if imported {
			continue
		}
		if err := w.DeleteNode(id); err != nil {
			return 0, err
		}
		removed++
	}
	return removed, nil
}

// sortedBoolKeys returns the keys of m in order.
func sortedBoolKeys(m map[string]bool) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// needsFileIndexBackfill reports whether Sync must build the store at
// storeDir from scratch. That holds for a store with no Meta record yet,
// and for a Meta record that needsRebuild reports. For a Meta record with
// a higher revision it returns a *StoreNewerError, whichever flags the
// record holds. It reads the metadata through readStoreMeta, which opens
// and closes the store on its own and never creates one, so a check of a
// missing store leaves no empty store behind.
func needsFileIndexBackfill(storeDir string, platform gobuild.Platform) (bool, error) {
	meta, err := readStoreMeta(storeDir)
	if err != nil {
		if errors.Is(err, graphstore.ErrNotFound) {
			return true, nil
		}
		return false, err
	}
	if err := refuseNewerStore(meta); err != nil {
		return false, err
	}
	return needsRebuild(meta, platform), nil
}

// NeedsFullIndex reports whether Sync on the store at storeDir would build
// the graph from scratch, because the store lacks a record or flag that an
// incremental sync needs, or because an older indexer or a binary of another
// platform wrote it.
// Options.MaxChanged does not limit that build. It is false for a store
// that a newer indexer wrote, which Sync refuses.
func NeedsFullIndex(storeDir string) (bool, error) {
	full, err := needsFileIndexBackfill(storeDir, gobuild.Host())
	if errors.Is(err, ErrStoreNewer) {
		return false, nil
	}
	return full, err
}

// changesConstraint reports whether a file of results has another build
// constraint than its record in r0. A file with no record, or with an
// extraction error, changes none.
func changesConstraint(r0 graphstore.Reader, results []goextract.FileResult) (bool, error) {
	for _, r := range results {
		if r.Err != nil {
			continue
		}
		stored, err := r0.GetFile(r.RelPath)
		if errors.Is(err, graphstore.ErrNotFound) {
			continue
		}
		if err != nil {
			return false, err
		}
		if stored.GetBuildConstraint() != r.BuildConstraint {
			return true, nil
		}
	}
	return false, nil
}

// containedMethodFiles returns, sorted, the files of the methods that
// typeID's contains edges in r0 point to.
func containedMethodFiles(r0 graphstore.Reader, typeID string) ([]string, error) {
	it, err := r0.IterateEdges(typeID)
	if err != nil {
		return nil, err
	}
	defer it.Close()

	seen := make(map[string]struct{})
	for it.Next() {
		e := it.Edge()
		if e.Kind != "contains" {
			continue
		}
		n, err := r0.GetNode(e.Target)
		if err != nil {
			if err == graphstore.ErrNotFound {
				continue
			}
			return nil, err
		}
		seen[n.GetFilePath()] = struct{}{}
	}
	if err := it.Err(); err != nil {
		return nil, err
	}
	return sortedKeys(seen), nil
}

// sortedKeys returns m's keys in order.
func sortedKeys(m map[string]struct{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// deleteOwnedEdge stages the delete of edge k and of owner's file-index
// entry for it.
func deleteOwnedEdge(w graphstore.Writer, owner string, k resolve.EdgeTriple) error {
	if err := w.DeleteEdge(k.Source, k.Kind, k.Target); err != nil {
		return err
	}
	return w.DeleteFileIndexEdge(owner, k.Source, k.Kind, k.Target)
}

// replacedMemberEdges returns the contains edges of stored that go from the
// owner of an overload set to a member of the set. edges are the edges of
// the resolve, which hold the edges of every set. The owner contains such a
// member through its set only.
func replacedMemberEdges(stored, edges []*schema.Edge) []*schema.Edge {
	ownerOf := make(map[string]string)
	setOf := make(map[string]string)
	for _, e := range edges {
		switch {
		case e.Kind != goextract.RefKindContains || !isSynthesizedEdge(e):
		case nodeid.KindOf(e.Target) == goextract.KindOverloadSet:
			ownerOf[e.Target] = e.Source
		default:
			setOf[e.Target] = e.Source
		}
	}
	var out []*schema.Edge
	for _, e := range stored {
		if e.Kind != goextract.RefKindContains {
			continue
		}
		if set, ok := setOf[e.Target]; ok && ownerOf[set] == e.Source {
			out = append(out, e)
		}
	}
	return out
}

// sortedTriples returns m's keys sorted by (source, kind, target).
func sortedTriples(m map[resolve.EdgeTriple]string) []resolve.EdgeTriple {
	keys := make([]resolve.EdgeTriple, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		a, b := keys[i], keys[j]
		if a.Source != b.Source {
			return a.Source < b.Source
		}
		if a.Kind != b.Kind {
			return a.Kind < b.Kind
		}
		return a.Target < b.Target
	})
	return keys
}

// unresolvedKey is a (module key, name) pair as schema.UnresolvedName
// holds it, usable as a map key.
type unresolvedKey struct {
	moduleKey, name string
}

// anyRustModule is the module key of a name that a sync must look for in
// the unresolved names of each Rust file, whatever module they name. No
// path holds a NUL byte, so no module key of a symbol equals it.
const anyRustModule = "\x00rust"

// addGoneNames adds to names the declarations that this sync removes and
// that a file can wait on: the ids of gone that results do not declare
// again. They are each function and type of a Rust file, and each type,
// under resolve.AnyModule. A Rust name that two glob imports gave has one
// declaration after that, and the file that waits on the name has no edge
// to the one that went away. A Go write through a name depends on the types
// of that name, and it has no edge to them. An id that r0 does not hold has
// no name to add.
func addGoneNames(r0 graphstore.Reader, gone map[string]struct{}, results []goextract.FileResult, names map[unresolvedKey]struct{}) error {
	kept := make(map[string]bool)
	for _, r := range results {
		for _, en := range r.Nodes {
			kept[en.Node.Id] = true
		}
	}
	for id := range gone {
		if kept[id] {
			continue
		}
		n, err := r0.GetNode(id)
		if errors.Is(err, graphstore.ErrNotFound) {
			continue
		}
		if err != nil {
			return err
		}
		if n.Language == "rust" && symbols.BareNameCandidate(n.Kind) && n.Kind != goextract.KindMethod {
			names[unresolvedKey{moduleKey: anyRustModule, name: n.Name}] = struct{}{}
		}
		if symbols.IsTypeKind(n.Kind) {
			names[unresolvedKey{moduleKey: resolve.AnyModule, name: n.Name}] = struct{}{}
		}
	}
	return nil
}

// newNames returns the (module key, name) pairs results declare under a
// node id r0 does not hold, or under one that another file could not
// reach in r0 and can reach now: the symbols this sync adds
// or exports, the declarations of a JavaScript file that loses its last
// export, and under resolve.IncludeModule the path of each C or C++ file
// it adds. A Rust declaration counts when its visibility changes in either
// direction: without it, a glob name can have one declaration. A call of a
// new method that is in another module than its type is the work of
// methodDependents.
func newNames(r0 graphstore.Reader, results []goextract.FileResult) (map[unresolvedKey]struct{}, error) {
	names := make(map[unresolvedKey]struct{})
	for _, r := range results {
		if r.Err != nil {
			continue
		}
		fileExports := false
		for _, en := range r.Nodes {
			fileExports = fileExports || en.Node.IsExported
		}
		storedExports := sync.OnceValues(func() (bool, error) { return storedFileExports(r0, r.RelPath) })
		for _, en := range r.Nodes {
			if en.Node.Kind == goextract.KindFile && !symbols.LinksIncludes(r.Language) {
				continue
			}
			stored, err := r0.GetNode(en.Node.Id)
			if err == nil {
				exposed, err := becameReachable(stored, en.Node, fileExports, storedExports)
				if err != nil {
					return nil, err
				}
				if exposed || r.Language == "rust" && stored.IsExported != en.Node.IsExported {
					names[unresolvedKey{moduleKey: symbols.ModuleKeyOf(r.ImportPath, en.Node), name: en.Node.Name}] = struct{}{}
				}
				continue
			}
			if err != graphstore.ErrNotFound {
				return nil, err
			}
			if en.Node.Kind == goextract.KindFile {
				// An include waits on the path of a file that can
				// appear (design D2).
				names[unresolvedKey{moduleKey: resolve.IncludeModule, name: r.RelPath}] = struct{}{}
				continue
			}
			names[unresolvedKey{moduleKey: symbols.ModuleKeyOf(r.ImportPath, en.Node), name: en.Node.Name}] = struct{}{}
		}
	}
	return names, nil
}

// becameReachable reports whether n, which r0 stores as stored, is a
// bare-name candidate that is reachable from another file after the
// sync and was not before. fileExports tells whether n's file exports
// anything after the sync; storedExports, called only when the answer
// depends on it, tells the same of the stored file.
func becameReachable(stored, n *schema.Node, fileExports bool, storedExports func() (bool, error)) (bool, error) {
	if !symbols.BareNameCandidate(n.Kind) || !symbols.Reachable(n, fileExports) {
		return false, nil
	}
	if symbols.Reachable(stored, true) {
		return false, nil
	}
	if !symbols.Reachable(stored, false) {
		return true, nil
	}
	return storedExports()
}

// storedFileExports reports whether a node r0 stores for path is
// exported. It skips an index entry whose node r0 does not hold.
func storedFileExports(r0 graphstore.Reader, path string) (bool, error) {
	it, err := r0.IterateFileIndex(path)
	if err != nil {
		return false, err
	}
	defer it.Close()
	for it.Next() {
		entry := it.Entry()
		if !entry.IsNode {
			continue
		}
		n, err := r0.GetNode(entry.NodeID)
		if err == graphstore.ErrNotFound {
			continue
		}
		if err != nil {
			return false, err
		}
		if n.IsExported {
			return true, nil
		}
	}
	return false, it.Err()
}

// filesResolvingToChangedSets returns, sorted, the paths of r0's
// unchanged files that own an edge into a candidate set this sync
// changes, or that bind a member of one as a value (design D11). A set is the
// declarations of one name under one module key. It changes when the
// reparsed files add a candidate to it or remove one from it, which can
// change the outcome of resolution for a call that already resolved: a
// new overload can fit better, or the old winner can be gone. The files
// that own an edge into any candidate of such a set, before or after, that
// bind one as a value, or that own an edge into any overload_set node with that name, are reparsed like a file
// waiting on a new name. The set lookup is by bare name, so a set of the
// same name under another owner is reparsed too. A same-file contains edge is made by the extractor and is
// left out. The sync's own batch and dependents are left out as well.
func filesResolvingToChangedSets(r0 graphstore.Reader, discovered map[string]discover.DiscoveredFile, results []goextract.FileResult, changed, dependents map[string]struct{}, emittersOf map[string][]string) ([]string, error) {
	declared := make(map[string]string)
	fit, err := r0.IterateFiles()
	if err != nil {
		return nil, err
	}
	for fit.Next() {
		if f := fit.File(); f.GetDeclaredModuleKey() != "" {
			declared[f.GetPath()] = f.GetDeclaredModuleKey()
		}
	}
	err = fit.Err()
	fit.Close()
	if err != nil {
		return nil, err
	}

	before := make(map[unresolvedKey]map[string]struct{})
	after := make(map[unresolvedKey]map[string]struct{})
	touched := make(map[unresolvedKey]struct{})
	// A C or C++ function is a candidate of a call in any file that
	// includes it, and a prototype reaches the definitions of its name in
	// every file (design D6), so its set is keyed by its name alone.
	// facts are the stored resolution facts of each such function, and
	// refacted the sets with a function whose facts the reparse changes
	// under the same id.
	facts := make(map[string]cFunctionFacts)
	refacted := make(map[unresolvedKey]struct{})
	setKey := func(n *schema.Node, moduleKey string) unresolvedKey {
		if n.Kind == goextract.KindFunction && symbols.LinksIncludes(n.Language) {
			return unresolvedKey{moduleKey: resolve.AnyModule, name: n.Name}
		}
		return unresolvedKey{moduleKey: moduleKey, name: n.Name}
	}
	setsByName := make(map[string][]string)
	fileOf := make(map[string]string)
	record := func(m map[unresolvedKey]map[string]struct{}, key unresolvedKey, id string) {
		ids := m[key]
		if ids == nil {
			ids = make(map[string]struct{})
			m[key] = ids
		}
		ids[id] = struct{}{}
	}
	nit, err := r0.IterateNodes()
	if err != nil {
		return nil, err
	}
	for nit.Next() {
		n := nit.Node()
		fileOf[n.Id] = n.FilePath
		if n.Kind == goextract.KindOverloadSet {
			setsByName[n.Name] = append(setsByName[n.Name], n.Id)
			continue
		}
		if n.Kind == goextract.KindFile || n.Kind == resolve.KindPackage {
			continue
		}
		moduleKeyOf := func(path string) (string, bool) {
			if key, ok := declared[path]; ok {
				return key, true
			}
			f, found := discovered[path]
			return f.ImportPath, found
		}
		if n.FilePath == "" {
			// A shared node has no file, so its module and its changed
			// state come from the files that emit it. It stays a
			// candidate after the sync only while a file that the sync
			// does not change still emits it: a shared node that loses
			// its last part changes its candidate set.
			for _, path := range emittersOf[n.Id] {
				// A deleted file is not discovered, and its module key is
				// then the one that its stored File record declares.
				moduleKey, ok := moduleKeyOf(path)
				if !ok {
					continue
				}
				key := unresolvedKey{moduleKey: moduleKey, name: n.Name}
				record(before, key, n.Id)
				if _, ok := changed[path]; ok {
					touched[key] = struct{}{}
				} else {
					record(after, key, n.Id)
				}
			}
			continue
		}
		// A deleted file has no module key unless its File record declares
		// one, but the set of a C or C++ function needs none.
		moduleKey, ok := moduleKeyOf(n.FilePath)
		key := setKey(n, symbols.ModuleKeyOf(moduleKey, n))
		if !ok && key.moduleKey != resolve.AnyModule {
			continue
		}
		if key.moduleKey == resolve.AnyModule {
			facts[n.Id] = factsOf(n)
		}
		record(before, key, n.Id)
		if _, ok := changed[n.FilePath]; ok {
			touched[key] = struct{}{}
		} else {
			record(after, key, n.Id)
		}
	}
	err = nit.Err()
	nit.Close()
	if err != nil {
		return nil, err
	}
	for _, r := range results {
		if r.Err != nil {
			continue
		}
		for _, en := range r.Nodes {
			if en.Node.Kind == goextract.KindFile || en.Node.Kind == goextract.KindOverloadSet {
				continue
			}
			key := setKey(en.Node, symbols.ModuleKeyOf(r.ImportPath, en.Node))
			record(after, key, en.Node.Id)
			touched[key] = struct{}{}
			if stored, ok := facts[en.Node.Id]; ok && stored != factsOf(en.Node) {
				refacted[key] = struct{}{}
			}
		}
	}

	targets := make(map[string]struct{})
	for key := range touched {
		if _, ok := refacted[key]; !ok && maps.Equal(before[key], after[key]) {
			continue
		}
		for id := range before[key] {
			targets[id] = struct{}{}
		}
		for id := range after[key] {
			targets[id] = struct{}{}
		}
		for _, id := range setsByName[key.name] {
			targets[id] = struct{}{}
		}
	}
	if len(targets) == 0 {
		return nil, nil
	}

	eit, err := r0.IterateEdges("")
	if err != nil {
		return nil, err
	}
	defer eit.Close()
	set := make(map[string]struct{})
	add := func(path string) {
		_, isChanged := changed[path]
		_, isDependent := dependents[path]
		if !isChanged && !isDependent {
			set[path] = struct{}{}
		}
	}
	// An edge that a shared node owns resolves again in each file that
	// emits the node: a file whose file node has a contains edge to it.
	sharedOwners := make(map[string]struct{})
	partsOf := make(map[string][]string)
	for eit.Next() {
		e := eit.Edge()
		if e.Kind == goextract.RefKindContains && fileOf[e.Target] == "" && nodeid.KindOf(e.Source) == goextract.KindFile {
			partsOf[e.Target] = append(partsOf[e.Target], fileOf[e.Source])
		}
		// A contains edge is resolved by its source's name: a method
		// names its receiver type. Every other edge is resolved by its
		// target's name.
		resolved := e.Target
		if e.Kind == goextract.RefKindContains {
			resolved = e.Source
		}
		_, ok := targets[resolved]
		if !ok && e.Kind == goextract.RefKindReferences {
			// A Go keyed literal has no edge to the value of a field.
			ok = slices.ContainsFunc(writtenValues(e), func(v string) bool { _, ok := targets[v]; return ok })
		}
		if !ok {
			continue
		}
		path := fileOf[resolve.EdgeOwnerID(e)]
		if e.Kind == goextract.RefKindContains && path == fileOf[resolved] {
			// The extractor makes a same-file contains edge itself, from
			// the declaration, so no other file can outbid it. Every
			// other edge resolves through the symbol index, in the same
			// file or not.
			continue
		}
		if path == "" {
			sharedOwners[resolve.EdgeOwnerID(e)] = struct{}{}
			continue
		}
		add(path)
	}
	if err := eit.Err(); err != nil {
		return nil, err
	}
	for id := range sharedOwners {
		for _, path := range partsOf[id] {
			add(path)
		}
	}
	return sortedKeys(set), nil
}

// cFunctionFacts are the fields of a C or C++ function that decide
// whether a call through a prototype reaches it.
type cFunctionFacts struct {
	exported, prototype bool
	paramKey            string
}

func factsOf(n *schema.Node) cFunctionFacts {
	return cFunctionFacts{n.GetIsExported(), n.GetPrototype(), n.GetCParamKey()}
}

// memberDependents returns, sorted, the files outside inBatch that refer
// to a field or a method through a class whose owner chain the reparse of
// paths can change. results hold those of every earlier wave too.
func memberDependents(idx *storeIndex, results []goextract.FileResult, paths []string, inBatch map[string]bool) ([]string, error) {
	fields, err := ownerDependents(idx, results, paths, inBatch)
	if err != nil {
		return nil, err
	}
	methods, err := methodDependents(idx, results, paths, inBatch)
	if err != nil {
		return nil, err
	}
	return mergeSortedPaths(fields, methods), nil
}

// mergeSortedPaths returns the sorted union of a and each slice of
// more. a is sorted and holds no path twice.
func mergeSortedPaths(a []string, more ...[]string) []string {
	n := len(a)
	for _, b := range more {
		n += len(b)
	}
	if n == len(a) {
		return a
	}
	set := make(map[string]struct{}, n)
	for _, p := range a {
		set[p] = struct{}{}
	}
	for _, b := range more {
		for _, p := range b {
			set[p] = struct{}{}
		}
	}
	return sortedKeys(set)
}

// filesWaitingOn returns, sorted, the paths of r0's files that are in
// neither changed nor dependents and whose unresolved names include one
// of names. An unresolved name under resolve.AnyModule matches a name in
// any module, and a name under anyRustModule matches each unresolved name
// of a Rust file.
func filesWaitingOn(r0 graphstore.Reader, names map[unresolvedKey]struct{}, changed, dependents map[string]struct{}) ([]string, error) {
	if len(names) == 0 {
		return nil, nil
	}
	skip := func(path string) bool {
		_, inChanged := changed[path]
		_, inDependents := dependents[path]
		return inChanged || inDependents
	}
	anyModule := make(map[string]bool, len(names))
	for k := range names {
		anyModule[k.name] = true
	}
	match := func(f *schema.File, u *schema.UnresolvedName) bool {
		if u.GetModuleKey() == resolve.AnyModule {
			return anyModule[u.GetName()]
		}
		if _, ok := names[unresolvedKey{moduleKey: anyRustModule, name: u.GetName()}]; ok && f.GetLanguage() == "rust" {
			return true
		}
		_, ok := names[unresolvedKey{moduleKey: u.GetModuleKey(), name: u.GetName()}]
		return ok
	}
	return filesWithUnresolved(r0, skip, match)
}

// filesWithUnresolved returns, sorted, the paths of r0's files that skip
// does not exclude and that have an unresolved name that match accepts.
func filesWithUnresolved(r0 graphstore.Reader, skip func(path string) bool, match func(*schema.File, *schema.UnresolvedName) bool) ([]string, error) {
	it, err := r0.IterateFiles()
	if err != nil {
		return nil, err
	}
	defer it.Close()

	var paths []string
	for it.Next() {
		f := it.File()
		path := f.GetPath()
		if skip(path) {
			continue
		}
		for _, u := range f.GetUnresolvedNames() {
			if match(f, u) {
				paths = append(paths, path)
				break
			}
		}
	}
	if err := it.Err(); err != nil {
		return nil, err
	}
	sort.Strings(paths)
	return paths, nil
}

// pruneFileSubgraph enumerates path's owned x/ entries in r0 and stages a
// DeleteNode/DeleteEdge on w for each — the mandatory
// IterateFileIndex-before-DeleteFileSubgraph ordering 04-01's Writer
// contract documents. Every deleted node id is recorded into goneIDs for
// the caller's dependent-detection step (D-02a).
func pruneFileSubgraph(r0 graphstore.Reader, w graphstore.Writer, path string, goneIDs map[string]struct{}, nodesRemoved, edgesRemoved *int) error {
	it, err := r0.IterateFileIndex(path)
	if err != nil {
		return err
	}
	defer it.Close()

	for it.Next() {
		entry := it.Entry()
		if entry.IsNode {
			if err := w.DeleteNode(entry.NodeID); err != nil {
				return err
			}
			goneIDs[entry.NodeID] = struct{}{}
			*nodesRemoved++
		} else {
			if err := w.DeleteEdge(entry.Source, entry.Kind, entry.Target); err != nil {
				return err
			}
			*edgesRemoved++
		}
	}
	return it.Err()
}

// pruneOwnedEdgesOnly enumerates path's owned x/ entries in r0 and stages
// a DeleteEdge on w for each EDGE entry only — node entries are skipped
// so a dependent file's own (content-unchanged) nodes and File record
// survive (RESEARCH Pattern 1 step 8): only its outgoing edges are
// discarded, to be regenerated fresh once it is re-extracted and
// re-resolved.
//
// CR-04: DeleteEdge alone only removes the edge's own e/ record — it never
// touches path's x/<path>/e/... file-index entry (that is what
// DeleteFileSubgraph's whole-region range-delete is for, and this is
// deliberately NOT a full-file prune, since path's own nodes/File record
// must survive). Without the paired DeleteFileIndexEdge call below, a
// dependent whose re-resolution produces a DIFFERENT edge target (or no
// edge at all) leaves the OLD x/ entry stranded — no matching e/ record,
// never cleaned up — until a later DIRECT prune of path enumerates it via
// IterateFileIndex and phantom-counts a no-op delete as a real removal,
// corrupting Meta.EdgeCount's arithmetic.
func pruneOwnedEdgesOnly(r0 graphstore.Reader, w graphstore.Writer, path string, edgesRemoved *int) error {
	it, err := r0.IterateFileIndex(path)
	if err != nil {
		return err
	}
	defer it.Close()

	for it.Next() {
		entry := it.Entry()
		if entry.IsNode {
			continue
		}
		if err := w.DeleteEdge(entry.Source, entry.Kind, entry.Target); err != nil {
			return err
		}
		if err := w.DeleteFileIndexEdge(path, entry.Source, entry.Kind, entry.Target); err != nil {
			return err
		}
		*edgesRemoved++
	}
	return it.Err()
}

// contentHash returns hex(sha256(file contents)) for the file at absPath
// — the same SHA-256 confirm step goextract.Extract computes internally,
// duplicated here (rather than exported from goextract) because Sync's
// stat-pre-filter needs this BEFORE deciding whether a file is even a
// reparse candidate, ahead of/independent from a full Extract call.
func contentHash(absPath string) (string, error) {
	data, err := os.ReadFile(absPath)
	if err != nil {
		return "", fmt.Errorf("indexer: reading %s: %w", absPath, err)
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}
