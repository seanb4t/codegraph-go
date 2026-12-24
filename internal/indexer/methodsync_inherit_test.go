package indexer

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/seanb4t/codegraph-go/internal/graphstore"
	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
)

// methodChain is a tree in which Derived extends Mid, Mid extends Base,
// and a reader that no step edits calls the method go of a Derived. Each
// class has its own file. A class text with the suffix Go declares go,
// which has the name run in Go, where go is a keyword.
type methodChain struct {
	name                                string
	basePath, midPath, derivedPath      string
	base, baseGo, mid, midGo            string
	derived, derivedGo                  string
	reader, readerKind, readerName, src string
	extra                               map[string]string
	// edge is the kind of the edge from the reader to the method.
	edge string
	// keepDerived leaves out the edits of Derived, and keepMid the step
	// that removes the file of Mid.
	keepDerived, keepMid bool
}

func methodChains() []methodChain {
	ts := methodChain{
		name: "typescript", basePath: "base.ts", midPath: "mid.ts", derivedPath: "derived.ts",
		base:      "export class Base {}\n",
		baseGo:    "export class Base {\n  go() {}\n}\n",
		mid:       "import { Base } from './base';\n\nexport class Mid extends Base {}\n",
		midGo:     "import { Base } from './base';\n\nexport class Mid extends Base {\n  go() {}\n}\n",
		derived:   "import { Mid } from './mid';\n\nexport class Derived extends Mid {}\n",
		derivedGo: "import { Mid } from './mid';\n\nexport class Derived extends Mid {\n  go() {}\n}\n",
		reader:    "reader.ts", readerKind: goextract.KindFunction, readerName: "use",
		src:  "import { Derived } from './derived';\n\nexport function use(d: Derived) {\n  d.go();\n}\n",
		edge: goextract.RefKindCalls,
	}
	// The method is a value here, so it waits in the module of its reader.
	tsValue := ts
	tsValue.name = "typescript method as a value"
	tsValue.src = "import { Derived } from './derived';\n\nexport function use(d: Derived) {\n  return d.go;\n}\n"
	tsValue.edge = goextract.RefKindReferences
	py := methodChain{
		name: "python", basePath: "base.py", midPath: "mid.py", derivedPath: "derived.py",
		base:      "class Base:\n    pass\n",
		baseGo:    "class Base:\n    def go(self):\n        pass\n",
		mid:       "from base import Base\n\n\nclass Mid(Base):\n    pass\n",
		midGo:     "from base import Base\n\n\nclass Mid(Base):\n    def go(self):\n        pass\n",
		derived:   "from mid import Mid\n\n\nclass Derived(Mid):\n    pass\n",
		derivedGo: "from mid import Mid\n\n\nclass Derived(Mid):\n    def go(self):\n        pass\n",
		reader:    "reader.py", readerKind: goextract.KindMethod, readerName: "use",
		src:  "from derived import Derived\n\n\nclass Reader(Derived):\n    def use(self):\n        self.go()\n",
		edge: goextract.RefKindCalls,
	}
	// The type of x is unknown, so the call resolves through the
	// supertypes of the class that holds it, and the store records no name
	// that it waits on.
	pyUnknown := py
	pyUnknown.name = "python unknown receiver"
	pyUnknown.src = "from derived import Derived\n\n\nclass Reader(Derived):\n    def use(self, x):\n        x.go()\n"
	java := methodChain{
		name: "java", basePath: "p/Base.java", midPath: "p/Mid.java", derivedPath: "p/Derived.java",
		base:      "package p;\n\npublic class Base {\n}\n",
		baseGo:    "package p;\n\npublic class Base {\n    public void go() {}\n}\n",
		mid:       "package p;\n\npublic class Mid extends Base {\n}\n",
		midGo:     "package p;\n\npublic class Mid extends Base {\n    public void go() {}\n}\n",
		derived:   "package p;\n\npublic class Derived extends Mid {\n}\n",
		derivedGo: "package p;\n\npublic class Derived extends Mid {\n    public void go() {}\n}\n",
		reader:    "p/Reader.java", readerKind: goextract.KindMethod, readerName: "use",
		src:  "package p;\n\npublic class Reader {\n    void use(Derived d) {\n        d.go();\n    }\n}\n",
		edge: goextract.RefKindCalls,
	}
	// The type of the argument is unknown, so the call goes to the
	// overload set of Base.
	javaSet := java
	javaSet.name = "java overload set"
	javaSet.baseGo = "package p;\n\npublic class Base {\n    public void go(int n) {}\n    public void go(String s) {}\n}\n"
	javaSet.src = "package p;\n\npublic class Reader {\n    void use(Derived d, Unindexed u) {\n        d.go(u.value());\n    }\n}\n"
	// A bare call waits in the package of its own file, not in the one of
	// the class that it goes through.
	javaBare := java
	javaBare.name = "java bare call in another package"
	javaBare.reader = "q/Reader.java"
	javaBare.src = "package q;\n\nimport p.Derived;\n\npublic class Reader extends Derived {\n    void use() {\n        go();\n    }\n}\n"
	cs := methodChain{
		name: "csharp", basePath: "Base.cs", midPath: "Mid.cs", derivedPath: "Derived.cs",
		base:      "namespace P;\n\npublic class Base\n{\n}\n",
		baseGo:    "namespace P;\n\npublic class Base\n{\n    public void go() {}\n}\n",
		mid:       "namespace P;\n\npublic class Mid : Base\n{\n}\n",
		midGo:     "namespace P;\n\npublic class Mid : Base\n{\n    public void go() {}\n}\n",
		derived:   "namespace P;\n\npublic class Derived : Mid\n{\n}\n",
		derivedGo: "namespace P;\n\npublic class Derived : Mid\n{\n    public void go() {}\n}\n",
		reader:    "Reader.cs", readerKind: goextract.KindMethod, readerName: "Use",
		src:  "namespace P;\n\npublic class Reader\n{\n    void Use(Derived d)\n    {\n        d.go();\n    }\n}\n",
		edge: goextract.RefKindCalls,
	}
	// The node of a partial class belongs to no file. The part in
	// Mid.Part.cs holds no base class and no method go. An edit of Derived
	// is left out: a sync that reparses a file outside the partial class
	// loses the edges from that file to the class, whatever the edit is.
	csPartial := cs
	csPartial.name = "csharp partial class"
	csPartial.mid = strings.Replace(cs.mid, "public class", "public partial class", 1)
	csPartial.midGo = strings.Replace(cs.midGo, "public class", "public partial class", 1)
	csPartial.keepDerived = true
	csPartial.extra = map[string]string{"Mid.Part.cs": "namespace P;\n\npublic partial class Mid\n{\n    public void other() {}\n}\n"}
	golang := methodChain{
		name: "go", basePath: "base.go", midPath: "mid.go", derivedPath: "derived.go",
		base:      "package m\n\ntype Base struct{}\n",
		baseGo:    "package m\n\ntype Base struct{}\n\nfunc (Base) run() {}\n",
		mid:       "package m\n\ntype Mid struct{ Base }\n",
		midGo:     "package m\n\ntype Mid struct{ Base }\n\nfunc (Mid) run() {}\n",
		derived:   "package m\n\ntype Derived struct{ Mid }\n",
		derivedGo: "package m\n\ntype Derived struct{ Mid }\n\nfunc (Derived) run() {}\n",
		reader:    "reader.go", readerKind: goextract.KindFunction, readerName: "use",
		src:   "package m\n\nfunc use(d Derived) { d.run() }\n",
		edge:  goextract.RefKindCalls,
		extra: map[string]string{"go.mod": "module example.com/m\n\ngo 1.27\n"},
	}
	// The three types are in types.go, and each class file holds only the
	// method.
	goSplitChain := golang
	goSplitChain.name = "go methods outside the file of their type"
	goSplitChain.base, goSplitChain.mid, goSplitChain.derived = "package m\n", "package m\n", "package m\n"
	goSplitChain.baseGo = "package m\n\nfunc (Base) run() {}\n"
	goSplitChain.midGo = "package m\n\nfunc (Mid) run() {}\n"
	goSplitChain.derivedGo = "package m\n\nfunc (Derived) run() {}\n"
	goSplitChain.keepMid = true
	goSplitChain.extra = map[string]string{
		"go.mod":   "module example.com/m\n\ngo 1.27\n",
		"types.go": "package m\n\ntype Base struct{}\n\ntype Mid struct{ Base }\n\ntype Derived struct{ Mid }\n",
	}
	return []methodChain{ts, tsValue, py, pyUnknown, java, javaBare, javaSet, cs, csPartial, golang, goSplitChain}
}

