package scratchdir

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/seanb4t/codegraph-go/internal/flock"
)

const testPrefix = "store.scratch-"

func exists(t *testing.T, path string) bool {
	t.Helper()
	_, err := os.Lstat(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("Lstat(%s): %v", path, err)
	}
	return err == nil
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// age sets the modification time of dir to a time that is d in the past.
func age(t *testing.T, dir string, d time.Duration) {
	t.Helper()
	then := time.Now().Add(-d)
	if err := os.Chtimes(dir, then, then); err != nil {
		t.Fatal(err)
	}
}

func skipAsRoot(t *testing.T) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("a process that runs as root ignores directory permissions")
	}
}

// lockFiles lists every file under root whose name starts with the lock
// name, the temporary name included.
func lockFiles(t *testing.T, root string) []string {
	t.Helper()
	var found []string
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasPrefix(d.Name(), LockName) {
			found = append(found, path)
		}
		return err
	})
	if err != nil {
		t.Fatalf("walk: %v", err)
	}
	return found
}

func TestIsName(t *testing.T) {
	for _, tc := range []struct {
		name string
		want bool
	}{
		{"store.scratch-1", true},
		{"store.scratch-4294967295", true},
		{"store.scratch.pending-123", true},
		{"store.scratch-", false},
		{"store.scratch-notes", false},
		{"store.scratch-12a", false},
		{"store.scratch-012", false},
		{"store.scratch-4294967296", false},
		{"store.scratch-123.bak", false},
		{"store.scratch.pending-", false},
		{"store.scratch.pending-x1", false},
		{"store.scratchy", false},
		{"other.scratch-1", false},
	} {
		if got := IsName(tc.name, testPrefix); got != tc.want {
			t.Errorf("IsName(%q) = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestSweep(t *testing.T) {
	type lockState int
	const (
		noLock lockState = iota
		marked
		unmarked
		held
		tmpMarked
		tmpUnmarked
	)
	const old = PendingMaxAge + time.Second
	for _, tc := range []struct {
		name     string
		scope    Parent
		dir      string
		lock     lockState
		age      time.Duration
		wantGone bool
	}{
		{"shared, final, marked lock no process holds", SharedParent, testPrefix + "1", marked, 0, true},
		{"shared, final, lock held by another handle", SharedParent, testPrefix + "1", held, old, false},
		{"shared, final, lock without the Marker", SharedParent, testPrefix + "1", unmarked, old, false},
		{"shared, final, no lock file", SharedParent, testPrefix + "1", noLock, old, false},
		{"shared, final, temporary lock file only", SharedParent, testPrefix + "1", tmpMarked, old, false},
		{"shared, pending, marked lock no process holds", SharedParent, PendingPrefix(testPrefix) + "1", marked, 0, true},
		{"shared, pending, lock held by another handle", SharedParent, PendingPrefix(testPrefix) + "1", held, old, false},
		{"shared, pending, marked temporary lock file, new", SharedParent, PendingPrefix(testPrefix) + "1", tmpMarked, 0, false},
		{"shared, pending, marked temporary lock file, past the age limit", SharedParent, PendingPrefix(testPrefix) + "1", tmpMarked, old, true},
		{"shared, pending, temporary lock file without the Marker", SharedParent, PendingPrefix(testPrefix) + "1", tmpUnmarked, old, false},
		{"shared, pending, no lock file", SharedParent, PendingPrefix(testPrefix) + "1", noLock, old, false},
		{"shared, a name that is not the shape of New", SharedParent, testPrefix + "notes", marked, old, false},
		{"private, final, lock without the Marker", PrivateParent, testPrefix + "1", unmarked, 0, true},
		{"private, final, no lock file", PrivateParent, testPrefix + "1", noLock, 0, true},
		{"private, final, lock held by another handle", PrivateParent, testPrefix + "1", held, old, false},
		{"private, pending, temporary lock file only, new", PrivateParent, PendingPrefix(testPrefix) + "1", tmpMarked, 0, false},
		{"private, pending, temporary lock file only, past the age limit", PrivateParent, PendingPrefix(testPrefix) + "1", tmpMarked, old, true},
		{"private, pending, no lock file, new", PrivateParent, PendingPrefix(testPrefix) + "1", noLock, 0, false},
		{"private, pending, no lock file, past the age limit", PrivateParent, PendingPrefix(testPrefix) + "1", noLock, old, true},
		{"private, a name that is not the shape of New", PrivateParent, testPrefix + "notes", noLock, old, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			parent := t.TempDir()
			dir := filepath.Join(parent, tc.dir)
			other := filepath.Join(parent, "store.scratchy")
			write(t, filepath.Join(dir, "store", "data.sst"), "data")
			write(t, filepath.Join(other, "keep"), "keep")
			switch tc.lock {
			case marked:
				write(t, filepath.Join(dir, LockName), Marker)
			case unmarked:
				write(t, filepath.Join(dir, LockName), "")
			case held:
				write(t, filepath.Join(dir, LockName), Marker)
				lock, err := flock.OpenExisting(filepath.Join(dir, LockName), flock.Exclusive)
				if err != nil {
					t.Fatalf("flock.OpenExisting: %v", err)
				}
				defer lock.Close()
			case tmpMarked:
				write(t, filepath.Join(dir, tmpLockName), Marker)
			case tmpUnmarked:
				write(t, filepath.Join(dir, tmpLockName), "")
			}
			age(t, dir, tc.age)
			before := lockFiles(t, parent)

			if err := Sweep(parent, testPrefix, tc.scope); err != nil {
				t.Fatalf("Sweep: %v", err)
			}

			if got := !exists(t, dir); got != tc.wantGone {
				t.Errorf("directory gone = %v, want %v", got, tc.wantGone)
			}
			if !tc.wantGone && !exists(t, filepath.Join(dir, "store", "data.sst")) {
				t.Errorf("Sweep emptied a directory that it left in place")
			}
			if !exists(t, filepath.Join(other, "keep")) {
				t.Errorf("Sweep removed %s, which does not have the prefix", other)
			}
			// Positive assertion: Sweep created no lock file.
			for _, f := range lockFiles(t, parent) {
				created := true
				for _, b := range before {
					created = created && b != f
				}
				if created {
					t.Errorf("Sweep created the lock file %s", f)
				}
			}
		})
	}
}

// TestSweepKeepsADirectoryThatIsNotOwned checks the directories that look
// like a leftover of New and hold a file that a person wrote, beside a
// linked store.
func TestSweepKeepsADirectoryThatIsNotOwned(t *testing.T) {
	parent := t.TempDir()
	files := []string{
		filepath.Join(parent, testPrefix+"notes", "a.go"),
		filepath.Join(parent, testPrefix+"notes", LockName),
		filepath.Join(parent, testPrefix+"123", "a.go"),
		filepath.Join(parent, testPrefix+"123", LockName),
		filepath.Join(parent, PendingPrefix(testPrefix)+"123", "b.go"),
		filepath.Join(parent, PendingPrefix(testPrefix)+"123", tmpLockName),
	}
	for _, f := range files {
		write(t, f, "user data\n")
		age(t, filepath.Dir(f), 2*PendingMaxAge)
	}

	if err := Sweep(parent, testPrefix, SharedParent); err != nil {
		t.Fatalf("Sweep: %v", err)
	}

	for _, f := range files {
		if data, err := os.ReadFile(f); err != nil || string(data) != "user data\n" {
			t.Errorf("%s = %q, %v, want it unchanged", f, data, err)
		}
	}
}

func TestSweepRemovesAnEmptyLeftover(t *testing.T) {
	const old = PendingMaxAge + time.Second
	for _, tc := range []struct {
		name     string
		dir      string
		files    map[string]string
		age      time.Duration
		wantGone bool
	}{
		{"empty, final, old", testPrefix + "1", nil, old, true},
		{"empty, pending, old", PendingPrefix(testPrefix) + "1", nil, old, true},
		{"empty, pending, new", PendingPrefix(testPrefix) + "1", nil, 0, false},
		{"only the .gitignore of New", PendingPrefix(testPrefix) + "1", map[string]string{".gitignore": "*\n"}, old, true},
		{"a .gitignore with other content", PendingPrefix(testPrefix) + "1", map[string]string{".gitignore": "*\nkeep\n"}, old, false},
		{"a .gitignore and a file of a person", PendingPrefix(testPrefix) + "1", map[string]string{".gitignore": "*\n", "a.go": "package a\n"}, old, false},
		{"a file of a person", testPrefix + "1", map[string]string{"a.go": "package a\n"}, old, false},
		{"an empty subdirectory", testPrefix + "1", map[string]string{"sub/.keep": ""}, old, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			parent := t.TempDir()
			dir := filepath.Join(parent, tc.dir)
			if err := os.Mkdir(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			for name, content := range tc.files {
				write(t, filepath.Join(dir, name), content)
			}
			age(t, dir, tc.age)

			if err := Sweep(parent, testPrefix, SharedParent); err != nil {
				t.Fatalf("Sweep: %v", err)
			}

			if got := !exists(t, dir); got != tc.wantGone {
				t.Errorf("directory gone = %v, want %v", got, tc.wantGone)
			}
			for name, content := range tc.files {
				if tc.wantGone {
					break
				}
				if data, err := os.ReadFile(filepath.Join(dir, name)); err != nil || string(data) != content {
					t.Errorf("%s = %q, %v, want it unchanged", name, data, err)
				}
			}
		})
	}
}

func TestSweepKeepsALinkedGitignore(t *testing.T) {
	outside := filepath.Join(t.TempDir(), "outside")
	write(t, outside, "*\n")
	parent := t.TempDir()
	dir := filepath.Join(parent, testPrefix+"1")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, ".gitignore")); err != nil {
		t.Fatal(err)
	}
	age(t, dir, 2*PendingMaxAge)

	if err := Sweep(parent, testPrefix, SharedParent); err != nil {
		t.Fatalf("Sweep: %v", err)
	}

	if !exists(t, filepath.Join(dir, ".gitignore")) {
		t.Errorf("Sweep removed a .gitignore that is a link")
	}
	if data, err := os.ReadFile(outside); err != nil || string(data) != "*\n" {
		t.Fatalf("outside file = %q, %v, want it unchanged", data, err)
	}
}

