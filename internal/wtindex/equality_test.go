package wtindex

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/seanb4t/codegraph-go/internal/indexer"
)

// copyTree copies the regular files under src to dst, without .git or
// .codegraph.
func copyTree(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Name() == ".git" || d.Name() == indexDirName {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		if d.IsDir() {
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dst, rel), data, 0o644)
	})
	if err != nil {
		t.Fatalf("copy %s: %v", src, err)
	}
}

// freshGraph indexes a copy of wt from scratch and returns its graph.
func freshGraph(t *testing.T, wt string) (nodes, edges []string) {
	t.Helper()
	copyRoot := t.TempDir()
	copyTree(t, wt, copyRoot)
	storeDir := filepath.Join(t.TempDir(), storeDirName)
	if _, err := indexer.Run(copyRoot, storeDir, indexer.Options{Quiet: true}); err != nil {
		t.Fatalf("index the copy: %v", err)
	}
	return graphOf(t, storeDir)
}

// TestSeededIndexEqualsFreshIndex is the change's acceptance test: a worktree
// index made from the main checkout's index holds the same graph as a fresh
// index of the worktree's files.
func TestSeededIndexEqualsFreshIndex(t *testing.T) {
	mainFiles := map[string]string{
		"caller.go":   "package wt\n\nfunc Caller() { Later() }\n",
		"changed.go":  "package wt\n\nfunc Changed() int { return 1 }\n",
		"removed.go":  "package wt\n\nfunc Removed() {}\n\nfunc UsesRemoved() { Removed() }\n",
		"types.go":    "package wt\n\ntype Shape interface{ Area() int }\n\ntype Square struct{}\n",
		"pkg/util.go": "package pkg\n\nfunc Util() {}\n",
	}
	cases := []struct {
		name        string
		lim         Limits
		wantPending bool
		wantRebuilt bool
	}{
		{"foreground sync", Limits{Foreground: 50, SeededFraction: 0}, false, false},
		{"background sync of the copy", Limits{Foreground: 1, SeededFraction: 1}, true, false},
		{"background index from scratch", Limits{Foreground: 1, SeededFraction: 0}, true, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mainRoot, wt := worktreeFixture(t, mainFiles)
			if err := os.Remove(filepath.Join(wt, "removed.go")); err != nil {
				t.Fatalf("remove: %v", err)
			}
			writeFiles(t, wt, map[string]string{
				"later.go":    "package wt\n\nfunc Later() {}\n",
				"changed.go":  "package wt\n\nimport \"example.com/wt/pkg\"\n\nfunc Changed() int { pkg.Util(); return Added() }\n\nfunc Added() int { return 2 }\n",
				"square.go":   "package wt\n\nfunc (Square) Area() int { return 4 }\n",
				"pkg/util.go": "package pkg\n\nfunc Util() { Helper() }\n\nfunc Helper() {}\n",
			})
			runGit(t, wt, "add", "-A")
			runGit(t, wt, "commit", "-m", "worktree changes")

			b, err := Prepare(context.Background(), wt, mainRoot, tc.lim)
			if err != nil {
				t.Fatalf("Prepare: %v", err)
			}
			if pending := !b.Ready; pending != tc.wantPending {
				t.Fatalf("Prepare pending = %v (%q); want %v", pending, b.Reason, tc.wantPending)
			}
			if exists(t, filepath.Join(wt, indexDirName)) == tc.wantPending {
				t.Fatalf("worktree index exists after Prepare = %v; want %v", !tc.wantPending, !tc.wantPending)
			}
			if err := b.Finish(context.Background()); err != nil {
				t.Fatalf("Finish: %v", err)
			}
			if !b.Ready || b.rebuilt != tc.wantRebuilt {
				t.Fatalf("after Finish: Ready %v, rebuilt %v; want true, %v", b.Ready, b.rebuilt, tc.wantRebuilt)
			}
			if dirs := seedDirs(t, wt); len(dirs) != 0 {
				t.Errorf("seed directories left in the worktree: %v", dirs)
			}

			gotNodes, gotEdges := graphOf(t, filepath.Join(wt, indexDirName, storeDirName))
			wantNodes, wantEdges := freshGraph(t, wt)
			if !slices.Contains(wantEdges, onlyCallerEdge(t)) {
				t.Fatalf("the fresh index lacks Caller -> Later, so this test would not catch a missed edge: %v", wantEdges)
			}
			if !slices.Equal(gotNodes, wantNodes) {
				t.Errorf("nodes differ from a fresh index:\nseeded %v\nfresh  %v", gotNodes, wantNodes)
			}
			if !slices.Equal(gotEdges, wantEdges) {
				t.Errorf("edges differ from a fresh index:\nonly seeded %v\nonly fresh  %v", minus(gotEdges, wantEdges), minus(wantEdges, gotEdges))
			}
		})
	}
}