// callsGo returns a step check: the reader of c has an edge to the method
// go, or to its overload set, in path, and to no other method. An empty
// path means that it has none.
func (c methodChain) callsGo(path string) func(*testing.T, graphstore.Reader) {
	return refersToMethodIn(countReader{c.reader, c.readerKind, c.readerName}, c.edge, path)
}

func refersToMethodIn(reader countReader, edge, path string) func(*testing.T, graphstore.Reader) {
	return func(t *testing.T, r graphstore.Reader) {
		t.Helper()
		src := declaredNodes(t, r, reader.path, reader.kind, reader.name)
		if len(src) != 1 {
			t.Fatalf("%d declarations of %s in %s, want 1", len(src), reader.name, reader.path)
		}
		var got []string
		it, err := r.IterateEdges(src[0].Id)
		if err != nil {
			t.Fatalf("IterateEdges: %v", err)
		}
		defer it.Close()
		for it.Next() {
			e := it.Edge()
			if e.Kind != edge {
				continue
			}
			n, err := r.GetNode(e.Target)
			if err != nil {
				t.Fatalf("GetNode(%s): %v", e.Target, err)
			}
			if n.Kind == goextract.KindMethod || n.Kind == goextract.KindOverloadSet {
				got = append(got, n.FilePath)
			}
		}
		if err := it.Err(); err != nil {
			t.Fatalf("IterateEdges: %v", err)
		}
		var want []string
		if path != "" {
			want = []string{path}
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s refers to methods in %q, want %q", reader.name, got, want)
		}
	}
}

