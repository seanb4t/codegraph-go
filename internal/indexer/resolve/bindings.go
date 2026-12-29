package resolve

import (
	"maps"
	"slices"
	"strings"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/indexer/symbols"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

const (
	// ContextGoProduction leaves out the writes of _test.go files, and
	// ContextGoTest counts every write.
	ContextGoProduction = "go-production"
	ContextGoTest       = "go-test"

	// maxBindingChain is the most data symbols one binding path goes
	// through.
	maxBindingChain = 8
)

// IsBindingEdge reports whether e carries a binding fact: the initial
// value of a data symbol, or a write.
func IsBindingEdge(e *schema.Edge) bool {
	if e.Kind != goextract.RefKindReferences {
		return false
	}
	if goextract.IsInitBinding(e) {
		return true
	}
	return goextract.IsWriteAccess(e.Metadata[goextract.MetaAccess])
}

// GlobalEdges returns the edges of a result that the passes over the
// whole graph read: the structural edges and the binding edges.
func GlobalEdges(edges []*schema.Edge) []*schema.Edge {
	var out []*schema.Edge
	for _, e := range edges {
		if IsStructural(e) || IsBindingEdge(e) {
			out = append(out, e)
		}
	}
	return out
}

// isGoTestFile reports whether n is in a Go test file.
func isGoTestFile(n *schema.Node) bool {
	return n != nil && n.Language == "go" && goextract.IsGoTestFile(n.FilePath)
}

// bindingWrite is one value assigned to a data symbol in file. test is true
// for a write in a Go _test.go file.
type bindingWrite struct {
	value, file string
	test        bool
}

// bindings holds the values written to each data symbol, from the binding
// edges of every file.
type bindings struct {
	view   symbols.View
	h      symbols.Hierarchy
	writes map[string][]bindingWrite
	// damaged holds the files with syntax errors by module key.
	damaged map[string][]string
}

func newBindings(view symbols.View, h symbols.Hierarchy, lists ...[]*schema.Edge) bindings {
	b := bindings{view: view, h: h, writes: make(map[string][]bindingWrite), damaged: view.SyntaxErrorFiles()}
	for _, list := range lists {
		for _, e := range list {
			if !IsBindingEdge(e) {
				continue
			}
			src := view.Node(e.Source)
			file, test := src.GetFilePath(), isGoTestFile(src)
			if goextract.IsInitBinding(e) {
				b.writes[e.Source] = append(b.writes[e.Source], bindingWrite{e.Target, file, test})
				continue
			}
			// Every write records its values, or BindsUnknown, so a
			// read_write edge that merged a read with a write keeps the
			// write's values.
			binds := e.Metadata[goextract.MetaBinds]
			if binds == "" {
				binds = goextract.BindsUnknown
			}
			for _, v := range strings.Split(binds, ",") {
				b.writes[e.Target] = append(b.writes[e.Target], bindingWrite{v, file, test})
			}
		}
	}
	return b
}

// isDamaged reports whether view sees a file with a syntax error in the
// module of file. Such a file can hold writes that the parser did not see.
func (b bindings) isDamaged(view symbols.View, file string) bool {
	return file != "" && slices.ContainsFunc(b.damaged[view.ModuleOf(file)], view.Sees)
}

// target returns the function that the data symbol id holds for a call in
// the file from in the context, and the binding path to it. A write in a
// file that from does not see does not count, whatever its value is, and a
// value that from does not see is no target. A symbol holds a function when
// every write the context counts assigns the same value, and that value
// is a function or a data symbol that holds one. A write of an unknown
// value, two values, no value, a cycle, a path longer than
// maxBindingChain, a data symbol in a package with a syntax error that from
// sees, a write from such a package, or an open field establish no target.
func (b bindings) target(from, id string, test bool) (string, []string, bool) {
	view := b.view.In(from)
	var via []string
	for len(via) < maxBindingChain {
		if slices.Contains(via, id) {
			return "", nil, false
		}
		if n := b.view.Node(id); n == nil || b.isDamaged(view, n.FilePath) || b.open(n) {
			return "", nil, false
		}
		via = append(via, id)
		value := ""
		for _, w := range b.writes[id] {
			switch {
			case w.test && !test, !view.Sees(w.file):
				continue
			case w.value == goextract.BindsUnknown, b.isDamaged(view, w.file):
				return "", nil, false
			case value == "":
				value = w.value
			case value != w.value:
				return "", nil, false
			}
		}
		switch k := b.view.Kind(value); {
		case value == "", !view.SeesNode(value):
			return "", nil, false
		case k == goextract.KindFunction || k == goextract.KindMethod:
			return value, via, true
		case goextract.IsDataKind(k):
			id = value
		default:
			return "", nil, false
		}
	}
	return "", nil, false
}

// open reports whether n is a field that a subclass can write. The
// writes through a subclass resolve only after the bindings are read, so
// the field's writes are not all known.
func (b bindings) open(n *schema.Node) bool {
	if n.Kind != goextract.KindField || !InheritsMembers(n.Language) {
		return false
	}
	owner, ok := b.h.OwnerOf(n.Id)
	return ok && b.h.HasSubtypes(owner)
}

// throughBindings replaces each calls edge of list into a data symbol
// with a read of that symbol, plus a call of each function the symbol
// holds in the call site's contexts. A Go call site outside a _test.go
// file runs in both contexts, and one inside runs under go-test only. A
// call site in another language counts every write and names no context.
// A function that code writes to, as `let f = () => 1` then `f = g`,
// holds its own value and every written one. A call into it stays a call
// only when every write assigns the function itself, and is a read of it
// otherwise. It returns the edges and the number of calls it added.
func (b bindings) throughBindings(list []*schema.Edge) ([]*schema.Edge, int) {
	var out []*schema.Edge
	added := 0
	for _, e := range list {
		if e.Kind != goextract.RefKindCalls {
			out = append(out, e)
			continue
		}
		data := goextract.IsDataKind(b.view.Kind(e.Target))
		if !data && b.holdsOnlyItself(e.Target) {
			out = append(out, e)
			continue
		}
		out = append(out, &schema.Edge{
			Source: e.Source, Target: e.Target, Kind: goextract.RefKindReferences,
			Line: e.Line, Col: e.Col, Provenance: "ast",
			Metadata: map[string]string{goextract.MetaAccess: goextract.AccessRead},
		})
		if !data {
			continue
		}
		for _, d := range b.derive(e) {
			out = append(out, d)
			added++
		}
	}
	return out, added
}

// holdsOnlyItself reports whether every write to the callable id assigns
// id itself. A callable with no write holds only itself.
func (b bindings) holdsOnlyItself(id string) bool {
	for _, w := range b.writes[id] {
		if w.value != id || b.isDamaged(b.view, w.file) {
			return false
		}
	}
	return true
}

// derive returns the calls that the call e into a data symbol makes, one
// per function target, in target order.
func (b bindings) derive(e *schema.Edge) []*schema.Edge {
	type evidence struct{ via, contexts []string }
	found := make(map[string]*evidence)
	src := b.view.Node(e.Source)
	add := func(test bool, context string) {
		fn, via, ok := b.target(src.GetFilePath(), e.Target, test)
		if !ok {
			return
		}
		ev := found[fn]
		if ev == nil {
			ev = &evidence{}
			found[fn] = ev
		}
		path := strings.Join(via, ">")
		if context != "" {
			path += "@" + context
			ev.contexts = append(ev.contexts, context)
		}
		ev.via = append(ev.via, path)
	}
	switch {
	case src == nil || src.Language != "go":
		add(true, "")
	case isGoTestFile(src):
		add(true, ContextGoTest)
	default:
		add(false, ContextGoProduction)
		add(true, ContextGoTest)
	}
	var out []*schema.Edge
	for _, fn := range slices.Sorted(maps.Keys(found)) {
		ev := found[fn]
		md := map[string]string{goextract.MetaVia: joinSet(ev.via)}
		if len(ev.contexts) > 0 {
			md[goextract.MetaContext] = joinSet(ev.contexts)
		}
		out = append(out, &schema.Edge{
			Source: e.Source, Target: fn, Kind: goextract.RefKindCalls,
			Line: e.Line, Col: e.Col, Provenance: "ast", Metadata: md,
		})
	}
	return out
}

// joinSet returns the sorted, deduplicated items, comma-separated.
func joinSet(items []string) string {
	items = slices.Clone(items)
	slices.Sort(items)
	return strings.Join(slices.Compact(items), ",")
}

// unionSet merges two comma-separated sets.
func unionSet(a, b string) string {
	switch {
	case a == "":
		return b
	case b == "":
		return a
	}
	return joinSet(append(strings.Split(a, ","), strings.Split(b, ",")...))
}
