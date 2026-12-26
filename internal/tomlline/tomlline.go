// Package tomlline reads TOML one line at a time: the lines of a file, the
// path of a table header, the key and the value of a line, and the strings
// and arrays that go over several lines. It is no TOML parser. Its callers
// read or edit a few known keys and leave the rest of the file alone.
package tomlline

import "strings"

// Line is one line of a TOML file's text (excluding its terminating
// "\n", but including any trailing "\r" so a CRLF file's carriage return
// never splits from its line) together with its byte offset in the
// original content.
type Line struct {
	Text   string
	Offset int
}

// BOM is the UTF-8 byte-order mark (U+FEFF, EF BB BF). A Windows-
// authored config.toml commonly opens with one (CR-01, 07-REVIEW.md).
const BOM = "\xef\xbb\xbf"

// Split splits content into lines by "\n" only, recording each
// line's starting byte offset. Unlike strings.Split, a trailing "\n" at
// EOF produces no phantom empty final line — the empty element after a
// final newline is not a line (D-07 interfaces note) — so back-off
// scanning from EOF never mistakes "nothing after the last newline" for
// an extra blank line.
//
// When content's absolute first three bytes are a UTF-8 BOM, that BOM is
// emitted as its own synthetic zero-th "line" (offset 0, the 3 BOM bytes,
// no trailing newline) rather than folded into whatever real line follows
// it (CR-01, 07-REVIEW.md), so a BOM never defeats IsHeader's recognition
// of a header that immediately follows it. The BOM pseudo-line is never
// itself a header, and every other line's offset is unaffected, so a
// caller can slice content by offset. A BOM byte sequence on any later
// line is ordinary line content, never leading whitespace.
func Split(content string) []Line {
	var lines []Line
	offset := 0
	if strings.HasPrefix(content, BOM) {
		lines = append(lines, Line{Text: BOM, Offset: 0})
		offset = len(BOM)
	}
	for {
		idx := strings.IndexByte(content[offset:], '\n')
		if idx == -1 {
			if offset < len(content) {
				lines = append(lines, Line{Text: content[offset:], Offset: offset})
			}
			return lines
		}
		lines = append(lines, Line{Text: content[offset : offset+idx], Offset: offset})
		offset += idx + 1
	}
}

// IsHeader reports whether line, after stripping only leading
// spaces/tabs, begins with "[" — the one predicate that recognizes a
// "[x]" or "[[x]]" table header at any indentation (D-07).
func IsHeader(line string) bool {
	return strings.HasPrefix(strings.TrimLeft(line, " \t"), "[")
}

// StripComment returns line with any trailing "# comment"
// removed, honoring single-line basic ("...") and literal ('...') string
// boundaries so a '#' inside a quoted string is never mistaken for a
// comment start. Only single-quote forms are handled — a header line
// never carries a multi-line triple-quoted (basic or literal) string.
func StripComment(line string) string {
	i := 0
	for i < len(line) {
		switch line[i] {
		case '#':
			return line[:i]
		case '"':
			i = SkipBasic(line, i)
		case '\'':
			i = SkipLiteral(line, i)
		default:
			i++
		}
	}
	return line
}

// SkipBasic returns the index just past the closing '"' of the
// single-line basic string starting at line[start] (line[start] == '"'),
// honoring backslash escapes. If no closing quote is found, it returns
// len(line).
func SkipBasic(line string, start int) int {
	i := start + 1
	for i < len(line) {
		if line[i] == '\\' && i+1 < len(line) {
			i += 2
			continue
		}
		if line[i] == '"' {
			return i + 1
		}
		i++
	}
	return i
}

// SkipLiteral returns the index just past the closing quote of
// the single-line literal string starting at line[start] (line[start] is
// a literal-string quote); literal strings have no escapes. If no
// closing quote is found, it returns len(line).
func SkipLiteral(line string, start int) int {
	i := start + 1
	for i < len(line) && line[i] != '\'' {
		i++
	}
	if i < len(line) {
		return i + 1
	}
	return i
}

// HeaderPath returns the dotted table path named by a header line, with
// or without a trailing comment. It splits on "." outside quotes and
// unquotes and trims each segment, so a quoted (`["a"."b"]`) or spaced
// (`[a . b]`) header has the same path as its bare form `[a.b]`. A plain
// header and an array-of-tables header `[[a.b]]` have the same path too.
func HeaderPath(line string) string {
	trimmed := strings.TrimSpace(StripComment(line))
	trimmed = strings.TrimPrefix(trimmed, "[")
	trimmed = strings.TrimSuffix(trimmed, "]")
	trimmed = strings.TrimPrefix(trimmed, "[")
	trimmed = strings.TrimSuffix(trimmed, "]")
	return strings.Join(splitDotted(strings.TrimSpace(trimmed)), ".")
}

