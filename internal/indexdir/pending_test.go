package indexdir

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/seanb4t/codegraph-go/internal/nofollow"
)

// writeMark writes the stale mark of dir with a modification time that is
// age ago.
func writeMark(t *testing.T, dir string, age time.Duration) {
	t.Helper()
	path := filepath.Join(dir, PendingName)
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	when := time.Now().Add(-age)
	if err := os.Chtimes(path, when, when); err != nil {
		t.Fatal(err)
	}
}

func hasMark(t *testing.T, dir string) bool {
	t.Helper()
	_, err := os.Lstat(filepath.Join(dir, PendingName))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	return err == nil
}

func TestPendingMarkClear(t *testing.T) {
	old := func(t *testing.T, dir string) { writeMark(t, dir, time.Hour) }
	none := func(*testing.T, string) {}
	touch := func(t *testing.T, dir string) {
		if err := TouchPending(dir); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		name           string
		before, during func(*testing.T, string)
		wantMark       bool
	}{
		{"unchanged", old, none, false},
		{"touched", old, touch, true},
		{"created", none, touch, true},
		{"never there", none, none, false},
		{"removed by another process", old, func(t *testing.T, dir string) {
			if err := os.Remove(filepath.Join(dir, PendingName)); err != nil {
				t.Fatal(err)
			}
		}, false},
		{"replaced by a file with the same time", old, func(t *testing.T, dir string) {
			path := filepath.Join(dir, PendingName)
			info, err := os.Lstat(path)
			if err != nil {
				t.Fatal(err)
			}
			next := filepath.Join(dir, "next")
			if err := os.WriteFile(next, nil, 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.Chtimes(next, info.ModTime(), info.ModTime()); err != nil {
				t.Fatal(err)
			}
			if err := os.Rename(next, path); err != nil {
				t.Fatal(err)
			}
		}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			tc.before(t, dir)
			mark := ReadPending(dir)
			tc.during(t, dir)

			if err := mark.Clear(); err != nil {
				t.Fatalf("Clear: %v", err)
			}

			if got := hasMark(t, dir); got != tc.wantMark {
				t.Errorf("the mark exists = %v after Clear, want %v", got, tc.wantMark)
			}
		})
	}
}

func TestPendingMarkClearLeavesTheTargetOfALink(t *testing.T) {
	outside := filepath.Join(t.TempDir(), "outside")
	if err := os.WriteFile(outside, []byte("keep me\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(dir, PendingName)); err != nil {
		t.Fatal(err)
	}

	if err := ReadPending(dir).Clear(); err != nil {
		t.Fatalf("Clear: %v", err)
	}

	if hasMark(t, dir) {
		t.Error("the link is still there after Clear")
	}
	if got, err := os.ReadFile(outside); err != nil || string(got) != "keep me\n" {
		t.Errorf("the target of the link = %q, %v, want it unchanged", got, err)
	}
}

func TestPendingMarkClearReturnsTheErrorOfTheRead(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}

	if err := ReadPending(file).Clear(); err == nil {
		t.Error("Clear = nil for a mark in a path that is no directory, want the error of the read")
	}
}

func TestTouchPendingRefusesSymlink(t *testing.T) {
	outside := filepath.Join(t.TempDir(), "outside")
	if err := os.WriteFile(outside, []byte("keep me\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(dir, PendingName)); err != nil {
		t.Fatal(err)
	}

	if err := TouchPending(dir); !errors.Is(err, nofollow.ErrSymlink) {
		t.Fatalf("TouchPending = %v, want nofollow.ErrSymlink", err)
	}
	if got, err := os.ReadFile(outside); err != nil || string(got) != "keep me\n" {
		t.Errorf("the target of the link = %q, %v, want it unchanged", got, err)
	}
}
