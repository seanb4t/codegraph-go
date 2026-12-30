package cgo

import (
	"errors"
	"strings"
	"testing"

	"github.com/seanb4t/codegraph-go/internal/parser"
)

// TestIndentWidths checks that checkIndents reads a width as the scanner of
// the Python grammar does.
func TestIndentWidths(t *testing.T) {
	// indented gives n lines, each with one more unit of indentation.
	indented := func(n int, unit, end string) string {
		var b strings.Builder
		for i := range n {
			b.WriteString(strings.Repeat(unit, i) + "x" + end)
		}
		return b.String()
	}
	var deepTabs strings.Builder
	for i := range 40 {
		deepTabs.WriteString(strings.Repeat("\t", 43+i) + "x\n")
	}
	for name, tc := range map[string]struct {
		source string
		want   error
	}{
		"no source":                       {"", nil},
		"380 widths":                      {indented(380, " ", "\n"), nil},
		"381 widths":                      {indented(381, " ", "\n"), parser.ErrTooManyIndents},
		"381 widths of tabs":              {indented(381, "\t", "\n"), parser.ErrTooManyIndents},
		"381 widths and no last line end": {strings.TrimSuffix(indented(381, " ", "\n"), "\n"), parser.ErrTooManyIndents},
		"381 widths with \\r\\n":          {indented(381, " ", "\r\n"), parser.ErrTooManyIndents},
		// The 40 tab lines give widths from 344 to 656, all new ones.
		"a tab is no less than eight":    {indented(341, " ", "\n") + deepTabs.String(), parser.ErrTooManyIndents},
		"a tab is eight spaces":          {indented(47, "\t", "\n") + indented(380, " ", "\n"), nil},
		"one width on many lines":        {strings.Repeat("    x\n", 1000), nil},
		"a form feed starts again at 0":  {strings.ReplaceAll(indented(381, " ", "\n"), "x", "\fx"), nil},
		"a return starts again at 0":     {strings.ReplaceAll(indented(381, " ", "\n"), "x", "\rx"), nil},
		"379 widths and a joined line":   {indented(379, " ", "\n") + "\\\n", nil},
		"380 widths and a joined line":   {indented(380, " ", "\n") + "\\\n", parser.ErrTooManyIndents},
		"380 widths and a joined \\r\\n": {indented(380, " ", "\n") + "\\\r\n", parser.ErrTooManyIndents},
		"381 widths after a NUL byte":    {"x\n#\x00" + strings.ReplaceAll(indented(381, " ", "\n"), "\n", "\n#\x00"), parser.ErrTooManyIndents},
		"380 widths after a NUL byte":    {"x\n#\x00" + strings.ReplaceAll(indented(380, " ", "\n"), "\n", "\n#\x00"), nil},
		"a backslash after code":         {indented(380, " ", "\\\n"), nil},
	} {
		if err := checkIndents([]byte(tc.source)); !errors.Is(err, tc.want) {
			t.Errorf("%s: the error is %v, want %v", name, err, tc.want)
		}
	}
}
