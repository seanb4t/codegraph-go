package query

import (
	"cmp"
	"errors"
	"slices"
	"strings"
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
func skippedEngine(t *testing.T, coverage bool, records ...*schema.ExcludedFile) *Engine {
	t.Helper()
	return skippedEngineWithFiles(t, coverage, nil, records...)
}

// skippedEngineWithFiles is skippedEngine for a store that also holds files.
func skippedEngineWithFiles(t *testing.T, coverage bool, files []*schema.File, records ...*schema.ExcludedFile) *Engine {
	t.Helper()
	store, err := graphstore.Open(t.TempDir())
	if err != nil {
		t.Fatalf("graphstore.Open: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	w, err := store.NewWriter()
	if err != nil {
		t.Fatalf("NewWriter: %v", err)
	}
	for _, r := range records {
		if err := w.PutExcludedFile(r); err != nil {
			t.Fatalf("PutExcludedFile: %v", err)
		}
	}
	for _, f := range files {
		if err := w.PutFile(f); err != nil {
			t.Fatalf("PutFile: %v", err)
		}
	}
	meta := schema.NewMeta()
	meta.HasCoverage = coverage
	if err := w.PutMeta(meta); err != nil {
		t.Fatalf("PutMeta: %v", err)
	}
	if err := w.Commit(); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	snap, err := store.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
	t.Cleanup(func() { _ = snap.Close() })
	return New(snap)
}

// skippedReader is a Reader whose files and records of skipped paths are in
// memory. The iterator of the records gives them in their order and then ends
// with err, and that of the files ends with filesErr.
type skippedReader struct {
	graphstore.Reader
	files    []*schema.File
	filesErr error
	records  []*schema.ExcludedFile
	err      error
}

func (r *skippedReader) IterateFiles() (graphstore.FileIterator, error) {
	return &fileIterator{files: r.files, err: r.filesErr}, nil
}

type fileIterator struct {
	graphstore.FileIterator
	files   []*schema.File
	current *schema.File
	err     error
}

func (it *fileIterator) Next() bool {
	if len(it.files) == 0 {
		return false
	}
	it.current, it.files = it.files[0], it.files[1:]
	return true
}

func (it *fileIterator) File() *schema.File { return it.current }
func (it *fileIterator) Err() error         { return it.err }
func (it *fileIterator) Close() error       { return nil }

func (r *skippedReader) GetMeta() (*schema.Meta, error) {
	meta := schema.NewMeta()
	meta.HasCoverage = true
	return meta, nil
}

func (r *skippedReader) IterateExcludedFiles() (graphstore.ExcludedFileIterator, error) {
	return &skippedIterator{records: r.records, err: r.err}, nil
}

type skippedIterator struct {
	graphstore.ExcludedFileIterator
	records []*schema.ExcludedFile
	current *schema.ExcludedFile
	err     error
}

func (it *skippedIterator) Next() bool {
	if len(it.records) == 0 {
		return false
	}
	it.current, it.records = it.records[0], it.records[1:]
	return true
}

func (it *skippedIterator) ExcludedFile() *schema.ExcludedFile { return it.current }
func (it *skippedIterator) Err() error                         { return it.err }
func (it *skippedIterator) Close() error                       { return nil }

// TestSkippedSources compares the whole summary, and what Status keeps of
// it: the counts, and never the rows.
func TestSkippedSources(t *testing.T) {
	root := t.TempDir()
	for _, tc := range []struct {
		name       string
		noCoverage bool
		files      []*schema.File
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
			name: "failed extractions",
			files: []*schema.File{
				{Path: "ok.go"},
				{Path: "z_test.go", SizeBytes: 7, Errors: []string{"nested too deep"}},
				{Path: "b.js", SizeBytes: 8, Errors: []string{"open " + root + "/b.js: no", "again"}},
				{Path: "c.js", SizeBytes: 9, Errors: []string{strings.Repeat("e", 257)}},
			},
			records: []*schema.ExcludedFile{{Path: "m.go", Reason: buildTag, Detail: "linux/amd64"}},
			want: &SkippedSources{
				SourceFiles: 4,
				ByReason:    map[string]int64{"build-tag": 1, "extraction-failed": 3},
				TestFiles:   1,
				Files: []SkippedFile{
					{Path: "b.js", Reason: "extraction-failed", Detail: "open ./b.js: no; again", SizeBytes: 8},
					{Path: "c.js", Reason: "extraction-failed", Detail: strings.Repeat("e", 256), SizeBytes: 9},
					{Path: "m.go", Reason: "build-tag", Detail: "linux/amd64"},
					{Path: "z_test.go", Reason: "extraction-failed", Detail: "nested too deep", SizeBytes: 7},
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
			e := skippedEngineWithFiles(t, !tc.noCoverage, tc.files, tc.records...)
			e.repoRoot = root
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

// TestSkippedSourcesReadError fails the read after the first record. Each
// caller has to give the error, because a short count looks complete.
func TestSkippedSourcesReadError(t *testing.T) {
	errRead := errors.New("the record does not decode")
	e := New(&skippedReader{
		Reader:  skippedEngine(t, true).reader,
		records: []*schema.ExcludedFile{{Path: "a_test.go", Reason: buildTag}},
		err:     errRead,
	})
	if _, err := e.SkippedSources(); !errors.Is(err, errRead) {
		t.Errorf("SkippedSources: err = %v, want %v", err, errRead)
	}
	if _, err := e.Status(t.Context()); !errors.Is(err, errRead) {
		t.Errorf("Status: err = %v, want %v", err, errRead)
	}
	if _, err := e.Affected([]string{"a.go"}, 0); !errors.Is(err, errRead) {
		t.Errorf("Affected: err = %v, want %v", err, errRead)
	}

	e = New(&skippedReader{Reader: skippedEngine(t, true).reader, filesErr: errRead})
	if _, err := e.SkippedSources(); !errors.Is(err, errRead) {
		t.Errorf("SkippedSources with an error of the files: err = %v, want %v", err, errRead)
	}
}

// TestSkippedSourcesProperty checks on random records that no record is
// lost or counted two times, and that the rows are in path order.
func TestSkippedSourcesProperty(t *testing.T) {
	reasons := schema.ExclusionReason(0).Descriptor().Values()
	rapid.Check(t, func(t *rapid.T) {
		paths := rapid.SliceOfNDistinct(rapid.StringMatching(`[a-c]{1,3}(/[a-z_]{1,9})?(\.go|_test\.go|\.md)`), 0, 12, rapid.ID[string]).Draw(t, "paths")
		var records []*schema.ExcludedFile
		var files []*schema.File
		failed := 0
		for _, p := range paths {
			if rapid.Bool().Draw(t, "in the index") {
				f := &schema.File{Path: p}
				if rapid.Bool().Draw(t, "failed") {
					f.Errors = []string{"an error"}
					failed++
				}
				files = append(files, f)
				continue
			}
			i := rapid.IntRange(0, reasons.Len()-1).Draw(t, "reason")
			records = append(records, &schema.ExcludedFile{Path: p, Reason: schema.ExclusionReason(reasons.Get(i).Number())})
		}

		got, err := New(&skippedReader{files: files, records: records}).SkippedSources()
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
		if total := got.SourceFiles + sum(got.OtherPaths); total != int64(len(records)+failed) {
			t.Fatalf("the summary holds %d records of %d", total, len(records)+failed)
		}
		if got.ByReason[reasonExtractionFailed] != int64(failed) {
			t.Fatalf("the summary holds %d failed files of %d", got.ByReason[reasonExtractionFailed], failed)
		}
		if !slices.IsSortedFunc(got.Files, func(a, b SkippedFile) int { return cmp.Compare(a.Path, b.Path) }) {
			t.Fatalf("the rows are not in path order: %+v", got.Files)
		}
	})
}

// TestDetailReplacesTheRootAtTheStartOfAPath: the path of the repository can
// occur again in a path below it.
func TestDetailReplacesTheRootAtTheStartOfAPath(t *testing.T) {
	for text, want := range map[string]string{
		"/app/b.js: no":                 "./b.js: no",
		"open /app/b.js: no":            "open ./b.js: no",
		"reading ./app/foo.py: no":      "reading ./app/foo.py: no",
		"reading ./pkg/app/foo.py: no":  "reading ./pkg/app/foo.py: no",
		"open /application/foo.py: no":  "open /application/foo.py: no",
		"open /app/app/b.js: /app/c.js": "open ./app/b.js: ./c.js",
	} {
		if got := coverageExtractionDetail(&schema.File{Errors: []string{text}}, "/app"); got != want {
			t.Errorf("the detail of %q is %q, want %q", text, got, want)
		}
	}
}
