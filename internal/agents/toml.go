package agents

import (
	"errors"
	"fmt"
	"strings"

	"github.com/seanb4t/codegraph-go/internal/tomlline"
)

// spliceTOMLTable and stripTOMLTable are a hand-rolled, ~100-line TOML
// single-table-block editor that uses the same per-agent TOML-splicing
// behavior the marker contract defines
// (D-05a): a full TOML parser/serializer dependency is unjustified for
// editing exactly one dotted-key table ("~50KB dependency for ~6 lines of
// output") — a minimal text-splice strategy instead of reaching for a
// general TOML library (minimal-deps constraint). This file is used only
// by Codex's config.toml edit.

// spliceTOMLTable returns content with the "[tableName]" block replaced
// (or, if absent, appended) so it contains exactly header + bodyLines,
// preserving every other byte of content verbatim (T-06-03-01). When the
// table is already present with byte-identical body, content is returned
// unchanged (D-07 idempotency). CRLF content stays CRLF (tomlLineEnding).
// When tomlTableConflict reports an existing definition of tableName that
// cannot be safely edited, content is returned completely unchanged and
// the conflict error is discarded by the caller (spliceTOMLTable itself
// never returns an error — callers needing to surface the conflict call
// tomlTableConflict directly, per D-07's "refused, not duplicated" rule).
func spliceTOMLTable(content, tableName string, bodyLines []string) string {
	if tomlTableConflict(content, tableName) != nil {
		return content
	}

	ending := tomlLineEnding(content)
	var block strings.Builder
	block.WriteString("[" + tableName + "]" + ending)
	for _, line := range bodyLines {
		block.WriteString(line)
		block.WriteString(ending)
	}
	newBlock := block.String()

	start, end, found := findTOMLTableRange(content, tableName)
	if !found {
		trimmed := strings.TrimRight(content, "\r\n")
		if trimmed == "" {
			return newBlock
		}
		return trimmed + ending + ending + newBlock
	}

	if content[start:end] == newBlock {
		return content
	}
	return content[:start] + newBlock + content[end:]
}

// stripTOMLTable removes the "[tableName]" block (header through the next
// top-level "[...]" header or EOF) from content, restoring the file to its
// exact pre-splice bytes when applied after spliceTOMLTable (D-07/D-08). A
// missing table is a no-op — content is returned unchanged. CRLF content
// stays CRLF (tomlLineEnding). A conflicting definition of tableName
// (tomlTableConflict) also leaves content completely unchanged. A leading
// UTF-8 BOM with no other surviving content before or after the stripped
// table is dropped along with it (WR-03, 07-REVIEW-FIX.md pass 2) — see the
// beforeIsEmptyOrBOMOnly comment below. A BOM is still preserved byte for
// byte whenever real content survives either side (CR-01).
func stripTOMLTable(content, tableName string) string {
	if tomlTableConflict(content, tableName) != nil {
		return content
	}

	start, end, found := findTOMLTableRange(content, tableName)
	if !found {
		return content
	}

	ending := tomlLineEnding(content)
	before := strings.TrimRight(content[:start], "\r\n")
	after := strings.TrimLeft(content[end:], "\r\n")

	// A leading BOM with nothing else surviving on either side is
	// "effectively empty": once codegraph's table — the BOM'd file's only
	// real content — is gone, the BOM has no downstream reader left to
	// preserve it for, so it is dropped along with the rest rather than
	// left behind as a permanent BOM-plus-newline stub file. This keeps
	// stripTOMLTable's "" return the single "file is now empty" sentinel
	// every caller (today, only codexTarget.Uninstall) keys its
	// keep-clean removal off of, instead of every caller having to
	// separately special-case a BOM-only residual.
	beforeIsEmptyOrBOMOnly := before == "" || before == tomlline.BOM

	switch {
	case beforeIsEmptyOrBOMOnly && after == "":
		return ""
	case before == "":
		if !strings.HasSuffix(after, ending) {
			return after + ending
		}
		return after
	case after == "":
		return before + ending
	default:
		return before + ending + ending + after
	}
}

