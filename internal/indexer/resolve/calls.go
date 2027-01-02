package resolve

import (
	"sort"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/indexer/symbols"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

// CallOutput is what Calls resolves in one file. It keeps the calls
// without a deferred type apart from the calls with one, because Link
// orders the two lists apart (design D6).
type CallOutput struct {
	relPath string
	// edges and pending are the calls that need the target of no other
	// call, those that resolved and those that did not, in reference
	// order. edges also holds the read of each field and variable of a
	// receiver, before the edge of its call.
	edges   []*schema.Edge
	pending []pendingRef
	// deferredEdges and deferredPending are the calls that need the
	// target of another call, in end-position order. deferredEdges holds
	// the reads of a receiver the same way.
	deferredEdges   []*schema.Edge
	deferredPending []pendingRef
	resolved        int
	// unresolved counts the references through the class hierarchy that
	// did not resolve. waiting holds the names they wait on, and the
	// names that stopped the read of a receiver path.
	unresolved int
	waiting    []*schema.UnresolvedName
}

// pendingRef is a call that did not resolve, kept for the conformance
// retry of Link, with the names its file waits on when the retry fails
// too.
type pendingRef struct {
	ref   goextract.UnresolvedRef
	waits []*schema.UnresolvedName
}

// Calls resolves the calls of r against view and h, against candidate
// sets (design D3). The calls with a deferred type go last, once the
// calls they depend on are resolved (D17): a call that ends earlier never
// waits on one that ends later, because the inner link of a chain, or the
// call that initializes a local, ends before the call that reads its
// type. An undecidable call reaches its overload set (D14). Calls depends
// only on r, view and h, and it starts no goroutine.
func Calls(view symbols.View, h symbols.Hierarchy, r goextract.FileResult) CallOutput {
	view = view.In(r.RelPath)
	rs := newResolver(view, h)
	// Types records the waits of the glob names.
	r, _ = bindGlobs(view, r)
	out := CallOutput{relPath: r.RelPath}
	var deferred []goextract.UnresolvedRef
	resolveOne := func(ref goextract.UnresolvedRef, allowDeferred bool, edges *[]*schema.Edge, pending *[]pendingRef) {
		o := rs.resolveCall(r, ref, allowDeferred)
		if o.deferred {
			deferred = append(deferred, ref)
			return
		}
		// The call reads each field and variable of its receiver,
		// whatever its method resolves to.
		for _, id := range o.reads {
			*edges = append(*edges, &schema.Edge{
				Source: ref.FromID, Target: id, Kind: goextract.RefKindReferences,
				Line: ref.Line, Col: ref.Col, Provenance: "ast",
				Metadata: map[string]string{goextract.MetaAccess: goextract.AccessRead},
			})
			out.resolved++
		}
		if o.pathWait != nil {
			out.waiting = append(out.waiting, o.pathWait)
		}
		if o.filled {
			// The edge records the type that the receiver has, and no
			// deferred form.
			ref.ReceiverType = o.receiverType
		}
		switch {
		case o.target != "":
			*edges = append(*edges, callEdge(ref, o.target, false))
			rs.recordTarget(r.RelPath, ref, o.target)
			out.resolved++
		case o.set != nil:
			*edges = append(*edges, callEdge(ref, o.set.Node().Id, true))
			rs.recordTarget(r.RelPath, ref, o.set.Node().Id)
			out.resolved++
		default:
			// Not counted as unresolved yet (Pitfall 3): the call may still
			// resolve through the conformance retry.
			p := pendingRef{ref: ref}
			if o.waitName != "" {
				p.waits = append(p.waits, &schema.UnresolvedName{ModuleKey: o.waitModule, Name: o.waitName})
				if o.waitTypeModule != "" {
					p.waits = append(p.waits, &schema.UnresolvedName{ModuleKey: o.waitTypeModule, Name: o.waitName})
				}
			}
			*pending = append(*pending, p)
		}
	}
	for _, ref := range r.Unresolved {
		switch {
		case ref.Kind == goextract.RefKindCalls:
			resolveOne(ref, false, &out.edges, &out.pending)
		case rs.inheritedRef(r, ref):
			targetID, ok := rs.resolveDataRef(r, ref)
			if !ok {
				out.unresolved++
				if u := unresolvedName(r, ref.PkgAlias, ref.Name); u != nil {
					out.waiting = append(out.waiting, u)
				}
				continue
			}
			out.edges = append(out.edges, &schema.Edge{
				Source: ref.FromID, Target: targetID, Kind: goextract.RefKindReferences,
				Line: ref.Line, Col: ref.Col, Provenance: "ast", Metadata: rs.dataRefMetadata(r, ref, targetID),
			})
			out.resolved++
		}
	}
	sort.SliceStable(deferred, func(i, j int) bool {
		a, b := deferred[i], deferred[j]
		if a.EndLine != b.EndLine {
			return a.EndLine < b.EndLine
		}
		return a.EndCol < b.EndCol
	})
	for _, ref := range deferred {
		resolveOne(ref, true, &out.deferredEdges, &out.deferredPending)
	}
	return out
}
