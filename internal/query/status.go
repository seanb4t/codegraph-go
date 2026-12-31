package query

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/seanb4t/codegraph-go/internal/gitmeta"
	"github.com/seanb4t/codegraph-go/internal/graphstore"
	"github.com/seanb4t/codegraph-go/internal/indexdir"
	"github.com/seanb4t/codegraph-go/internal/indexer/discover"
	"github.com/seanb4t/codegraph-go/internal/indexer/gobuild"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

// StatusResult mirrors testdata/golden/corpus/weft-go/status.json's shape
// (QRY-09), with TS-SQLite-specific keys remapped to Go/Pebble-truthful
// values or dropped, per CONTEXT D-05 and RESEARCH Open Question 2. This
// is the plan's authoritative per-key decision table:
//
//	TS key                          | Go/Pebble rendering                        | Rationale
//	---------------------------------|---------------------------------------------|----------
//	initialized                      | true (Status only runs on an opened Engine) | Unchanged — same concept
//	version                          | fmt.Sprintf("%d", schema.SchemaVersion)     | No codegraph-go release-version concept exists yet; schema version is the closest stable Go analog
//	projectPath / indexPath          | "" (empty string, key kept)                 | Engine carries no path context in its read-only Reader-only design (files_modified excludes engine.go this plan) — trivially satisfies T-03-05-Leak by having nothing host-specific to leak, while keeping the key present for output shape stability
//	fileCount / nodeCount / edgeCount | computed from IterateFiles/IterateNodes scans + Meta.EdgeCount | Unchanged concept, Go-sourced values
//	backend                          | "pebble" (a literal Pebble identifier)      | D-05's explicit example remapping
//	journalMode                      | dropped (key omitted)                       | No Pebble user-facing WAL/journal-mode analog (RESEARCH Open Question 2); D-05 permits dropping keys with no Go analog
//	nodesByKind / languages          | computed via a full IterateNodes() scan     | D-03's IterateNodes; reflects whichever LanguageSpecs are registered AND have discoverable files in the repo (a Go-only repo reads languages:["go"]; a repo with both Go and Python source, e.g. the weft corpus, reads languages:["go","python"] once Phase 5's Python extraction lands)
//	pendingChanges                   | {added:0,modified:0,removed:0}              | Phase-4 sync concept; the added/modified/removed COUNT breakdown remains an inert placeholder — computing it would require re-running Sync's diff at Status()-time (out of scope, RESEARCH A2). The plain existence of pending changes is now live via the new top-level `stale` field below (D-04a)
//	worktreeMismatch                 | live *gitmeta.Mismatch, {worktreeRoot,indexRoot} object or null | D-14/WORK-01 — computed via Engine.WorktreeMismatch(), which runs gitmeta.DetectIndexMismatch's 4-gate cascade against Engine.startPath (where the caller stood) vs repoRoot (the resolved index root). ★ Deliberate, scoped exception to this table's own projectPath/indexPath privacy stance below: those two keys are blanked to avoid leaking host-local absolute paths through the MCP surface, but the mismatch warning is USELESS without naming the two trees involved, and TS interpolates the identical raw paths (T-02-14, accepted) — so this key intentionally carries absolute host paths, but ONLY when a mismatch is genuinely detected; a clean tree still leaks nothing (nil)
//	stale                            | live bool (D-04a)                           | true when `.codegraph/.sync-pending` exists (watcher/daemon signal) OR — no-daemon fallback — the newest on-disk source-file mtime is newer than Meta.last_sync_unix_ms; this is the field that makes the sync-pending concept real this phase, see computeStale
//	index.builtWithVersion            | fmt.Sprintf("%d", schema.SchemaVersion)     | Same Go analog as top-level version — no separate release/build-version concept
//	index.builtWithExtractionVersion | meta.GetExtractorRevision()                 | The indexer revision that the store records. 0 for a store that records none, and for a store with no Meta
//	index.currentExtractionVersion   | schema.ExtractorRevision                    | The indexer revision of this build
//	index.reindexRecommended          | another schema version, indexer revision or system | Derived, not a literal placeholder — true when the stored Meta has another schema version, another indexer revision or another system than this build, and with no Meta
//	index.state                      | "complete" if Meta exists, else "not_indexed" | Best-effort Go analog of TS's index lifecycle state
//	index.pendingRefs                | 0 (always)                                  | Phase 2 resolves all refs at index time (no unresolved-ref persistence in Go v1); inert placeholder matching the golden's own steady-state 0
//	dbSizeBytes                      | filepath.WalkDir byte sum over .codegraph/store/ | D-07 — Pebble has no single-file page-count analog to SQLite; a recursive byte sum over the store dir (SSTables+WAL+MANIFEST) is the honest Go-truthful reading. Best-effort: an Engine with no repoRoot (New, not OpenAt) or an unreadable/missing store dir degrades to 0 rather than failing Status(). Reverses the golden-corpus strip on the Go side only — see D-08 and testdata/golden/README.md's volatile-fields table
//	filesByLanguage                  | map[string]int64, now emitted (key unsuppressed) | D-05 originally suppressed this key from --json to avoid a Go-vs-TS shape divergence — TS's own --json derives `languages` from this map and discards the counts. That Compatibility constraint was formally retired 2026-08-13 (engram record gw79qy2a9z): TS parity is no longer owed on --json shape, so v0.11.0 Phase 1 (FIXT-01) un-suppresses this key in the same diff as the new edge tally below. Still computed in the existing IterateFiles() scan by reading fileIt.File().Language — no new scan needed
//	edgesByKind                       | map[string]int64, new field, emitted        | v0.11.0 Phase 1 (FIXT-01) — a read-time-derived, per-edge-kind tally from one full edge scan, mirroring nodesByKind/buildExpandAdjacency's established full-scan shape (internal/query/expand.go). Unfiltered by RankEdges, so a kind outside the 9-kind ranked set (e.g. "contains") is still tallied rather than silently discarded. Sparse: a kind with zero observed edges is absent from the map, never present with value 0. Deliberately NOT stored in Meta — see Status()'s doc comment
//	skipped                           | *SkippedSources, or no key                  | The number of source files that the index left out, and the number for each reason. Status drops the rows, and only `codegraph status --skipped` fills them. No key for a store that does not record its skipped paths, so 0 always means that none was skipped
//	(no lastIndexed / *_at keys)      | omitted entirely                           | Volatile fields per testdata/golden/README.md's stripping rules — never rendered (dbSizeBytes above is the one documented exception, D-08)
type StatusResult struct {
	Initialized      bool              `json:"initialized"`
	Version          string            `json:"version"`
	ProjectPath      string            `json:"projectPath"`
	IndexPath        string            `json:"indexPath"`
	FileCount        int64             `json:"fileCount"`
	NodeCount        int64             `json:"nodeCount"`
	EdgeCount        int64             `json:"edgeCount"`
	DbSizeBytes      int64             `json:"dbSizeBytes"`
	Backend          string            `json:"backend"`
	NodesByKind      map[string]int64  `json:"nodesByKind"`
	EdgesByKind      map[string]int64  `json:"edgesByKind"`
	FilesByLanguage  map[string]int64  `json:"filesByLanguage"`
	Languages        []string          `json:"languages"`
	PendingChanges   PendingChanges    `json:"pendingChanges"`
	WorktreeMismatch *gitmeta.Mismatch `json:"worktreeMismatch"`
	Stale            bool              `json:"stale"`
	Index            IndexHealth       `json:"index"`
	Skipped          *SkippedSources   `json:"skipped,omitempty"`
}

