package nodeid_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/indexer/nodeid"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

const mib = 1 << 20

// TestCountStopsAtTheTextLimit gives an allocator text from each source, up
// to the limit and then one byte more.
func TestCountStopsAtTheTextLimit(t *testing.T) {
	name := strings.Repeat("n", mib)
	limit := nodeid.MaxText / mib
	var r goextract.FileResult
	for source, add := range map[string]func(a *nodeid.Allocator, i int, text string){
		"declarations": func(a *nodeid.Allocator, i int, text string) { a.Declare("field", text, "", uint(i)) },
		"references": func(a *nodeid.Allocator, _ int, text string) {
			r.AddRef(a, goextract.UnresolvedRef{ReceiverType: text})
		},
		"arguments": func(a *nodeid.Allocator, _ int, text string) {
			r.AddRef(a, goextract.UnresolvedRef{ArgTypes: []string{text}})
		},
		"variables": func(a *nodeid.Allocator, i int, text string) {
			goextract.NewTypeEnv(a, nil).Declare(fmt.Sprint("v", i), text)
		},
	} {
		t.Run(source, func(t *testing.T) {
			a := nodeid.NewAllocator(testFile)
			stopped := func(i int, text string) bool {
				err := nodeid.Bounded(func() error { add(a, i, text); return nil })
				if err != nil && !errors.Is(err, nodeid.ErrTooMuchText) {
					t.Fatalf("the error is %v, want ErrTooMuchText", err)
				}
				return err != nil
			}
			// A type of a variable counts when it is longer than 512 bytes.
			for i := range limit - 1 {
				if stopped(i, name) {
					t.Fatalf("stopped after %d MiB, want none before %d", i+1, limit)
				}
			}
			if stopped(limit, name) {
				t.Fatalf("stopped at the limit of %d MiB", limit)
			}
			if !stopped(limit+1, name[:513]) {
				t.Error("no stop above the limit")
			}
		})
	}
}

// TestShortVariableTypesDoNotCount: the table of the fields of a class is
// made again for each method, so a large class has many short types.
func TestShortVariableTypesDoNotCount(t *testing.T) {
	a := nodeid.NewAllocator(testFile)
	typ := strings.Repeat("t", goextract.MaxRecordedTypeLen)
	env := goextract.NewTypeEnv(a, nil)
	if err := nodeid.Bounded(func() error {
		for range nodeid.MaxText/len(typ) + 1 {
			env.Declare("v", typ)
		}
		return nil
	}); err != nil {
		t.Errorf("many short types: %v", err)
	}
}

func TestSignatureKeyStopsAboveTheTextLimit(t *testing.T) {
	params := make([]nodeid.ParamKey, nodeid.MaxText/mib+1)
	for i := range params {
		params[i].Type = strings.Repeat("t", mib)[:mib]
	}
	allocated := testing.AllocsPerRun(1, func() {
		err := nodeid.Bounded(func() error { nodeid.SignatureKey(params); return nil })
		if !errors.Is(err, nodeid.ErrTooMuchText) {
			t.Errorf("the error is %v, want ErrTooMuchText", err)
		}
	})
	if allocated > 10 {
		t.Errorf("SignatureKey made %v allocations before the stop, want a stop before the join", allocated)
	}
}

// TestFinalizeCountsSharedText: a string that two references share counts
// two times, and an id or the path of the file does not count.
func TestFinalizeCountsSharedText(t *testing.T) {
	finalize := func(filePath string, r *goextract.FileResult) error {
		return nodeid.Bounded(func() error { return nodeid.NewAllocator(filePath).Finalize(r) })
	}
	shared := func(n int) *goextract.FileResult {
		r, name := &goextract.FileResult{Imports: map[string]string{}}, strings.Repeat("n", mib-3)
		for i := range n {
			r.Imports[fmt.Sprintf("%03d", i)] = name
		}
		return r
	}
	limit := nodeid.MaxText / mib
	if err := finalize(testFile, shared(limit)); err != nil {
		t.Errorf("text at the limit: %v", err)
	}
	above := shared(limit)
	above.Language = "x"
	if err := finalize(testFile, above); !errors.Is(err, nodeid.ErrTooMuchText) {
		t.Errorf("text above the limit gives the error %v, want ErrTooMuchText", err)
	}

	path := strings.Repeat("p", mib)
	paths := &goextract.FileResult{RelPath: path}
	for range limit {
		paths.Nodes = append(paths.Nodes, goextract.ExtractedNode{Node: &schema.Node{Id: path + ":id", FilePath: path}})
	}
	if err := finalize(path, paths); err != nil {
		t.Errorf("long ids and paths: %v", err)
	}
}

func TestBoundedKeepsOtherPanics(t *testing.T) {
	defer func() {
		if got := recover(); got != "a defect" {
			t.Errorf("recover() = %v, want the panic of the function", got)
		}
	}()
	_ = nodeid.Bounded(func() error { panic("a defect") })
}
