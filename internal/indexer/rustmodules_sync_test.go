package indexer

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/seanb4t/codegraph-go/internal/graphstore/storetest"
	"github.com/seanb4t/codegraph-go/internal/indexer/goextract"
)

// TestRustModuleSyncEquivalence checks that a sync gives a name of an
// inline module or of a glob the declaration that a fresh index gives it.
func TestRustModuleSyncEquivalence(t *testing.T) {
	const (
		lib, util, other = "src/lib.rs", "src/util.rs", "src/other.rs"
		run              = "src/lib.rs:run"
		// both is a root file with a glob of each module.
		both = "mod util;\nmod other;\nuse crate::util::*;\nuse crate::other::*;\n"
		call = "fn run() { helper(); }\n"
	)
	fromUtil := hasEdges(goextract.RefKindCalls, map[string][]string{run: {"src/util.rs:helper"}})
	none := map[string][]string{}
	runSyncCases(t, []syncCase{
		{"a glob name comes later", inOneFile("mod util;\nuse crate::util::*;\n" + call),
			[]syncStep{edit(util, utilHelper)}, fromUtil},
		{"a second glob gives the name", inLib(map[string]string{util: utilHelper, other: "\n", lib: both + call}),
			[]syncStep{edit(other, utilHelper)}, hasEdges(goextract.RefKindCalls, none)},
		{"one of two glob declarations goes away", inLib(map[string]string{util: utilHelper, other: utilHelper, lib: both + call}),
			[]syncStep{edit(other, "\n")}, fromUtil},
		{"a glob file is deleted", inLib(map[string]string{util: utilHelper, other: utilHelper, lib: both + call}),
			[]syncStep{drop(other)}, fromUtil},
		{"a declaration loses its pub", inLib(map[string]string{util: utilHelper, other: utilHelper, lib: both + call}),
			[]syncStep{edit(other, "fn helper() {}\n")}, fromUtil},
		{"a private declaration of the module around goes away", inLib(map[string]string{
			util:                "mod tests;\nfn helper() {}\n",
			other:               utilHelper,
			"src/util/tests.rs": "use super::*;\nuse crate::other::*;\nfn t() { helper(); }\n",
		}), []syncStep{edit(util, "mod tests;\n")},
			hasEdges(goextract.RefKindCalls, map[string][]string{"src/util/tests.rs:t": {"src/other.rs:helper"}})},
		{"a method arrives in another module than its type", inLib(map[string]string{
			util: "pub struct T;\n", lib: "mod util;\nuse util::*;\nfn run(t: &T) { t.go(); }\n",
		}), []syncStep{edit(util, "pub struct T;\nmod ext { impl super::T { pub fn go(&self) {} } }\n")},
			hasEdges(goextract.RefKindCalls, map[string][]string{run: {"src/util.rs:ext::T.go"}})},
		{"a type arrives after its impl block in another module", inLib(map[string]string{
			util: "pub mod inner {}\nmod ext { impl super::inner::T { pub fn go(&self) {} } }\n",
			lib:  "mod util;\nuse crate::util::inner::T;\nfn run(t: &T) { t.go(); }\n",
		}), []syncStep{edit(util, "pub mod inner { pub struct T; }\nmod ext { impl super::inner::T { pub fn go(&self) {} } }\n")},
			hasEdges(goextract.RefKindCalls, map[string][]string{run: {"src/util.rs:ext::T.go"}})},
		{"a function of an inline module gets a second form", inLib(map[string]string{
			util: "pub mod inner { #[cfg(unix)] pub fn f(a: u8) {} }\n", lib: "mod util;\nfn run() { crate::util::inner::f(1); }\n",
		}), []syncStep{edit(util, "pub mod inner { #[cfg(unix)] pub fn f(a: u8) {}\n#[cfg(windows)] pub fn f(a: u16) {} }\n")},
			hasEdges(goextract.RefKindCalls, map[string][]string{run: {"src/util.rs:inner::f"}})},
		{"a type gets a supertype through a glob", inLib(map[string]string{
			util: "pub trait Area {}\nimpl Area { pub fn x(&self) {} }\n", other: "use crate::util::*;\npub struct Sq;\n",
			lib: "mod util;\nmod other;\nuse crate::other::Sq;\nfn run(s: &Sq) { s.x(); }\n",
		}), []syncStep{edit(other, "use crate::util::*;\npub struct Sq;\nimpl Area for Sq {}\n")},
			hasEdges(goextract.RefKindCalls, map[string][]string{run: {"src/util.rs:Area.x"}})},
		{"a second glob takes a supertype away", inLib(map[string]string{
			util: "pub trait Area {}\nimpl Area { pub fn x(&self) {} }\n", other: "",
			"src/shapes.rs": "use crate::util::*;\nuse crate::other::*;\npub struct Sq;\nimpl Area for Sq {}\n",
			lib:             "mod util;\nmod other;\nmod shapes;\nuse crate::shapes::Sq;\nfn run(s: &Sq) { s.x(); }\n",
		}), []syncStep{edit(other, "pub trait Area {}\n")}, hasEdges(goextract.RefKindCalls, none)},
		{"a type gets a supertype of an inline module", inLib(map[string]string{
			util: "pub mod inner { pub trait Area {} impl Area { pub fn x(&self) {} } }\npub struct Sq;\n",
			lib:  "mod util;\nuse crate::util::Sq;\nfn run(s: &Sq) { s.x(); }\n",
		}), []syncStep{edit(util, "pub mod inner { pub trait Area {} impl Area { pub fn x(&self) {} } }\npub struct Sq;\nimpl inner::Area for Sq {}\n")},
			hasEdges(goextract.RefKindCalls, map[string][]string{run: {"src/util.rs:inner::Area.x"}})},
		{"a second glob gives a trait", inLib(map[string]string{
			util: "pub trait Area {}\n", other: "\n", lib: both + "struct Sq;\nimpl Area for Sq {}\n",
		}), []syncStep{edit(other, "pub trait Area {}\n")}, hasEdges("implements", none)},
		{"an inline module gets another name", inLib(map[string]string{
			util: "pub mod inner { pub fn f() {} }\n", lib: "mod util;\nfn run() { crate::util::inner::f(); }\n",
		}), []syncStep{edit(util, "pub mod outer { pub fn f() {} }\n")}, hasEdges(goextract.RefKindCalls, none)},
	})
}

