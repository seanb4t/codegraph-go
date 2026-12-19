// Package scratchdir makes temporary directories that a later run can
// clean up. The owner of a directory holds an exclusive flock on a lock
// file inside it for as long as the directory exists.
//
// Sweep deletes only in a PrivateParent, a directory that only codegraph
// writes in. There it removes the directories whose lock it can take, which
// are the remains of a process that stopped, and it never removes the
// directory of a live owner. In any other parent a directory with the name
// of a scratch directory may belong to a person, so Sweep deletes nothing
// there. It returns an error that names each such directory that no live
// process holds.
//
// Remove and Sweep delete through a handle on the directory that they
// checked, so a link that replaces the directory afterwards is never
// followed.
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
)

const (
	// LockName is the name of the lock file inside a directory.
	LockName = ".lock"

	// PendingMaxAge is how long Sweep leaves a pending directory in a
	// PrivateParent that holds no lock file, and how long it names no
	// pending directory in a SharedParent. New gives a pending directory
	// its lock file far sooner than this, so an older directory belongs to
	// a process that stopped.
	PendingMaxAge = time.Minute

	// tmpLockName is the name under which New creates and locks the lock
	// file, before the file gets the name that Sweep looks for.
	tmpLockName = ".lock.tmp"
)

// Parent says what the parent directory of a scratch directory is. The zero
// value is SharedParent, so a caller that does not choose gets the safe
// behavior.
type Parent int

const (
	// SharedParent is any directory that is not known to be written by
	// codegraph alone, such as the directory beside a store that a link
	// moved out of .codegraph, or the root of a worktree. A name that has the
	// shape of a scratch directory does not show that codegraph made the
	// directory there, so Sweep removes nothing.
	SharedParent Parent = iota
	// PrivateParent is a directory that only codegraph writes in: a real
	// .codegraph directory, not a link. A directory there with the name of
	// a scratch directory is a scratch directory.
	PrivateParent
)

// Dir is a temporary directory and the lock that its owner holds.
type Dir struct {
	path string
	lock *os.File
	// id is the identity of the directory that New made, or that Sweep
	// opened. Remove acts only on the directory that path leads to while it
	// has this identity.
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
// of a 32-bit number, as os.MkdirTemp writes them. A name that a person
// chose, such as <prefix>notes, does not match.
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
// under a temporary name, locks it, and only then gives it its name. So a
// lock file that has its name always had its lock, and Sweep cannot take
// the lock of a directory that New still builds. The directory gets its
// final name last.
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
	id, err := os.Lstat(pending)
	if err != nil {
		return fail(err)
	}
	if gitignore {
		if err := os.WriteFile(filepath.Join(pending, ".gitignore"), []byte("*\n"), 0o644); err != nil {
			return fail(err)
		}
	}
	lock, err := flock.Create(filepath.Join(pending, tmpLockName), flock.Exclusive)
	if err != nil {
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
	if info, err := os.Lstat(path); err != nil || !os.SameFile(info, id) {
		lock.Close()
		return nil, fmt.Errorf("scratchdir: %s is not the directory that New made: remove it by hand", path)
	}
	return &Dir{path: path, lock: lock, id: id}, nil
}

// Path is the path of the directory.
func (d *Dir) Path() string {
	return d.path
}

// Remove deletes the directory, then releases its lock. It acts only when
// path leads to the directory that New made, and that directory holds the
// lock file that this process holds. It deletes the contents through a
// handle on that directory, so a link that replaced path is never followed.
// A directory that Remove cannot delete stays, and the error names it.
func (d *Dir) Remove() error {
	return errors.Join(d.remove(), d.lock.Close())
}

func (d *Dir) remove() error {
	root, err := openRoot(d.path, d.id)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return byHand(d.path, err)
	}
	defer root.Close()
	onDisk, err := root.Lstat(LockName)
	held, heldErr := d.lock.Stat()
	if err != nil || heldErr != nil || !os.SameFile(onDisk, held) {
		return byHand(d.path, errors.New("it does not hold the lock file that this process holds"))
	}
	return removeDir(root, d.path, d.id)
}

// Unlock releases the lock and leaves the directory. A caller that moves
// the directory to a permanent place calls it after the move.
func (d *Dir) Unlock() error {
	return d.lock.Close()
}

