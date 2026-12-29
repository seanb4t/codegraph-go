package indexer

import (
	"bytes"
	"errors"
	"path/filepath"
	"runtime"
	"testing"

	gocmp "github.com/google/go-cmp/cmp"

	"github.com/seanb4t/codegraph-go/internal/graphstore/storetest"
	"github.com/seanb4t/codegraph-go/internal/indexer/gobuild"
	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
	"github.com/seanb4t/codegraph-go/internal/testtree"
)

// edges checks all edges of kinds, as edgeLines gives them.
func edges(kinds []string, want ...string) func(*testing.T, *overloadGraph) {
	return func(t *testing.T, g *overloadGraph) {
		t.Helper()
		if diff := gocmp.Diff(append([]string{}, want...), edgeLines(g, kinds...)); diff != "" {
			t.Errorf("edges of the kinds %v (-want +got):\n%s", kinds, diff)
		}
	}
}

// TestGoBuildSyncEquivalence has one case for each scenario of a changed
// build constraint, which rebuilds the store, and one for another edit of a
// file with a constraint, which does not.
func TestGoBuildSyncEquivalence(t *testing.T) {
	const (
		slow, cgo, noCgo = "//go:build slow\n\n", "//go:build cgo\n\n", "//go:build !cgo\n\n"

		openFile  = "package m\n\nfunc Open() {}\n"
		mainFile  = "package m\n\nfunc run() { Open() }\n"
		dialFile  = "package m\n\nfunc Open() {}\n\nvar Dial = Open\n"
		connFile  = "package m\n\ntype Conn struct{}\n"
		withBaseA = "package m\n\ntype T struct{ BaseA }\n"
		withBaseB = "package m\n\ntype T struct{ BaseB }\n"
	)
	callEdges := []string{goextract.RefKindCalls}
	for _, tc := range []struct {
		syncCase
		// reparsed is the number of files that the sync must reparse. The
		// tree gets one more file, which no other one refers to, so that
		// only a rebuild reparses all of them.
		reparsed int
	}{
		{syncCase{
			name:  "A copy comes into view",
			files: map[string]string{"lib.go": slow + openFile, "main.go": mainFile},
			steps: []syncStep{edit("lib.go", openFile)},
			check: edges(callEdges, "calls main.go:run -> lib.go:Open"),
		}, 3},
		{syncCase{
			name:  "A copy goes out of view",
			files: map[string]string{"lib.go": openFile, "main.go": mainFile},
			steps: []syncStep{edit("lib.go", slow+openFile)},
			check: edges(callEdges),
		}, 3},
		{syncCase{
			name: "Two copies change places",
			files: map[string]string{
				"a.go": cgo + dialFile, "b.go": noCgo + dialFile,
				"main.go": "package m\n\nfunc run() {\n\tOpen()\n\tDial()\n}\n\nfunc dialer() any { return Dial }\n",
			},
			steps: []syncStep{edit("a.go", noCgo+dialFile), edit("b.go", cgo+dialFile)},
			check: edges([]string{goextract.RefKindCalls, goextract.RefKindReferences},
				"calls main.go:run -> b.go:Open",
				"references a.go:Dial -> a.go:Open", "references b.go:Dial -> b.go:Open",
				"references main.go:dialer -> b.go:Dial", "references main.go:run -> b.go:Dial"),
		}, 4},
		{syncCase{
			name: "The constraint of an interface",
			files: map[string]string{
				"a.go":         "package m\n\ntype Closer interface{ Close() }\n",
				"b_windows.go": "package m\n\ntype File struct{}\n\nfunc (File) Close() {}\n",
				"c.go":         "package m\n\ntype Sock struct{}\n\nfunc (Sock) Close() {}\n",
			},
			steps: []syncStep{edit("a.go", "//go:build linux\n\npackage m\n\ntype Closer interface{ Close() }\n")},
			check: edges([]string{goextract.EdgeKindImplements}, "implements c.go:Sock -> a.go:Closer"),
		}, 4},
		{syncCase{
			name: "A type behind a function",
			files: map[string]string{
				"a.go": cgo + withBaseA, "b.go": noCgo + withBaseB,
				"base.go": "package m\n\ntype BaseA struct{}\n\nfunc (BaseA) Foo() {}\n\ntype BaseB struct{}\n\nfunc (BaseB) Foo() {}\n",
				"mk.go":   "package m\n\nfunc mk() T { return T{} }\n",
				"main.go": "package m\n\nfunc run() { mk().Foo() }\n",
			},
			steps: []syncStep{edit("a.go", noCgo+withBaseA), edit("b.go", cgo+withBaseB)},
			check: edges(callEdges, "calls main.go:run -> base.go:BaseB.Foo", "calls main.go:run -> mk.go:mk"),
		}, 6},
		{syncCase{
			name: "A method in a third file",
			files: map[string]string{
				"a.go": cgo + connFile, "b.go": noCgo + connFile, "m.go": "package m\n\nfunc (Conn) Close() {}\n",
			},
			steps: []syncStep{edit("a.go", noCgo+connFile), edit("b.go", cgo+connFile)},
			check: edges([]string{goextract.RefKindContains}, "contains b.go:Conn -> m.go:Conn.Close"),
		}, 4},
		{syncCase{
			name: "An edit of the body",
			files: map[string]string{
				"lib.go": slow + openFile, "main.go": mainFile, "more.go": "package m\n\nfunc more() {}\n",
			},
			steps: []syncStep{edit("lib.go", slow+"package m\n\nfunc Open() { more() }\n")},
			check: edges(callEdges, "calls lib.go:Open -> more.go:more"),
		}, 1},
		{syncCase{
			// The hidden copy has the lower id, so a sync that loses the
			// constraint of an unchanged file takes it.
			name: "An edit beside two copies",
			files: map[string]string{
				"a.go": cgo + openFile, "b.go": noCgo + openFile, "main.go": mainFile,
			},
			steps: []syncStep{edit("main.go", mainFile+"\nfunc more() { Open() }\n")},
			check: edges(callEdges, "calls main.go:more -> a.go:Open", "calls main.go:run -> a.go:Open"),
		}, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.files["go.mod"], tc.files["other.go"] = goMod, "package m\n"
			if stats := tc.run(t); stats.FilesReparsed != tc.reparsed {
				t.Errorf("Sync reparsed %d files, want %d", stats.FilesReparsed, tc.reparsed)
			}
		})
	}

	t.Run("A limit on the changed files", func(t *testing.T) {
		root, storeDir := testtree.Write(t, map[string]string{"go.mod": goMod, "lib.go": openFile, "main.go": mainFile}), t.TempDir()
		if _, err := Run(root, storeDir, Options{}); err != nil {
			t.Fatalf("Run: %v", err)
		}
		before := storetest.ExportNormalized(t, storeDir, false)
		writeFile(t, filepath.Join(root, "lib.go"), slow+openFile)

		_, err := Sync(root, storeDir, Options{MaxChanged: 1})
		tooMany, ok := errors.AsType[*ErrTooManyChanges](err)
		if !ok || *tooMany != (ErrTooManyChanges{Changed: 2, Total: 2, Constraint: true}) {
			t.Fatalf("Sync (MaxChanged 1) error = %#v; want *ErrTooManyChanges with 2 of 2 files for a constraint", err)
		}
		if after := storetest.ExportNormalized(t, storeDir, false); !bytes.Equal(before, after) {
			reportFirstDiff(t, after, before)
		}
		if stats, err := Sync(root, storeDir, Options{MaxChanged: 2}); err != nil || stats.FilesReparsed != 2 {
			t.Errorf("Sync (MaxChanged 2) reparsed %d files with the error %v; want 2 and none", stats.FilesReparsed, err)
		}
	})
}

