package indexer

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"pgregory.net/rapid"

	"github.com/seanb4t/codegraph-go/internal/indexer/invariant"
)

// The classes of an inheritTree are C0 to C3, one per file, and the
// readers are R0 and R1.
const (
	inheritClasses = 4
	inheritReaders = 2
)

var (
	inheritLangs  = []string{"py", "ts", "java"}
	inheritFields = []string{"alpha", "beta"}
)

// inheritClass is one class of the model. A class extends only classes of
// a lower number, so the model has no inheritance cycle.
type inheritClass struct {
	Present bool
	Bases   []int
	Fields  []string
}

// inheritReader is a file that reads Field through the class Class.
type inheritReader struct {
	Class int
	Field string
}

// inheritTree is the tree that TestSyncEqualsFreshIndex_Inheritance
// writes to disk. All its files are in one language.
type inheritTree struct {
	Lang    string
	Classes [inheritClasses]inheritClass
	Readers [inheritReaders]inheritReader
}

// drawInheritTree draws a tree in which each class extends the class
// before it, at most one class is absent and one class declares each
// field. A long chain with a gap is the tree in which one edit reaches
// the most unchanged files, and independent draws seldom make one. A
// field that many classes declare hides a missed reader, because a sync
// that adds a name reparses each file that waits for that name.
func drawInheritTree(t *rapid.T) *inheritTree {
	m := &inheritTree{Lang: rapid.SampledFrom(inheritLangs).Draw(t, "lang")}
	// rapid favors the first values, so the classes in the middle of the
	// chain come first. -1 leaves no class absent.
	absent := rapid.SampledFrom([]int{1, 2, 0, 3, -1}).Draw(t, "absent")
	for i := range m.Classes {
		m.Classes[i] = inheritClass{Present: i != absent}
		if i > 0 {
			m.Classes[i].Bases = []int{i - 1}
		}
	}
	for _, f := range inheritFields {
		owner := &m.Classes[rapid.IntRange(0, inheritClasses-1).Draw(t, "owner")]
		owner.Fields = append(owner.Fields, f)
	}
	for i := range m.Readers {
		m.Readers[i] = drawReader(t)
	}
	return m
}

// drawBases draws the base classes of class i: at most two in Python and
// at most one in the other languages.
func (m *inheritTree) drawBases(t *rapid.T, i int) []int {
	if i == 0 {
		return nil
	}
	most := 1
	if m.Lang == "py" {
		most = min(i, 2)
	}
	return rapid.SliceOfNDistinct(rapid.IntRange(0, i-1), 0, most, rapid.ID).Draw(t, "bases")
}

func drawFields(t *rapid.T) []string {
	return rapid.SliceOfNDistinct(rapid.SampledFrom(inheritFields), 0, len(inheritFields), rapid.ID).Draw(t, "fields")
}

func drawReader(t *rapid.T) inheritReader {
	return inheritReader{
		Class: inheritClasses - 1 - rapid.IntRange(0, inheritClasses-1).Draw(t, "depth"),
		Field: rapid.SampledFrom(inheritFields).Draw(t, "field"),
	}
}

// edit draws one edit of the tree and returns its description.
func (m *inheritTree) edit(t *rapid.T) string {
	i := rapid.IntRange(0, inheritClasses-1).Draw(t, "edited")
	c := &m.Classes[i]
	switch rapid.SampledFrom([]string{"restore", "remove", "bases", "fields", "reader"}).Draw(t, "op") {
	case "restore":
		for j := range m.Classes {
			m.Classes[j].Present = true
		}
		return "restore the absent classes"
	case "remove":
		c.Present = false
		return fmt.Sprintf("remove C%d", i)
	case "bases":
		c.Bases = m.drawBases(t, i)
		return fmt.Sprintf("set the bases of C%d to %v", i, c.Bases)
	case "fields":
		c.Fields = drawFields(t)
		return fmt.Sprintf("set the fields of C%d to %v", i, c.Fields)
	}
	r := i % inheritReaders
	m.Readers[r] = drawReader(t)
	return fmt.Sprintf("set R%d to %+v", r, m.Readers[r])
}

// files renders the tree as a map from a path to the text of the file.
func (m *inheritTree) files() map[string]string {
	out := make(map[string]string)
	for i, c := range m.Classes {
		if c.Present {
			name := fmt.Sprintf("C%d", i)
			out[m.path(name)] = m.renderClass(name, c)
		}
	}
	for i, r := range m.Readers {
		name := fmt.Sprintf("R%d", i)
		out[m.path(name)] = m.renderReader(name, r)
	}
	return out
}

func (m *inheritTree) path(name string) string {
	if m.Lang == "java" {
		return "p/" + name + ".java"
	}
	return strings.ToLower(name) + "." + m.Lang
}

