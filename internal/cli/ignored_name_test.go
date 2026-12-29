package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestStatusCountsIgnoredNames has one case for each scenario of the
// requirement about the Go files that the go command ignores by name.
func TestStatusCountsIgnoredNames(t *testing.T) {
	sources := map[string]string{
		"go.mod":    "module example.com/a\n\ngo 1.24\n",
		"a.go":      "package a\n\nfunc A() {}\n",
		"a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) { A() }\n",
	}
	index := func(t *testing.T, more map[string]string) string {
		t.Helper()
		dir := t.TempDir()
		writeSources(t, dir, sources)
		writeSources(t, dir, more)
		if out, _, err := execCmd("init", dir, "--quiet"); err != nil {
			t.Fatalf("init: %v\n%s", err, out)
		}
		return dir
	}
	run := func(t *testing.T, args ...string) string {
		t.Helper()
		out, _, err := execCmd(args...)
		if err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
		return out
	}
	skippedLine := func(t *testing.T, dir string) string {
		t.Helper()
		for line := range strings.Lines(run(t, "status", "-p", dir)) {
			if strings.HasPrefix(line, "  Skipped:") {
				return line
			}
		}
		return ""
	}
	files := func(t *testing.T, dir string) string {
		t.Helper()
		return run(t, "files", "-p", dir, "--format", "flat")
	}

	t.Run("a name with an underscore", func(t *testing.T) {
		dir := index(t, map[string]string{
			"_draft.go":      "package a\n\nfunc Draft() { A() }\n",
			"_draft_test.go": "package a\n\nimport \"testing\"\n\nfunc TestDraft(t *testing.T) { A() }\n",
		})
		if got, want := skippedLine(t, dir), "  Skipped:   2 source files (ignored name 2); list: codegraph status --skipped\n"; got != want {
			t.Errorf("status has the line %q, want %q", got, want)
		}
		without := index(t, nil)
		if got, want := files(t, dir), files(t, without); got != want {
			t.Errorf("files:\n%s\nwant those of the tree without the ignored files:\n%s", got, want)
		}
		want := run(t, "affected", "a.go", "-p", without)
		if !strings.Contains(want, "TestA") {
			t.Fatalf("affected a.go lists no test:\n%s", want)
		}
		if got := run(t, "affected", "a.go", "-p", dir); got != want {
			t.Errorf("affected a.go:\n%s\nwant:\n%s", got, want)
		}
	})

	t.Run("a name with a dot, and another language", func(t *testing.T) {
		dir := index(t, map[string]string{
			".gen.go":   "package a\n\nfunc Gen() {}\n",
			"_draft.py": "def draft():\n    pass\n",
		})
		if got, want := skippedLine(t, dir), "  Skipped:   1 source file (ignored name 1); list: codegraph status --skipped\n"; got != want {
			t.Errorf("status has the line %q, want %q", got, want)
		}
		if got, want := files(t, dir), "_draft.py (python)\na.go (go)\na_test.go (go)\n"; got != want {
			t.Errorf("files:\n%s\nwant:\n%s", got, want)
		}
	})

	t.Run("an edit of an ignored name", func(t *testing.T) {
		dir := index(t, map[string]string{"_draft.go": "package a\n"})
		const advice = "a sync is recommended"
		later := time.Now().Add(time.Hour)
		touch := func(name string) {
			t.Helper()
			if err := os.Chtimes(filepath.Join(dir, name), later, later); err != nil {
				t.Fatal(err)
			}
		}
		touch("_draft.go")
		if out := run(t, "status", "-p", dir); strings.Contains(out, advice) {
			t.Errorf("status recommends a sync after an edit of _draft.go:\n%s", out)
		}
		touch("a.go")
		if out := run(t, "status", "-p", dir); !strings.Contains(out, advice) {
			t.Errorf("status recommends no sync after an edit of a.go:\n%s", out)
		}
	})
}

// TestStatusAfterConstraintEdit checks that a file stays in the index when it
// gets a constraint of another build, so that status sees the edit.
func TestStatusAfterConstraintEdit(t *testing.T) {
	const advice = "a sync is recommended"
	run := func(args ...string) string {
		t.Helper()
		out, _, err := execCmd(args...)
		if err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
		return out
	}
	dir, lib := t.TempDir(), "package a\n\nfunc Lib() {}\n"
	writeSources(t, dir, map[string]string{"go.mod": "module example.com/a\n\ngo 1.24\n", "a.go": "package a\n", "lib.go": lib})
	run("init", dir, "--quiet")
	if out := run("status", "-p", dir); strings.Contains(out, advice) {
		t.Fatalf("status recommends a sync for a new index:\n%s", out)
	}
	writeSources(t, dir, map[string]string{"lib.go": "//go:build slow\n\n" + lib})
	later := time.Now().Add(time.Second)
	if err := os.Chtimes(filepath.Join(dir, "lib.go"), later, later); err != nil {
		t.Fatal(err)
	}
	if out := run("status", "-p", dir); !strings.Contains(out, advice) {
		t.Errorf("status recommends no sync after the edit:\n%s", out)
	}
	if err := os.Chtimes(filepath.Join(dir, "lib.go"), time.Now(), time.Now()); err != nil {
		t.Fatal(err)
	}
	run("sync", dir)
	if out := run("search", "Lib", "-p", dir); !strings.Contains(out, "lib.go:5") {
		t.Errorf("search Lib does not give the declaration in lib.go:\n%s", out)
	}
	if out := run("status", "-p", dir); strings.Contains(out, advice) {
		t.Errorf("status recommends a sync after a sync:\n%s", out)
	}
}
