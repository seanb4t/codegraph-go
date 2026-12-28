package present

import (
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"

	"github.com/seanb4t/codegraph-go/internal/gitmeta"
	"github.com/seanb4t/codegraph-go/internal/query"
)

// kindCount pairs a breakdown key (a node kind or a file language) with
// its count — a package-local duplicate of internal/query's unexported
// kindCount (RESEARCH Open Question #1: duplicate rather than import
// internal/query's unexported formatting helpers, matching this
// codebase's existing precedent of package-local duplication across the
// query/cli boundary, e.g. render_results.go's renderFileTreeMarkdown vs
// internal/cli/files.go's printFileTree).
type kindCount struct {
	Key   string
	Count int64
}

// formatNumber is a fixed, en-US-style comma grouper — byte-for-byte
// identical to internal/query's unexported formatNumber (D-02: present
// decorates the plain data, it never re-derives formatting).
func formatNumber(n int64) string {
	s := strconv.FormatInt(n, 10)
	neg := strings.HasPrefix(s, "-")
	if neg {
		s = s[1:]
	}
	var parts []string
	for len(s) > 3 {
		parts = append([]string{s[len(s)-3:]}, parts...)
		s = s[:len(s)-3]
	}
	parts = append([]string{s}, parts...)
	out := strings.Join(parts, ",")
	if neg {
		out = "-" + out
	}
	return out
}

// formatMB renders bytes as a two-decimal MB value, byte-for-byte
// identical to internal/query's unexported formatMB.
func formatMB(bytes int64) string {
	return fmt.Sprintf("%.2f MB", float64(bytes)/1024/1024)
}

// sortedCounts filters m to count>0 entries and sorts them by count
// DESCENDING, breaking ties on the key ascending — byte-for-byte
// identical to internal/query's unexported sortedCounts.
func sortedCounts(m map[string]int64) []kindCount {
	out := make([]kindCount, 0, len(m))
	for k, v := range m {
		if v > 0 {
			out = append(out, kindCount{Key: k, Count: v})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Key < out[j].Key
	})
	return out
}

// edgeCounts sorts m by count DESCENDING, breaking ties on the key
// ascending — byte-for-byte identical to internal/query's unexported
// edgeCounts. Unlike sortedCounts above, it does NOT drop zero-valued
// entries: a dense EdgesByKind (built by query.DenseEdgesByKind and
// applied upstream in internal/cli/status.go's --all-kinds branch, D-04)
// must render its explicit zeros on the TTY path exactly as it does on
// the piped path.
func edgeCounts(m map[string]int64) []kindCount {
	out := make([]kindCount, 0, len(m))
	for k, v := range m {
		out = append(out, kindCount{Key: k, Count: v})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Key < out[j].Key
	})
	return out
}

// statLabelWidth/breakdownKeyWidth mirror internal/query's column widths
// (D-09) so the pretty layout keeps the same alignment as the plain form.
const (
	statLabelWidth    = 11
	breakdownKeyWidth = 15
)

// writeStatLine writes one styled "  <label:><value>\n" row of the Index
// Statistics block, label left-justified to statLabelWidth columns and
// rendered via pal.Label (structural chrome only). value is written
// as-is: a caller that wants a numeric value styled via pal.Count
// pre-renders it before calling this (D-08) — Backend/DB Size stay
// data-only, matching the plain renderer's own treatment of those two
// fields.
func writeStatLine(b *strings.Builder, pal Palette, label, value string) {
	fmt.Fprintf(b, "  %s%s\n", pal.Label.Render(fmt.Sprintf("%-*s", statLabelWidth, label+":")), value)
}

// writeBreakdownText writes one styled breakdown section: a pal.Header
// header line followed by one "  <key padded to 15> <pal.Count-styled
// formatNumber(count)>\n" row per entry in counts (already
// filtered/sorted by sortedCounts — present never recomputes this).
func writeBreakdownText(b *strings.Builder, pal Palette, header string, counts []kindCount) {
	b.WriteString(pal.Header.Render(header) + "\n")
	for _, kc := range counts {
		fmt.Fprintf(b, "  %-*s %s\n", breakdownKeyWidth, sanitizeControl(kc.Key), pal.Count.Render(formatNumber(kc.Count)))
	}
}

// writeStatusAdvisories writes the advisories that query.StatusAdvisories
// returns for r, the lines that query.RenderStatusText prints: present
// decorates, and never computes them again. The label of an advisory
// renders via pal.Warning. The text of an advisory stays data-only.
func writeStatusAdvisories(b *strings.Builder, pal Palette, r query.StatusResult, staleLabel, reindexLabel string) {
	for _, a := range query.StatusAdvisories(r) {
		if label := a.Label(staleLabel, reindexLabel); label != "" {
			fmt.Fprintf(b, "\n%s %s\n", pal.Warning.Render(label), a.Text)
		} else {
			fmt.Fprintf(b, "\n%s\n", a.Text)
		}
	}
}