// TestRustGlobSyncSteps takes each step that changes one of two modules
// that three callers glob, from each state of the pair. After each step, the store must be the store of
// a fresh index, and it must hold no alias of a glob name.
func TestRustGlobSyncSteps(t *testing.T) {
	const private = "fn f(t: &T) {}\nstruct T;\nimpl T { fn go(&self) {} }\ntrait Area {}\n"
	public := strings.NewReplacer("fn ", "pub fn ", "struct ", "pub struct ", "trait ", "pub trait ").Replace(private)
	// states holds the text of a module, or "" for no file.
	states := []string{"", "\n", private, public, "pub mod inner {\n" + public + "}\n"}
	const globs = "use crate::a::*;\nuse crate::b::*;\n"
	caller := func(globs string) string {
		return globs + "struct H { t: T }\nfn run(t: &T, h: &H) { f(t); t.go(); h.t.go(); }\nstruct Sq;\nimpl Area for Sq {}\n"
	}
	files := inLib(map[string]string{
		"src/lib.rs":     "mod a;\nmod b;\n" + caller(globs) + "mod inner {\n" + caller(globs) + "}\n",
		"src/a/child.rs": caller("use super::*;\nuse crate::b::*;\n"),
	})

	// The record of a file holds the time of its last change. So each file
	// gets a time that depends on its state alone, and two trees of one
	// state have equal stores.
	base := time.Now().Add(-time.Hour).Truncate(time.Second)
	put := func(t *testing.T, root, path, text string, state int) {
		t.Helper()
		path = filepath.Join(root, path)
		if text == "" {
			if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			return
		}
		writeFile(t, path, text)
		at := base.Add(time.Duration(state) * time.Second)
		if err := os.Chtimes(path, at, at); err != nil {
			t.Fatal(err)
		}
	}
	type pair struct{ a, b int }
	enter := func(t *testing.T, root string, p pair) {
		t.Helper()
		put(t, root, "src/a.rs", states[p.a], p.a)
		put(t, root, "src/b.rs", states[p.b], p.b)
	}
	index := func(t *testing.T, p pair) (root, storeDir string) {
		t.Helper()
		root, storeDir = t.TempDir(), t.TempDir()
		for path, text := range files {
			put(t, root, path, text, 0)
		}
		enter(t, root, p)
		if _, err := Run(root, storeDir, Options{}); err != nil {
			t.Fatalf("Run: %v", err)
		}
		return root, storeDir
	}

	var pairs []pair
	fresh := map[pair][]byte{}
	resolved, unresolved := false, false
	for a := range states {
		for b := range states {
			p := pair{a, b}
			_, storeDir := index(t, p)
			pairs = append(pairs, p)
			fresh[p] = storetest.ExportNormalized(t, storeDir, true)
			if bytes.Contains(fresh[p], []byte("glob#")) {
				t.Errorf("the store of the state %v holds the alias of a glob name", p)
			}
			g := readGraph(t, storeDir)
			calls, implements := len(edgesByName(g, goextract.RefKindCalls)), len(edgesByName(g, "implements"))
			resolved = resolved || calls > 0 && implements > 0
			unresolved = unresolved || calls == 0 && implements == 0
		}
	}
	if !resolved || !unresolved {
		t.Fatalf("a state with edges: %t, a state with none: %t, want both", resolved, unresolved)
	}

	// The subtest of a state goes to each later state that differs in one
	// module, and back.
	for i, from := range pairs {
		t.Run(fmt.Sprint(from), func(t *testing.T) {
			t.Parallel()
			root, storeDir := index(t, from)
			at := from
			goTo := func(to pair) {
				enter(t, root, to)
				if _, err := Sync(root, storeDir, Options{}); err != nil {
					t.Fatalf("Sync: %v", err)
				}
				if !bytes.Equal(storetest.ExportNormalized(t, storeDir, true), fresh[to]) {
					t.Errorf("the sync from the state %v to %v does not give the store of a fresh index", at, to)
				}
				at = to
			}
			for _, to := range pairs[i+1:] {
				if to.a == from.a || to.b == from.b {
					goTo(to)
					goTo(from)
				}
			}
		})
	}
}
