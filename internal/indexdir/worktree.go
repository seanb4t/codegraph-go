package indexdir

import (
	"os"
	"path/filepath"
)

// GitEntry is the nearest .git entry at or above a directory. Dir is the
// directory that holds it, the root of a git work tree. IsFile is true
// when .git is a regular file, as in a linked worktree or a submodule,
// and false when it is a directory.
type GitEntry struct {
	Dir    string
	IsFile bool
}

// NearestGit walks from dir up to the filesystem root and returns the
// first directory that holds a .git entry. It follows a symlink named
// .git. ok is false when no directory on the way holds one. dir must be
// absolute.
func NearestGit(dir string) (entry GitEntry, ok bool) {
	for {
		if info, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			return GitEntry{Dir: dir, IsFile: info.Mode().IsRegular()}, true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return GitEntry{}, false
		}
		dir = parent
	}
}
