package javaextract

import (
	"strings"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
)

// declaredType returns what a field node records for the type node t of
// its declaration: the type as written, and the module key where its head
// type resolves. A type past goextract.MaxRecordedTypeLen records nothing.
func (ex *extractor) declaredType(t *tree_sitter.Node) (typ, module string) {
	if t == nil || t.EndByte()-t.StartByte() > goextract.MaxRecordedTypeLen {
		return "", ""
	}
	return t.Utf8Text(ex.src), ex.headTypeModule(t)
}

// headTypeModule returns the module key where the head type of the type
// node t resolves. The head type of `T[]` and of `List<T>` is `T` and
// `List`. A head type that the file imports resolves in the package of
// the import, a head type with a qualifier that is no import in the
// package that the qualifier names, and each other type in the package of
// the file.
func (ex *extractor) headTypeModule(t *tree_sitter.Node) string {
	for t != nil {
		switch t.Kind() {
		case "array_type":
			t = t.ChildByFieldName("element")
		case "generic_type":
			t = t.NamedChild(0)
		case "type_identifier":
			if pkg, ok := ex.result.Imports[t.Utf8Text(ex.src)]; ok {
				return pkg
			}
			return ex.result.ImportPath
		case "scoped_type_identifier":
			text := t.Utf8Text(ex.src)
			qualifier, _, ok := strings.CutLast(text, ".")
			if !ok {
				return ex.result.ImportPath
			}
			qualifier = strings.TrimSpace(qualifier)
			leading, _, _ := strings.Cut(qualifier, ".")
			if pkg, ok := ex.result.Imports[leading]; ok {
				return pkg
			}
			return qualifier
		default:
			return ex.result.ImportPath
		}
	}
	return ex.result.ImportPath
}
