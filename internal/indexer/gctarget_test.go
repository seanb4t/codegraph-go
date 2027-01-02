package indexer

import (
	"errors"
	"path/filepath"
	"runtime/debug"
	"runtime/metrics"
	"testing"

	"github.com/seanb4t/codegraph-go/internal/graphstore"
	"github.com/seanb4t/codegraph-go/internal/graphstore/storetest"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

// collectorOff is the collector target of a process whose collector is off.
const collectorOff = -1

// collectorTarget returns the collector target of the process, in percent.
func collectorTarget() int {
	sample := []metrics.Sample{{Name: "/gc/gogc:percent"}}
	metrics.Read(sample)
	return int(int64(sample[0].Value.Uint64()))
}

// setCollector gives the process the collector target percent and the
// environment the value gogc for GOGC, for the life of the test.
func setCollector(t *testing.T, gogc string, percent int) {
	t.Helper()
	t.Setenv("GOGC", gogc)
	old := debug.SetGCPercent(percent)
	t.Cleanup(func() { debug.SetGCPercent(old) })
	if got := collectorTarget(); got != percent {
		t.Fatalf("the collector target is %d before the run, want %d", got, percent)
	}
}

// requireTargets fails unless a hook of a run read the collector target at
// least one time, each read gave during, and the target is after now.
func requireTargets(t *testing.T, reads []int, during, after int) {
	t.Helper()
	if len(reads) == 0 {
		t.Error("no hook ran during the run")
	}
	for _, got := range reads {
		if got != during {
			t.Errorf("the collector target during the run is %d, want %d", got, during)
		}
	}
	if got := collectorTarget(); got != after {
		t.Errorf("the collector target after the run is %d, want %d", got, after)
	}
}

// gcTargetRuns holds a full index and a sync, one that succeeds and one
// that fails of each. A run calls read while it works.
var gcTargetRuns = []struct {
	name string
	run  func(t *testing.T, read func())
}{
	{"A full index", func(t *testing.T, read func()) {
		root, storeDir := indexedRevisionTree(t)
		setHook(t, &onPass, func(string, *runState) { read() })
		if _, err := Run(root, storeDir, Options{}); err != nil {
			t.Fatalf("Run: %v", err)
		}
	}},
	{"A sync", func(t *testing.T, read func()) {
		root, storeDir := indexedRevisionTree(t)
		writeFile(t, filepath.Join(root, "pkg", "b.go"), "package pkg\n\nfunc B() { Extra() }\n")
		setSyncBeforeCommitHook(t, read)
		if _, err := Sync(root, storeDir, Options{}); err != nil {
			t.Fatalf("Sync: %v", err)
		}
	}},
	{"A full index that fails", func(t *testing.T, read func()) {
		root, storeDir := indexedRevisionTree(t)
		setHook(t, &onCommit, func(graphstore.Commit) error {
			read()
			return errInjectedCommitFailure
		})
		if _, err := Run(root, storeDir, Options{}); !errors.Is(err, errInjectedCommitFailure) {
			t.Fatalf("Run = %v, want the injected error", err)
		}
	}},
	{"A sync that fails", func(t *testing.T, read func()) {
		root, storeDir := indexedRevisionTree(t)
		setSyncBeforeLockHook(t, func() {
			read()
			storetest.SetExtractorRevision(t, storeDir, schema.ExtractorRevision+1)
		})
		if _, err := Sync(root, storeDir, Options{}); !errors.Is(err, ErrStoreNewer) {
			t.Fatalf("Sync = %v, want ErrStoreNewer", err)
		}
	}},
}

// TestGCTargetDuringRuns checks that a full index and a sync work with the
// low collector target, and that the target from before the run is back
// after it, also when the run fails.
func TestGCTargetDuringRuns(t *testing.T) {
	for _, tc := range gcTargetRuns {
		t.Run(tc.name, func(t *testing.T) {
			setCollector(t, "", 100)
			var reads []int
			tc.run(t, func() { reads = append(reads, collectorTarget()) })
			requireTargets(t, reads, 25, 100)
		})
	}
}

// TestGCTargetOfOverlappingRuns checks that the low target stays until the
// last of two runs ends, and that a restore that runs two times counts as
// one.
func TestGCTargetOfOverlappingRuns(t *testing.T) {
	setCollector(t, "", 70)
	require := func(when string, want int) {
		t.Helper()
		if got := collectorTarget(); got != want {
			t.Errorf("the collector target is %d %s, want %d", got, when, want)
		}
	}
	endFirst := lowerGCTarget()
	require("during the first run", 25)
	endSecond := lowerGCTarget()
	endFirst()
	endFirst()
	require("after the first run ended two times", 25)
	endSecond()
	require("after both runs", 70)

	endThird := lowerGCTarget()
	require("during a later run", 25)
	endThird()
	require("after the later run", 70)
}

// TestGCTargetKeepsGOGC checks that a run leaves the target alone when the
// user set GOGC, and that an empty GOGC counts as not set.
func TestGCTargetKeepsGOGC(t *testing.T) {
	for _, env := range []struct {
		gogc           string
		target, during int
	}{
		{"200", 200, 200},
		{"off", collectorOff, collectorOff},
		{"", 100, 25},
	} {
		for _, tc := range gcTargetRuns {
			t.Run("GOGC="+env.gogc+"/"+tc.name, func(t *testing.T) {
				setCollector(t, env.gogc, env.target)
				var reads []int
				tc.run(t, func() { reads = append(reads, collectorTarget()) })
				requireTargets(t, reads, env.during, env.target)
			})
		}
	}
}
