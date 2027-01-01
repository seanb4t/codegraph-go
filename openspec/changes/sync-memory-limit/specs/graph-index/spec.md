# Spec Delta

## ADDED Requirements

### Requirement: A sync of a large part of a large repository runs a full index

WHEN a sync must reparse more than 1,000 files and more than 25 % of the source files of the repository, the sync SHALL write nothing and SHALL run a full index in its place. The files to reparse are the added files, the changed files and each other file that the sync reparses because of them. A deleted file does not count.

#### Scenario: Many changed files

- **WHEN** a repository has 4,000 source files, 1,001 of them changed, and a sync runs
- **THEN** the sync runs a full index
- **AND** the store holds the same nodes, edges and file records as a fresh index of the tree

#### Scenario: Exactly 1,000 files

- **WHEN** a repository has 1,200 source files, and a sync must reparse 1,000 of them
- **THEN** the sync reparses those files and runs no full index

#### Scenario: Exactly 25 % of the files

- **WHEN** a repository has 4,004 source files, and a sync must reparse 1,001 of them
- **THEN** the sync reparses those files and runs no full index

#### Scenario: The files that depend on one change

- **WHEN** one file changes, and the files that the sync must reparse because of it bring the count above both limits
- **THEN** the sync runs a full index
- **AND** the store holds the same nodes, edges and file records as a fresh index of the tree

#### Scenario: A count that passes the limits late

- **WHEN** the first files of a sync are below the limits, and the files that it adds after it parsed them bring the count above both limits
- **THEN** the sync runs a full index
- **AND** the store holds the same nodes, edges and file records as a fresh index of the tree

#### Scenario: Many deleted files

- **WHEN** more than 1,000 files and more than 25 % of the files are deleted, and the sync must reparse fewer than 1,000 files
- **THEN** the sync removes the records of the deleted files and runs no full index

#### Scenario: The counts of the summary

- **WHEN** a sync ran a full index because of the limits
- **THEN** its summary counts each indexed file as reparsed

#### Scenario: The full index fails

- **WHEN** a sync runs a full index because of the limits, and the full index fails
- **THEN** the sync returns the error of the full index, and the store holds the graph from before the sync

### Requirement: A caller that limits a sync gets no full index from its size

WHERE the caller of a sync sets a limit on the number of changed files, and the repository has more source files than that limit, a sync that must reparse more files than the limits for a full index SHALL return an error in place of the full index. The error SHALL hold the number of files to reparse and the number of source files. The store SHALL stay as it was.

#### Scenario: The dependents pass the limits

- **WHEN** a caller allows 50 changed files, one file changed, and the files that depend on it bring the sync above the limits for a full index
- **THEN** the sync returns the error and runs no full index
- **AND** the store holds the graph from before the sync

#### Scenario: The dependents pass the limits late

- **WHEN** a caller allows 50 changed files, one file changed, and the files that the sync adds after it parsed the first ones bring the count above the limits for a full index
- **THEN** the sync returns the error and runs no full index
- **AND** the store holds the graph from before the sync

#### Scenario: The changed files pass the limit of the caller

- **WHEN** a caller allows 50 changed files, and 2,000 of 4,000 files changed
- **THEN** the sync returns the error for too many changed files, as before this change

#### Scenario: A repository that is not larger than the limit of the caller

- **WHEN** a caller allows 4,000 changed files, the repository has 4,000 source files, and 2,000 of them changed
- **THEN** the sync runs a full index

#### Scenario: A repository with one file more than the limit of the caller

- **WHEN** a caller allows 3,999 changed files, the repository has 4,000 source files, and 2,000 of them changed
- **THEN** the sync returns the error and runs no full index

### Requirement: A sync says that it became a full index

WHEN a sync ran a full index because of the limits on the files to reparse, and the full index succeeded, `codegraph sync` and the startup sync of `codegraph serve` SHALL write the line `sync: <n> of <total> files to reparse, so a full index ran` to stderr one time, and the daemon and the file watcher SHALL write it to their log. `<n>` is the number of files to reparse that the sync knew when it stopped, and `<total>` is the number of source files.

#### Scenario: The sync command

- **WHEN** a user runs `codegraph sync` after 3,000 of 4,761 files changed
- **THEN** stderr holds the line `sync: 3000 of 4761 files to reparse, so a full index ran`
- **AND** stdout holds the two lines of the summary in the form from before this change, with `reparsed=4761`

#### Scenario: The quiet flag

- **WHEN** a user runs `codegraph sync --quiet`, and the sync runs a full index because of the limits
- **THEN** the command does not write the line

#### Scenario: The startup sync of the server

- **WHEN** `codegraph serve --mcp` starts, and its startup sync runs a full index because of the limits
- **THEN** stderr holds the line, and stdout holds only protocol messages

#### Scenario: The daemon and the watcher

- **WHEN** files change while the daemon or the file watcher of the server runs, and its sync runs a full index because of the limits
- **THEN** the log holds the line one time

#### Scenario: Another reason for a full index

- **WHEN** a sync runs a full index because an older indexer wrote the store, or because a build constraint changed
- **THEN** no output holds the line

#### Scenario: A full index that fails

- **WHEN** a sync runs a full index because of the limits, and the full index fails
- **THEN** no output holds the line, and the error is reported as before this change
