---
verdict: approve-with-notes
phase: implementation
reviewed_at: 2026-11-20T17:03:37+00:00
head: 966f2f1f68578e3e125304fd4fc62ea13766b198
round: 5
next_id: 27
lenses:
  spec-lint: not-applicable
  approach: ok
  fit: ok
  test-coverage: ok
  test-honesty: ok
  invariants: ok
  verify: ok
---
# Review

## Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|

## Repeats

| id | lens | severity | claim | evidence |
|---|---|---|---|---|
| R-25 | test-coverage | should-fix | covered row 'A scratch directory beside a linked store' has no verification run | review > not-run — "A scratch directory beside a linked store" |
| R-26 | test-coverage | should-fix | covered row 'A store link that leads to the repository directory' has no verification run | review > not-run — "A store link that leads to the repository directory" |

## Out of bound

None.

## Accepted

| id | severity | disposition | reason | ticket |
|---|---|---|---|---|
| R-9 | suggestion | accepted | codegraph doctor (#395) owns exporting the parent-kind decision and a path list from Sweep; this change keeps them internal until #395 needs them. |  |
| R-10 | suggestion | accepted | codegraph doctor (#395) owns exporting the parent-kind decision and a path list from Sweep; this change keeps them internal until #395 needs them. |  |
| R-15 | should-fix | accepted | Round 2 runs again with a fresh scope, and the follow-up verify covers the fixed rows; the partial test-honesty pass is accepted for round 1. |  |
| R-16 | should-fix | accepted | TestCommandsRefuseAStoreThatIsTheRepositoryRoot and TestServeServerPathsRefusesAStoreThatIsTheRepositoryRoot already cover all seven commands; full round 3 writes the matrix row. |  |
| R-22 | suggestion | deferred | Wording, doc-comment and property-test suggestions that change no behavior; they wait for a follow-up so this fix can merge. | https://github.com/seanb4t/codegraph-go/issues/397 |
| R-23 | suggestion | deferred | Wording, doc-comment and property-test suggestions that change no behavior; they wait for a follow-up so this fix can merge. | https://github.com/seanb4t/codegraph-go/issues/397 |
| R-24 | suggestion | deferred | Wording, doc-comment and property-test suggestions that change no behavior; they wait for a follow-up so this fix can merge. | https://github.com/seanb4t/codegraph-go/issues/397 |

## Rounds

| round | phase | kind | head | digest | verdict | new | repeats | regressions | resolved | out-of-bound | decision |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | implementation | full | 23623c9a14903108ce7d61f19ae58998d0e63e5f | 4c6be836394796317c1637bf2c0117693ae9464ad2012fab9b13d58256435ca2 | approve-with-notes | 11 | 0 | 0 | 0 | 0 |  |
| 2 | implementation | follow-up | 87ec4de6138b44fa326427aa7db65edd7cd48a82 | 0dbffe7d007458fa856cdf22525eb06c00bcaea4b0be4c2d6846ae49877c9492 | approve-with-notes | 1 | 0 | 1 | 7 | 0 |  |
| 3 | implementation | full | 5b2380be5de4a827a56ebd6557042b2b4c826a4f | 0dbffe7d007458fa856cdf22525eb06c00bcaea4b0be4c2d6846ae49877c9492 | approve-with-notes | 10 | 0 | 0 | 0 | 0 | R-16 needs a coverage-matrix row for the index-resolution scenario, and R-15 left test-honesty partial in round 1 |
| 4 | implementation | follow-up | 6453694d32030b3e378d3999129d9f7439ccbfa9 | 0eaf1e434840918ccb021466e8529806b42bea513394ace1c6b1b7edb7daa239 | approve-with-notes | 0 | 2 | 1 | 5 | 0 |  |
| 5 | implementation | follow-up | 966f2f1f68578e3e125304fd4fc62ea13766b198 | b6ed0d74455b04db7e052d8a7f80f2ed2e0054b927d0e13fb545293dc8dfb3fc | approve-with-notes | 0 | 2 | 0 | 1 | 0 |  |

## Judge

judge: 0 questions, 0.000 USD

## Coverage matrix

| scenario | covered by | status | verified |
|---|---|---|---|
| After a commit error | internal/indexer/fullindex_fail_test.go: TestIndexLeavesNoScratch/after a commit error | covered | pass |
| After a success | internal/indexer/fullindex_fail_test.go: TestIndexLeavesNoScratch/after a success | covered | pass |
| After a killed run | internal/indexer/fullindex_fail_test.go: TestKilledIndexKeepsStore | covered | pass |
| A run killed while it created its scratch directory | internal/indexer/fullindex_fail_test.go: TestIndexSweepsScratch/a pending directory whose lock no process holds | covered | pass |
| A scratch directory that another process holds | internal/indexer/fullindex_fail_test.go: TestIndexSweepsScratch/a directory whose lock the test holds | covered | pass |
| A scratch directory beside a linked store | internal/cli/scratch_warning_test.go: TestIndexWarnsOfADirectoryItLeavesBesideALinkedStore; internal/indexer/livestore_test.go: TestIndexNamesAndKeepsTheDirectoriesBesideALinkedStore | covered | not-run |
| A .codegraph that is a link | internal/indexer/livestore_test.go: TestIndexKeepsADirectoryBesideAStoreThroughAnIndexLink | partial | pass |
| A directory whose name only starts like a scratch directory | internal/indexer/livestore_test.go: TestIndexNamesAndKeepsTheDirectoriesBesideALinkedStore | covered | pass |
| A store link that leads to the repository directory | internal/cli/index_confine_test.go: TestCommandsRefuseAStoreThatIsTheRepositoryRoot; internal/cli/serve_test.go: TestServeServerPathsRefusesAStoreThatIsTheRepositoryRoot | covered | not-run |

### Not run

- A scratch directory beside a linked store: no verification run names this row
- A store link that leads to the repository directory: no verification run names this row

## Verification runs

- exit 0: `mise exec -- go test -count=1 -v -run 'TestIndexLeavesNoScratch/after a commit error' ./internal/indexer/`
- exit 0: `mise exec -- go test -count=1 -v -run 'TestIndexLeavesNoScratch/after a success' ./internal/indexer/`
- exit 0: `mise exec -- go test -count=1 -v -run '^TestKilledIndexKeepsStore$' ./internal/indexer/`
- exit 0: `mise exec -- go test -count=1 -v -run 'TestIndexSweepsScratch/a pending directory whose lock no process holds' ./internal/indexer/`
- exit 0: `mise exec -- go test -count=1 -v -run 'TestIndexSweepsScratch/a directory whose lock the test holds' ./internal/indexer/`
- exit 0: `mise exec -- go test -count=1 -v -run '^TestIndexWarnsOfADirectoryItLeavesBesideALinkedStore$' ./internal/cli/`
- exit 0: `mise exec -- go test -count=1 -v -run '^TestIndexNamesAndKeepsTheDirectoriesBesideALinkedStore$' ./internal/indexer/`
- exit 0: `mise exec -- go test -count=1 -v -run '^TestIndexKeepsADirectoryBesideAStoreThroughAnIndexLink$' ./internal/indexer/`
- exit 0: `mise exec -- go test -count=1 -v -run '^TestCommandsRefuseAStoreThatIsTheRepositoryRoot$' ./internal/cli/`
- exit 0: `mise exec -- go test -count=1 -v -run '^TestServeServerPathsRefusesAStoreThatIsTheRepositoryRoot$' ./internal/cli/`

## Dropped

None.

## Lens notes

- verify: R-19: probeLock now falls back to O_RDONLY when the O_RDWR open is not permitted (scratchdir.go 353-356), and sweepPrivate returns unchecked(path, err) for a probe error (line 395), whose text gives no advice to remove the directory. A held lock file of mode 0444 is now seen as held, and one of mode 000 stays with a could-not-check error in both kinds of parent; TestSweepProbesALockFileItCannotWrite asserts both rows for PrivateParent and SharedParent.
- verify: New chmods the pending directory to 0755 (scratchdir.go 134), so a live scratch directory of another user opens through openRoot and reaches the read-only probe; the other-user case of R-19 therefore goes through the fixed lines and not through the byHand path of a failed openRoot.
- verify: In a PrivateParent, a directory that openRoot cannot open still gets byHand advice (scratchdir.go 386-388, outside the fix hunks). The doc comment at lines 224-227 limits the could-not-check wording for an unopenable directory to a shared parent on purpose, while D2's sentence 'If Sweep cannot check a directory, the directory stays' reads wider. No live codegraph process makes such a directory, since New sets 0755, so this is recorded as a note.
- verify: A non-permission failure of the O_RDWR open, such as EROFS, is not retried read-only and leaves the directory with a could-not-check error; that is the conservative outcome D2 asks for.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|
| R-1 | 1 | 2 | should-fix | beyond-scope | next-change | ["path","internal/indexdir/indexdir.go",95] | resolved | resolved in round 2 from fixed 87ec4de6138b44fa326427aa7db65edd7cd48a82 |  |  | The code implements the refusal of a store that resolves to the repository root (#389). The proposal lists that refusal as out of scope, says the changelog gets one fragment, and no decision in design.md records it. The change for #389 finds its behavior shipped with no spec delta. |
| R-2 | 1 | 2 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D5: One warning path"],"The worktree index of `serve` has the same fields in `wtindex.Build`."] | resolved | resolved in round 2 from fixed 87ec4de6138b44fa326427aa7db65edd7cd48a82 |  |  | D5 says wtindex.Build has the same fields that warnFullIndex prints, but Build has only SweepErr and AfterReplaceErr. The PriorGenerationErr of the full index that Finish runs is dropped, so serve loses that warning. |
| R-3 | 1 | 2 | should-fix | in-change | next-change | ["artifact",["specs/index-build/spec.md","Requirement: A full index leaves no scratch data"],"it leaves them and names them in a warning, one line for each directory."] | resolved | resolved in round 2 from fixed 87ec4de6138b44fa326427aa7db65edd7cd48a82 |  |  | The requirement asks for one warning line per seed directory, but no decision produces it. D2 returns one joined error and D5 only says warnFullIndex prints it. The split is a rule of the code alone, and #395 will build on these named directories with no recorded rule. |
| R-4 | 1 | 2 | should-fix | in-change | drift | ["path","internal/daemon/daemon.go",544] | resolved | resolved in round 2 from fixed 87ec4de6138b44fa326427aa7db65edd7cd48a82 |  |  | Daemon.flush writes its own copy of the three full-index warnings of cli.warnFullIndex, so D5's one warning path has a second path with copied wording that logs a joined SweepErr as one line instead of one line per directory. |
| R-5 | 1 | 2 | should-fix | in-change | drift | ["path","internal/cli/index.go",78] | resolved | resolved in round 2 from fixed 87ec4de6138b44fa326427aa7db65edd7cd48a82 |  |  | Four commands repeat the same split: on a failed run they call warnSweep alone, on success warnFullIndex, so the rule of what a failed full index reports lives in four places. |
| R-6 | 1 | 4 | should-fix | in-change | wrong-behaviour | ["path","internal/scratchdir/scratchdir.go",258] | resolved | resolved in round 4 from fixed 5b2380be5de4a827a56ebd6557042b2b4c826a4f |  |  | inv-1: In a SharedParent, reportShared names a pending scratch directory that a live New holds through its .lock.tmp, so the warning names a directory that a process holds and tells the user to remove it. Prepare of wtindex sweeps the worktree root with no lock, so a second serve in the same worktree hits this window. A probe confirmed it.; fit-5: reportShared and sweepPrivate each open the root, Lstat the lock file, check it is regular, open it and probe the flock; they differ in the open flag, the identity check and whether the lock is kept. |
| R-7 | 1 | 2 | should-fix | in-change | false-test | ["path","internal/scratchdir/scratchdir.go",109] | resolved | resolved in round 2 from fixed 87ec4de6138b44fa326427aa7db65edd7cd48a82 |  |  | inv-2: The leading-zero guard of hasShape has no test at its boundary: os.MkdirTemp can write the suffix 0, and no test passes <prefix>0. A guard that rejects any leading 0 would refuse a real scratch name and still pass every test.; inv-3: IsName must accept exactly the names that os.MkdirTemp gives for the prefix. That is an invariant over the whole uint32 domain and all strings, and one New per test run is the only check that the two agree. |
| R-8 | 1 | 2 | suggestion | in-change |  | ["artifact",["design.md","D1: The kind of the parent decides"],"Every test in the package compares with `PrivateParent`."] | resolved | resolved in round 2 from fixed 87ec4de6138b44fa326427aa7db65edd7cd48a82 |  | severity? should-fix 0.72 | As worded, D1 says every test in the scratchdir package compares with PrivateParent, but TestSweepInASharedParent and TestSweepNamesNothingThatAProcessHolds sweep a SharedParent. The sentence may mean something narrower, but its text is not so at head. |
| R-9 | 1 | 1 | suggestion | in-change |  | ["path","internal/indexer/fullindex.go",630] | accepted | ticket: none; reason: codegraph doctor (#395) owns exporting the parent-kind decision and a path list from Sweep; this change keeps them internal until #395 needs them. |  |  | The decision of the parent kind and the scratch prefix sit unexported inside indexer.Run, so #395 (codegraph doctor), which must find the same directories, has to copy scratchParent instead of calling it; indexdir already owns the layout names and a sameFile helper. |
| R-10 | 1 | 1 | suggestion | in-change |  | ["path","internal/scratchdir/scratchdir.go",267] | accepted | ticket: none; reason: codegraph doctor (#395) owns exporting the parent-kind decision and a path list from Sweep; this change keeps them internal until #395 needs them. |  | severity? should-fix 0.81 | In a SharedParent, Sweep reports the directories only as free error text, so #395, which must list and remove exactly those paths, has to re-scan or parse messages; Sweep offers no list of paths. |
| R-15 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["review","lens-status"],"test-honesty partial"] | accepted | ticket: none; reason: Round 2 runs again with a fresh scope, and the follow-up verify covers the fixed rows; the partial test-honesty pass is accepted for round 1. |  |  | lens test-honesty reported partial, gaps: 1 |
| R-16 | 2 | 2 | should-fix | in-change | unmet-requirement | ["artifact",["review","absent-row"],"A store link that leads to the repository directory"] | accepted | ticket: none; reason: TestCommandsRefuseAStoreThatIsTheRepositoryRoot and TestServeServerPathsRefusesAStoreThatIsTheRepositoryRoot already cover all seven commands; full round 3 writes the matrix row. |  |  | delta scenario 'A store link that leads to the repository directory' has no matrix row |
| R-17 | 3 | 4 | should-fix | in-change | drift | ["path","internal/indexer/pipeline.go",98] | resolved | resolved in round 4 from fixed 1916c91ec57c8666a642df9997649803cfc0d4e8 |  |  | wtindex.Build carries its own copies of the three warning fields of indexer.Stats. build() copies them across field by field, and warnWorktreeBuild rebuilds an indexer.Stats from them. A warning field added to Stats then prints for index, init, sync and the daemon through WarningLines, but the worktree index of serve drops it until both copy sites change too. |
| R-18 | 3 | 4 | should-fix | in-change | wrong-behaviour | ["path","internal/scratchdir/scratchdir.go",289] | resolved | resolved in round 4 from fixed bf1a9de3f4d31ff07bdf4484be89216bd067797d |  |  | In a SharedParent, sharedHeld drops the error of probeLock and counts the directory as not held. A probe showed that a directory whose lock another handle holds, with a lock file the probe cannot open, is named in the warning that says to remove it by hand. No test passes a probe that fails. |
| R-19 | 3 | 5 | should-fix | in-change | unmet-requirement | ["path","internal/scratchdir/scratchdir.go",362] | resolved | resolved in round 5 from fixed 966f2f1f68578e3e125304fd4fc62ea13766b198 |  |  | In a PrivateParent, sweepPrivate opens the lock file read-write, so a live scratch directory of another user, or one with an unreadable lock file, fails the open, and the error tells the user to remove a held directory by hand. A probe with a held lock file of mode 000 gave that line. No test passes a probe that fails. |
| R-20 | 3 | 4 | should-fix | in-change | unmet-requirement | ["path","internal/indexer/livestore_test.go",192] | resolved | resolved in round 4 from fixed 9c6b6535d214cc0fd36cc665e8127592dbacc9fc |  |  | The .codegraph-link scenario says the run reports a warning naming the path, but the test asserts only Stats.SweepErr, and no CLI test prints that layout. |
| R-21 | 3 | 4 | suggestion | in-change |  | ["artifact",["design.md","D2: A shared parent is read-only"],"It returns one joined error that names each directory that has the exact name shape and that no process holds. A held lock gives no error."] | resolved | resolved in round 4 from fixed 6453694d32030b3e378d3999129d9f7439ccbfa9 |  | severity? should-fix 0.68 | In a SharedParent the code treats a pending directory younger than PendingMaxAge as held and does not name it, even when no process holds it. D2 says Sweep names each directory that no process holds and that only a held lock gives no error; the age rule the R-6 fix added is recorded nowhere in design.md. |
| R-22 | 3 | 3 | suggestion | in-change |  | ["artifact",["design.md","D5: One warning path"],"Each printer gives one line to each leaf of a joined error."] | deferred | ticket: https://github.com/seanb4t/codegraph-go/issues/397; reason: Wording, doc-comment and property-test suggestions that change no behavior; they wait for a follow-up so this fix can merge. |  |  | D5 says each printer gives one line to each leaf of a joined error, but warnWorktreeFailure prints all leaves of the run error on one line joined with '; ', including the removal error of the seed directory that Prepare or Finish joins into it. |
| R-23 | 3 | 3 | suggestion | in-change |  | ["path","internal/cli/sync.go",18] | deferred | ticket: https://github.com/seanb4t/codegraph-go/issues/397; reason: Wording, doc-comment and property-test suggestions that change no behavior; they wait for a follow-up so this fix can merge. |  | severity? should-fix 0.69 | The new seam runSync sits directly under the doc comment of newSyncCmd with no blank line, so that comment becomes part of the doc of runSync and newSyncCmd has none. init.go places its seam runFullIndex apart, before the doc comment of newInitCmd. |
| R-24 | 3 | 3 | suggestion | in-change |  | ["path","internal/indexer/warnings.go",70] | deferred | ticket: https://github.com/seanb4t/codegraph-go/issues/397; reason: Wording, doc-comment and property-test suggestions that change no behavior; they wait for a follow-up so this fix can merge. |  | scope? beyond-scope 0.62 | Leaves must return the leaf texts of any errors.Join tree in order, with texts that hold newlines kept whole, and must return no text that is not a leaf. That holds over an unbounded domain of texts and tree shapes, and TestLeavesSplitsOnlyAJoin checks seven examples. |
| R-25 | 3 | 5 | should-fix | in-change | unmet-requirement | ["artifact",["review","not-run"],"A scratch directory beside a linked store"] | refuted | Both covering tests of each row ran and passed in round 3 (see verification-runs.txt); run_keys does not split a covered_by value that joins two tests with '; ', so no single run matched. |  |  | covered row 'A scratch directory beside a linked store' has no verification run |
| R-26 | 3 | 5 | should-fix | in-change | unmet-requirement | ["artifact",["review","not-run"],"A store link that leads to the repository directory"] | refuted | Both covering tests of each row ran and passed in round 3 (see verification-runs.txt); run_keys does not split a covered_by value that joins two tests with '; ', so no single run matched. |  |  | covered row 'A store link that leads to the repository directory' has no verification run |

## Reviewed files

| path | content |
|---|---|
| .changes/unreleased/Fixes-20261118-210952.585983000.yaml | 077dd1868aeabc0db81f9d20f01d13fd8e2af132 |
| .changes/unreleased/Fixes-20261118-210952.953169000.yaml | c54c3244bad29fe8e40889e36e7726dfba8deda9 |
| internal/cli/index.go | 04e3c36433a7cc697b3f0bd23062537ea33b4e9e |
| internal/cli/index_confine_test.go | aa1c9eba77a3ff32384c4ee2547712aea8a18cc6 |
| internal/cli/index_lock_test.go | 8d3a53167cbf3ea24ecc8faaace9688b018d73e8 |
| internal/cli/index_notstore_test.go | 59db0a1026e93fdf937e88e3614dcede713f84ae |
| internal/cli/init.go | 16738316d5ddeb63ef2d9b0a25302eeadb82d14a |
| internal/cli/scratch_warning_test.go | 09b25efc94145e4888ebe59ab6cfe4f62d1fe112 |
| internal/cli/serve.go | 90b6fe41ea79830c7bbb60bb8cfe1d65aaf8e523 |
| internal/cli/serve_test.go | bcbb76642c075d84749e9328c57cef5ffe4e64b2 |
| internal/cli/sync.go | 4c721a01410845da75c3320e36a9703bf3d91c17 |
| internal/daemon/confine_test.go | 6d60ab1ecc5783615be67b69c9ade0801d7aae89 |
| internal/daemon/daemon.go | 55595a9232c929a93d7a1b3a3172dc2dd14dc358 |
| internal/daemon/flush_warning_test.go | 9e8b49a0fa6192dcf72ddb5e218e9d2ed7612045 |
| internal/flock/flock.go | b13096f62eee683f3fe21b9700871d9613b59963 |
| internal/indexdir/filter.go | b9ac12ed2ebf4aed0dda319ad1be06a4acd46a3a |
| internal/indexdir/filter_test.go | 2f149402a258583a443397de8fde7d637994b945 |
| internal/indexdir/indexdir.go | b7f13c2f42c8b30d868c223a89e6d58332e86c19 |
| internal/indexdir/indexdir_test.go | 034e189b4884f5c80b142ca3227540cc1b7fa269 |
| internal/indexer/discover/dirfilter_test.go | 7c0a166e4d6f4d834ca66c29943ccf8b5be4abbb |
| internal/indexer/discover/discoverexclusion.go | 96297e7b02073ae5fbd19785de371904a4a02023 |
| internal/indexer/fullindex.go | ba9c287af4652f0095ef899c8b8fa1b8ad7a98a0 |
| internal/indexer/fullindex_fail_test.go | 1cac273a100af247d10e81d70f1cbbfaf6cdc6d1 |
| internal/indexer/livestore_test.go | b5a9cbcbf0f710c606d3d3b8b347bef9638abdf1 |
| internal/indexer/pipeline.go | 8a42cfa5b5e6e512b0f8e75994cb0afcb702e9e6 |
| internal/indexer/warnings.go | ebbc91fb75d6c869a4f496f58e63705592a2329e |
| internal/indexer/warnings_test.go | 4553d1fc70972f302e4c37119397aa06575d0d11 |
| internal/mcp/server.go | 54b38eb25a5897f405e5c89d395a41c75f1005f5 |
| internal/mcp/server_test.go | 2e1c07ec570f031be765c5c448c94fa58ee2dfaa |
| internal/mcp/tools.go | 60a87319e5090c018fad9f787aee72c74033a3e8 |
| internal/query/resolve.go | 2266076de487d3db172fa2cf21b0218559260ecf |
| internal/query/status_staleness_test.go | 72a374fea5495c6527b2c4ae3428657599c41df0 |
| internal/scratchdir/scratchdir.go | 783114a2d8b641909819977eadecdcd84b70e3e5 |
| internal/scratchdir/scratchdir_test.go | 053a5446a55f636b5938eb4a6e9c633cec3be12a |
| internal/uiserver/confine_test.go | 050157172f58eeff78f9d4c031da595365a8d235 |
| internal/uiserver/degrade.go | d6f1eda6275b68a4418bed284c8faa1b6da10937 |
| internal/uiserver/handlers.go | cfaad91a7efd40c7c54dafbdac4cbf5549e509e3 |
| internal/uiserver/livepublish.go | 0775d4f86b59f97cabc88ce938da1242ccd5ae7a |
| internal/watch/watcher_darwin.go | bca98065c33baea9662ceda81b6066b1dffb9266 |
| internal/watch/watcher_darwin_test.go | aa2823924e380ef7a1734ce95f8b25916b7cd097 |
| internal/watch/watcher_fsnotify.go | 8a43103f0cd7927ec83e520465bc592bdb5801f7 |
| internal/watch/watcher_fsnotify_test.go | d03a4e6b1b2e7a01b59827674effc27617ce63c2 |
| internal/wtindex/equality_test.go | 253f20debf2c3369e1f6d964bf5c9d5d2cfd46b4 |
| internal/wtindex/prepare_test.go | 75181d4eb9cac12ed1a7892e1a8e9231cc171967 |
| internal/wtindex/seeddir.go | 85fa7b66ccf69f30e18a2cebd3d431539b88c8fc |
| internal/wtindex/seeddir_test.go | 342ef2fb961873978f9cf989e2a77799505c004b |
| internal/wtindex/wtindex.go | 5bf38fd087dd48866b7aa5adc515808e393892ff |
| openspec/changes/scratch-directory-ownership/.openspec.yaml | 56d16f001e73f64dfad7c20b1dc221e8c7dcba66 |
| openspec/changes/scratch-directory-ownership/design.md | 7b1e9d69fdf72e3f4c18e35fa9b17f22b67ebbfa |
| openspec/changes/scratch-directory-ownership/proposal.md | b4b56c637bdbf2b3cf8cf33ac045538c494bfa64 |
| openspec/changes/scratch-directory-ownership/specs/index-build/spec.md | 1affe22b84ea6a98cbfedb7f13bac54efcf779c6 |
| openspec/changes/scratch-directory-ownership/specs/index-resolution/spec.md | 1e46864fc041047d8c85ae811904d1c66f1143c9 |
| openspec/changes/scratch-directory-ownership/tasks.md | sha256:0452e7e0c50d81f56ec14c1b6835fe19b8a34a1ce4d8a6e644794322e0fb906d |
| openspec/review.json | absent |
