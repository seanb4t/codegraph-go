package cgo

import (
	"bytes"

	"github.com/seanb4t/codegraph-go/internal/parser"
)

// maxIndentWidths is the largest number of different indentation widths of a
// Python source. The scanner of tree-sitter-python 0.25.0 saves its state in
// 1,024 bytes: 2 bytes, up to 255 open strings and 2 bytes for each open
// block. It checks the room for one byte before it writes two, and more than
// 383 open blocks can end the process. Each open block has a width of its
// own, so the number of widths is never below the number of open blocks.
// Pull request 351 of tree-sitter-python corrects the scanner, and a release
// with it makes this check unnecessary. The largest number among 39,916 real
// files was 105.
const maxIndentWidths = 380

// checkIndents returns parser.ErrTooManyIndents for a source with more than
// maxIndentWidths widths. It reads a width as the scanner does: a space is 1,
// a tab is 8, and a carriage return and a form feed start again at 0. After a
// line that has only a backslash, the scanner adds the width of the next
// line to that of this one, so such a line counts as one more width. A
// comment ends for the scanner at a NUL byte, and what follows starts a
// width, so each NUL byte counts as the end of a line.
func checkIndents(source []byte) error {
	widths, joined := make(map[int]struct{}), 0
	for line := range bytes.FieldsFuncSeq(source, func(r rune) bool { return r == '\n' || r == 0 }) {
		width := 0
	indentation:
		for i, c := range line {
			switch c {
			case ' ':
				width++
			case '\t':
				width += 8
			case '\r', '\f':
				width = 0
			default:
				if c == '\\' && len(bytes.TrimRight(line[i+1:], "\r")) == 0 {
					joined++
				}
				break indentation
			}
		}
		widths[width] = struct{}{}
		if len(widths)+joined > maxIndentWidths {
			return parser.ErrTooManyIndents
		}
	}
	return nil
}
