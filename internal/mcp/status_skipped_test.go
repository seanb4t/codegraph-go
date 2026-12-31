package mcp

import (
	"cmp"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/seanb4t/codegraph-go/internal/graphstore/storetest"
	"github.com/seanb4t/codegraph-go/internal/schema"
)

// TestStatusToolSkippedLine compares the whole text of codegraph_status, so
// it also checks the place of the line and that no skipped file is named.
func TestStatusToolSkippedLine(t *testing.T) {
	text := func(line string) string {
		return "**CodeGraph Status**\n\n**Files indexed:** 1\n" + line +
			"**Total nodes:** 2\n**Total edges:** 1\n**Database size:** <SIZE> MB\n**Backend:** pebble\n" +
			"\n**Nodes by Kind:**\n- file: 1\n- function: 1\n" +
			"\n**Edges by Kind:**\n- contains: 1\n" +
			"\n**Languages:**\n- go: 1\n" +
			"\nIndex is up to date.\n"
	}
	const oneFile = "package a\n\nfunc A() {}\n"
	for _, tc := range []struct {
		name    string
		source  string // of a.go; oneFile when empty
		records []*schema.ExcludedFile
		want    string
	}{
		{
			name: "an index with skipped files",
			records: []*schema.ExcludedFile{
				{Path: "b_test.go", Reason: schema.ExclusionReason_EXCLUSION_REASON_BUILD_TAG, Detail: "linux/amd64"},
				{Path: "c_test.go", Reason: schema.ExclusionReason_EXCLUSION_REASON_BUILD_TAG, Detail: "linux/amd64"},
			},
			want: text("**Files skipped:** 2 source files (build tag 2); list: codegraph status --skipped\n"),
		},
		{
			name: "an index with no skipped source file",
			records: []*schema.ExcludedFile{
				{Path: "a.md", Reason: schema.ExclusionReason_EXCLUSION_REASON_UNSUPPORTED_EXTENSION, Detail: ".md"},
			},
			want: text(""),
		},
		{
			name:   "a file whose extraction failed",
			source: "package a\n\nvar deep = 1" + strings.Repeat(" + 1", 11_000) + "\n",
			want: "**CodeGraph Status**\n\n**Files indexed:** 1\n" +
				"**Files skipped:** 1 source file (extraction failed 1); list: codegraph status --skipped\n" +
				"**Total nodes:** 0\n**Total edges:** 0\n**Database size:** <SIZE> MB\n**Backend:** pebble\n" +
				"\n**Nodes by Kind:**\n\n**Edges by Kind:**\n\n**Languages:**\n- go: 1\n" +
				"\nIndex is up to date.\n",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte(cmp.Or(tc.source, oneFile)), 0o644); err != nil {
				t.Fatal(err)
			}
			indexFixture(t, dir)
			storetest.SetExcludedFiles(t, filepath.Join(dir, ".codegraph", "store"), tc.records...)

			s := BuildServer(true, map[string]bool{"status": true}, dir, dir)
			got := resultText(t, callTool(t, s, "codegraph_status", map[string]any{}))
			got = regexp.MustCompile(`[0-9.]+ MB`).ReplaceAllString(got, "<SIZE> MB")
			if got != tc.want {
				t.Errorf("codegraph_status:\n%q\nwant:\n%q", got, tc.want)
			}
		})
	}
}
