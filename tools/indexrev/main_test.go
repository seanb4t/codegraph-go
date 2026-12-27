package main

import (
	"bytes"
	"errors"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
)

const (
	testMod = "module example.com/m\n\ngo 1.27\n\nrequire (\n\tgithub.com/tree-sitter/go-tree-sitter v0.25.0\n\tgolang.org/x/mod v0.44.0\n)\n"
	testSrc = "package indexer\n\nfunc F() int {\n\tx := 1\n\treturn x\n}\n"
)

// baseTree is a tree with one source file in each directory of the
// indexer, one tree-sitter module and the package that holds the record.
func baseTree() map[string]string {
	return map[string]string{
		"go.mod":                  testMod,
		"internal/indexer/a.go":   testSrc,
		"internal/tomlline/t.go":  "package tomlline\n",
		"internal/schema/meta.go": "package schema\n",
	}
}

// with returns a copy of files with the changes applied. An empty content
// removes the file.
func with(files map[string]string, changes map[string]string) map[string]string {
	out := maps.Clone(files)
	for name, content := range changes {
		if content == "" {
			delete(out, name)
			continue
		}
		out[name] = content
	}
	return out
}

func writeTree(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, content := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func hashOf(t *testing.T, files map[string]string) string {
	t.Helper()
	in, err := hashInputs(writeTree(t, files))
	if err != nil {
		t.Fatal(err)
	}
	return in.hash
}

func TestHashInputs(t *testing.T) {
	base := baseTree()
	cases := []struct {
		name    string
		changes map[string]string
		equal   bool
	}{
		{"a changed statement", map[string]string{"internal/indexer/a.go": strings.Replace(testSrc, "x := 1", "x := 2", 1)}, false},
		{"comments and spacing", map[string]string{"internal/indexer/a.go": "// Package indexer.\npackage indexer\n\n// F returns one.\nfunc F() int {\n\tx  :=  1 // one\n\treturn x\n}\n"}, true},
		{"a comment line and a blank line between two statements", map[string]string{"internal/indexer/a.go": strings.Replace(testSrc, "\tx := 1\n", "\tx := 1\n\n\t// then\n", 1)}, true},
		{"a written semicolon", map[string]string{"internal/indexer/a.go": strings.Replace(testSrc, "\tx := 1\n", "\tx := 1;\n", 1)}, true},
		{"a go:build line", map[string]string{"internal/indexer/a.go": "//go:build linux\n\n" + testSrc}, false},
		{"a test file", map[string]string{"internal/indexer/a_test.go": "package indexer\n\nfunc G() {}\n"}, true},
		{"a file under testdata", map[string]string{"internal/indexer/testdata/fixture/b.go": "package fixture\n\nfunc G() {}\n"}, true},
		{"a second source file", map[string]string{"internal/indexer/resolve/b.go": "package resolve\n\nfunc G() {}\n"}, false},
		{"a renamed file", map[string]string{"internal/indexer/a.go": "", "internal/indexer/b.go": testSrc}, false},
		{"a statement of the manifest reader", map[string]string{"internal/tomlline/t.go": "package tomlline\n\nfunc G() {}\n"}, false},
		{"a file outside the indexer", map[string]string{"internal/query/q.go": "package query\n\nfunc Q() {}\n"}, true},
		{"a tree-sitter module version", map[string]string{"go.mod": strings.Replace(testMod, "go-tree-sitter v0.25.0", "go-tree-sitter v0.26.0", 1)}, false},
		{"the version of another module", map[string]string{"go.mod": strings.Replace(testMod, "x/mod v0.44.0", "x/mod v0.45.0", 1)}, true},
	}
	want := hashOf(t, base)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := hashOf(t, with(base, c.changes))
			if (got == want) != c.equal {
				t.Errorf("hash equal = %v, want %v", got == want, c.equal)
			}
		})
	}
	t.Run("the text of a go:build line", func(t *testing.T) {
		linux := hashOf(t, with(base, map[string]string{"internal/indexer/a.go": "//go:build linux\n\n" + testSrc}))
		darwin := hashOf(t, with(base, map[string]string{"internal/indexer/a.go": "//go:build darwin\n\n" + testSrc}))
		if linux == darwin {
			t.Error("two build constraints give one hash")
		}
	})
}

// indexrev runs the command on root and returns its exit code and output.
func indexrev(t *testing.T, root string, args ...string) (int, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := run(append([]string{"-root", root}, args...), &stdout, &stderr)
	return code, stdout.String() + stderr.String()
}

func committedRecord(t *testing.T, root string) (record, string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(recordPath))
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	rec, ok, err := readRecord(path)
	if err != nil || !ok {
		t.Fatalf("readRecord: ok = %v, err = %v", ok, err)
	}
	return rec, string(src)
}

func writeRecord(t *testing.T, path string, rec record) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, rec.source(), 0o644); err != nil {
		t.Fatal(err)
	}
}

