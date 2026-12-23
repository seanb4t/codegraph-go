---
verdict: approve
phase: implementation
plan: skipped
reviewed_at: 2026-12-23T23:08:36+00:00
head: 75e5f78d9bd390ff509dba605bf2e2a0fd3d9d48
round: 2
next_id: 1
lenses:
  spec-lint: not-applicable
  plan-approach: not-applicable
  plan-fit: not-applicable
  plan-edges: not-applicable
  verify: ok
  second-opinion: not-applicable
---
# Review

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
| 1 | plan | check | 7840bf99efe466037ec16882bf1c5823279d5958 | 91956548d165c63b410bacf0d6ecde612ec25967618b6879014d1eb6466fd170 | 20bd865dfcb2 | approve | 0 | 0 | 0 | 0 |  |
| 2 | implementation | pass | 75e5f78d9bd390ff509dba605bf2e2a0fd3d9d48 | 4d0017cadb6f593f52e9345977caa61a7ee1d2f1c80ced423c7766a6853e366d | 20bd865dfcb2 | approve | 0 | 0 | 0 | 0 |  |

## Judge

judge: 0 questions, 0.000 USD

## Requirements

| requirement | grade | evidence | reason | round |
|---|---|---|---|---|
| The revision grows with each change of the indexer | MET | internal/schema/extractor_revision_gen.go:8 — "const ExtractorRevision uint32 = 4"; tools/indexrev/main.go:105 — "next := record{revision: max(committed.revision, base.revision) + 1, hash: in.hash}"; tools/indexrev/main.go:119 — "case committed.hash != hash:"; tools/indexrev/main.go:121 — "case hasBase && committed.revision < base.revision:"; tools/indexrev/main.go:123 — "case hasBase && base.hash != hash && committed.revision <= base.revision:"; tools/indexrev/main_test.go:208 — "if rec.revision != first.revision+1 \|\| rec.hash == first.hash {"; tools/indexrev/main_test.go:327 — "base := baseRecord(t, record{revision: rec.revision + 1, hash: rec.hash})"; tools/indexrev/main_test.go:334 — "base := baseRecord(t, record{revision: rec.revision, hash: otherHash})"; tools/indexrev/main_test.go:342 — "if code, out := indexrev(t, root, "-check", "-base", base); code != 0 {"; tools/indexrev/main_test.go:348 — "base := baseRecord(t, record{revision: rec.revision - 1, hash: otherHash})" |  | 2 |
| Startup sync before serving (SYNC-03) | MET | internal/cli/serve.go:370 — "if err := serveReconcile(indexRoot, cmd.ErrOrStderr()); err != nil {"; internal/cli/serve.go:82 — "stats, err := runSync(indexRoot, paths.Store, indexer.Options{Quiet: true})"; internal/indexer/sync.go:76 — "return meta.GetExtractorRevision() < schema.ExtractorRevision \|\|"; internal/indexer/sync.go:275 — "if len(mtimeRefresh) == 0 && !coverageDirty {"; internal/cli/revision_test.go:145 — "if rebuilt := storetest.ExportNormalized(t, storeDir, true); !bytes.Equal(rebuilt, fresh) {"; internal/mcp/reconnect_test.go:57 — "if !strings.Contains(text, "ReconnectSentinel") {"; internal/mcp/reconnect_test.go:66 — "if noopStats.FilesReparsed != 0 {"; internal/cli/serve_test.go:312 — "if err == nil \|\| err.Error() != want.Error() {" |  | 2 |

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|
| A changed source file | tools/indexrev/main_test.go: TestGenerateKeepsOrRaisesByOne/a new hash gives the committed revision plus one | covered | pass | 2 |
| A change of comments or of spacing | tools/indexrev/main_test.go: TestHashInputs/comments and spacing | covered | pass | 2 |
| A comment between two statements | tools/indexrev/main_test.go: TestHashInputs/a comment line and a blank line between two statements | covered | pass | 2 |
| A changed build constraint | tools/indexrev/main_test.go: TestHashInputs/the text of a go:build line | covered | pass | 2 |
| A test file or a fixture | tools/indexrev/main_test.go: TestHashInputs/a test file; TestHashInputs/a file under testdata | covered | pass | 2 |
| A renamed file | tools/indexrev/main_test.go: TestHashInputs/a renamed file | covered | pass | 2 |
| A grammar update | tools/indexrev/main_test.go: TestHashInputs/a tree-sitter module version | covered | pass | 2 |
| An update of another module | tools/indexrev/main_test.go: TestHashInputs/the version of another module | covered | pass | 2 |
| A second run | tools/indexrev/main_test.go: TestGenerateKeepsOrRaisesByOne/an equal hash leaves the file as it is | covered | pass | 2 |
| The check of a stale record | tools/indexrev/main_test.go: TestCheck/a stale record fails, names the task and writes nothing | covered | pass | 2 |
| The check of a current record | tools/indexrev/main_test.go: TestCheck/a current record passes and reports its inputs | covered | pass | 2 |
| A base record with a higher revision | tools/indexrev/main_test.go: TestGenerateKeepsOrRaisesByOne/a base record with a higher revision gives that revision plus one | covered | pass | 2 |
| A merge that kept the older record | tools/indexrev/main_test.go: TestCheck/a record below the base record fails | covered | pass | 2 |
| A revert of an indexer change | tools/indexrev/main_test.go: TestCheck/a record below the base record fails; TestGenerateKeepsOrRaisesByOne/a current hash below the base record gives the base revision plus one | covered | pass | 2 |
| A record that equals the base record | tools/indexrev/main_test.go: TestCheck/the hash of the base record at its revision passes | covered | pass | 2 |
| A changed indexer above the base record | tools/indexrev/main_test.go: TestCheck/another hash above the base record passes | covered | pass | 2 |
| A record with a conflict | tools/indexrev/main_test.go: TestGenerateKeepsOrRaisesByOne/a record with conflict markers is an error that writes nothing | covered | pass | 2 |
| Nothing to hash | tools/indexrev/main_test.go: TestCheck/a tree with no source file fails; TestCheck/a go.mod with no tree-sitter module fails | covered | pass | 2 |
| Offline changes | internal/mcp/reconnect_test.go: TestReconnectReconcile | covered | pass | 2 |
| Nothing changed | internal/mcp/reconnect_test.go: TestReconnectReconcile | covered | pass | 2 |
| A store from an older indexer | internal/cli/revision_test.go: TestServeReconcileRebuildsAnOlderStore | covered | pass | 2 |

