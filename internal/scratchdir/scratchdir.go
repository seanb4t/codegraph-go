// Package scratchdir makes temporary directories that a later run can
// clean up safely. The owner of a directory holds an exclusive flock on a
// lock file inside it for as long as the directory exists. Sweep removes
// the directories whose lock it can take: the remains of a process that
// stopped. It never removes the directory of a live owner.
//
// A directory name that starts with a prefix does not show that New made
// the directory. Sweep and Owned accept a directory only when its name has
// the exact shape that New gives, and, outside a directory that only
// codegraph writes in, only when it also holds the lock file that New
// wrote with the marker. Every removal goes through a handle on the
// directory that was checked, so a link that replaces the directory
// afterwards leads nowhere.
package scratchdir

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/seanb4t/codegraph-go/internal/flock"
	"github.com/seanb4t/codegraph-go/internal/fsatomic"
	"github.com/seanb4t/codegraph-go/internal/nofollow"
)

const (
	// LockName is the name of the lock file inside a directory.
	LockName = ".lock"

	// PendingMaxAge is how long Sweep leaves a directory that New may still
	// be building: a pending directory with no lock file, and a directory
	// that holds nothing of value. New gives the lock file its name far
	// sooner than this, so an older directory belongs to a process that
	// stopped.
	PendingMaxAge = time.Minute

	// tmpLockName is the name under which New creates and locks the lock
	// file, before the file gets the name that Sweep looks for.
	tmpLockName = ".lock.tmp"

	// Marker is the content of every lock file that New makes. A lock file
	// without it does not show that New made the directory.
	Marker = "codegraph-scratch\n"

	gitignoreName    = ".gitignore"
	gitignoreContent = "*\n"
)

// Parent says what the parent directory of a scratch directory is, and so
// how much a name proves.
type Parent int

const (
	// SharedParent is a directory that other programs and people also write
	// in, such as the directory that holds a store that a link moved out of
	// .codegraph. A directory there is a scratch directory of New only when
	// it also holds a lock file with the marker.
	SharedParent Parent = iota
	// PrivateParent is a directory that only codegraph writes in, such as
	// the resolved .codegraph directory. The name shape alone is enough.
	PrivateParent
)

// Dir is a temporary directory and the lock that its owner holds.
type Dir struct {
	path string
	lock *os.File
	// id is the identity of the directory that New made. Remove works only
	// on the directory that path leads to when it still has this identity.
	id os.FileInfo
}

// checkPrefix returns an error for a prefix that New and Sweep cannot
// work with. A prefix must end in "-": PendingPrefix replaces that dash,
// so a pending name never starts with the prefix. An empty prefix would
// also make Sweep take every directory of the parent for its own.
func checkPrefix(prefix string) error {
	if len(prefix) < 2 || !strings.HasSuffix(prefix, "-") {
		return fmt.Errorf("scratchdir: the prefix %q must have a name and end in \"-\"", prefix)
	}
	return nil
}

// PendingPrefix is the prefix of a directory of prefix that New did not
// finish yet. It never has prefix itself as a prefix, so a pending
// directory does not look like a finished one. That holds because prefix
// ends in "-", which New and Sweep check.
func PendingPrefix(prefix string) string {
	return strings.TrimSuffix(prefix, "-") + ".pending-"
}

// IsName reports whether name is a name that New gives to a directory of
// prefix, or to the pending form of it: the prefix, then the decimal digits
// of a 32-bit number, as os.MkdirTemp writes them. The name of a directory
// that a person made, such as <prefix>notes, does not match.
func IsName(name, prefix string) bool {
	return hasShape(name, prefix) || hasShape(name, PendingPrefix(prefix))
}

func hasShape(name, prefix string) bool {
	digits, ok := strings.CutPrefix(name, prefix)
	if !ok {
		return false
	}
	n, err := strconv.ParseUint(digits, 10, 32)
	return err == nil && strconv.FormatUint(n, 10) == digits
}

