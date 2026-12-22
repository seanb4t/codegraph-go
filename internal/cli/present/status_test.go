package present

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/seanb4t/codegraph-go/internal/gitmeta"
	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/query"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

// stripANSI is defined in ansistrip_test.go — the one shared ANSI
// stripper every renderer contract test in this package reuses.

func fixtureStatusResult() query.StatusResult {
	return query.StatusResult{
		FileCount:   1234,
		NodeCount:   5678,
		EdgeCount:   9,
		DbSizeBytes: 2 * 1024 * 1024,
		Backend:     "pebble",
		NodesByKind: map[string]int64{
			"function": 10,
			"class":    2,
		},
		FilesByLanguage: map[string]int64{
			"go":     3,
			"python": 1,
		},
		// Deliberately asymmetric, including an explicit zero (D-04's
		// "measured zero" case) — exercises both the ordering tiebreak
		// and zero-row rendering.
		EdgesByKind: map[string]int64{
			goextract.RefKindCalls:      5,
			goextract.RefKindImports:    2,
			goextract.EdgeKindOverrides: 0,
		},
	}
}

// TestRenderStatus_ContainsANSI proves the pretty branch styled
// something — output must contain a raw ANSI escape byte sequence.
func TestRenderStatus_ContainsANSI(t *testing.T) {
	var buf bytes.Buffer
	if err := RenderStatus(fixtureStatusResult(), "/tmp/proj", NewPalette(true), &buf); err != nil {
		t.Fatalf("RenderStatus: %v", err)
	}
	if !bytes.Contains(buf.Bytes(), []byte("\x1b[")) {
		t.Errorf("expected an ANSI escape sequence in output, got:\n%s", buf.String())
	}
}

// TestRenderStatus_SectionOrder asserts, ANSI-stripped, the same section
// headers appear in the same order as query.RenderStatusText.
func TestRenderStatus_SectionOrder(t *testing.T) {
	var buf bytes.Buffer
	if err := RenderStatus(fixtureStatusResult(), "/tmp/proj", NewPalette(true), &buf); err != nil {
		t.Fatalf("RenderStatus: %v", err)
	}
	stripped := stripANSI(buf.String())

	sections := []string{"CodeGraph Status", "Index Statistics", "Nodes by Kind:", "Edges by Kind:", "Files by Language:"}
	last := -1
	for _, section := range sections {
		idx := strings.Index(stripped, section)
		if idx < 0 {
			t.Fatalf("missing section %q in ANSI-stripped output:\n%s", section, stripped)
		}
		if idx <= last {
			t.Fatalf("section %q out of order in ANSI-stripped output:\n%s", section, stripped)
		}
		last = idx
	}
}

// TestRenderStatus_NumericFormatting asserts numeric counts from the
// fixture appear, formatted identically to the plain renderer (thousands
// grouping preserved).
func TestRenderStatus_NumericFormatting(t *testing.T) {
	r := fixtureStatusResult()
	var buf bytes.Buffer
	if err := RenderStatus(r, "/tmp/proj", NewPalette(true), &buf); err != nil {
		t.Fatalf("RenderStatus: %v", err)
	}
	stripped := stripANSI(buf.String())

	for _, want := range []string{formatNumber(r.FileCount), formatNumber(r.NodeCount), formatNumber(r.EdgeCount)} {
		if !strings.Contains(stripped, want) {
			t.Errorf("expected %q in ANSI-stripped output:\n%s", want, stripped)
		}
	}
}

// TestRenderStatus_WorktreeWarning asserts a WorktreeMismatch warning
// appears — the same shape as the plain path.
func TestRenderStatus_WorktreeWarning(t *testing.T) {
	r := fixtureStatusResult()
	r.WorktreeMismatch = &gitmeta.Mismatch{WorktreeRoot: "/a/main", IndexRoot: "/a/main/.claude/worktrees/probe"}
	var buf bytes.Buffer
	if err := RenderStatus(r, "/tmp/proj", NewPalette(true), &buf); err != nil {
		t.Fatalf("RenderStatus: %v", err)
	}
	stripped := stripANSI(buf.String())

	warning := r.WorktreeMismatch.Warning()
	if warning == "" {
		t.Fatal("fixture WorktreeMismatch.Warning() unexpectedly empty — test setup is broken")
	}
	if !strings.Contains(stripped, warning) {
		t.Errorf("expected worktree warning %q in ANSI-stripped output:\n%s", warning, stripped)
	}
}

