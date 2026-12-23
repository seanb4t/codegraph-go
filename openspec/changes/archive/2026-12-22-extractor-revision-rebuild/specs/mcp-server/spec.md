# Spec Delta

## MODIFIED Requirements

### Requirement: Startup sync failures

If another codegraph process holds the store at startup, the server SHALL skip the startup sync with a stderr warning and keep serving. If a newer indexer wrote the store, the server SHALL also skip the startup sync with a stderr warning and keep serving. Any other startup sync failure SHALL stop the server before the handshake.

#### Scenario: The store is locked

- **WHEN** another codegraph process holds the store as the server starts
- **THEN** stderr gets a warning that the startup sync was skipped, and the server serves requests

#### Scenario: The store is from a newer indexer

- **WHEN** the store records a higher indexer revision than the server's binary as the server starts
- **THEN** stderr gets a warning that names both revisions, an upgrade of codegraph and `codegraph index`
- **AND** the server serves requests from the store

#### Scenario: An edit while the store is from a newer indexer

- **WHEN** the server runs on a store that records a higher indexer revision than its binary, and a file changes
- **THEN** the server stays running, and a tool call answers from the store

#### Scenario: The store cannot be read

- **WHEN** the store is corrupt or unreadable at startup
- **THEN** the server exits with a non-zero status before the handshake