// New creates the directory <parent>/<prefix><random> and returns it with
// its lock held. With gitignore set, the directory holds a .gitignore that
// hides everything in it from git.
//
// New builds the directory under a pending name. It creates the lock file
// under a temporary name, locks it, writes the marker into it, and only
// then gives it its name. So a lock file that has its name always had its
// lock and its marker, and Sweep cannot take the lock of a directory that
// New still builds. The directory gets its final name last.
func New(parent, prefix string, gitignore bool) (*Dir, error) {
	if err := checkPrefix(prefix); err != nil {
		return nil, err
	}
	pending, err := os.MkdirTemp(parent, PendingPrefix(prefix)+"*")
	if err != nil {
		return nil, err
	}
	fail := func(err error) (*Dir, error) {
		os.RemoveAll(pending)
		return nil, err
	}
	if err := os.Chmod(pending, 0o755); err != nil {
		return fail(err)
	}
	if gitignore {
		if err := os.WriteFile(filepath.Join(pending, gitignoreName), []byte(gitignoreContent), 0o644); err != nil {
			return fail(err)
		}
	}
	lock, err := flock.Create(filepath.Join(pending, tmpLockName), flock.Exclusive)
	if err != nil {
		return fail(err)
	}
	if _, err := lock.WriteString(Marker); err != nil {
		lock.Close()
		return fail(err)
	}
	if err := os.Rename(filepath.Join(pending, tmpLockName), filepath.Join(pending, LockName)); err != nil {
		lock.Close()
		return fail(err)
	}
	suffix := strings.TrimPrefix(filepath.Base(pending), PendingPrefix(prefix))
	path := filepath.Join(parent, prefix+suffix)
	if err := fsatomic.RenameDir(pending, path); err != nil {
		lock.Close()
		return fail(err)
	}
	id, err := os.Lstat(path)
	if err != nil {
		lock.Close()
		return fail(err)
	}
	return &Dir{path: path, lock: lock, id: id}, nil
}

// Path is the path of the directory.
func (d *Dir) Path() string {
	return d.path
}

// Remove deletes the directory, then releases its lock. It acts only when
// path still leads to the directory that New made and that directory still
// holds the lock file that this process holds, and it deletes through a
// handle on that directory, so a link that replaced path is never followed.
// The lock file goes last. When the directory itself cannot go, Remove puts
// a lock file with the marker back, so that a later Sweep can still
// recognize the leftover.
func (d *Dir) Remove() error {
	var err error
	if rmErr := d.remove(); rmErr != nil {
		err = fmt.Errorf("scratchdir: %s could not be removed: %w: remove it by hand", d.path, rmErr)
	}
	return errors.Join(err, d.lock.Close())
}

func (d *Dir) remove() error {
	root, err := openRoot(d.path, d.id)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer root.Close()
	onDisk, err := root.Lstat(LockName)
	held, heldErr := d.lock.Stat()
	if err != nil || heldErr != nil || !os.SameFile(onDisk, held) {
		return errors.New("it does not hold the lock file that this process holds")
	}
	return removeDir(root, d.path, d.id, LockName)
}

// Unlock releases the lock and leaves the directory. A caller that moves
// the directory to a permanent place calls it after the move.
func (d *Dir) Unlock() error {
	return d.lock.Close()
}

// Owned reports whether the directory at dir holds the lock file that New
// makes, or the temporary one that New makes before it, with the marker. A
// regular file of that name without the marker, and a link of that name, do
// not count. The error is non-nil when the answer cannot be told, for
// example when a file cannot be read. Owned does not look at the name of
// dir: a caller checks it with IsName first. A path that is not a directory
// is not owned.
func Owned(dir string) (bool, error) {
	for _, name := range []string{LockName, tmpLockName} {
		path := filepath.Join(dir, name)
		info, err := os.Lstat(path)
		switch {
		case errors.Is(err, fs.ErrNotExist), errors.Is(err, syscall.ENOTDIR):
			continue
		case err != nil:
			return false, err
		case !info.Mode().IsRegular():
			continue
		}
		f, err := nofollow.OpenFile(path, os.O_RDONLY, 0)
		switch {
		case errors.Is(err, fs.ErrNotExist), errors.Is(err, nofollow.ErrSymlink):
			continue
		case err != nil:
			return false, err
		}
		ok := hasMarker(f)
		f.Close()
		if ok {
			return true, nil
		}
	}
	return false, nil
}

