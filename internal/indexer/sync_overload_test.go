package indexer

import (
	"path/filepath"
	"testing"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/testtree"
)

// TestSyncOverloadSetFollowsItsMembers runs one sync after each step. An
// overload set has the path of its file while one file holds all its
// members, and no path while several files do. So a step in one file can
// move or dissolve a set that the index of another, unchanged file names.
// After each sync the store must be the store of a fresh index, and the
// index of each file must name what the file owns.
func TestSyncOverloadSetFollowsItsMembers(t *testing.T) {
	const (
		goMod  = "module example.com/m\n\ngo 1.27\n"
		goType = "package m\n\ntype T struct{}\n"
		goPair = "package m\n\nfunc (T) M(a int) {}\nfunc (T) M(a string) {}\n"
		goBool = "package m\n\nfunc (T) M(a bool) {}\n"
		goInt  = "package m\n\nfunc (T) M(a int) {}\n"

		csPair  = "namespace P;\n\npublic partial class T\n{\n    public void M(int a) { }\n    public void M(string a) { }\n}\n"
		csBool  = "namespace P;\n\npublic partial class T\n{\n    public void M(bool a) { }\n}\n"
		csEmpty = "namespace P;\n\npublic partial class T\n{\n}\n"
	)
	// use.go keeps an edge in the graph when the type is gone.
	goTree := map[string]string{"go.mod": goMod, "t.go": goType, "a.go": goPair, "use.go": "package m\n\nfunc f() { g() }\nfunc g() {}\n"}
	csTree := map[string]string{"A.cs": csPair, "B.cs": csEmpty}

	for _, tc := range []struct {
		name  string
		files map[string]string
		// Each step is what one sync takes.
		steps [][]syncStep
	}{
		{"Go, a copy of a signature dissolves a set of two files", goTree, [][]syncStep{
			{edit("b.go", goBool)}, {edit("b.go", goInt)}, {edit("a.go", goPair+"\n// edit\n")},
		}},
		{"Go, an edit of the file of a set dissolves it", goTree, [][]syncStep{
			{edit("a.go", goInt)},
		}},
		{"Go, a copy of a signature dissolves a set of one file", goTree, [][]syncStep{
			{edit("b.go", goInt)}, {edit("a.go", goPair+"\n// edit\n")},
		}},
		{"Go, the type of a set of two files goes away", goTree, [][]syncStep{
			{edit("b.go", goBool)}, {edit("t.go", "package m\n")}, {edit("a.go", goPair+"\n// edit\n")},
		}},
		{"Go, the type of a set of one file goes away", goTree, [][]syncStep{
			{edit("t.go", "package m\n")}, {edit("a.go", goPair+"\n// edit\n")},
		}},
		{"Go, a second overload in another file makes a set", map[string]string{"go.mod": goMod, "t.go": goType, "b.go": goBool}, [][]syncStep{
			{edit("a.go", goInt)}, {edit("b.go", goBool+"\n// edit\n")}, {drop("a.go")},
		}},
		{"Go, a set spans two files and returns to one", goTree, [][]syncStep{
			{edit("b.go", goBool)}, {drop("b.go")}, {edit("b.go", goBool)}, {drop("a.go")}, {edit("a.go", goPair)},
		}},
		{"Go, the type moves to another file", goTree, [][]syncStep{
			{edit("b.go", goBool)}, {drop("t.go"), edit("u.go", goType)}, {edit("a.go", goPair+"\n// edit\n")},
		}},
		{"C#, a set spans two parts and returns to one", csTree, [][]syncStep{
			{edit("B.cs", csBool)}, {edit("B.cs", csEmpty)}, {edit("B.cs", csBool)}, {drop("A.cs")}, {edit("A.cs", csPair)},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, storeDir := testtree.Write(t, tc.files), t.TempDir()
			if _, err := Run(root, storeDir, Options{}); err != nil {
				t.Fatalf("Run: %v", err)
			}
			requireInvariants(t, storeDir)
			sets := countSets(t, storeDir)
			for i, step := range tc.steps {
				for _, s := range step {
					if s.src == nil {
						removeAt(t, root, s.path)
					} else {
						writeFile(t, filepath.Join(root, s.path), *s.src)
					}
				}
				if _, err := Sync(root, storeDir, Options{}); err != nil {
					t.Fatalf("Sync %d: %v", i+1, err)
				}
				requireSyncEqualsRun(t, root, storeDir)
				requireInvariants(t, storeDir)
				sets += countSets(t, storeDir)
			}
			if sets == 0 {
				t.Error("no store held an overload set, so the steps prove nothing")
			}
		})
	}
}

// countSets returns the number of overload sets in the store at storeDir.
func countSets(t *testing.T, storeDir string) int {
	t.Helper()
	n := 0
	for _, node := range readGraph(t, storeDir).nodes {
		if node.Kind == goextract.KindOverloadSet {
			n++
		}
	}
	return n
}
