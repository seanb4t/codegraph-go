package indexer

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"testing"

	"pgregory.net/rapid"
)

func TestFullIndexLine(t *testing.T) {
	above := Stats{TooLargeForSync: &ReparseCount{Reparse: 3000, Total: 4761}}
	if got, want := above.FullIndexLine(), "sync: 3000 of 4761 files to reparse, so a full index ran"; got != want {
		t.Errorf("FullIndexLine = %q, want %q", got, want)
	}
	if got := (Stats{Files: 3, FilesReparsed: 3}).FullIndexLine(); got != "" {
		t.Errorf("FullIndexLine = %q for a run that was not above the limits, want nothing", got)
	}
}

func TestLeavesSplitsOnlyAJoin(t *testing.T) {
	a, b := errors.New("a-text"), errors.New("b-text")
	for _, tc := range []struct {
		name string
		err  error
		want []string
	}{
		{"nil", nil, nil},
		{"one error", a, []string{"a-text"}},
		{"a join", errors.Join(a, b), []string{"a-text", "b-text"}},
		{"nested joins", errors.Join(a, errors.Join(b, errors.New("c-text"))), []string{"a-text", "b-text", "c-text"}},
		{"two errors that fmt.Errorf wraps in one sentence", fmt.Errorf("%w: %w", a, b), []string{"a-text: b-text"}},
		{"one error that wraps another", fmt.Errorf("outer: %w", a), []string{"outer: a-text"}},
		{"a text with a newline", errors.New("a-text\nwarning: forged"), []string{"a-text\nwarning: forged"}},
	} {
		var got []string
		for _, e := range Leaves(tc.err) {
			got = append(got, e.Error())
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s: Leaves = %q, want %q", tc.name, got, tc.want)
		}
	}
}

// TestLeavesReturnsTheLeafTextsOfAnyJoin draws a tree of errors.Join nodes,
// fmt.Errorf wrappers of two errors and plain errors with any text. Leaves
// must return the text of each join leaf, in order, and keep a wrapper or a
// text with a newline whole.
func TestLeavesReturnsTheLeafTextsOfAnyJoin(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		want, err := drawErrorTree(t, 0)
		var got []string
		for _, e := range Leaves(err) {
			got = append(got, e.Error())
		}
		if !slices.Equal(got, want) {
			t.Fatalf("Leaves(%q) = %q, want %q", err.Error(), got, want)
		}
	})
}

// drawErrorTree returns the texts that Leaves must return for an error, and
// that error.
func drawErrorTree(t *rapid.T, depth int) ([]string, error) {
	kind := rapid.IntRange(0, 2).Draw(t, "kind")
	switch {
	case depth >= 3 || kind == 0:
		text := rapid.String().Draw(t, "text")
		return []string{text}, errors.New(text)
	case kind == 1:
		_, a := drawErrorTree(t, depth+1)
		_, b := drawErrorTree(t, depth+1)
		wrapped := fmt.Errorf("%w: %w", a, b)
		return []string{wrapped.Error()}, wrapped
	default:
		var children []error
		var want []string
		for range rapid.IntRange(1, 3).Draw(t, "children") {
			leaves, child := drawErrorTree(t, depth+1)
			children = append(children, child)
			want = append(want, leaves...)
		}
		return want, errors.Join(children...)
	}
}

func TestWarningLines(t *testing.T) {
	stats := Stats{
		PriorGenerationErr: errors.New("prior-err"),
		SweepErr:           errors.Join(errors.New("dir-one"), errors.New("dir-two")),
		AfterReplaceErr:    errors.Join(errors.New("late-one"), errors.New("late-two")),
	}

	if got, want := stats.WarningLines("/store", false), []string{
		"could not read prior coverage generation from /store (prior-err); rebuilding with floor 0",
		"dir-one",
		"dir-two",
		"the new index is in place at /store, but a later step failed: late-one",
		"the new index is in place at /store, but a later step failed: late-two",
	}; !slices.Equal(got, want) {
		t.Errorf("WarningLines = %q, want %q", got, want)
	}

	// A run that failed has no index in place: only the clean-up lines.
	if got, want := stats.WarningLines("/store", true), []string{"dir-one", "dir-two"}; !slices.Equal(got, want) {
		t.Errorf("WarningLines of a failed run = %q, want %q", got, want)
	}

	if got := (Stats{}).WarningLines("/store", false); len(got) != 0 {
		t.Errorf("WarningLines of a clean run = %q, want none", got)
	}
}

// TestJoinWarningsJoinsEveryErrorField checks that JoinWarnings joins each
// error field of Stats, so that a warning field added to Stats reaches the
// callers that collect warnings in one Stats.
func TestJoinWarningsJoinsEveryErrorField(t *testing.T) {
	errorType := reflect.TypeFor[error]()
	var s, o Stats
	s.Files = 7
	sv, ov := reflect.ValueOf(&s).Elem(), reflect.ValueOf(&o).Elem()
	var fields []string
	for i := range sv.NumField() {
		if sv.Type().Field(i).Type != errorType {
			continue
		}
		name := sv.Type().Field(i).Name
		fields = append(fields, name)
		sv.Field(i).Set(reflect.ValueOf(errors.New("own " + name)))
		ov.Field(i).Set(reflect.ValueOf(errors.New("other " + name)))
	}
	if len(fields) == 0 {
		t.Fatal("Stats has no error field")
	}

	got := s.JoinWarnings(o)

	gv := reflect.ValueOf(got)
	for _, name := range fields {
		err, _ := gv.FieldByName(name).Interface().(error)
		own, _ := sv.FieldByName(name).Interface().(error)
		other, _ := ov.FieldByName(name).Interface().(error)
		if !errors.Is(err, own) || !errors.Is(err, other) {
			t.Errorf("JoinWarnings: %s = %v, want both errors joined", name, err)
		}
	}
	if got.Files != 7 {
		t.Errorf("JoinWarnings: Files = %d, want the count of s kept", got.Files)
	}
}
