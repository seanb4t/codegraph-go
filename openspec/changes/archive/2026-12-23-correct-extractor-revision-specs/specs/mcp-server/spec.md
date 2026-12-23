# Spec Delta

## MODIFIED Requirements

### Requirement: Startup sync before serving (SYNC-03)

When an index exists at startup, the server SHALL bring it up to date with a sync before it reads its first request, so that the first tool call sees changes made while no watcher ran.

#### Scenario: Offline changes

- **WHEN** files changed while no watcher was running
- **THEN** the first `codegraph_explore` after connecting finds the changed symbols

#### Scenario: Nothing changed

- **WHEN** no file changed since the last sync, and the store records the revision of the server's binary
- **THEN** the startup sync reparses no files

#### Scenario: A store from an older indexer

- **WHEN** a store records a lower revision than the server's binary and holds a node that no source file declares, and no file changed since the last sync, and the server starts
- **THEN** after the startup sync, the store holds the same nodes and edges as a fresh index of the tree, and records the revision of the binary
