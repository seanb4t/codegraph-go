package scratchdir

import (
	"errors"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"pgregory.net/rapid"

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
		{"store.scratch-0", true},
		{"store.scratch.pending-0", true},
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

// canonicalDecimal and canonicalUint32 are the independent statement of what IsName accepts after
// the prefix: the decimal digits of a 32-bit number, with no sign, no
// separator and no leading zero.
var canonicalDecimal = regexp.MustCompile(`^(0|[1-9][0-9]*)$`)

func canonicalUint32(s string) bool {
	if !canonicalDecimal.MatchString(s) {
		return false
	}
	n, err := strconv.ParseUint(s, 10, 64)
	return err == nil && n <= math.MaxUint32
}

// TestIsNameAcceptsExactlyTheNamesOfMkdirTemp checks, for every 32-bit
// number and for strings that are and are not canonical decimal, that IsName
// accepts the prefix with the digits, in both forms, and nothing else. It
// also checks the names that os.MkdirTemp gives.
func TestIsNameAcceptsExactlyTheNamesOfMkdirTemp(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		n := rapid.Uint32().Draw(t, "n")
		digits := strconv.FormatUint(uint64(n), 10)
		if !IsName(testPrefix+digits, testPrefix) || !IsName(PendingPrefix(testPrefix)+digits, testPrefix) {
			t.Fatalf("IsName rejects the name of the number %d", n)
		}
		s := rapid.OneOf(
			rapid.String(),
			rapid.StringMatching(`[0-9]{0,12}`),
			rapid.StringMatching(`[+-]?[0-9_]{0,11}`),
		).Draw(t, "s")
		want := canonicalUint32(s)
		if got := IsName(testPrefix+s, testPrefix); got != want {
			t.Fatalf("IsName(prefix+%q) = %v, want %v", s, got, want)
		}
		if got := IsName(PendingPrefix(testPrefix)+s, testPrefix); got != want {
			t.Fatalf("IsName(pending prefix+%q) = %v, want %v", s, got, want)
		}
	})

	dir := t.TempDir()
	for range 50 {
		name, err := os.MkdirTemp(dir, testPrefix+"*")
		if err != nil {
			t.Fatal(err)
		}
		if base := filepath.Base(name); !IsName(base, testPrefix) {
			t.Errorf("IsName rejects %q, a name that os.MkdirTemp gave", base)
		}
	}
}