// TestRenderStatus_SanitizesControlChars proves projectPath and the two
// WorktreeMismatch path fields (both of which embed host filesystem paths)
// are passed through sanitizeControl before reaching the pretty sink
// (WR-01) — mirroring sanitize_test.go's ESC/control-byte fixtures. Note
// RenderStatus's own lipgloss styling (the palette's Header/Label roles)
// legitimately emits many unrelated ESC sequences, so this test
// checks for absence of the SPECIFIC injected escape sequences rather than
// absence of ESC bytes generally. The warning's own literal newlines (from
// Warning()'s message template, not attacker-controlled) must survive —
// only the ESC/BEL bytes injected via the path fields are stripped.
func TestRenderStatus_SanitizesControlChars(t *testing.T) {
	r := fixtureStatusResult()
	r.WorktreeMismatch = &gitmeta.Mismatch{
		WorktreeRoot: "/a/main\x1b[31m",
		IndexRoot:    "/a/main/.claude/worktrees/probe\x07",
	}
	dirtyPath := "/tmp/proj\x1b]0;pwned\x07"

	var buf bytes.Buffer
	if err := RenderStatus(r, dirtyPath, NewPalette(true), &buf); err != nil {
		t.Fatalf("RenderStatus: %v", err)
	}
	out := buf.String()

	for _, forbiddenSeq := range []string{"\x1b[31m", "\x1b]0;pwned\x07"} {
		if strings.Contains(out, forbiddenSeq) {
			t.Errorf("expected injected escape sequence %q to be stripped from output, got:\n%q", forbiddenSeq, out)
		}
	}
	if !strings.Contains(out, "/a/main") || !strings.Contains(out, "/a/main/.claude/worktrees/probe") {
		t.Errorf("expected sanitized worktree paths to survive in output, got:\n%q", out)
	}
	if !strings.Contains(out, "\n  Index from: /a/main/.claude/worktrees/probe\n") {
		t.Errorf("expected the warning's own literal newlines to survive sanitization, got:\n%q", out)
	}
	if !strings.Contains(out, "/tmp/proj") {
		t.Errorf("expected sanitized projectPath to survive in output, got:\n%q", out)
	}
}

// TestRenderStatus_EdgesByKindSection asserts RenderStatus's styled
// output carries an "Edges by Kind:" section (structural chrome only,
// v0.11.0 Phase 1 D-01/D-04) including the fixture's explicit zero row —
// a dense StatusResult renders explicit zeros on the TTY path just as it
// does on the piped path.
func TestRenderStatus_EdgesByKindSection(t *testing.T) {
	var buf bytes.Buffer
	if err := RenderStatus(fixtureStatusResult(), "/tmp/proj", NewPalette(true), &buf); err != nil {
		t.Fatalf("RenderStatus: %v", err)
	}
	stripped := stripANSI(buf.String())

	if !strings.Contains(stripped, "Edges by Kind:") {
		t.Fatalf("expected an %q section in ANSI-stripped output:\n%s", "Edges by Kind:", stripped)
	}
	for _, wantKey := range []string{goextract.RefKindCalls, goextract.RefKindImports, goextract.EdgeKindOverrides} {
		if !strings.Contains(stripped, wantKey) {
			t.Errorf("expected edge-kind row %q in ANSI-stripped output:\n%s", wantKey, stripped)
		}
	}
	wantZeroRow := "  " + goextract.EdgeKindOverrides + strings.Repeat(" ", breakdownKeyWidth-len(goextract.EdgeKindOverrides)) + " 0"
	if !strings.Contains(stripped, wantZeroRow) {
		t.Errorf("expected the explicit-zero row %q in ANSI-stripped output:\n%s", wantZeroRow, stripped)
	}
}

