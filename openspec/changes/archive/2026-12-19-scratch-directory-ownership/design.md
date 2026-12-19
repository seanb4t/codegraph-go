# Design

## Context

`scratchdir.Sweep(parent, prefix)` removed each directory of `parent` whose name starts with `prefix` and that held no lock, or whose lock it could take. A full index calls it for the parent of the store, which is `.codegraph` by default. With `.codegraph/store` linked to a directory of the repository, the parent is a directory with the files of a person.

Two weaker proofs of ownership were tried and dropped. A name that starts with the prefix is not a proof. A lock file, even one with a marker in it, is not a proof either: a person or a cloned repository can make that file. Only the place can show that codegraph is the only writer.

## Decisions

### D1: The kind of the parent decides

`scratchdir.Sweep` takes `PrivateParent` or `SharedParent`. The zero value is `SharedParent`, so a caller that forgets to choose cannot delete. In `scratchdir`, the code branches on `PrivateParent` alone, so a value that is not `PrivateParent` can only be shared. Each test that expects a removal passes `PrivateParent`, and each test of a shared parent expects that nothing is removed.

`indexer.scratchParent` returns `PrivateParent` only when `Lstat(<repo>/.codegraph)` is a real directory and the parent of the store is that same directory (`os.SameFile`). A `.codegraph` that is a link, a store that a link moved, and a store outside the repository are all `SharedParent`. The worktree root of `wtindex` is `SharedParent`.

### D2: A shared parent is read-only

In a `SharedParent`, `Sweep` removes and creates nothing. It returns one joined error that names each directory that has the exact name shape and that no process holds. A held lock gives no error. The text does not claim who made the directory. `Stats.SweepErr` carries the error, and the commands print it as a warning. #395 will offer the interactive clean-up.

A pending directory younger than `PendingMaxAge` counts as held, and `Sweep` does not probe its lock files. `New` creates `.lock.tmp` before it locks it, and a probe in that window can take the lock that `New` needs. An older pending directory is probed through `.lock.tmp` first, then `.lock`, because `New` renames one to the other while it holds the lock. In both kinds of parent, a probe opens the lock file for reading and writing. On Linux NFS, flock takes an exclusive lock only through a writable handle. If that open is not permitted, the probe opens the file for reading only. If `Sweep` cannot check a directory, the directory stays. Its error says so and gives no advice to remove it, because a live process can hold it.

### D3: The exact name shape

A scratch name is the prefix followed by the decimal digits of a 32-bit number, as `os.MkdirTemp` writes them, or the same with the pending prefix. The index filter skips an entry by this shape and reads no file. A directory whose name only starts like a scratch name is source. A directory with the exact name is skipped even when it is a person's, which is a known cost.

### D4: Removal through a handle

`Dir.Remove` and the sweep of a `PrivateParent` open the directory as an `os.Root`, and check its identity and the identity of its lock file. They delete the contents through the root and the directory itself with `rmdir`, which refuses a file or a link. New records the identity before it renames the directory and checks it after.

### D5: One warning path

`indexer.Stats.WarningLines` returns the text of the warnings of a full index, the prior-generation error, the sweep error and the late error, each with its own wording. When the run failed, it returns only the sweep lines. `warnFullIndex` prints them with the display sanitizer, and the daemon logs them quoted. Every command that can run a full index calls `warnFullIndex` once, before it handles the error of the run. The worktree index of `serve` keeps its warnings in one `indexer.Stats`, the field `Warnings` of `wtindex.Build`. `indexer.Stats.JoinWarnings` joins each warning field into it, and `serve` passes it to `warnFullIndex` unchanged.

Each printer gives one line to each leaf of a joined error. `indexer.Leaves` splits only an `errors.Join`, which it recognizes by its text: the texts of the children, one on each line. An error that wraps several errors with `fmt.Errorf` stays one line. The split never cuts a text at a newline, because the display sanitizer escapes a newline, and a text must not be able to make a line of its own.

### D6: A store that is the repository directory is refused

`indexdir.Resolve` returns `*RootStoreError` when the store resolves to the repository directory. Both refusals match `ErrIndexRefused`, and only `*OutsideRootError` matches `ErrOutsideRoot`, so a caller that refuses an index for any reason does not depend on the order of its checks. The layout was refused before with `graphstore.ErrNotStore`, but only after the lock of the store had made a file in the parent of the repository. The refusal comes first now. It is part of this change because the lock files and the scratch directories sit beside the store, and a store at the root puts them outside the repository. `realpath.Within` is unchanged, because other callers need it to accept the root.

## Risks

- A leftover of a killed run beside a linked store stays until a person removes it. The warning names it on every full index.
- A directory with the exact name of a scratch directory is skipped by the walk, so its files are not indexed.
