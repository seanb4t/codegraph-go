package indexer

import (
	"bytes"
	"errors"
	"fmt"
	"path/filepath"
	"sync/atomic"
	"testing"

	gocmp "github.com/google/go-cmp/cmp"

	"github.com/seanb4t/codegraph-go/internal/graphstore"
	"github.com/seanb4t/codegraph-go/internal/graphstore/storetest"
	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/schema"
	"github.com/seanb4t/codegraph-go/internal/testtree"
)

// setSyncLimits sets the two limits of tooLargeForSync for the test, so
// that a small tree passes them.
func setSyncLimits(t *testing.T, files, percent int) {
	t.Helper()
	setHook(t, &fullIndexFiles, files)
	setHook(t, &fullIndexPercent, percent)
}

// countSyncParses returns a counter of the files that a sync parses before
// it ends or leaves the work to a full index. The files that a full index
// parses do not count.
func countSyncParses(t *testing.T) *atomic.Int64 {
	t.Helper()
	var n atomic.Int64
	setHook(t, &onRelease, func(_ string, _ int, state *runState) {
		if state == nil {
			n.Add(1)
		}
	})
	return &n
}

// apartTree is a tree of n Go files, f1.go to fn.go, that do not refer to
// each other.
func apartTree(n int) map[string]string {
	files := map[string]string{"go.mod": "module example.com/m\n\ngo 1.27\n"}
	for i := range n {
		files[fmt.Sprintf("f%d.go", i+1)] = fmt.Sprintf("package m\n\nfunc F%d() {}\n", i+1)
	}
	return files
}

// editApart changes the first n files of an apartTree.
func editApart(n int) []syncStep {
	var steps []syncStep
	for i := range n {
		steps = append(steps, edit(fmt.Sprintf("f%d.go", i+1), fmt.Sprintf("package m\n\nfunc F%d() { _ = 1 }\n", i+1)))
	}
	return steps
}

// callersTree is a tree of Go files. Three of them call Open, and one calls
// nothing. open.go has the source open, and is absent when that is empty.
func callersTree(open string) map[string]string {
	files := map[string]string{"go.mod": "module example.com/m\n\ngo 1.27\n", "apart.go": "package m\n\nfunc apart() {}\n"}
	for i := range 3 {
		files[fmt.Sprintf("use%d.go", i+1)] = fmt.Sprintf("package m\n\nfunc use%d() { Open() }\n", i+1)
	}
	if open != "" {
		files["open.go"] = open
	}
	return files
}

const openSource = "package m\n\nfunc Open() {}\n"

var callsOfOpen = edges([]string{goextract.RefKindCalls},
	"calls use1.go:use1 -> open.go:Open", "calls use2.go:use2 -> open.go:Open", "calls use3.go:use3 -> open.go:Open")

// dependentsCase is the edit of one file that three files call, so the
// first batch of the sync has four of the five files.
func dependentsCase() syncCase {
	return syncCase{
		name:  "The dependents of one change",
		files: callersTree(openSource),
		steps: []syncStep{edit("open.go", "package m\n\nfunc Open() { _ = 1 }\n")},
		check: callsOfOpen,
	}
}

// waveCase adds the declaration that three files wait on. The first batch
// of the sync has that file alone, and the next wave has the three others.
func waveCase() syncCase {
	return syncCase{
		name:  "A count that passes the limits in a wave",
		files: callersTree(""),
		steps: []syncStep{edit("open.go", openSource)},
		check: callsOfOpen,
	}
}

func TestTooLargeForSync(t *testing.T) {
	for _, tc := range []struct {
		reparse, files int
		want           bool
	}{
		{1001, 4000, true},
		{1000, 1200, false},
		{1001, 4004, false},
		{0, 0, false},
	} {
		if got := tooLargeForSync(tc.reparse, tc.files); got != tc.want {
			t.Errorf("tooLargeForSync(%d, %d) = %v, want %v", tc.reparse, tc.files, got, tc.want)
		}
	}
}