// PendingChanges mirrors the golden's pendingChanges shape — a Phase-4
// sync concept rendered as an inert all-zero placeholder in Phase 3 (see
// StatusResult's mapping table).
type PendingChanges struct {
	Added    int `json:"added"`
	Modified int `json:"modified"`
	Removed  int `json:"removed"`
}

// IndexHealth mirrors the golden's index.* shape. Its version field holds
// the schema version, and its two extraction fields hold the indexer
// revision (see StatusResult's mapping table).
type IndexHealth struct {
	BuiltWithVersion           string `json:"builtWithVersion"`
	BuiltWithExtractionVersion uint32 `json:"builtWithExtractionVersion"`
	CurrentExtractionVersion   uint32 `json:"currentExtractionVersion"`
	ReindexRecommended         bool   `json:"reindexRecommended"`
	// OtherSystem reports that a binary of another system wrote the index, or
	// that the index records no system, as one of an older codegraph.
	// It chooses the text of the advisory, and no output shape holds it.
	OtherSystem bool   `json:"-"`
	State       string `json:"state"`
	PendingRefs int    `json:"pendingRefs"`
}

// staleSidecarName is the watcher/daemon's pending-sync touch-file (D-04a,
// RESEARCH Pattern 4): present under the resolved .codegraph/ directory
// between the first debounced file event and the next successful sync
// commit, which removes it.
const staleSidecarName = indexdir.PendingName