// findTOMLTableRange locates the byte range [start, end) of the
// "[tableName]" block within content: start is the byte offset of the
// "[tableName]" header line itself. end is the byte offset of the first
// following table header (at ANY indentation) whose dotted path is
// neither tableName itself nor prefixed by "tableName." (codegraph's own
// subtables stay inside its range), backed off to the start of the
// contiguous run of blank/comment-only lines immediately preceding that
// header — so a comment or blank run sitting just above the next table
// stays with what follows, never with codegraph's own block (D-07,
// CODEX-02's "comments preserved"). With no such following header, the
// same back-off applies from EOF. A "[" or "]" inside a multi-line
// basic/literal string or an unfinished multi-line array/inline table is
// never mistaken for a header (D-07). found is false if no line, with
// surrounding whitespace and any trailing "# comment" removed, is
// exactly "[tableName]".
func findTOMLTableRange(content, tableName string) (start, end int, found bool) {
	header := "[" + tableName + "]"
	subtablePrefix := tableName + "."
	lines := tomlline.Split(content)

	var state tomlline.State
	headerIdx := -1
	for i, ln := range lines {
		isHeader := state.Neutral() && tomlline.IsHeader(ln.Text)
		if isHeader && strings.TrimSpace(tomlline.StripComment(ln.Text)) == header {
			headerIdx = i
			start = ln.Offset
			state.Scan(ln.Text)
			break
		}
		state.Scan(ln.Text)
	}
	if headerIdx == -1 {
		return 0, 0, false
	}

	endIdx := -1
	for i := headerIdx + 1; i < len(lines); i++ {
		ln := lines[i]
		isHeader := state.Neutral() && tomlline.IsHeader(ln.Text)
		if isHeader {
			path := tomlHeaderPath(ln.Text)
			if path != tableName && !strings.HasPrefix(path, subtablePrefix) {
				endIdx = i
				break
			}
		}
		state.Scan(ln.Text)
	}

	var endOffset int
	if endIdx == -1 {
		endOffset = len(content)
	} else {
		endOffset = lines[endIdx].Offset
	}
	backoff := endIdx
	if backoff == -1 {
		backoff = len(lines)
	}
	for backoff-1 > headerIdx && isTOMLBlankOrCommentLine(lines[backoff-1].Text) {
		backoff--
		endOffset = lines[backoff].Offset
	}
	return start, endOffset, true
}

// isTOMLBlankOrCommentLine reports whether line, trimmed of surrounding
// whitespace, is empty or starts with "#" — used to back a table's range
// end off before the contiguous run of blank/comment lines that precede
// the next header, so that run stays with what follows (D-07).
func isTOMLBlankOrCommentLine(line string) bool {
	trimmed := strings.TrimSpace(line)
	return trimmed == "" || strings.HasPrefix(trimmed, "#")
}

// tomlHeaderPath returns the dotted table path named by a header line
// (line must satisfy tomlline.IsHeader): any trailing "# comment" and
// surrounding whitespace are removed, then one layer of "[" "]" is
// unwrapped for a plain header and two layers for an array-of-tables
// "[[...]]" header, so both forms compare on the same dotted text.
func tomlHeaderPath(line string) string {
	trimmed := strings.TrimSpace(tomlline.StripComment(line))
	trimmed = strings.TrimPrefix(trimmed, "[")
	trimmed = strings.TrimSuffix(trimmed, "]")
	trimmed = strings.TrimPrefix(trimmed, "[")
	trimmed = strings.TrimSuffix(trimmed, "]")
	return strings.TrimSpace(trimmed)
}

// tomlLineEnding returns "\r\n" when content contains at least one CRLF
// line ending, else "\n" (D-07: a CRLF file must round-trip byte for
// byte through splice/strip).
func tomlLineEnding(content string) string {
	if strings.Contains(content, "\r\n") {
		return "\r\n"
	}
	return "\n"
}

// errTOMLTableConflict is wrapped by tomlTableConflict's returned error
// whenever content already defines tableName in a shape
// spliceTOMLTable/stripTOMLTable cannot safely edit (D-07).
var errTOMLTableConflict = errors.New("codegraph's TOML table conflicts with an existing entry")

