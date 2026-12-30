package query

import (
	"encoding/json"
	"errors"
	"slices"
	"sort"
	"strings"

	"github.com/seanb4t/codegraph-go/internal/graphstore"
	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

// BuildReverseAdjacency builds an in-memory reverse-adjacency map keyed
// by edge.Target, from one full IterateEdges("") scan (D-04). It is
// filtered to goextract.RefKindCalls only — callers/impact/affected are
// call-graph traversals, and the golden callers.json/callees.json/
// impact.json shapes contain only call targets, never contains/embeds/
// imports edges, so a raw unfiltered scan would leak unrelated
// relationships into caller/blast-radius results.
//
// This is built fresh inside every caller (Callers/Impact/Affected) —
// no package-level cache, no sync.Once (RESEARCH Pitfall 2 /
// T-03-04-Stale): a long-lived process (the future MCP server) must
// never serve a stale point-in-time reverse view across multiple calls,
// even though Phase 3's CLI invocations are one-scan-per-process anyway.
// Exported (Phase 4, 04-02) so internal/indexer.Sync() can reuse this
// exact scan for dependent-file detection (D-02a) — callers outside
// this package MUST follow the same fresh-per-call discipline: never
// cache the result across a Sync() invocation.
func BuildReverseAdjacency(r graphstore.Reader) (map[string][]*schema.Edge, error) {
	return reverseEdgeIndex(r, func(e *schema.Edge) bool { return e.Kind == goextract.RefKindCalls })
}

// reverseEdgeIndex keys each edge that keep accepts by its target, from
// one full IterateEdges("") scan, in iteration order.
func reverseEdgeIndex(r graphstore.Reader, keep func(*schema.Edge) bool) (map[string][]*schema.Edge, error) {
	it, err := r.IterateEdges("")
	if err != nil {
		return nil, err
	}
	defer it.Close()

	idx := make(map[string][]*schema.Edge)
	for it.Next() {
		e := it.Edge()
		if !keep(e) {
			continue
		}
		idx[e.Target] = append(idx[e.Target], e)
	}
	if err := it.Err(); err != nil {
		return nil, err
	}
	return idx, nil
}

// buildReverseAdjacency is BuildReverseAdjacency behind an unexported
// package var — the same test-only control-seam convention
// internal/graphstore/pebble_store.go's openLockRetrySleep uses — so a
// test can count invocations of the reverse-adjacency build without an
// exported setter and with no production behavior change. detail.go's
// buildSingleDefDetail and buildMultiDefDetail route through this var
// rather than calling BuildReverseAdjacency directly, so the once-per-
// call discipline they preserve is counted rather than merely asserted
// from the code (ENG-01 performance invariant).
var buildReverseAdjacency = BuildReverseAdjacency

// filegraphKindPackage is internal/indexer/resolve.go's unexported
// kindPackage — its value is duplicated here as a string literal, not
// imported, because it is deliberately unexported by internal/indexer and
// this comment is what ties the two together (mirrors validate.go's
// knownKinds convention); if kindPackage's value ever changes, this
// literal must change with it. D-08 forbids touching resolve.go itself —
// the correction stays inside this phase's new code, at the read site.
const filegraphKindPackage = "package"

// FileGraphNode is one file-granularity node in Engine.FileGraph()'s
// rollup (ENG-03, GRF-02).
type FileGraphNode struct {
	// Path is the file's repo-relative path (schema.Node.FilePath).
	Path string
	// Language is the file's language, taken from its own KindFile
	// record when one is present, else the first non-empty Language seen
	// among the file's retained symbol records.
	Language string
	// SymbolCount is the number of DECLARED symbols in the file. The
	// file's own file-kind record is NOT a symbol the file declares and
	// is never counted, nor is a synthetic package record (both are
	// excluded before this tally runs) — a file declaring three symbols
	// reports three, never four (review M-4).
	SymbolCount int64
	// CycleID is 0 for a node in no strongly-connected cycle and is
	// populated by the cycle detector, not by this scan.
	CycleID int
	// CommunityID is a 1-based canonical community id assigned by
	// AssignCommunities, computed fresh on every FileGraph() call
	// (GRF-06, D-15). 0 means "not computed" and is never emitted once
	// the assignment pass has run — unlike CycleID, every node gets
	// exactly one community, so a fully-populated FileGraphNode never
	// carries a zero CommunityID (D-03).
	CommunityID int
}

// FileGraphEdge is one aggregated source-file-to-target-file edge in
// Engine.FileGraph()'s rollup, with a sparse per-kind count.
type FileGraphEdge struct {
	SourceFile string
	TargetFile string
	// KindCounts holds one entry per observed edge kind rolled into this
	// file pair. A kind with zero observed edges is absent from the map,
	// never present with value 0 (mirrors edgesByKind's sparse-map
	// convention, status.go).
	KindCounts map[string]int64
	TotalCount int64
	// InCycle is true when both this edge's endpoints carry the same
	// non-zero CycleID — populated by the cycle detector, not by this
	// scan.
	InCycle bool
}

// FileGraphResult is Engine.FileGraph()'s return value: the aggregated
// file-granularity node and edge rollup, plus counts of every exclusion
// the scan made — an exclusion is never silent (D-03, D-08).
type FileGraphResult struct {
	Nodes []FileGraphNode
	Edges []FileGraphEdge
	// ExcludedPackageNodes counts synthetic "package"-kind pseudo-nodes
	// (and any other record with an empty FilePath) skipped in the node
	// scan (D-08).
	ExcludedPackageNodes int64
	// ExcludedSelfEdges counts edges of a retained kind whose source and
	// target roll up to the same file (D-03).
	ExcludedSelfEdges int64
	// ExcludedContainsEdges counts edges of kind "contains" excluded
	// before aggregation (D-03).
	ExcludedContainsEdges int64
	// CycleCount is the number of distinct strongly-connected components
	// of size 2 or more found over the aggregated file adjacency —
	// populated by the cycle detector, not by this scan.
	CycleCount int
	// CommunityCount is the number of distinct community ids assigned
	// over Nodes (GRF-06, D-15) — singletons count, so CommunityCount
	// equals the maximum CommunityID assigned.
	CommunityCount int
}

// fileAgg accumulates FileGraph's scan-one state per distinct file path:
// the language to report and the count of declared (non-file-kind,
// non-excluded) symbol records.
type fileAgg struct {
	language             string
	languageFromFileKind bool
	symbolCount          int64
}

// filePairKey identifies one aggregated source-file/target-file pair in
// FileGraph's scan-two accumulation map.
type filePairKey struct {
	source string
	target string
}

// FileGraph computes Engine.FileGraph()'s file-granularity rollup
// (ENG-03, GRF-02, D-05/D-09).
//
// It is built FRESH inside every call, with no package-level cache and no
// once-latch — mirroring BuildReverseAdjacency's fresh-per-call
// discipline above (D-05).
//
// It needs TWO scans, not one: schema.Edge carries no file path and node
// IDs are opaque content hashes, so resolving an edge's endpoints to
// their containing files requires a full node scan (mapping node id to
// file path) before the edge scan can be aggregated (D-09, correcting
// D-05's single-scan assumption).
//
// Synthetic "package"-kind pseudo-nodes (internal/indexer/resolve.go's
// unexported kindPackage) are excluded from the node scan: they are
// synthetic intra-module-import targets with no owning file (FilePath ==
// "" always), and a naive node-to-file lookup would otherwise roll their
// edges into a phantom "" file (D-08).
//
// "contains" edges and file-level self-edges (an edge whose source and
// target roll up to the SAME file) are excluded from the edge scan, for
// every retained kind — "contains" is symbol-in-file containment, which
// at file granularity is near-universal self-edge noise; an edge between
// two different symbols in the same file is not a dependency between
// files (D-03).
func (e *Engine) FileGraph() (FileGraphResult, error) {
	// Scan one: IterateNodes() over the whole n/ namespace, building the
	// node-id-to-file-path map that scan two's edge aggregation depends
	// on, and the per-file symbol tally and language.
	nodeIt, err := e.reader.IterateNodes()
	if err != nil {
		return FileGraphResult{}, err
	}
	defer nodeIt.Close()

	nodeFile := make(map[string]string)
	fileAggs := make(map[string]*fileAgg)
	var excludedPackageNodes int64

	for nodeIt.Next() {
		n := nodeIt.Node()
		if n.Kind == filegraphKindPackage || n.FilePath == "" {
			excludedPackageNodes++
			continue
		}
		nodeFile[n.Id] = n.FilePath

		agg, ok := fileAggs[n.FilePath]
		if !ok {
			agg = &fileAgg{}
			fileAggs[n.FilePath] = agg
		}
		if n.Kind == goextract.KindFile {
			agg.language = n.Language
			agg.languageFromFileKind = true
			continue
		}
		agg.symbolCount++
		if !agg.languageFromFileKind && agg.language == "" && n.Language != "" {
			agg.language = n.Language
		}
	}
	if err := nodeIt.Err(); err != nil {
		return FileGraphResult{}, err
	}

	// Scan two: IterateEdges("") — the empty prefix, because ten of the
	// eleven edge kinds are retained and only "contains" is dropped, so a
	// per-kind-filtered scan would need to run ten times over.
	edgeIt, err := e.reader.IterateEdges("")
	if err != nil {
		return FileGraphResult{}, err
	}
	defer edgeIt.Close()

	pairCounts := make(map[filePairKey]map[string]int64)
	var excludedContainsEdges, excludedSelfEdges int64

	for edgeIt.Next() {
		edge := edgeIt.Edge()
		if edge.Kind == goextract.RefKindContains {
			excludedContainsEdges++
			continue
		}
		srcFile, ok := nodeFile[edge.Source]
		if !ok {
			continue
		}
		tgtFile, ok := nodeFile[edge.Target]
		if !ok {
			continue
		}
		if srcFile == tgtFile {
			excludedSelfEdges++
			continue
		}
		key := filePairKey{source: srcFile, target: tgtFile}
		counts, ok := pairCounts[key]
		if !ok {
			counts = make(map[string]int64)
			pairCounts[key] = counts
		}
		counts[edge.Kind]++
	}
	if err := edgeIt.Err(); err != nil {
		return FileGraphResult{}, err
	}

	// Materialize nodes, sorted ascending by path.
	paths := make([]string, 0, len(fileAggs))
	for path := range fileAggs {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	resultNodes := make([]FileGraphNode, 0, len(paths))
	for _, path := range paths {
		agg := fileAggs[path]
		resultNodes = append(resultNodes, FileGraphNode{
			Path:        path,
			Language:    agg.language,
			SymbolCount: agg.symbolCount,
		})
	}

	// Materialize edges, sorted ascending by source file then target file.
	pairKeys := make([]filePairKey, 0, len(pairCounts))
	for key := range pairCounts {
		pairKeys = append(pairKeys, key)
	}
	sort.Slice(pairKeys, func(i, j int) bool {
		if pairKeys[i].source != pairKeys[j].source {
			return pairKeys[i].source < pairKeys[j].source
		}
		return pairKeys[i].target < pairKeys[j].target
	})
	resultEdges := make([]FileGraphEdge, 0, len(pairKeys))
	for _, key := range pairKeys {
		counts := pairCounts[key]
		var total int64
		for _, c := range counts {
			total += c
		}
		resultEdges = append(resultEdges, FileGraphEdge{
			SourceFile: key.source,
			TargetFile: key.target,
			KindCounts: counts,
			TotalCount: total,
		})
	}

	result := FileGraphResult{
		Nodes:                 resultNodes,
		Edges:                 resultEdges,
		ExcludedPackageNodes:  excludedPackageNodes,
		ExcludedSelfEdges:     excludedSelfEdges,
		ExcludedContainsEdges: excludedContainsEdges,
	}

	// Cycle detection (GRF-04, D-06) runs server-side over the aggregated
	// file adjacency this scan just built — kind-agnostic, since a
	// dependency cycle is a cycle regardless of which edge kinds compose
	// it. Built fresh here alongside everything else FileGraph derives;
	// no separate cache.
	cycleAdj := make(map[string][]string, len(resultEdges))
	for _, edge := range resultEdges {
		cycleAdj[edge.SourceFile] = append(cycleAdj[edge.SourceFile], edge.TargetFile)
	}
	cycleIDs := stronglyConnectedCycles(cycleAdj)

	distinctCycles := make(map[int]struct{})
	for i := range result.Nodes {
		if id, ok := cycleIDs[result.Nodes[i].Path]; ok {
			result.Nodes[i].CycleID = id
			distinctCycles[id] = struct{}{}
		}
	}
	for i := range result.Edges {
		srcID, srcOK := cycleIDs[result.Edges[i].SourceFile]
		tgtID, tgtOK := cycleIDs[result.Edges[i].TargetFile]
		// An edge between two DIFFERENT cycles is not itself part of a
		// cycle and must not be marked.
		result.Edges[i].InCycle = srcOK && tgtOK && srcID == tgtID
	}
	result.CycleCount = len(distinctCycles)

	// Community detection (GRF-06, D-15) runs server-side, fresh
	// alongside everything else FileGraph derives — no cache, no store
	// write. Every node gets exactly one id (D-03), so no `ok` check is
	// needed on the lookup, unlike the cycle block above.
	communityIDs := AssignCommunities(result.Nodes, result.Edges)
	distinctCommunities := make(map[int]struct{})
	for i := range result.Nodes {
		id := communityIDs[result.Nodes[i].Path]
		result.Nodes[i].CommunityID = id
		distinctCommunities[id] = struct{}{}
	}
	result.CommunityCount = len(distinctCommunities)

	return result, nil
}

// BuildImplementsIndex builds an in-memory index of "implements" edges
// keyed by edge.Target (the interface node), from one full
// IterateEdges("") scan — mirrors BuildReverseAdjacency's shape exactly
// (same fresh-per-call discipline, no package-level cache/sync.Once).
// Explore reads it to shorten the source of types that share an
// interface. No traversal of calls reads it.
func BuildImplementsIndex(r graphstore.Reader) (map[string][]*schema.Edge, error) {
	idx, err := reverseEdgeIndex(r, func(e *schema.Edge) bool { return e.Kind == goextract.EdgeKindImplements })
	if err != nil {
		return nil, err
	}
	for _, edges := range idx {
		sort.Slice(edges, func(i, j int) bool { return edges[i].Source < edges[j].Source })
	}
	return idx, nil
}

// buildContainsIndex maps each contained node to the id of the node that
// contains it: a member to its type, and a top-level symbol to its file.
// It makes one full IterateEdges("") scan, with BuildReverseAdjacency's
// fresh-per-call discipline.
func buildContainsIndex(r graphstore.Reader) (map[string]string, error) {
	it, err := r.IterateEdges("")
	if err != nil {
		return nil, err
	}
	defer it.Close()

	owners := make(map[string]string)
	// An overload set sits between a type and its overloads: type
	// contains set, set contains each overload. The index folds the set
	// away, so an overload names its type.
	setOwner := make(map[string]string)
	viaSet := make(map[string]string)
	for it.Next() {
		e := it.Edge()
		if e.Kind != goextract.RefKindContains {
			continue
		}
		switch {
		case isOverloadSetID(e.Target):
			setOwner[e.Target] = e.Source
		case isOverloadSetID(e.Source):
			viaSet[e.Target] = e.Source
		default:
			owners[e.Target] = e.Source
		}
	}
	if err := it.Err(); err != nil {
		return nil, err
	}
	for member, set := range viaSet {
		if owner, ok := setOwner[set]; ok {
			owners[member] = owner
		}
	}
	return owners, nil
}

// isOverloadSetID reports whether id names an overload_set node: a node
// id starts with its kind.
func isOverloadSetID(id string) bool {
	return strings.HasPrefix(id, goextract.KindOverloadSet+":")
}

// setsOfMembers returns, sorted by id, the overload set nodes that
// contain a member whose id is in members.
func (e *Engine) setsOfMembers(members map[string]bool) ([]*schema.Node, error) {
	it, err := e.reader.IterateEdges("")
	if err != nil {
		return nil, err
	}
	defer it.Close()
	ids := make(map[string]bool)
	for it.Next() {
		edge := it.Edge()
		if edge.Kind == goextract.RefKindContains && isOverloadSetID(edge.Source) && members[edge.Target] {
			ids[edge.Source] = true
		}
	}
	if err := it.Err(); err != nil {
		return nil, err
	}
	sorted := make([]string, 0, len(ids))
	for id := range ids {
		sorted = append(sorted, id)
	}
	sort.Strings(sorted)
	var sets []*schema.Node
	for _, id := range sorted {
		n, err := e.reader.GetNode(id)
		if err != nil {
			if errors.Is(err, graphstore.ErrNotFound) {
				continue
			}
			return nil, err
		}
		sets = append(sets, n)
	}
	return sets, nil
}

// implementedInterfaces inverts implementsIdx (Target/interface-keyed)
// into a Source/struct-keyed view (typeID -> []interfaceID) — cheap,
// built from the SAME already-materialized implementsIdx (no second
// IterateEdges scan): the number of implements edges is small relative to
// the whole graph.
func implementedInterfaces(implementsIdx map[string][]*schema.Edge) map[string][]string {
	out := make(map[string][]string)
	ifaceIDs := make([]string, 0, len(implementsIdx))
	for ifaceID := range implementsIdx {
		ifaceIDs = append(ifaceIDs, ifaceID)
	}
	sort.Strings(ifaceIDs)
	for _, ifaceID := range ifaceIDs {
		for _, e := range implementsIdx[ifaceID] {
			out[e.Source] = append(out[e.Source], ifaceID)
		}
	}
	return out
}

// nodeLocation projects a schema.Node to the locations-only Location
// shape (search.go, D-06) shared by callers/callees/impact/affected.
func nodeLocation(n *schema.Node) Location {
	return Location{
		Name:      n.Name,
		Kind:      n.Kind,
		FilePath:  n.FilePath,
		StartLine: n.StartLine,
		Module:    n.Module,
	}
}

// buildConstraint returns the build constraint of the file at path. It is
// "" for a file with none, and for a path that has no file record, such as
// the empty path of a package.
func (e *Engine) buildConstraint(path string) (string, error) {
	f, err := e.reader.GetFile(path)
	if errors.Is(err, graphstore.ErrNotFound) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return f.BuildConstraint, nil
}

// buildAccessIndex keys each references edge with an access role by its
// target, the data symbol that the edge reads or writes. It sits behind
// a package var, as buildReverseAdjacency does, so a test can count its
// calls.
var buildAccessIndex = func(r graphstore.Reader) (map[string][]*schema.Edge, error) {
	return reverseEdgeIndex(r, func(e *schema.Edge) bool {
		return e.Kind == goextract.RefKindReferences && e.Metadata[goextract.MetaAccess] != ""
	})
}

// sortLocations orders locs by FilePath, then Name, then StartLine
// (WR-05, 08-REVIEW.md) — mirrors files.go's sortFileTree discipline
// ("--json output must be reproducible", D-06). Impact/Callers/Affected's
// result order previously depended entirely on the underlying
// graphstore.Reader's IterateNodes/IterateEdges enumeration order plus
// Go's frontier-processing order — a guarantee that lives outside this
// package and is not asserted by any test here. This final sort makes
// determinism a property of this package's own code, not an unverified
// upstream iteration-order contract. sort.SliceStable (not sort.Slice)
// is used so ties on the full (FilePath, Name, StartLine) key still
// resolve deterministically across repeated calls.
func sortLocations(locs []Location) {
	sort.SliceStable(locs, func(i, j int) bool { return locationLess(locs[i], locs[j]) })
}

// locationLess is the order of sortLocations: FilePath, Name, StartLine,
// then the definition label, the signature, the kind and the module.
func locationLess(a, b Location) bool {
	if a.FilePath != b.FilePath {
		return a.FilePath < b.FilePath
	}
	if a.Name != b.Name {
		return a.Name < b.Name
	}
	if a.StartLine != b.StartLine {
		return a.StartLine < b.StartLine
	}
	// Rows of one symbol for two start nodes tie above. These keys
	// order them by what the row shows, never by a node id.
	if a.Definition != b.Definition {
		return definitionLabelLess(a.Definition, b.Definition)
	}
	if a.Signature != b.Signature {
		return a.Signature < b.Signature
	}
	if a.Kind != b.Kind {
		return a.Kind < b.Kind
	}
	return a.Module < b.Module
}

// sortAndCap sorts locs and then cuts them to limit (0 means no limit)
// and to MaxLimit (WR-05/WR-02). The sort comes first, so the capped
// subset is the first N in sorted order and does not depend on the
// order in which the store returned the edges.
func sortAndCap(locs []Location, limit int) []Location {
	sortLocations(locs)
	if limit > 0 && limit < len(locs) {
		locs = locs[:limit]
	}
	if len(locs) > MaxLimit {
		locs = locs[:MaxLimit]
	}
	return locs
}

// CalleesResult mirrors the golden callees.json shape: {"symbol",
// "callees": [locations]}.
type CalleesResult struct {
	Symbol  string     `json:"symbol"`
	Callees []Location `json:"callees"`

	// Definitions lists the definitions of Symbol when the query spans
	// them, and is nil otherwise.
	Definitions []Location `json:"definitions,omitempty"`
}

// CallersResult mirrors the golden callers.json shape: {"symbol",
// "callers": [locations]}.
type CallersResult struct {
	Symbol  string     `json:"symbol"`
	Callers []Location `json:"callers"`

	// Definitions lists the definitions of Symbol when the query spans
	// them, and is nil otherwise.
	Definitions []Location `json:"definitions,omitempty"`
}

// ImpactResult mirrors the golden impact.json shape: {"symbol","depth",
// "nodeCount","edgeCount","affected": [locations]}.
type ImpactResult struct {
	Symbol    string     `json:"symbol"`
	Depth     int        `json:"depth"`
	NodeCount int        `json:"nodeCount"`
	EdgeCount int        `json:"edgeCount"`
	Affected  []Location `json:"affected"`

	// Definitions lists the definitions of Symbol when the query spans
	// them, and is nil otherwise.
	Definitions []Location `json:"definitions,omitempty"`
}

// AffectedResult has no golden oracle (D-07a) — this shape is this
// plan's own design: the changed files that were queried, plus the
// impacted test locations derived at query time (D-07).
type AffectedResult struct {
	Files         []string   `json:"files"`
	AffectedTests []Location `json:"affectedTests"`
	// Notes says why the list can miss a test: the index skipped a test
	// file or one of Files, or a language has a limit (testLimit). Affected
	// says which files give a note.
	Notes []string `json:"notes,omitempty"`
}

// NoTestsText is the text of a result that lists no test. It says that
// no test is affected only when Notes is empty. It does not know that a
// depth, a filter or a path that is not in the index removed a test.
func (r AffectedResult) NoTestsText() string {
	if len(r.Notes) == 0 {
		return "no test files affected"
	}
	return "no test files found"
}

// Callees returns symbol's forward call targets via a direct
// IterateEdges(srcID) range scan (D-04 — no reverse-adjacency scan
// needed for the forward direction), capped at limit (0/negative means
// unlimited, validated by validateLimit before any scan runs, V5).
func (e *Engine) Callees(symbol string, limit int) (CalleesResult, error) {
	return e.CalleesSelected(Selector{Symbol: symbol}, "", limit)
}

// CalleesSelected is Callees over a Selector. Over an overload set it
// lists the callees of every overload, each with the signature of the
// overload that makes the call. A callee that is itself a set is marked
// ambiguous.
func (e *Engine) CalleesSelected(sel Selector, file string, limit int) (CalleesResult, error) {
	if err := validateLimit(limit); err != nil {
		return CalleesResult{}, err
	}

	tg, err := e.symbolTargets(sel, file)
	if err != nil {
		return CalleesResult{}, err
	}

	seen := make(map[string]bool)
	locs := []Location{}
	for _, t := range tg.nodes {
		if t.ambiguous {
			continue
		}
		it, err := e.reader.IterateEdges(t.node.Id)
		if err != nil {
			return CalleesResult{}, err
		}
		for it.Next() {
			edge := it.Edge()
			if edge.Kind != goextract.RefKindCalls || seen[t.node.Id+"|"+edge.Target] {
				continue
			}
			callee, err := e.reader.GetNode(edge.Target)
			if err != nil {
				// WR-04: a dangling edge (target node pruned/missing) degrades
				// gracefully — skip it rather than aborting the whole call.
				if errors.Is(err, graphstore.ErrNotFound) {
					continue
				}
				it.Close()
				return CalleesResult{}, err
			}
			seen[t.node.Id+"|"+edge.Target] = true
			locs = append(locs, calleeLocation(callee, t, tg))
		}
		err = it.Err()
		it.Close()
		if err != nil {
			return CalleesResult{}, err
		}
	}

	return CalleesResult{Symbol: sel.Symbol, Callees: sortAndCap(locs, limit), Definitions: tg.definitions}, nil
}

// Callers returns symbol's reverse callers via the D-04 in-memory
// reverse-adjacency map (built fresh, BuildReverseAdjacency), capped at
// limit identically to Callees. A caller has a stored call of symbol: a
// call through a value of an interface type is no caller of a method that
// implements the interface.
func (e *Engine) Callers(symbol string, limit int) (CallersResult, error) {
	return e.CallersSelected(Selector{Symbol: symbol}, "", limit)
}

// CallersSelected is Callers over a Selector. Over an overload set it
// lists the callers of every overload, each with the signature of the
// overload it calls, and the set's ambiguous callers marked ambiguous.
// With a signature it lists the callers of that overload and the set's
// ambiguous callers, and never a caller that resolved to another
// overload.
func (e *Engine) CallersSelected(sel Selector, file string, limit int) (CallersResult, error) {
	if err := validateLimit(limit); err != nil {
		return CallersResult{}, err
	}

	tg, err := e.symbolTargets(sel, file)
	if err != nil {
		return CallersResult{}, err
	}

	rev, err := BuildReverseAdjacency(e.reader)
	if err != nil {
		return CallersResult{}, err
	}

	seen := make(map[string]bool)
	locs := []Location{}
	for _, t := range tg.nodes {
		for _, edge := range rev[t.node.Id] {
			// Over one target a caller is listed once. Over overloads
			// a caller is listed once per overload it calls.
			// An ambiguous row carries no definition and no signature,
			// so one caller with ambiguous calls into two sets of the
			// name is listed once.
			key := edge.Source
			if (tg.overloaded || tg.spans) && !t.ambiguous {
				key = edge.Source + "|" + t.node.Id
			} else if t.ambiguous {
				key = edge.Source + "|ambiguous"
			}
			if seen[key] {
				continue
			}
			src, err := e.reader.GetNode(edge.Source)
			if err != nil {
				// WR-04: skip a dangling edge rather than aborting.
				if errors.Is(err, graphstore.ErrNotFound) {
					continue
				}
				return CallersResult{}, err
			}
			seen[key] = true
			locs = append(locs, overloadLocation(src, t, tg))
		}
	}

	return CallersResult{Symbol: sel.Symbol, Callers: sortAndCap(locs, limit), Definitions: tg.definitions}, nil
}

// Impact returns the depth-bounded reverse blast radius of symbol: a
// BFS over the D-04 reverse-adjacency map, bounded by clampDepth(depth)
// (T-03-04-DoS, RESEARCH Pitfall 4). NodeCount is the count of distinct
// visited nodes including symbol itself; EdgeCount is the count of
// reverse edges inspected while expanding each depth's frontier — this
// counting rule is cross-checked against
// testdata/golden/corpus/weft-go/impact.json's arithmetic in
// traverse_test.go's TestImpact doc comment. The walk follows only
// stored calls, as Callers does.
func (e *Engine) Impact(symbol string, depth int) (ImpactResult, error) {
	return e.ImpactSelected(Selector{Symbol: symbol}, "", depth)
}

// ImpactSelected is Impact over a Selector. Over an overload set the
// walk starts from every overload and from the set, so the ambiguous
// callers count as affected.
func (e *Engine) ImpactSelected(sel Selector, file string, depth int) (ImpactResult, error) {
	if err := validateDepth(depth); err != nil {
		return ImpactResult{}, err
	}
	depth = clampDepth(depth)

	tg, err := e.symbolTargets(sel, file)
	if err != nil {
		return ImpactResult{}, err
	}

	rev, err := BuildReverseAdjacency(e.reader)
	if err != nil {
		return ImpactResult{}, err
	}

	visited := make(map[string]bool)
	affected := []Location{}
	var frontier []*schema.Node
	for _, t := range tg.nodes {
		visited[t.node.Id] = true
		affected = append(affected, overloadLocation(t.node, t, tg))
		frontier = append(frontier, t.node)
	}
	edgeCount := 0

	for d := 0; d < depth && len(frontier) > 0; d++ {
		var next []*schema.Node
		for _, n := range frontier {
			for _, edge := range rev[n.Id] {
				edgeCount++
				if visited[edge.Source] {
					continue
				}
				visited[edge.Source] = true
				srcNode, err := e.reader.GetNode(edge.Source)
				if err != nil {
					// WR-04: a dangling reverse-edge source is skipped —
					// it cannot be expanded further, but must not abort
					// the whole BFS.
					if errors.Is(err, graphstore.ErrNotFound) {
						continue
					}
					return ImpactResult{}, err
				}
				affected = append(affected, nodeLocation(srcNode))
				next = append(next, srcNode)
			}
		}
		frontier = next
	}

	// WR-05: sort for deterministic output — NodeCount/EdgeCount are
	// unaffected (computed from len(affected)/the edgeCount counter
	// above, not from order).
	sortLocations(affected)

	return ImpactResult{
		Symbol:      sel.Symbol,
		Depth:       depth,
		NodeCount:   len(affected),
		EdgeCount:   edgeCount,
		Affected:    affected,
		Definitions: tg.definitions,
	}, nil
}

// isTestSymbol is D-07's test-file heuristic: a node counts as a test
// symbol if its file is a test file of its language (isTestPath).
//
// WR-07 (08-REVIEW.md): the name of the symbol must not count. A
// production helper named e.g. TestConnectionPool or
// BenchmarkSuiteResults is no test, and a Go TestXxx function outside a
// _test.go file cannot be run by `go test`.
func isTestSymbol(n *schema.Node) bool {
	return isTestPath(n.FilePath)
}

// Affected derives impacted test files/symbols for a set of changed
// files via a depth-bounded BFS over the D-04 reverse-adjacency map,
// bounded by clampAffectedDepth(depth) (SURF-04/D-05, CONTEXT D-05,
// RESEARCH Pitfall 2) — NOT the single-hop lookup this used to be.
// Mirrors Impact's frontier/next-frontier loop shape (traverse.go
// above), but with the documented test-files-as-leaves pruning rule instead
// of Impact's "expand everything": a dependent that passes isTestSymbol
// is recorded as an affected test, and a Go test is also a leaf — it is
// never queued for further expansion, so its own dependents can never
// surface at any depth. In another language the walk goes on behind it
// (testConvention.leaf). A non-test dependent
// is queued for the next hop and is never itself recorded as an affected
// test. There is no golden oracle for
// this command (D-07a); behavior is proved structurally in
// traverse_test.go against seeded call chains.
//
// The walk follows only stored calls, as Callers does. A test that
// reaches a changed file only through an interface value is not listed.
//
// Notes starts with the note about the files that the index skipped among
// files, and the note about the test files that it skipped, if there are any.
// The second does not depend on files, because the index does not know what a
// skipped file calls.
//
// Notes also holds the testLimit of each given file, and of each file that the
// walk reaches and that is no test file by its name. A given file can be a
// helper with the name of a test, so its name does not matter.
func (e *Engine) Affected(files []string, depth int) (AffectedResult, error) {
	if err := validateDepth(depth); err != nil {
		return AffectedResult{}, err
	}
	depth = clampAffectedDepth(depth)

	// WR-02: normalize a nil files argument to an empty slice so
	// AffectedResult.Files never marshals as JSON null — mirrors the
	// existing `tests := []Location{}` convention this function (and
	// Callees/Callers) already applies to their own array fields. The
	// current CLI caller (collectAffectedFiles) always builds a non-nil
	// slice, masking this for today's only caller, but any other caller
	// of the exported Engine.Affected (a future MCP tool) that passes nil
	// must not observe a null array.
	if files == nil {
		files = []string{}
	}

	rev, err := BuildReverseAdjacency(e.reader)
	if err != nil {
		return AffectedResult{}, err
	}

	fileSet := make(map[string]bool, len(files))
	for _, f := range files {
		fileSet[f] = true
	}

	it, err := e.reader.IterateNodes()
	if err != nil {
		return AffectedResult{}, err
	}
	defer it.Close()

	visited := make(map[string]bool)
	var frontier []*schema.Node
	for it.Next() {
		n := it.Node()
		if fileSet[n.FilePath] {
			frontier = append(frontier, n)
			visited[n.Id] = true
		}
	}
	if err := it.Err(); err != nil {
		return AffectedResult{}, err
	}
	// An overload set whose members span files has no file of its own.
	// Its ambiguous callers depend on every member, so a changed member
	// puts the set on the frontier too.
	sets, err := e.setsOfMembers(visited)
	if err != nil {
		return AffectedResult{}, err
	}
	for _, set := range sets {
		if !visited[set.Id] {
			frontier = append(frontier, set)
			visited[set.Id] = true
		}
	}

	tests := []Location{}
	limits := make(map[string]bool)
	for _, f := range files {
		limits[testLimit(f)] = true
	}
	for d := 0; d < depth && len(frontier) > 0; d++ {
		var next []*schema.Node
		for _, n := range frontier {
			for _, edge := range rev[n.Id] {
				if visited[edge.Source] {
					continue
				}
				dep, err := e.reader.GetNode(edge.Source)
				if err != nil {
					// WR-04: skip a dangling edge rather than aborting —
					// same convention as Callees/Callers/Impact above.
					if errors.Is(err, graphstore.ErrNotFound) {
						continue
					}
					return AffectedResult{}, err
				}
				visited[edge.Source] = true
				if isTestSymbol(dep) {
					test := nodeLocation(dep)
					if test.Build, err = e.buildConstraint(dep.FilePath); err != nil {
						return AffectedResult{}, err
					}
					tests = append(tests, test)
					if endsWalk(dep.FilePath) {
						continue
					}
				} else {
					limits[testLimit(dep.FilePath)] = true
				}
				next = append(next, dep)
			}
		}
		frontier = next
	}

	// WR-05: sort for deterministic output, mirroring Impact/Callers above.
	sortLocations(tests)

	notes := limitNotes(limits)
	skipped, err := e.SkippedSources()
	if err != nil {
		return AffectedResult{}, err
	}
	notes = slices.Concat(skipped.affectedNotes(fileSet), notes)

	return AffectedResult{Files: files, AffectedTests: tests, Notes: notes}, nil
}

// MarshalCalleesJSON, MarshalCallersJSON, MarshalImpactJSON, and
// MarshalAffectedJSON colocate --json shaping with the traversal
// methods that produce these results (matching search.go's
// MarshalQueryJSON convention, 03-03) — each result struct is already
// tagged to its golden shape, so marshaling is a thin passthrough.
func MarshalCalleesJSON(r CalleesResult) ([]byte, error) { return json.Marshal(r) }
func MarshalCallersJSON(r CallersResult) ([]byte, error) { return json.Marshal(r) }
func MarshalImpactJSON(r ImpactResult) ([]byte, error)   { return json.Marshal(r) }
func MarshalAffectedJSON(r AffectedResult) ([]byte, error) {
	return json.Marshal(r)
}
