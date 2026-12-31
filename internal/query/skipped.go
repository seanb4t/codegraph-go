package query

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/seanb4t/codegraph-go/internal/schema"
)

// reasonExtractionFailed is the reason of a file whose extraction failed. The
// other reasons are of schema.ExclusionName.
const reasonExtractionFailed = "extraction-failed"

// SkippedSources says which source files the index left out for their name or
// their size, or because their extraction failed. A symbol in such a file is
// in no answer. All the outputs of status and affected read this one summary.
//
// Files and OtherPaths are nil in the result of Status, and the JSON form
// leaves them out there. Engine.SkippedSources never gives nil for them, so
// the JSON form has [] and {} when they are empty.
type SkippedSources struct {
	SourceFiles int64 `json:"sourceFiles"`
	// ByReason counts the source files. The keys are of
	// schema.ExclusionName, as are those of OtherPaths, or
	// reasonExtractionFailed.
	ByReason map[string]int64 `json:"byReason"`
	// TestFiles is the number of source files that isTestPath takes. It
	// leaves out a Go file with an ignored name, which go test does not run.
	TestFiles int64 `json:"-"`
	// Files holds the source files in the order of their paths.
	Files []SkippedFile `json:"files,omitzero"`
	// OtherPaths counts the other skipped paths: pruned directories, ignored
	// files and files of no supported language.
	OtherPaths map[string]int64 `json:"otherPaths,omitzero"`
}

// SkippedFile is one source file that the index left out.
type SkippedFile struct {
	Path      string `json:"path"`
	Reason    string `json:"reason"`
	Detail    string `json:"detail"`
	SizeBytes int64  `json:"-"`
}

// SkippedSources reads the records of the skipped paths and of the files
// whose extraction failed. It gives nil for a store that does not record the
// skipped paths.
func (e *Engine) SkippedSources() (*SkippedSources, error) {
	meta, err := e.coverageMeta()
	if meta == nil || err != nil {
		return nil, err
	}
	s := &SkippedSources{
		ByReason:   make(map[string]int64),
		Files:      []SkippedFile{},
		OtherPaths: make(map[string]int64),
	}
	add := func(f SkippedFile, isTest bool) {
		s.SourceFiles++
		s.ByReason[f.Reason]++
		if isTest {
			s.TestFiles++
		}
		s.Files = append(s.Files, f)
	}

	files, err := e.reader.IterateFiles()
	if err != nil {
		return nil, err
	}
	defer files.Close()
	for files.Next() {
		if f := files.File(); extractionFailed(f) {
			add(SkippedFile{Path: f.GetPath(), Reason: reasonExtractionFailed, Detail: coverageExtractionDetail(f, e.repoRoot), SizeBytes: f.GetSizeBytes()},
				isTestPath(f.GetPath()))
		}
	}
	if err := files.Err(); err != nil {
		return nil, err
	}

	it, err := e.reader.IterateExcludedFiles()
	if err != nil {
		return nil, err
	}
	defer it.Close()
	for it.Next() {
		x := it.ExcludedFile()
		reason := schema.ExclusionName(x.GetReason())
		if !schema.IsSourceExclusion(x.GetReason()) {
			s.OtherPaths[reason]++
			continue
		}
		add(SkippedFile{Path: x.GetPath(), Reason: reason, Detail: x.GetDetail(), SizeBytes: x.GetSizeBytes()},
			x.GetReason() != schema.ExclusionReason_EXCLUSION_REASON_IGNORED_NAME && isTestPath(x.GetPath()))
	}
	if err := it.Err(); err != nil {
		return nil, err
	}
	// The keys of the store order the paths by their length first.
	slices.SortFunc(s.Files, func(a, b SkippedFile) int { return cmp.Compare(a.Path, b.Path) })
	return s, nil
}

// The lines of codegraph status --skipped that stand in place of a list.
const (
	// NoSkippedSourcesText says that SkippedSources holds no source file.
	NoSkippedSourcesText = "The index skipped no source file."
	// NoSkippedRecordText says that the store cannot tell.
	NoSkippedRecordText = "The index does not record skipped files; run codegraph index to record them."
)

// Summary is the text of the line that a status report prints about the
// skipped source files. It is empty when there is none, and when the store
// does not record them.
func (s *SkippedSources) Summary() string {
	if s == nil || s.SourceFiles == 0 {
		return ""
	}
	var reasons []string
	for _, kc := range sortedCounts(s.ByReason) {
		reasons = append(reasons, ReasonText(kc.Key)+" "+formatNumber(kc.Count))
	}
	return fmt.Sprintf("%s source %s (%s); list: codegraph status --skipped",
		formatNumber(s.SourceFiles), pluralize(int(s.SourceFiles), "file"), strings.Join(reasons, ", "))
}

// affectedNotes gives the notes of Affected about the skipped files: one for
// those among the given files, whose symbols the index does not know, and one
// for the test files. There is none when the store does not record them. A
// file whose name the go command ignores belongs to no build, so no test
// reaches it.
func (s *SkippedSources) affectedNotes(given map[string]bool) (notes []string) {
	if s == nil {
		return nil
	}
	var n int64
	for _, f := range s.Files {
		if given[f.Path] && f.Reason != schema.ExclusionName(schema.ExclusionReason_EXCLUSION_REASON_IGNORED_NAME) {
			n++
		}
	}
	if n > 0 {
		them := "it"
		if n > 1 {
			them = "them"
		}
		notes = append(notes, fmt.Sprintf("the index skipped %s given %s, so a test that reaches %s can be missing; see codegraph status --skipped",
			formatNumber(n), pluralize(int(n), "file"), them))
	}
	if s.TestFiles > 0 {
		notes = append(notes, fmt.Sprintf("the index skipped %s test %s, so a test can be missing; see codegraph status --skipped",
			formatNumber(s.TestFiles), pluralize(int(s.TestFiles), "file")))
	}
	return notes
}

// Text says why the index left the file out.
func (f SkippedFile) Text() string {
	switch f.Reason {
	case schema.ExclusionName(schema.ExclusionReason_EXCLUSION_REASON_BUILD_TAG):
		return ReasonText(f.Reason) + ", not in a " + f.Detail + " build"
	case schema.ExclusionName(schema.ExclusionReason_EXCLUSION_REASON_SIZE_LIMIT):
		return ReasonText(f.Reason) + ", " + formatNumber(f.SizeBytes) + " bytes"
	case reasonExtractionFailed:
		return ReasonText(f.Reason) + ", " + f.Detail
	default:
		return ReasonText(f.Reason)
	}
}

// ReasonText gives the name of a reason as the text output prints it.
func ReasonText(reason string) string {
	return strings.ReplaceAll(reason, "-", " ")
}

// RenderSkippedText renders the sections that codegraph status --skipped
// adds to RenderStatusText. s is the result of Engine.SkippedSources.
func RenderSkippedText(s *SkippedSources) string {
	if s == nil {
		return "\n" + NoSkippedRecordText + "\n"
	}
	var b strings.Builder
	if s.SourceFiles == 0 {
		b.WriteString("\n" + NoSkippedSourcesText + "\n")
	} else {
		b.WriteString("\nSkipped Source Files:\n")
		for _, f := range s.Files {
			fmt.Fprintf(&b, "  %s  %s\n", f.Path, f.Text())
		}
	}
	if len(s.OtherPaths) > 0 {
		b.WriteString("\nOther Skipped Paths:\n")
		for _, kc := range sortedCounts(s.OtherPaths) {
			fmt.Fprintf(&b, "  %s: %s\n", ReasonText(kc.Key), formatNumber(kc.Count))
		}
	}
	return b.String()
}
