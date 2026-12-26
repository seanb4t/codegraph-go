package indexer

import (
	"testing"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

// TestGoElementAndNestedFieldCallsResolve checks the receiver types that
// come from an element of a slice, an array, a map or a channel, and from
// a field that is reached through another field, also when the struct of
// that field has no name.
func TestGoElementAndNestedFieldCallsResolve(t *testing.T) {
	const file = "a.go"
	g := indexTree(t, map[string]string{
		"go.mod": "module x\n\ngo 1.24\n",
		file: `package x

import "sync"

type Set struct{}

func (s *Set) Inc(n int) {}

type Key struct{}

func (k Key) Inc(count int) {}

type Inner struct{ set *Set }

type DB struct {
	inner Inner
	sets  []*Set
	mu    struct {
		sync.Mutex
		versions *Set
		deep     *struct{ set *Set }
	}
	left, right struct{ set *Set }
}

func viaIndex(m []*Set) { m[0].Inc(1) }

func viaArrayIndex(m [4]Set) { m[0].Inc(1) }

func viaMapIndex(m map[Key]*Set) { m[Key{}].Inc(1) }

func viaNestedSlice(m [][]*Set) { m[0][0].Inc(1) }

func viaRange(m []*Set) {
	for _, s := range m {
		s.Inc(1)
	}
}

func viaMapRangeValue(m map[Key]*Set) {
	for _, s := range m {
		s.Inc(1)
	}
}

func viaMapRangeKey(m map[Key]*Set) {
	for k := range m {
		k.Inc(1)
	}
}

func viaChanRange(c <-chan *Set) {
	for s := range c {
		s.Inc(1)
	}
}

func viaVariadic(sets ...*Set) { sets[0].Inc(1) }

func viaSubslice(m []*Set) {
	for _, s := range m[1:] {
		s.Inc(1)
	}
}

func viaIndexLocal(m []*Set) {
	s := m[0]
	s.Inc(1)
}

func viaNestedField(d *DB) { d.inner.set.Inc(1) }

func viaAnonStruct(d *DB) { d.mu.versions.Inc(1) }

func viaAnonPointerStruct(d *DB) { d.mu.deep.set.Inc(1) }

func viaLeftNamelessStruct(d *DB) { d.left.set.Inc(1) }

func viaRightNamelessStruct(d *DB) { d.right.set.Inc(1) }

func viaFieldIndex(d *DB) { d.sets[0].Inc(1) }

func viaFieldRange(d *DB) {
	for _, s := range d.sets {
		s.Inc(1)
	}
}

func sliceIndexIsNotAKey(m []Key, sets []*Set) {
	for i := range m {
		sets[i].Inc(1)
	}
}
`,
	})

	setInc := g.node(t, file, goextract.KindMethod, "Inc", "(n int)")
	for _, caller := range []string{
		"viaIndex", "viaArrayIndex", "viaMapIndex", "viaNestedSlice",
		"viaRange", "viaMapRangeValue", "viaChanRange", "viaIndexLocal",
		"viaNestedField", "viaAnonStruct", "viaAnonPointerStruct",
		"viaFieldIndex", "viaFieldRange", "viaVariadic", "viaSubslice",
		"viaLeftNamelessStruct", "viaRightNamelessStruct",
		// The one variable of a range over a slice is the index, so the
		// call there is through the element of the other slice.
		"sliceIndexIsNotAKey",
	} {
		g.requireOnlyCallNamed(t, g.node(t, file, goextract.KindFunction, caller, ""), setInc)
	}

	// The one variable of a range over a map is the key.
	keyInc := g.node(t, file, goextract.KindMethod, "Inc", "(count int)")
	g.requireOnlyCallNamed(t, g.node(t, file, goextract.KindFunction, "viaMapRangeKey", ""), keyInc)
}

// TestGoWriteThroughNamelessStructStaysInIt checks that a write to a field
// of a struct with no name does not count as a write to a field of the
// same name in another struct of the package. Such a write has an unknown
// value, and it would withhold the call through that other field.
func TestGoWriteThroughNamelessStructStaysInIt(t *testing.T) {
	const file = "a.go"
	g := indexTree(t, map[string]string{
		"go.mod": "module x\n\ngo 1.24\n",
		file: `package x

type Version struct{ Deleted func() }

func (v *Version) Unref() { v.Deleted() }

type Edit struct {
	Blob struct{ Deleted map[int]int }
}

func (e *Edit) reset() { e.Blob.Deleted = nil }

func target() {}

func wire(v *Version) { v.Deleted = target }
`,
	})

	var field *schema.Node
	for _, n := range g.nodes {
		if n.Kind == goextract.KindField && n.QualifiedName == "Version.Deleted" {
			field = n
		}
	}
	if field == nil {
		t.Fatalf("%s: no field node Version.Deleted", file)
	}
	refs := func(src *schema.Node) bool {
		for _, e := range g.edges {
			if e.Source == src.Id && e.Target == field.Id && e.Kind == goextract.RefKindReferences {
				return true
			}
		}
		return false
	}
	if !refs(g.node(t, file, goextract.KindFunction, "wire", "")) {
		t.Errorf("wire has no references edge to the field Version.Deleted")
	}
	if refs(g.node(t, file, goextract.KindMethod, "reset", "")) {
		t.Errorf("reset has a references edge to the field Version.Deleted")
	}
	g.requireOnlyCall(t, g.node(t, file, goextract.KindMethod, "Unref", ""), g.node(t, file, goextract.KindFunction, "target", ""))
}

// TestGoRangeVariableStartsAfterItsClause checks that a range variable
// does not hide a variable of the same name inside its own range
// expression.
func TestGoRangeVariableStartsAfterItsClause(t *testing.T) {
	const file = "a.go"
	g := indexTree(t, map[string]string{
		"go.mod": "module x\n\ngo 1.24\n",
		file: `package x

type Inner struct{}

func (i *Inner) Offset(n int) int { return n }

type Outer struct{ Items []*Inner }

func (o *Outer) Offset(count int) int { return count }

func inRangeExpression(x *Outer) {
	for _, x := range x.Items[x.Offset(0):] {
		_ = x
	}
}

func inBody(x *Outer) {
	for _, x := range x.Items {
		x.Offset(0)
	}
}
`,
	})

	outerOffset := g.node(t, file, goextract.KindMethod, "Offset", "(count int) int")
	innerOffset := g.node(t, file, goextract.KindMethod, "Offset", "(n int) int")
	g.requireOnlyCall(t, g.node(t, file, goextract.KindFunction, "inRangeExpression", ""), outerOffset)
	g.requireOnlyCall(t, g.node(t, file, goextract.KindFunction, "inBody", ""), innerOffset)
}

// TestGoQualifiedReceiverTypeStaysInItsPackage checks that a receiver
// whose type is written with a package qualifier resolves in that package
// only, also when the calling package declares a type of the same name.
func TestGoQualifiedReceiverTypeStaysInItsPackage(t *testing.T) {
	const file, remote = "a.go", "remote/remote.go"
	g := indexTree(t, map[string]string{
		"go.mod": "module x\n\ngo 1.24\n",
		remote: `package remote

type Item struct{}

func (i *Item) Inc(n int) {}
`,
		file: `package x

import (
	"example.com/absent"

	"x/remote"
)

type Item struct{}

func (i *Item) Inc(count int) {}

func viaLocal(items []*Item) { items[0].Inc(1) }

func viaParam(it *remote.Item) { it.Inc(1) }

func viaIndex(items []remote.Item) { items[0].Inc(1) }

func viaRange(items []*remote.Item) {
	for _, it := range items {
		it.Inc(1)
	}
}

func viaAbsentParam(it *absent.Item) { it.Inc(1) }

func viaAbsentIndex(items []absent.Item) { items[0].Inc(1) }
`,
	})

	localInc := g.node(t, file, goextract.KindMethod, "Inc", "")
	remoteInc := g.node(t, remote, goextract.KindMethod, "Inc", "")
	g.requireOnlyCall(t, g.node(t, file, goextract.KindFunction, "viaLocal", ""), localInc)
	for _, caller := range []string{"viaParam", "viaIndex", "viaRange"} {
		g.requireOnlyCall(t, g.node(t, file, goextract.KindFunction, caller, ""), remoteInc)
	}
	for _, caller := range []string{"viaAbsentParam", "viaAbsentIndex"} {
		for id := range g.callTargets(g.node(t, file, goextract.KindFunction, caller, "")) {
			t.Errorf("%s calls %s, and its receiver type is not in the index", caller, g.describe(id))
		}
	}
}
