package indexdir

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/seanb4t/codegraph-go/internal/scratchdir"
)

func TestFilterSkipsThePartsOfTheIndex(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, Name), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join("..", "store-real"), filepath.Join(root, Name, StoreName)); err != nil {
		t.Fatal(err)
	}
	locked := map[string]string{
		"store-real.scratch-123/.lock":             scratchdir.Marker,
		"store-real.scratch.pending-123/.lock.tmp": scratchdir.Marker,
		"store-real.scratch-notes/.lock":           scratchdir.Marker,
		"store-real.scratch-456/.lock":             "",
		"store-real.scratch-789/a.go":              "package a\n",
	}
	for path, content := range locked {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, path)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, path), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(root, "store-real.scratch-321"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("main.go", filepath.Join(root, "store-real.scratch-321", ".lock")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "store-real.scratch-654"), 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(filepath.Join(root, "store-real.scratch-654"), 0o755) })
	f, err := NewFilter(root)
	if err != nil {
		t.Fatalf("NewFilter: %v", err)
	}
	for _, tc := range []struct {
		rel  string
		skip bool
	}{
		{Name, true},
		{"store-real", true},
		{"store-real" + SwapLockSuffix, true},
		{"store-real" + WriterLockSuffix, true},
		{"store-real" + ScratchSuffix + "123", true},
		{"store-real.scratch.pending-123", true},
		{"store-real.scratch-999", true},
		{"store-real.scratch-notes", false},
		{"store-real.scratch-456", false},
		{"store-real.scratch-789", false},
		{"store-real.scratch-321", false},
		{"store-real.scratch-654", os.Geteuid() != 0}, // a directory that cannot be examined, unless the process ignores permissions
		{"store-real.scratch-gone", false},
		{"main.go", false},
		{"store-real2.swap", false},
		{"store-real.scratchpad", false},
		{"pkg/store-real.swap", false},
		{"store-real.swap.bak", false},
	} {
		if got := f.Skip(filepath.Join(root, tc.rel)); got != tc.skip {
			t.Errorf("Skip(%s) = %v, want %v", tc.rel, got, tc.skip)
		}
	}
	if (Filter{}).Skip(filepath.Join(root, "store-real")) {
		t.Errorf("the zero Filter skips the store")
	}
}

func TestNewFilterRefusesAnIndexOutsideTheRoot(t *testing.T) {
	root := t.TempDir()
	if err := os.Symlink(t.TempDir(), filepath.Join(root, Name)); err != nil {
		t.Fatal(err)
	}
	if _, err := NewFilter(root); !errors.Is(err, ErrOutsideRoot) {
		t.Fatalf("NewFilter = %v, want ErrOutsideRoot", err)
	}
}