// tomlTableConflict scans content for any existing definition of
// tableName that spliceTOMLTable/stripTOMLTable cannot safely edit: a
// quoted or spaced variant of codegraph's own header, a duplicate exact
// header, an "[[...]]" array-of-tables header naming the same path, an
// inline table or dotted key assigning into the same path from a
// different table, or one of codegraph's own subtable headers detached
// from its main header's contiguous range (D-07). On any conflict it
// returns a non-nil error wrapping errTOMLTableConflict naming the
// 1-based line; spliceTOMLTable/stripTOMLTable both leave content
// completely unchanged in that case, never producing a duplicate key.
func tomlTableConflict(content, tableName string) error {
	subtablePrefix := tableName + "."
	exactHeader := "[" + tableName + "]"
	lines := tomlline.Split(content)

	rangeStart, rangeEnd, rangeFound := 0, 0, false
	if s, e, found := findTOMLTableRange(content, tableName); found {
		rangeStart, rangeEnd, rangeFound = s, e, true
	}

	var state tomlline.State
	currentTablePath := ""
	exactHeaderCount := 0

	for _, ln := range lines {
		if !state.Neutral() {
			state.Scan(ln.Text)
			continue
		}

		if tomlline.IsHeader(ln.Text) {
			raw := strings.TrimSpace(tomlline.StripComment(ln.Text))
			isArrayHeader := strings.HasPrefix(raw, "[[") && strings.HasSuffix(raw, "]]")
			path := tomlline.HeaderPath(ln.Text)

			switch {
			case isArrayHeader:
				if path == tableName || strings.HasPrefix(path, subtablePrefix) {
					return tomlConflictError(lines, ln)
				}
			case path == tableName:
				exactHeaderCount++
				if raw != exactHeader || exactHeaderCount > 1 {
					return tomlConflictError(lines, ln)
				}
			case strings.HasPrefix(path, subtablePrefix):
				inOwnRange := rangeFound && ln.Offset >= rangeStart && ln.Offset < rangeEnd
				if !inOwnRange {
					return tomlConflictError(lines, ln)
				}
			}
			currentTablePath = path
			state.Scan(ln.Text)
			continue
		}

		if keyPath, _, ok := tomlline.KeyValue(ln.Text); ok {
			effective := keyPath
			if currentTablePath != "" {
				effective = currentTablePath + "." + keyPath
			}
			ownTable := currentTablePath == tableName || strings.HasPrefix(currentTablePath, subtablePrefix)
			if !ownTable && (effective == tableName || strings.HasPrefix(effective, subtablePrefix)) {
				return tomlConflictError(lines, ln)
			}
		}
		state.Scan(ln.Text)
	}
	return nil
}

// tomlConflictError builds the errTOMLTableConflict-wrapping error for
// the conflicting line ln, naming its 1-based line number.
func tomlConflictError(lines []tomlline.Line, ln tomlline.Line) error {
	lineNo := 0
	for i, l := range lines {
		if l.Offset == ln.Offset {
			lineNo = i + 1
			break
		}
	}
	return fmt.Errorf("%w: line %d: %q", errTOMLTableConflict, lineNo, strings.TrimRight(ln.Text, "\r"))
}

// tomlBoolLiteral reports whether s (already trimmed of surrounding
// whitespace by the caller) is exactly the bare TOML boolean literal
// "true" or "false" — any other value (a quoted string, a number, an
// array, an inline table) is reported not-a-bool, never guessed.
func tomlBoolLiteral(s string) (value, ok bool) {
	switch strings.TrimSpace(s) {
	case "true":
		return true, true
	case "false":
		return false, true
	default:
		return false, false
	}
}

