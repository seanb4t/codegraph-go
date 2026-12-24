package goextract

import (
	"strings"
	"testing"
)

// TestGoDataDeclarations covers the Go declarations of the data-symbols
// contract: each package var and const of a grouped or multi-name spec,
// no symbol for the blank identifier, and one field node for each
// explicitly named struct field, owned by its struct. An embedded field
// stays an embeds reference and gets no field node.
func TestGoDataDeclarations(t *testing.T) {
	src := `package p

import "example.com/q"

var (
	a, b = 1, 2
	_    = 3
)

const c, _ = 4, 5

type Point struct {
	X, Y int
	label string
	q.Base
	*Other
}

type Other struct {
	X int
}

func (p Point) Size() int { return p.X }
`
	result, err := Extract(newTestParser(t), "example.com/p", "p.go", []byte(src))
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}

	type key struct{ kind, qname string }
	count := map[key]int{}
	byKey := map[key]*ExtractedNode{}
	for i := range result.Nodes {
		n := result.Nodes[i].Node
		k := key{n.Kind, n.QualifiedName}
		count[k]++
		byKey[k] = &result.Nodes[i]
	}
	for _, k := range []key{
		{KindVariable, "a"}, {KindVariable, "b"}, {KindConstant, "c"},
		{KindField, "Point.X"}, {KindField, "Point.Y"}, {KindField, "Point.label"},
		{KindField, "Other.X"},
	} {
		if count[k] != 1 {
			t.Errorf("%s %s: %d nodes, want 1", k.kind, k.qname, count[k])
		}
	}
	for k, c := range count {
		if k.qname == "_" || k.qname == "Point._" {
			t.Errorf("blank identifier became a %s node (%d)", k.kind, c)
		}
		if k.kind == KindField && (k.qname == "Point.Base" || k.qname == "Point.Other") {
			t.Errorf("embedded field became a field node: %s", k.qname)
		}
	}

	point := byKey[key{KindStruct, "Point"}]
	for _, f := range []string{"Point.X", "Point.Y", "Point.label"} {
		fn := byKey[key{KindField, f}]
		if fn == nil || point == nil {
			continue
		}
		if !hasIntraEdge(result, point.Node.Id, fn.Node.Id, RefKindContains) {
			t.Errorf("no contains edge from Point to %s", f)
		}
		if fn.Node.FilePath != "p.go" || fn.Node.StartLine == 0 {
			t.Errorf("%s has no source location: %+v", f, fn.Node)
		}
	}
	if x := byKey[key{KindField, "Point.X"}]; x != nil {
		if x.Node.Name != "X" || !x.Node.IsExported || x.Node.Language != "go" {
			t.Errorf("Point.X = %+v, want name X, exported, language go", x.Node)
		}
	}
	if l := byKey[key{KindField, "Point.label"}]; l != nil && l.Node.IsExported {
		t.Errorf("Point.label is exported, want unexported")
	}
	if px, ox := byKey[key{KindField, "Point.X"}], byKey[key{KindField, "Other.X"}]; px != nil && ox != nil && px.Node.Id == ox.Node.Id {
		t.Errorf("Point.X and Other.X share id %s", px.Node.Id)
	}
	if !hasUnresolved(result, RefKindEmbeds, "Base", "q") || !hasUnresolved(result, RefKindEmbeds, "Other", "") {
		t.Errorf("embedded fields lost their embeds references: %+v", result.Unresolved)
	}
}

// TestNestedFieldNodesStayInProportion checks that the field nodes of
// structs with no name do not multiply: a struct that two names share is
// walked one time, and no node is deeper than maxNestedFieldDepth.
func TestNestedFieldNodesStayInProportion(t *testing.T) {
	const levels = maxNestedFieldDepth + 8
	src := "package p\n\ntype S struct {\n" +
		strings.Repeat("a, b struct {\n", levels) + "leaf int\n" + strings.Repeat("}\n", levels) + "}\n"
	result, err := Extract(newTestParser(t), "example.com/p", "p.go", []byte(src))
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	if result.Err != nil || result.SyntaxErrors {
		t.Fatalf("the fixture does not parse: %v", result.Err)
	}
	fields, deepest := 0, ""
	for _, en := range result.Nodes {
		if en.Node.Kind != KindField {
			continue
		}
		fields++
		if len(en.Node.QualifiedName) > len(deepest) {
			deepest = en.Node.QualifiedName
		}
	}
	// Each walked struct declares a and b, and only a owns the next one.
	if want := 2 * (maxNestedFieldDepth + 1); fields != want {
		t.Errorf("the fixture has %d field nodes, want %d", fields, want)
	}
	if want := "S" + strings.Repeat(".a", maxNestedFieldDepth+1); deepest != want {
		t.Errorf("the deepest field node is %s, want %s", deepest, want)
	}
}

// TestReceiverFormsStayInProportion checks the limits of the deferred
// forms of a receiver: a chain past MaxReceiverSteps, and a name past
// MaxReceiverFormLen, give the result of receiver and no path, and a
// chain at the limit gives a form.
func TestReceiverFormsStayInProportion(t *testing.T) {
	chain := func(steps int) string { return "d" + strings.Repeat(".f", steps) }
	long := strings.Repeat("x", MaxReceiverFormLen)
	src := "package p\n\ntype DB struct{}\n\nfunc use(d *DB) {\n" +
		"\t" + chain(MaxReceiverSteps) + ".AtLimit()\n" +
		"\t" + chain(MaxReceiverSteps+1) + ".PastSteps()\n" +
		"\td." + long + ".PastLength()\n" +
		"\t" + long + ".LongName()\n}\n"
	result, err := Extract(newTestParser(t), "example.com/p", "p.go", []byte(src))
	if err != nil {
		t.Fatalf("Extract: %v", err)
	}
	calls := map[string]UnresolvedRef{}
	for _, ref := range result.Unresolved {
		if ref.Kind == RefKindCalls {
			calls[ref.Name] = ref
		}
	}
	if ref := calls["AtLimit"]; !IsDeferred(ref.ReceiverType) || ref.ReceiverPath != ref.ReceiverType {
		t.Errorf("the chain at the limit has the receiver type %.40q and the path %.40q, want one member form for both", ref.ReceiverType, ref.ReceiverPath)
	}
	for _, name := range []string{"PastSteps", "PastLength", "LongName"} {
		ref, ok := calls[name]
		if !ok {
			t.Errorf("the file has no call of %s", name)
			continue
		}
		if IsDeferred(ref.ReceiverType) || ref.ReceiverPath != "" {
			t.Errorf("%s has the receiver type %.40q and the path %.40q, want no deferred form and no path", name, ref.ReceiverType, ref.ReceiverPath)
		}
	}
}
