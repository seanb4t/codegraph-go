package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/seanb4t/codegraph-go/internal/graphstore/storetest"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

const (
	buildTag       = schema.ExclusionReason_EXCLUSION_REASON_BUILD_TAG
	sizeLimit      = schema.ExclusionReason_EXCLUSION_REASON_SIZE_LIMIT
	ignoredName    = schema.ExclusionReason_EXCLUSION_REASON_IGNORED_NAME
	unsupportedExt = schema.ExclusionReason_EXCLUSION_REASON_UNSUPPORTED_EXTENSION
	gitignored     = schema.ExclusionReason_EXCLUSION_REASON_GITIGNORED
	dirVendor      = schema.ExclusionReason_EXCLUSION_REASON_DIR_VENDOR
)

// skipped gives n records with reason. The path of record i is pattern
// with i in it.
func skipped(n int, pattern string, reason schema.ExclusionReason) []*schema.ExcludedFile {
	records := make([]*schema.ExcludedFile, n)
	for i := range records {
		records[i] = &schema.ExcludedFile{Path: fmt.Sprintf(pattern, i), Reason: reason, Detail: "darwin/arm64"}
	}
	return records
}

// writeSources writes the files of sources, path to text, below dir.
func writeSources(t *testing.T, dir string, sources map[string]string) {
	t.Helper()
	for name, text := range sources {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// indexedWithSkipped indexes sources in a new directory, and then makes
// records the only skipped paths of its store.
func indexedWithSkipped(t *testing.T, sources map[string]string, records ...*schema.ExcludedFile) (dir string) {
	t.Helper()
	dir = t.TempDir()
	writeSources(t, dir, sources)
	if out, _, err := execCmd("init", dir, "--quiet"); err != nil {
		t.Fatalf("init: %v\n%s", err, out)
	}
	storetest.SetExcludedFiles(t, filepath.Join(dir, codegraphDirName, storeDirName), records...)
	return dir
}

// oneFile is a source tree whose index has 1 file, 2 nodes and 1 edge, and
// no skipped path.
var oneFile = map[string]string{"a.go": "package a\n\nfunc A() {}\n"}

// statusOfOneFile is the plain output for oneFile. line goes after the line
// of the files, and sections to the end. Without both, it is the output for
// an index with no skipped source file.
func statusOfOneFile(line, sections string) string {
	return "CodeGraph Status\n\nProject: <DIR>\n\nIndex Statistics:\n" +
		"  Files:     1\n" + line +
		"  Nodes:     2\n  Edges:     1\n  DB Size:   <SIZE> MB\n  Backend:   pebble\n" +
		"Nodes by Kind:\n  file            1\n  function        1\n" +
		"Edges by Kind:\n  contains        1\n" +
		"Files by Language:\n  go              1\n" +
		"\nIndex is up to date.\n" + sections
}

// statusJSONOfOneFile is the JSON output for oneFile. skipped goes before
// the last brace.
func statusJSONOfOneFile(skipped string) string {
	return fmt.Sprintf(`{"initialized":true,"version":"%[1]d","projectPath":"","indexPath":"",`+
		`"fileCount":1,"nodeCount":2,"edgeCount":1,"dbSizeBytes":0,"backend":"pebble",`+
		`"nodesByKind":{"file":1,"function":1},"edgesByKind":{"contains":1},`+
		`"filesByLanguage":{"go":1},"languages":["go"],"pendingChanges":{"added":0,"modified":0,"removed":0},`+
		`"worktreeMismatch":null,"stale":false,"index":{"builtWithVersion":"%[1]d",`+
		`"builtWithExtractionVersion":%[2]d,"currentExtractionVersion":%[2]d,"reindexRecommended":false,`+
		`"state":"complete","pendingRefs":0}%[3]s}`, schema.SchemaVersion, schema.ExtractorRevision, skipped) + "\n"
}

var dbSizeBytesRegexp = regexp.MustCompile(`"dbSizeBytes":[0-9]+`)

// statusForms runs codegraph status on dir with args and gives its plain,
// its styled and its JSON output. The size of the store and the directory
// are masked, and the styled output has no color codes.
func statusForms(t *testing.T, dir string, args ...string) (plain, styled, jsonOut string) {
	t.Helper()
	run := func(flag string) string {
		out, _, err := execCmd(append([]string{"status", "-p", dir, flag}, args...)...)
		if err != nil {
			t.Fatalf("status %s %v: %v", flag, args, err)
		}
		return strings.ReplaceAll(out, dir, "<DIR>")
	}
	styled = run("--color=always")
	if !strings.Contains(styled, "\x1b[") {
		t.Fatalf("the styled output has no color code:\n%s", styled)
	}
	return maskDBSize(run("--color=never")), maskDBSize(stripInstallSGR(styled)),
		dbSizeBytesRegexp.ReplaceAllString(run("--json"), `"dbSizeBytes":0`)
}

// TestStatusSkippedForms has one case for each scenario of the
// requirements about codegraph status, and compares the whole output of
// each form.
func TestStatusSkippedForms(t *testing.T) {
	list := []*schema.ExcludedFile{
		{Path: "test/a_test.go", Reason: buildTag, Detail: "darwin/arm64", SizeBytes: 9},
		{Path: "gen/big.go", Reason: sizeLimit, Detail: "5242880 bytes > 4194304", SizeBytes: 5242880},
		{Path: "a.md", Reason: unsupportedExt, Detail: ".md"},
		{Path: "b.md", Reason: unsupportedExt, Detail: ".md"},
		{Path: "c.md", Reason: unsupportedExt, Detail: ".md"},
	}
	const listLine = "  Skipped:   2 source files (build tag 1, size limit 1); list: codegraph status --skipped\n"

	for _, tc := range []struct {
		name          string
		records       []*schema.ExcludedFile
		args          []string
		clearCoverage bool
		plain         string
		styled        string // the plain output when empty
		json          string
	}{
		{
			name:    "files with a build constraint and a large file",
			records: append(skipped(343, "t/a%d_test.go", buildTag), skipped(1, "big%d.go", sizeLimit)...),
			plain:   statusOfOneFile("  Skipped:   344 source files (build tag 343, size limit 1); list: codegraph status --skipped\n", ""),
			json:    statusJSONOfOneFile(`,"skipped":{"sourceFiles":344,"byReason":{"build-tag":343,"size-limit":1}}`),
		},
		{
			name:    "the order of the reasons",
			records: append(skipped(2, "big%d.go", sizeLimit), skipped(1, "a%d.go", buildTag)...),
			plain:   statusOfOneFile("  Skipped:   3 source files (size limit 2, build tag 1); list: codegraph status --skipped\n", ""),
			json:    statusJSONOfOneFile(`,"skipped":{"sourceFiles":3,"byReason":{"build-tag":1,"size-limit":2}}`),
		},
		{
			name:    "two reasons with one number",
			records: append(skipped(1, "big%d.go", sizeLimit), skipped(1, "a%d.go", buildTag)...),
			plain:   statusOfOneFile("  Skipped:   2 source files (build tag 1, size limit 1); list: codegraph status --skipped\n", ""),
			json:    statusJSONOfOneFile(`,"skipped":{"sourceFiles":2,"byReason":{"build-tag":1,"size-limit":1}}`),
		},
		{
			name:    "one skipped file",
			records: skipped(1, "a%d.go", buildTag),
			plain:   statusOfOneFile("  Skipped:   1 source file (build tag 1); list: codegraph status --skipped\n", ""),
			json:    statusJSONOfOneFile(`,"skipped":{"sourceFiles":1,"byReason":{"build-tag":1}}`),
		},
		{
			name: "paths of no supported language",
			records: slices.Concat(skipped(1359, "d/%d.md", unsupportedExt), skipped(10, "p%d/vendor", dirVendor),
				skipped(2, "ignored%d.go", gitignored)),
			plain: statusOfOneFile("", ""),
			json:  statusJSONOfOneFile(`,"skipped":{"sourceFiles":0,"byReason":{}}`),
		},
		{
			name:    "the counts in JSON",
			records: append(skipped(343, "t/a%d_test.go", buildTag), skipped(1359, "d/%d.md", unsupportedExt)...),
			plain:   statusOfOneFile("  Skipped:   343 source files (build tag 343); list: codegraph status --skipped\n", ""),
			json:    statusJSONOfOneFile(`,"skipped":{"sourceFiles":343,"byReason":{"build-tag":343}}`),
		},
		{
			name:    "the list",
			records: list,
			args:    []string{"--skipped"},
			plain: statusOfOneFile(listLine, "\nSkipped Source Files:\n"+
				"  gen/big.go  size limit, 5,242,880 bytes\n"+
				"  test/a_test.go  build tag, not in a darwin/arm64 build\n"+
				"\nOther Skipped Paths:\n"+
				"  unsupported extension: 3\n"),
			json: statusJSONOfOneFile(`,"skipped":{"sourceFiles":2,"byReason":{"build-tag":1,"size-limit":1},"files":[` +
				`{"path":"gen/big.go","reason":"size-limit","detail":"5242880 bytes \u003e 4194304"},` +
				`{"path":"test/a_test.go","reason":"build-tag","detail":"darwin/arm64"}],` +
				`"otherPaths":{"unsupported-extension":3}}`),
		},
		{
			name: "the order of the list",
			records: slices.Concat(skipped(2, "%d.md", unsupportedExt), skipped(2, "ignored%d.go", gitignored), []*schema.ExcludedFile{
				{Path: "z.go", Reason: buildTag, Detail: "linux/amd64"},
				{Path: "a/long_name.go", Reason: buildTag, Detail: "linux/amd64"},
			}),
			args: []string{"--skipped"},
			plain: statusOfOneFile("  Skipped:   2 source files (build tag 2); list: codegraph status --skipped\n", "\nSkipped Source Files:\n"+
				"  a/long_name.go  build tag, not in a linux/amd64 build\n"+
				"  z.go  build tag, not in a linux/amd64 build\n"+
				"\nOther Skipped Paths:\n"+
				"  gitignored: 2\n"+
				"  unsupported extension: 2\n"),
			json: statusJSONOfOneFile(`,"skipped":{"sourceFiles":2,"byReason":{"build-tag":2},"files":[` +
				`{"path":"a/long_name.go","reason":"build-tag","detail":"linux/amd64"},` +
				`{"path":"z.go","reason":"build-tag","detail":"linux/amd64"}],` +
				`"otherPaths":{"gitignored":2,"unsupported-extension":2}}`),
		},
		{
			name:  "no skipped path",
			args:  []string{"--skipped"},
			plain: statusOfOneFile("", "\nThe index skipped no source file.\n"),
			json:  statusJSONOfOneFile(`,"skipped":{"sourceFiles":0,"byReason":{},"files":[],"otherPaths":{}}`),
		},
		{
			name:    "no skipped source file beside another path",
			records: skipped(1359, "%d.md", unsupportedExt),
			args:    []string{"--skipped"},
			plain:   statusOfOneFile("", "\nThe index skipped no source file.\n\nOther Skipped Paths:\n  unsupported extension: 1,359\n"),
			json:    statusJSONOfOneFile(`,"skipped":{"sourceFiles":0,"byReason":{},"files":[],"otherPaths":{"unsupported-extension":1359}}`),
		},
		{
			name:    "a path with a control character",
			records: []*schema.ExcludedFile{{Path: "a\x1b[31m.go", Reason: buildTag, Detail: "linux\x1b[31m/amd64"}},
			args:    []string{"--skipped"},
			plain: statusOfOneFile("  Skipped:   1 source file (build tag 1); list: codegraph status --skipped\n",
				"\nSkipped Source Files:\n  a\x1b[31m.go  build tag, not in a linux\x1b[31m/amd64 build\n"),
			styled: statusOfOneFile("  Skipped:   1 source file (build tag 1); list: codegraph status --skipped\n",
				"\nSkipped Source Files:\n  a[31m.go  build tag, not in a linux[31m/amd64 build\n"),
			json: statusJSONOfOneFile(`,"skipped":{"sourceFiles":1,"byReason":{"build-tag":1},"files":[` +
				`{"path":"a\u001b[31m.go","reason":"build-tag","detail":"linux\u001b[31m/amd64"}],"otherPaths":{}}`),
		},
		{
			name:          "an index of an old version",
			clearCoverage: true,
			plain:         statusOfOneFile("", ""),
			json:          statusJSONOfOneFile(""),
		},
		{
			name:          "the list of an index of an old version",
			clearCoverage: true,
			args:          []string{"--skipped"},
			plain:         statusOfOneFile("", "\nThe index does not record skipped files; run codegraph index to record them.\n"),
			json:          statusJSONOfOneFile(""),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := indexedWithSkipped(t, oneFile, tc.records...)
			if tc.clearCoverage {
				storetest.ClearCoverage(t, filepath.Join(dir, codegraphDirName, storeDirName))
			}
			requireStatusForms(t, dir, tc.args, tc.plain, tc.styled, tc.json)
		})
	}

	// This scenario needs a walk: the index records the directory vendor
	// alone, as it does its own directory.
	t.Run("a directory that the walk does not enter", func(t *testing.T) {
		dir := indexedWithSkipped(t, oneFile)
		writeSources(t, dir, map[string]string{"vendor/x/x.go": "package x\n"})
		if out, _, err := execCmd("index", dir, "--quiet", "--force"); err != nil {
			t.Fatalf("index: %v\n%s", err, out)
		}
		requireStatusForms(t, dir, nil, statusOfOneFile("", ""), "",
			statusJSONOfOneFile(`,"skipped":{"sourceFiles":0,"byReason":{}}`))
		requireStatusForms(t, dir, []string{"--skipped"},
			statusOfOneFile("", "\nThe index skipped no source file.\n\nOther Skipped Paths:\n  dir dotprefix: 1\n  dir vendor: 1\n"), "",
			statusJSONOfOneFile(`,"skipped":{"sourceFiles":0,"byReason":{},"files":[],"otherPaths":{"dir-dotprefix":1,"dir-vendor":1}}`))
	})
}

// requireStatusForms compares each form of codegraph status on dir. An
// empty styled stands for the plain output.
func requireStatusForms(t *testing.T, dir string, args []string, plain, styled, jsonOut string) {
	t.Helper()
	if styled == "" {
		styled = plain
	}
	gotPlain, gotStyled, gotJSON := statusForms(t, dir, args...)
	for _, form := range []struct{ name, want, got string }{
		{"plain", plain, gotPlain}, {"styled", styled, gotStyled}, {"JSON", jsonOut, gotJSON},
	} {
		if form.got != form.want {
			t.Errorf("%s output of status %v:\n%q\nwant:\n%q", form.name, args, form.got, form.want)
		}
	}
}

// deepGo is a Go file that is nested too deeply for the index.
var deepGo = "package a\n\nvar deep = 1" + strings.Repeat(" + 1", 11_000) + "\n"

// TestStatusOfAFailedFile checks what status says about a file whose
// extraction failed.
func TestStatusOfAFailedFile(t *testing.T) {
	dir := indexedWithSkipped(t, map[string]string{"a.go": oneFile["a.go"], "gen/deep.go": deepGo},
		skipped(1, "big%d.go", sizeLimit)...)
	// The failed file has a file record and no node.
	twoFiles := strings.NewReplacer("Files:     1", "Files:     2", "go              1", "go              2",
		`"fileCount":1`, `"fileCount":2`, `"filesByLanguage":{"go":1}`, `"filesByLanguage":{"go":2}`)
	const line = "  Skipped:   2 source files (extraction failed 1, size limit 1); list: codegraph status --skipped\n"
	const counts = `,"skipped":{"sourceFiles":2,"byReason":{"extraction-failed":1,"size-limit":1}`

	requireStatusForms(t, dir, nil, twoFiles.Replace(statusOfOneFile(line, "")), "",
		twoFiles.Replace(statusJSONOfOneFile(counts+"}")))
	requireStatusForms(t, dir, []string{"--skipped"},
		twoFiles.Replace(statusOfOneFile(line, "\nSkipped Source Files:\n"+
			"  big0.go  size limit, 0 bytes\n"+
			"  gen/deep.go  extraction failed, nested more than 10,000 levels deep\n")), "",
		twoFiles.Replace(statusJSONOfOneFile(counts+`,"files":[`+
			`{"path":"big0.go","reason":"size-limit","detail":"darwin/arm64"},`+
			`{"path":"gen/deep.go","reason":"extraction-failed","detail":"nested more than 10,000 levels deep"}],"otherPaths":{}}`)))
}

// TestStatusAfterSyncOfAFailedFile checks that a file whose extraction
// failed does not make status recommend a sync. The expected output holds
// the line about an index that is up to date, and "stale":false.
func TestStatusAfterSyncOfAFailedFile(t *testing.T) {
	dir := t.TempDir()
	writeSources(t, dir, map[string]string{"a.go": oneFile["a.go"], "deep.go": deepGo})
	for _, args := range [][]string{{"init", dir, "--quiet"}, {"sync", dir}} {
		if out, _, err := execCmd(args...); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	twoFiles := strings.NewReplacer("Files:     1", "Files:     2", "go              1", "go              2",
		`"fileCount":1`, `"fileCount":2`, `"filesByLanguage":{"go":1}`, `"filesByLanguage":{"go":2}`)
	requireStatusForms(t, dir, nil,
		twoFiles.Replace(statusOfOneFile("  Skipped:   1 source file (extraction failed 1); list: codegraph status --skipped\n", "")), "",
		twoFiles.Replace(statusJSONOfOneFile(`,"skipped":{"sourceFiles":1,"byReason":{"extraction-failed":1}}`)))
}
