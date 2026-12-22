package indexer

import (
	"testing"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
)

// TestGoGenericReceiverCallsResolve checks that a method of a generic type
// belongs to that type, and that a call on a value of the type, with or
// without type arguments, targets the method.
func TestGoGenericReceiverCallsResolve(t *testing.T) {
	const file = "a.go"
	g := indexTree(t, map[string]string{
		"go.mod": "module x\n\ngo 1.24\n",
		file: `package x

type Gen[T any] struct{ v T }

func (g *Gen[T]) Put(v T) {}

func (g *Gen[T]) viaSelf(v T) { g.Put(v) }

func viaGenericParam(g *Gen[int]) { g.Put(1) }

func viaGenericLocal() {
	g := &Gen[int]{}
	g.Put(1)
}

type Pair[K comparable, V any] struct{}

func (p Pair[K, V]) Swap() {}

func viaTwoParams(p Pair[string, int]) { p.Swap() }

type Set struct{}

func (s *Set) Inc() {}

type Box[T any] struct{ inner *Set }

func (b *Box[T]) viaField() { b.inner.Inc() }

type One[I any, PI interface{ *I }] struct{}

func (o *One[I, PI]) step(n int) {}

func (o *One[I, PI]) runOne() { o.step(1) }

type Two[I any, PI interface{ *I }] struct{}

func (w *Two[I, PI]) step(s string) {}

func (w *Two[I, PI]) runTwo() { w.step("") }
`,
	})

	put := g.node(t, file, goextract.KindMethod, "Put", "")
	if put.QualifiedName != "Gen.Put" {
		t.Errorf("the method Put has the qualified name %q, want Gen.Put", put.QualifiedName)
	}
	g.requireOnlyCallNamed(t, g.node(t, file, goextract.KindMethod, "viaSelf", ""), put)
	for _, caller := range []string{"viaGenericParam", "viaGenericLocal"} {
		g.requireOnlyCallNamed(t, g.node(t, file, goextract.KindFunction, caller, ""), put)
	}

	swap := g.node(t, file, goextract.KindMethod, "Swap", "")
	if swap.QualifiedName != "Pair.Swap" {
		t.Errorf("the method Swap has the qualified name %q, want Pair.Swap", swap.QualifiedName)
	}
	g.requireOnlyCallNamed(t, g.node(t, file, goextract.KindFunction, "viaTwoParams", ""), swap)

	// A field of a generic type has its type inside a method of the type.
	inc := g.node(t, file, goextract.KindMethod, "Inc", "")
	g.requireOnlyCallNamed(t, g.node(t, file, goextract.KindMethod, "viaField", ""), inc)

	// Two generic types have a method of the same name. A call targets
	// the method of the receiver's own type.
	g.requireOnlyCallNamed(t, g.node(t, file, goextract.KindMethod, "runOne", ""), g.node(t, file, goextract.KindMethod, "step", "(n int)"))
	g.requireOnlyCallNamed(t, g.node(t, file, goextract.KindMethod, "runTwo", ""), g.node(t, file, goextract.KindMethod, "step", "(s string)"))
}
