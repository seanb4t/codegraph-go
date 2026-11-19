package indexer

import (
	"errors"
	"fmt"
	"slices"
	"testing"
)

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
