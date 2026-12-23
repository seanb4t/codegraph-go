---
verdict: approve
phase: implementation
plan: skipped
reviewed_at: 2026-12-23T23:15:02+00:00
head: 2f5f4ae705eec2560a6c86462b5af7d90af70e8d
round: 3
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
| 3 | implementation | pass | 2f5f4ae705eec2560a6c86462b5af7d90af70e8d | 4d0017cadb6f593f52e9345977caa61a7ee1d2f1c80ced423c7766a6853e366d | 20bd865dfcb2 | approve | 0 | 0 | 0 | 0 |  |

## Judge

judge: 0 questions, 0.000 USD

## Requirements

| requirement | grade | evidence | reason | round |
|---|---|---|---|---|
| The revision grows with each change of the indexer | MET | tools/indexrev/main.go:105 — "next := record{revision: max(committed.revision, base.revision) + 1, hash: in.hash}"; tools/indexrev/main.go:119 — "case committed.hash != hash:"; tools/indexrev/main.go:121 — "case hasBase && committed.revision < base.revision:"; tools/indexrev/main.go:123 — "case hasBase && base.hash != hash && committed.revision <= base.revision:"; tools/indexrev/main_test.go:208 — "if rec.revision != first.revision+1 \|\| rec.hash == first.hash {"; tools/indexrev/main_test.go:327 — "base := baseRecord(t, record{revision: rec.revision + 1, hash: rec.hash})"; tools/indexrev/main_test.go:334 — "base := baseRecord(t, record{revision: rec.revision, hash: otherHash})"; tools/indexrev/main_test.go:341 — "base := baseRecord(t, rec)"; tools/indexrev/main_test.go:348 — "base := baseRecord(t, record{revision: rec.revision - 1, hash: otherHash})" |  | 3 |
| Startup sync before serving (SYNC-03) | MET | internal/cli/serve.go:370 — "if err := serveReconcile(indexRoot, cmd.ErrOrStderr()); err != nil {"; internal/cli/serve.go:82 — "stats, err := runSync(indexRoot, paths.Store, indexer.Options{Quiet: true})"; internal/indexer/sync.go:76 — "return meta.GetExtractorRevision() < schema.ExtractorRevision \|\|"; internal/indexer/sync.go:275 — "if len(mtimeRefresh) == 0 && !coverageDirty {"; internal/cli/revision_test.go:136 — "if older := storetest.ExportNormalized(t, storeDir, true); bytes.Equal(older, fresh) {"; internal/cli/revision_test.go:145 — "if rebuilt := storetest.ExportNormalized(t, storeDir, true); !bytes.Equal(rebuilt, fresh) {"; internal/mcp/reconnect_test.go:57 — "if !strings.Contains(text, "ReconnectSentinel") {"; internal/mcp/reconnect_test.go:66 — "if noopStats.FilesReparsed != 0 {"; internal/cli/serve_test.go:312 — "if err == nil \|\| err.Error() != want.Error() {" |  | 3 |

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|
| A changed source file | tools/indexrev/main_test.go: TestGenerateKeepsOrRaisesByOne/a new hash gives the committed revision plus one | covered | pass | 3 |
| A change of comments or of spacing | tools/indexrev/main_test.go: TestHashInputs/comments and spacing | covered | pass | 3 |
| A comment between two statements | tools/indexrev/main_test.go: TestHashInputs/a comment line and a blank line between two statements | covered | pass | 3 |
| A changed build constraint | tools/indexrev/main_test.go: TestHashInputs/the text of a go:build line | covered | pass | 3 |
| A test file or a fixture | tools/indexrev/main_test.go: TestHashInputs/a test file, TestHashInputs/a file under testdata | covered | pass | 3 |
| A renamed file | tools/indexrev/main_test.go: TestHashInputs/a renamed file | covered | pass | 3 |
| A grammar update | tools/indexrev/main_test.go: TestHashInputs/a tree-sitter module version | covered | pass | 3 |
| An update of another module | tools/indexrev/main_test.go: TestHashInputs/the version of another module | covered | pass | 3 |
| A second run | tools/indexrev/main_test.go: TestGenerateKeepsOrRaisesByOne/an equal hash leaves the file as it is | covered | pass | 3 |
| The check of a stale record | tools/indexrev/main_test.go: TestCheck/a stale record fails, names the task and writes nothing | covered | pass | 3 |
| The check of a current record | tools/indexrev/main_test.go: TestCheck/a current record passes and reports its inputs | covered | pass | 3 |
| A base record with a higher revision | tools/indexrev/main_test.go: TestGenerateKeepsOrRaisesByOne/a base record with a higher revision gives that revision plus one | covered | pass | 3 |
| A merge that kept the older record | tools/indexrev/main_test.go: TestCheck/a record below the base record fails | covered | pass | 3 |
| A revert of an indexer change | tools/indexrev/main_test.go: TestCheck/a record below the base record fails, TestGenerateKeepsOrRaisesByOne/a current hash below the base record gives the base revision plus one | covered | pass | 3 |
| A record that equals the base record | tools/indexrev/main_test.go: TestCheck/the hash of the base record at its revision passes | covered | pass | 3 |
| A changed indexer above the base record | tools/indexrev/main_test.go: TestCheck/another hash above the base record passes | covered | pass | 3 |
| A record with a conflict | tools/indexrev/main_test.go: TestGenerateKeepsOrRaisesByOne/a record with conflict markers is an error that writes nothing | covered | pass | 3 |
| Nothing to hash | tools/indexrev/main_test.go: TestCheck/a tree with no source file fails, TestCheck/a go.mod with no tree-sitter module fails | covered | pass | 3 |
| Offline changes | internal/mcp/reconnect_test.go: TestReconnectReconcile | covered | pass | 3 |
| Nothing changed | internal/mcp/reconnect_test.go: TestReconnectReconcile | covered | pass | 3 |
| A store from an older indexer | internal/cli/revision_test.go: TestServeReconcileRebuildsAnOlderStore | covered | pass | 3 |