// TestSyncDropsEdgesToADeletedType checks the edges from the signature and
// the body of a function to a type whose file goes away or gets another name.
func TestSyncDropsEdgesToADeletedType(t *testing.T) {
	const conn = "package m\n\ntype Conn struct{}\n"
	kinds := []string{goextract.RefKindReturns, goextract.RefKindTypeOf, goextract.RefKindInstantiates}
	tree := func() map[string]string {
		return map[string]string{
			"go.mod": goMod, "conn.go": conn,
			// Each file has one kind of edge, so one kind does not bring
			// the file of another back.
			"var.go": "package m\n\nvar shared Conn\n",
			"mk.go":  "package m\n\nfunc mk() Conn { panic(0) }\n",
			"use.go": "package m\n\nfunc use() { _ = Conn{} }\n",
		}
	}
	runSyncCases(t, []syncCase{
		{
			name:  "The file is deleted",
			files: tree(),
			steps: []syncStep{drop("conn.go")},
			check: edges(kinds),
		},
		{
			name:  "The file gets the name of a system",
			files: tree(),
			steps: []syncStep{drop("conn.go"), edit("conn_"+runtime.GOOS+".go", conn)},
			check: edges(kinds,
				"instantiates use.go:use -> conn_"+runtime.GOOS+".go:Conn",
				"returns mk.go:mk -> conn_"+runtime.GOOS+".go:Conn",
				"type_of var.go:shared -> conn_"+runtime.GOOS+".go:Conn"),
		},
	})
}

