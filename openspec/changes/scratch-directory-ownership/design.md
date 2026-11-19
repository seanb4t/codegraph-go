# Design

## Context

`scratchdir.Sweep(parent, prefix)` removed each directory of `parent` whose name starts with `prefix` and that held no lock, or whose lock it could take. A full index calls it for the parent of the store, which is `.codegraph` by default. With `.codegraph/store` linked to a directory of the repository, the parent is a directory with the files of a person.

Two weaker proofs of ownership were tried and dropped. A name that starts with the prefix is not a proof. A lock file, even one with a marker in it, is not a proof either: a person or a cloned repository can make that file. Only the place can show that codegraph is the only writer.

## Decisions

### D1: The kind of the parent decides

`scratchdir.Sweep` takes `PrivateParent` or `SharedParent`. The zero value is `SharedParent`, so a caller that forgets to choose cannot delete. Every test in the package compares with `PrivateParent`.

`indexer.scratchParent` returns `PrivateParent` only when `Lstat(<repo>/.codegraph)` is a real directory and the parent of the store is that same directory (`os.SameFile`). A `.codegraph` that is a link, a store that a link moved, and a store outside the repository are all `SharedParent`. The worktree root of `wtindex` is `SharedParent`.

### D2: A shared parent is read-only

In a `SharedParent`, `Sweep` removes and creates nothing. It returns one joined error that names each directory that has the exact name shape and that no process holds. A held lock gives no error. The text does not claim who made the directory. `Stats.SweepErr` carries the error, and the commands print it as a warning. #395 will offer the interactive clean-up.

### D3: The exact name shape

A scratch name is the prefix followed by the decimal digits of a 32-bit number, as `os.MkdirTemp` writes them, or the same with the pending prefix. The index filter skips an entry by this shape and reads no file. A directory whose name only starts like a scratch name is source. A directory with the exact name is skipped even when it is a person's, which is a known cost.

### D4: Removal through a handle

`Dir.Remove` and the sweep of a `PrivateParent` open the directory as an `os.Root`, and check its identity and the identity of its lock file. They delete the contents through the root and the directory itself with `rmdir`, which refuses a file or a link. New records the identity before it renames the directory and checks it after.

### D5: One warning path

`warnFullIndex` prints the prior-generation error, the sweep error and the late error of a full index, each with its own wording. Every command that can run a full index calls it. The worktree index of `serve` has the same fields in `wtindex.Build`.

## Risks

- A leftover of a killed run beside a linked store stays until a person removes it. The warning names it on every full index.
- A directory with the exact name of a scratch directory is skipped by the walk, so its files are not indexed.
