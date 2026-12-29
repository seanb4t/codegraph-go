package query

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/seanb4t/codegraph-go/internal/graphstore/storetest"
	"github.com/seanb4t/codegraph-go/internal/indexdir"
	"github.com/seanb4t/codegraph-go/internal/indexer/gobuild"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

// TestStatusReportsTheRevisions checks the status fields about the
// indexer revision, for a store of each relation to this binary.
func TestStatusReportsTheRevisions(t *testing.T) {
	for _, tc := range []struct {
		name        string
		revision    uint32
		wantReindex bool
	}{
		{"equal revisions", schema.ExtractorRevision, false},
		{"a lower store", schema.ExtractorRevision - 1, true},
		{"a store with no revision", 0, true},
		{"a higher store", schema.ExtractorRevision + 1, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := copyFixture(t)
			indexFixture(t, dir)
			storetest.SetExtractorRevision(t, filepath.Join(dir, indexdir.Name, indexdir.StoreName), tc.revision)
			engine, closer, err := OpenAt(dir)
			if err != nil {
				t.Fatalf("OpenAt: %v", err)
			}
			t.Cleanup(func() { _ = closer.Close() })

			got, err := engine.Status(t.Context())
			if err != nil {
				t.Fatalf("Status: %v", err)
			}
			if got.Index.BuiltWithExtractionVersion != tc.revision {
				t.Errorf("index.builtWithExtractionVersion = %d, want the revision of the store, %d", got.Index.BuiltWithExtractionVersion, tc.revision)
			}
			if got.Index.CurrentExtractionVersion != schema.ExtractorRevision {
				t.Errorf("index.currentExtractionVersion = %d, want the revision of this binary, %d", got.Index.CurrentExtractionVersion, schema.ExtractorRevision)
			}
			if got.Index.ReindexRecommended != tc.wantReindex {
				t.Errorf("index.reindexRecommended = %v, want %v", got.Index.ReindexRecommended, tc.wantReindex)
			}
		})
	}
}

// The texts of the status advisories, without a label.
const (
	textFresh  = "Index is up to date."
	textStale  = `a sync is recommended — this index may be stale. Run "codegraph sync" to update.`
	textNewer  = "a newer codegraph wrote this index, and sync is off: " + schema.NewerIndexAdvice
	textOlder  = `an older codegraph wrote this index. The next "codegraph sync" rebuilds it.`
	textSystem = `this index was built on another system. The next "codegraph sync" rebuilds it.`
	textSchema = `this index predates the current schema version. Run "codegraph index --force" to rebuild.`
)

// TestStatusAdvisoryForRevisions checks the advisory about the indexer
// that wrote the index, in the text of the CLI and in the markdown that the
// codegraph_status tool returns. Each case prints one such advisory.
func TestStatusAdvisoryForRevisions(t *testing.T) {
	all := []string{textFresh, textStale, textNewer, textOlder, textSystem, textSchema}
	for _, tc := range []struct {
		name           string
		built, current uint32
		stale          bool
		// want holds the texts that print, in order. Each other text of
		// all must not print.
		want []string
	}{
		{"a lower store", 4, 5, false, []string{textFresh, textOlder}},
		{"a lower store that is also stale", 4, 5, true, []string{textStale, textOlder}},
		{"a higher store", 6, 5, false, []string{textFresh, textNewer}},
		{"a higher store that is also stale", 6, 5, true, []string{textNewer}},
		{"an old schema version with equal revisions", 5, 5, false, []string{textFresh, textSchema}},
	} {
		r := baseStatusResult()
		r.Stale = tc.stale
		r.Index.BuiltWithExtractionVersion = tc.built
		r.Index.CurrentExtractionVersion = tc.current
		r.Index.ReindexRecommended = true

		for _, out := range []struct {
			renderer, text, staleLabel, reindexLabel string
		}{
			{"text", RenderStatusText(r, "/proj"), "Pending Changes:", "Reindex recommended:"},
			{"markdown", RenderStatusMarkdown(r), "**Pending Changes:**", "**Reindex recommended:**"},
		} {
			t.Run(tc.name+"/"+out.renderer, func(t *testing.T) {
				last := -1
				for _, want := range tc.want {
					line := want
					switch want {
					case textFresh:
					case textStale:
						line = out.staleLabel + " " + want
					default:
						line = out.reindexLabel + " " + want
					}
					at := strings.Index(out.text, "\n"+line+"\n")
					if at <= last {
						t.Fatalf("the output lacks the line %q, or prints it out of order:\n%s", line, out.text)
					}
					last = at
				}
				for _, text := range all {
					if !slices.Contains(tc.want, text) && strings.Contains(out.text, text) {
						t.Errorf("the output holds %q, which this case must not print:\n%s", text, out.text)
					}
				}
			})
		}
	}
}

// TestStatusForAnotherSystem checks that status recommends a new index for a
// store that a binary of another system wrote, and says why.
func TestStatusForAnotherSystem(t *testing.T) {
	for _, tc := range []struct {
		name, platform string
		want           bool
	}{
		{"this system", gobuild.Host().String(), false},
		{"another system", "plan9/386", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := copyFixture(t)
			indexFixture(t, dir)
			storetest.SetPlatform(t, filepath.Join(dir, indexdir.Name, indexdir.StoreName), tc.platform)
			engine, closer, err := OpenAt(dir)
			if err != nil {
				t.Fatalf("OpenAt: %v", err)
			}
			t.Cleanup(func() { _ = closer.Close() })

			got, err := engine.Status(t.Context())
			if err != nil {
				t.Fatalf("Status: %v", err)
			}
			if got.Index.ReindexRecommended != tc.want {
				t.Errorf("index.reindexRecommended = %v, want %v", got.Index.ReindexRecommended, tc.want)
			}
			out := RenderStatusText(got, dir)
			if strings.Contains(out, textSystem) != tc.want || strings.Contains(out, textSchema) {
				t.Errorf("the output must hold %q: %v, and never %q:\n%s", textSystem, tc.want, textSchema, out)
			}
		})
	}
}