// newestSourceMtime walks root and returns the newest modification time of
// a source file. It is the raw signal of the staleness check when no daemon
// runs.
func newestSourceMtime(root string) (time.Time, error) {
	var newest time.Time
	err := walkSourceFiles(root, func(_ string, info fs.FileInfo) {
		if info.ModTime().After(newest) {
			newest = info.ModTime()
		}
	})
	if err != nil {
		return time.Time{}, err
	}
	return newest, nil
}

// walkSourceFiles calls visit with the path and the stat of each file under
// root that a sync could index. It prunes and skips what discover.DirFilter
// skips: the name rules, the index of root and the git ignore rules. Of the
// files that remain, it stats only those whose extension discover.SourceSpec
// claims. The store writes its own files after each sync, and they are not
// sources.
func walkSourceFiles(root string, visit func(path string, info fs.FileInfo)) error {
	filter, err := discover.NewDirFilter(root)
	if err != nil {
		return err
	}
	return filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p != root && filter.SkipDir(p) {
				return fs.SkipDir
			}
			return nil
		}
		if _, ok := discover.SourceSpec(d.Name()); !ok || filter.SkipFile(p) {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		visit(p, info)
		return nil
	})
}

// computeStale reports the live staleness signal (D-04a): true when the
// watcher/daemon's .codegraph/.sync-pending sidecar is present, or — the
// no-daemon fallback — when the newest on-disk source-file mtime under the
// repo root is newer than meta's last_sync_unix_ms. meta may be nil (no
// Meta record yet, e.g. a store that exists but was never indexed), in
// which case any discovered file is considered newer than the zero-value
// "never synced" timestamp. An Engine with no repoRoot configured (New,
// not OpenAt) has no filesystem context to check and reports not stale
// rather than erroring — Node/Explore's disk reads already reject that
// configuration outright, but Status must degrade safely (T-04-06-02).
func (e *Engine) computeStale(meta *schema.Meta) (bool, error) {
	if e.repoRoot == "" {
		return false, nil
	}

	sidecar := filepath.Join(e.repoRoot, indexdir.Name, staleSidecarName)
	if _, err := os.Stat(sidecar); err == nil {
		return true, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return false, err
	}

	newest, err := newestSourceMtime(e.repoRoot)
	if err != nil {
		return false, err
	}

	var lastSync int64
	if meta != nil {
		lastSync = meta.GetLastSyncUnixMs()
	}
	return newest.UnixMilli() > lastSync, nil
}