// splitDotted splits a dotted TOML key/table path on "." that
// occurs outside a quoted segment, trimming surrounding spaces and
// unquoting each segment (basic "…" or literal '…'), so a quoted or
// spaced variant of a path normalizes to the same segment list as its
// bare form.
func splitDotted(raw string) []string {
	var segments []string
	var cur strings.Builder
	i := 0
	n := len(raw)
	for i < n {
		switch raw[i] {
		case '.':
			segments = append(segments, strings.TrimSpace(cur.String()))
			cur.Reset()
			i++
		case '"':
			j := SkipBasic(raw, i)
			cur.WriteString(unquoteBasic(raw[i:j]))
			i = j
		case '\'':
			j := SkipLiteral(raw, i)
			cur.WriteString(unquoteLiteral(raw[i:j]))
			i = j
		default:
			cur.WriteByte(raw[i])
			i++
		}
	}
	segments = append(segments, strings.TrimSpace(cur.String()))
	return segments
}

// unquoteBasic strips the surrounding quotes from a single-line
// basic-string token (as returned by SkipBasic) and unescapes
// \" and \\. It leaves every other escape as written.
func unquoteBasic(s string) string {
	s = strings.TrimPrefix(s, `"`)
	s = strings.TrimSuffix(s, `"`)
	s = strings.ReplaceAll(s, `\"`, `"`)
	s = strings.ReplaceAll(s, `\\`, `\`)
	return s
}

// unquoteLiteral strips the surrounding quotes from a single-line
// literal-string token (as returned by SkipLiteral); literal
// strings have no escapes to undo.
func unquoteLiteral(s string) string {
	s = strings.TrimPrefix(s, `'`)
	return strings.TrimSuffix(s, `'`)
}

// KeyValue splits a "key = value" line (after stripping a trailing
// comment) into its normalized dotted key path and raw value text. ok is
// false for a line with no "=" outside a quoted segment, such as a blank
// line or a line of an array, and for an empty key.
func KeyValue(line string) (keyPath, value string, ok bool) {
	trimmed := strings.TrimSpace(StripComment(line))
	i := 0
	for i < len(trimmed) {
		switch trimmed[i] {
		case '=':
			keyText := strings.TrimSpace(trimmed[:i])
			if keyText == "" {
				return "", "", false
			}
			return strings.Join(splitDotted(keyText), "."), strings.TrimSpace(trimmed[i+1:]), true
		case '"':
			i = SkipBasic(trimmed, i)
		case '\'':
			i = SkipLiteral(trimmed, i)
		default:
			i++
		}
	}
	return "", "", false
}

// String returns the text of value, the value side of KeyValue, when it is
// exactly one single-line string in either form. ok is false for each
// other value.
func String(value string) (text string, ok bool) {
	switch {
	case len(value) < 2:
		return "", false
	case value[0] == '"' && value[len(value)-1] == '"' && SkipBasic(value, 0) == len(value):
		return unquoteBasic(value), true
	case value[0] == '\'' && value[len(value)-1] == '\'' && SkipLiteral(value, 0) == len(value):
		return unquoteLiteral(value), true
	}
	return "", false
}

// State tracks, across a run of lines, whether the scanner is
// inside a multi-line basic (triple-double-quoted) or literal
// (triple-single-quoted) string, and the current nesting depth of
// unfinished "[" "{" values (a multi-line array or inline table spanning
// several lines). A line may only be treated as a header when the state
// is neutral on entry to that line (D-07): a "[" or "]" inside either
// construct is never a header.
type State struct {
	inBasicML    bool
	inLiteralML  bool
	bracketDepth int
}

// Neutral reports whether state carries no open multi-line string and no
// unfinished array/inline-table nesting.
func (s State) Neutral() bool {
	return !s.inBasicML && !s.inLiteralML && s.bracketDepth == 0
}

// Scan advances state past line's characters, honoring single- and
// multi-line basic/literal string boundaries and counting "[" "{" / "]"
// "}" outside any string and before a "#" comment. It is called exactly
// once per line, in order, so multi-line string/array state carries
// correctly from one line to the next.
func (s *State) Scan(line string) {
	i := 0
	n := len(line)
	for i < n {
		if s.inBasicML {
			if idx := strings.Index(line[i:], `"""`); idx >= 0 {
				i += idx + 3
				s.inBasicML = false
				continue
			}
			return
		}
		if s.inLiteralML {
			if idx := strings.Index(line[i:], `'''`); idx >= 0 {
				i += idx + 3
				s.inLiteralML = false
				continue
			}
			return
		}
		switch {
		case line[i] == '#':
			return
		case strings.HasPrefix(line[i:], `"""`):
			if idx := strings.Index(line[i+3:], `"""`); idx >= 0 {
				i += 3 + idx + 3
				continue
			}
			s.inBasicML = true
			return
		case strings.HasPrefix(line[i:], `'''`):
			if idx := strings.Index(line[i+3:], `'''`); idx >= 0 {
				i += 3 + idx + 3
				continue
			}
			s.inLiteralML = true
			return
		case line[i] == '"':
			i = SkipBasic(line, i)
		case line[i] == '\'':
			i = SkipLiteral(line, i)
		case line[i] == '[' || line[i] == '{':
			s.bracketDepth++
			i++
		case line[i] == ']' || line[i] == '}':
			if s.bracketDepth > 0 {
				s.bracketDepth--
			}
			i++
		default:
			i++
		}
	}
}
