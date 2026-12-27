package query

import (
	"fmt"
	"maps"
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"
	"pgregory.net/rapid"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

// closerModule indexes a Go module with the interface Closer and two
// types that implement it, File and Socket. Both types also declare
// Reset, which Closer does not declare. closeAny calls Close through a
// value of the interface type. The files of extra join the module.
func closerModule(t *testing.T, extra map[string]string) *Engine {
	t.Helper()
	files := map[string]string{
		"go.mod":    "module example.com/app\n\ngo 1.24\n",
		"closer.go": "package main\n\ntype Closer interface{ Close() }\n",
		"file.go":   "package main\n\ntype File struct{}\n\nfunc (File) Close() { flush() }\nfunc (File) Reset() {}\n",
		"socket.go": "package main\n\ntype Socket struct{}\n\nfunc (Socket) Close() {}\nfunc (Socket) Reset() {}\n",
		"flush.go":  "package main\n\nfunc flush() {}\n",
		"use.go":    "package main\n\nfunc closeFile() { var f File; f.Close(); f.Reset() }\n\nfunc closeSocket() { var s Socket; s.Close(); s.Reset() }\n\nfunc closeAny(c Closer) { c.Close() }\n",
		"main.go":   "package main\n\nfunc main() { closeFile(); closeSocket() }\n",
	}
	maps.Copy(files, extra)
	return treeEngine(t, files)
}

// definitionRows shows each row as its name and the definition it is
// listed with.
func definitionRows(locs []Location) []string {
	var out []string
	for _, l := range locs {
		out = append(out, l.Name+" -> "+l.Definition)
	}
	return out
}

// TestCallersListOnlyStoredCalls checks that a caller of one type is no
// caller of another type that shares an interface, for a method that the
// interface declares and for one that it does not.
func TestCallersListOnlyStoredCalls(t *testing.T) {
	e := closerModule(t, nil)

	reset, err := e.Callers("Reset", 0)
	if err != nil {
		t.Fatalf("Callers(Reset): %v", err)
	}
	want := []string{"closeFile -> file.go:6", "closeSocket -> socket.go:6"}
	if diff := cmp.Diff(want, definitionRows(reset.Callers)); diff != "" {
		t.Errorf("callers of Reset (-want +got):\n%s", diff)
	}

	closeOfFile, err := e.CallersSelected(Selector{Symbol: "Close"}, "file.go", 0)
	if err != nil {
		t.Fatalf("CallersSelected(Close, file.go): %v", err)
	}
	if diff := cmp.Diff([]string{"closeFile"}, rowNames(closeOfFile.Callers)); diff != "" {
		t.Errorf("callers of Close of File (-want +got):\n%s", diff)
	}
	detail, err := e.NodeDetail("Close", "file.go", nil)
	if err != nil {
		t.Fatalf("NodeDetail(Close, file.go): %v", err)
	}
	if detail.Definition == nil {
		t.Fatalf("NodeDetail(Close, file.go) = %+v, want one definition", detail)
	}
	if diff := cmp.Diff([]string{"closeFile"}, nodeNames(detail.Definition.CalledBy)); diff != "" {
		t.Errorf("node callers of Close of File (-want +got):\n%s", diff)
	}
}

// TestImpactFollowsOnlyStoredCalls checks the first step of the walk and
// a later step that reaches a method that implements an interface.
func TestImpactFollowsOnlyStoredCalls(t *testing.T) {
	e := closerModule(t, nil)

	for _, tc := range []struct {
		symbol, file string
		want         []string
	}{
		{"Reset", "file.go", []string{"Reset file.go", "main main.go", "closeFile use.go"}},
		{"flush", "", []string{"Close file.go", "flush flush.go", "closeFile use.go"}},
	} {
		got, err := e.ImpactSelected(Selector{Symbol: tc.symbol}, tc.file, 2)
		if err != nil {
			t.Fatalf("ImpactSelected(%s, %q): %v", tc.symbol, tc.file, err)
		}
		var rows []string
		for _, l := range got.Affected {
			rows = append(rows, l.Name+" "+l.FilePath)
		}
		if diff := cmp.Diff(tc.want, rows); diff != "" {
			t.Errorf("impact of %s (-want +got):\n%s", tc.symbol, diff)
		}
	}
}

// TestAffectedFollowsOnlyStoredCalls checks that a change of one type
// lists no test of another type that shares an interface, and no test
// that reaches the type only through an interface value. The walk from
// flush.go reaches a method at a later step.
func TestAffectedFollowsOnlyStoredCalls(t *testing.T) {
	e := closerModule(t, map[string]string{
		"file_test.go":   "package main\n\nimport \"testing\"\n\nfunc TestFile(t *testing.T) { closeFile() }\n",
		"socket_test.go": "package main\n\nimport \"testing\"\n\nfunc TestSocket(t *testing.T) { closeSocket() }\n",
		"any_test.go":    "package main\n\nimport \"testing\"\n\nfunc TestAny(t *testing.T) { closeAny(File{}) }\n",
	})

	for file, want := range map[string][]string{
		"file.go":   {"TestFile"},
		"flush.go":  {"TestFile"},
		"socket.go": {"TestSocket"},
	} {
		got, err := e.Affected([]string{file}, 0)
		if err != nil {
			t.Fatalf("Affected(%s): %v", file, err)
		}
		if diff := cmp.Diff(want, rowNames(got.AffectedTests)); diff != "" {
			t.Errorf("tests affected by %s (-want +got):\n%s", file, diff)
		}
	}
}

// TestInterfaceCallIsNoCallerOfAnImplementation checks what a call
// through an interface value gives. Go stores no call for it. Java
// stores a call of the method of the interface.
func TestInterfaceCallIsNoCallerOfAnImplementation(t *testing.T) {
	t.Run("go", func(t *testing.T) {
		e := closerModule(t, nil)
		got, err := e.Callers("Close", 0)
		if err != nil {
			t.Fatalf("Callers(Close): %v", err)
		}
		want := []string{"closeFile -> file.go:5", "closeSocket -> socket.go:5"}
		if diff := cmp.Diff(want, definitionRows(got.Callers)); diff != "" {
			t.Errorf("callers of Close (-want +got):\n%s", diff)
		}
	})
	t.Run("java", func(t *testing.T) {
		e := treeEngine(t, map[string]string{
			"Runner.java": "package app;\n\ninterface Runner {\n    void run();\n}\n",
			"A.java":      "package app;\n\nclass A implements Runner {\n    public void run() {}\n}\n",
			"B.java":      "package app;\n\nclass B implements Runner {\n    public void run() {}\n}\n",
			"Use.java":    "package app;\n\nclass Use {\n    void useA(A a) { a.run(); }\n\n    void useI(Runner r) { r.run(); }\n}\n",
		})
		got, err := e.Callers("run", 0)
		if err != nil {
			t.Fatalf("Callers(run): %v", err)
		}
		want := []string{"useA -> A.java:4", "useI -> Runner.java:4"}
		if diff := cmp.Diff(want, definitionRows(got.Callers)); diff != "" {
			t.Errorf("callers of run (-want +got):\n%s", diff)
		}
	})
}

// interfaceGraph is a drawn graph of types that each declare the methods
// Close and Reset in a file of their own, and of interfaces that a drawn
// part of the types implement. Each caller calls drawn methods, and an
// outer function calls each caller. Close of a drawn part of the types
// calls leaf, so a walk from leaf reaches a method at a later step.
type interfaceGraph struct {
	implements [][]int // for each type, the interfaces it implements
	callsLeaf  []bool  // for each type, whether its Close calls leaf
	callers    []drawnCaller
}

type drawnCaller struct {
	methods   []int // the called methods: 2*type for Close, 2*type+1 for Reset
	file      string
	outerFile string
}

var interfaceMethods = []string{"Close", "Reset"}

func typeFile(i int) string { return fmt.Sprintf("type%d.go", i) }

func drawInterfaceGraph(t *rapid.T) interfaceGraph {
	types := rapid.IntRange(2, 4).Draw(t, "types")
	var g interfaceGraph
	for range types {
		g.implements = append(g.implements, rapid.SliceOfNDistinct(rapid.IntRange(0, 1), 0, 2, rapid.ID[int]).Draw(t, "implements"))
		g.callsLeaf = append(g.callsLeaf, rapid.Bool().Draw(t, "callsLeaf"))
	}
	files := rapid.SampledFrom([]string{"use.go", "use_test.go"})
	for range rapid.IntRange(1, 5).Draw(t, "callers") {
		g.callers = append(g.callers, drawnCaller{
			methods:   rapid.SliceOfNDistinct(rapid.IntRange(0, 2*types-1), 1, 3, rapid.ID[int]).Draw(t, "methods"),
			file:      files.Draw(t, "file"),
			outerFile: files.Draw(t, "outerFile"),
		})
	}
	return g
}

// engine builds the graph, with or without its implements edges.
func (d interfaceGraph) engine(withImplements bool) *Engine {
	g := newDefGraph()
	edge := func(src, dst, kind string) {
		g.edges = append(g.edges, &schema.Edge{Source: src, Target: dst, Kind: kind})
	}
	g.fn("leaf", "leaf", "leaf.go", 1)
	for i := range 2 {
		g.node(fmt.Sprintf("iface%d", i), goextract.KindInterface, fmt.Sprintf("Iface%d", i), "iface.go", int32(i+1))
	}
	for i, ifaces := range d.implements {
		typ := fmt.Sprintf("type%d", i)
		g.node(typ, goextract.KindStruct, fmt.Sprintf("Type%d", i), typeFile(i), 1)
		for m, name := range interfaceMethods {
			id := fmt.Sprintf("method%d", 2*i+m)
			g.node(id, goextract.KindMethod, name, typeFile(i), int32(m+2))
			edge(typ, id, goextract.RefKindContains)
		}
		if d.callsLeaf[i] {
			g.call(fmt.Sprintf("method%d", 2*i), "leaf")
		}
		if withImplements {
			for _, iface := range ifaces {
				edge(typ, fmt.Sprintf("iface%d", iface), goextract.EdgeKindImplements)
			}
		}
	}
	for c, caller := range d.callers {
		name, outer := fmt.Sprintf("caller%d", c), fmt.Sprintf("outer%d", c)
		g.fn(name, name, caller.file, int32(c+1))
		g.fn(outer, outer, caller.outerFile, int32(c+100))
		g.call(outer, name)
		for _, m := range caller.methods {
			g.call(name, fmt.Sprintf("method%d", m))
		}
	}
	return g.engine()
}

// shareInterface reports whether the types i and j implement one
// interface both.
func (d interfaceGraph) shareInterface(i, j int) bool {
	return slices.ContainsFunc(d.implements[i], func(iface int) bool {
		return slices.Contains(d.implements[j], iface)
	})
}

// TestAnswersDoNotDependOnImplementsEdges builds one drawn graph with and
// without its implements edges, and requires equal answers. It counts the
// graphs in which another type that shares an interface has a row that
// the answer for the type in question lacks. A query that also followed
// the methods of the other type would add that row.
func TestAnswersDoNotDependOnImplementsEdges(t *testing.T) {
	type answer struct {
		all  any        // the whole result
		rows []Location // the rows other than the start of the query
	}
	queries := map[string]func(e *Engine, typ int, method string) (answer, error){
		"callers": func(e *Engine, typ int, method string) (answer, error) {
			r, err := e.CallersSelected(Selector{Symbol: method}, typeFile(typ), 0)
			return answer{r, r.Callers}, err
		},
		"impact": func(e *Engine, typ int, method string) (answer, error) {
			r, err := e.ImpactSelected(Selector{Symbol: method}, typeFile(typ), 2)
			if err != nil {
				return answer{}, err
			}
			fromLeaf, err := e.Impact("leaf", 3)
			var rows []Location
			for _, l := range r.Affected {
				if l.Name != method {
					rows = append(rows, l)
				}
			}
			return answer{[]ImpactResult{r, fromLeaf}, rows}, err
		},
		"affected": func(e *Engine, typ int, _ string) (answer, error) {
			r, err := e.Affected([]string{typeFile(typ)}, 0)
			if err != nil {
				return answer{}, err
			}
			fromLeaf, err := e.Affected([]string{"leaf.go"}, 0)
			return answer{[]AffectedResult{r, fromLeaf}, r.AffectedTests}, err
		},
	}
	for name, query := range queries {
		t.Run(name, func(t *testing.T) {
			graphsWithAnExtraRow := 0
			rapid.Check(t, func(t *rapid.T) {
				d := drawInterfaceGraph(t)
				with, without := d.engine(true), d.engine(false)

				extra := false
				for _, method := range interfaceMethods {
					answers := make([]answer, len(d.implements))
					for i := range d.implements {
						want, err := query(without, i, method)
						if err != nil {
							t.Fatalf("%s of %s without implements edges: %v", name, method, err)
						}
						got, err := query(with, i, method)
						if err != nil {
							t.Fatalf("%s of %s with implements edges: %v", name, method, err)
						}
						if diff := cmp.Diff(want.all, got.all); diff != "" {
							t.Fatalf("%s of %s in %s differs with implements edges (-without +with):\n%s", name, method, typeFile(i), diff)
						}
						answers[i] = want
					}
					for i := range answers {
						for j := range answers {
							if i != j && d.shareInterface(i, j) && hasRowOutside(answers[j].rows, answers[i].rows) {
								extra = true
							}
						}
					}
				}
				if extra {
					graphsWithAnExtraRow++
				}
			})
			if graphsWithAnExtraRow == 0 {
				t.Errorf("no drawn graph has a row that the methods of another type would add to %s", name)
			}
		})
	}
}

// hasRowOutside reports whether rows holds a row that other does not.
func hasRowOutside(rows, other []Location) bool {
	return slices.ContainsFunc(rows, func(l Location) bool { return !slices.Contains(other, l) })
}