### Not run

None.

## Verification runs

- exit 0: `mise exec -- go test -count=1 ./tools/indexrev/` (round 2)
- exit 0: `mise exec -- go test -count=1 -run 'TestSyncRebuildsAnOlderStore|TestSyncRebuildsAStoreThatChangesBeforeTheLock' ./internal/indexer/` (round 2)
- exit 0: `mise exec -- go test -count=1 -run TestServeReconcileRebuildsAnOlderStore ./internal/cli/` (round 2)
- exit 0: `mise exec -- task test lint` (round 2)
- exit 0: `gh pr view chore/522-extractor-revision-spec-text --json body --jq .body | rg -q 'changelog-exempt: '` (round 2)
- exit 0: `mise exec -- go test -count=1 -run 'TestGenerateKeepsOrRaisesByOne/a new hash gives the committed revision plus one' ./tools/indexrev/` (round 2)
- exit 0: `mise exec -- go test -count=1 -run 'TestHashInputs/comments and spacing' ./tools/indexrev/` (round 2)
- exit 0: `mise exec -- go test -count=1 -run 'TestHashInputs/a comment line and a blank line between two statements' ./tools/indexrev/` (round 2)
- exit 0: `mise exec -- go test -count=1 -run 'TestHashInputs/the text of a go:build line' ./tools/indexrev/` (round 2)
- exit 0: `mise exec -- go test -count=1 -run 'TestHashInputs/a test file' ./tools/indexrev/` (round 2)
- exit 0: `mise exec -- go test -count=1 -run 'TestHashInputs/a file under testdata' ./tools/indexrev/` (round 2)
- exit 0: `mise exec -- go test -count=1 -run 'TestHashInputs/a renamed file' ./tools/indexrev/` (round 2)
- exit 0: `mise exec -- go test -count=1 -run 'TestHashInputs/a tree-sitter module version' ./tools/indexrev/` (round 2)
- exit 0: `mise exec -- go test -count=1 -run 'TestHashInputs/the version of another module' ./tools/indexrev/` (round 2)
- exit 0: `mise exec -- go test -count=1 -run 'TestGenerateKeepsOrRaisesByOne/an equal hash leaves the file as it is' ./tools/indexrev/` (round 2)
- exit 0: `mise exec -- go test -count=1 -run 'TestCheck/a stale record fails, names the task and writes nothing' ./tools/indexrev/` (round 2)
- exit 0: `mise exec -- go test -count=1 -run 'TestCheck/a current record passes and reports its inputs' ./tools/indexrev/` (round 2)
- exit 0: `mise exec -- go test -count=1 -run 'TestGenerateKeepsOrRaisesByOne/a base record with a higher revision gives that revision plus one' ./tools/indexrev/` (round 2)
- exit 0: `mise exec -- go test -count=1 -run 'TestCheck/a record below the base record fails' ./tools/indexrev/` (round 2)
- exit 0: `mise exec -- go test -count=1 -run 'TestGenerateKeepsOrRaisesByOne/a current hash below the base record gives the base revision plus one' ./tools/indexrev/` (round 2)
- exit 0: `mise exec -- go test -count=1 -run 'TestCheck/the hash of the base record at its revision passes' ./tools/indexrev/` (round 2)
- exit 0: `mise exec -- go test -count=1 -run 'TestCheck/another hash above the base record passes' ./tools/indexrev/` (round 2)
- exit 0: `mise exec -- go test -count=1 -run 'TestGenerateKeepsOrRaisesByOne/a record with conflict markers is an error that writes nothing' ./tools/indexrev/` (round 2)
- exit 0: `mise exec -- go test -count=1 -run 'TestCheck/a tree with no source file fails' ./tools/indexrev/` (round 2)
- exit 0: `mise exec -- go test -count=1 -run 'TestCheck/a go.mod with no tree-sitter module fails' ./tools/indexrev/` (round 2)
- exit 0: `mise exec -- go test -count=1 -run 'TestReconnectReconcile' ./internal/mcp/` (round 2)