func onlyCallerEdge(t *testing.T) string {
	t.Helper()
	return nodeID("Caller", "caller.go") + " calls " + nodeID("Later", "later.go")
}

// minus returns the elements of a that are not in b.
func minus(a, b []string) []string {
	var out []string
	for _, s := range a {
		if !slices.Contains(b, s) {
			out = append(out, s)
		}
	}
	return out
}

// pendingBuild returns a build that Prepare left to Finish, because the
// worktree changes two files and the foreground limit is 1.
func pendingBuild(t *testing.T) (b *Build, wt string) {
	t.Helper()
	return pendingBuildWith(t, nil)
}

// pendingBuildWith is pendingBuild for a worktree that also holds the
// files in extra, which Prepare sees.
func pendingBuildWith(t *testing.T, extra map[string]string) (b *Build, wt string) {
	t.Helper()
	mainRoot, wt := worktreeFixture(t, map[string]string{"base.go": "package wt\n\nfunc Base() {}\n"})
	writeFiles(t, wt, map[string]string{
		"only.go":  "package wt\n\nfunc OnlyHere() {}\n",
		"other.go": "package wt\n\nfunc Other() {}\n",
	})
	writeFiles(t, wt, extra)
	b, err := Prepare(context.Background(), wt, mainRoot, Limits{Foreground: 1, SeededFraction: 1})
	if err != nil {
		t.Fatalf("Prepare: %v", err)
	}
	if b.Ready {
		t.Fatalf("Prepare finished the index; want a pending build")
	}
	return b, wt
}

func TestFinishYieldsToExistingIndex(t *testing.T) {
	b, wt := pendingBuild(t)
	marker := filepath.Join(wt, indexDirName, "marker")
	writeFiles(t, wt, map[string]string{filepath.Join(indexDirName, "marker"): "theirs"})

	if err := b.Finish(context.Background()); err != nil {
		t.Fatalf("Finish: %v", err)
	}
	if !b.Ready {
		t.Errorf("Finish left the build pending; want ready, since the worktree has an index")
	}
	if got, err := os.ReadFile(marker); err != nil || string(got) != "theirs" {
		t.Errorf("existing index's marker = %q, %v; want it unchanged", got, err)
	}
	if exists(t, filepath.Join(wt, indexDirName, storeDirName)) {
		t.Errorf("Finish moved its store into the existing index")
	}
	if dirs := seedDirs(t, wt); len(dirs) != 0 {
		t.Errorf("seed directories left in the worktree: %v", dirs)
	}
}