// TestInheritedMethodSyncEquivalence edits the classes of a chain while
// the file that calls a method through the chain stays unchanged (#532).
// After each sync the store must equal a fresh index, and the call must
// go to the method that the edited chain supplies.
func TestInheritedMethodSyncEquivalence(t *testing.T) {
	for _, c := range methodChains() {
		files := map[string]string{c.basePath: c.baseGo, c.midPath: c.mid, c.derivedPath: c.derived, c.reader: c.src}
		maps.Copy(files, c.extra)
		set := func(path, src string) map[string]*string { return map[string]*string{path: new(src)} }
		for _, tc := range []struct {
			name  string
			steps []inheritStep
		}{
			{"the middle class goes and comes back", []inheritStep{
				{"goes", map[string]*string{c.midPath: nil}, c.callsGo("")},
				{"comes back", set(c.midPath, c.mid), c.callsGo(c.basePath)},
			}},
			{"the middle class overrides the method", []inheritStep{
				{"gains it", set(c.midPath, c.midGo), c.callsGo(c.midPath)},
				{"loses it", set(c.midPath, c.mid), c.callsGo(c.basePath)},
			}},
			{"the subclass overrides the method", []inheritStep{
				{"gains it", set(c.derivedPath, c.derivedGo), c.callsGo(c.derivedPath)},
				{"loses it", set(c.derivedPath, c.derived), c.callsGo(c.basePath)},
			}},
			{"the base class loses the method", []inheritStep{
				{"loses it", set(c.basePath, c.base), c.callsGo("")},
				{"has it again", set(c.basePath, c.baseGo), c.callsGo(c.basePath)},
			}},
		} {
			if c.keepDerived && tc.name == "the subclass overrides the method" || c.keepMid && tc.name == "the middle class goes and comes back" {
				continue
			}
			t.Run(c.name+"/"+tc.name, func(t *testing.T) { runInheritSteps(t, files, tc.steps, nil) })
		}
	}
}

