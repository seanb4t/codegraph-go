package wtindex

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func runGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	base := []string{
		"-c", "init.defaultBranch=main",
		"-c", "user.name=codegraph-test",
		"-c", "user.email=test@example.invalid",
		"-c", "commit.gpgsign=false",
	}
	cmd := exec.Command("git", append(base, args...)...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Skipf("git %v failed (git missing or unsupported here): %v: %s", args, err, out)
	}
	return string(out)
}

func exists(t *testing.T, path string) bool {
	t.Helper()
	_, err := os.Lstat(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("Lstat(%s): %v", path, err)
	}
	return err == nil
}

func TestSeedDirGitignoreFirst(t *testing.T) {
	root := t.TempDir()
	runGit(t, root, "init")

	d, err := newSeedDir(root)
	if err != nil {
		t.Fatalf("newSeedDir: %v", err)
	}
	defer func() {
		if err := d.remove(); err != nil {
			t.Errorf("remove the seed directory: %v", err)
		}
	}()
	if err := os.WriteFile(filepath.Join(d.Path(), "probe"), []byte("x"), 0o644); err != nil {
		t.Fatalf("write probe: %v", err)
	}

	if !strings.HasPrefix(filepath.Base(d.Path()), seedPrefix) || filepath.Dir(d.Path()) != root {
		t.Fatalf("seed directory = %s; want %s/%s*", d.Path(), root, seedPrefix)
	}
	got, err := os.ReadFile(filepath.Join(d.Path(), ".gitignore"))
	if err != nil || string(got) != "*\n" {
		t.Fatalf(".gitignore = %q, %v; want %q", got, err, "*\n")
	}
	if out := runGit(t, root, "status", "--porcelain", "--untracked-files=all"); out != "" {
		t.Errorf("git status lists the seed directory:\n%s", out)
	}
}

func TestPlaceMovesSeedIntoPlace(t *testing.T) {
	root := t.TempDir()
	d, err := newSeedDir(root)
	if err != nil {
		t.Fatalf("newSeedDir: %v", err)
	}
	if err := os.MkdirAll(d.storePath(), 0o755); err != nil {
		t.Fatalf("mkdir store: %v", err)
	}

	if err := place(d, root); err != nil {
		t.Fatalf("place: %v", err)
	}
	target := filepath.Join(root, indexDirName)
	if !exists(t, filepath.Join(target, storeDirName)) || !exists(t, filepath.Join(target, ".gitignore")) {
		t.Errorf("%s lacks the seed's store or .gitignore", target)
	}
	if exists(t, filepath.Join(target, lockName)) {
		t.Errorf("%s still holds the build's lock file", target)
	}
	if exists(t, d.Path()) {
		t.Errorf("seed directory %s still exists", d.Path())
	}
}

func TestPlaceYieldsToExistingIndex(t *testing.T) {
	for _, tc := range []struct {
		name   string
		marker bool
	}{
		{"an index", true},
		{"an empty directory", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			target := filepath.Join(root, indexDirName)
			if err := os.MkdirAll(target, 0o755); err != nil {
				t.Fatalf("mkdir: %v", err)
			}
			marker := filepath.Join(target, "marker")
			if tc.marker {
				if err := os.WriteFile(marker, []byte("theirs"), 0o644); err != nil {
					t.Fatalf("write marker: %v", err)
				}
			}
			d, err := newSeedDir(root)
			if err != nil {
				t.Fatalf("newSeedDir: %v", err)
			}
			if err := os.MkdirAll(d.storePath(), 0o755); err != nil {
				t.Fatalf("mkdir store: %v", err)
			}

			if err := place(d, root); !errors.Is(err, ErrIndexExists) {
				t.Fatalf("place error = %v; want ErrIndexExists", err)
			}
			if tc.marker {
				if got, err := os.ReadFile(marker); err != nil || string(got) != "theirs" {
					t.Errorf("existing index's marker = %q, %v; want it unchanged", got, err)
				}
			}
			if exists(t, filepath.Join(target, storeDirName)) {
				t.Errorf("place moved the seed's store into the existing index")
			}
			if exists(t, d.Path()) {
				t.Errorf("seed directory %s still exists", d.Path())
			}
		})
	}
}

// TestPlaceReportsASeedDirectoryThatStaysWhenItCannotPlace checks the other
// failure: no index is at the root, the rename fails, and so does the
// removal. The error holds both.
func TestPlaceReportsASeedDirectoryThatStaysWhenItCannotPlace(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("a process that runs as root ignores directory permissions")
	}
	root := t.TempDir()
	d, err := newSeedDir(root)
	if err != nil {
		t.Fatalf("newSeedDir: %v", err)
	}
	if err := os.Chmod(root, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(root, 0o755) })

	err = place(d, root)

	if err == nil || errors.Is(err, ErrIndexExists) {
		t.Fatalf("place error = %v; want an error that is not ErrIndexExists", err)
	}
	if !strings.Contains(err.Error(), "wtindex: placing the index") || !strings.Contains(err.Error(), "codegraph could not remove "+d.Path()) {
		t.Errorf("place error = %v; want the failed placement and the failed removal of %s", err, d.Path())
	}
}

// TestPlaceReportsASeedDirectoryThatStays checks that the failure to remove
// the seed directory is not lost when the root already holds an index: the
// error still matches ErrIndexExists, and it carries the removal error.
func TestPlaceReportsASeedDirectoryThatStays(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("a process that runs as root ignores directory permissions")
	}
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, indexDirName), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	d, err := newSeedDir(root)
	if err != nil {
		t.Fatalf("newSeedDir: %v", err)
	}
	// A root without the write bit keeps its entries, so the rename and the
	// removal of the seed directory both fail.
	if err := os.Chmod(root, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(root, 0o755) })

	err = place(d, root)

	if !errors.Is(err, ErrIndexExists) {
		t.Fatalf("place error = %v; want ErrIndexExists", err)
	}
	var exists *indexExistsError
	if !errors.As(err, &exists) || exists.removal == nil || !strings.Contains(exists.removal.Error(), d.Path()) {
		t.Fatalf("place error = %v; want it to carry the failed removal of %s", err, d.Path())
	}
}
