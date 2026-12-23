package indexer

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/testtree"
)

// supertypesOf returns the targets of the inheritance edges from the type
// name in file, each as "<file> <name>", sorted.
func supertypesOf(g *overloadGraph, file, name string) []string {
	byID := g.byID()
	var out []string
	for _, e := range g.edges {
		switch e.Kind {
		case goextract.RefKindEmbeds, goextract.EdgeKindExtends, goextract.EdgeKindImplements:
		default:
			continue
		}
		src := byID[e.Source]
		if src == nil || src.FilePath != file || src.Name != name {
			continue
		}
		dst := byID[e.Target]
		if dst == nil {
			out = append(out, "missing node "+e.Target)
			continue
		}
		out = append(out, dst.FilePath+" "+dst.Name)
	}
	slices.Sort(out)
	return out
}

func TestSupertypeFileSyncEquivalence(t *testing.T) {
	const (
		pyBase  = "class A:\n    pass\n"
		pyChild = "from a import A\n\n\nclass B(A):\n    pass\n"
	)
	pyTree := map[string]string{"a.py": pyBase, "b.py": pyChild}
	cases := []struct {
		name   string
		files  map[string]string
		file   string
		before []string
		// rounds holds the edits of each sync, in order.
		rounds [][]syncStep
		after  []string
	}{
		{
			name: "The file of a Python base class is deleted", files: pyTree, file: "b.py",
			before: []string{"a.py A"},
			rounds: [][]syncStep{{drop("a.py")}},
		},
		{
			name: "A Python base class leaves its file", files: pyTree, file: "b.py",
			before: []string{"a.py A"},
			rounds: [][]syncStep{{edit("a.py", "class Other:\n    pass\n")}},
		},
		{
			name: "The file of a Python base class moves", files: pyTree, file: "b.py",
			before: []string{"a.py A"},
			rounds: [][]syncStep{{drop("a.py"), edit("sub/a.py", pyBase)}},
		},
		{
			name: "The file of a Python base class comes back", files: pyTree, file: "b.py",
			before: []string{"a.py A"},
			rounds: [][]syncStep{{drop("a.py")}, {edit("a.py", pyBase)}},
			after:  []string{"a.py A"},
		},
		{
			name: "A touched Python subclass loses its base file, and the file comes back", files: pyTree, file: "b.py",
			before: []string{"a.py A"},
			rounds: [][]syncStep{{drop("a.py"), edit("b.py", pyChild)}, {edit("a.py", pyBase)}},
			after:  []string{"a.py A"},
		},
		{
			name: "The file of a TypeScript interface is deleted",
			files: map[string]string{
				"a.ts": "export interface A {}\n",
				"b.ts": "import { A } from './a';\nexport class B implements A {}\n",
			},
			file:   "b.ts",
			before: []string{"a.ts A"},
			rounds: [][]syncStep{{drop("a.ts")}},
		},
		{
			name: "The file of a Java interface is deleted",
			files: map[string]string{
				"p/A.java": "package p;\n\npublic interface A {}\n",
				"p/B.java": "package p;\n\npublic class B implements A {}\n",
			},
			file:   "p/B.java",
			before: []string{"p/A.java A"},
			rounds: [][]syncStep{{drop("p/A.java")}},
		},
		{
			name: "The file of an embedded Go struct is deleted",
			files: map[string]string{
				"go.mod": "module example.com/m\n\ngo 1.27\n",
				"a.go":   "package m\n\ntype A struct{}\n",
				"b.go":   "package m\n\ntype B struct{ A }\n",
			},
			file:   "b.go",
			before: []string{"a.go A"},
			rounds: [][]syncStep{{drop("a.go")}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root, storeDir := testtree.Write(t, tc.files), t.TempDir()
			if _, err := Run(root, storeDir, Options{}); err != nil {
				t.Fatalf("Run: %v", err)
			}
			if got := supertypesOf(readGraph(t, storeDir), tc.file, "B"); !slices.Equal(got, tc.before) {
				t.Fatalf("supertypes of B before the sync = %q, want %q", got, tc.before)
			}
			for _, round := range tc.rounds {
				for _, s := range round {
					if s.src == nil {
						removeAt(t, root, s.path)
					} else {
						writeFile(t, filepath.Join(root, s.path), *s.src)
					}
				}
				if _, err := Sync(root, storeDir, Options{}); err != nil {
					t.Fatalf("Sync: %v", err)
				}
				requireSyncEqualsRun(t, root, storeDir)
			}
			if got := supertypesOf(readGraph(t, storeDir), tc.file, "B"); !slices.Equal(got, tc.after) {
				t.Errorf("supertypes of B after the sync = %q, want %q", got, tc.after)
			}
		})
	}
}
