---
name: correct-extractor-revision-specs
mode: short
status: adopted
recall: done
---
# Exploration: correct-extractor-revision-specs

## Problem

Question: Which words make two requirements of the main specs agree with the extractor revision code?

Why: Issue 522. The review of the extractor revision work found two requirements that contradict the code. The code is right in both cases. A reader who relies on the spec text gets a wrong picture of the check of the revision record, and of the sync that the MCP server runs at startup.

If nothing is done: The `graph-index` spec says that the check fails each pull request that leaves the indexer alone. The `mcp-server` spec says that the startup sync is incremental and reparses no file, and the `graph-index` spec says that the same sync rebuilds an older store. The two specs disagree.

- K1: The archive of `extractor-revision-rebuild` stays unchanged.
- K2: The spec text changes through an OpenSpec change of its own.
- K3: The behavior of the code does not change.
- K4: The text of a requirement stays under 500 characters.
- K5: The tasks name the test that pins each requirement (engram `kcrpfdcv6v`).

## Assumptions

| id | assumption | if false | status | evidence | memory |
|---|---|---|---|---|---|
| A1 | The check passes a record that equals the base record. It fails a record with a revision below the base revision. It also fails a record with another hash than the base record and a revision that is not above the base revision. | The new sentence of the `graph-index` requirement is wrong too. | tested | `stale` in `tools/indexrev/main.go`, and the cases "a record below the base record fails", "another hash than the base record at the same revision fails", "the hash of the base record at its revision passes" and "another hash above the base record passes" in `tools/indexrev/main_test.go` | none: the code and its test hold this fact |
| A2 | The startup sync of the MCP server calls the same function as `codegraph sync`. So it rebuilds a store with a lower revision than the binary, or with no revision. | The new scenario of the `mcp-server` requirement describes behavior that the server does not have. | tested | `serveReconcile` in `internal/cli/serve.go` calls `runSync`, which is `indexer.Sync` (`internal/cli/sync.go`). `needsRebuild` in `internal/indexer/sync.go` is true for a lower revision. `TestSyncRebuildsAnOlderStore` in `internal/indexer/revision_test.go` pins the rebuild. | none: the code and its test hold this fact |
| A3 | A store that records the revision of the binary needs no rebuild, because a new capability flag comes with a change of the indexer sources, and each such change raises the revision. | The condition of the scenario "Nothing changed" is too weak. | tested | `needsRebuild` in `internal/indexer/sync.go` reads the revision and the flags of the store. The scenario "A changed source file" of the requirement "The revision grows with each change of the indexer" raises the revision for each change of a statement. | none: the code and the spec hold this fact |

## Choices

| id | question | answer | decided | hard | notice | shown |
|---|---|---|---|---|---|---|
| C1 | How does the change reach `main`? | One pull request carries the proposal, the review record, the test and the archive, and it closes issue 522. | operator | no | no | yes |
| C2 | Does the new startup scenario get a test at the server level? | Yes. One test in `internal/cli/revision_test.go`, beside the test for a newer store, runs `serveReconcile` on a store with a lower revision. | operator | no | no | yes |
| C3 | What does the `graph-index` requirement say about the base record? | Its last sentence names the two failing cases. One new scenario covers a record that equals the base record, which the check passes. | agent | no | no | yes |
| C4 | What does the `mcp-server` requirement say about the startup sync? | It says "a sync". The scenario "Nothing changed" applies to a store that records the revision of the binary. One new scenario covers a store with a lower revision, which the startup sync rebuilds one time. | agent | no | no | yes |
| C5 | Does the change cover what a rebuild prints, or how long the first request waits? | No. The change corrects the two requirements only. | agent | no | no | yes |

## Triggers

| trigger | answer | reason |
|---|---|---|
| stores | no | The change edits spec text and adds one test. It stores no name, key or format. |
| adds | no | The test follows the pattern of `TestServeReconcileSkipsANewerStore`. No dependency or component is new. |
| hard | no | A later OpenSpec change can edit the same requirements again. |
| visible | no | The code behaves as before, so nothing changes in use. |
| breaks | no | No requirement and no scenario goes away. One wrong sentence gets the two cases that the code implements. |

## Not yet specified

None.
