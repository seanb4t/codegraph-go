package extract

import (
	"github.com/seanb4t/codegraph-go/internal/indexer/mainstream/rustextract"
	"github.com/seanb4t/codegraph-go/internal/parser"
	"github.com/seanb4t/codegraph-go/internal/parser/cgo"
)

// init registers Rust as a LanguageSpec (LANG-06, mainstream tier).
func init() {
	Register(LanguageSpec{
		ID:         "rust",
		Extensions: []string{".rs"},
		NewParser: func() (parser.Parser, error) {
			return cgo.NewRustParser()
		},
		Extract: rustextract.Extract,
		ModuleKey: func(descriptor ProjectDescriptor, relPath string) string {
			d, ok := descriptor.(*rustProjectDescriptor)
			if !ok {
				// D-03 path-identity fallback (mirrors Go/Java/C#/Python's
				// own nil-descriptor fallback).
				return relPath
			}
			return d.moduleKey(relPath)
		},
		Descriptor: func(root string) (ProjectDescriptor, error) {
			return newRustDescriptor(root), nil
		},
	})
}