func (m *inheritTree) renderClass(name string, c inheritClass) string {
	var b strings.Builder
	bases := make([]string, len(c.Bases))
	for i, base := range c.Bases {
		bases[i] = fmt.Sprintf("C%d", base)
	}
	extends := ""
	if len(bases) > 0 {
		extends = " extends " + bases[0]
	}
	switch m.Lang {
	case "py":
		for _, base := range bases {
			fmt.Fprintf(&b, "from %s import %s\n", strings.ToLower(base), base)
		}
		fmt.Fprintf(&b, "\n\nclass %s(%s):\n    pass\n", name, strings.Join(bases, ", "))
		for _, f := range c.Fields {
			fmt.Fprintf(&b, "    %s = 0\n", f)
		}
	case "ts":
		for _, base := range bases {
			fmt.Fprintf(&b, "import { %s } from './%s';\n", base, strings.ToLower(base))
		}
		fmt.Fprintf(&b, "\nexport class %s%s {\n", name, extends)
		for _, f := range c.Fields {
			fmt.Fprintf(&b, "  %s = 0;\n", f)
		}
		b.WriteString("}\n")
	case "java":
		fmt.Fprintf(&b, "package p;\n\npublic class %s%s {\n", name, extends)
		for _, f := range c.Fields {
			fmt.Fprintf(&b, "    protected int %s;\n", f)
		}
		b.WriteString("}\n")
	}
	return b.String()
}

func (m *inheritTree) renderReader(name string, r inheritReader) string {
	class := fmt.Sprintf("C%d", r.Class)
	switch m.Lang {
	case "py":
		return fmt.Sprintf("from %s import %s\n\n\nclass %s(%s):\n    def use(self):\n        return self.%s\n", strings.ToLower(class), class, name, class, r.Field)
	case "ts":
		return fmt.Sprintf("import { %s } from './%s';\n\nexport function use%s(d: %s) {\n  return d.%s;\n}\n", class, strings.ToLower(class), name, class, r.Field)
	}
	return fmt.Sprintf("package p;\n\npublic class %s {\n    int use(%s d) {\n        return d.%s;\n    }\n}\n", name, class, r.Field)
}

// syncTree makes the tree under root hold files, given that it holds
// written, and returns files.
func syncTree(t *rapid.T, root string, files, written map[string]string) map[string]string {
	for p := range written {
		if _, ok := files[p]; !ok {
			if err := os.Remove(filepath.Join(root, p)); err != nil {
				t.Fatalf("remove %s: %v", p, err)
			}
		}
	}
	for p, src := range files {
		if prev, ok := written[p]; !ok || prev != src {
			writeFile(t, filepath.Join(root, p), src)
		}
	}
	return files
}

// TestSyncEqualsFreshIndex_Inheritance is TestSyncEqualsFreshIndex for a
// tree of classes that inherit fields from each other, and of files that
// read those fields through a subclass (INDX-03, INDX-04). An edit of one
// class can change what an unchanged reader refers to, over any number of
// unchanged classes between them.
func TestSyncEqualsFreshIndex_Inheritance(t *testing.T) {
	base := t.TempDir()
	rapid.Check(t, func(t *rapid.T) {
		dir, root, _ := newPropRun(t, base)
		storeDir := filepath.Join(dir, "store")
		m := drawInheritTree(t)
		written := syncTree(t, root, m.files(), nil)
		if _, err := Run(root, storeDir, Options{}); err != nil {
			t.Fatalf("Run: %v", err)
		}
		for i := range rapid.IntRange(1, 4).Draw(t, "steps") {
			desc := m.edit(t)
			t.Logf("step %d: %s", i+1, desc)
			written = syncTree(t, root, m.files(), written)
			if _, err := Sync(root, storeDir, Options{}); err != nil {
				t.Fatalf("Sync after %q: %v", desc, err)
			}
			checkStore(t, storeDir, len(written))
			// A later edit can repair an edge that this sync missed, so
			// each step has its own fresh index.
			freshDir := filepath.Join(dir, fmt.Sprintf("fresh%d", i))
			if _, err := Run(root, freshDir, Options{}); err != nil {
				t.Fatalf("Run (fresh): %v", err)
			}
			requireEqualStores(t, storeDir, freshDir, written)
		}
	})
}

// requireEqualStores fails, and logs the files of the tree, unless the
// synced store at storeDir equals the fresh one at freshDir.
func requireEqualStores(t *rapid.T, storeDir, freshDir string, files map[string]string) {
	synced, closeSynced := openRapidSnapshot(t, storeDir)
	defer closeSynced()
	fresh, closeFresh := openRapidSnapshot(t, freshDir)
	defer closeFresh()
	if err := invariant.Equal(synced, fresh); err != nil {
		for _, p := range slices.Sorted(maps.Keys(files)) {
			t.Logf("%s:\n%s", p, files[p])
		}
		t.Fatalf("the synced store differs from a fresh index (first store: synced):\n%v", err)
	}
}
