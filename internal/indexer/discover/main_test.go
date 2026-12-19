package discover

import (
	"fmt"
	"os"
	"testing"
)

// TestMain points HOME and XDG_CONFIG_HOME at empty temporary directories,
// so a walk of a tree with a .git reads no global excludes file of the
// machine that runs the tests.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "discover-home-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Setenv("HOME", dir)
	os.Setenv("XDG_CONFIG_HOME", dir)
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}