// TestSyncAboveTheLimits checks when a sync leaves its work to a full
// index, how many files it parsed before that, and that the store equals a
// fresh index either way.
func TestSyncAboveTheLimits(t *testing.T) {
	noCalls := edges([]string{goextract.RefKindCalls})
	// A ninth file calls into the first one, so it is a dependent of an edit
	// of that file, and the changed files alone are fewer than the batch.
	withUse := apartTree(8)
	withUse["use.go"] = "package m\n\nfunc use() { F1() }\n"
	for _, tc := range []struct {
		syncCase
		minFiles int
		// tooLarge is the count with which the sync stopped, or nil for a
		// sync that stays one.
		tooLarge *ReparseCount
		reparsed int
		// parsed counts the files that the sync parsed itself.
		parsed int64
	}{
		{
			syncCase{
				name: "Many changed files", files: withUse, steps: editApart(3),
				check: edges([]string{goextract.RefKindCalls}, "calls use.go:use -> f1.go:F1"),
			},
			2, &ReparseCount{Reparse: 3, Total: 9}, 9, 0,
		},
		{
			syncCase{name: "Exactly the number of files", files: apartTree(3), steps: editApart(2), check: noCalls},
			2, nil, 2, 2,
		},
		{
			syncCase{name: "Exactly the share of the files", files: apartTree(8), steps: editApart(2), check: noCalls},
			1, nil, 2, 2,
		},
		{dependentsCase(), 3, &ReparseCount{Reparse: 4, Total: 5}, 5, 0},
		{waveCase(), 3, &ReparseCount{Reparse: 4, Total: 5}, 5, 1},
		{
			syncCase{
				name: "Many deleted files", files: withUse, check: noCalls,
				steps: []syncStep{drop("f1.go"), drop("f2.go"), drop("f3.go"), drop("f4.go")},
			},
			2, nil, 1, 1,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setSyncLimits(t, tc.minFiles, 25)
			parsed := countSyncParses(t)
			stats := tc.run(t)
			if diff := gocmp.Diff(tc.tooLarge, stats.TooLargeForSync); diff != "" {
				t.Errorf("TooLargeForSync (-want +got):\n%s", diff)
			}
			if stats.FilesReparsed != tc.reparsed || parsed.Load() != tc.parsed {
				t.Errorf("FilesReparsed = %d, and the sync parsed %d files itself; want %d and %d",
					stats.FilesReparsed, parsed.Load(), tc.reparsed, tc.parsed)
			}
		})
	}
}

// TestSyncAboveTheLimitsFails checks that a full index that fails in place
// of a sync gives its error, no count, and the graph from before the sync.
func TestSyncAboveTheLimitsFails(t *testing.T) {
	setSyncLimits(t, 2, 25)
	root, storeDir := testtree.Write(t, apartTree(8)), t.TempDir()
	if _, err := Run(root, storeDir, Options{}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	before := storetest.ExportNormalized(t, storeDir, false)
	for _, s := range editApart(3) {
		writeFile(t, filepath.Join(root, s.path), *s.src)
	}
	setHook(t, &onCommit, func(graphstore.Commit) error { return errInjectedCommitFailure })

	stats, err := Sync(root, storeDir, Options{})
	if !errors.Is(err, errInjectedCommitFailure) {
		t.Errorf("Sync = %v, want the error of the full index", err)
	}
	if stats.TooLargeForSync != nil {
		t.Errorf("TooLargeForSync = %+v after a full index that failed, want nil", stats.TooLargeForSync)
	}
	if after := storetest.ExportNormalized(t, storeDir, false); !bytes.Equal(before, after) {
		reportFirstDiff(t, after, before)
	}
}

// TestSyncAboveTheLimitsOnly checks that a sync that runs a full index for
// another reason gives no count.
func TestSyncAboveTheLimitsOnly(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(t *testing.T, root, storeDir string)
	}{
		{"An older store", func(t *testing.T, _, storeDir string) {
			storetest.SetExtractorRevision(t, storeDir, schema.ExtractorRevision-1)
		}},
		{"A changed build constraint", func(t *testing.T, root, _ string) {
			writeFile(t, filepath.Join(root, "f1.go"), "//go:build slow\n\npackage m\n\nfunc F1() {}\n")
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root, storeDir := testtree.Write(t, apartTree(8)), t.TempDir()
			if _, err := Run(root, storeDir, Options{}); err != nil {
				t.Fatalf("Run: %v", err)
			}
			tc.change(t, root, storeDir)
			stats, err := Sync(root, storeDir, Options{})
			if err != nil || stats.FilesReparsed != 8 {
				t.Fatalf("Sync reparsed %d files with the error %v, want a full index of 8", stats.FilesReparsed, err)
			}
			if stats.TooLargeForSync != nil {
				t.Errorf("TooLargeForSync = %+v, want nil", stats.TooLargeForSync)
			}
		})
	}
}