func TestSweepLeavesALinkedLock(t *testing.T) {
	outside := filepath.Join(t.TempDir(), "outside")
	write(t, outside, "keep me\n")
	for _, tc := range []struct {
		scope    Parent
		wantGone bool
	}{{SharedParent, false}, {PrivateParent, true}} {
		parent := t.TempDir()
		dirs := []string{testPrefix + "1", PendingPrefix(testPrefix) + "2"}
		for _, name := range dirs {
			write(t, filepath.Join(parent, name, "data"), "data")
			if err := os.Symlink(outside, filepath.Join(parent, name, LockName)); err != nil {
				t.Fatal(err)
			}
		}

		if err := Sweep(parent, testPrefix, tc.scope); err != nil {
			t.Fatalf("Sweep: %v", err)
		}

		for _, name := range dirs {
			if got := !exists(t, filepath.Join(parent, name)); got != tc.wantGone {
				t.Errorf("scope %v: %s gone = %v, want %v", tc.scope, name, got, tc.wantGone)
			}
		}
		if got, err := os.ReadFile(outside); err != nil || string(got) != "keep me\n" {
			t.Fatalf("outside file = %q, %v, want it unchanged", got, err)
		}
	}
}

func TestSweepLeavesALinkedDirectory(t *testing.T) {
	victim := t.TempDir()
	write(t, filepath.Join(victim, "keep.txt"), "keep me\n")
	write(t, filepath.Join(victim, LockName), Marker)
	parent := t.TempDir()
	if err := os.Symlink(victim, filepath.Join(parent, testPrefix+"1")); err != nil {
		t.Fatal(err)
	}

	for _, scope := range []Parent{SharedParent, PrivateParent} {
		if err := Sweep(parent, testPrefix, scope); err != nil {
			t.Fatalf("Sweep: %v", err)
		}
		if data, err := os.ReadFile(filepath.Join(victim, "keep.txt")); err != nil || string(data) != "keep me\n" {
			t.Fatalf("keep.txt = %q, %v, want it unchanged", data, err)
		}
	}
}

