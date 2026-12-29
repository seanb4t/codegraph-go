package discover

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/seanb4t/codegraph-go/internal/indexdir"
)

// Skip tells why a DirFilter skips a path.
type Skip int

const (
	// Keep means the filter does not skip the path.
	Keep Skip = iota
	// SkipName means the name rule of ShouldSkipDir skips the directory.
	SkipName
	// SkipIndex means the path is a part of the index of the root.
	SkipIndex
	// SkipIgnored means a git ignore rule of the work tree excludes the
	// path.
	SkipIgnored
	// SkipGoName means the go command ignores the Go file for its name.
	SkipGoName
)

// DirFilter is the path rule of a walk under one repository root. It skips
// the directories that ShouldSkipDir names, every part of the root's
// index that indexdir.Filter names, whatever its name, and every path that
// the git ignore rules of the root's work tree exclude. It also skips a Go
// file whose name the go command ignores. A zero DirFilter skips by name
// only.
//
// A DirFilter is safe for concurrent use, and its copies share one cache
// of ignore rules.
type DirFilter struct {
	index  indexdir.Filter
	ignore *ignoreRules
}

// NewDirFilter returns the DirFilter of root. Pass root as the walk will
// spell it: the filter compares the paths of the walk to root. On an error
// it returns the zero DirFilter and an error that wraps the error of
// indexdir.NewFilter, such as an *indexdir.OutsideRootError for an index
// outside root.
func NewDirFilter(root string) (DirFilter, error) {
	index, err := indexdir.NewFilter(root)
	if err != nil {
		return DirFilter{}, fmt.Errorf("discover: %w", err)
	}
	ignore, err := newIgnoreRules(root)
	if err != nil {
		return DirFilter{}, fmt.Errorf("discover: %w", err)
	}
	return DirFilter{index: index, ignore: ignore}, nil
}

// SkipDir reports whether a walk skips the directory at path, a path that
// the walk reached from the root of f. A walk does not call it for the
// root, which the name rule would skip when its name starts with a dot.
func (f DirFilter) SkipDir(path string) bool {
	return f.DirVerdict(path) != Keep
}

// DirVerdict tells whether and why a walk skips the directory at path.
// The name rule comes first, then the index rule, then the ignore rules.
func (f DirFilter) DirVerdict(path string) Skip {
	switch {
	case ShouldSkipDir(filepath.Base(path)):
		return SkipName
	case f.index.Skip(path):
		return SkipIndex
	case f.ignore != nil && f.ignore.match(path, true):
		return SkipIgnored
	default:
		return Keep
	}
}

// SkipFile reports whether a walk skips the file at path, a path under the
// root of f. Of the name rules it applies only the one for Go files, so a
// watcher can call it for an event path of any kind.
func (f DirFilter) SkipFile(path string) bool {
	return f.FileVerdict(path) != Keep
}

// FileVerdict tells whether and why a walk skips the file at path: the
// index rule first, then the ignore rules, then the rule of goIgnoresName.
func (f DirFilter) FileVerdict(path string) Skip {
	switch {
	case f.index.Skip(path):
		return SkipIndex
	case f.ignore != nil && f.ignore.match(path, false):
		return SkipIgnored
	case goIgnoresName(filepath.Base(path)):
		return SkipGoName
	default:
		return Keep
	}
}

// goIgnoresName reports whether the go command ignores the file name: a Go
// file whose name starts with an underscore or a dot is in no package.
func goIgnoresName(name string) bool {
	if !strings.HasPrefix(name, "_") && !strings.HasPrefix(name, ".") {
		return false
	}
	spec, ok := SourceSpec(name)
	return ok && spec.ID == "go"
}

// ForgetIgnoreRules drops the cached ignore rules of dir and of every
// directory below it, so the next match reads their .gitignore files
// again. A watcher calls it when a .gitignore in dir changes.
func (f DirFilter) ForgetIgnoreRules(dir string) {
	if f.ignore != nil {
		f.ignore.forget(dir)
	}
}
