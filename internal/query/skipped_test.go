package query

import (
	"cmp"
	"fmt"
	"slices"
	"testing"

	gocmp "github.com/google/go-cmp/cmp"
	"pgregory.net/rapid"

	"github.com/seanb4t/codegraph-go/internal/graphstore"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

const (
	unspecified    = schema.ExclusionReason_EXCLUSION_REASON_UNSPECIFIED
	dirVendor      = schema.ExclusionReason_EXCLUSION_REASON_DIR_VENDOR
	dirDotprefix   = schema.ExclusionReason_EXCLUSION_REASON_DIR_DOTPREFIX
	dirGitignored  = schema.ExclusionReason_EXCLUSION_REASON_DIR_GITIGNORED
	unsupportedExt = schema.ExclusionReason_EXCLUSION_REASON_UNSUPPORTED_EXTENSION
	gitignored     = schema.ExclusionReason_EXCLUSION_REASON_GITIGNORED
	buildTag       = schema.ExclusionReason_EXCLUSION_REASON_BUILD_TAG
	sizeLimit      = schema.ExclusionReason_EXCLUSION_REASON_SIZE_LIMIT
)

// skippedEngine opens an engine over a new store that holds records. The
// store says that it records its skipped files only when coverage is true.
func skippedEngine(tb rapid.TB, dir string, coverage bool, records ...*schema.ExcludedFile) (*Engine, func()) {
	tb.Helper()
	store, err := graphstore.Open(dir)
	if err != nil {
		tb.Fatalf("graphstore.Open: %v", err)
	}
	w, err := store.NewWriter()
	if err != nil {
		tb.Fatalf("NewWriter: %v", err)
	}
	for _, r := range records {
		if err := w.PutExcludedFile(r); err != nil {
			tb.Fatalf("PutExcludedFile: %v", err)
		}
	}
	meta := schema.NewMeta()
	meta.HasCoverage = coverage
	if err := w.PutMeta(meta); err != nil {
		tb.Fatalf("PutMeta: %v", err)
	}
	if err := w.Commit(); err != nil {
		tb.Fatalf("Commit: %v", err)
	}
	snap, err := store.Snapshot()
	if err != nil {
		tb.Fatalf("Snapshot: %v", err)
	}
	return New(snap), func() {
		_ = snap.Close()
		_ = store.Close()
	}
}

// TestSkippedSources compares the whole summary, and what Status keeps of
// it: the counts, and never the rows.
func TestSkippedSources(t *testing.T) {
	for _, tc := range []struct {
		name       string
		noCoverage bool
		records    []*schema.ExcludedFile
		want       *SkippedSources
	}{
		{
			name: "each reason",
			records: []*schema.ExcludedFile{
				{Path: "vendor", Reason: dirVendor, Detail: "vendor"},
				{Path: ".github", Reason: dirDotprefix, Detail: ".github"},
				{Path: "out", Reason: dirGitignored, Detail: "out"},
				{Path: "README.md", Reason: unsupportedExt, Detail: ".md", SizeBytes: 9},
				{Path: "NOTES.md", Reason: unsupportedExt, Detail: ".md", SizeBytes: 8},
				{Path: "ignored_test.go", Reason: gitignored, Detail: "ignored_test.go", SizeBytes: 7},
				{Path: "odd", Reason: unspecified},
				{Path: "tests/test_big.py", Reason: sizeLimit, Detail: "5242880 bytes > 4194304", SizeBytes: 5242880},
				{Path: "gen/big.go", Reason: sizeLimit, Detail: "5242881 bytes > 4194304", SizeBytes: 5242881},
				{Path: "a_test.go", Reason: buildTag, Detail: "darwin/arm64", SizeBytes: 6},
			},
			want: &SkippedSources{
				SourceFiles: 3,
				ByReason:    map[string]int64{"build-tag": 1, "size-limit": 2},
				TestFiles:   2,
				Files: []SkippedFile{
					{Path: "a_test.go", Reason: "build-tag", Detail: "darwin/arm64", SizeBytes: 6},
					{Path: "gen/big.go", Reason: "size-limit", Detail: "5242881 bytes > 4194304", SizeBytes: 5242881},
					{Path: "tests/test_big.py", Reason: "size-limit", Detail: "5242880 bytes > 4194304", SizeBytes: 5242880},
				},
				OtherPaths: map[string]int64{
					"dir-vendor": 1, "dir-dotprefix": 1, "dir-gitignored": 1,
					"unsupported-extension": 2, "gitignored": 1, "unspecified": 1,
				},
			},
		},
		{
			// The keys of the store order z.go first, because it is shorter.
			name: "path order",
			records: []*schema.ExcludedFile{
				{Path: "z.go", Reason: buildTag, Detail: "linux/amd64"},
				{Path: "a/long_name.go", Reason: buildTag, Detail: "linux/amd64"},
			},
			want: &SkippedSources{
				SourceFiles: 2,
				ByReason:    map[string]int64{"build-tag": 2},
				Files: []SkippedFile{
					{Path: "a/long_name.go", Reason: "build-tag", Detail: "linux/amd64"},
					{Path: "z.go", Reason: "build-tag", Detail: "linux/amd64"},
				},
				OtherPaths: map[string]int64{},
			},
		},
		{
			name: "no record",
			want: &SkippedSources{ByReason: map[string]int64{}, Files: []SkippedFile{}, OtherPaths: map[string]int64{}},
		},
		{
			name:       "a store without has_coverage",
			noCoverage: true,
			records:    []*schema.ExcludedFile{{Path: "a.go", Reason: buildTag}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e, closeStore := skippedEngine(t, t.TempDir(), !tc.noCoverage, tc.records...)
			defer closeStore()

			got, err := e.SkippedSources()
			if err != nil {
				t.Fatalf("SkippedSources: %v", err)
			}
			if diff := gocmp.Diff(tc.want, got); diff != "" {
				t.Errorf("summary (-want +got):\n%s", diff)
			}

			var counts *SkippedSources
			if tc.want != nil {
				counts = &SkippedSources{SourceFiles: tc.want.SourceFiles, ByReason: tc.want.ByReason, TestFiles: tc.want.TestFiles}
			}
			status, err := e.Status(t.Context())
			if err != nil {
				t.Fatalf("Status: %v", err)
			}
			if diff := gocmp.Diff(counts, status.Skipped); diff != "" {
				t.Errorf("Status.Skipped (-want +got):\n%s", diff)
			}
		})
	}
}

// TestSkippedSourcesProperty checks on random records that no record is
// lost or counted two times, and that the rows are in path order.
func TestSkippedSourcesProperty(t *testing.T) {
	reasons := schema.ExclusionReason(0).Descriptor().Values()
	base := t.TempDir()
	run := 0
	rapid.Check(t, func(t *rapid.T) {
		paths := rapid.SliceOfNDistinct(rapid.StringMatching(`[a-c]{1,3}(/[a-z_]{1,9})?(\.go|_test\.go|\.md)`), 0, 12, rapid.ID[string]).Draw(t, "paths")
		var records []*schema.ExcludedFile
		for _, p := range paths {
			i := rapid.IntRange(0, reasons.Len()-1).Draw(t, "reason")
			records = append(records, &schema.ExcludedFile{Path: p, Reason: schema.ExclusionReason(reasons.Get(i).Number())})
		}
		run++
		e, closeStore := skippedEngine(t, fmt.Sprintf("%s/%d", base, run), true, records...)
		defer closeStore()

		got, err := e.SkippedSources()
		if err != nil {
			t.Fatalf("SkippedSources: %v", err)
		}
		sum := func(m map[string]int64) (total int64) {
			for _, n := range m {
				total += n
			}
			return total
		}
		if sum(got.ByReason) != got.SourceFiles || int64(len(got.Files)) != got.SourceFiles {
			t.Fatalf("sourceFiles %d, sum of byReason %d, rows %d", got.SourceFiles, sum(got.ByReason), len(got.Files))
		}
		if total := got.SourceFiles + sum(got.OtherPaths); total != int64(len(records)) {
			t.Fatalf("the summary holds %d records of %d", total, len(records))
		}
		if !slices.IsSortedFunc(got.Files, func(a, b SkippedFile) int { return cmp.Compare(a.Path, b.Path) }) {
			t.Fatalf("the rows are not in path order: %+v", got.Files)
		}
	})
}
