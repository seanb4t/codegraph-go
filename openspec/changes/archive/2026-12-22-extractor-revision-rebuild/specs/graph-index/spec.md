# Spec Delta

## ADDED Requirements

### Requirement: A store records the revision of the indexer that wrote it

WHEN a full index or a sync writes a store, the store SHALL record the revision of the binary that wrote it.

#### Scenario: A full index

- **WHEN** `codegraph index` builds a store
- **THEN** the store records the revision of the binary

#### Scenario: An incremental sync

- **WHEN** a user changes one file of an indexed tree and runs `codegraph sync`
- **THEN** the store still records the revision of the binary

#### Scenario: An exported store

- **WHEN** a store is exported and the export is imported into an empty store
- **THEN** the imported store records the revision of the exported store

### Requirement: A store from an older indexer is rebuilt once

WHEN a sync finds a store whose revision is lower than the revision of the binary, the sync SHALL rebuild the store from scratch. Later syncs SHALL be incremental. A store with no revision SHALL count as lower than every binary.

#### Scenario: A store with no revision

- **WHEN** a store has no revision and holds a method node `Put` that a fresh index of the same tree names `Gen.Put`, and no file changed, and the new version runs `codegraph sync`
- **THEN** the sync's `FilesReparsed` count, which `codegraph sync` prints after `reparsed=`, is the number of indexed files
- **AND** the store holds the same nodes and edges as a fresh index of the tree
- **AND** the store records the revision of the binary

#### Scenario: A store with a lower revision

- **WHEN** a store records a revision that is one lower than the revision of the binary, and no file changed, and that binary runs `codegraph sync`
- **THEN** the `FilesReparsed` count is the number of indexed files, and the store records the revision of the binary

#### Scenario: The syncs after the rebuild

- **WHEN** after that rebuild, a user changes one file and runs `codegraph sync`, then changes it again and runs `codegraph sync` a third time
- **THEN** the `FilesReparsed` count of the second and the third sync is 1

### Requirement: A sync refuses a store from a newer indexer

IF the revision of a store is higher than the revision of the binary, THEN a sync SHALL change nothing in the store and SHALL fail. The error SHALL name both revisions and the two exits: an upgrade of codegraph, and `codegraph index`.

#### Scenario: The refusal

- **WHEN** a store records a revision that is one higher than the revision of the binary, and a user changes one file and runs `codegraph sync`
- **THEN** the command exits with a non-zero status
- **AND** its error names the revision of the store, the revision of the binary, an upgrade of codegraph, and `codegraph index`
- **AND** the store holds the same nodes, edges and metadata as before the command

#### Scenario: A newer store that also lacks a record of an older rebuild

- **WHEN** a store records a higher revision than the binary and has no mark that C prototypes are recorded, and `codegraph sync` runs
- **THEN** the sync refuses the store, and does not rebuild it

#### Scenario: A newer indexer rebuilds the store while a sync waits

- **WHEN** a sync of an older binary passed its first look at the store, and a newer binary rebuilds the store before the sync gets the writer lock
- **THEN** the sync refuses the store, and the store still records the revision of the newer binary

#### Scenario: A full index is an exit

- **WHEN** `codegraph index` runs on a store that records a higher revision than the binary
- **THEN** the index builds the store from scratch, and the store records the revision of the binary
- **AND** a later `codegraph sync` with one file changed reparses only that file

#### Scenario: Queries keep working

- **WHEN** a store records a higher revision than the binary, and a user runs `codegraph callers` for a function that the store holds
- **THEN** the command lists the callers that the store holds

#### Scenario: The daemon keeps running

- **WHEN** the sync of a running daemon meets a store that records a higher revision than the binary
- **THEN** the daemon writes the error of the refusal to its log, and stays running

### Requirement: A worktree index does not start from the store of another indexer revision

IF the store of the main working tree records a revision that differs from the revision of the binary, THEN a worktree index SHALL not start from a copy of that store, and SHALL index the worktree from scratch.

#### Scenario: A main store from a newer indexer

- **WHEN** the store of the main working tree records a higher revision than the binary, and the binary prepares the index of a worktree
- **THEN** the worktree's store holds the same nodes and edges as a fresh index of the worktree, and records the revision of the binary

#### Scenario: A main store from an older indexer

- **WHEN** the store of the main working tree records a lower revision than the binary, and the binary prepares the index of a worktree
- **THEN** the worktree's store holds the same nodes and edges as a fresh index of the worktree, and records the revision of the binary

### Requirement: Status shows the revision of the store and of the binary

`codegraph status` SHALL report the revision of the store as `index.builtWithExtractionVersion` and the revision of the binary as `index.currentExtractionVersion`. WHEN the two differ, `index.reindexRecommended` SHALL be true, and the text output and the `codegraph_status` tool SHALL say what the next sync does.

#### Scenario: Equal revisions

