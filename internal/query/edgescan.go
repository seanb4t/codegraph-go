package query

import (
	"maps"
	"slices"
	"strconv"
	"sync"

	"github.com/seanb4t/codegraph-go/internal/graphstore"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

// sharedEdgeReader is a graphstore.Reader that scans the whole edge
// namespace at most once, on the first IterateEdges(""), and replays the
// edges in store order to each later one. All other reads go to the
// wrapped Reader.
//
// It holds the decoded edges, so it must live no longer than one call.
// Every replay gives the same pointers, so no caller may change an edge.
type sharedEdgeReader struct {
	graphstore.Reader
	edges func() ([]*schema.Edge, error)
}

// shareEdgeScan wraps r for the length of one call.
func shareEdgeScan(r graphstore.Reader) *sharedEdgeReader {
	return &sharedEdgeReader{
		Reader: r,
		edges:  sync.OnceValues(func() ([]*schema.Edge, error) { return readAllEdges(r) }),
	}
}

// IterateEdges replays the shared scan for the empty prefix, which means
// every edge. A failure of that scan is the error of this method, not of
// the iterator.
func (r *sharedEdgeReader) IterateEdges(srcPrefix string) (graphstore.EdgeIterator, error) {
	if srcPrefix != "" {
		return r.Reader.IterateEdges(srcPrefix)
	}
	edges, err := r.edges()
	if err != nil {
		return nil, err
	}
	return &edgeReplay{rest: edges}, nil
}

func readAllEdges(r graphstore.Reader) ([]*schema.Edge, error) {
	it, err := r.IterateEdges("")
	if err != nil {
		return nil, err
	}
	defer it.Close()

	in := edgeInterner{strings: make(map[string]string), metadata: make(map[string]map[string]string)}
	var edges []*schema.Edge
	for it.Next() {
		e := it.Edge()
		in.intern(e)
		edges = append(edges, e)
	}
	return edges, it.Err()
}

// edgeInterner makes equal parts of decoded edges share their memory. An
// edge repeats the ids of its two nodes, and most metadata maps are equal
// to many others, so this halves what a held scan of a large graph costs.
type edgeInterner struct {
	strings  map[string]string
	metadata map[string]map[string]string
}

func (in *edgeInterner) intern(e *schema.Edge) {
	e.Source = in.internString(e.Source)
	e.Target = in.internString(e.Target)
	e.Kind = in.internString(e.Kind)
	if len(e.Metadata) == 0 {
		return
	}
	var key []byte
	for _, k := range slices.Sorted(maps.Keys(e.Metadata)) {
		key = strconv.AppendQuote(key, k)
		key = strconv.AppendQuote(key, e.Metadata[k])
	}
	if m, ok := in.metadata[string(key)]; ok {
		e.Metadata = m
		return
	}
	in.metadata[string(key)] = e.Metadata
}

func (in *edgeInterner) internString(s string) string {
	if v, ok := in.strings[s]; ok {
		return v
	}
	in.strings[s] = s
	return s
}

// edgeReplay walks edges that are already decoded.
type edgeReplay struct {
	rest []*schema.Edge
	cur  *schema.Edge
}

func (it *edgeReplay) Next() bool {
	if len(it.rest) == 0 {
		return false
	}
	it.cur, it.rest = it.rest[0], it.rest[1:]
	return true
}

func (it *edgeReplay) Edge() *schema.Edge { return it.cur }
func (it *edgeReplay) Err() error         { return nil }
func (it *edgeReplay) Close() error       { return nil }