func TestSweepReportsALeftoverThatStays(t *testing.T) {
	skipAsRoot(t)
	parent := t.TempDir()
	dir := filepath.Join(parent, testPrefix+"1")
	write(t, filepath.Join(dir, LockName), Marker)
	write(t, filepath.Join(dir, "sub", "data"), "data")
	// A directory without the write bit keeps its entries.
	if err := os.Chmod(filepath.Join(dir, "sub"), 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(filepath.Join(dir, "sub"), 0o755) })

	err := Sweep(parent, testPrefix, SharedParent)

	if err == nil || !strings.Contains(err.Error(), dir) || !strings.Contains(err.Error(), "remove it by hand") {
		t.Fatalf("Sweep = %v, want an error that names %s and says to remove it by hand", err, dir)
	}
	if !exists(t, filepath.Join(dir, LockName)) {
		t.Errorf("the leftover lost its lock file, so a later Sweep cannot recognize it")
	}
}

func TestSweepIsNotAnErrorForAHeldLock(t *testing.T) {
	parent := t.TempDir()
	d, err := New(parent, testPrefix, false)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer func() { _ = d.Remove() }()

	if err := Sweep(parent, testPrefix, SharedParent); err != nil {
		t.Fatalf("Sweep = %v, want nil for a directory whose lock is held", err)
	}
	if !exists(t, d.Path()) {
		t.Fatalf("Sweep removed a directory whose owner holds its lock")
	}
}