## Dropped

None.

## Lens notes

- verify: The package comment of internal/graphstore/storetest/storetest.go says that the helpers compare stores or prepare the metadata of one. PutNode writes a node, so the comment no longer names each kind of helper.
- verify: TestServeReconcileRebuildsAnOlderStore asserts the revision through the export comparison: ExportNormalized clears only the sync time and the commit count. TestEveryMetaWriteRecordsTheRevision pins that a fresh index records the revision of the binary.
- verify: The package comment of internal/graphstore/storetest/storetest.go says that the helpers compare stores or prepare the metadata of one. The new PutNode prepares a node, so the comment is now slightly narrow.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|

## Reviewed files

| path | content | patch |
|---|---|---|
| internal/cli/revision_test.go | 76b9b0e462156fb03827ddf8daa36ec142158b73 | sha256:b47a1224642251e70c349b7d1ab46c840ba986951151e9c89cd8cb3affa47cc5 |
| internal/graphstore/storetest/storetest.go | 6e2210bf9545124696e2f537359fdae4c84580ca | sha256:e1a827888a2fe780c037f68971a0b0d2b996e022eade6883cbf12af0a9982533 |
| internal/indexer/revision_test.go | 34af2a86ed227cf5e05b293ca9b9e7c45dfca162 | sha256:9f21851b8b39cd710b34adba36a05f9f3e1fd3aced238acf500c4908d1d31b73 |
| openspec/changes/correct-extractor-revision-specs/.openspec.yaml | a8c4650a20b6d5426770d1414070be7d65ab373f |  |
| openspec/changes/correct-extractor-revision-specs/clarify.md | 4d5931d304caae9092b33d599757329aefd70c28 |  |
| openspec/changes/correct-extractor-revision-specs/design.md | 29b22fe2308b0684ddd47b2bb923787e8d3f80bd |  |
| openspec/changes/correct-extractor-revision-specs/explore.md | b28cf90b72ab906c3dd5f4f8c95a21c3556f28a1 |  |
| openspec/changes/correct-extractor-revision-specs/proposal.md | d9f788dbea9c9f184c09f50bb4a6ee111ac33970 |  |
| openspec/changes/correct-extractor-revision-specs/specs/graph-index/spec.md | caeeb11c9121b32bbe56261a0ef47e7b084eb0e1 |  |
| openspec/changes/correct-extractor-revision-specs/specs/mcp-server/spec.md | 61628523e7f0fdb80b2a72651f3fc44fe5d1a6fa |  |
| openspec/changes/correct-extractor-revision-specs/tasks.md | sha256:ad54603d8265c87e0e9f577c8efabdbe82ecf21c6f88410521f4863acaf84fb0 |  |
| openspec/review.json | absent |  |

## Plan review (2026-12-23)

Verdict approve at head 7840bf99efe466037ec16882bf1c5823279d5958.

### Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|

### Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|

### Not run

Plan phase: no verification runs.