// TestMethodDependents_OtherPaths holds the trees in which a changed class
// is not on one plain chain between the reader and the method.
func TestMethodDependents_OtherPaths(t *testing.T) {
	set := func(path, src string) map[string]*string { return map[string]*string{path: new(src)} }

	// Reader reaches go of Far through the second interface of Both. Near
	// is on the other branch and nearer. Each type has its own package.
	t.Run("a type on another branch gains the method", func(t *testing.T) {
		reader := countReader{"r/Reader.java", goextract.KindMethod, "use"}
		runInheritSteps(t, map[string]string{
			"f/Far.java":    "package f;\n\npublic interface Far {\n    default void go() {}\n}\n",
			"s/Second.java": "package s;\n\nimport f.Far;\n\npublic interface Second extends Far {\n}\n",
			"n/Near.java":   "package n;\n\npublic interface Near {\n}\n",
			"b/Both.java":   "package b;\n\nimport n.Near;\nimport s.Second;\n\npublic class Both implements Near, Second {\n}\n",
			"r/Reader.java": "package r;\n\nimport b.Both;\n\npublic class Reader {\n    void use(Both b) {\n        b.go();\n    }\n}\n",
		}, []inheritStep{
			{"gains it", set("n/Near.java", "package n;\n\npublic interface Near {\n    default void go() {}\n}\n"), refersToMethodIn(reader, goextract.RefKindCalls, "n/Near.java")},
			{"loses it", set("n/Near.java", "package n;\n\npublic interface Near {\n}\n"), refersToMethodIn(reader, goextract.RefKindCalls, "f/Far.java")},
		}, nil)
	})

	t.Run("a method hides a callable field", func(t *testing.T) {
		reader := countReader{"reader.ts", goextract.KindFunction, "use"}
		mid := "import { Base } from './base';\n\nexport class Mid extends Base {}\n"
		runInheritSteps(t, map[string]string{
			"base.ts":   "export function run() {}\n\nexport class Base {\n  go = run;\n}\n",
			"mid.ts":    mid,
			"reader.ts": "import { Mid } from './mid';\n\nexport function use(m: Mid) {\n  m.go();\n}\n",
		}, []inheritStep{
			{"appears", set("mid.ts", strings.Replace(mid, "{}\n", "{\n  go() {}\n}\n", 1)), refersToMethodIn(reader, goextract.RefKindCalls, "mid.ts")},
			{"goes", set("mid.ts", mid), nil},
		}, nil)
	})

	// A subclass has no private method of its base class as a value, and
	// the method keeps its id when its access changes.
	t.Run("a method changes its access", func(t *testing.T) {
		reader := countReader{"reader.ts", goextract.KindFunction, "use"}
		runInheritSteps(t, map[string]string{
			"base.ts":   "export class Base {\n  private go() {}\n}\n",
			"mid.ts":    "import { Base } from './base';\n\nexport class Mid extends Base {}\n",
			"reader.ts": "import { Mid } from './mid';\n\nexport function use(m: Mid) {\n  return m.go;\n}\n",
		}, []inheritStep{
			{"public", set("base.ts", "export class Base {\n  go() {}\n}\n"), refersToMethodIn(reader, goextract.RefKindReferences, "base.ts")},
			{"private", set("base.ts", "export class Base {\n  private go() {}\n}\n"), refersToMethodIn(reader, goextract.RefKindReferences, "")},
		}, nil)
	})

	// Two Java source roots declare p.Base. The base class of Derived is
	// the one with the lower node id, which is the one in lib.
	t.Run("a class of the same name appears", func(t *testing.T) {
		reader := countReader{"a/p/Reader.java", goextract.KindMethod, "use"}
		runInheritSteps(t, map[string]string{
			"b/p/Base.java":    "package p;\n\npublic class Base {\n    public void go() {}\n}\n",
			"a/p/Derived.java": "package p;\n\npublic class Derived extends Base {\n}\n",
			"a/p/Reader.java":  "package p;\n\npublic class Reader {\n    void use(Derived d) {\n        d.go();\n    }\n}\n",
		}, []inheritStep{
			{"appears", set("lib/p/Base.java", "package p;\n\npublic class Base {\n}\n"), refersToMethodIn(reader, goextract.RefKindCalls, "")},
			{"goes", map[string]*string{"lib/p/Base.java": nil}, refersToMethodIn(reader, goextract.RefKindCalls, "b/p/Base.java")},
		}, nil)
	})

	// reader.go holds only the method. types.go names Derived, so the sync
	// reparses it in a later wave. The type of x is unknown, so the store
	// keeps no name that the call waits on.
	t.Run("a supertype appears for a type of another file", func(t *testing.T) {
		reader := countReader{"reader.go", goextract.KindMethod, "use"}
		derived := "package m\n\ntype Derived struct{}\n\nfunc (Derived) run() {}\n"
		runInheritSteps(t, map[string]string{
			"go.mod":    "module example.com/m\n\ngo 1.27\n",
			"types.go":  "package m\n\ntype Reader struct{ Derived }\n",
			"reader.go": "package m\n\nfunc (r Reader) use() {\n\tx := missing()\n\tx.run()\n}\n",
		}, []inheritStep{
			{"appears", set("derived.go", derived), refersToMethodIn(reader, goextract.RefKindCalls, "derived.go")},
			{"goes", map[string]*string{"derived.go": nil}, refersToMethodIn(reader, goextract.RefKindCalls, "")},
		}, nil)
	})
}

