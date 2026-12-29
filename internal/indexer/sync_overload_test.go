package indexer

import (
	"path/filepath"
	"strings"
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
		csPair  = "namespace P;\n\npublic partial class T\n{\n    public void M(int a) { }\n    public void M(string a) { }\n}\n"
		csInt   = "namespace P;\n\npublic partial class T\n{\n    public void M(int a) { }\n}\n"
		csBool  = "namespace P;\n\npublic partial class T\n{\n    public void M(bool a) { }\n}\n"
		csEmpty = "namespace P;\n\npublic partial class T\n{\n}\n"
	)
	// The parts of a C# type declare members of one owner in several files.
	// The methods of a Go type do too, but Go has no overload set.
	tree := func(a, b string) map[string]string { return map[string]string{"A.cs": a, "B.cs": b} }

	for _, tc := range []struct {
		name  string
		files map[string]string
		// Each step is what one sync takes.
		steps [][]syncStep
	}{
		{"a set spans two parts and returns to one", tree(csPair, csEmpty), [][]syncStep{
			{edit("B.cs", csBool)}, {edit("B.cs", csEmpty)}, {edit("B.cs", csBool)}, {drop("A.cs")}, {edit("A.cs", csPair)},
		}},
		{"an edit of the file of a set dissolves it", tree(csPair, csEmpty), [][]syncStep{
			{edit("A.cs", csInt)}, {edit("B.cs", csEmpty+"\n// edit\n")},
		}},
		{"a second overload in another part makes a set", tree(csEmpty, csBool), [][]syncStep{
			{edit("A.cs", csInt)}, {edit("B.cs", csBool+"\n// edit\n")}, {drop("A.cs")},
		}},
		{"a part with members of a set leaves the type", tree(csPair, csBool), [][]syncStep{
			{edit("B.cs", strings.Replace(csBool, "class T", "class U", 1))}, {edit("A.cs", csPair+"\n// edit\n")},
		}},
		{"a set of two parts dissolves", tree(csInt, csBool), [][]syncStep{
			{edit("B.cs", csEmpty)}, {edit("A.cs", csInt+"\n// edit\n")},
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
