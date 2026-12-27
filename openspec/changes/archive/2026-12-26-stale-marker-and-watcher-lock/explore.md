---
name: stale-marker-and-watcher-lock
mode: short
status: adopted
recall: done
---
# Exploration: stale-marker-and-watcher-lock

## Problem

Question: How does a successful sync end the stale report of `.codegraph/.sync-pending`, and how does a server that refuses a newer store hand the watcher lock to a newer session?

Why: After an upgrade with an older server still running, `codegraph status` recommends a sync forever (#574), and auto-sync is off for the repository until the older server exits (#575).

If nothing is done: Each upgrade can leave a repository with a graph that no session updates, and with a stale notice that no command clears.

- K1: An edit made while a sync runs must stay visible as stale until a sync covers it.
- K2: The MCP server of the older session keeps running and answers from the store.
- K3: No non-test Go file under `internal/indexer` changes, because such a change raises the indexer revision and each store is rebuilt.
- K4: The marker code follows no symbolic link (#375).

## Assumptions

| id | assumption | if false | status | evidence | memory |
|---|---|---|---|---|---|
| A1 | A daemon that touches the marker again changes its modification time, also when the file exists and is empty. | A sync removes a marker that was touched while it ran, against K1 | tested | A probe with `os.WriteFile(path, nil, 0o644)`, three times with 5 ms between, gave three modification times on APFS. The new tests touch the marker during a sync, and CI runs them on Linux | none: a fact of the code |
| A2 | `codegraph index` leaves the marker, as `codegraph sync` does. | The change adds code that has no effect | tested | `codegraph index --force` of v0.22.0 in a scratch repository left the marker, and `codegraph status` still recommended a sync | none: a fact of the code |
| A3 | The flush callback can stop `Run`, and `Run` then releases the lock after the flush ended. | The lock stays, or a sync still writes when another session takes over | tested | The callback already calls `stopWith` for a changed index, and `Run` waits for the flush before its deferred release (`internal/daemon/daemon.go`) | none: a fact of the code |

## Choices

| id | question | answer | decided | hard | notice | shown |
|---|---|---|---|---|---|---|
| C1 | Are both defects one change? | One pull request for both. | operator | no | no | yes |
| C2 | When does a sync remove the marker? | After it succeeds, and only when the marker is the file that was there before the sync, with the same modification time. The `sync` command, the `index` command, the startup sync of `serve` and the daemon follow this one rule. | agent | no | yes | yes |
| C3 | What does the daemon do when its sync refuses a newer store? | It stops its watcher and releases the lock. It does not start again in that session. | agent | no | yes | yes |
| C4 | What does the older server do when its own version rebuilds the store later? | Nothing until the next session. Its stderr line says that auto-sync stays off until the server restarts. A retry would take the lock from the newer session again and again. | agent | no | yes | yes |
| C5 | What does `codegraph daemon start` do? | It exits with a non-zero status and the text of the refusal. | agent | no | yes | yes |
| C6 | Where does the marker code live? | In `internal/indexdir`. | agent | no | no | yes |

## Triggers

| trigger | answer | reason |
|---|---|---|
| stores | no | The name and the empty content of the marker stay as they are |
| adds | no | The marker code moves into an existing package, and the stop uses the existing path of `Run` |
| hard | no | Each choice is code of one binary, and no stored data depends on it |
| visible | yes | |
| breaks | no | No command, flag or output shape goes away. The daemon stops where it could only log a refusal |

## Walkthrough

An older server runs in a repository. The user upgrades codegraph and runs `codegraph sync`, which rebuilds the store. The user edits a file. The older server writes to its stderr:

```
codegraph serve: watcher stopped, and auto-sync stays off until this server restarts — a newer codegraph wrote this index (index revision 12, this codegraph has 4): upgrade codegraph, or run "codegraph index" to rebuild the index with this version
```

Its tools still answer. A new session starts, gets the watcher lock and syncs the edit. With no new session, the user runs `codegraph sync`, and `codegraph status` prints:

```
Index is up to date.
```

## Attack

| check | looked at | found |
|---|---|---|
| premise | A1, A2, A3, C2 | O1 |
| old-data | C2, the marker that v0.22.0 left behind | none |
| evidence | A1, A2, A3 | none |
| cells | C1 to C6 | none |
| undecided | the walkthrough, C3, C4 | none |
| unasked | C2, the `index` command and the daemon's own rule | none |
| prior-art | None: `adds` is no | none |
| contradiction | K1 to K4, C2, C3 | none |

## Objections

| id | against | claim | answer | evidence | shown |
|---|---|---|---|---|---|
| O1 | C2 | A daemon can touch the marker between the compare and the remove, and the sync then removes the newer marker. | accepted | the gap is two system calls long, and the daemon that touched the marker starts its own sync at once, so the marker is lost only when that sync fails too. `touchPending` runs directly before the sync in `flush` | yes |

## Not yet specified

None.