// hasMarker reports whether the content of f is exactly the marker.
func hasMarker(f *os.File) bool {
	buf := make([]byte, len(Marker)+1)
	n, _ := f.ReadAt(buf, 0)
	return string(buf[:n]) == Marker
}

// Sweep removes each leftover directory of prefix under parent, and returns
// an error for each one that it could not check or remove. It never gives a
// lock file to a directory that did not hold one. It looks only at a real
// directory, not a link, whose name IsName accepts. Then:
//
//   - A directory whose lock file Sweep can lock goes away. Its owner
//     stopped. For a SharedParent, the lock file must hold the marker.
//   - A directory whose lock another handle holds stays, and is no error.
//   - In a PrivateParent, a directory with no lock file, or whose lock
//     file is a link, goes away, and a pending one goes away once it is
//     older than PendingMaxAge.
//   - In a SharedParent, a pending directory that holds only the temporary
//     lock file with the marker goes away once it is older than
//     PendingMaxAge.
//   - In a SharedParent, any other directory stays, unless it is empty or
//     holds only the .gitignore that New writes, and is older than
//     PendingMaxAge. Then Sweep removes it with rmdir, and never removes
//     anything else in it.
//
// A directory that Sweep cannot remove stays, with its lock file when it
// had one, and its error names the directory and says to remove it by hand.
func Sweep(parent, prefix string, scope Parent) error {
	if err := checkPrefix(prefix); err != nil {
		return err
	}
	entries, err := os.ReadDir(parent)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("scratchdir: looking for leftover directories in %s: %w", parent, err)
	}
	var errs []error
	for _, e := range entries {
		pending := hasShape(e.Name(), PendingPrefix(prefix))
		if !pending && !hasShape(e.Name(), prefix) {
			continue
		}
		if err := sweepOne(filepath.Join(parent, e.Name()), pending, scope); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func sweepOne(path string, pending bool, scope Parent) error {
	info, err := os.Lstat(path)
	if err != nil {
		return sweepError(path, err)
	}
	if !info.IsDir() {
		return nil
	}
	root, err := openRoot(path, info)
	if err != nil {
		return sweepError(path, err)
	}
	defer root.Close()

	lockInfo, err := root.Lstat(LockName)
	switch {
	case err == nil && lockInfo.Mode().IsRegular():
		f, err := root.OpenFile(LockName, os.O_RDWR, 0)
		if err != nil {
			return sweepError(path, err)
		}
		if opened, err := f.Stat(); err != nil || !os.SameFile(opened, lockInfo) {
			f.Close()
			return sweepError(path, errors.New("the lock file changed while it was opened"))
		}
		if scope == SharedParent && !hasMarker(f) {
			f.Close()
			return sweepUnowned(root, path, info)
		}
		if err := flock.Acquire(f, flock.Exclusive); err != nil {
			f.Close()
			if flock.IsHeld(err) {
				return nil
			}
			return sweepError(path, err)
		}
		return (&Dir{path: path, lock: f, id: info}).Remove()
	case err == nil || errors.Is(err, fs.ErrNotExist):
		// The lock file is a link or another kind of file, or it does not
		// exist.
		if scope == SharedParent {
			if pending && errors.Is(err, fs.ErrNotExist) && markedFile(root, tmpLockName) && older(root) {
				return sweepError(path, removeDir(root, path, info, tmpLockName))
			}
			return sweepUnowned(root, path, info)
		}
		if pending && errors.Is(err, fs.ErrNotExist) && !older(root) {
			return nil
		}
		return sweepError(path, removeDir(root, path, info, ""))
	default:
		return sweepError(path, err)
	}
}

// sweepUnowned removes the directory that root holds when it is old and
// holds nothing or only the .gitignore of New. It removes the directory
// with rmdir.
func sweepUnowned(root *os.Root, path string, id os.FileInfo) error {
	if !older(root) {
		return nil
	}
	names, err := listNames(root)
	if err != nil {
		return sweepError(path, err)
	}
	for _, name := range names {
		if name != gitignoreName || !isGitignore(root) {
			return nil
		}
	}
	for _, name := range names {
		if err := root.Remove(name); err != nil {
			return sweepError(path, err)
		}
	}
	return sweepError(path, removeNamed(path, id))
}

// sweepError names the leftover directory that an error is about. It
// returns nil for a directory that is gone already.
func sweepError(path string, err error) error {
	if err == nil || errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return fmt.Errorf("scratchdir: a leftover directory could not be checked or removed: %s: %w: remove it by hand", path, err)
}

// openRoot opens the directory at path as a root and checks that it is the
// directory with the identity id, so that a link that now stands at path
// is refused.
func openRoot(path string, id os.FileInfo) (*os.Root, error) {
	root, err := os.OpenRoot(path)
	if err != nil {
		return nil, err
	}
	info, err := root.Stat(".")
	if err == nil && !os.SameFile(info, id) {
		err = errors.New("it is not the directory that was checked")
	}
	if err != nil {
		root.Close()
		return nil, err
	}
	return root, nil
}

func listNames(root *os.Root) ([]string, error) {
	dir, err := root.Open(".")
	if err != nil {
		return nil, err
	}
	defer dir.Close()
	return dir.Readdirnames(-1)
}

// older reports whether the directory that root holds is older than
// PendingMaxAge. A directory whose age cannot be read is not old.
func older(root *os.Root) bool {
	info, err := root.Stat(".")
	return err == nil && time.Since(info.ModTime()) > PendingMaxAge
}

// markedFile reports whether the file name in root is a regular file with
// the marker.
func markedFile(root *os.Root, name string) bool {
	info, err := root.Lstat(name)
	if err != nil || !info.Mode().IsRegular() {
		return false
	}
	f, err := root.Open(name)
	if err != nil {
		return false
	}
	defer f.Close()
	opened, err := f.Stat()
	return err == nil && os.SameFile(opened, info) && hasMarker(f)
}

// isGitignore reports whether the .gitignore in root is a regular file with
// exactly the content that New writes.
func isGitignore(root *os.Root) bool {
	info, err := root.Lstat(gitignoreName)
	if err != nil || !info.Mode().IsRegular() || info.Size() != int64(len(gitignoreContent)) {
		return false
	}
	f, err := root.Open(gitignoreName)
	if err != nil {
		return false
	}
	defer f.Close()
	buf := make([]byte, len(gitignoreContent)+1)
	n, _ := f.ReadAt(buf, 0)
	return string(buf[:n]) == gitignoreContent
}

// removeDir removes everything in the directory that root holds, then the
// directory at path. The file keep, when it is not empty, is the proof of
// ownership: it goes after everything else, and it stays when anything else
// could not go. When the directory itself cannot go, removeDir puts keep
// back with the marker.
func removeDir(root *os.Root, path string, id os.FileInfo, keep string) error {
	names, err := listNames(root)
	if err != nil {
		return fmt.Errorf("reading %s: %w", path, err)
	}
	var errs []error
	for _, name := range names {
		if name != keep {
			errs = append(errs, root.RemoveAll(name))
		}
	}
	if err := errors.Join(errs...); err != nil {
		return fmt.Errorf("emptying %s: %w", path, err)
	}
	if keep != "" {
		if err := root.Remove(keep); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("emptying %s: %w", path, err)
		}
	}
	err = removeNamed(path, id)
	if err == nil || keep == "" {
		return err
	}
	return errors.Join(err, restore(root, path, keep))
}

// removeNamed removes the empty directory at path with rmdir, when path
// still leads to the directory with the identity id.
func removeNamed(path string, id os.FileInfo) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !os.SameFile(info, id) {
		return fmt.Errorf("%s is not the directory that was emptied", path)
	}
	return os.Remove(path)
}

// restore creates the file name, with the marker, in the directory that
// root holds. It creates the file exclusively, so it never writes through
// anything that is there.
func restore(root *os.Root, path, name string) error {
	f, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err == nil {
		_, err = f.WriteString(Marker)
		err = errors.Join(err, f.Close())
	}
	if err != nil {
		return fmt.Errorf("the lock file of %s could not be put back: %w", path, err)
	}
	return nil
}
