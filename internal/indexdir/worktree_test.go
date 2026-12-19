package indexdir

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNearestGitWorktree(t *testing.T) {
	tests := []struct {
		name     string
		setup    func(t *testing.T, root string)
		start    string
		wantDir  string
		wantFile bool
		wantOK   bool
	}{
		{
			name: "git directory",
			setup: func(t *testing.T, root string) {
				mustMkdir(t, filepath.Join(root, ".git"))
			},
			start: ".", wantDir: ".", wantOK: true,
		},
		{
			name: "git file",
			setup: func(t *testing.T, root string) {
				mustWrite(t, filepath.Join(root, ".git"), "gitdir: /elsewhere\n")
			},
			start: ".", wantDir: ".", wantFile: true, wantOK: true,
		},
		{
			name: "parent holds the git directory",
			setup: func(t *testing.T, root string) {
				mustMkdir(t, filepath.Join(root, ".git"))
				mustMkdir(t, filepath.Join(root, "svc", "api"))
			},
			start: "svc/api", wantDir: ".", wantOK: true,
		},
		{
			name: "nearest entry wins",
			setup: func(t *testing.T, root string) {
				mustMkdir(t, filepath.Join(root, ".git"))
				mustMkdir(t, filepath.Join(root, "sub"))
				mustWrite(t, filepath.Join(root, "sub", ".git"), "gitdir: /elsewhere\n")
			},
			start: "sub", wantDir: "sub", wantFile: true, wantOK: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := t.TempDir()
			tt.setup(t, root)
			got, ok := NearestGit(filepath.Join(root, tt.start))
			if ok != tt.wantOK {
				t.Fatalf("ok = %v, want %v", ok, tt.wantOK)
			}
			if want := filepath.Join(root, tt.wantDir); got.Dir != want {
				t.Errorf("Dir = %q, want %q", got.Dir, want)
			}
			if got.IsFile != tt.wantFile {
				t.Errorf("IsFile = %v, want %v", got.IsFile, tt.wantFile)
			}
		})
	}
}

// TestNearestGitWorktreeNone uses a directory with no .git on the way up.
// The temporary directory can sit inside a work tree on a developer's
// machine, so the test only runs when the walk from its parent finds none.
func TestNearestGitWorktreeNone(t *testing.T) {
	root := t.TempDir()
	if _, ok := NearestGit(filepath.Dir(root)); ok {
		t.Skip("the temporary directory is inside a git work tree")
	}
	if got, ok := NearestGit(root); ok {
		t.Fatalf("NearestGit(%q) = %+v, want no entry", root, got)
	}
}

func mustMkdir(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