- **WHEN** the binary that wrote a store runs `codegraph status --json`
- **THEN** `index.builtWithExtractionVersion` equals `index.currentExtractionVersion`, and `index.reindexRecommended` is false

#### Scenario: A store from an older indexer

- **WHEN** a store records a lower revision than the binary, and the binary runs `codegraph status`
- **THEN** `index.builtWithExtractionVersion` is lower than `index.currentExtractionVersion`, and `index.reindexRecommended` is true
- **AND** the text output says that the next `codegraph sync` rebuilds the index
- **AND** the text output does not say that the index predates the schema version

#### Scenario: A store with no revision

- **WHEN** a store has no revision, and the binary runs `codegraph status --json`
- **THEN** `index.builtWithExtractionVersion` is 0, and `index.reindexRecommended` is true

#### Scenario: A store from a newer indexer

- **WHEN** a store records a higher revision than the binary, and the binary runs `codegraph status`
- **THEN** `index.builtWithExtractionVersion` is higher than `index.currentExtractionVersion`, and `index.reindexRecommended` is true
- **AND** the text output says that sync is off, and names an upgrade of codegraph and `codegraph index`
- **AND** the text output does not say that the index predates the schema version

#### Scenario: A stale store from a newer indexer

- **WHEN** a store records a higher revision than the binary, and a source file changed after the last sync, and the binary runs `codegraph status`
- **THEN** the text output says that sync is off, and does not advise a run of `codegraph sync`

#### Scenario: The MCP tool

- **WHEN** a store records a lower revision than the server's binary, and a client calls `codegraph_status`
- **THEN** the result says that the next `codegraph sync` rebuilds the index

### Requirement: The revision grows with each change of the indexer

The revision of a binary SHALL come from a committed record that a generator writes. WHEN the Go sources of the indexer or the versions of the tree-sitter modules differ from the ones that the record was written for, the generator SHALL raise the revision, and its check SHALL fail until the record is written again. The check SHALL also fail for a record that is not above the record of the base branch.

#### Scenario: A changed source file

- **WHEN** a statement changes in a Go file of the indexer that is not a test file, and the generator runs
- **THEN** the record holds a revision that is one higher, and the hash of the new sources

#### Scenario: A change of comments or of spacing

- **WHEN** only comments, blank lines, indentation or the spaces between tokens of a Go file of the indexer change, and the generator runs
- **THEN** the record does not change

#### Scenario: A comment between two statements

- **WHEN** a comment line and a blank line are added between two adjacent statements of a Go file of the indexer, and the generator runs
- **THEN** the record does not change

#### Scenario: A changed build constraint

- **WHEN** the `//go:build` line of a Go file of the indexer changes, and the generator runs
- **THEN** the record holds a revision that is one higher

#### Scenario: A test file or a fixture

- **WHEN** only a `_test.go` file or a file under a `testdata` directory of the indexer changes, and the generator runs
- **THEN** the record does not change

#### Scenario: A renamed file

- **WHEN** a Go file of the indexer gets a new name with the same content, and the generator runs
- **THEN** the record holds a revision that is one higher

#### Scenario: A grammar update

- **WHEN** the version of a tree-sitter module in `go.mod` changes, and the generator runs
- **THEN** the record holds a revision that is one higher

#### Scenario: An update of another module

- **WHEN** only the version of a module that is not a tree-sitter module changes in `go.mod`, and the generator runs
- **THEN** the record does not change

#### Scenario: A second run

- **WHEN** the generator runs two times with no change between the runs
- **THEN** the second run does not change the record

#### Scenario: The check of a stale record

- **WHEN** a statement changes in a Go file of the indexer, and the check runs before the generator
- **THEN** the check fails, and its message names the task that writes the record

#### Scenario: The check of a current record

- **WHEN** the check runs on a tree whose record is current
- **THEN** the check passes, and reports the number of source files and of modules that it hashed

#### Scenario: A base record with a higher revision

- **WHEN** the sources differ from the record, the record holds the revision 6, the record of the base branch holds the revision 8, and the generator runs with that base record
- **THEN** the record holds the revision 9

#### Scenario: A merge that kept the older record

- **WHEN** the record holds the revision 7 and a current hash, the record of the base branch holds the revision 8 and another hash, and the check runs with that base record
- **THEN** the check fails

#### Scenario: A revert of an indexer change

- **WHEN** the record holds a current hash and the revision 6, the record of the base branch holds the revision 7, and the check runs with that base record
- **THEN** the check fails
- **AND** a run of the generator with that base record writes the revision 8

#### Scenario: A record with a conflict

- **WHEN** the record holds conflict markers and two revisions, and the generator runs
- **THEN** the generator fails and writes nothing

#### Scenario: Nothing to hash

- **WHEN** the check finds no Go source file of the indexer, or no tree-sitter module in `go.mod`
- **THEN** the check fails
