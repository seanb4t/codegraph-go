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

// TestCountStopsAtTheLimit gives an allocator text from each source, up
// to the limit and then 513 bytes more. A type of a variable counts when it
// is longer than 512 bytes.
func TestCountStopsAtTheLimit(t *testing.T) {
	limit := nodeid.MaxSize / mib
	var r goextract.FileResult
	for source, tc := range map[string]struct {
		// fixed is what one call counts besides the text.
		fixed int
		add   func(a *nodeid.Allocator, i int, text string)
	}{
		"declarations": {nodeid.RecordSize + len(testFile), func(a *nodeid.Allocator, i int, text string) { a.Declare("field", text, "", uint(i)) }},
		"references": {nodeid.RecordSize, func(a *nodeid.Allocator, _ int, text string) {
			r.AddRef(a, goextract.UnresolvedRef{ReceiverType: text})
		}},
		"values": {nodeid.RecordSize, func(a *nodeid.Allocator, _ int, text string) {
			r.AddRef(a, goextract.UnresolvedRef{Value: &goextract.ValueRef{ReceiverType: text}})
		}},
		"arguments": {nodeid.ArgumentSize, func(a *nodeid.Allocator, _ int, text string) {
			new(goextract.CallArgs).AddType(a, text)
		}},
		"variables": {0, func(a *nodeid.Allocator, i int, text string) {
			goextract.NewTypeEnv(a, nil).Declare(fmt.Sprint("v", i), text)
		}},
	} {
		t.Run(source, func(t *testing.T) {
			name := strings.Repeat("n", mib-tc.fixed)
			a := nodeid.NewAllocator(testFile)
			stopped := func(i int, text string) bool {
				err := nodeid.Bounded(func() error { tc.add(a, i, text); return nil })
				if err != nil && !errors.Is(err, nodeid.ErrTooLarge) {
					t.Fatalf("the error is %v, want ErrTooLarge", err)
				}
				return err != nil
			}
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
		for range nodeid.MaxSize/len(typ) + 1 {
			env.Declare("v", typ)
		}
		return nil
	}); err != nil {
		t.Errorf("many short types: %v", err)
	}
}

// TestSignatureKeyStopsAboveTheLimit: many parameters can share one long
// type. A key of a stored node never stops, because no extraction runs.
func TestSignatureKeyStopsAboveTheLimit(t *testing.T) {
	params := make([]goextract.Param, nodeid.MaxSize/mib+1)
	for i := range params {
		params[i].Type = strings.Repeat("t", mib)
	}
	allocated := testing.AllocsPerRun(1, func() {
		err := nodeid.Bounded(func() error { goextract.SignatureKeyOf(params); return nil })
		if !errors.Is(err, nodeid.ErrTooLarge) {
			t.Errorf("the error is %v, want ErrTooLarge", err)
		}
	})
	if allocated > 10 {
		t.Errorf("SignatureKeyOf made %v allocations before the stop, want a stop before the join", allocated)
	}
	node := &schema.Node{Kind: goextract.KindFunction, Params: goextract.SchemaParams(params)}
	if key := goextract.SignatureKeyOfNode(node); len(key) < nodeid.MaxSize {
		t.Errorf("the key of a stored node has %d bytes, want the whole key", len(key))
	}
}

// TestShortRecordsCount: a reference, an unknown write and an argument count
// with no text, in the extraction and in Finalize.
func TestShortRecordsCount(t *testing.T) {
	const most = nodeid.MaxSize / nodeid.RecordSize
	for name, add := range map[string]func(r *goextract.FileResult, a *nodeid.Allocator){
		"references": func(r *goextract.FileResult, a *nodeid.Allocator) { r.AddRef(a, goextract.UnresolvedRef{}) },
		"unknown writes": func(r *goextract.FileResult, a *nodeid.Allocator) {
			goextract.BindInitializer(r, a, "", "", 0, false, false, false)
		},
	} {
		t.Run(name, func(t *testing.T) {
			a, added := nodeid.NewAllocator(testFile), 0
			err := nodeid.Bounded(func() error {
				for range most + 1 {
					var r goextract.FileResult
					add(&r, a)
					added++
				}
				return nil
			})
			if !errors.Is(err, nodeid.ErrTooLarge) || added != most {
				t.Errorf("%d records and the error %v, want ErrTooLarge after %d", added, err, most)
			}
		})
	}
	const records = most / 2
	const room = nodeid.MaxSize - records*nodeid.RecordSize - nodeid.ArgumentSize
	for size, want := range map[int]error{room: nil, room + 1: nodeid.ErrTooLarge} {
		a := nodeid.NewAllocator(testFile)
		new(goextract.CallArgs).AddType(a, "")
		for range records {
			a.AddRecord(0)
		}
		r := &goextract.FileResult{Language: strings.Repeat("n", size)}
		if err := nodeid.Bounded(func() error { return a.Finalize(r) }); !errors.Is(err, want) {
			t.Errorf("%d records, an argument and %d bytes of text give the error %v, want %v", records, size, err, want)
		}
	}
}

// TestFinalizeCountsWhatTheResultDoesNotHold: a long type of a variable and
// the text of the result add up to one size.
func TestFinalizeCountsWhatTheResultDoesNotHold(t *testing.T) {
	const half = nodeid.MaxSize / 2
	for size, want := range map[int]error{half: nil, half + 1: nodeid.ErrTooLarge} {
		a := nodeid.NewAllocator(testFile)
		goextract.NewTypeEnv(a, nil).Declare("v", strings.Repeat("t", half))
		r := &goextract.FileResult{Language: strings.Repeat("n", size)}
		if err := nodeid.Bounded(func() error { return a.Finalize(r) }); !errors.Is(err, want) {
			t.Errorf("a type of %d bytes and %d bytes of text give the error %v, want %v", half, size, err, want)
		}
	}
}

// TestFinalizeCountsSharedText: a string that two references share counts
// two times. The path counts for each node, and an id does not count.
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
	limit := nodeid.MaxSize / mib
	if err := finalize(testFile, shared(limit)); err != nil {
		t.Errorf("text at the limit: %v", err)
	}
	above := shared(limit)
	above.Language = "x"
	if err := finalize(testFile, above); !errors.Is(err, nodeid.ErrTooLarge) {
		t.Errorf("text above the limit gives the error %v, want ErrTooLarge", err)
	}

	long := strings.Repeat("p", mib)
	for _, tc := range []struct {
		name string
		node *schema.Node
		want error
	}{
		{"ids", &schema.Node{Id: long}, nil},
		{"paths", &schema.Node{FilePath: long}, nodeid.ErrTooLarge},
	} {
		var r goextract.FileResult
		for range limit + 1 {
			r.Nodes = append(r.Nodes, goextract.ExtractedNode{Node: tc.node})
		}
		if err := finalize(testFile, &r); !errors.Is(err, tc.want) {
			t.Errorf("long %s give the error %v, want %v", tc.name, err, tc.want)
		}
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