// Sweep deals with each directory of prefix under parent that has the name
// that New gives, and returns the errors of all of them joined. A directory
// whose lock another process holds is left, and is no error. It looks only
// at a real directory, not at a link.
//
// In a PrivateParent, Sweep removes the leftovers of stopped processes:
//
//   - A directory whose lock file Sweep can lock goes away.
//   - A directory with no lock file, or whose lock file is not a regular
//     file, goes away, and a pending directory goes away only when it is
//     older than PendingMaxAge.
//   - A directory that Sweep cannot remove stays, and its error names it
//     and says to remove it by hand.
//
// In any other parent, Sweep removes nothing and creates nothing. It
// returns an error for each directory that no live process holds. A pending
// directory counts as held while it is younger than PendingMaxAge or its
// temporary lock file is held. The error names the directory and says that
// codegraph did not remove it, because a person may have made it.
//
// In both kinds of parent, a directory whose lock file Sweep cannot read
// stays, and its error says that Sweep could not check it and gives no
// advice to remove it. In a shared parent, so does a directory that Sweep
// cannot open.
func Sweep(parent, prefix string, scope Parent) error {
	if err := checkPrefix(prefix); err != nil {
		return err
	}
	entries, err := os.ReadDir(parent)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("codegraph could not look for scratch directories: %w", err)
	}
	var errs []error
	for _, e := range entries {
		pending := hasShape(e.Name(), PendingPrefix(prefix))
		if !pending && !hasShape(e.Name(), prefix) {
			continue
		}
		path := filepath.Join(parent, e.Name())
		if scope == PrivateParent {
			errs = append(errs, sweepPrivate(path, pending))
		} else {
			errs = append(errs, reportShared(path, pending))
		}
	}
	return errors.Join(errs...)
}

// reportShared returns an error that names the directory at path when it
// is a real directory that no live process holds, and nil otherwise. A
// directory that is gone when it is opened is no error.
func reportShared(path string, pending bool) error {
	info, err := os.Lstat(path)
	if err != nil || !info.IsDir() {
		return nil
	}
	root, err := openRoot(path, info)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return unchecked(path, err)
	}
	defer root.Close()
	held, err := sharedHeld(root, pending)
	if err != nil {
		return unchecked(path, err)
	}
	if held {
		return nil
	}
	return fmt.Errorf("codegraph did not remove %s, which has the name of a scratch directory: remove it by hand if it is not yours", path)
}

// unchecked says that codegraph left the directory at path because it
// could not check whether a process holds it. It gives no advice to remove
// the directory, because a live process can hold it.
func unchecked(path string, err error) error {
	return fmt.Errorf("codegraph left %s, which has the name of a scratch directory, because it could not check whether a process holds it: %w", path, err)
}

// sharedHeld reports whether a live process holds the directory that root
// holds, or the error of a lock file that it could not probe.
//
// A pending directory younger than PendingMaxAge counts as held, and its
// lock files are not probed: New creates the temporary lock file before it
// locks it, and a probe in that window would take the lock that New needs.
// An older pending directory probes the temporary lock file before LockName,
// because New renames the one to the other while it holds the lock.
func sharedHeld(root *os.Root, pending bool) (bool, error) {
	names := []string{LockName}
	if pending {
		if !older(root) {
			return true, nil
		}
		names = []string{tmpLockName, LockName}
	}
	for _, name := range names {
		f, state, err := probeLock(root, name)
		if f != nil {
			f.Close()
		}
		if err != nil {
			return false, err
		}
		if state == lockHeld {
			return true, nil
		}
	}
	return false, nil
}

// lockState is what probeLock found.
type lockState int

const (
	// noLockFile: the file does not exist.
	noLockFile lockState = iota
	// notRegularLock: the file is a link or another kind of file.
	notRegularLock
	// lockHeld: another handle holds the lock.
	lockHeld
	// lockTaken: the probe holds the lock, and returns the open file.
	lockTaken
)

