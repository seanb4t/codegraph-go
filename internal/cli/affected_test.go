package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/seanb4t/codegraph-go/internal/query"
)

// setupIndexedFixtureWithTest is setupIndexedFixture (query_cli_test.go)
// plus one addition: gofixture ships no _test.go files (query_cli_test.go's
// TestAffectedCmd comment), so `affected` never has a real affected test to
// report. This variant writes a pkga_test.go that calls the same-package
// Alpha() BEFORE running init, so the BFS in query.Engine.Affected has a
// real isTestSymbol leaf (pkga/pkga_test.go's TestAlpha) to surface —
// letting the --quiet/--json/--filter assertions below exercise actual
// output instead of only the always-empty shape.
func setupIndexedFixtureWithTest(t *testing.T) string {
	t.Helper()

	dir := copyFixture(t)
	testFile := filepath.Join(dir, "pkga", "pkga_test.go")
	src := "package pkga\n\nimport \"testing\"\n\nfunc TestAlpha(t *testing.T) {\n\tif Alpha() != 1 {\n\t\tt.Fatal(\"unexpected Alpha() result\")\n\t}\n}\n"
	if err := os.WriteFile(testFile, []byte(src), 0o644); err != nil {
		t.Fatalf("write pkga_test.go: %v", err)
	}
	if _, _, err := execCmd("init", dir); err != nil {
		t.Fatalf("init fixture: unexpected error: %v", err)
	}
	return dir
}

// execCmdTimeout runs execCmdWithInput on a goroutine and fails the test
// (rather than hanging the whole suite until the go test binary's own
// timeout) if the command doesn't return within d — the explicit
// never-hang assertion for T-08-05-03 (bufio.Scanner over cmd.InOrStdin()
// must return on EOF for a piped/empty/closed stream, not block).
func execCmdTimeout(t *testing.T, d time.Duration, input string, args ...string) (stdout, stderr string, err error) {
	t.Helper()

	type result struct {
		stdout, stderr string
		err            error
	}
	done := make(chan result, 1)
	go func() {
		out, errOut, e := execCmdWithInput(input, args...)
		done <- result{out, errOut, e}
	}()

	select {
	case r := <-done:
		return r.stdout, r.stderr, r.err
	case <-time.After(d):
		t.Fatalf("affected %v: command did not return within %s — stdin read hung", args, d)
		return "", "", nil
	}
}

func TestAffectedStdinNeverHangs(t *testing.T) {
	dir := setupIndexedFixtureWithTest(t)

	out, _, err := execCmdTimeout(t, 5*time.Second, "pkga/pkga.go\n", "affected", "--stdin", "--quiet", "-p", dir)
	if err != nil {
		t.Fatalf("affected --stdin --quiet: unexpected error: %v", err)
	}
	if !strings.Contains(out, filepath.Join("pkga", "pkga_test.go")) {
		t.Fatalf("affected --stdin --quiet: expected %q in output, got %q", "pkga/pkga_test.go", out)
	}
}

func TestAffectedEmptyStdinNoArgs(t *testing.T) {
	// This branch resolves before query.OpenAt is ever called (08-05
	// action: "Handle zero input ... before opening the engine") — an
	// uninitialized directory proves no index is required for it.
	dir := t.TempDir()

	t.Run("non-quiet emits an advisory and exits 0", func(t *testing.T) {
		out, _, err := execCmdTimeout(t, 5*time.Second, "", "affected", "--stdin", "-p", dir)
		if err != nil {
			t.Fatalf("affected --stdin (empty): unexpected error: %v", err)
		}
		if !strings.Contains(out, "no files provided") {
			t.Fatalf("affected --stdin (empty): expected a %q advisory, got %q", "no files provided", out)
		}
	})

	t.Run("quiet emits nothing and exits 0", func(t *testing.T) {
		out, _, err := execCmdTimeout(t, 5*time.Second, "", "affected", "--stdin", "--quiet", "-p", dir)
		if err != nil {
			t.Fatalf("affected --stdin --quiet (empty): unexpected error: %v", err)
		}
		if strings.TrimSpace(out) != "" {
			t.Fatalf("affected --stdin --quiet (empty): expected empty stdout, got %q", out)
		}
	})
}