func TestSweepInAPrivateParent(t *testing.T) {
	type lockState int
	const (
		noLock lockState = iota
		unheld
		held
		tmpOnly
	)
	const old = PendingMaxAge + time.Second
	for _, tc := range []struct {
		name     string
		dir      string
		lock     lockState
		age      time.Duration
		wantGone bool
	}{
		{"final, lock no process holds", testPrefix + "1", unheld, 0, true},
		{"final, no lock file", testPrefix + "1", noLock, 0, true},
		{"final, lock held by another handle", testPrefix + "1", held, old, false},
		{"pending, lock no process holds", PendingPrefix(testPrefix) + "1", unheld, 0, true},
		{"pending, lock held by another handle", PendingPrefix(testPrefix) + "1", held, old, false},
		{"pending, temporary lock file only, new", PendingPrefix(testPrefix) + "1", tmpOnly, 0, false},
		{"pending, temporary lock file only, past the age limit", PendingPrefix(testPrefix) + "1", tmpOnly, old, true},
		{"pending, no lock file, new", PendingPrefix(testPrefix) + "1", noLock, 0, false},
		{"pending, no lock file, past the age limit", PendingPrefix(testPrefix) + "1", noLock, old, true},
		{"a name that is not the shape of New", testPrefix + "notes", unheld, old, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			parent := t.TempDir()
			dir := filepath.Join(parent, tc.dir)
			other := filepath.Join(parent, "store.scratchy")
			write(t, filepath.Join(dir, "store", "data.sst"), "data")
			write(t, filepath.Join(other, "keep"), "keep")
			switch tc.lock {
			case unheld:
				write(t, filepath.Join(dir, LockName), "")
			case held:
				write(t, filepath.Join(dir, LockName), "")
				lock, err := flock.OpenExisting(filepath.Join(dir, LockName), flock.Exclusive)
				if err != nil {
					t.Fatalf("flock.OpenExisting: %v", err)
				}
				defer lock.Close()
			case tmpOnly:
				write(t, filepath.Join(dir, tmpLockName), "")
			}
			age(t, dir, tc.age)
			before := lockFiles(t, parent)

			if err := Sweep(parent, testPrefix, PrivateParent); err != nil {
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

// TestSweepInASharedParent checks that Sweep removes nothing in a parent
// that holds other files, and names each directory that has the name of a
// scratch directory and that no process holds.
func TestSweepInASharedParent(t *testing.T) {
	parent := t.TempDir()
	named := []string{
		filepath.Join(parent, testPrefix+"1"),                // a lock that no process holds
		filepath.Join(parent, testPrefix+"2"),                // no lock file
		filepath.Join(parent, PendingPrefix(testPrefix)+"3"), // a pending name
		filepath.Join(parent, testPrefix+"4"),                // a lock file that is a link
	}
	write(t, filepath.Join(named[0], LockName), "")
	write(t, filepath.Join(named[0], "a.go"), "package a\n")
	write(t, filepath.Join(named[1], "b.go"), "package b\n")
	write(t, filepath.Join(named[2], tmpLockName), "")
	write(t, filepath.Join(named[2], "c.go"), "package c\n")
	write(t, filepath.Join(named[3], "d.go"), "package d\n")
	outside := filepath.Join(t.TempDir(), "outside")
	write(t, outside, "keep me\n")
	if err := os.Symlink(outside, filepath.Join(named[3], LockName)); err != nil {
		t.Fatal(err)
	}
	for _, d := range named {
		age(t, d, 2*PendingMaxAge)
	}

	heldDir := filepath.Join(parent, testPrefix+"5")
	write(t, filepath.Join(heldDir, LockName), "")
	lock, err := flock.OpenExisting(filepath.Join(heldDir, LockName), flock.Exclusive)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()

	// A directory that a live New still builds holds its temporary lock
	// file, and has no lock file yet. It is old, so Sweep probes the file.
	buildingDir := filepath.Join(parent, PendingPrefix(testPrefix)+"9")
	write(t, filepath.Join(buildingDir, tmpLockName), "")
	building, err := flock.OpenExisting(filepath.Join(buildingDir, tmpLockName), flock.Exclusive)
	if err != nil {
		t.Fatal(err)
	}
	defer building.Close()
	age(t, buildingDir, 2*PendingMaxAge)

	// A pending directory whose lock file New renamed while it held it.
	renamedDir := filepath.Join(parent, PendingPrefix(testPrefix)+"10")
	write(t, filepath.Join(renamedDir, LockName), "")
	renamed, err := flock.OpenExisting(filepath.Join(renamedDir, LockName), flock.Exclusive)
	if err != nil {
		t.Fatal(err)
	}
	defer renamed.Close()
	age(t, renamedDir, 2*PendingMaxAge)

	// A young pending directory whose temporary lock file New created and
	// did not lock yet.
	youngDir := filepath.Join(parent, PendingPrefix(testPrefix)+"11")
	write(t, filepath.Join(youngDir, tmpLockName), "")

	ignored := []string{
		filepath.Join(parent, testPrefix+"notes"), // not the shape of New
		filepath.Join(parent, testPrefix+"012"),   // not the shape of New
		filepath.Join(parent, "other.scratch-6"),  // another prefix
	}
	for _, d := range ignored {
		write(t, filepath.Join(d, "keep.go"), "package keep\n")
	}
	file := filepath.Join(parent, testPrefix+"7") // a file, not a directory
	write(t, file, "x")
	link := filepath.Join(parent, testPrefix+"8") // a link to a directory
	if err := os.Symlink(ignored[0], link); err != nil {
		t.Fatal(err)
	}
	before := lockFiles(t, parent)

	err = Sweep(parent, testPrefix, SharedParent)

	if err == nil {
		t.Fatal("Sweep = nil, want an error that names the directories that it left")
	}
	for _, d := range named {
		if !strings.Contains(err.Error(), d) {
			t.Errorf("the error does not name %s: %v", d, err)
		}
		if !exists(t, d) {
			t.Errorf("Sweep removed %s", d)
		}
	}
	for _, d := range append([]string{heldDir, buildingDir, renamedDir, youngDir, file, link}, ignored...) {
		if strings.Contains(err.Error(), d) {
			t.Errorf("the error names %s, which is held or is not a directory with the name of a scratch directory", d)
		}
	}
	for _, f := range []string{
		filepath.Join(named[0], "a.go"), filepath.Join(named[1], "b.go"), filepath.Join(named[2], "c.go"),
		filepath.Join(named[3], "d.go"), filepath.Join(heldDir, LockName), filepath.Join(buildingDir, tmpLockName), filepath.Join(ignored[0], "keep.go"),
	} {
		if !exists(t, f) {
			t.Errorf("Sweep removed %s", f)
		}
	}
	for _, want := range []string{"remove it by hand if it is not yours", "codegraph did not remove"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the error does not contain %q: %v", want, err)
		}
	}
	if got, readErr := os.ReadFile(outside); readErr != nil || string(got) != "keep me\n" {
		t.Errorf("outside file = %q, %v, want it unchanged", got, readErr)
	}
	// Positive assertion: Sweep created no lock file.
	if got := lockFiles(t, parent); len(got) != len(before) {
		t.Errorf("lock files after Sweep: %v, before: %v", got, before)
	}
}

func TestSweepNamesNothingThatAProcessHolds(t *testing.T) {
	parent := t.TempDir()
	d, err := New(parent, testPrefix, false)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer func() { _ = d.Remove() }()

	for _, scope := range []Parent{SharedParent, PrivateParent} {
		if err := Sweep(parent, testPrefix, scope); err != nil {
			t.Fatalf("Sweep in scope %v = %v, want nil for a directory whose lock is held", scope, err)
		}
		if !exists(t, d.Path()) {
			t.Fatalf("Sweep in scope %v removed a directory whose owner holds its lock", scope)
		}
	}
}

// TestSweepTreatsTheZeroScopeAsShared checks that a caller that does not
// choose a scope cannot delete.
func TestSweepTreatsTheZeroScopeAsShared(t *testing.T) {
	parent := t.TempDir()
	dir := filepath.Join(parent, testPrefix+"1")
	write(t, filepath.Join(dir, "a.go"), "package a\n")

	var scope Parent
	err := Sweep(parent, testPrefix, scope)

	if err == nil || !strings.Contains(err.Error(), dir) {
		t.Fatalf("Sweep = %v, want an error that names %s", err, dir)
	}
	if !exists(t, filepath.Join(dir, "a.go")) {
		t.Errorf("Sweep removed a.go for the zero scope")
	}
}

func TestSweepRemovesAPrivateDirectoryWithALinkedLock(t *testing.T) {
	outside := filepath.Join(t.TempDir(), "outside")
	write(t, outside, "keep me\n")
	parent := t.TempDir()
	dirs := []string{testPrefix + "1", PendingPrefix(testPrefix) + "2"}
	for _, name := range dirs {
		write(t, filepath.Join(parent, name, "data"), "data")
		if err := os.Symlink(outside, filepath.Join(parent, name, LockName)); err != nil {
			t.Fatal(err)
		}
	}

	if err := Sweep(parent, testPrefix, PrivateParent); err != nil {
		t.Fatalf("Sweep: %v", err)
	}

	for _, name := range dirs {
		if exists(t, filepath.Join(parent, name)) {
			t.Errorf("Sweep left %s, whose lock file is a link", name)
		}
	}
	if got, err := os.ReadFile(outside); err != nil || string(got) != "keep me\n" {
		t.Fatalf("outside file = %q, %v, want it unchanged", got, err)
	}
}

// TestSweepDoesNotFollowALinkedDirectory checks that a link with the name
// of a scratch directory is neither followed nor removed. A real leftover in
// the same parent goes, which shows that Sweep ran.
func TestSweepDoesNotFollowALinkedDirectory(t *testing.T) {
	victim := t.TempDir()
	write(t, filepath.Join(victim, "keep.txt"), "keep me\n")
	write(t, filepath.Join(victim, LockName), "")
	parent := t.TempDir()
	link := filepath.Join(parent, testPrefix+"1")
	if err := os.Symlink(victim, link); err != nil {
		t.Fatal(err)
	}
	leftover := filepath.Join(parent, testPrefix+"2")
	write(t, filepath.Join(leftover, LockName), "")

	if err := Sweep(parent, testPrefix, PrivateParent); err != nil {
		t.Fatalf("Sweep: %v", err)
	}

	if exists(t, leftover) {
		t.Errorf("Sweep did not remove the real leftover %s", leftover)
	}
	if _, err := os.Readlink(link); err != nil {
		t.Errorf("the link is gone: %v", err)
	}
	for _, name := range []string{"keep.txt", LockName} {
		if !exists(t, filepath.Join(victim, name)) {
			t.Errorf("Sweep deleted %s through the link", name)
		}
	}
}

// TestSweepProbesALockFileItCannotWrite checks the lock files of a live
// directory that another user could own: a held lock file without the write
// bit is held, and a held lock file that Sweep cannot open stays with an
// error that gives no advice to remove it.
func TestSweepProbesALockFileItCannotWrite(t *testing.T) {
	skipAsRoot(t)
	for _, scope := range []Parent{PrivateParent, SharedParent} {
		t.Run(map[Parent]string{PrivateParent: "private", SharedParent: "shared"}[scope], func(t *testing.T) {
			parent := t.TempDir()
			held := func(name string, mode os.FileMode) string {
				dir := filepath.Join(parent, testPrefix+name)
				lockPath := filepath.Join(dir, LockName)
				write(t, lockPath, "")
				lock, err := flock.OpenExisting(lockPath, flock.Exclusive)
				if err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { lock.Close() })
				if err := os.Chmod(lockPath, mode); err != nil {
					t.Fatal(err)
				}
				return dir
			}
			readOnly := held("1", 0o444)
			unreadable := held("2", 0)

			err := Sweep(parent, testPrefix, scope)

			if err == nil || !strings.Contains(err.Error(), unreadable) || !strings.Contains(err.Error(), "could not check whether a process holds it") {
				t.Fatalf("Sweep = %v, want an error that names %s and says that it could not be checked", err, unreadable)
			}
			if strings.Contains(err.Error(), "by hand") {
				t.Errorf("Sweep = %v, want no advice to remove a directory whose lock it could not read", err)
			}
			if strings.Contains(err.Error(), readOnly) {
				t.Errorf("Sweep = %v, want no error for %s, whose read-only lock file is held", err, readOnly)
			}
			for _, d := range []string{readOnly, unreadable} {
				if !exists(t, filepath.Join(d, LockName)) {
					t.Errorf("Sweep removed %s", d)
				}
			}
		})
	}
}

// TestSweepLeavesADirectoryItCannotOpen checks both kinds of parent: a
// directory that Sweep cannot open may be held by a live process, so Sweep
// leaves it and gives no advice to remove it.
func TestSweepLeavesADirectoryItCannotOpen(t *testing.T) {
	skipAsRoot(t)
	for _, tc := range []struct {
		name string
		kind Parent
	}{
		{"shared parent", SharedParent},
		{"private parent", PrivateParent},
	} {
		t.Run(tc.name, func(t *testing.T) {
			parent := t.TempDir()
			dir := filepath.Join(parent, testPrefix+"1")
			write(t, filepath.Join(dir, LockName), "")
			if err := os.Chmod(dir, 0); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })

			err := Sweep(parent, testPrefix, tc.kind)

			if err == nil || !strings.Contains(err.Error(), dir) || !strings.Contains(err.Error(), "could not check whether a process holds it") {
				t.Fatalf("Sweep = %v, want an error that names %s and says that it could not be checked", err, dir)
			}
			if strings.Contains(err.Error(), "by hand") {
				t.Errorf("Sweep = %v, want no advice to remove a directory it could not open", err)
			}
			if !exists(t, dir) {
				t.Errorf("Sweep removed %s", dir)
			}
		})
	}
}