// dbSizeBytes sums every regular file's size under storeDir (D-07),
// mirroring newestSourceMtime's best-effort degrade-on-error philosophy
// with one refinement: a per-entry error DEEPER in the tree (e.g. an
// SSTable deleted mid-walk by a live Pebble compaction) is skipped rather
// than aborting the walk, so a partially unreadable store still yields a
// partial sum; but a failure to even start walking storeDir itself (e.g.
// it does not exist) is surfaced as this function's own error return,
// which Status() below deliberately swallows — DbSizeBytes stays 0 and
// the whole status call still succeeds (T-02-07's "a failed walk leaves
// DbSizeBytes at 0 without erroring Status()"). Note
// pebble.DB.Metrics().DiskSpaceUsage() exists in the pinned pebble/v2
// v2.1.6 and is a cheaper, more idiomatic future path, but it requires
// extending graphstore.GraphStore/Reader and giving Engine a store handle
// rather than just its snapshot Reader — plumbing this plan deliberately
// did not take on. Documented future optimization, not a blocker.
func dbSizeBytes(storeDir string) (int64, error) {
	var total int64
	err := filepath.WalkDir(storeDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if p == storeDir {
				return err // can't even start the walk — surface it, caller degrades
			}
			return nil // best-effort: skip unreadable entries deeper in the tree, don't abort
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		total += info.Size()
		return nil
	})
	return total, err
}