// TestRenderStatus_MatchesPipedSectionOrder renders the SAME fixture
// through both present.RenderStatus and query.RenderStatusText, extracts
// each renderer's live section-header sequence, and asserts the two
// sequences are equal — a cross-renderer equality assertion, not two
// independently maintained expectation lists, so a TTY user seeing
// different sections than a piped/CI user cannot silently drift in
// (deleting the writeBreakdownText("Edges by Kind:", ...) call from
// RenderStatus turns this test red).
func TestRenderStatus_MatchesPipedSectionOrder(t *testing.T) {
	r := fixtureStatusResult()

	var buf bytes.Buffer
	if err := RenderStatus(r, "/tmp/proj", NewPalette(true), &buf); err != nil {
		t.Fatalf("RenderStatus: %v", err)
	}
	ttyOut := stripANSI(buf.String())

	pipedOut := query.RenderStatusText(r, "/tmp/proj")

	headers := []string{"CodeGraph Status", "Index Statistics:", "Nodes by Kind:", "Edges by Kind:", "Files by Language:"}

	sequenceOf := func(t *testing.T, out, label string) []string {
		t.Helper()
		var seq []string
		var indices []int
		for _, h := range headers {
			idx := strings.Index(out, h)
			if idx < 0 {
				t.Fatalf("%s output missing section header %q:\n%s", label, h, out)
			}
			seq = append(seq, h)
			indices = append(indices, idx)
		}
		for i := 1; i < len(indices); i++ {
			if indices[i] <= indices[i-1] {
				t.Fatalf("%s section headers out of order: %v at indices %v:\n%s", label, seq, indices, out)
			}
		}
		return seq
	}

	ttySeq := sequenceOf(t, ttyOut, "present.RenderStatus (TTY)")
	pipedSeq := sequenceOf(t, pipedOut, "query.RenderStatusText (piped)")

	if len(ttySeq) != len(pipedSeq) {
		t.Fatalf("section-header sequence length mismatch: TTY=%v piped=%v", ttySeq, pipedSeq)
	}
	for i := range ttySeq {
		if ttySeq[i] != pipedSeq[i] {
			t.Errorf("section-header sequence mismatch at position %d: TTY=%q piped=%q\nTTY sequence:   %v\npiped sequence: %v", i, ttySeq[i], pipedSeq[i], ttySeq, pipedSeq)
		}
	}
}

// TestRenderStatus_RevisionAdvisory checks that the styled status prints
// the advisory about the indexer that wrote the index, with the texts of
// query.RenderStatusText. Each case prints one such advisory.
func TestRenderStatus_RevisionAdvisory(t *testing.T) {
	const (
		fresh        = "Index is up to date."
		stale        = `a sync is recommended — this index may be stale. Run "codegraph sync" to update.`
		newer        = "a newer codegraph wrote this index, and sync is off: " + schema.NewerIndexAdvice
		older        = `an older codegraph wrote this index. The next "codegraph sync" rebuilds it.`
		oldSchema    = `this index predates the current schema version. Run "codegraph index --force" to rebuild.`
		staleLabel   = "Pending Changes: "
		reindexLabel = "Reindex recommended: "
	)
	all := []string{fresh, stale, newer, older, oldSchema}
	for _, tc := range []struct {
		name           string
		built, current uint32
		stale          bool
		// want holds the texts that print, in order. Each other text of
		// all must not print.
		want []string
	}{
		{"a lower store", 4, 5, false, []string{fresh, older}},
		{"a lower store that is also stale", 4, 5, true, []string{stale, older}},
		{"a higher store", 6, 5, false, []string{fresh, newer}},
		{"a higher store that is also stale", 6, 5, true, []string{newer}},
		{"an old schema version with equal revisions", 5, 5, false, []string{fresh, oldSchema}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := fixtureStatusResult()
			r.Stale = tc.stale
			r.Index.BuiltWithExtractionVersion = tc.built
			r.Index.CurrentExtractionVersion = tc.current
			r.Index.ReindexRecommended = true

			var buf bytes.Buffer
			if err := RenderStatus(r, "/tmp/proj", NewPalette(true), &buf); err != nil {
				t.Fatalf("RenderStatus: %v", err)
			}
			out := stripANSI(buf.String())

			last := -1
			for _, want := range tc.want {
				line := want
				switch want {
				case fresh:
				case stale:
					line = staleLabel + want
				default:
					line = reindexLabel + want
				}
				at := strings.Index(out, "\n"+line+"\n")
				if at <= last {
					t.Fatalf("the output lacks the line %q, or prints it out of order:\n%s", line, out)
				}
				last = at
			}
			for _, text := range all {
				if !slices.Contains(tc.want, text) && strings.Contains(out, text) {
					t.Errorf("the output holds %q, which this case must not print:\n%s", text, out)
				}
			}
		})
	}
}