func TestNewLocksBeforeItNames(t *testing.T) {
	for _, gitignore := range []bool{false, true} {
		parent := t.TempDir()
		d, err := New(parent, testPrefix, gitignore)
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		if filepath.Dir(d.Path()) != parent || !IsName(filepath.Base(d.Path()), testPrefix) {
			t.Fatalf("directory = %s, want %s/%s<digits>", d.Path(), parent, testPrefix)
		}
		// Positive assertion: the lock file has its name, holds the Marker,
		// and its lock is held.
		lockPath := filepath.Join(d.Path(), LockName)
		if data, err := os.ReadFile(lockPath); err != nil || string(data) != Marker {
			t.Fatalf("%s = %q, %v, want the marker", lockPath, data, err)
		}
		if lock, err := flock.OpenExisting(lockPath, flock.Exclusive); !flock.IsHeld(err) {
			if err == nil {
				lock.Close()
			}
			t.Fatalf("a second lock on %s: %v, want held", lockPath, err)
		}
		if owned, err := Owned(d.Path()); !owned || err != nil {
			t.Errorf("Owned = %v, %v, want true for a directory that New made", owned, err)
		}
		if exists(t, filepath.Join(d.Path(), tmpLockName)) {
			t.Errorf("the temporary lock file is still in %s", d.Path())
		}
		if got := exists(t, filepath.Join(d.Path(), ".gitignore")); got != gitignore {
			t.Errorf(".gitignore exists = %v, want %v", got, gitignore)
		}
		entries, err := os.ReadDir(parent)
		if err != nil || len(entries) != 1 {
			t.Errorf("parent holds %d entries, %v; want only the directory", len(entries), err)
		}

		// A sweep by another run leaves the live directory.
		if err := Sweep(parent, testPrefix, SharedParent); err != nil {
			t.Fatalf("Sweep: %v", err)
		}
		if !exists(t, d.Path()) {
			t.Fatalf("Sweep removed a directory whose owner holds its lock")
		}
		if err := d.Remove(); err != nil {
			t.Fatalf("Remove: %v", err)
		}
		if exists(t, d.Path()) {
			t.Errorf("%s still exists after Remove", d.Path())
		}
	}
}

func TestOwned(t *testing.T) {
	parent := t.TempDir()
	outside := filepath.Join(t.TempDir(), "outside")
	write(t, outside, Marker)
	for _, tc := range []struct {
		name  string
		files map[string]string
		link  string
		want  bool
	}{
		{"lock file with the Marker", map[string]string{LockName: Marker}, "", true},
		{"temporary lock file with the Marker", map[string]string{tmpLockName: Marker}, "", true},
		{"lock file without the Marker", map[string]string{LockName: ""}, "", false},
		{"lock file with more than the Marker", map[string]string{LockName: Marker + "x"}, "", false},
		{"no lock file", map[string]string{"a.go": "package a\n"}, "", false},
		{"lock file that is a link", nil, LockName, false},
	} {
		dir := filepath.Join(parent, strings.ReplaceAll(tc.name, " ", "-"))
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		for name, content := range tc.files {
			write(t, filepath.Join(dir, name), content)
		}
		if tc.link != "" {
			if err := os.Symlink(outside, filepath.Join(dir, tc.link)); err != nil {
				t.Fatal(err)
			}
		}
		if got, err := Owned(dir); got != tc.want || err != nil {
			t.Errorf("%s: Owned = %v, %v, want %v", tc.name, got, err, tc.want)
		}
	}
	file := filepath.Join(parent, "file")
	write(t, file, "x")
	if got, err := Owned(file); got || err != nil {
		t.Errorf("a regular file: Owned = %v, %v, want false", got, err)
	}
	if got, err := Owned(filepath.Join(parent, "missing")); got || err != nil {
		t.Errorf("a missing path: Owned = %v, %v, want false", got, err)
	}
}