### Not run

None.

## Verification runs

- exit 0: `mise exec -- go test -count=1 ./tools/indexrev/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run 'TestSyncRebuildsAnOlderStore|TestSyncRebuildsAStoreThatChangesBeforeTheLock' ./internal/indexer/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run TestServeReconcileRebuildsAnOlderStore ./internal/cli/` (round 3)
- exit 0: `mise exec -- task test lint` (round 3)
- exit 0: `gh pr view chore/522-extractor-revision-spec-text --json body --jq .body | rg -q 'changelog-exempt: '` (round 3)
- exit 0: `mise exec -- go test -count=1 -run 'TestGenerateKeepsOrRaisesByOne/a new hash gives the committed revision plus one' ./tools/indexrev/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run 'TestHashInputs/comments and spacing' ./tools/indexrev/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run 'TestHashInputs/a comment line and a blank line between two statements' ./tools/indexrev/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run 'TestHashInputs/the text of a go:build line' ./tools/indexrev/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run 'TestHashInputs/a test file' ./tools/indexrev/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run 'TestHashInputs/a file under testdata' ./tools/indexrev/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run 'TestHashInputs/a renamed file' ./tools/indexrev/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run 'TestHashInputs/a tree-sitter module version' ./tools/indexrev/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run 'TestHashInputs/the version of another module' ./tools/indexrev/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run 'TestGenerateKeepsOrRaisesByOne/an equal hash leaves the file as it is' ./tools/indexrev/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run 'TestCheck/a stale record fails, names the task and writes nothing' ./tools/indexrev/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run 'TestCheck/a current record passes and reports its inputs' ./tools/indexrev/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run 'TestGenerateKeepsOrRaisesByOne/a base record with a higher revision gives that revision plus one' ./tools/indexrev/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run 'TestCheck/a record below the base record fails' ./tools/indexrev/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run 'TestGenerateKeepsOrRaisesByOne/a current hash below the base record gives the base revision plus one' ./tools/indexrev/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run 'TestCheck/the hash of the base record at its revision passes' ./tools/indexrev/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run 'TestCheck/another hash above the base record passes' ./tools/indexrev/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run 'TestGenerateKeepsOrRaisesByOne/a record with conflict markers is an error that writes nothing' ./tools/indexrev/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run 'TestCheck/a tree with no source file fails' ./tools/indexrev/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run 'TestCheck/a go.mod with no tree-sitter module fails' ./tools/indexrev/` (round 3)
- exit 0: `mise exec -- go test -count=1 -run 'TestReconnectReconcile' ./internal/mcp/` (round 3)

## Dropped

None.

## Lens notes

- verify: unlisted-edge: a change of a //go: directive other than //go:build, such as //go:generate, raises the revision, because hashTokens keeps each comment that starts with //go:. No non-test source of internal/indexer holds such a line at head.
- verify: The task indexer:revision:drift passes no base record when the base ref is not an ancestor of HEAD, so a local run on a branch behind main compares no revisions. The archived design D8 of extractor-revision-rebuild decides this, and the CI step compares with HEAD^1.
- verify: tasks.md holds no read check, so there is no document to judge.
- verify: TestReconnectReconcile calls indexer.Sync itself and not serveReconcile. The link from the server to that function is pinned by other tests: TestServeStopsOnAStoreItCannotRead for the call in the serve command, and TestServeReconcileRebuildsAnOlderStore for the call of the sync in serveReconcile.
- verify: TestServeReconcileRebuildsAnOlderStore has no separate assertion for the recorded revision. The normalized export keeps the revision in the Meta frame, so the comparison with the fresh index covers it.
- verify: This batch did not grade the graph-index requirement. Batch 1 grades it.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|

## Reviewed files

| path | content | patch |
|---|---|---|
| internal/cli/revision_test.go | 76b9b0e462156fb03827ddf8daa36ec142158b73 | sha256:b47a1224642251e70c349b7d1ab46c840ba986951151e9c89cd8cb3affa47cc5 |
| internal/graphstore/storetest/storetest.go | 7c47afa70dda0cf7dd3470ac121cc51c2ffb3f80 | sha256:d1839fba028ecf7d63d49732347f1153aec171243dfec5d7f5139435c362338b |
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
