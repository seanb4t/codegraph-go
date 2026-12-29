//go:build !darwin

// This backend uses github.com/fsnotify/fsnotify (inotify on Linux).
// fsnotify does not recurse on its own, so Watcher walks the tree at Open
// time and re-adds any newly-created directory on a Create event.

package watch

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"

	"github.com/fsnotify/fsnotify"
	"github.com/seanb4t/codegraph-go/internal/indexer/discover"
)

// Watcher wraps a *fsnotify.Watcher covering a repo root recursively. It
// has no graph or storage knowledge of its own — Run's flush callback is
// the caller's seam into indexer.Sync.
type Watcher struct {
	fsw    *fsnotify.Watcher
	closed atomic.Bool
	// dirs holds the directories the watcher watches, so a Rename or
	// Remove event of a file costs no scan of the watch list. Open fills
	// it, and only the Run loop changes it after that.
	dirs map[string]bool
	// filter is the DirFilter of the root: it names the directories that
	// the watcher never watches and the paths whose events it drops.
	filter discover.DirFilter
	// root is the root of the watched tree, as Open received it.
	root string
}

// Open opens a native fsnotify watcher rooted at root and walks the tree,
// adding every directory that the root's discover.DirFilter does not skip
// to the watch set. So vendor/, dot-prefixed directories and the parts of
// the index are never watched, the same exclusion that discovery applies.
// Run drops the events of the other parts of the index, such as the lock
// files beside the store. An index that Resolve refuses, such as one that
// leads outside root, gives an error that wraps indexdir.ErrIndexRefused.
func Open(root string) (*Watcher, error) {
	filter, err := discover.NewDirFilter(root)
	if err != nil {
		return nil, fmt.Errorf("watch: %w", err)
	}
	fsw, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, fmt.Errorf("watch: creating fsnotify watcher: %w", err)
	}
	w := &Watcher{fsw: fsw, dirs: make(map[string]bool), filter: filter, root: root}
	if err := addRecursive(w, root); err != nil {
		_ = fsw.Close()
		return nil, fmt.Errorf("watch: walking %s: %w", root, err)
	}
	return w, nil
}

// addRecursive walks root, watches every directory that w.filter does not
// skip, and records it in w.dirs. fsnotify watches only the direct children
// of a directory, so recursive coverage needs this walk at startup and
// again for each directory that appears later (see watchLoop).
func addRecursive(w *Watcher, root string) error {
	return filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			return nil
		}
		if p != root && w.filter.SkipDir(p) {
			return filepath.SkipDir
		}
		if err := w.fsw.Add(p); err != nil {
			return err
		}
		w.dirs[p] = true
		return nil
	})
}

// addCreatedDir watches a directory that appeared after Open. addRecursive
// never applies w.filter to its own root, so this function checks the
// created directory first. Without that check, a new .venv/ or vendor/
// directory is walked in full, and kqueue holds one file descriptor for
// every file in it. A path that is not a directory is ignored.
func addCreatedDir(w *Watcher, path string) error {
	if w.filter.SkipDir(path) {
		return nil
	}
	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			// Created and removed before the event was handled.
			return nil
		}
		return err
	}
	if !info.IsDir() {
		return nil
	}
	return addRecursive(w, path)
}

// removeMoved drops the watch of a directory that moved away from path
// or was deleted, and the watches of every directory below it. The
// removal must happen before the Create event of the directory's new
// path, or of a new directory under the same name, is handled: a watch
// left under the old path is dropped later by fsnotify, and that drop
// takes the fresh watch with it. A path that is not a watched directory,
// such as a file, costs one map lookup.
func removeMoved(w *Watcher, path string) {
	if !w.dirs[path] {
		return
	}
	prefix := path + string(filepath.Separator)
	for p := range w.dirs {
		if p != path && !strings.HasPrefix(p, prefix) {
			continue
		}
		delete(w.dirs, p)
		if err := w.fsw.Remove(p); err != nil && !errors.Is(err, fsnotify.ErrNonExistentWatch) {
			log.Printf("watch: removing moved directory %s: %v", p, err)
		}
	}
}

// Run consumes fsnotify events until ctx is cancelled, feeding each
// changed path into deb so a burst coalesces into one debounced flush
// (Pattern 3). Run returns (and stops deb's pending timer) once ctx is
// done or the watcher's channels are closed.
func (w *Watcher) Run(ctx context.Context, deb *Debouncer) {
	watchLoop(ctx, w, deb)
}

// watchLoop selects on both Events AND Errors in a single loop (Pitfall
// 6): fsnotify's Errors channel must be drained or an internal error (a
// removed watch target, an overflowed event queue, ...) can block
// fsnotify's own goroutine indefinitely. Errors are logged, never treated
// as fatal — a stuck-not-crashed watcher is exactly the failure mode
// Pitfall 6 warns about.
func watchLoop(ctx context.Context, w *Watcher, deb *Debouncer) {
	for {
		select {
		case <-ctx.Done():
			deb.Stop()
			return
		case ev, ok := <-w.fsw.Events:
			if !ok {
				deb.Stop()
				return
			}
			watched := w.dirs[ev.Name]
			if ev.Has(fsnotify.Rename) || ev.Has(fsnotify.Remove) {
				// Removed here, before the Create of a directory under
				// the same name is handled: see removeMoved.
				removeMoved(w, ev.Name)
			}
			if filepath.Base(ev.Name) == ".gitignore" {
				w.filter.ForgetIgnoreRules(filepath.Dir(ev.Name))
			}
			if skipEvent(w, ev.Name, watched) {
				continue
			}
			if !ev.Has(fsnotify.Remove) && !w.dirs[ev.Name] {
				// A directory that is not watched yet: created, moved in,
				// or seen through another event when its create event was
				// not delivered. A file or a gone path costs one stat.
				if err := addCreatedDir(w, ev.Name); err != nil {
					log.Printf("watch: adding new directory %s: %v", ev.Name, err)
				}
			}
			deb.Add(ev.Name)
		case err, ok := <-w.fsw.Errors:
			if !ok {
				deb.Stop()
				return
			}
			// Logged, not fatal (Pitfall 6): the loop keeps servicing
			// Events after an internal fsnotify error.
			log.Printf("watch: fsnotify error: %v", err)
		}
	}
}

// skipEvent reports whether the filter skips the path of an event. A path
// that the loop watched as a directory, or that os.Lstat reports as one, is
// asked with SkipDir, so a directory-only ignore pattern such as target/
// matches it. A path that is gone and was never watched, such as an ignored
// target/ that cargo clean removed, is skipped when SkipFile skips it or the
// ignore rules match it as a directory. Of the name rules, only the one for Go files applies to it, so
// the removal of an indexed file such as .eslintrc.js still flushes.
func skipEvent(w *Watcher, path string, watched bool) bool {
	if path == w.root {
		return w.filter.SkipFile(path)
	}
	if watched {
		return w.filter.SkipDir(path)
	}
	info, err := os.Lstat(path)
	switch {
	case err == nil && info.IsDir():
		return w.filter.SkipDir(path)
	case err != nil && errors.Is(err, fs.ErrNotExist):
		return w.filter.SkipFile(path) || w.filter.DirVerdict(path) == discover.SkipIgnored
	default:
		return w.filter.SkipFile(path)
	}
}

// Close idempotently releases the underlying fsnotify watcher — the same
// atomic.Bool-swap-guarded idiom internal/graphstore's pebbleStore.Close
// uses, since closing an *fsnotify.Watcher a second time can also
// misbehave.
func (w *Watcher) Close() error {
	if w.closed.Swap(true) {
		return nil
	}
	return w.fsw.Close()
}
