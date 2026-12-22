---
verdict: approve
phase: plan
reviewed_at: 2026-12-22T19:29:00+00:00
head: b6600d05cf84e064dd02a42df48355f4d798407b
round: 3
next_id: 19
lenses:
  spec-lint: ok
  plan-approach: ok
  plan-fit: ok
  plan-edges: ok
  verify: not-applicable
  second-opinion: not-applicable
---
# Review

## Questions

None.

## Intent

| item | source | requirements |
|---|---|---|
| Rebuild trigger: `extractor_revision` (the recommended option), not a release note only. | goal | A store records the revision of the indexer that wrote it; A store from an older indexer is rebuilt once |
| An older binary that syncs a store from a newer one: "Refuse to sync". | goal | A sync refuses a store from a newer indexer; Startup sync failures |
| The way out: "Error names both exits". | goal | A sync refuses a store from a newer indexer; Startup sync failures |
| Who raises the number: a generator, a drift step and Renovate: "Yes, that design". | goal | The revision grows with each change of the indexer |
| `codegraph status`: "Show the number in status". | goal | Status shows the revision of the store and of the binary |
| The store records one number, the revision of the indexer that wrote it. Each codegraph binary has its own revision. | what-changes | A store records the revision of the indexer that wrote it; The revision grows with each change of the indexer |
| A sync by a binary with a higher revision than the store rebuilds the store from scratch one time. Later syncs are incremental. A store with no revision counts as lower than every binary, so each index from before this change is rebuilt one time. That rebuild gives those indexes the graph of #475, #476 and #477. | what-changes | A store from an older indexer is rebuilt once |
| **BREAKING**: a sync by a binary with a lower revision than the store changes nothing and fails. Its message names both revisions and two exits: upgrade codegraph, or run `codegraph index` to rebuild the index with this version. `codegraph index` always works. Queries keep working on the store. `codegraph serve --mcp` and the daemon report the refusal and keep serving reads. | what-changes | A sync refuses a store from a newer indexer; Startup sync failures |
| A worktree index does not start from a copy of a store with a higher revision. It indexes the worktree from scratch. | what-changes | A worktree index does not start from the store of another indexer revision |
| **BREAKING**: `codegraph status` shows the two revisions. `index.builtWithExtractionVersion` becomes the revision of the store and `index.currentExtractionVersion` the revision of the binary. Both hold the schema version today, which `version` and `index.builtWithVersion` also show. When the two revisions differ, `index.reindexRecommended` is also true, and the text and the MCP output say what the next sync does. | what-changes | Status shows the revision of the store and of the binary |
| Nobody raises the revision by hand. A generator hashes the Go sources of the indexer, without comments, and the versions of the tree-sitter modules. When the hash differs from the committed one, it raises the committed revision by one. When the committed revision is stale, a drift guard in the job `test (go)` fails. Renovate runs the generator on a Go module update. | what-changes | The revision grows with each change of the indexer |
| The eight boolean flags of the store's metadata, and the two spec requirements that name two of them, stay as they are. | what-changes | A sync refuses a store from a newer indexer |

## Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|

## Repeats

None.

## Accepted

None.

## Rounds

| round | phase | kind | head | digest | specs | verdict | new | repeats | regressions | resolved | decision |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | plan | pass | 31dd18a055d04608e43049707598483514cac3ab | 230c434a1b1df07852095ea8a68fda07276650a4d5498c4d52d4265ffdc75f2d | a1ea7776a5ba | changes-requested | 1 | 0 | 0 | 0 |  |
| 2 | plan | pass | e47a4993903f107e84d89991af204a433e379b70 | 58483684e58ab89aec6bdfd00bc3530c64acd267c894458cd36399ec56d793ce | a1ea7776a5ba | changes-requested | 17 | 0 | 0 | 1 | round 1 started no plan agent: its spec check failed before the plan pass |
| 3 | plan | check | b6600d05cf84e064dd02a42df48355f4d798407b | adacbfeff57ba0fe9b8735aa64d463b93ffee645685d8383cfcf14e2fa5a6a50 | 07b30970e24a | approve | 0 | 0 | 0 | 0 |  |

## Judge

judge: 0 questions, 0.000 USD

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|

### Not run

Plan phase: no verification runs.

## Verification runs

None.

## Dropped

