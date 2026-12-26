# Spec Delta

## MODIFIED Requirements

### Requirement: A watcher-start sync that cannot get the store leaves the graph marked stale

If another process holds the store through every retry of the sync that follows the watcher start, the server SHALL keep the graph marked stale until a later sync succeeds. That sync can come from the next edit, from `codegraph sync` or from another session.

#### Scenario: Another process holds the store while the watcher starts

- **GIVEN** another process held the store through every retry of the sync that follows the watcher start, and then released it
- **WHEN** a client calls `codegraph_status` before any further edit
- **THEN** the result reports the graph as stale

#### Scenario: A manual sync after the store is free

- **GIVEN** another process held the store through every retry of the sync that follows the watcher start, and then released it
- **WHEN** a user runs `codegraph sync`, and a client then calls `codegraph_status` with no further edit
- **THEN** the result reports the graph as up to date