// TestSyncRebuildsForAnotherSystem checks that a store of another system is
// rebuilt once, and that each commit of a sync records the system.
func TestSyncRebuildsForAnotherSystem(t *testing.T) {
	files := map[string]string{
		"open_linux.go": "package m\n\nfunc Open() {}\n", "open_darwin.go": "package m\n\nfunc Open() {}\n",
		"main.go": "package m\n\nfunc run() { Open() }\n",
	}
	root, storeDir, freshDir := testtree.Write(t, files), t.TempDir(), t.TempDir()
	writeFile(t, filepath.Join(root, "go.mod"), goMod)
	linux, darwin := Options{platform: platformOf("linux")}, Options{platform: platformOf("darwin")}
	if _, err := Run(root, storeDir, linux); err != nil {
		t.Fatalf("Run: %v", err)
	}
	sync := func(step string, opts Options, platform string, want int) {
		t.Helper()
		stats, err := Sync(root, storeDir, opts)
		if err != nil {
			t.Fatalf("Sync after %s: %v", step, err)
		}
		if stats.FilesReparsed != want {
			t.Errorf("Sync after %s reparsed %d files, want %d", step, stats.FilesReparsed, want)
		}
		if got := readMeta(t, storeDir).GetPlatform(); got != platform {
			t.Errorf("after %s the store records the platform %q, want %q", step, got, platform)
		}
	}

	sync("the move to another system", darwin, "darwin/amd64", len(files))
	if _, err := Run(root, freshDir, darwin); err != nil {
		t.Fatalf("Run (fresh): %v", err)
	}
	if synced, fresh := storetest.ExportNormalized(t, storeDir, true), storetest.ExportNormalized(t, freshDir, true); !bytes.Equal(synced, fresh) {
		reportFirstDiff(t, synced, fresh)
	}
	edges([]string{goextract.RefKindCalls}, "calls main.go:run -> open_darwin.go:Open")(t, readGraph(t, storeDir))

	writeFile(t, filepath.Join(root, "main.go"), files["main.go"])
	sync("a write of the same text", darwin, "darwin/amd64", 0)
	writeFile(t, filepath.Join(root, "main.go"), files["main.go"]+"\nfunc more() {}\n")
	sync("an edit of one file", darwin, "darwin/amd64", 1)
	sync("no edit", darwin, "darwin/amd64", 0)
	sync("the move to another architecture", Options{platform: gobuild.Platform{OS: "darwin", Arch: "arm64"}}, "darwin/arm64", len(files))
}