None.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| R-1 | 1 | 2 | blocker | in-change | unmet-requirement | ["artifact",["review","spec-check"],"citation design.md `golang.org/x/mod/modfile` ## Reuse cites a path that does not exist; mark it (new) or (removed)"] | resolved | resolved in round 2 from fixed 3f9208c891a429e9c8908dacaadb417408f03b4e | 1 |  |  | spec_check.py: citation design.md `golang.org/x/mod/modfile` ## Reuse cites a path that does not exist; mark it (new) or (removed) |
| R-2 | 2 | 2 | blocker | in-change | unmet-requirement | ["artifact",["specs/graph-index/spec.md","Scenario: A change of comments or of layout"],"only comments, blank lines or the layout of a Go file of the indexer change, and the generator runs"] | fixed | fe659851dbfde8d1fd9c3f655823f29ee11e90b0 | 2 |  |  | pap-1: The hash of D7 changes when only comments or blank lines change. go/printer takes line breaks from the source positions of the nodes, so a removed comment leaves its line gap, and an added blank line is printed.; ped-1: go/printer keeps the line breaks of the source, so a comment line added between two statements, or a blank line added there, still changes the hash of D7 and raises the revision. |
| R-3 | 2 | 2 | blocker | deviates-design | unmet-requirement | ["artifact",["specs/graph-index/spec.md","Requirement: A sync refuses a store from a newer indexer"],"IF the revision of a store is higher than the revision of the binary, THEN a sync SHALL change nothing in the store and SHALL fail."] | fixed | fe659851dbfde8d1fd9c3f655823f29ee11e90b0 | 2 |  |  | D3 decides from a read of Meta before the writer lock, and the lock wait is up to 5 seconds. If a newer binary rebuilds the store in that wait, the older sync then writes to the newer store and lowers its revision. The full index of step 3 has the same gap. |
| R-4 | 2 | 2 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D6: Status reuses its two version fields"],"get two more cases after the existing schema case"] | fixed | fe659851dbfde8d1fd9c3f655823f29ee11e90b0 | 2 |  |  | pap-3: D6 adds two cases after an existing schema case, but that case tests only ReindexRecommended, which D6 now also sets for different revisions. Built as written, status says that the index predates the schema version, for an older and for a newer store. StatusResult has no field that tells the causes apart by name.; pfi-1: D6 writes the two new revision cases and their sentences twice, in query and in cli/present, although present already imports query and can take the text from it. |
| R-5 | 2 | 2 | should-fix | deviates-design | wrong-behaviour | ["artifact",["design.md","Invariants"],"I1: A sync never writes to a store whose revision is higher than the revision of the binary."] | fixed | fe659851dbfde8d1fd9c3f655823f29ee11e90b0 | 2 |  |  | I1 is checked only before the writer lock. An older sync that passes the check and then waits for the lock, while a newer binary rebuilds the store, goes on to write the lower revision onto the newer store. |
| R-6 | 2 | 2 | should-fix | in-change | unmet-requirement | ["artifact",["tasks.md","1. The generator and the record"],"run `task indexer:revision` to write `internal/schema/extractor_revision_gen.go` with the revision 1"] | fixed | fe659851dbfde8d1fd9c3f655823f29ee11e90b0 | 2 |  | severity? blocker 0.80 | Task 1.4 writes the record before tasks 2.2, 3.1 and 3.2 edit Go files under internal/indexer, and no later task runs the generator or the drift check, so the finished change has a stale record and fails its own guard. |
| R-7 | 2 | 2 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","Risks / Trade-offs"],"A wrong hand merge cannot pass, because the hash in the record then differs from the sources and the drift guard fails."] | fixed | fe659851dbfde8d1fd9c3f655823f29ee11e90b0 | 2 |  |  | A merge can lower the revision and pass the guard. With main at 8 and the branch at 6, a developer who keeps the branch's side of the conflict and runs the task gets 7 with a correct hash. |
| R-8 | 2 | 2 | should-fix | in-change | false-test | ["path","corpora/observations.json",32] | fixed | fe659851dbfde8d1fd9c3f655823f29ee11e90b0 | 2 |  |  | corpora/observations.json records both status fields, and corpora:drift compares it byte for byte on each pull request that touches internal/indexer. Each raise of the revision past 1 then fails that job with the graph intact, and no task handles it. |
| R-9 | 2 | 2 | should-fix | in-change | false-test | ["artifact",["tasks.md","2. The store records the revision"],"after a full index, after a sync with one changed file, after a sync with one deleted file, and after an export and an import"] | fixed | fe659851dbfde8d1fd9c3f655823f29ee11e90b0 | 2 |  |  | TestEveryMetaWriteRecordsTheRevision does not reach every Meta write. The changed-file and the deleted-file sync use the same write site, and the separate write of a sync that only refreshes mtimes has no case. |
| R-10 | 2 | 2 | should-fix | in-change | false-test | ["artifact",["specs/graph-index/spec.md","Scenario: The daemon keeps running"],"the daemon writes the error of the refusal to its log, and stays running"] | fixed | fe659851dbfde8d1fd9c3f655823f29ee11e90b0 | 2 |  |  | Task 3.4 asserts the error that the sync callback gets and a second file change, but not that the daemon writes the refusal to its log, which the THEN step demands. |
| R-11 | 2 | 2 | should-fix | in-change | false-test | ["artifact",["specs/mcp-server/spec.md","Scenario: An edit while the store is from a newer indexer"],"the server stays running, and a tool call answers from the store"] | fixed | fe659851dbfde8d1fd9c3f655823f29ee11e90b0 | 2 |  |  | No task makes a tool call after a refused sync of an edit. Task 3.4 edits a file but has no server, and task 4.1 makes a tool call but edits no file. |
| R-12 | 2 | 2 | should-fix | in-change | false-test | ["path","internal/query/files_status_test.go",456] | fixed | fe659851dbfde8d1fd9c3f655823f29ee11e90b0 | 2 |  |  | An existing subtest compares both status fields with schema.SchemaVersion, which is 1. It passes at revision 1 only because the two numbers are equal, and fails at the next raise. No task changes it. |
| R-13 | 2 | 2 | should-fix | deviates-design | drift | ["artifact",["design.md","D8: Two tasks, one CI step, one Renovate rule"],"A later rule replaces the tasks of an earlier one, so the new rule must keep the notices task."] | fixed | b5117b9c204e63870b7c7cf0178d29be7f09da52 | 2 |  |  | The new Renovate rule repeats the Go module rule's command and notices filter. The existing command can also run indexer:revision, which writes nothing for other modules. |
| R-14 | 2 | 2 | suggestion | in-change |  | ["artifact",["design.md","D7: The generator hashes printed sources and tree-sitter module versions"],"The revision only needs to grow"] | fixed | fe659851dbfde8d1fd9c3f655823f29ee11e90b0 | 2 |  |  | A git revert of an indexer change also reverts the record, so the revision goes down and the check passes. If the reverted change was in a release, the next release refuses the stores of that release and advises an upgrade that does not exist. |
| R-15 | 2 | 2 | suggestion | in-change |  | ["artifact",["design.md","D6: Status reuses its two version fields"],"a newer codegraph wrote this index, and sync is off."] | fixed | fe659851dbfde8d1fd9c3f655823f29ee11e90b0 | 2 |  | scope? deviates-design 0.75; severity? should-fix 0.67 | When a file changed since the last sync and the store is newer, the status text first tells the user to run codegraph sync and then says that sync is off. |
| R-16 | 2 | 2 | suggestion | in-change |  | ["path","internal/query/render_status.go",202] | fixed | fe659851dbfde8d1fd9c3f655823f29ee11e90b0 | 2 |  | severity? should-fix 0.64 | A newer store that is also stale prints two opposite lines: 'Run codegraph sync to update' and 'sync is off'. A refused daemon sync always leaves the store marked stale, so this is the usual state. |
| R-17 | 2 | 2 | suggestion | in-change |  | ["artifact",["design.md","D4: One message, shown by each caller in its own way"],"upgrade codegraph, or run \\"codegraph index\\" to rebuild the index with this version"] | fixed | fe659851dbfde8d1fd9c3f655823f29ee11e90b0 | 2 |  |  | The refusal error of D4 and the newer-store status line of D6 spell the same cause and the same two exits separately, in two packages. |
| R-18 | 2 | 2 | suggestion | in-change |  | ["path","internal/schema/meta.go",26] | fixed | fe659851dbfde8d1fd9c3f655823f29ee11e90b0 | 2 |  |  | D5 and D6 each compare the store revision with the binary's inline, while the same two callers share the helper IsCurrentSchemaVersion for the schema version. |