func TestAffectedQuietPathsOnly(t *testing.T) {
	dir := setupIndexedFixtureWithTest(t)

	out, _, err := execCmd("affected", "pkga/pkga.go", "-p", dir, "--quiet")
	if err != nil {
		t.Fatalf("affected --quiet: unexpected error: %v", err)
	}

	if strings.Contains(out, "affected test(s)") {
		t.Fatalf("affected --quiet: expected no summary line, got %q", out)
	}
	if strings.Contains(out, "⚠") {
		t.Fatalf("affected --quiet: expected no worktree notice glyph, got %q", out)
	}

	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	if len(lines) != 1 || lines[0] != filepath.ToSlash(filepath.Join("pkga", "pkga_test.go")) {
		t.Fatalf("affected --quiet: expected exactly [%q], got %+v", "pkga/pkga_test.go", lines)
	}
}

func TestAffectedJSONQuiet(t *testing.T) {
	dir := setupIndexedFixtureWithTest(t)

	out, _, err := execCmd("affected", "pkga/pkga.go", "-p", dir, "--json", "--quiet")
	if err != nil {
		t.Fatalf("affected --json --quiet: unexpected error: %v", err)
	}

	var result struct {
		Files         []string `json:"files"`
		AffectedTests []struct {
			Name     string `json:"name"`
			FilePath string `json:"filePath"`
		} `json:"affectedTests"`
	}
	if err := json.Unmarshal([]byte(out), &result); err != nil {
		t.Fatalf("affected --json --quiet: invalid JSON: %v\noutput: %s", err, out)
	}
	found := false
	for _, l := range result.AffectedTests {
		if l.Name == "TestAlpha" {
			found = true
		}
	}
	if !found {
		t.Fatalf("affected --json --quiet: expected %q among affectedTests, got %+v", "TestAlpha", result.AffectedTests)
	}
}

func TestAffectedStdinCRLFAndBlankLines(t *testing.T) {
	dir := setupIndexedFixtureWithTest(t)

	out, _, err := execCmdTimeout(t, 5*time.Second, "pkga/pkga.go\r\n\r\n  \r\n", "affected", "--stdin", "--quiet", "-p", dir)
	if err != nil {
		t.Fatalf("affected --stdin (CRLF+blank): unexpected error: %v", err)
	}
	if !strings.Contains(out, "pkga_test.go") {
		t.Fatalf("affected --stdin (CRLF+blank): expected pkga_test.go in output, got %q", out)
	}
}

// TestAffectedStdinLineTooLong pins CR-01 (iteration-2 re-review) and
// IN-03 (iteration-3 re-review) by asserting both sides of the boundary.
//
// CR-01: scanner.Buffer's two arguments must agree, or bufio.Scanner's
// documented max(maxArg, cap(buf)) ceiling silently raises the real limit
// past the intended one — a guard that reads as present but never fires.
// A line one byte over the cap must produce the documented "--stdin line
// exceeds maximum %d bytes" error rather than being silently accepted.
//
// IN-03: a line of exactly affectedStdinMaxLineBytes must be accepted, so
// the reported maximum is the real one.
func TestAffectedStdinLineTooLong(t *testing.T) {
	dir := setupIndexedFixtureWithTest(t)

	t.Run("line exceeding the cap by one byte errors", func(t *testing.T) {
		tooLong := strings.Repeat("a", affectedStdinMaxLineBytes+1) + "\n"
		_, _, err := execCmdTimeout(t, 5*time.Second, tooLong, "affected", "--stdin", "--quiet", "-p", dir)
		if err == nil {
			t.Fatalf("affected --stdin: expected error for %d-byte line (max %d), got nil", affectedStdinMaxLineBytes+1, affectedStdinMaxLineBytes)
		}
		if !strings.Contains(err.Error(), "exceeds maximum") {
			t.Fatalf("affected --stdin: expected 'exceeds maximum' error, got %v", err)
		}
	})

	t.Run("line at exactly the cap succeeds", func(t *testing.T) {
		// IN-03: a line of exactly affectedStdinMaxLineBytes must be
		// accepted, so the constant's name and the "exceeds maximum %d
		// bytes" message both state the true limit. This is the boundary
		// the scanner buffer's +1 delimiter budget exists to make
		// reachable: bufio.ScanLines has to buffer the trailing \n to
		// find the line break even though it strips it from the token,
		// so budgeting only affectedStdinMaxLineBytes would reject a
		// full-length line and leave the limit off by one.
		//
		// Pad a real path out to exactly that length with trailing filler
		// that still resolves to no matched file (harmless — we're only
		// asserting the absence of ErrTooLong here).
		atCap := "pkga/pkga.go" + strings.Repeat(" ", affectedStdinMaxLineBytes-len("pkga/pkga.go")-1) + "x\n"
		if len(atCap)-1 != affectedStdinMaxLineBytes {
			t.Fatalf("test setup bug: line is %d bytes, want %d", len(atCap)-1, affectedStdinMaxLineBytes)
		}
		_, _, err := execCmdTimeout(t, 5*time.Second, atCap, "affected", "--stdin", "--quiet", "-p", dir)
		if err != nil {
			t.Fatalf("affected --stdin: unexpected error for %d-byte line (cap %d): %v", affectedStdinMaxLineBytes, affectedStdinMaxLineBytes, err)
		}
	})
}