// TestFinishReportsASeedDirectoryThatStaysWhenItYieldsToAnIndex checks that
// the removal error of the seed directory is not lost when another index is
// at the worktree root: Finish succeeds, and the build carries the error.
func TestFinishReportsASeedDirectoryThatStaysWhenItYieldsToAnIndex(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("a process that runs as root ignores directory permissions")
	}
	b, wt := pendingBuild(t)
	seed := b.dir.Path()
	writeFiles(t, wt, map[string]string{filepath.Join(indexDirName, "marker"): "theirs"})
	// A root without the write bit keeps its entries, so neither the rename
	// nor the removal of the seed directory can change the root. The build
	// itself works inside the seed directory.
	if err := os.Chmod(wt, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(wt, 0o755) })

	err := b.Finish(context.Background())

	if err != nil {
		t.Fatalf("Finish: %v", err)
	}
	if !b.Ready {
		t.Errorf("Finish did not report the worktree as ready")
	}
	if b.Warnings.AfterReplaceErr == nil || !strings.Contains(b.Warnings.AfterReplaceErr.Error(), seed) {
		t.Errorf("Build.Warnings.AfterReplaceErr = %v, want an error that names %s", b.Warnings.AfterReplaceErr, seed)
	}
}

// TestFinishKeepsTheSweepErrorOfPrepareApartFromItsError checks that a build
// that fails does not put the old seed directories that Prepare found into
// its error, and that the Build still holds them.
func TestFinishKeepsTheSweepErrorOfPrepareApartFromItsError(t *testing.T) {
	b, wt := pendingBuildWith(t, map[string]string{filepath.Join(seedPrefix+"123", lockName): ""})
	old := filepath.Join(wt, seedPrefix+"123")
	b.lim.SeededFraction = 0
	errBuild := errors.New("injected build error")
	orig := fullIndex
	fullIndex = func(string, string, indexer.Options) (indexer.Stats, error) {
		return indexer.Stats{}, errBuild
	}
	t.Cleanup(func() { fullIndex = orig })

	err := b.Finish(context.Background())

	if !errors.Is(err, errBuild) || strings.Contains(err.Error(), old) {
		t.Errorf("Finish = %v, want the error of the build alone", err)
	}
	if b.Warnings.SweepErr == nil || !strings.Contains(b.Warnings.SweepErr.Error(), old) {
		t.Errorf("Build.Warnings.SweepErr = %v, want an error that names %s", b.Warnings.SweepErr, old)
	}
}

// TestPrepareReturnsTheSweepErrorWithItsError checks the path where the seed
// directory cannot be made: the error does not hold the old seed
// directories, and the Build that comes with it does.
func TestPrepareReturnsTheSweepErrorWithItsError(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("a process that runs as root ignores directory permissions")
	}
	mainRoot, wt := worktreeFixture(t, map[string]string{"base.go": "package wt\n\nfunc Base() {}\n"})
	old := filepath.Join(wt, seedPrefix+"123")
	writeFiles(t, wt, map[string]string{filepath.Join(seedPrefix+"123", lockName): ""})
	if err := os.Chmod(wt, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(wt, 0o755) })

	b, err := Prepare(context.Background(), wt, mainRoot, testLimits)

	if err == nil || strings.Contains(err.Error(), old) {
		t.Fatalf("Prepare = %v, want an error that does not hold %s", err, old)
	}
	if b == nil || b.Warnings.SweepErr == nil || !strings.Contains(b.Warnings.SweepErr.Error(), old) {
		t.Fatalf("Prepare returned the Build %+v, want SweepErr to name %s", b, old)
	}
}

