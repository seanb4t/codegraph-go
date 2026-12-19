# source-discovery Specification

## Purpose
Defines which files a walk under an index root visits, indexes and records as excluded. It also defines which files the stale check compares with the last sync. Discovery, the file watchers and the stale check follow the same rules.

## Requirements

### Requirement: A walk skips directories by name (INDX-01)

A walk SHALL skip each directory below the index root that has the name `vendor` or a name that starts with a dot. It SHALL skip every file under that directory.

#### Scenario: A vendor directory

- **WHEN** the root holds `vendor/lib/a.go` and `main.go`
- **THEN** the index holds `main.go` and does not hold `vendor/lib/a.go`

#### Scenario: A dot-named directory

- **WHEN** the root holds `.target/debug/build/out.rs` and `src/lib.rs`
- **THEN** the index holds `src/lib.rs` and does not hold `.target/debug/build/out.rs`

### Requirement: A walk skips the paths that git ignore rules exclude

WHERE the index root is inside a git work tree, a walk SHALL skip each path that the git ignore rules of the work tree exclude. The rules are the `.gitignore` files at and below the work tree root, the work tree's `info/exclude` file, and the user's global excludes file. IF those rules exclude the index root itself, THEN the walk SHALL apply only the `.gitignore` files at and below the index root.

#### Scenario: An ignored build directory

- **WHEN** the root `.gitignore` holds `target/` and the root holds `target/debug/build/out.rs` and `src/lib.rs`
- **THEN** the index holds `src/lib.rs` and does not hold `target/debug/build/out.rs`

#### Scenario: A nested .gitignore

- **WHEN** `web/.gitignore` holds `dist` and the root holds `web/dist/app.js` and `web/src/app.js`
- **THEN** the index holds `web/src/app.js` and does not hold `web/dist/app.js`

#### Scenario: A negated pattern

- **WHEN** the root `.gitignore` holds `gen/*.go` and `!gen/keep.go`, and the root holds `gen/a.go` and `gen/keep.go`
- **THEN** the index holds `gen/keep.go` and does not hold `gen/a.go`

#### Scenario: A pattern in info/exclude

- **WHEN** `.git/info/exclude` holds `scratch.py` and the root holds `scratch.py` and `app.py`
- **THEN** the index holds `app.py` and does not hold `scratch.py`

#### Scenario: A pattern in the global excludes file

- **WHEN** the file that `core.excludesFile` names holds `*.local.ts` and the root holds `a.local.ts` and `a.ts`
- **THEN** the index holds `a.ts` and does not hold `a.local.ts`

#### Scenario: An index root that an ignore rule matches

- **WHEN** `<repo>/.gitignore` holds `build/`, the index root is `<repo>/build/tool`, and it holds `main.go` and `.gitignore` with `out/`, and `out/a.go`
- **THEN** the index holds `main.go` and does not hold `out/a.go`

#### Scenario: An index root below the work tree root

- **WHEN** the index root is `<repo>/svc`, `<repo>/.gitignore` holds `build/`, and `<repo>/svc` holds `build/gen.go` and `main.go`
- **THEN** the index holds `main.go` and does not hold `build/gen.go`

### Requirement: A root outside a git work tree applies only the name rules

IF the index root is not inside a git work tree, THEN a walk SHALL apply only the directory name rules. A `.gitignore` file under that root SHALL have no effect.

#### Scenario: A .gitignore without a repository

- **WHEN** the root is not inside a git work tree, its `.gitignore` holds `out/`, and it holds `out/a.go`
- **THEN** the index holds `out/a.go`

### Requirement: An ignored path is recorded as excluded

WHEN a git ignore rule makes a walk skip a path, discovery SHALL record one excluded entry for the path. A skipped directory SHALL get one entry with the reason `dir-gitignored`, and none for the paths under it. A skipped file SHALL get one entry with the reason `gitignored`.

#### Scenario: An ignored directory in the coverage view

- **WHEN** the root `.gitignore` holds `target/` and the root holds 1,000 files under `target/`
- **THEN** discovery records one excluded entry, `target` with the reason `dir-gitignored`, and no entry for a path under `target/`

#### Scenario: An ignored file

- **WHEN** the root `.gitignore` holds `*.log` and `gen/`, and the root holds `a.log`, `src/b.go`, `gen.go` and a regular file named `gen`
- **THEN** discovery records one excluded entry, `a.log` with the reason `gitignored`, records no entry for `gen` or `gen.go`, and indexes `gen.go` and `src/b.go`

### Requirement: The coverage count treats an ignored directory as a pruned directory

The coverage summary SHALL count an entry with the reason `dir-gitignored` as a pruned directory and not as a discovered file. It SHALL count an entry with the reason `gitignored` as a discovered file that was excluded.

#### Scenario: Coverage with an ignored directory and an ignored file

- **WHEN** the root `.gitignore` holds `target/` and `*.log`, `target/` holds 3 files, and the root holds `a.log` and 2 indexed source files
- **THEN** the coverage summary counts `a.log` as one discovered and excluded file, counts `target` as one pruned directory, and counts no file under `target/` as discovered

### Requirement: A sync removes files that became ignored

WHEN a git ignore rule excludes a stored file, the next sync SHALL remove the file from the index. It SHALL remove the nodes and edges of the file, as it does for a deleted file.

#### Scenario: An index built before the ignore rules

- **WHEN** the index holds `target/debug/build/out.rs` and the root `.gitignore` holds `target/`
- **THEN** after `codegraph sync` the index does not hold `target/debug/build/out.rs`, and no edge leads to a node from it

### Requirement: The watchers ignore the paths a walk skips

The file watchers SHALL start no sync for a change event whose path a walk under the same root skips.

#### Scenario: A build writes into an ignored directory

- **WHEN** the daemon watches a root whose `.gitignore` holds `target/`, and a build writes `target/debug/build/out.rs`
- **THEN** the daemon starts no sync and does not mark the index stale

#### Scenario: A build creates and a clean removes the ignored directory

- **WHEN** the daemon watches a root whose `.gitignore` holds `target/` and `target/` does not exist, then a build creates `target/debug/build/out.rs`, and then a clean removes `target/`
- **THEN** the daemon starts no sync for any of these events

#### Scenario: A .gitignore edit while the daemon runs

- **WHEN** the daemon watches a root with no ignore rules, then `web/.gitignore` is written with `gen/`, and then `web/gen/a.go` and `web/src/a.go` change
- **THEN** after the sync for the `.gitignore` edit, the daemon starts a sync for `web/src/a.go` and none for `web/gen/a.go`

### Requirement: The stale check considers only files that a walk indexes (QRY-09, SYNC-02)

WHILE no sync is pending, the stale check SHALL consider only files that the walk visits and that a registered language claims by extension. WHEN one of those files changed after the last sync, the check SHALL report the index stale. The check SHALL NOT visit a path that the walk skips.

#### Scenario: A build after the last sync

- **WHEN** the root `.gitignore` holds `target/` and a build writes files under `target/` after the last sync
- **THEN** `codegraph status` reports no pending changes

#### Scenario: An unsupported file changes

- **WHEN** `notes.txt` changes after the last sync and no registered language claims `.txt`
- **THEN** `codegraph status` reports no pending changes

#### Scenario: A source file changes

- **WHEN** `src/lib.rs` changes after the last sync and it is not ignored
- **THEN** `codegraph status` reports that a sync is recommended

#### Scenario: A query does not visit ignored files

- **WHEN** the root `.gitignore` holds `target/` and the root holds a large tree under `target/`
- **THEN** `codegraph explore` and `codegraph status` read no directory entry under `target/`