// TestAffectedStdinTooManyFiles pins WR-01 (iteration-2 re-review):
// collectAffectedFiles must actually reject input past
// query.MaxAffectedFiles via query.ValidateAffectedFiles (the single
// source of truth for the bound), not merely accept it silently. Prior to
// this fix the >MaxAffectedFiles rejection path had no test coverage at
// all.
func TestAffectedStdinTooManyFiles(t *testing.T) {
	dir := setupIndexedFixtureWithTest(t)

	var b strings.Builder
	for i := 0; i < query.MaxAffectedFiles+1; i++ {
		b.WriteString("nonexistent/file")
		b.WriteString(strconv.Itoa(i))
		b.WriteString(".go\n")
	}

	_, _, err := execCmdTimeout(t, 10*time.Second, b.String(), "affected", "--stdin", "--quiet", "-p", dir)
	if err == nil {
		t.Fatalf("affected --stdin: expected error for %d distinct files (max %d), got nil", query.MaxAffectedFiles+1, query.MaxAffectedFiles)
	}
	if !strings.Contains(err.Error(), "exceeds maximum") {
		t.Fatalf("affected --stdin: expected 'exceeds maximum' error, got %v", err)
	}
}

func TestAffectedFilter(t *testing.T) {
	dir := setupIndexedFixtureWithTest(t)

	t.Run("matching glob narrows to test paths", func(t *testing.T) {
		// filepath.Match's "*" does not cross a Separator, so the glob
		// must account for the "pkga/" directory component — matching
		// the filepath.Match glob semantics (not a ** dependency).
		out, _, err := execCmd("affected", "pkga/pkga.go", "-p", dir, "--quiet", "--filter", "*/*_test.go")
		if err != nil {
			t.Fatalf("affected --filter */*_test.go: unexpected error: %v", err)
		}
		if !strings.Contains(out, "pkga_test.go") {
			t.Fatalf("affected --filter */*_test.go: expected pkga_test.go, got %q", out)
		}
	})

	t.Run("non-matching glob yields an empty set", func(t *testing.T) {
		out, _, err := execCmd("affected", "pkga/pkga.go", "-p", dir, "--quiet", "--filter", "*.md")
		if err != nil {
			t.Fatalf("affected --filter *.md: unexpected error: %v", err)
		}
		if strings.TrimSpace(out) != "" {
			t.Fatalf("affected --filter *.md: expected empty output, got %q", out)
		}
	})
}

// TestAffectedNotesALanguageWithoutTestNames checks the plain, the quiet
// and the JSON output for a C file, whose tests no file name shows, and
// the plain output that holds both a test and a note.
func TestAffectedNotesALanguageWithoutTestNames(t *testing.T) {
	dir := t.TempDir()
	for name, src := range map[string]string{
		"a.c":        "int run(void) { return 1; }\n",
		"A.java":     "package app;\nclass A { void run() {} }\n",
		"ATest.java": "package app;\nclass ATest { void runs() { A a = new A(); a.run(); } }\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if out, _, err := execCmd("init", dir, "--quiet"); err != nil {
		t.Fatalf("init: %v\noutput: %s", err, out)
	}
	const note = "codegraph knows no usual file name of a C test, so it lists no test in a C file"

	for _, tc := range []struct {
		file, flag, want string
	}{
		{"A.java", "--color=never", "1 affected test(s):\n  runs (method) ATest.java:2\nnote: codegraph does not list a Java or Kotlin test in a file without a usual test name\n"},
		{"a.c", "--color=never", "no test files found\nnote: " + note + "\n"},
		{"a.c", "--quiet", ""},
		{"a.c", "--json", `{"files":["a.c"],"affectedTests":[],"notes":["` + note + `"]}` + "\n"},
	} {
		out, _, err := execCmd("affected", tc.file, "-p", dir, tc.flag)
		if err != nil {
			t.Fatalf("affected %s %s: %v", tc.file, tc.flag, err)
		}
		if out != tc.want {
			t.Errorf("affected %s %s = %q, want %q", tc.file, tc.flag, out, tc.want)
		}
	}
}
