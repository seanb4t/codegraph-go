# Spec Delta

## ADDED Requirements

### Requirement: A successful sync removes the stale mark

WHEN a sync or a full index succeeds, codegraph SHALL remove the stale mark that the index had before the run began. Codegraph SHALL keep a mark that was set or renewed while the run was in progress. IF the run fails, THEN codegraph SHALL keep the mark. This rule covers `codegraph sync`, `codegraph index`, the startup sync of the server and each sync of the daemon.

#### Scenario: A mark from a daemon that failed

- **GIVEN** `.codegraph/.sync-pending` exists, no daemon runs, and no file changed since the last sync
- **WHEN** a user runs `codegraph sync` and then `codegraph status`
- **THEN** `codegraph status` reports that the index is up to date

#### Scenario: A full index

- **GIVEN** `.codegraph/.sync-pending` exists
- **WHEN** a user runs `codegraph index --force`
- **THEN** `.codegraph/.sync-pending` is gone

#### Scenario: The startup sync of the server

- **GIVEN** `.codegraph/.sync-pending` exists
- **WHEN** the server starts and its startup sync succeeds
- **THEN** `.codegraph/.sync-pending` is gone

#### Scenario: A daemon renews the mark during the sync

- **GIVEN** `.codegraph/.sync-pending` exists
- **WHEN** a daemon touches it while `codegraph sync` runs, and the sync succeeds
- **THEN** `.codegraph/.sync-pending` still exists

#### Scenario: A daemon sets the mark during the sync

- **GIVEN** `.codegraph/.sync-pending` does not exist
- **WHEN** a daemon creates it while `codegraph sync` runs, and the sync succeeds
- **THEN** `.codegraph/.sync-pending` still exists

#### Scenario: The next flush of the same daemon

- **WHEN** the next flush of a daemon touches the mark while a sync of that daemon still runs, and the sync succeeds
- **THEN** `.codegraph/.sync-pending` still exists

#### Scenario: A failed sync

- **GIVEN** `.codegraph/.sync-pending` exists
- **WHEN** `codegraph sync` fails
- **THEN** `.codegraph/.sync-pending` still exists

#### Scenario: The mark is a symbolic link

- **GIVEN** `.codegraph/.sync-pending` is a symbolic link to a file outside the index
- **WHEN** `codegraph sync` succeeds
- **THEN** the link is gone, and the file it pointed to is unchanged

## MODIFIED Requirements

### Requirement: A sync refuses a store from a newer indexer

IF the revision of a store is higher than the revision of the binary, THEN a sync SHALL change nothing in the store and SHALL fail. The error SHALL name both revisions and the two exits: an upgrade of codegraph, and `codegraph index`. A daemon whose sync fails in this way SHALL stop its watcher and release the watcher lock.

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

#### Scenario: A daemon meets a newer store

- **WHEN** the sync of a running daemon meets a store that records a higher revision than the binary
- **THEN** the daemon writes the error of the refusal to its log, stops its watcher and releases the watcher lock
- **AND** the index stays marked stale

#### Scenario: A newer session takes over

- **GIVEN** a session waits for the watcher lock that an older daemon holds
- **WHEN** the older daemon refuses the store, and a file then changes
- **THEN** the waiting session gets the lock, and its sync brings the changed file into the graph

#### Scenario: The server of the older session

- **WHEN** the watcher of an MCP server stopped because its sync refused the store
- **THEN** the server answers a tool call from the store
- **AND** its stderr has one line that names both revisions and says that auto-sync stays off until the server restarts

#### Scenario: A daemon in the foreground

- **WHEN** `codegraph daemon start` runs on a store that records a higher revision than the binary
- **THEN** the command exits with a non-zero status and the error of the refusal
