## MODIFIED Requirements

### Requirement: A full index leaves no scratch data
After a full index ends, with success or with an error, no scratch directory or spill file of that run SHALL remain. A run creates its scratch directory under a pending name, and locks it before it renames it. A full index SHALL NOT remove a scratch directory whose lock another process holds. When the store is in a real `.codegraph` directory, and not behind a link, the next full index SHALL remove the scratch directories that a killed run left there.

#### Scenario: After a commit error
- **WHEN** a full index of a tree of 500 Go source files runs with a batch cap of 64 KiB
- **AND** its third batch commit returns an error
- **THEN** the `.codegraph` directory holds no scratch directory of that run

#### Scenario: After a success
- **WHEN** a full index succeeds
- **THEN** the `.codegraph` directory holds no scratch directory, and the store directory holds no spill file

#### Scenario: After a killed run
- **WHEN** a full index of a tree of 500 Go source files runs with a batch cap of 64 KiB
- **AND** its process gets `SIGKILL` after its second batch commit, and the next full index runs to its end
- **THEN** the scratch directory of the killed run does not exist, and the store holds the records of a fresh index

#### Scenario: A run killed while it created its scratch directory
- **WHEN** the `.codegraph` directory holds a pending scratch directory whose lock file no process holds, and a full index runs to its end
- **THEN** that pending directory does not exist

#### Scenario: A scratch directory that another process holds
- **WHEN** another process holds the lock file of a scratch directory in the `.codegraph` directory, and a full index runs to its end
- **THEN** that scratch directory and its lock file still exist

## ADDED Requirements

### Requirement: A full index removes nothing in another directory
In any other directory, such as the directory beside a store that a link moved, or the target of a `.codegraph` that is a link, a full index SHALL NOT remove any directory except the scratch directory of this run and the store that it replaces, because the directory may hold files of a person. It SHALL report each directory that has the name of a scratch directory and that no process holds, in a warning that names the path and says to remove it by hand. The run SHALL go on.

#### Scenario: A scratch directory beside a linked store
- **WHEN** `<repo>/.codegraph` is a directory, `<repo>/.codegraph/store` is a link to `<repo>/store-real`, and `<repo>/store-real.scratch-123/` holds a file
- **AND** a full index runs to its end
- **THEN** `<repo>/store-real.scratch-123/` and its file still exist, and the run reports a warning that names that path

#### Scenario: A .codegraph that is a link
- **WHEN** `<repo>/.codegraph` is a link to `<repo>/cg-real`, and `<repo>/cg-real/store.scratch-123/` holds a file
- **AND** a full index runs to its end
- **THEN** `<repo>/cg-real/store.scratch-123/` and its file still exist, and the run reports a warning that names that path

### Requirement: A worktree index leaves old seed directories
The preparation of the index of a worktree SHALL NOT remove the old `.codegraph.seed-<digits>` directories under the worktree root. It SHALL name each one in a warning, one line for each directory.

#### Scenario: An old seed directory in a worktree
- **WHEN** a linked worktree has no index, and its root holds `.codegraph.seed-123/` with a file
- **AND** the preparation of its index runs
- **THEN** `.codegraph.seed-123/` and its file still exist, and a warning line names that path

### Requirement: A scratch name has an exact shape
A name is the name of a scratch directory only when it is the prefix of the store and the decimal digits of a 32-bit number, or the same with the pending prefix. A discovery of the files of the repository SHALL skip a directory with such a name, and SHALL index a directory whose name only starts like one.

#### Scenario: A directory whose name only starts like a scratch directory
- **WHEN** `<repo>/.codegraph/store` is a link to `<repo>/store-real`, and `<repo>/store-real.scratch-notes/` holds a Go file
- **AND** a full index runs to its end
- **THEN** the directory and its file still exist, and the store holds the symbols of the Go file
