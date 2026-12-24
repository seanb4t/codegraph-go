package indexer

import (
	"testing"

	"github.com/seanb4t/codegraph-go/internal/graphstore"
	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/testtree"
)

// TestGoMethodOutsideTheFileOfItsType indexes a type whose method far is
// in another file than the type. Each reader must refer to far, as it
// would with the type and the method in one file.
func TestGoMethodOutsideTheFileOfItsType(t *testing.T) {
	const types = "package m\n\ntype D struct{}\n\ntype E struct{ D }\n"
	for _, tc := range []struct{ name, src, readerKind, edge string }{
		{"a call through a value", "func use(d D) { d.far() }", goextract.KindFunction, goextract.RefKindCalls},
		{"a call through a pointer", "func use(d *D) { d.far() }", goextract.KindFunction, goextract.RefKindCalls},
		{"a call in a method of the type", "func (d D) use() { d.far() }", goextract.KindMethod, goextract.RefKindCalls},
		{"a call through an embedding type", "func use(e E) { e.far() }", goextract.KindFunction, goextract.RefKindCalls},
		{"a call in a method of an embedding type", "func (e E) use() { e.far() }", goextract.KindMethod, goextract.RefKindCalls},
		{"a method value", "func use(d D) func() { return d.far }", goextract.KindFunction, goextract.RefKindReferences},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reader := countReader{"use.go", tc.readerKind, "use"}
			far := "package m\n\nfunc (D) far() {}\n"
			gone := refersToMethodIn(reader, tc.edge, "")
			there := refersToMethodIn(reader, tc.edge, "far.go")
			files := map[string]string{
				"go.mod":   "module example.com/m\n\ngo 1.27\n",
				"types.go": types,
				"far.go":   far,
				"use.go":   "package m\n\n" + tc.src + "\n",
			}
			g, closeGraph := openIndexed(t, files)
			there(t, g)
			closeGraph()
			runInheritSteps(t, files, []inheritStep{
				{"the file of the method goes", map[string]*string{"far.go": nil}, gone},
				{"the file of the method comes back", map[string]*string{"far.go": new(far)}, there},
				{"the file of the type goes", map[string]*string{"types.go": nil}, gone},
				{"the file of the type comes back", map[string]*string{"types.go": new(types)}, there},
				{"the reader changes", map[string]*string{"use.go": new(files["use.go"] + "\n// edited\n")}, there},
			}, nil)
		})
	}
}

// openIndexed indexes files in a new directory and opens the store.
func openIndexed(t *testing.T, files map[string]string) (graphstore.Reader, func()) {
	t.Helper()
	root, storeDir := testtree.Write(t, files), t.TempDir()
	if _, err := Run(root, storeDir, Options{}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	return openSnapshot(t, storeDir)
}