## Reviewed files

| path | content | patch |
|---|---|---|
| openspec/changes/extractor-revision-rebuild/.openspec.yaml | 6c1b7e5b8723fc5d9b29cae197390e2363776c5f |  |
| openspec/changes/extractor-revision-rebuild/clarify.md | f8a7a8d637b7fe392a4cbf16405dc20c763f142a |  |
| openspec/changes/extractor-revision-rebuild/design.md | c16d7688afbbacf701cd880eea44d421f32ae101 |  |
| openspec/changes/extractor-revision-rebuild/explore.md | 8a1b82023b26978c71655483e2d6454d22d06729 |  |
| openspec/changes/extractor-revision-rebuild/proposal.md | d8d8817f661576b968198f59586987e1286b0c5c |  |
| openspec/changes/extractor-revision-rebuild/specs/graph-index/spec.md | 368bca14e7742a06699f42c31a2fdf8d557ccee7 |  |
| openspec/changes/extractor-revision-rebuild/specs/mcp-server/spec.md | d4758b38f339eb8e80eb52d86f97591d8a8d9f56 |  |
| openspec/changes/extractor-revision-rebuild/tasks.md | sha256:556d8cb34373c0ffe5c0adecf490b9eff66ce88772bffd55b277fc632abd54b2 |  |