// RenderStatus writes a lipgloss-styled rendering of r to w, walking the
// SAME section order as query.RenderStatusText (header → Project →
// worktree warning when present → Index Statistics → Nodes by Kind →
// Edges by Kind → Files by Language → advisories) with pal's seven roles
// applied as structural chrome only (D-01/D-02/D-05). r is consumed
// read-only: counts, sort order, and wording are never re-derived here —
// only styling is added. Callers gate this behind ChoosePresentation
// (D-03) and build pal via NewPalette(mode.Dark) at the RunE boundary;
// RenderStatus itself never reads a TTY/env value.
//
// v0.11.0 Phase 1 (D-01/D-04) added a new breakdown section between Nodes
// by Kind and Files by Language, matching query.RenderStatusText's
// addition. r.EdgesByKind may already be dense
// (internal/cli/status.go applies --all-kinds's densification before
// choosing this renderer or the piped one) — this file's edgeCounts,
// like sortedCounts, never re-derives that decision; it only renders
// whatever map it is given.
func RenderStatus(r query.StatusResult, projectPath string, pal Palette, w io.Writer) error {
	var b strings.Builder
	b.WriteString(pal.Header.Render("CodeGraph Status") + "\n\n")
	// projectPath is the CLI's resolved start path (--path flag or
	// os.Getwd()) and may be adversarial — sanitize unsafe display runes
	// before it reaches the terminal.
	fmt.Fprintf(&b, "%s %s\n", pal.Label.Render("Project:"), sanitizeControl(projectPath))

	// Warning() embeds two git-derived filesystem paths (WorktreeRoot,
	// IndexRoot) that may be adversarial. Sanitize a copy of the two path
	// fields — not the formatted Warning() string as a whole — so the
	// literal newlines that structure the multi-line message survive
	// (sanitizeControl also strips \n/\r by design, though not \t since
	// CR-02; running it over the whole message would collapse the warning
	// onto one line).
	if r.WorktreeMismatch != nil {
		sanitizedMismatch := &gitmeta.Mismatch{
			WorktreeRoot: sanitizeControl(r.WorktreeMismatch.WorktreeRoot),
			IndexRoot:    sanitizeControl(r.WorktreeMismatch.IndexRoot),
		}
		if warning := sanitizedMismatch.Warning(); warning != "" {
			b.WriteString(warning + "\n")
		}
	}

	b.WriteString("\n" + pal.Header.Render("Index Statistics:") + "\n")
	writeStatLine(&b, pal, "Files", pal.Count.Render(formatNumber(r.FileCount)))
	if skipped := r.Skipped.Summary(); skipped != "" {
		writeStatLine(&b, pal, "Skipped", skipped)
	}
	writeStatLine(&b, pal, "Nodes", pal.Count.Render(formatNumber(r.NodeCount)))
	writeStatLine(&b, pal, "Edges", pal.Count.Render(formatNumber(r.EdgeCount)))
	writeStatLine(&b, pal, "DB Size", formatMB(r.DbSizeBytes))
	writeStatLine(&b, pal, "Backend", r.Backend)

	writeBreakdownText(&b, pal, "Nodes by Kind:", sortedCounts(r.NodesByKind))
	writeBreakdownText(&b, pal, "Edges by Kind:", edgeCounts(r.EdgesByKind))
	writeBreakdownText(&b, pal, "Files by Language:", sortedCounts(r.FilesByLanguage))

	writeStatusAdvisories(&b, pal, r, "Pending Changes:", "Reindex recommended:")

	_, err := io.WriteString(w, b.String())
	return err
}

// RenderSkipped writes the styled form of query.RenderSkippedText. The
// path and the detail of a file come from the store, so it cleans them.
func RenderSkipped(s *query.SkippedSources, pal Palette, w io.Writer) error {
	var b strings.Builder
	switch {
	case s == nil:
		b.WriteString("\n" + query.NoSkippedRecordText + "\n")
	case s.SourceFiles == 0:
		b.WriteString("\n" + query.NoSkippedSourcesText + "\n")
	default:
		b.WriteString("\n" + pal.Header.Render("Skipped Source Files:") + "\n")
		for _, f := range s.Files {
			fmt.Fprintf(&b, "  %s  %s\n", pal.Path.Render(sanitizeControl(f.Path)), sanitizeControl(f.Text()))
		}
	}
	if s != nil && len(s.OtherPaths) > 0 {
		b.WriteString("\n" + pal.Header.Render("Other Skipped Paths:") + "\n")
		for _, kc := range sortedCounts(s.OtherPaths) {
			fmt.Fprintf(&b, "  %s: %s\n", query.ReasonText(kc.Key), pal.Count.Render(formatNumber(kc.Count)))
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
}
