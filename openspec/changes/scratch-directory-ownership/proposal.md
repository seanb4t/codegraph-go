# Proposal: delete scratch directories only where only codegraph writes

Issue: #385

## Why

A full index sweeps the directory that holds the store for the scratch directories of a run that stopped. It took every directory whose name starts with `<store>.scratch-` for such a leftover. When `.codegraph/store` is a link to a directory inside the repository, that directory is the repository root or a directory of sources. A user directory such as `store-real.scratch-notes/` then matched, and the full index deleted it with all its files. A `.codegraph` that is a link to a directory of the repository has the same effect. The walk of the repository also skipped such a directory by its name, so its files were missing from the index with no reason given.

A name does not show who made a directory, and a lock file or a marker file does not either: any person can make one. Only the place can show it. A real `.codegraph` directory is a directory that only codegraph writes in.

## What Changes

- A full index removes the scratch directories of a killed run only when the directory that holds the store is a real `.codegraph` directory of the repository, not a link. This is the default layout.
- In any other directory, such as the directory beside a store that a link moved, or the target of a `.codegraph` that is a link, a full index removes nothing. It names each directory that has the name of a scratch directory and that no process holds, in a warning, and says to remove it by hand. A later change, #395 (`codegraph doctor`), will offer that clean-up interactively.
- A directory has the name of a scratch directory only when the name is the exact shape that `os.MkdirTemp` gives: the prefix and the digits of a 32-bit number. A name that only starts like one, such as `store-real.scratch-notes`, is source: the walk of the repository indexes it. A directory with the exact name is skipped by the walk, because codegraph cannot tell it from its own.
- A store that resolves to the repository directory itself is refused when the index is resolved (#389), before any command makes a file in the parent of the repository. This is a separate fix in the same change, because both bugs come from the directory beside the store. `index-resolution` gets a requirement for it: the existing requirement refuses only an index that leads outside, and says that a link that resolves inside works like a real directory.
- The removal of a scratch directory works through a handle on the directory that was checked, so a link that replaces the directory is never followed. The directory itself goes with `rmdir`.
- `codegraph index`, `codegraph init`, `codegraph sync`, `codegraph serve --mcp` and the daemon report the warning and the errors of the clean-up. The worktree index of `serve` reports its own.

- A full index no longer removes a scratch directory that a killed run left beside a store that a link moved. It names the directory and leaves it. The preparation of a worktree index does the same for the old `.codegraph.seed-<digits>` directories that it finds under a worktree root.

Out of scope:

- The interactive clean-up of the named directories (#395).
- The check of the marker prefix in `graphstore/livestore.go`, which a cloned repository can satisfy.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `index-build`: the requirement "A full index leaves no scratch data" says where the next full index removes the leftovers of a killed run. New requirements say that a full index removes nothing in another directory, that a worktree index leaves old seed directories, and what shape a scratch name has.
- `index-resolution`: a new requirement refuses a store that is the repository directory.

## Impact

- `internal/scratchdir`: `Sweep` takes the kind of the parent directory. `Dir.Remove` and `Sweep` delete through an `os.Root`.
- `internal/indexer`: `scratchParent` decides the kind of the parent, and `Stats.SweepErr` carries the error.
- `internal/indexdir`: the filter skips a scratch directory by the exact name shape and reads no file.
- `internal/cli`, `internal/daemon`, `internal/wtindex`: the warnings.
- The changelog gets two fragments, one for each issue.
- `internal/indexdir`: `Resolve` returns `*RootStoreError`, and both refusals match `ErrIndexRefused`.