// Status reports index health/counts (QRY-09) by scanning the frozen
// graph: fileCount + filesByLanguage from a single IterateFiles scan,
// nodeCount + nodesByKind from a single IterateNodes scan, and
// edgesByKind from a single full edge-iteration scan (v0.11.0 Phase 1,
// FIXT-01) mirroring buildExpandAdjacency's established full-scan shape
// (internal/query/expand.go), unfiltered by RankEdges so a kind outside
// the 9-kind ranked set is still tallied. edgeCount itself still comes
// from GetMeta's indexer-stamped Meta.EdgeCount aggregate
// (internal/indexer/resolve.go) — a separate read from edgesByKind, not a
// sum of it. skipped holds the counts of SkippedSources, which scans the
// file records again and the records of the skipped paths.
//
// A full edge scan is now UNCONDITIONAL on every status call — previously
// this method read only Meta.EdgeCount and never scanned edges at all.
// edgesByKind is deliberately derived fresh at read time on every call
// and never stored in Meta: D-01 scopes this phase to `status`, not to
// indexer/Meta changes, so a future phase MAY choose to stamp a per-kind
// aggregate at index time to remove this scan's cost — a real, named
// future optimization, not an oversight. Edge keys are
// `edge/<src>/<kind>/<dst>` with no leading kind segment
// (internal/graphstore/keys.go), so no cheaper per-kind prefix scan is
// available today: one full scan tallying every kind at once is the
// correct and only reasonable approach given the current key layout.
//
// Every scan-derived count in the returned StatusResult (fileCount,
// nodeCount, nodesByKind, filesByLanguage, edgesByKind, skipped) comes
// from the SAME e.reader snapshot, so they are mutually consistent with each
// other. Meta.EdgeCount, by contrast, is a separately-stamped aggregate
// the indexer writes at index time — while a background re-index is in
// flight, it may legitimately disagree with the sum of edgesByKind. That
// disagreement is a true reading of an index mid-write, not a bug.
//
// languages is derived from filesByLanguage (D-05: count > 0, sorted),
// not from a separate node-scan languageSet, so it reflects every file
// the indexer discovered and stored — including a file that yields zero
// extracted nodes — rather than only files with at least one resolved
// node. A missing Meta record (a store that exists but was never
// indexed) is tolerated rather than treated as an error: counts fall
// back to the scanned values and index.state reports "not_indexed".
//
// ctx (WR-01) is threaded through to WorktreeMismatch, which spawns up to
// four git subprocesses — see WorktreeMismatch's doc comment for why this
// must be the caller's real, cancelable context rather than
// context.Background().
func (e *Engine) Status(ctx context.Context) (StatusResult, error) {
	// Each iterator below is closed explicitly right after its own Err()
	// check — on BOTH the success and error path, before any return — so
	// no iterator is ever retained deferred to method exit and no early
	// return can leak one. The scans run one at a time rather than all
	// held open simultaneously.
	fileIt, err := e.reader.IterateFiles()
	if err != nil {
		return StatusResult{}, err
	}

	var fileCount int64
	filesByLang := make(map[string]int64)
	for fileIt.Next() {
		fileCount++
		if lang := fileIt.File().Language; lang != "" {
			filesByLang[lang]++
		}
	}
	fileErr := fileIt.Err()
	fileIt.Close()
	if fileErr != nil {
		return StatusResult{}, fileErr
	}

	nodeIt, err := e.reader.IterateNodes()
	if err != nil {
		return StatusResult{}, err
	}

	nodesByKind := make(map[string]int64)
	var nodeCount int64
	for nodeIt.Next() {
		n := nodeIt.Node()
		nodeCount++
		nodesByKind[n.Kind]++
	}
	nodeErr := nodeIt.Err()
	nodeIt.Close()
	if nodeErr != nil {
		return StatusResult{}, nodeErr
	}

	// v0.11.0 Phase 1 (FIXT-01): the new edgesByKind scan. Unfiltered by
	// RankEdges — a kind outside the ranked 9 (e.g. "contains") must
	// still be measured, not silently discarded (see doc comment above).
	edgeIt, err := e.reader.IterateEdges("")
	if err != nil {
		return StatusResult{}, err
	}

	edgesByKind := make(map[string]int64)
	for edgeIt.Next() {
		edgesByKind[edgeIt.Edge().Kind]++
	}
	edgeErr := edgeIt.Err()
	edgeIt.Close()
	if edgeErr != nil {
		return StatusResult{}, edgeErr
	}

	languages := make([]string, 0, len(filesByLang))
	for lang, count := range filesByLang {
		if count > 0 {
			languages = append(languages, lang)
		}
	}
	sort.Strings(languages)

	meta, err := e.reader.GetMeta()
	if err != nil && !errors.Is(err, graphstore.ErrNotFound) {
		return StatusResult{}, err
	}

	version := fmt.Sprintf("%d", schema.SchemaVersion)
	var edgeCount int64
	state := "not_indexed"
	reindexRecommended, otherSystem := true, false
	var builtRevision uint32
	if meta != nil {
		edgeCount = meta.GetEdgeCount()
		state = "complete"
		builtRevision = meta.GetExtractorRevision()
		otherSystem = !schema.IsForPlatform(meta, gobuild.Host().String())
		reindexRecommended = !schema.IsCurrentSchemaVersion(meta) || !schema.IsCurrentExtractorRevision(meta) || otherSystem
	}

	stale, err := e.computeStale(meta)
	if err != nil {
		return StatusResult{}, err
	}

	// D-07: best-effort — an Engine with no repoRoot (New, not OpenAt) or
	// a missing/unreadable store dir degrades DbSizeBytes to 0 rather
	// than failing the whole status call (T-02-07).
	var dbSize int64
	if e.repoRoot != "" {
		if size, err := dbSizeBytes(filepath.Join(e.repoRoot, indexdir.Name, indexdir.StoreName)); err == nil {
			dbSize = size
		}
	}

	skipped, err := e.SkippedSources()
	if err != nil {
		return StatusResult{}, err
	}
	if skipped != nil {
		skipped.Files, skipped.OtherPaths = nil, nil
	}

	return StatusResult{
		Initialized:      true,
		Version:          version,
		FileCount:        fileCount,
		NodeCount:        nodeCount,
		EdgeCount:        edgeCount,
		DbSizeBytes:      dbSize,
		Stale:            stale,
		Backend:          "pebble",
		NodesByKind:      nodesByKind,
		EdgesByKind:      edgesByKind,
		FilesByLanguage:  filesByLang,
		Languages:        languages,
		WorktreeMismatch: e.WorktreeMismatch(ctx),
		Index: IndexHealth{
			BuiltWithVersion:           version,
			BuiltWithExtractionVersion: builtRevision,
			CurrentExtractionVersion:   schema.ExtractorRevision,
			ReindexRecommended:         reindexRecommended,
			OtherSystem:                otherSystem,
			State:                      state,
			PendingRefs:                0,
		},
		Skipped: skipped,
	}, nil
}

// MarshalStatusJSON renders a StatusResult as --json output, matching
// search.go/traverse.go's Marshal* convention.
func MarshalStatusJSON(r StatusResult) ([]byte, error) {
	return json.Marshal(r)
}