// failToRemoveSeed makes the root of the worktree read-only when it runs, so
// that the seed directory that exists by then can be emptied but not
// removed. It is called from a stub in the middle of Prepare or Finish.
func failToRemoveSeed(t *testing.T, wt string) {
	t.Helper()
	if err := os.Chmod(wt, 0o555); err != nil {
		t.Errorf("Chmod: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(wt, 0o755) })
}

// TestPreparedErrorsHoldTheFailedRemovalOfTheSeedDirectory checks each path
// where Prepare or Finish fails and removes the seed directory: the removal
// error is part of the error that comes back, and the old seed directories
// that Prepare found are in the SweepErr of the Build, not in the error.
func TestPreparedErrorsHoldTheFailedRemovalOfTheSeedDirectory(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("a process that runs as root ignores directory permissions")
	}
	errInjected := errors.New("injected error")
	oldSeed := map[string]string{filepath.Join(seedPrefix+"123", lockName): ""}
	fixture := func(t *testing.T) (mainRoot, wt string) {
		mainRoot, wt = worktreeFixture(t, map[string]string{"base.go": "package wt\n\nfunc Base() {}\n"})
		writeFiles(t, wt, oldSeed)
		return mainRoot, wt
	}
	for _, tc := range []struct {
		name string
		// run makes the failure and returns the Build and the error of
		// Prepare or Finish.
		run func(t *testing.T) (wt string, b *Build, err error)
		// want is the error that comes with the removal error.
		want error
	}{
		{"the copy of the index fails", func(t *testing.T) (string, *Build, error) {
			mainRoot, wt := fixture(t)
			orig := sameDevice
			sameDevice = func(string, string) (bool, error) {
				failToRemoveSeed(t, wt)
				return false, errInjected
			}
			t.Cleanup(func() { sameDevice = orig })
			b, err := Prepare(context.Background(), wt, mainRoot, testLimits)
			return wt, b, err
		}, errInjected},
		{"the sync of the copy fails", func(t *testing.T) (string, *Build, error) {
			mainRoot, wt := fixture(t)
			orig := syncIndex
			syncIndex = func(string, string, indexer.Options) (indexer.Stats, error) {
				failToRemoveSeed(t, wt)
				return indexer.Stats{}, errInjected
			}
			t.Cleanup(func() { syncIndex = orig })
			b, err := Prepare(context.Background(), wt, mainRoot, testLimits)
			return wt, b, err
		}, errInjected},
		{"the context ends before the index is placed", func(t *testing.T) (string, *Build, error) {
			mainRoot, wt := fixture(t)
			ctx, cancel := context.WithCancel(context.Background())
			orig := syncIndex
			syncIndex = func(string, string, indexer.Options) (indexer.Stats, error) {
				failToRemoveSeed(t, wt)
				cancel()
				return indexer.Stats{}, nil
			}
			t.Cleanup(func() { syncIndex = orig })
			b, err := Prepare(ctx, wt, mainRoot, testLimits)
			return wt, b, err
		}, context.Canceled},
		{"the build of Finish fails", func(t *testing.T) (string, *Build, error) {
			b, wt := pendingBuildWith(t, oldSeed)
			b.lim.SeededFraction = 0
			orig := fullIndex
			fullIndex = func(string, string, indexer.Options) (indexer.Stats, error) {
				failToRemoveSeed(t, wt)
				return indexer.Stats{}, errInjected
			}
			t.Cleanup(func() { fullIndex = orig })
			return wt, b, b.Finish(context.Background())
		}, errInjected},
	} {
		t.Run(tc.name, func(t *testing.T) {
			wt, b, err := tc.run(t)

			if !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, want it to hold %v", err, tc.want)
			}
			if !strings.Contains(err.Error(), "codegraph could not remove "+filepath.Join(wt, seedPrefix)) {
				t.Errorf("error = %v, want it to hold the failed removal of a seed directory under %s", err, wt)
			}
			old := filepath.Join(wt, seedPrefix+"123")
			if strings.Contains(err.Error(), old) {
				t.Errorf("error = %v, want it not to hold the old seed directory %s", err, old)
			}
			if b == nil || b.Warnings.SweepErr == nil || !strings.Contains(b.Warnings.SweepErr.Error(), old) {
				t.Errorf("the Build is %+v, want SweepErr to name %s", b, old)
			}
		})
	}
}