// generated returns a tree whose record is current, with its record.
func generated(t *testing.T) (string, record) {
	t.Helper()
	root := writeTree(t, baseTree())
	if code, out := indexrev(t, root); code != 0 {
		t.Fatalf("first run: exit %d\n%s", code, out)
	}
	rec, _ := committedRecord(t, root)
	return root, rec
}

// writeCurrentRecord writes a record with the hash of the inputs under
// root as the committed record.
func writeCurrentRecord(t *testing.T, root string) {
	t.Helper()
	in, err := hashInputs(root)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, filepath.FromSlash(recordPath))
	if err := os.WriteFile(path, record{revision: 1, hash: in.hash}.source(), 0o644); err != nil {
		t.Fatal(err)
	}
}

func changeSource(t *testing.T, root string) {
	t.Helper()
	path := filepath.Join(root, "internal", "indexer", "a.go")
	if err := os.WriteFile(path, []byte(strings.Replace(testSrc, "x := 1", "x := 2", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
}

func baseRecord(t *testing.T, rec record) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "base.go")
	writeRecord(t, path, rec)
	return path
}

func TestGenerateKeepsOrRaisesByOne(t *testing.T) {
	otherHash := strings.Repeat("0", 64)

	t.Run("no record gives the revision 1", func(t *testing.T) {
		_, rec := generated(t)
		if rec.revision != 1 {
			t.Errorf("revision = %d, want 1", rec.revision)
		}
	})
	t.Run("an equal hash leaves the file as it is", func(t *testing.T) {
		root, _ := generated(t)
		path := filepath.Join(root, filepath.FromSlash(recordPath))
		_, before := committedRecord(t, root)
		marked := before + "\n// kept\n"
		if err := os.WriteFile(path, []byte(marked), 0o644); err != nil {
			t.Fatal(err)
		}
		if code, out := indexrev(t, root); code != 0 {
			t.Fatalf("exit %d\n%s", code, out)
		}
		if _, after := committedRecord(t, root); after != marked {
			t.Errorf("the second run wrote the record again:\n%s", after)
		}
	})
	t.Run("a new hash gives the committed revision plus one", func(t *testing.T) {
		root, first := generated(t)
		changeSource(t, root)
		if code, out := indexrev(t, root); code != 0 {
			t.Fatalf("exit %d\n%s", code, out)
		}
		rec, _ := committedRecord(t, root)
		if rec.revision != first.revision+1 || rec.hash == first.hash {
			t.Errorf("record = %+v after %+v, want one more revision and another hash", rec, first)
		}
	})
	t.Run("a base record with a higher revision gives that revision plus one", func(t *testing.T) {
		root, _ := generated(t)
		changeSource(t, root)
		base := baseRecord(t, record{revision: 7, hash: otherHash})
		if code, out := indexrev(t, root, "-base", base); code != 0 {
			t.Fatalf("exit %d\n%s", code, out)
		}
		if rec, _ := committedRecord(t, root); rec.revision != 8 {
			t.Errorf("revision = %d, want 8", rec.revision)
		}
	})
	t.Run("a current hash below the base record gives the base revision plus one", func(t *testing.T) {
		root, first := generated(t)
		base := baseRecord(t, record{revision: 7, hash: otherHash})
		if code, out := indexrev(t, root, "-base", base); code != 0 {
			t.Fatalf("exit %d\n%s", code, out)
		}
		rec, _ := committedRecord(t, root)
		if rec.revision != 8 || rec.hash != first.hash {
			t.Errorf("record = %+v, want the revision 8 and the hash %s", rec, first.hash)
		}
		if code, out := indexrev(t, root, "-check", "-base", base); code != 0 {
			t.Errorf("the check after the run: exit %d\n%s", code, out)
		}
	})
	t.Run("a source directory with no source file is an error that writes no record", func(t *testing.T) {
		for _, file := range []string{"internal/indexer/a.go", "internal/tomlline/t.go"} {
			root := writeTree(t, with(baseTree(), map[string]string{file: ""}))
			if code, out := indexrev(t, root); code == 0 || !strings.Contains(out, "found no source file under "+path.Dir(file)) {
				t.Errorf("without %s: exit %d, want a failure that names its directory\n%s", file, code, out)
			}
			if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(recordPath))); !errors.Is(err, fs.ErrNotExist) {
				t.Errorf("without %s: the run wrote a record: Stat = %v", file, err)
			}
		}
	})
	t.Run("an argument that is no flag is an error that writes nothing", func(t *testing.T) {
		root, _ := generated(t)
		_, before := committedRecord(t, root)
		changeSource(t, root)
		if code, out := indexrev(t, root, "check"); code == 0 || !strings.Contains(out, `unexpected argument "check"`) {
			t.Errorf("exit %d, want a failure that names the argument\n%s", code, out)
		}
		if _, after := committedRecord(t, root); after != before {
			t.Errorf("the run wrote the record:\n%s", after)
		}
	})
	t.Run("a record with conflict markers is an error that writes nothing", func(t *testing.T) {
		root, first := generated(t)
		path := filepath.Join(root, filepath.FromSlash(recordPath))
		conflict := "<<<<<<< HEAD\n" + string(first.source()) + "=======\n" + string(record{revision: 5, hash: otherHash}.source()) + ">>>>>>> main\n"
		if err := os.WriteFile(path, []byte(conflict), 0o644); err != nil {
			t.Fatal(err)
		}
		code, out := indexrev(t, root)
		if code == 0 || !strings.Contains(out, "take the side of main") || !strings.Contains(out, "task indexer:revision") {
			t.Errorf("exit %d, want a failure that names the side of main and the task\n%s", code, out)
		}
		if after, err := os.ReadFile(path); err != nil || string(after) != conflict {
			t.Errorf("the run changed the record: err = %v\n%s", err, after)
		}
	})
}

