package cli

import (
	"maps"
	"testing"

	"github.com/seanb4t/codegraph-go/internal/schema"
)

// TestAffectedNotesSkippedTests has one case for each scenario of the
// requirement, and compares the whole output of the plain form. A case with
// no args also compares the styled form, without its color codes.
func TestAffectedNotesSkippedTests(t *testing.T) {
	sources := map[string]string{
		"go.mod":     "module example.com/a\n\ngo 1.24\n",
		"a.go":       "package a\n\nfunc A() {}\n",
		"a_test.go":  "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) { A() }\n",
		"alone.go":   "package a\n\nfunc Alone() {}\n",
		"A.java":     "package app;\nclass A { void run() {} }\n",
		"ATest.java": "package app;\nclass ATest { void runs() { A a = new A(); a.run(); } }\n",
	}
	const (
		testOfA        = "1 affected test(s):\n  TestA (function) a_test.go:5\n"
		skipped329Note = "the index skipped 329 test files, so a test can be missing; see codegraph status --skipped"
	)
	goTests := skipped(329, "t/a%d_test.go", sizeLimit)

	for _, tc := range []struct {
		name    string
		records []*schema.ExcludedFile
		more    map[string]string
		file    string
		args    []string
		want    string
	}{
		{
			name:    "skipped test files",
			records: goTests,
			file:    "a.go",
			want:    testOfA + "note: " + skipped329Note + "\n",
		},
		{
			name: "one skipped test file of another language",
			records: []*schema.ExcludedFile{
				{Path: "tests/test_big.py", Reason: sizeLimit, SizeBytes: 5242880},
				{Path: "lib/big.py", Reason: sizeLimit, SizeBytes: 5242880},
			},
			file: "a.go",
			want: testOfA + "note: the index skipped 1 test file, so a test can be missing; see codegraph status --skipped\n",
		},
		{
			name:    "no affected test",
			records: goTests,
			file:    "alone.go",
			want:    "no test files found\nnote: " + skipped329Note + "\n",
		},
		{
			name: "a skipped file that is no test",
			records: []*schema.ExcludedFile{
				{Path: "lib/tables.go", Reason: sizeLimit, SizeBytes: 5242880},
				{Path: "ignored_test.go", Reason: gitignored},
			},
			file: "a.go",
			want: testOfA,
		},
		{
			name: "a test file whose extraction failed",
			more: map[string]string{"deep_test.go": deepGo},
			file: "a.go",
			want: testOfA + "note: the index skipped 1 test file, so a test can be missing; see codegraph status --skipped\n",
		},
		{
			name: "a given file whose extraction failed",
			more: map[string]string{"deep.go": deepGo},
			file: "deep.go",
			want: "no test files found\nnote: the index skipped 1 given file, so a test that reaches it can be missing; see codegraph status --skipped\n",
		},
		{
			name:    "given files that the index skipped",
			records: skipped(3, "big%d.go", sizeLimit),
			file:    "big0.go",
			args:    []string{"big1.go", "a.go"},
			want:    testOfA + "note: the index skipped 2 given files, so a test that reaches them can be missing; see codegraph status --skipped\n",
		},
		{
			name:    "a given test file that the index skipped",
			records: goTests,
			file:    "t/a0_test.go",
			want: "no test files found\nnote: the index skipped 1 given file, so a test that reaches it can be missing; see codegraph status --skipped\n" +
				"note: " + skipped329Note + "\n",
		},
		{
			name:    "a given file with an ignored name",
			records: []*schema.ExcludedFile{{Path: "_old.go", Reason: ignoredName}},
			file:    "_old.go",
			want:    "no test files affected\n",
		},
		{
			name:    "a test file with an ignored name",
			records: []*schema.ExcludedFile{{Path: "_old_test.go", Reason: ignoredName}},
			file:    "a.go",
			want:    testOfA,
		},
		{
			name:    "the note in JSON",
			records: goTests,
			file:    "a.go",
			args:    []string{"--json"},
			want: `{"files":["a.go"],"affectedTests":[{"name":"TestA","kind":"function","filePath":"a_test.go","startLine":5}],` +
				`"notes":["` + skipped329Note + `"]}` + "\n",
		},
		{
			name:    "two notes",
			records: goTests,
			file:    "A.java",
			want: "1 affected test(s):\n  runs (method) ATest.java:2\nnote: " + skipped329Note + "\n" +
				"note: codegraph does not list a Java or Kotlin test in a file without a usual test name\n",
		},
		{
			name:    "quiet",
			records: goTests,
			file:    "a.go",
			args:    []string{"--quiet"},
			want:    "a_test.go\n",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := maps.Clone(sources)
			maps.Copy(files, tc.more)
			dir := indexedWithSkipped(t, files, tc.records...)
			run := func(args ...string) string {
				out, _, err := execCmd(append([]string{"affected", tc.file, "-p", dir}, args...)...)
				if err != nil {
					t.Fatalf("affected %s %v: %v", tc.file, args, err)
				}
				return out
			}
			if got := run(tc.args...); got != tc.want {
				t.Errorf("affected %s %v:\n%q\nwant:\n%q", tc.file, tc.args, got, tc.want)
			}
			if tc.args != nil {
				return
			}
			if got := stripInstallSGR(run("--color=always")); got != tc.want {
				t.Errorf("styled affected %s:\n%q\nwant:\n%q", tc.file, got, tc.want)
			}
		})
	}
}