func TestSweepReportsALeftoverThatStays(t *testing.T) {
	skipAsRoot(t)
	parent := t.TempDir()
	dir := filepath.Join(parent, testPrefix+"1")
	write(t, filepath.Join(dir, LockName), "")
	write(t, filepath.Join(dir, "sub", "data"), "data")
	// A directory without the write bit keeps its entries.
	if err := os.Chmod(filepath.Join(dir, "sub"), 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(filepath.Join(dir, "sub"), 0o755) })

	err := Sweep(parent, testPrefix, PrivateParent)

	if err == nil || !strings.Contains(err.Error(), dir) || !strings.Contains(err.Error(), "remove it by hand") {
		t.Fatalf("Sweep = %v, want an error that names %s and says to remove it by hand", err, dir)
	}
	if !exists(t, filepath.Join(dir, "sub", "data")) {
		t.Errorf("the leftover lost a file that Sweep could not remove")
	}
}

// TestSweepGivesEachEntryItCannotRemoveAnErrorOfItsOwn checks that the error
// of a leftover that cannot be emptied is a join with one complete error for
// each entry, and that each one names its path once and holds no newline.
// The entry is the top entry of the directory that fails.
func TestSweepGivesEachEntryItCannotRemoveAnErrorOfItsOwn(t *testing.T) {
	skipAsRoot(t)
	parent := t.TempDir()
	dir := filepath.Join(parent, testPrefix+"1")
	write(t, filepath.Join(dir, LockName), "")
	for _, sub := range []string{"sub1", "sub2"} {
		write(t, filepath.Join(dir, sub, "data"), "data")
		// A directory without the write bit keeps its entries.
		if err := os.Chmod(filepath.Join(dir, sub), 0o555); err != nil {
			t.Fatal(err)
		}
		sub := sub
		t.Cleanup(func() { _ = os.Chmod(filepath.Join(dir, sub), 0o755) })
	}

	err := Sweep(parent, testPrefix, PrivateParent)

	parts := joinedErrors(err)
	if len(parts) != 2 {
		t.Fatalf("Sweep = %v, want a join of two errors", err)
	}
	for i, e := range parts {
		text := e.Error()
		path := filepath.Join(dir, []string{"sub1", "sub2"}[i])
		if strings.Contains(text, "\n") || strings.Count(text, dir) != 1 || !strings.Contains(text, path) || !strings.HasSuffix(text, "remove it by hand") {
			t.Errorf("error %d = %q, want one line that names %s once and ends by saying to remove it by hand", i, text, path)
		}
	}
	if !exists(t, dir) {
		t.Errorf("Sweep removed a directory that it could not empty")
	}
}

