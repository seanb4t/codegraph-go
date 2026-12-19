package indexdir

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResolveRefusesAStoreThatIsTheRoot(t *testing.T) {
	// Each target is relative to the .codegraph directory. The second leaves
	// the root and comes back to it by name.
	for _, target := range []string{"..", filepath.Join("..", "..", "root")} {
		t.Run(target, func(t *testing.T) {
			root := filepath.Join(t.TempDir(), "root")
			if err := os.MkdirAll(filepath.Join(root, Name), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(target, filepath.Join(root, Name, StoreName)); err != nil {
				t.Fatal(err)
			}

			_, err := Resolve(root)
			var rootStore *RootStoreError
			if !errors.As(err, &rootStore) || !errors.Is(err, ErrIndexRefused) || errors.Is(err, ErrOutsideRoot) {
				t.Fatalf("Resolve = %v, want a *RootStoreError that matches ErrIndexRefused and not ErrOutsideRoot", err)
			}
			if !strings.HasSuffix(err.Error(), "remove the link or point it inside that directory") {
				t.Errorf("the error %q does not end with the next step for the user", err)
			}
		})
	}
}
