package discover

import (
	"bufio"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/go-git/go-git/v5/plumbing/format/config"
	"github.com/go-git/go-git/v5/plumbing/format/gitignore"

	"github.com/seanb4t/codegraph-go/internal/indexdir"
)

// ignoreRules holds the git ignore rules that apply under one index root.
// Paths are matched by their parts relative to base, the root of the git
// work tree, or the index root itself when the rules of the work tree
// ignore it. The rules of a directory are loaded the first time a path in
// it is matched, and cached.
type ignoreRules struct {
	// root is the index root as the walk spells it, and rootParts is the
	// path of root relative to base.
	root      string
	rootParts []string
	base      string

	mu sync.Mutex
	// dirs maps a directory, relative to base and joined with "/", to the
	// patterns that apply to the paths in it, lowest priority first.
	dirs map[string][]gitignore.Pattern
	// top holds the patterns of base that come before its .gitignore: the
	// global excludes file and info/exclude.
	top []gitignore.Pattern
}

// newIgnoreRules returns the ignore rules of root, or nil when root is not
// inside a git work tree.
func newIgnoreRules(root string) (*ignoreRules, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	git, ok := indexdir.NearestGit(abs)
	if !ok {
		return nil, nil
	}
	rel, err := filepath.Rel(git.Dir, abs)
	if err != nil {
		return nil, err
	}
	r := &ignoreRules{
		root:      root,
		rootParts: splitRel(rel),
		base:      git.Dir,
		dirs:      make(map[string][]gitignore.Pattern),
	}
	r.top = append(globalPatterns(), readPatterns(filepath.Join(gitDir(git), "info", "exclude"), nil)...)

	if n := len(r.rootParts); n > 0 {
		r.mu.Lock()
		ignored := gitignore.NewMatcher(r.patternsLocked(r.rootParts[:n-1])).Match(r.rootParts, true)
		r.mu.Unlock()
		if ignored {
			// The rules of the work tree ignore the index root itself.
			// Keep only the .gitignore files at and below the root.
			r.base, r.rootParts, r.top = abs, nil, nil
			clear(r.dirs)
		}
	}
	return r, nil
}

// match reports whether the rules exclude path, a path under the root as
// the walk spells it. isDir tells a directory from a file.
func (r *ignoreRules) match(path string, isDir bool) bool {
	rel, err := filepath.Rel(r.root, path)
	if err != nil || rel == "." || outsideRoot(rel) {
		return false
	}
	parts := append(slices.Clone(r.rootParts), splitRel(rel)...)
	r.mu.Lock()
	patterns := r.patternsLocked(parts[:len(parts)-1])
	r.mu.Unlock()
	return gitignore.NewMatcher(patterns).Match(parts, isDir)
}

// forget drops the cached rules of dir, a path under the root as the walk
// spells it, and of every directory below it.
func (r *ignoreRules) forget(dir string) {
	rel, err := filepath.Rel(r.root, dir)
	if err != nil || outsideRoot(rel) {
		return
	}
	key := strings.Join(append(slices.Clone(r.rootParts), splitRel(rel)...), "/")
	r.mu.Lock()
	defer r.mu.Unlock()
	for k := range r.dirs {
		if key == "" || k == key || strings.HasPrefix(k, key+"/") {
			delete(r.dirs, k)
		}
	}
}

// patternsLocked returns the patterns that apply to the paths in dir, a
// directory given by its parts relative to base. r.mu must be held.
func (r *ignoreRules) patternsLocked(dir []string) []gitignore.Pattern {
	key := strings.Join(dir, "/")
	if ps, ok := r.dirs[key]; ok {
		return ps
	}
	var ps []gitignore.Pattern
	if len(dir) == 0 {
		ps = slices.Clone(r.top)
	} else {
		ps = slices.Clone(r.patternsLocked(dir[:len(dir)-1]))
	}
	abs := filepath.Join(append([]string{r.base}, dir...)...)
	ps = append(ps, readPatterns(filepath.Join(abs, ".gitignore"), dir)...)
	r.dirs[key] = ps
	return ps
}

// readPatterns parses the ignore file at path with domain as the directory
// its patterns apply under. A file that cannot be read adds no patterns.
func readPatterns(path string, domain []string) []gitignore.Pattern {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	var ps []gitignore.Pattern
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSuffix(scanner.Text(), "\r")
		if strings.HasPrefix(line, "#") || strings.TrimSpace(line) == "" {
			continue
		}
		ps = append(ps, gitignore.ParsePattern(line, domain))
	}
	if scanner.Err() != nil {
		return nil
	}
	return ps
}

// gitDir returns the git directory whose info/exclude applies to the work
// tree of git. In a linked worktree, .git is a file whose gitdir line names
// the worktree's git directory, and that directory's commondir file names
// the repository's common directory, which holds info/exclude.
func gitDir(git indexdir.GitEntry) string {
	dotGit := filepath.Join(git.Dir, ".git")
	if !git.IsFile {
		return dotGit
	}
	dir, ok := readPointer(dotGit, "gitdir: ")
	if !ok {
		return dotGit
	}
	if !filepath.IsAbs(dir) {
		dir = filepath.Join(git.Dir, dir)
	}
	if common, ok := readPointer(filepath.Join(dir, "commondir"), ""); ok {
		if !filepath.IsAbs(common) {
			common = filepath.Join(dir, common)
		}
		return common
	}
	return dir
}

// readPointer returns the first line of the file at path without prefix.
func readPointer(path, prefix string) (string, bool) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", false
	}
	line, _, _ := strings.Cut(string(data), "\n")
	value, ok := strings.CutPrefix(strings.TrimSpace(line), prefix)
	return value, ok && value != ""
}

// globalPatterns returns the patterns of the user's global excludes file:
// the file that core.excludesFile names in ~/.gitconfig, or else in
// /etc/gitconfig, or else git's default, $XDG_CONFIG_HOME/git/ignore or
// ~/.config/git/ignore.
func globalPatterns() []gitignore.Pattern {
	home, _ := os.UserHomeDir()
	path := ""
	if home != "" {
		path = excludesFile(filepath.Join(home, ".gitconfig"), home)
	}
	if path == "" {
		path = excludesFile("/etc/gitconfig", home)
	}
	if path == "" {
		if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
			path = filepath.Join(xdg, "git", "ignore")
		} else if home != "" {
			path = filepath.Join(home, ".config", "git", "ignore")
		}
	}
	if path == "" {
		return nil
	}
	return readPatterns(path, nil)
}

// excludesFile returns the core.excludesFile value of the git config file
// at path, with a leading ~/ expanded to home, or "" when it sets none.
func excludesFile(path, home string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	cfg := config.New()
	if err := config.NewDecoder(f).Decode(cfg); err != nil {
		return ""
	}
	value := cfg.Section("core").Options.Get("excludesfile")
	if rest, ok := strings.CutPrefix(value, "~/"); ok && home != "" {
		value = filepath.Join(home, rest)
	}
	return value
}

// outsideRoot reports whether rel, a path relative to the root, leads out
// of it. A name such as ..scratch.py that only starts with two dots stays
// inside.
func outsideRoot(rel string) bool {
	return rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// splitRel splits a relative path into its parts. "." has none.
func splitRel(rel string) []string {
	if rel == "." || rel == "" {
		return nil
	}
	return strings.Split(filepath.ToSlash(rel), "/")
}