// TestSyncLimitWithMaxChanged checks the sync of a caller that limits the
// changed files. Where another sync leaves the work to a full index, such a
// sync returns an error and changes nothing, unless the whole repository is
// within the limit of the caller.
func TestSyncLimitWithMaxChanged(t *testing.T) {
	many := syncCase{files: apartTree(8), steps: editApart(3)}
	for _, tc := range []struct {
		name string
		syncCase
		maxChanged int
		// refusal is the error of the sync, or nil for a full index.
		refusal *ErrTooManyChanges
		text    string
		parsed  int64
	}{
		{
			"The dependents pass the limits", dependentsCase(), 1,
			&ErrTooManyChanges{Changed: 4, Total: 5, Reparse: true},
			"indexer: 4 of 5 files to reparse, more than the sync limit allows", 0,
		},
		{
			"The dependents pass the limits late", waveCase(), 1,
			&ErrTooManyChanges{Changed: 4, Total: 5, Reparse: true},
			"indexer: 4 of 5 files to reparse, more than the sync limit allows", 1,
		},
		{
			"The changed files pass the limit of the caller", many, 2,
			&ErrTooManyChanges{Changed: 3, Total: 8},
			"indexer: 3 of 8 files changed, more than the sync limit allows", 0,
		},
		{"A repository at the limit of the caller", many, 8, nil, "", 0},
		{
			"A repository with one file more", many, 7,
			&ErrTooManyChanges{Changed: 3, Total: 8, Reparse: true},
			"indexer: 3 of 8 files to reparse, more than the sync limit allows", 0,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setSyncLimits(t, 2, 25)
			root, storeDir := testtree.Write(t, tc.files), t.TempDir()
			if _, err := Run(root, storeDir, Options{}); err != nil {
				t.Fatalf("Run: %v", err)
			}
			before := storetest.ExportNormalized(t, storeDir, false)
			for _, s := range tc.steps {
				writeFile(t, filepath.Join(root, s.path), *s.src)
			}
			parsed := countSyncParses(t)

			stats, err := Sync(root, storeDir, Options{MaxChanged: tc.maxChanged})
			if got := parsed.Load(); got != tc.parsed {
				t.Errorf("the sync parsed %d files itself, want %d", got, tc.parsed)
			}
			if tc.refusal == nil {
				if err != nil || stats.TooLargeForSync == nil {
					t.Fatalf("Sync = %+v with the error %v, want a full index because of the limits", stats, err)
				}
				requireSyncEqualsRun(t, root, storeDir)
				return
			}
			refusal, ok := errors.AsType[*ErrTooManyChanges](err)
			if !ok {
				t.Fatalf("Sync = %+v with the error %v, want *ErrTooManyChanges", stats, err)
			}
			if diff := gocmp.Diff(tc.refusal, refusal); diff != "" || err.Error() != tc.text {
				t.Errorf("the error of Sync is %q, want %q (-want +got):\n%s", err, tc.text, diff)
			}
			if after := storetest.ExportNormalized(t, storeDir, false); !bytes.Equal(before, after) {
				reportFirstDiff(t, after, before)
			}
		})
	}
}