func TestFinishCancelled(t *testing.T) {
	b, wt := pendingBuild(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := b.Finish(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("Finish error = %v; want context.Canceled", err)
	}
	<-b.stopped
	if exists(t, filepath.Join(wt, indexDirName)) {
		t.Errorf("Finish placed an index after its context ended")
	}
	if dirs := seedDirs(t, wt); len(dirs) != 0 {
		t.Errorf("seed directories left in the worktree: %v", dirs)
	}
}

// TestFinishKeepsTheWarningsOfItsIndex checks that the errors of a step
// after the full index of Finish put its store in place, and of its clean-up
// of old scratch directories, reach Build.Warnings.AfterReplaceErr and Build.Warnings.SweepErr,
// and that Finish still succeeds.
func TestFinishKeepsTheWarningsOfItsIndex(t *testing.T) {
	b, wt := pendingBuild(t)
	// No changed fraction is small enough, so Finish indexes from scratch.
	b.lim.SeededFraction = 0
	errLate := errors.New("injected late error")
	errLeft := errors.New("injected leftover error")
	errPrior := errors.New("injected prior generation error")
	orig := fullIndex
	fullIndex = func(repoRoot, storeDir string, opts indexer.Options) (indexer.Stats, error) {
		stats, err := orig(repoRoot, storeDir, opts)
		stats.AfterReplaceErr = errLate
		stats.SweepErr = errLeft
		stats.PriorGenerationErr = errPrior
		return stats, err
	}
	t.Cleanup(func() { fullIndex = orig })

	if err := b.Finish(context.Background()); err != nil {
		t.Fatalf("Finish: %v", err)
	}
	if !b.rebuilt {
		t.Fatalf("Finish did not index from scratch, so the test did not reach the full index")
	}
	if !errors.Is(b.Warnings.AfterReplaceErr, errLate) {
		t.Errorf("Build.Warnings.AfterReplaceErr = %v, want the late error of the full index", b.Warnings.AfterReplaceErr)
	}
	if !errors.Is(b.Warnings.SweepErr, errLeft) {
		t.Errorf("Build.Warnings.SweepErr = %v, want the clean-up error of the full index", b.Warnings.SweepErr)
	}
	if !errors.Is(b.Warnings.PriorGenerationErr, errPrior) {
		t.Errorf("Build.Warnings.PriorGenerationErr = %v, want the prior generation error of the full index", b.Warnings.PriorGenerationErr)
	}
	if !b.Ready || !exists(t, filepath.Join(wt, indexDirName, storeDirName)) {
		t.Errorf("Finish did not place the index: Ready %v", b.Ready)
	}
}

// TestTheWarningsOfASyncReachTheBuild checks that the warnings of each sync
// that a build runs end in Build.Warnings: the sync of Prepare, when it
// succeeds and when it fails, and the seeded sync of Finish.
func TestTheWarningsOfASyncReachTheBuild(t *testing.T) {
	warning := errors.New("injected sync warning")
	errSync := errors.New("injected sync error")
	stub := func(err error) func(string, string, indexer.Options) (indexer.Stats, error) {
		return func(string, string, indexer.Options) (indexer.Stats, error) {
			return indexer.Stats{SweepErr: warning}, err
		}
	}
	for _, tc := range []struct {
		name string
		run  func(t *testing.T) (*Build, error)
		want error
	}{
		{"the sync of Prepare succeeds", func(t *testing.T) (*Build, error) {
			mainRoot, wt := worktreeFixture(t, map[string]string{"base.go": "package wt\n\nfunc Base() {}\n"})
			syncIndex = stub(nil)
			return Prepare(context.Background(), wt, mainRoot, testLimits)
		}, nil},
		{"the sync of Prepare fails", func(t *testing.T) (*Build, error) {
			mainRoot, wt := worktreeFixture(t, map[string]string{"base.go": "package wt\n\nfunc Base() {}\n"})
			syncIndex = stub(errSync)
			return Prepare(context.Background(), wt, mainRoot, testLimits)
		}, errSync},
		{"the seeded sync of Finish succeeds", func(t *testing.T) (*Build, error) {
			b, _ := pendingBuild(t)
			syncIndex = stub(nil)
			return b, b.Finish(context.Background())
		}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			orig := syncIndex
			t.Cleanup(func() { syncIndex = orig })

			b, err := tc.run(t)

			if !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
			if b == nil || !errors.Is(b.Warnings.SweepErr, warning) {
				t.Errorf("Build.Warnings = %+v, want a SweepErr that holds the warning of the sync", b)
			}
		})
	}
}