// TestMethodDependents_ReparsesOnlyWhatCanChange counts the files that a
// sync reparses after an edit of a class that others extend. A caller
// whose method no edit can take away stays as it is. Every sync reparses
// the callers of an edited file, whatever the edit is.
func TestMethodDependents_ReparsesOnlyWhatCanChange(t *testing.T) {
	base := func(body string) map[string]*string {
		return map[string]*string{"base.ts": new("export class Base {\n" + body + "}\n")}
	}
	mid := "import { Base } from './base';\n\nexport class Mid extends Base {}\n"
	runInheritSteps(t, map[string]string{
		"base.ts":    "export class Base {\n  go() {}\n  halt() {}\n}\n",
		"mid.ts":     mid,
		"other.ts":   "import { Base } from './base';\n\nexport class Other extends Base {\n  go() {}\n}\n",
		"go.ts":      "import { Mid } from './mid';\n\nexport function useGo(m: Mid) {\n  m.go();\n}\n",
		"halt.ts":    "import { Mid } from './mid';\n\nexport function useHalt(m: Mid) {\n  m.halt();\n}\n",
		"othergo.ts": "import { Other } from './other';\n\nexport function useOther(o: Other) {\n  o.go();\n}\n",
	}, []inheritStep{
		{"a method body changes", base("  go() {\n    return 1;\n  }\n  halt() {}\n"), nil},
		{"the middle class gains go", map[string]*string{"mid.ts": new(strings.Replace(mid, "{}\n", "{\n  go() {}\n}\n", 1))}, nil},
		{"the middle class loses go", map[string]*string{"mid.ts": new(mid)}, nil},
		{"the base class gains a method that nothing calls", base("  go() {\n    return 1;\n  }\n  halt() {}\n  idle() {}\n"), nil},
	}, map[string]int{
		// base.ts and its callers, go.ts and halt.ts.
		"a method body changes": 3,
		// mid.ts and go.ts.
		"the middle class gains go": 2,
		"the middle class loses go": 2,
		// The same files, and other.ts, because it holds a method of a
		// subclass. The caller of that method is not among them.
		"the base class gains a method that nothing calls": 4,
	})
}

// TestMethodDependents_MethodOutsideTheFileOfItsType edits the body of a
// Go method whose type is in another file. The method is no new member of
// the type, so the sync reparses only the edited file, and not other.go,
// which holds a method of a type that embeds Base.
func TestMethodDependents_MethodOutsideTheFileOfItsType(t *testing.T) {
	runInheritSteps(t, map[string]string{
		"go.mod":   "module example.com/m\n\ngo 1.27\n",
		"types.go": "package m\n\ntype Base struct{}\n\ntype Derived struct{ Base }\n",
		"run.go":   "package m\n\nfunc (Base) run() {}\n",
		"other.go": "package m\n\nfunc (Derived) other() {}\n",
	}, []inheritStep{
		{"a method body changes", map[string]*string{"run.go": new("package m\n\nfunc (Base) run() { println() }\n")}, nil},
	}, map[string]int{"a method body changes": 1})
}
