package resolve

import (
	"slices"
	"testing"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/indexer/symbols"
)

// TestBindGlobsArguments checks that a call with many arguments of a glob
// type gets one copy of its argument types, and not one for each argument.
func TestBindGlobsArguments(t *testing.T) {
	const args = 1000
	alias := goextract.GlobAlias(0)
	r := goextract.FileResult{
		GlobNames:  map[string]goextract.GlobName{alias: {Else: "mylib::T"}},
		Unresolved: []goextract.UnresolvedRef{{Name: "f", Kind: goextract.RefKindCalls, ArgTypes: slices.Repeat([]string{alias}, args)}},
	}
	view := symbols.NewBuilder().Freeze()
	bound, _ := bindGlobs(view, r)
	if want := slices.Repeat([]string{"mylib::T"}, args); !slices.Equal(bound.Unresolved[0].ArgTypes, want) {
		t.Errorf("the arguments have the types %q, want mylib::T for each", slices.Compact(bound.Unresolved[0].ArgTypes))
	}
	if allocs := testing.AllocsPerRun(5, func() { bindGlobs(view, r) }); allocs >= args {
		t.Errorf("bindGlobs allocates %v times for %d arguments", allocs, args)
	}
}