// splitTOMLInlineTableEntries splits the text between an inline table's "{"
// and "}" on "," that occurs outside a quoted segment — used only to
// recover a single "key = value" member for tomlInlineTableBoolValue below;
// it does not need to handle nested inline tables or arrays, since D-18's
// only inline-table shape is a flat `table = { key = value, ... }` on one
// line.
func splitTOMLInlineTableEntries(s string) []string {
	var entries []string
	var cur strings.Builder
	i := 0
	for i < len(s) {
		switch s[i] {
		case ',':
			entries = append(entries, cur.String())
			cur.Reset()
			i++
		case '"':
			j := tomlline.SkipBasic(s, i)
			cur.WriteString(s[i:j])
			i = j
		case '\'':
			j := tomlline.SkipLiteral(s, i)
			cur.WriteString(s[i:j])
			i = j
		default:
			cur.WriteByte(s[i])
			i++
		}
	}
	entries = append(entries, cur.String())
	return entries
}

// tomlInlineTableBoolValue reports the boolean value of key within raw, a
// single-line inline-table value text (e.g. "{ hooks = false }"). Returns
// ok=false when raw is not an inline table, or key is absent or not a bare
// boolean literal inside it.
func tomlInlineTableBoolValue(raw, key string) (value, ok bool) {
	trimmed := strings.TrimSpace(raw)
	if !strings.HasPrefix(trimmed, "{") || !strings.HasSuffix(trimmed, "}") {
		return false, false
	}
	inner := trimmed[1 : len(trimmed)-1]
	for _, part := range splitTOMLInlineTableEntries(inner) {
		kp, v, kvOK := tomlline.KeyValue(part)
		if !kvOK || kp != key {
			continue
		}
		return tomlBoolLiteral(v)
	}
	return false, false
}

// tomlBoolSetting reports the boolean value of table.key within content,
// recognizing three equivalent syntactic forms (D-18, used by
// codexHooksExplicitlyDisabled to read `[features] hooks` /
// `features.hooks` / `codex_hooks` from a Codex config.toml):
//
//   - a plain `key = true|false` line inside `[table]` (at any indentation,
//     any header form findTOMLTableRange itself already accepts);
//   - a root dotted `table.key = true|false` line OUTSIDE any table (Codex's
//     config.toml has no notion of "root table" beyond top-of-file, so this
//     form is only recognized before the first `[...]` header is seen);
//   - a single-line inline `table = { ... key = true|false ... }` value.
//
// Any other shape — a non-boolean literal, the key inside an unrelated
// table, or text inside a multi-line string/array (tomlline.State) — is
// reported unset (value=false, set=false), never guessed. The last matching
// occurrence in content wins, mirroring TOML's own "last key assignment
// wins" semantics for a file that (invalidly, but not this function's job to
// reject) repeats a key.
func tomlBoolSetting(content, table, key string) (value, set bool) {
	lines := tomlline.Split(content)
	var state tomlline.State
	currentTablePath := ""

	for _, ln := range lines {
		if !state.Neutral() {
			state.Scan(ln.Text)
			continue
		}

		if tomlline.IsHeader(ln.Text) {
			currentTablePath = tomlline.HeaderPath(ln.Text)
			state.Scan(ln.Text)
			continue
		}

		keyPath, kv, ok := tomlline.KeyValue(ln.Text)
		if ok {
			switch {
			case currentTablePath == table && keyPath == key:
				if b, isBool := tomlBoolLiteral(kv); isBool {
					value, set = b, true
				}
			case currentTablePath == "" && keyPath == table+"."+key:
				if b, isBool := tomlBoolLiteral(kv); isBool {
					value, set = b, true
				}
			case currentTablePath == "" && keyPath == table:
				if b, isBool := tomlInlineTableBoolValue(kv, key); isBool {
					value, set = b, true
				}
			}
		}

		state.Scan(ln.Text)
	}
	return value, set
}

// tomlString renders s as a TOML basic string, escaping backslashes and
// double quotes (the two characters that would otherwise break out of the
// quoted form) — matters on Windows where ExecPath contains backslashes.
func tomlString(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '\\':
			b.WriteString(`\\`)
		case '"':
			b.WriteString(`\"`)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// tomlStringArray renders items as a TOML array of basic strings, e.g.
// ["serve", "--mcp"].
func tomlStringArray(items []string) string {
	var b strings.Builder
	b.WriteByte('[')
	for i, item := range items {
		if i > 0 {
			b.WriteString(", ")
		}
		b.WriteString(tomlString(item))
	}
	b.WriteByte(']')
	return b.String()
}
