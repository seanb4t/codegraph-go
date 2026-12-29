package wtindex

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/seanb4t/codegraph-go/internal/graphstore"
	"github.com/seanb4t/codegraph-go/internal/graphstore/storetest"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

// storeRevision returns the indexer revision that the store at storeDir
// records.
func storeRevision(t *testing.T, storeDir string) uint32 {
	t.Helper()
	store, err := graphstore.Open(storeDir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer store.Close()
	r, err := store.Snapshot()
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
	defer r.Close()
	meta, err := r.GetMeta()
	if err != nil {
		t.Fatalf("GetMeta: %v", err)
	}
	return meta.GetExtractorRevision()
}

// TestSeedFromAnotherRevisionIsNotUsed checks that a worktree index does
// not start from a main store that another indexer revision wrote. The
// index of the worktree is then built from scratch by this binary.
func TestSeedFromAnotherRevisionIsNotUsed(t *testing.T) {
	for _, tc := range []struct {
		name     string
		revision uint32
	}{
		{"a higher revision", schema.ExtractorRevision + 1},
		{"a lower revision", schema.ExtractorRevision - 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mainRoot, wt := worktreeFixture(t, map[string]string{"caller.go": "package wt\n\nfunc Caller() { Later() }\n"})
			storetest.SetExtractorRevision(t, filepath.Join(mainRoot, indexDirName, storeDirName), tc.revision)
			writeFiles(t, wt, map[string]string{"later.go": "package wt\n\nfunc Later() {}\n"})
			runGit(t, wt, "add", "-A")
			runGit(t, wt, "commit", "-m", "worktree changes")

			b, err := Prepare(t.Context(), wt, mainRoot, testLimits)
			if err != nil {
				t.Fatalf("Prepare: %v", err)
			}
			defer discard(t, b)
			if b.Ready || b.Reason != ReasonMainOutdated || b.seeded {
				t.Fatalf("Prepare = Ready %v, Reason %q, seeded %v; want pending, %q, not seeded", b.Ready, b.Reason, b.seeded, ReasonMainOutdated)
			}
			if err := b.Finish(t.Context()); err != nil {
				t.Fatalf("Finish: %v", err)
			}
			if !b.Ready || !b.rebuilt {
				t.Fatalf("after Finish: Ready %v, rebuilt %v; want an index that was built from scratch", b.Ready, b.rebuilt)
			}

			wtStore := filepath.Join(wt, indexDirName, storeDirName)
			gotNodes, gotEdges := graphOf(t, wtStore)
			wantNodes, wantEdges := freshGraph(t, wt)
			if !slices.Contains(wantEdges, onlyCallerEdge(t)) {
				t.Fatalf("the fresh index lacks Caller -> Later, so this test would not catch a missed edge: %v", wantEdges)
			}
			if !slices.Equal(gotNodes, wantNodes) {
				t.Errorf("nodes differ from a fresh index:\nworktree %v\nfresh    %v", gotNodes, wantNodes)
			}
			if !slices.Equal(gotEdges, wantEdges) {
				t.Errorf("edges differ from a fresh index:\nonly worktree %v\nonly fresh    %v", minus(gotEdges, wantEdges), minus(wantEdges, gotEdges))
			}
			if got := storeRevision(t, wtStore); got != schema.ExtractorRevision {
				t.Errorf("the worktree's store records the revision %d, want %d", got, schema.ExtractorRevision)
			}
		})
	}
}

// TestSeedFromAnotherSystemIsNotUsed checks that a worktree index does not
// start from a main store that a binary of another system wrote, whose edges
// go to the copies of that system.
func TestSeedFromAnotherSystemIsNotUsed(t *testing.T) {
	mainRoot, wt := worktreeFixture(t, map[string]string{"a.go": "package wt\n"})
	storetest.SetPlatform(t, filepath.Join(mainRoot, indexDirName, storeDirName), "plan9/386")
	b, err := Prepare(t.Context(), wt, mainRoot, testLimits)
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	defer discard(t, b)
	if b.Ready || b.Reason != ReasonMainOutdated || b.seeded {
		t.Fatalf("Prepare = Ready %v, Reason %q, seeded %v; want pending, %q, not seeded", b.Ready, b.Reason, b.seeded, ReasonMainOutdated)
	}
}