func TestCheck(t *testing.T) {
	otherHash := strings.Repeat("0", 64)

	t.Run("a current record passes and reports its inputs", func(t *testing.T) {
		root, _ := generated(t)
		code, out := indexrev(t, root, "-check")
		if code != 0 || !strings.Contains(out, "indexrev: hashed 2 source files and 1 modules") {
			t.Errorf("exit %d, want 0 and the count line\n%s", code, out)
		}
	})
	t.Run("a stale record fails, names the task and writes nothing", func(t *testing.T) {
		root, _ := generated(t)
		_, before := committedRecord(t, root)
		changeSource(t, root)
		code, out := indexrev(t, root, "-check")
		if code == 0 || !strings.Contains(out, "task indexer:revision") {
			t.Errorf("exit %d, want a failure that names the task\n%s", code, out)
		}
		if _, after := committedRecord(t, root); after != before {
			t.Errorf("the check wrote the record:\n%s", after)
		}
	})
	t.Run("a tree with no record fails", func(t *testing.T) {
		root := writeTree(t, baseTree())
		if code, out := indexrev(t, root, "-check"); code == 0 || !strings.Contains(out, "task indexer:revision") {
			t.Errorf("exit %d, want a failure that names the task\n%s", code, out)
		}
	})
	// The record of each of the next two cases holds the hash of the
	// inputs that are left, so only the count of the inputs fails it.
	t.Run("a source directory with no source file fails", func(t *testing.T) {
		root, _ := generated(t)
		if err := os.Remove(filepath.Join(root, "internal", "indexer", "a.go")); err != nil {
			t.Fatal(err)
		}
		writeCurrentRecord(t, root)
		if code, out := indexrev(t, root, "-check"); code == 0 || !strings.Contains(out, "found no source file under internal/indexer") {
			t.Errorf("exit %d, want a failure that names the directory\n%s", code, out)
		}
	})
	t.Run("a go.mod with no tree-sitter module fails", func(t *testing.T) {
		root, _ := generated(t)
		mod := strings.Replace(testMod, "\tgithub.com/tree-sitter/go-tree-sitter v0.25.0\n", "", 1)
		if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte(mod), 0o644); err != nil {
			t.Fatal(err)
		}
		writeCurrentRecord(t, root)
		if code, out := indexrev(t, root, "-check"); code == 0 || !strings.Contains(out, "and 0 modules") || !strings.Contains(out, "found no tree-sitter module") {
			t.Errorf("exit %d, want a failure for the count of the modules\n%s", code, out)
		}
	})
	t.Run("a record below the base record fails", func(t *testing.T) {
		root, rec := generated(t)
		base := baseRecord(t, record{revision: rec.revision + 1, hash: rec.hash})
		if code, out := indexrev(t, root, "-check", "-base", base); code == 0 || !strings.Contains(out, "task indexer:revision") {
			t.Errorf("exit %d, want a failure that names the task\n%s", code, out)
		}
	})
	t.Run("another hash than the base record at the same revision fails", func(t *testing.T) {
		root, rec := generated(t)
		base := baseRecord(t, record{revision: rec.revision, hash: otherHash})
		if code, out := indexrev(t, root, "-check", "-base", base); code == 0 || !strings.Contains(out, "task indexer:revision") {
			t.Errorf("exit %d, want a failure that names the task\n%s", code, out)
		}
	})
	t.Run("the hash of the base record at its revision passes", func(t *testing.T) {
		root, rec := generated(t)
		base := baseRecord(t, rec)
		if code, out := indexrev(t, root, "-check", "-base", base); code != 0 {
			t.Errorf("exit %d, want 0\n%s", code, out)
		}
	})
	t.Run("another hash above the base record passes", func(t *testing.T) {
		root, rec := generated(t)
		base := baseRecord(t, record{revision: rec.revision - 1, hash: otherHash})
		if code, out := indexrev(t, root, "-check", "-base", base); code != 0 {
			t.Errorf("exit %d, want 0\n%s", code, out)
		}
	})
}
