# Spec Delta

## MODIFIED Requirements

### Requirement: A worktree index with few changes is ready before the first request

When at most a fixed number of the worktree's files differ from the index the server copies, and the sync of the copy needs no full index of more files than that number, the server SHALL finish the worktree index before it reads its first request.

#### Scenario: A worktree on the main checkout's commit

- **WHEN** the server starts in a linked worktree with no index, at the commit its indexed main checkout is on, with no uncommitted changes
- **THEN** the first `codegraph_explore` call reads the worktree index and carries no worktree notice

### Requirement: A worktree index with many changes is built in the background

When more files differ than that number, or the sync of the copy needs a full index of more files than that number, or the other working tree's index cannot be copied, the server SHALL answer `initialize` without waiting for the worktree index. Until it is ready, tool calls SHALL use the other working tree's index, with the worktree notice. After it is ready, tool calls SHALL use it with no restart or reconnect.

#### Scenario: Many changed files

- **WHEN** the server starts in a linked worktree with no index, and more files differ from the main checkout's index than the server's limit
- **THEN** `initialize` answers before the worktree index is ready
- **AND** a `codegraph_explore` call made before it is ready begins with the worktree notice
- **AND** a `codegraph_explore` call made after it is ready reads the worktree index and carries no notice

#### Scenario: A few changes that reach many files

- **WHEN** the server starts in a linked worktree with no index, fewer files differ than the server's limit, and the files that depend on them bring the sync of the copy above the limits for a full index
- **THEN** `initialize` answers before the worktree index is ready
- **AND** the line on stderr for the start of the build says that a sync had to reparse too many files, with the number of those files and the number of files of the worktree
- **AND** the worktree index, when it is ready, holds the same nodes and edges as a fresh index of the worktree

#### Scenario: The main checkout's store is held by another process

- **WHEN** the server starts in a linked worktree with no index, and another codegraph process holds the main checkout's store for longer than the server waits
- **THEN** the server builds the worktree index from the worktree's files alone, in the background

#### Scenario: Stderr reports the background build

- **WHEN** the server builds the worktree index in the background
- **THEN** stderr gets one line when the build starts and one when the index is ready