func TestOwnedReportsAFileThatCannotBeRead(t *testing.T) {
	skipAsRoot(t)
	dir := t.TempDir()
	lock := filepath.Join(dir, LockName)
	write(t, lock, Marker)
	if err := os.Chmod(lock, 0); err != nil {
		t.Fatal(err)
	}

	if owned, err := Owned(dir); owned || err == nil {
		t.Fatalf("Owned = %v, %v, want false and an error", owned, err)
	}
}

// TestPrefixMustEndInDash checks that New refuses, and Sweep ignores, a
// prefix that does not end in "-". With such a prefix a pending name would
// start with the prefix, and Sweep with the prefix "" would take every
// directory of the parent for its own.
func TestPrefixMustEndInDash(t *testing.T) {
	for _, prefix := range []string{"", "-", "store.scratch"} {
		parent := t.TempDir()
		bystander := filepath.Join(parent, prefix+"1")
		if err := os.Mkdir(bystander, 0o755); err != nil {
			t.Fatalf("Mkdir: %v", err)
		}
		if d, err := New(parent, prefix, false); err == nil {
			_ = d.Remove()
			t.Errorf("New with the prefix %q gave no error", prefix)
		}
		if err := Sweep(parent, prefix, PrivateParent); err == nil {
			t.Errorf("Sweep with the prefix %q gave no error", prefix)
		}
		if _, err := os.Stat(bystander); err != nil {
			t.Errorf("Sweep with the prefix %q removed a directory: %v", prefix, err)
		}
	}

	// Positive assertion: a prefix with the dash works, and Sweep removes
	// an unlocked directory of it.
	parent := t.TempDir()
	d, err := New(parent, testPrefix, false)
	if err != nil {
		t.Fatalf("New with the prefix %q: %v", testPrefix, err)
	}
	if err := d.Unlock(); err != nil {
		t.Fatalf("Unlock: %v", err)
	}
	if err := Sweep(parent, testPrefix, SharedParent); err != nil {
		t.Fatalf("Sweep: %v", err)
	}
	if _, err := os.Stat(d.Path()); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("Sweep left the unlocked directory %s: %v", d.Path(), err)
	}
}

// TestRemoveDoesNotFollowALinkThatReplacedTheDirectory checks that Remove
// leaves the directory that a link now leads to.
func TestRemoveDoesNotFollowALinkThatReplacedTheDirectory(t *testing.T) {
	victim := t.TempDir()
	write(t, filepath.Join(victim, "keep.txt"), "keep me\n")
	write(t, filepath.Join(victim, LockName), Marker)
	parent := t.TempDir()
	d, err := New(parent, testPrefix, false)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	moved := filepath.Join(t.TempDir(), "moved")
	if err := os.Rename(d.Path(), moved); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(victim, d.Path()); err != nil {
		t.Fatal(err)
	}

	if err := d.Remove(); err == nil {
		t.Errorf("Remove of a directory that a link replaced gave no error")
	}

	for _, name := range []string{"keep.txt", LockName} {
		if !exists(t, filepath.Join(victim, name)) {
			t.Errorf("Remove deleted %s in the directory that the link leads to", name)
		}
	}
	if !exists(t, filepath.Join(moved, LockName)) {
		t.Errorf("Remove emptied the directory that New made, though path no longer leads to it")
	}
}

func TestRemovePutsTheLockBackWhenTheDirectoryStays(t *testing.T) {
	skipAsRoot(t)
	parent := t.TempDir()
	d, err := New(parent, testPrefix, true)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	// A parent without the write bit keeps its entries, so the directory
	// cannot leave it, but the directory itself can still be emptied.
	if err := os.Chmod(parent, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(parent, 0o755) })

	err = d.Remove()

	if err := os.Chmod(parent, 0o755); err != nil {
		t.Fatal(err)
	}
	if err == nil || !strings.Contains(err.Error(), d.Path()) || !strings.Contains(err.Error(), "remove it by hand") {
		t.Fatalf("Remove = %v, want an error that names %s and says to remove it by hand", err, d.Path())
	}
	entries, readErr := os.ReadDir(d.Path())
	if readErr != nil || len(entries) != 1 || entries[0].Name() != LockName {
		t.Fatalf("the leftover holds %v, %v, want only %s", entries, readErr, LockName)
	}
	if owned, err := Owned(d.Path()); !owned || err != nil {
		t.Errorf("Owned = %v, %v, want true for the leftover", owned, err)
	}

	if err := Sweep(parent, testPrefix, SharedParent); err != nil {
		t.Fatalf("Sweep: %v", err)
	}
	if exists(t, d.Path()) {
		t.Errorf("Sweep left the leftover that Remove could not delete")
	}
}