// probeLock tries to lock the lock file name in the directory that root
// holds. The file must be regular, and the opened file must be the one that
// was checked. It opens the file for reading and writing, because flock on
// Linux NFS takes an exclusive lock only through a writable handle. When
// that open is not permitted, as for a lock file of another user, it opens
// the file for reading only. A file that is gone when it is opened counts
// as noLockFile. With lockTaken
// the caller owns the open file and its lock. In every other state the file
// is closed.
func probeLock(root *os.Root, name string) (*os.File, lockState, error) {
	info, err := root.Lstat(name)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, noLockFile, nil
	}
	if err != nil {
		return nil, noLockFile, err
	}
	if !info.Mode().IsRegular() {
		return nil, notRegularLock, nil
	}
	f, err := root.OpenFile(name, os.O_RDWR, 0)
	if errors.Is(err, fs.ErrPermission) {
		f, err = root.OpenFile(name, os.O_RDONLY, 0)
	}
	if errors.Is(err, fs.ErrNotExist) {
		return nil, noLockFile, nil
	}
	if err != nil {
		return nil, noLockFile, err
	}
	if opened, err := f.Stat(); err != nil || !os.SameFile(opened, info) {
		f.Close()
		return nil, noLockFile, errors.New("the lock file changed while it was opened")
	}
	if err := flock.Acquire(f, flock.Exclusive); err != nil {
		f.Close()
		if flock.IsHeld(err) {
			return nil, lockHeld, nil
		}
		return nil, noLockFile, err
	}
	return f, lockTaken, nil
}

// sweepPrivate removes the leftover directory at path, in a PrivateParent.
// A directory that it cannot open stays, as in a SharedParent, because a
// live process can hold it.
func sweepPrivate(path string, pending bool) error {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return unchecked(path, err)
	}
	if !info.IsDir() {
		return nil
	}
	root, err := openRoot(path, info)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return unchecked(path, err)
	}
	defer root.Close()

	f, state, err := probeLock(root, LockName)
	switch {
	case err != nil:
		return unchecked(path, err)
	case state == lockHeld:
		return nil
	case state == lockTaken:
		return (&Dir{path: path, lock: f, id: info}).Remove()
	case state == noLockFile && pending && !older(root):
		return nil
	}
	return removeDir(root, path, info)
}

// sweepError names the leftover directory that an error is about. It
// returns nil for a directory that is gone already.
func sweepError(path string, err error) error {
	if err == nil || errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return byHand(path, err)
}

// byHand says that codegraph could not remove path and that a person
// can. The text names the cause and names the path once: when err is a
// *fs.PathError, its path, taken from path when it is relative, is the one
// that fails, and its error is the cause.
func byHand(path string, err error) error {
	var pathErr *fs.PathError
	if errors.As(err, &pathErr) {
		failed := pathErr.Path
		if !filepath.IsAbs(failed) {
			failed = filepath.Join(path, failed)
		}
		return fmt.Errorf("codegraph could not remove %s: %w: remove it by hand", failed, pathErr.Err)
	}
	return fmt.Errorf("codegraph could not remove %s: %w: remove it by hand", path, err)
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

// older reports whether the directory that root holds is older than
// PendingMaxAge. A directory whose age cannot be read is not old.
func older(root *os.Root) bool {
	info, err := root.Stat(".")
	return err == nil && time.Since(info.ModTime()) > PendingMaxAge
}

// removeDir removes everything in the directory that root holds, then the
// directory at path. It returns one error for each entry that it could not
// remove, joined, and leaves the directory then. Each error is complete: it
// names its path and says to remove it by hand. A directory that is gone
// already is no error.
func removeDir(root *os.Root, path string, id os.FileInfo) error {
	dir, err := root.Open(".")
	if err != nil {
		return byHand(path, err)
	}
	names, err := dir.Readdirnames(-1)
	dir.Close()
	if err != nil {
		return byHand(path, err)
	}
	var errs []error
	for _, name := range names {
		if err := root.RemoveAll(name); err != nil {
			errs = append(errs, byHand(path, err))
		}
	}
	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	return sweepError(path, removeNamed(path, id))
}

// removeNamed removes the empty directory at path with rmdir, when path
// still leads to the directory with the identity id. Rmdir refuses a file
// or a link, so a link that replaced the directory is never unlinked.
func removeNamed(path string, id os.FileInfo) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !os.SameFile(info, id) {
		return fmt.Errorf("%s is not the directory that was emptied", path)
	}
	if err := syscall.Rmdir(path); err != nil {
		return &fs.PathError{Op: "rmdir", Path: path, Err: err}
	}
	return nil
}