// joinedErrors returns the errors that err joins, flattened, or err itself.
func joinedErrors(err error) []error {
	joined, ok := err.(interface{ Unwrap() []error })
	if !ok {
		return []error{err}
	}
	var out []error
	for _, e := range joined.Unwrap() {
		out = append(out, joinedErrors(e)...)
	}
	return out
}

func TestSweepReportsAParentThatCannotBeRead(t *testing.T) {
	skipAsRoot(t)
	parent := t.TempDir()
	if err := os.Chmod(parent, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(parent, 0o755) })

	err := Sweep(parent, testPrefix, PrivateParent)

	if err == nil || strings.Count(err.Error(), parent) != 1 || strings.Contains(err.Error(), "scratchdir:") {
		t.Fatalf("Sweep = %v, want an error that names %s once", err, parent)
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
		// Positive assertion: the lock file has its name, and its lock is held.
		lockPath := filepath.Join(d.Path(), LockName)
		if !exists(t, lockPath) {
			t.Fatalf("%s does not exist after New", lockPath)
		}
		if lock, err := flock.OpenExisting(lockPath, flock.Exclusive); !flock.IsHeld(err) {
			if err == nil {
				lock.Close()
			}
			t.Fatalf("a second lock on %s: %v, want held", lockPath, err)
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
		if err := Sweep(parent, testPrefix, PrivateParent); err != nil {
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

// TestPrefixMustEndInDash checks that New and Sweep refuse a prefix that
// does not end in "-". With such a prefix a pending name would start with
// the prefix, and Sweep with the prefix "" would take every directory of
// the parent for its own.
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
	// an unlocked directory of it in a private parent.
	parent := t.TempDir()
	d, err := New(parent, testPrefix, false)
	if err != nil {
		t.Fatalf("New with the prefix %q: %v", testPrefix, err)
	}
	if err := d.Unlock(); err != nil {
		t.Fatalf("Unlock: %v", err)
	}
	if err := Sweep(parent, testPrefix, PrivateParent); err != nil {
		t.Fatalf("Sweep: %v", err)
	}
	if _, err := os.Stat(d.Path()); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("Sweep left the unlocked directory %s: %v", d.Path(), err)
	}
}

// swapped makes a Dir with New, moves its directory away, and returns the
// Dir and the new place of the directory. The test then puts something
// else at the old path.
func swapped(t *testing.T) (d *Dir, moved string) {
	t.Helper()
	d, err := New(t.TempDir(), testPrefix, false)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	moved = filepath.Join(t.TempDir(), "moved")
	if err := os.Rename(d.Path(), moved); err != nil {
		t.Fatal(err)
	}
	return d, moved
}

func TestRemoveRefusesALinkAtThePath(t *testing.T) {
	victim := t.TempDir()
	write(t, filepath.Join(victim, "keep.txt"), "keep me\n")
	d, moved := swapped(t)
	if err := os.Symlink(victim, d.Path()); err != nil {
		t.Fatal(err)
	}

	err := d.Remove()

	if err == nil {
		t.Errorf("Remove of a directory that a link replaced gave no error")
	}
	if !exists(t, filepath.Join(victim, "keep.txt")) {
		t.Errorf("Remove deleted keep.txt in the directory that the link leads to")
	}
	if !exists(t, filepath.Join(moved, LockName)) {
		t.Errorf("Remove emptied the directory that New made, though path no longer leads to it")
	}
}

// TestRemoveRefusesAnotherDirectoryWithTheSameLock checks the identity of
// the directory itself: the new directory at the path holds a hard link to
// the lock file that the Dir holds.
func TestRemoveRefusesAnotherDirectoryWithTheSameLock(t *testing.T) {
	d, moved := swapped(t)
	if err := os.Mkdir(d.Path(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(filepath.Join(moved, LockName), filepath.Join(d.Path(), LockName)); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(d.Path(), "keep.txt"), "keep me\n")

	err := d.Remove()

	if err == nil {
		t.Errorf("Remove of a directory that is not the one that New made gave no error")
	}
	for _, name := range []string{"keep.txt", LockName} {
		if !exists(t, filepath.Join(d.Path(), name)) {
			t.Errorf("Remove deleted %s in a directory that New did not make", name)
		}
	}
}

// TestRemoveRefusesADirectoryWhoseLockIsAnotherFile checks the lock file:
// the directory is the one that New made, but its .lock is not the file that
// the Dir holds.
func TestRemoveRefusesADirectoryWhoseLockIsAnotherFile(t *testing.T) {
	d, err := New(t.TempDir(), testPrefix, false)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	lock := filepath.Join(d.Path(), LockName)
	if err := os.Remove(lock); err != nil {
		t.Fatal(err)
	}
	write(t, lock, "another file\n")
	write(t, filepath.Join(d.Path(), "keep.txt"), "keep me\n")

	err = d.Remove()

	if err == nil {
		t.Errorf("Remove of a directory with another lock file gave no error")
	}
	for _, name := range []string{"keep.txt", LockName} {
		if !exists(t, filepath.Join(d.Path(), name)) {
			t.Errorf("Remove deleted %s although the lock file is not the one that the Dir holds", name)
		}
	}
}

// TestRemoveNamedLeavesALinkThatReplacedTheDirectory checks the last step
// of a removal: a link at the path, put there after the directory was
// emptied, is not unlinked, and what it leads to is not removed.
func TestRemoveNamedLeavesALinkThatReplacedTheDirectory(t *testing.T) {
	victim := t.TempDir()
	write(t, filepath.Join(victim, "keep.txt"), "keep me\n")
	parent := t.TempDir()
	path := filepath.Join(parent, testPrefix+"1")
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}
	id, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(victim, path); err != nil {
		t.Fatal(err)
	}

	if err := removeNamed(path, id); err == nil {
		t.Errorf("removeNamed of a link gave no error")
	}

	if _, err := os.Readlink(path); err != nil {
		t.Errorf("the link is gone: %v", err)
	}
	if !exists(t, filepath.Join(victim, "keep.txt")) {
		t.Errorf("removeNamed deleted keep.txt in the directory that the link leads to")
	}
}

// TestRemoveNamedLeavesAnotherEmptyDirectory checks the identity test of the
// last step on its own: a link is refused by rmdir anyway, but another
// empty directory at the path is not.
func TestRemoveNamedLeavesAnotherEmptyDirectory(t *testing.T) {
	parent := t.TempDir()
	path := filepath.Join(parent, testPrefix+"1")
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}
	id, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	// The first directory moves away and stays, so that the new one cannot
	// reuse its identity.
	if err := os.Rename(path, filepath.Join(parent, "moved")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0o755); err != nil {
		t.Fatal(err)
	}

	if err := removeNamed(path, id); err == nil {
		t.Errorf("removeNamed of a directory that is not the one that was emptied gave no error")
	}

	if !exists(t, path) {
		t.Errorf("removeNamed removed another empty directory")
	}
}

func TestRemoveReportsADirectoryThatStays(t *testing.T) {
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
	if entries, readErr := os.ReadDir(d.Path()); readErr != nil || len(entries) != 0 {
		t.Fatalf("the leftover holds %v, %v, want it empty", entries, readErr)
	}

	// Positive assertion: the next sweep in a private parent removes it.
	if err := Sweep(parent, testPrefix, PrivateParent); err != nil {
		t.Fatalf("Sweep: %v", err)
	}
	if exists(t, d.Path()) {
		t.Errorf("Sweep left the directory that Remove could not delete")
	}
}
