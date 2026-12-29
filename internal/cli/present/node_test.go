package present

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/seanb4t/codegraph-go/internal/query"
	"github.com/seanb4t/codegraph-go/internal/schema"
	"pgregory.net/rapid"
)

// plainNumbered mirrors internal/query/render_markdown.go's unexported
// renderNumberedSource verbatim — the plain side of the File-mode
// contract (that function is not exported; internal/query stays frozen,
// D-07).
func plainNumbered(content []byte) string {
	lines := strings.Split(string(content), "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	var b strings.Builder
	b.WriteString("```go\n")
	for i, line := range lines {
		b.WriteString(strconv.Itoa(i + 1))
		b.WriteByte('\t')
		b.WriteString(line)
		b.WriteByte('\n')
	}
	b.WriteString("```\n")
	return b.String()
}

// styledTabWidth mirrors lipgloss.Style's own tabWidthDefault
// (charm.land/lipgloss/v2@v2.0.5, style.go maybeConvertTabs) — a lipgloss
// concern entirely independent of sanitizeControl. pal.Value.Render, which
// writeNumberedSource/writeNumberedSourceRange call on every source line,
// converts any literal tab that survives sanitizeControl (CR-02) into this
// many spaces before it reaches the terminal. This means CR-02's fix does
// not make the styled path byte-identical to plain's raw tab; it upgrades
// the styled path from "indentation silently deleted" to "indentation
// preserved as spaces" — a lipgloss rendering convention, not a
// sanitization decision.
const styledTabWidth = 4

// sanitizeLines applies sanitizeControl per-line (splitting on the raw
// "\n" first, exactly as writeNumberedSource/writeNumberedSourceRange do)
// so the "\n" delimiters themselves survive — sanitizeControl alone would
// also strip them, since a newline is itself a control rune — then expands
// any literal tab exactly as pal.Value.Render's own lipgloss tab-conversion
// does (see styledTabWidth above), since that conversion runs on every
// source line downstream of sanitizeControl in the real styled renderer.
func sanitizeLines(content []byte) []byte {
	lines := strings.Split(string(content), "\n")
	for i, l := range lines {
		lines[i] = strings.ReplaceAll(sanitizeControl(l), "\t", strings.Repeat(" ", styledTabWidth))
	}
	return []byte(strings.Join(lines, "\n"))
}

// synthNode builds a synthetic *schema.Node plus a source file body of
// exactly bodyLines filler lines — used to control a multi-def section's
// rendered length precisely enough to cross the BODY_BUDGET/LIST_CAP
// boundaries deliberately. Body lines carry no control bytes deliberately
// — sanitizeControl (CR-01, narrowed by CR-02) legitimately strips
// dangerous control bytes from the styled path only, which the dedicated
// "File" and "ControlBytesStrippedFromStyled" fixtures exercise on
// purpose; these budget fixtures test byte-count arithmetic, not
// sanitization.
func synthNode(i, bodyLines int) (*schema.Node, []byte) {
	name := fmt.Sprintf("Sym%d", i)
	filePath := fmt.Sprintf("pkg/file%d.go", i)
	var b strings.Builder
	fmt.Fprintf(&b, "func %s() {\n", name)
	for j := 0; j < bodyLines; j++ {
		fmt.Fprintf(&b, "  line%04d\n", j)
	}
	b.WriteString("}\n")
	source := []byte(b.String())
	totalLines := bodyLines + 2 // "func ... {" line + body + "}"
	n := &schema.Node{
		Id:        fmt.Sprintf("id%d", i),
		Name:      name,
		Kind:      "func",
		FilePath:  filePath,
		StartLine: 1,
		EndLine:   int32(totalLines),
		Signature: "func()",
	}
	return n, source
}

// multiDefFixture is a shared data source for the plain and the styled
// multi-def render paths, so both sides render from IDENTICAL underlying
// data.
type multiDefFixture struct {
	nodes   []*schema.Node
	sources map[string][]byte
}

func newMultiDefFixture(count, bodyLinesForFirst int, hugeFirst bool) *multiDefFixture {
	f := &multiDefFixture{sources: map[string][]byte{}}
	for i := 0; i < count; i++ {
		lines := 2
		if i == 0 && hugeFirst {
			lines = bodyLinesForFirst
		}
		n, src := synthNode(i, lines)
		f.nodes = append(f.nodes, n)
		f.sources[n.Id] = src
	}
	return f
}

// fetchForDetail adapts the fixture to the definition-func shape both
// query.RenderNodeMultiDef and query.NewMultiDefDetail take, counting
// invocations via counter so the test can assert the loop's lazy,
// in-match-order fetch behaviour.
func (f *multiDefFixture) fetchForDetail(counter *int) func(*schema.Node) (*query.DefinitionDetail, error) {
	return func(n *schema.Node) (*query.DefinitionDetail, error) {
		*counter++
		return &query.DefinitionDetail{Node: n, Source: f.sources[n.Id]}, nil
	}
}

// TestRenderNodeStrippedEqualsMarkdownContract pins present.RenderNode to
// query.RenderNode/RenderNodeMultiDef's markdown across all three
// NodeDetailModes and every NODE-02 multi-def budget boundary (HARD_CAP,
// BODY_BUDGET, LIST_CAP), plus a targeted control-byte-drop check.
func TestRenderNodeStrippedEqualsMarkdownContract(t *testing.T) {
	t.Run("File", func(t *testing.T) {
		// Deliberately carries a tab, a trailing newline and a non-ASCII
		// identifier. Per CR-02 (04-REVIEW.md), sanitizeControl no longer
		// strips the literal tab — only genuinely dangerous control bytes
		// (ESC, other C0/C1 controls) are dropped — so the tab's
		// indentation survives on the styled path instead of being
		// deleted outright. It still doesn't come out byte-identical to
		// plain's raw tab: pal.Value.Render's own lipgloss tab-width
		// conversion (independent of sanitizeControl, see styledTabWidth
		// above sanitizeLines) expands the surviving tab to spaces before
		// the terminal ever sees it. The expectation is built from the
		// SAME sanitized-then-tab-expanded content the styled renderer
		// actually produces (not the raw source), so this fixture also
		// continues to cover any future non-tab control byte the
		// renderer must strip.
		content := []byte("func\tFaçade() {}\n// comment\n")
		d := query.NodeDetail{Mode: query.NodeDetailModeFile, File: &query.FileDetail{Path: "pkg/x.go", Source: content}}
		var buf bytes.Buffer
		if err := RenderNode(d, NewPalette(true), &buf); err != nil {
			t.Fatalf("RenderNode: %v", err)
		}
		got := stripANSI(buf.String())
		want := markdownToPlainContract(plainNumbered(sanitizeLines(content)))
		if got != want {
			t.Errorf("File mode stripped =\n%q\nwant\n%q", got, want)
		}
	})

	t.Run("SingleDef", func(t *testing.T) {
		n := &schema.Node{Id: "n1", Name: "Handle", Kind: "func", FilePath: "pkg/h.go", StartLine: 7, Signature: "func Handle(w http.ResponseWriter)"}
		caller := &schema.Node{Id: "c1", Name: "Caller", Kind: "func", FilePath: "pkg/c.go", StartLine: 3}
		callee := &schema.Node{Id: "e1", Name: "Callee", Kind: "func", FilePath: "pkg/e.go", StartLine: 9}
		d := query.NodeDetail{Mode: query.NodeDetailModeSingleDef, Definition: &query.DefinitionDetail{Node: n, Calls: []*schema.Node{callee}, CalledBy: []*schema.Node{caller}}}
		var buf bytes.Buffer
		if err := RenderNode(d, NewPalette(true), &buf); err != nil {
			t.Fatalf("RenderNode: %v", err)
		}
		got := stripANSI(buf.String())
		want := markdownToPlainContract(query.RenderNode(d.Definition))
		if got != want {
			t.Errorf("SingleDef stripped =\n%q\nwant\n%q", got, want)
		}
	})

	t.Run("SingleDef-nil-refs", func(t *testing.T) {
		n := &schema.Node{Id: "n2", Name: "Lonely", Kind: "func", FilePath: "pkg/l.go", StartLine: 1, Signature: "func Lonely()"}
		d := query.NodeDetail{Mode: query.NodeDetailModeSingleDef, Definition: &query.DefinitionDetail{Node: n}}
		var buf bytes.Buffer
		if err := RenderNode(d, NewPalette(true), &buf); err != nil {
			t.Fatalf("RenderNode: %v", err)
		}
		got := stripANSI(buf.String())
		want := markdownToPlainContract(query.RenderNode(d.Definition))
		if got != want {
			t.Errorf("SingleDef-nil-refs stripped =\n%q\nwant\n%q", got, want)
		}
	})

	singleDef := func(t *testing.T, def *query.DefinitionDetail) {
		t.Helper()
		d := query.NodeDetail{Mode: query.NodeDetailModeSingleDef, Definition: def}
		var buf bytes.Buffer
		if err := RenderNode(d, NewPalette(true), &buf); err != nil {
			t.Fatalf("RenderNode: %v", err)
		}
		if got, want := stripANSI(buf.String()), markdownToPlainContract(query.RenderNode(def)); got != want {
			t.Errorf("stripped =\n%q\nwant\n%q", got, want)
		}
	}
	start := &schema.Node{Id: "s1", Name: "start", Kind: "function", FilePath: "main.go", StartLine: 3}
	use := &schema.Node{Id: "u1", Name: "use", Kind: "function", FilePath: "main.go", StartLine: 9}

	t.Run("a definition in a module", func(t *testing.T) {
		n := &schema.Node{Id: "m1", Name: "f", Kind: "function", FilePath: "src/lib.rs", StartLine: 1, Module: "tests", Signature: "()"}
		singleDef(t, &query.DefinitionDetail{Node: n})
	})

	t.Run("a definition in a file with a build constraint", func(t *testing.T) {
		n := &schema.Node{Id: "b1", Name: "f", Kind: "function", FilePath: "a_test.go", StartLine: 1, Signature: "()"}
		singleDef(t, &query.DefinitionDetail{Node: n, Build: "integration"})
	})

	t.Run("more definitions in modules than the view shows in full", func(t *testing.T) {
		var matches []*schema.Node
		for i := range 18 {
			matches = append(matches, &schema.Node{Id: strconv.Itoa(i), Name: "f", Kind: "function", FilePath: "src/lib.rs", StartLine: int32(i + 1), EndLine: int32(i + 1), Module: "m" + strconv.Itoa(i), Signature: "()"})
		}
		fetch := func(n *schema.Node) (*query.DefinitionDetail, error) {
			return &query.DefinitionDetail{Node: n, Build: "linux", Source: []byte(strings.Repeat("fn f() {}\n", 18))}, nil
		}
		var buf bytes.Buffer
		if err := RenderNode(query.NodeDetail{Mode: query.NodeDetailModeMultiDef, Multi: query.NewMultiDefDetail("f", matches, fetch)}, NewPalette(true), &buf); err != nil {
			t.Fatalf("RenderNode: %v", err)
		}
		want, err := query.RenderNodeMultiDef(query.NewMultiDefDetail("f", matches, fetch))
		if err != nil {
			t.Fatal(err)
		}
		if got, want := stripANSI(buf.String()), markdownToPlainContract(want); got != want {
			t.Errorf("stripped =\n%q\nwant\n%q", got, want)
		}
	})

	t.Run("SingleDef variable", func(t *testing.T) {
		n := &schema.Node{Id: "v1", Name: "run", Kind: "variable", FilePath: "main.go", StartLine: 7, Signature: "var run = start"}
		singleDef(t, &query.DefinitionDetail{
			Node:          n,
			AccessedBy:    []query.DataAccess{{Node: use, Access: "read"}, {Node: start, Access: "write"}},
			InitializedTo: []*schema.Node{start},
		})
	})

	t.Run("SingleDef constant", func(t *testing.T) {
		n := &schema.Node{Id: "k1", Name: "limit", Kind: "constant", FilePath: "main.go", StartLine: 2, Signature: "const limit = 3"}
		singleDef(t, &query.DefinitionDetail{Node: n})
	})

	// multiDef compares the stripped styled view of two variables named x
	// with the plain one, after decorate fills the data lists.
	multiDef := func(t *testing.T, decorate func(*query.DefinitionDetail)) {
		t.Helper()
		nodes := []*schema.Node{
			{Id: "x1", Name: "x", Kind: "variable", FilePath: "a.go", StartLine: 1, EndLine: 1, Signature: "var x = start"},
			{Id: "x2", Name: "x", Kind: "variable", FilePath: "b.go", StartLine: 1, EndLine: 1, Signature: "var x = 2"},
		}
		fetch := func(n *schema.Node) (*query.DefinitionDetail, error) {
			d := &query.DefinitionDetail{Node: n, Source: []byte(n.Signature + "\n")}
			if n.Id == "x1" {
				decorate(d)
			}
			return d, nil
		}
		plainOut, err := query.RenderNodeMultiDef(query.NewMultiDefDetail("x", nodes, fetch))
		if err != nil {
			t.Fatalf("query.RenderNodeMultiDef: %v", err)
		}
		d := query.NodeDetail{Mode: query.NodeDetailModeMultiDef, Multi: query.NewMultiDefDetail("x", nodes, fetch)}
		var buf bytes.Buffer
		if err := RenderNode(d, NewPalette(true), &buf); err != nil {
			t.Fatalf("RenderNode: %v", err)
		}
		if got, want := stripANSI(buf.String()), markdownToPlainContract(plainOut); got != want {
			t.Errorf("stripped =\n%q\nwant\n%q", got, want)
		}
	}

	t.Run("MultiDef access only", func(t *testing.T) {
		multiDef(t, func(d *query.DefinitionDetail) { d.AccessedBy = []query.DataAccess{{Node: use, Access: "read_write"}} })
	})

	t.Run("MultiDef initializer only", func(t *testing.T) {
		multiDef(t, func(d *query.DefinitionDetail) { d.InitializedTo = []*schema.Node{start} })
	})

	t.Run("MultiDef empty data", func(t *testing.T) {
		multiDef(t, func(*query.DefinitionDetail) {})
	})

	t.Run("MultiDef-2", func(t *testing.T) {
		f := newMultiDefFixture(2, 2, false)
		var plainCount, styledCount int
		plainOut, err := query.RenderNodeMultiDef(query.NewMultiDefDetail("Sym", f.nodes, f.fetchForDetail(&plainCount)))
		if err != nil {
			t.Fatalf("query.RenderNodeMultiDef: %v", err)
		}
		multi := query.NewMultiDefDetail("Sym", f.nodes, f.fetchForDetail(&styledCount))
		d := query.NodeDetail{Mode: query.NodeDetailModeMultiDef, Multi: multi}
		var buf bytes.Buffer
		if err := RenderNode(d, NewPalette(true), &buf); err != nil {
			t.Fatalf("RenderNode: %v", err)
		}
		got := stripANSI(buf.String())
		want := markdownToPlainContract(plainOut)
		if got != want {
			t.Errorf("MultiDef-2 stripped =\n%q\nwant\n%q", got, want)
		}
		if styledCount != plainCount {
			t.Errorf("MultiDef-2 fetch count: styled=%d plain=%d", styledCount, plainCount)
		}
	})

	t.Run("MultiDef-HardCap-17", func(t *testing.T) {
		f := newMultiDefFixture(17, 2, false)
		var plainCount, styledCount int
		plainOut, err := query.RenderNodeMultiDef(query.NewMultiDefDetail("Sym", f.nodes, f.fetchForDetail(&plainCount)))
		if err != nil {
			t.Fatalf("query.RenderNodeMultiDef: %v", err)
		}
		multi := query.NewMultiDefDetail("Sym", f.nodes, f.fetchForDetail(&styledCount))
		d := query.NodeDetail{Mode: query.NodeDetailModeMultiDef, Multi: multi}
		var buf bytes.Buffer
		if err := RenderNode(d, NewPalette(true), &buf); err != nil {
			t.Fatalf("RenderNode: %v", err)
		}
		got := stripANSI(buf.String())
		want := markdownToPlainContract(plainOut)
		if got != want {
			t.Errorf("MultiDef-HardCap-17 stripped =\n%q\nwant\n%q", got, want)
		}
		if plainCount != nodeMultiDefHardCap {
			t.Errorf("plain fetch count = %d, want %d (hard cap)", plainCount, nodeMultiDefHardCap)
		}
		if styledCount > nodeMultiDefHardCap {
			t.Errorf("styled fetch count = %d, want <= %d (hard cap, lazy, in match order)", styledCount, nodeMultiDefHardCap)
		}
	})

	t.Run("MultiDef-BodyBudget", func(t *testing.T) {
		f := newMultiDefFixture(2, 900, true) // node 0's body alone exceeds nodeMultiDefBodyBudget
		var plainCount, styledCount int
		plainOut, err := query.RenderNodeMultiDef(query.NewMultiDefDetail("Sym", f.nodes, f.fetchForDetail(&plainCount)))
		if err != nil {
			t.Fatalf("query.RenderNodeMultiDef: %v", err)
		}
		if !strings.Contains(plainOut, "1 more listed below") {
			t.Fatalf("fixture did not exercise BODY_BUDGET overflow: %q", plainOut)
		}
		multi := query.NewMultiDefDetail("Sym", f.nodes, f.fetchForDetail(&styledCount))
		d := query.NodeDetail{Mode: query.NodeDetailModeMultiDef, Multi: multi}
		var buf bytes.Buffer
		if err := RenderNode(d, NewPalette(true), &buf); err != nil {
			t.Fatalf("RenderNode: %v", err)
		}
		got := stripANSI(buf.String())
		want := markdownToPlainContract(plainOut)
		if got != want {
			t.Errorf("MultiDef-BodyBudget stripped =\n%q\nwant\n%q", got, want)
		}
	})

	t.Run("MultiDef-ListCap-40", func(t *testing.T) {
		f := newMultiDefFixture(40, 900, true) // node 0 huge, so all 39 others overflow BODY_BUDGET
		var plainCount, styledCount int
		plainOut, err := query.RenderNodeMultiDef(query.NewMultiDefDetail("Sym", f.nodes, f.fetchForDetail(&plainCount)))
		if err != nil {
			t.Fatalf("query.RenderNodeMultiDef: %v", err)
		}
		if !strings.Contains(plainOut, "+19 more") {
			t.Fatalf("fixture did not exercise LIST_CAP overflow to +19 more: %q", plainOut)
		}
		multi := query.NewMultiDefDetail("Sym", f.nodes, f.fetchForDetail(&styledCount))
		d := query.NodeDetail{Mode: query.NodeDetailModeMultiDef, Multi: multi}
		var buf bytes.Buffer
		if err := RenderNode(d, NewPalette(true), &buf); err != nil {
			t.Fatalf("RenderNode: %v", err)
		}
		got := stripANSI(buf.String())
		want := markdownToPlainContract(plainOut)
		if got != want {
			t.Errorf("MultiDef-ListCap-40 stripped =\n%q\nwant\n%q", got, want)
		}
		if plainCount != styledCount {
			t.Errorf("fetch count mismatch: plain=%d styled=%d", plainCount, styledCount)
		}
	})

	t.Run("ControlBytesStrippedFromStyled", func(t *testing.T) {
		n := &schema.Node{Id: "cb", Name: "Bad\x1b[31mName", Kind: "func", FilePath: "pkg/cb.go", StartLine: 1, Signature: "func()"}
		d := query.NodeDetail{Mode: query.NodeDetailModeSingleDef, Definition: &query.DefinitionDetail{Node: n}}
		var buf bytes.Buffer
		if err := RenderNode(d, NewPalette(true), &buf); err != nil {
			t.Fatalf("RenderNode: %v", err)
		}
		got := stripANSI(buf.String())
		if strings.ContainsRune(got, 0x1b) {
			t.Errorf("stripped output still contains a raw control byte: %q", got)
		}
	})
}

// TestRenderNodeDataLinesStrippedEqualsMarkdown draws the data lists of a
// variable or a constant and checks that the styled view
// without ANSI equals the markdown view, for a single definition and for
// a section of a multi-definition view. Each draw with an entry must also
// print that entry's line, so the check cannot pass with both lines gone.
// A field is left out: the styled view does not print the owner and
// language lines that the markdown view prints for a field.
func TestRenderNodeDataLinesStrippedEqualsMarkdown(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		kind := rapid.SampledFrom([]string{"variable", "constant"}).Draw(t, "kind")
		name := rapid.StringMatching(`[a-z][a-zA-Z0-9_]{0,8}`)
		path := rapid.SampledFrom([]string{"a.go", "b/c.go", "p/Account.java"})
		ref := func(t *rapid.T, label string, i int) *schema.Node {
			return &schema.Node{
				Id:        fmt.Sprintf("%s%d", label, i),
				Name:      name.Draw(t, label+"Name"),
				Kind:      "function",
				FilePath:  path.Draw(t, label+"Path"),
				StartLine: rapid.Int32Range(1, 50).Draw(t, label+"Line"),
			}
		}
		var access []query.DataAccess
		for i := range rapid.IntRange(0, 8).Draw(t, "accessors") {
			role := rapid.SampledFrom([]string{"read", "write", "read_write"}).Draw(t, "role")
			access = append(access, query.DataAccess{Node: ref(t, "a", i), Access: role})
		}
		var init []*schema.Node
		if rapid.Bool().Draw(t, "initializer") {
			init = []*schema.Node{ref(t, "i", 0)}
		}
		decorate := func(d *query.DefinitionDetail) { d.AccessedBy, d.InitializedTo = access, init }

		n := &schema.Node{Id: "x1", Name: "x", Kind: kind, FilePath: "a.go", StartLine: 1, EndLine: 1, Signature: "x = 1"}
		def := &query.DefinitionDetail{Node: n, Source: []byte("x = 1\n")}
		decorate(def)
		var buf bytes.Buffer
		if err := RenderNode(query.NodeDetail{Mode: query.NodeDetailModeSingleDef, Definition: def}, NewPalette(true), &buf); err != nil {
			t.Fatalf("RenderNode: %v", err)
		}
		plain := query.RenderNode(def)
		if got, want := stripANSI(buf.String()), markdownToPlainContract(plain); got != want {
			t.Fatalf("single definition stripped =\n%q\nwant\n%q", got, want)
		}
		if len(access) > 0 && !strings.Contains(plain, "**Accessed by ←** "+access[0].Node.Name) {
			t.Fatalf("single definition has no Accessed by entry:\n%s", plain)
		}
		if len(init) > 0 && !strings.Contains(plain, "**Initialized to →** "+init[0].Name) {
			t.Fatalf("single definition has no Initialized to entry:\n%s", plain)
		}

		nodes := []*schema.Node{n, {Id: "x2", Name: "x", Kind: kind, FilePath: "b.go", StartLine: 1, EndLine: 1, Signature: "x = 2"}}
		fetch := func(c *schema.Node) (*query.DefinitionDetail, error) {
			d := &query.DefinitionDetail{Node: c, Source: []byte(c.Signature + "\n")}
			if c.Id == "x1" {
				decorate(d)
			}
			return d, nil
		}
		multi, err := query.RenderNodeMultiDef(query.NewMultiDefDetail("x", nodes, fetch))
		if err != nil {
			t.Fatalf("query.RenderNodeMultiDef: %v", err)
		}
		buf.Reset()
		if err := RenderNode(query.NodeDetail{Mode: query.NodeDetailModeMultiDef, Multi: query.NewMultiDefDetail("x", nodes, fetch)}, NewPalette(true), &buf); err != nil {
			t.Fatalf("RenderNode: %v", err)
		}
		if got, want := stripANSI(buf.String()), markdownToPlainContract(multi); got != want {
			t.Fatalf("multi-definition stripped =\n%q\nwant\n%q", got, want)
		}
		if len(access) > 0 && !strings.Contains(multi, "**Accessed by ←** "+access[0].Node.Name) {
			t.Fatalf("multi-definition has no Accessed by entry:\n%s", multi)
		}
	})
}
