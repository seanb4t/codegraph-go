---
verdict: approve
phase: implementation
reviewed_at: 2026-12-19T18:44:09+00:00
head: 189466e31367e2315fa458d0709e85bc8e4560ee
round: 7
next_id: 27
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

| round | phase | kind | head | digest | specs | verdict | new | repeats | regressions | resolved | decision |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | implementation | full | 23623c9a14903108ce7d61f19ae58998d0e63e5f | 4c6be836394796317c1637bf2c0117693ae9464ad2012fab9b13d58256435ca2 |  | approve-with-notes | 11 | 0 | 0 | 0 |  |
| 2 | implementation | follow-up | 87ec4de6138b44fa326427aa7db65edd7cd48a82 | 0dbffe7d007458fa856cdf22525eb06c00bcaea4b0be4c2d6846ae49877c9492 |  | approve-with-notes | 1 | 0 | 1 | 7 |  |
| 3 | implementation | full | 5b2380be5de4a827a56ebd6557042b2b4c826a4f | 0dbffe7d007458fa856cdf22525eb06c00bcaea4b0be4c2d6846ae49877c9492 |  | approve-with-notes | 10 | 0 | 0 | 0 | R-16 needs a coverage-matrix row for the index-resolution scenario, and R-15 left test-honesty partial in round 1 |
| 4 | implementation | follow-up | 6453694d32030b3e378d3999129d9f7439ccbfa9 | 0eaf1e434840918ccb021466e8529806b42bea513394ace1c6b1b7edb7daa239 |  | approve-with-notes | 0 | 2 | 1 | 5 |  |
| 5 | implementation | follow-up | 966f2f1f68578e3e125304fd4fc62ea13766b198 | b6ed0d74455b04db7e052d8a7f80f2ed2e0054b927d0e13fb545293dc8dfb3fc |  | approve-with-notes | 0 | 2 | 0 | 1 |  |
| 6 | implementation | pass | 18b18ce3aeae3d42be8c8dbfe23fa72b318a85ac | b6ed0d74455b04db7e052d8a7f80f2ed2e0054b927d0e13fb545293dc8dfb3fc | 15bdbec1e5aa | approve | 0 | 0 | 0 | 0 |  |
| 7 | implementation | pass | 189466e31367e2315fa458d0709e85bc8e4560ee | 2e9fdcd226fcd8d5c01d346dba413db847b2d5ea6f8243ac76c9263e8dcc0876 | 2779abfaf9aa | approve | 0 | 0 | 0 | 0 |  |

## Judge

judge: 0 questions, 0.000 USD

## Requirements

| requirement | grade | evidence | reason | round |
|---|---|---|---|---|
| A full index leaves no scratch data | MET | internal/indexer/fullindex.go:157 — "stats.SweepErr = scratchdir.Sweep(parent, scratchPrefix, scratchParent(repoRoot, parent))"; internal/indexer/fullindex.go:168 — "removeErr := scratch.Remove()"; internal/indexer/fullindex.go:631 — "dir, err := os.Lstat(filepath.Join(repoRoot, indexdir.Name))"; internal/scratchdir/scratchdir.go:404 — "case state == lockHeld:"; internal/indexer/fullindex_fail_test.go:260 — "if left := scratchDirs(t, storeDir); len(left) != 0 {"; internal/indexer/fullindex_fail_test.go:161 — "if left := scratchDirs(t, storeDir); len(left) != 0 {"; internal/indexer/fullindex_fail_test.go:338 — "if _, err := os.Lstat(leftover); !errors.Is(err, os.ErrNotExist) {"; internal/indexer/fullindex_fail_test.go:359 — "if _, err := os.Lstat(path); err != nil {"; internal/indexer/livestore_test.go:285 — "if got := scratchParent(root, holder); got != tc.want {" |  | 7 |
| A full index removes nothing in another directory | MET | internal/indexer/fullindex.go:636 — "if err != nil \|\| !os.SameFile(dir, holder) {"; internal/scratchdir/scratchdir.go:249 — "errs = append(errs, reportShared(path, pending))"; internal/scratchdir/scratchdir.go:278 — "return fmt.Errorf("codegraph did not remove %s, which has the name of a scratch directory: remove it by hand if it is no"; internal/cli/index.go:76 — "warnFullIndex(cmd.ErrOrStderr(), storeDir, stats, err)"; internal/cli/scratch_warning_test.go:118 — "for _, want := range []string{"warning: codegraph did not remove " + shaped + ", which has the name of a scratch directo"; internal/indexer/livestore_test.go:192 — "if stats.SweepErr == nil \|\| !strings.Contains(stats.SweepErr.Error(), filepath.Dir(mine)) {"; internal/indexer/livestore_test.go:139 — "if data, err := os.ReadFile(path); err != nil \|\| string(data) != content {" |  | 7 |
| A worktree index leaves old seed directories | MET | internal/wtindex/seeddir.go:67 — "return scratchdir.Sweep(root, seedPrefix, scratchdir.SharedParent)"; internal/wtindex/wtindex.go:103 — "warnings := indexer.Stats{SweepErr: sweep(worktreeRoot)}"; internal/indexer/warnings.go:28 — "for _, e := range Leaves(s.SweepErr) {"; internal/cli/serve.go:134 — "warnWorktreeBuild(stderr, b)"; internal/cli/scratch_warning_test.go:210 — "if !strings.Contains(stderr.String(), "warning: codegraph did not remove "+old+", which has the name of a scratch direct"; internal/cli/scratch_warning_test.go:213 — "if _, err := os.Stat(filepath.Join(old, ".lock")); err != nil {"; internal/wtindex/prepare_test.go:171 — "if !exists(t, filepath.Join(leftover, storeDirName, "x")) {" |  | 7 |
| A scratch name has an exact shape | MET | internal/scratchdir/scratchdir.go:110 — "return err == nil && strconv.FormatUint(n, 10) == digits"; internal/indexdir/filter.go:117 — "scratchdir.IsName(name, store+ScratchSuffix)"; internal/indexer/livestore_test.go:154 — "for name, want := range map[string]int{"Notes": 1, "Pending": 1, "Shaped": 0} {"; internal/indexdir/filter_test.go:37 — "{"store-real.scratch-notes", false},"; internal/indexer/discover/dirfilter_test.go:118 — "want := []string{"main.go", "store-real.scratch-012/c.go", "store-real.scratch-notes/a.go", "store-real.scratch.pending-"; internal/scratchdir/scratchdir_test.go:131 — "if got := IsName(testPrefix+s, testPrefix); got != want {" |  | 7 |
| A store that is the repository directory is refused | MET | internal/indexdir/indexdir.go:95 — "if store == rootReal {"; internal/indexdir/indexdir.go:96 — "return Paths{}, &RootStoreError{Link: link, Root: rootReal}"; internal/indexdir/indexdir.go:61 — "the directory that holds the index, and not to a directory inside it: remove the link or point it inside that directory"; internal/query/resolve.go:149 — "if _, err := indexdir.Resolve(dir); err != nil {"; internal/cli/init.go:35 — "paths, err = indexdir.Resolve(root)"; internal/daemon/daemon.go:219 — "paths, err := indexdir.Resolve(abs)"; internal/cli/index_confine_test.go:235 — "if !errors.Is(err, indexdir.ErrIndexRefused) {"; internal/cli/index_confine_test.go:239 — "if readErr != nil \|\| len(entries) != 1 {"; internal/cli/serve_test.go:116 — "if !errors.Is(err, indexdir.ErrIndexRefused) {"; internal/indexdir/indexdir_test.go:29 — "if !strings.HasSuffix(err.Error(), "remove the link or point it inside that directory") {" |  | 7 |

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|
| After a commit error | internal/indexer/fullindex_fail_test.go: TestIndexLeavesNoScratch/after a commit error | covered | pass | 7 |
| After a success | internal/indexer/fullindex_fail_test.go: TestIndexLeavesNoScratch/after a success | covered | pass | 7 |
| After a killed run | internal/indexer/fullindex_fail_test.go: TestKilledIndexKeepsStore | covered | pass | 7 |
| A run killed while it created its scratch directory | internal/indexer/fullindex_fail_test.go: TestIndexSweepsScratch/a pending directory whose lock no process holds | covered | pass | 7 |
| A scratch directory that another process holds | internal/indexer/fullindex_fail_test.go: TestIndexSweepsScratch/a directory whose lock the test holds | covered | pass | 7 |
| A scratch directory beside a linked store | internal/cli/scratch_warning_test.go: TestIndexWarnsOfADirectoryItLeavesBesideALinkedStore; internal/indexer/livestore_test.go: TestIndexNamesAndKeepsTheDirectoriesBesideALinkedStore | covered | pass | 7 |
| A .codegraph that is a link | internal/indexer/livestore_test.go: TestIndexKeepsADirectoryBesideAStoreThroughAnIndexLink/a link to a directory of the repository; internal/cli/scratch_warning_test.go: TestIndexWarnsOfADirectoryItLeavesThroughAnIndexLink | covered | pass | 7 |
| An old seed directory in a worktree | internal/cli/scratch_warning_test.go: TestServePrepareIndexWarnsOfAnOldSeedDirectory; internal/wtindex/prepare_test.go: TestPrepareCommonCase | covered | pass | 7 |
| A directory whose name only starts like a scratch directory | internal/indexer/livestore_test.go: TestIndexNamesAndKeepsTheDirectoriesBesideALinkedStore | covered | pass | 7 |
| A store link that leads to the repository directory | internal/cli/index_confine_test.go: TestCommandsRefuseAStoreThatIsTheRepositoryRoot (init, status, callers, sync, index --force, daemon start); internal/cli/serve_test.go: TestServeServerPathsRefusesAStoreThatIsTheRepositoryRoot (serve --mcp) | covered | pass | 7 |

### Not run

None.

## Verification runs

- exit 0: `mise exec -- go test -count=1 -v -run 'TestIndexLeavesNoScratch/after a commit error' ./internal/indexer/` (round 7)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestIndexLeavesNoScratch/after a success' ./internal/indexer/` (round 7)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestKilledIndexKeepsStore$' ./internal/indexer/` (round 7)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestIndexSweepsScratch/a pending directory whose lock no process holds' ./internal/indexer/` (round 7)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestIndexSweepsScratch/a directory whose lock the test holds' ./internal/indexer/` (round 7)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestIndexWarnsOfADirectoryItLeavesBesideALinkedStore$' ./internal/cli/` (round 7)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestIndexNamesAndKeepsTheDirectoriesBesideALinkedStore$' ./internal/indexer/` (round 7)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestIndexKeepsADirectoryBesideAStoreThroughAnIndexLink$' ./internal/indexer/` (round 7)
- exit 0: `mise exec -- go test -count=1 -v -run 'TestIndexKeepsADirectoryBesideAStoreThroughAnIndexLink/a link to a directory of the repository' ./internal/indexer/` (round 7)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestCommandsRefuseAStoreThatIsTheRepositoryRoot$' ./internal/cli/` (round 7)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestServeServerPathsRefusesAStoreThatIsTheRepositoryRoot$' ./internal/cli/` (round 7)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestPrepareCommonCase$' ./internal/wtindex/` (round 7)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestServePrepareIndexWarnsOfAnOldSeedDirectory$' ./internal/cli/` (round 7)
- exit 0: `mise exec -- go test -count=1 -v -run '^TestIndexWarnsOfADirectoryItLeavesThroughAnIndexLink$' ./internal/cli/` (round 7)

## Dropped

None.

## Lens notes

- verify: unlisted-edge: in a real .codegraph directory, a pending scratch directory younger than PendingMaxAge with no .lock (only an unheld .lock.tmp, or no lock file), left by a run killed inside scratchdir.New, stays until a full index that runs after the age limit. sweepPrivate probes only LockName and keeps a young pending directory. No scenario covers it and design.md has no Not covered section.
- verify: The 'one line for each directory' part of 'A worktree index leaves old seed directories' holds by composition: Sweep joins one error per directory with errors.Join and indexer.Leaves splits it (TestLeavesSplitsOnlyAJoin, TestWarnFullIndexPrintsEachProblemWithItsOwnWording). No test runs a SharedParent Sweep over two seed directories and counts the printed lines; the scenario names one directory, so the grade holds.
- verify: The scenario 'After a commit error' names the third batch commit; TestIndexLeavesNoScratch fails the second (failAtCommit(t, 2)). The THEN does not depend on which commit fails.
- verify: The wait awaitDaemonLock in TestServeWatchStartWarnsAfterAPendingWorktreeBuild is sound: serveWatchStart prints the ready line and the worktree warnings in the same goroutine before daemon.New, so a daemon.lock that names this process proves both lines were written.
- verify: tasks.md holds no read check ('Verify by a read of'), and design.md has no Invariants or Not covered section.
- verify: The change adds three changelog fragments; proposal.md Impact and task 4.1 name two. The third (Fixes-20261219-125807.461974000.yaml) describes the serve warnings of a worktree sync. No requirement of this batch depends on it.
- verify: The goal of .openspec.yaml says #389 refuses 'a store or an index directory that resolves to the repository root'. The code refuses only the store: a .codegraph that links to '.' is accepted as a SharedParent layout (internal/indexer/livestore_test.go:261), and no file then lands outside the repository. The proposal and the delta spec scope #389 to the store alone, so no finding is raised here; the operator may want to confirm that the index-directory half of the goal is meant to stay accepted.
- verify: TestResolveRefusesAStoreThatIsTheRoot (the one test that asserts the next step 'remove the link or point it inside that directory') has no verification run; the CLI tests that did run assert errors.Is(ErrIndexRefused), and the code at internal/indexdir/indexdir.go:61 gives the next step in the text of *RootStoreError, which the callers wrap with %w.
- verify: serve --mcp is covered at its seam serveServerPaths, which servePrepareIndex calls first and whose error RunE returns at internal/cli/serve.go:359-360; the RunE itself is not driven by a test.
- verify: startedServer in TestGetStatusReportsAStoreThatIsTheRepositoryRoot waits with waitForConnectable after Listen has bound the socket, so a connection queues before Serve accepts; no race found.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| R-1 | 1 | 2 | should-fix | beyond-scope | next-change | ["path","internal/indexdir/indexdir.go",95] | resolved | resolved in round 2 from fixed 87ec4de6138b44fa326427aa7db65edd7cd48a82 |  |  |  | The code implements the refusal of a store that resolves to the repository root (#389). The proposal lists that refusal as out of scope, says the changelog gets one fragment, and no decision in design.md records it. The change for #389 finds its behavior shipped with no spec delta. |
| R-2 | 1 | 2 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D5: One warning path"],"The worktree index of `serve` has the same fields in `wtindex.Build`."] | resolved | resolved in round 2 from fixed 87ec4de6138b44fa326427aa7db65edd7cd48a82 |  |  |  | D5 says wtindex.Build has the same fields that warnFullIndex prints, but Build has only SweepErr and AfterReplaceErr. The PriorGenerationErr of the full index that Finish runs is dropped, so serve loses that warning. |
| R-3 | 1 | 2 | should-fix | in-change | next-change | ["artifact",["specs/index-build/spec.md","Requirement: A full index leaves no scratch data"],"it leaves them and names them in a warning, one line for each directory."] | resolved | resolved in round 2 from fixed 87ec4de6138b44fa326427aa7db65edd7cd48a82 |  |  |  | The requirement asks for one warning line per seed directory, but no decision produces it. D2 returns one joined error and D5 only says warnFullIndex prints it. The split is a rule of the code alone, and #395 will build on these named directories with no recorded rule. |
| R-4 | 1 | 2 | should-fix | in-change | drift | ["path","internal/daemon/daemon.go",544] | resolved | resolved in round 2 from fixed 87ec4de6138b44fa326427aa7db65edd7cd48a82 |  |  |  | Daemon.flush writes its own copy of the three full-index warnings of cli.warnFullIndex, so D5's one warning path has a second path with copied wording that logs a joined SweepErr as one line instead of one line per directory. |
| R-5 | 1 | 2 | should-fix | in-change | drift | ["path","internal/cli/index.go",78] | resolved | resolved in round 2 from fixed 87ec4de6138b44fa326427aa7db65edd7cd48a82 |  |  |  | Four commands repeat the same split: on a failed run they call warnSweep alone, on success warnFullIndex, so the rule of what a failed full index reports lives in four places. |
| R-6 | 1 | 4 | should-fix | in-change | wrong-behaviour | ["path","internal/scratchdir/scratchdir.go",258] | resolved | resolved in round 4 from fixed 5b2380be5de4a827a56ebd6557042b2b4c826a4f |  |  |  | inv-1: In a SharedParent, reportShared names a pending scratch directory that a live New holds through its .lock.tmp, so the warning names a directory that a process holds and tells the user to remove it. Prepare of wtindex sweeps the worktree root with no lock, so a second serve in the same worktree hits this window. A probe confirmed it.; fit-5: reportShared and sweepPrivate each open the root, Lstat the lock file, check it is regular, open it and probe the flock; they differ in the open flag, the identity check and whether the lock is kept. |
| R-7 | 1 | 2 | should-fix | in-change | false-test | ["path","internal/scratchdir/scratchdir.go",109] | resolved | resolved in round 2 from fixed 87ec4de6138b44fa326427aa7db65edd7cd48a82 |  |  |  | inv-2: The leading-zero guard of hasShape has no test at its boundary: os.MkdirTemp can write the suffix 0, and no test passes <prefix>0. A guard that rejects any leading 0 would refuse a real scratch name and still pass every test.; inv-3: IsName must accept exactly the names that os.MkdirTemp gives for the prefix. That is an invariant over the whole uint32 domain and all strings, and one New per test run is the only check that the two agree. |
| R-8 | 1 | 2 | suggestion | in-change |  | ["artifact",["design.md","D1: The kind of the parent decides"],"Every test in the package compares with `PrivateParent`."] | resolved | resolved in round 2 from fixed 87ec4de6138b44fa326427aa7db65edd7cd48a82 |  |  | severity? should-fix 0.72 | As worded, D1 says every test in the scratchdir package compares with PrivateParent, but TestSweepInASharedParent and TestSweepNamesNothingThatAProcessHolds sweep a SharedParent. The sentence may mean something narrower, but its text is not so at head. |
| R-9 | 1 | 1 | suggestion | in-change |  | ["path","internal/indexer/fullindex.go",630] | accepted | ticket: none; reason: codegraph doctor (#395) owns exporting the parent-kind decision and a path list from Sweep; this change keeps them internal until #395 needs them. |  |  |  | The decision of the parent kind and the scratch prefix sit unexported inside indexer.Run, so #395 (codegraph doctor), which must find the same directories, has to copy scratchParent instead of calling it; indexdir already owns the layout names and a sameFile helper. |
| R-10 | 1 | 1 | suggestion | in-change |  | ["path","internal/scratchdir/scratchdir.go",267] | accepted | ticket: none; reason: codegraph doctor (#395) owns exporting the parent-kind decision and a path list from Sweep; this change keeps them internal until #395 needs them. |  |  | severity? should-fix 0.81 | In a SharedParent, Sweep reports the directories only as free error text, so #395, which must list and remove exactly those paths, has to re-scan or parse messages; Sweep offers no list of paths. |
| R-15 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["review","lens-status"],"test-honesty partial"] | accepted | ticket: none; reason: Round 2 runs again with a fresh scope, and the follow-up verify covers the fixed rows; the partial test-honesty pass is accepted for round 1. |  |  |  | lens test-honesty reported partial, gaps: 1 |
| R-16 | 2 | 2 | should-fix | in-change | unmet-requirement | ["artifact",["review","absent-row"],"A store link that leads to the repository directory"] | accepted | ticket: none; reason: TestCommandsRefuseAStoreThatIsTheRepositoryRoot and TestServeServerPathsRefusesAStoreThatIsTheRepositoryRoot already cover all seven commands; full round 3 writes the matrix row. |  |  |  | delta scenario 'A store link that leads to the repository directory' has no matrix row |
| R-17 | 3 | 4 | should-fix | in-change | drift | ["path","internal/indexer/pipeline.go",98] | resolved | resolved in round 4 from fixed 1916c91ec57c8666a642df9997649803cfc0d4e8 |  |  |  | wtindex.Build carries its own copies of the three warning fields of indexer.Stats. build() copies them across field by field, and warnWorktreeBuild rebuilds an indexer.Stats from them. A warning field added to Stats then prints for index, init, sync and the daemon through WarningLines, but the worktree index of serve drops it until both copy sites change too. |
| R-18 | 3 | 4 | should-fix | in-change | wrong-behaviour | ["path","internal/scratchdir/scratchdir.go",289] | resolved | resolved in round 4 from fixed bf1a9de3f4d31ff07bdf4484be89216bd067797d |  |  |  | In a SharedParent, sharedHeld drops the error of probeLock and counts the directory as not held. A probe showed that a directory whose lock another handle holds, with a lock file the probe cannot open, is named in the warning that says to remove it by hand. No test passes a probe that fails. |
| R-19 | 3 | 5 | should-fix | in-change | unmet-requirement | ["path","internal/scratchdir/scratchdir.go",362] | resolved | resolved in round 5 from fixed 966f2f1f68578e3e125304fd4fc62ea13766b198 |  |  |  | In a PrivateParent, sweepPrivate opens the lock file read-write, so a live scratch directory of another user, or one with an unreadable lock file, fails the open, and the error tells the user to remove a held directory by hand. A probe with a held lock file of mode 000 gave that line. No test passes a probe that fails. |
| R-20 | 3 | 4 | should-fix | in-change | unmet-requirement | ["path","internal/indexer/livestore_test.go",192] | resolved | resolved in round 4 from fixed 9c6b6535d214cc0fd36cc665e8127592dbacc9fc |  |  |  | The .codegraph-link scenario says the run reports a warning naming the path, but the test asserts only Stats.SweepErr, and no CLI test prints that layout. |
| R-21 | 3 | 4 | suggestion | in-change |  | ["artifact",["design.md","D2: A shared parent is read-only"],"It returns one joined error that names each directory that has the exact name shape and that no process holds. A held lock gives no error."] | resolved | resolved in round 4 from fixed 6453694d32030b3e378d3999129d9f7439ccbfa9 |  |  | severity? should-fix 0.68 | In a SharedParent the code treats a pending directory younger than PendingMaxAge as held and does not name it, even when no process holds it. D2 says Sweep names each directory that no process holds and that only a held lock gives no error; the age rule the R-6 fix added is recorded nowhere in design.md. |
| R-22 | 3 | 3 | suggestion | in-change |  | ["artifact",["design.md","D5: One warning path"],"Each printer gives one line to each leaf of a joined error."] | deferred | ticket: https://github.com/seanb4t/codegraph-go/issues/397; reason: Wording, doc-comment and property-test suggestions that change no behavior; they wait for a follow-up so this fix can merge. |  |  |  | D5 says each printer gives one line to each leaf of a joined error, but warnWorktreeFailure prints all leaves of the run error on one line joined with '; ', including the removal error of the seed directory that Prepare or Finish joins into it. |
| R-23 | 3 | 3 | suggestion | in-change |  | ["path","internal/cli/sync.go",18] | deferred | ticket: https://github.com/seanb4t/codegraph-go/issues/397; reason: Wording, doc-comment and property-test suggestions that change no behavior; they wait for a follow-up so this fix can merge. |  |  | severity? should-fix 0.69 | The new seam runSync sits directly under the doc comment of newSyncCmd with no blank line, so that comment becomes part of the doc of runSync and newSyncCmd has none. init.go places its seam runFullIndex apart, before the doc comment of newInitCmd. |
| R-24 | 3 | 3 | suggestion | in-change |  | ["path","internal/indexer/warnings.go",70] | deferred | ticket: https://github.com/seanb4t/codegraph-go/issues/397; reason: Wording, doc-comment and property-test suggestions that change no behavior; they wait for a follow-up so this fix can merge. |  |  | scope? beyond-scope 0.62 | Leaves must return the leaf texts of any errors.Join tree in order, with texts that hold newlines kept whole, and must return no text that is not a leaf. That holds over an unbounded domain of texts and tree shapes, and TestLeavesSplitsOnlyAJoin checks seven examples. |
| R-25 | 3 | 5 | should-fix | in-change | unmet-requirement | ["artifact",["review","not-run"],"A scratch directory beside a linked store"] | refuted | Both covering tests of each row ran and passed in round 3 (see verification-runs.txt); run_keys does not split a covered_by value that joins two tests with '; ', so no single run matched. |  |  |  | covered row 'A scratch directory beside a linked store' has no verification run |
| R-26 | 3 | 5 | should-fix | in-change | unmet-requirement | ["artifact",["review","not-run"],"A store link that leads to the repository directory"] | refuted | Both covering tests of each row ran and passed in round 3 (see verification-runs.txt); run_keys does not split a covered_by value that joins two tests with '; ', so no single run matched. |  |  |  | covered row 'A store link that leads to the repository directory' has no verification run |

## Reviewed files

| path | content | patch |
|---|---|---|
| .changes/unreleased/Fixes-20261118-210952.585983000.yaml | 077dd1868aeabc0db81f9d20f01d13fd8e2af132 | sha256:058b9213b8eb76e544c10e8ad15024dd4c1c58a14abf37ed5fb5af4e31e7157f |
| .changes/unreleased/Fixes-20261118-210952.953169000.yaml | c54c3244bad29fe8e40889e36e7726dfba8deda9 | sha256:a251c5e89e471cb71204af3687b2f2a1f4d65848efb4a2afdfb91a5ff90083f4 |
| .changes/unreleased/Fixes-20261219-125807.461974000.yaml | 98c0735b87fa19e4024aa81aab2e587d4ad11aea | sha256:3a6b9d155856350b07b66e58a9e86265b08e601747c67441ba24b6d47cc36362 |
| internal/cli/index.go | 04e3c36433a7cc697b3f0bd23062537ea33b4e9e | sha256:a082694dcd6bf74b367f1f13a65d1a14b9ce2d646ff177e5d6df9f509516a573 |
| internal/cli/index_confine_test.go | aa1c9eba77a3ff32384c4ee2547712aea8a18cc6 | sha256:3778453a8e5b4b2ac78ba4cf8bdd19c4456c950f29487a0abbe9824cc7b6ce4f |
| internal/cli/index_lock_test.go | 8d3a53167cbf3ea24ecc8faaace9688b018d73e8 | sha256:d1b5c698dde224ebeed68ce46978e984fa613d2f44f3e1e6c7a1a87b550acd55 |
| internal/cli/index_notstore_test.go | 59db0a1026e93fdf937e88e3614dcede713f84ae | sha256:c03c7bb79b27899755fb91dc03f8f84901fc78030e45fc247d9124b91411bce5 |
| internal/cli/init.go | 16738316d5ddeb63ef2d9b0a25302eeadb82d14a | sha256:1c15c81b4584523bd2c71187e376df8968ecb74a066969db5a36c560e802345e |
| internal/cli/scratch_warning_test.go | 1fce2d5f50dd9981c752fd49fd86e5aed33e6928 | sha256:646a855efb42eb6c03055732ace0f13787ca8c7551537f6bb97054a3af531258 |
| internal/cli/serve.go | c420e8cbba9a3c643ef28d8e0e8bffd399425352 | sha256:8c466bb1b364c909040563ea941843f686fa4cadddfaf0ed73b529578eb64c51 |
| internal/cli/serve_test.go | bcbb76642c075d84749e9328c57cef5ffe4e64b2 | sha256:c98f9da4fff633368818f3ab08369524d3224719ea62e803fbca340074b8385f |
| internal/cli/sync.go | 337f359309657b03aad2e50d0748c35baf334785 | sha256:5262dce0f57844728ff3553b25f1d7f9da7b3a3d1b140fd336843fe5e6fd2464 |
| internal/daemon/confine_test.go | 6d60ab1ecc5783615be67b69c9ade0801d7aae89 | sha256:226147dc9519609b7acdaddcf402104b2ebd676836cebf72d43afe9e186e418c |
| internal/daemon/daemon.go | 55595a9232c929a93d7a1b3a3172dc2dd14dc358 | sha256:a132189b55356681ee973fa15032db7245aa88e55bed25dfd737e37be144ddd0 |
| internal/daemon/flush_warning_test.go | 9e8b49a0fa6192dcf72ddb5e218e9d2ed7612045 | sha256:33c55243cf77a0fdc8ef3cc6f3242ce64abc9cd14dbdaba865f7b9a9e74d4658 |
| internal/flock/flock.go | b13096f62eee683f3fe21b9700871d9613b59963 | sha256:b28a403f0c1421cfe74424a467c298e6e560f76a6f59c88f94d80d9b96393c77 |
| internal/indexdir/filter.go | b9ac12ed2ebf4aed0dda319ad1be06a4acd46a3a | sha256:ab3dfc7329e5f2eeb80ac05f0103b05395e87a23e2992625c2b4a2122c38a887 |
| internal/indexdir/filter_test.go | 2f149402a258583a443397de8fde7d637994b945 | sha256:863ff43b3a9a85981d60f3b29d983bbf88185421d63b83ac8e8f0fc27a59c02f |
| internal/indexdir/indexdir.go | b7f13c2f42c8b30d868c223a89e6d58332e86c19 | sha256:debc99914a9488b764ec7f4ae4b1e8ca3fdf99f601c36ed0630ed6988e93f2b4 |
| internal/indexdir/indexdir_test.go | 034e189b4884f5c80b142ca3227540cc1b7fa269 | sha256:280fa6f4efcd46ad7a91d73c3b28ab3c066c3758758cc7c6f7d13acc4a0e56f3 |
| internal/indexer/discover/dirfilter_test.go | 87228ceb88dce00e5d82a855236f3080cfbb1ee8 | sha256:40290f4773fd14ce288808162afa9cdad4b7e1dc640f3275cbe2dfce5ddb2458 |
| internal/indexer/discover/discoverexclusion.go | b6561a9f165aec85309cae1fd278260b2572de69 | sha256:85c19cb37e9e227a652bf00c3e6c67753cd13a5071a7206ac4619ced65627a20 |
| internal/indexer/fullindex.go | ba9c287af4652f0095ef899c8b8fa1b8ad7a98a0 | sha256:73b4487e808ae9ccd555996badc240ff09665c0db494dd2366a0f801d96e3354 |
| internal/indexer/fullindex_fail_test.go | 1cac273a100af247d10e81d70f1cbbfaf6cdc6d1 | sha256:7e4c91176cb9226bf98c4a125fec0e8dd0dd9a58a0a027e140f05e396a74af3c |
| internal/indexer/livestore_test.go | b5a9cbcbf0f710c606d3d3b8b347bef9638abdf1 | sha256:57be0cf786ef546555a42d97b37fd6d756270cf564d98c6edc6a20de4910235b |
| internal/indexer/pipeline.go | 8a42cfa5b5e6e512b0f8e75994cb0afcb702e9e6 | sha256:759a39c01a444fa25f2cfe0e64958b5dc7ecb09439e26b547797116107da2f1d |
| internal/indexer/warnings.go | ebbc91fb75d6c869a4f496f58e63705592a2329e | sha256:2b34f83c4dcc104d6c1d669bf75e2145f991ef685d419c1081cccf383b4bc5b6 |
| internal/indexer/warnings_test.go | 00b0a0802d75a0bd3aa1ed85993b1aa2150545e7 | sha256:c29839280a36f4eb2dc66125d4897f409498252c2a0da86a1173d7aac79aa368 |
| internal/mcp/server.go | 54b38eb25a5897f405e5c89d395a41c75f1005f5 | sha256:e177417e80cae8d81c96aba40611f58d5204fea61052d2f28b2bef6ee8a5ccd6 |
| internal/mcp/server_test.go | 2e1c07ec570f031be765c5c448c94fa58ee2dfaa | sha256:6eb4c27b2c3b8c8b331a656d639abbf84a97df46b2977d153c274d8c3bdc24f6 |
| internal/mcp/tools.go | 60a87319e5090c018fad9f787aee72c74033a3e8 | sha256:b1bb7c370b5b24798411e61ffd9fa19e7087fce1944e1bee13815e310c32f72c |
| internal/query/resolve.go | 8f049f98b97c3d83bba8f5b8fb3272ca03f2a23d | sha256:46cb64001fc813ee7d704795559534b30f46b8ab8fd4505c4bd8668b97d18448 |
| internal/query/status_staleness_test.go | 97df197ed993e2ccad89bd3c0974ac5d663fdc7c | sha256:8c92b7cdbe4f3c5d1f6a02e97aae15a0881bcf5301ef101b5b62631d4e76048f |
| internal/scratchdir/scratchdir.go | 01f436a030383067c5cdfcc0322d05dbcba722ad | sha256:6596eaa1c9b1a0a3308fc9faf3d059935558b4f7c290def31b3b509c6796cd2e |
| internal/scratchdir/scratchdir_test.go | be4dffab1154edfe10f486e89a945da295ee8f89 | sha256:a85f021478db6195c3052436d198e7e260fa36d8a38324261ee3bc1cf492837e |
| internal/uiserver/confine_test.go | 050157172f58eeff78f9d4c031da595365a8d235 | sha256:1a988921135750043ac67e16fe44a1f605620250f7f58e2a81edf6854b77736b |
| internal/uiserver/degrade.go | d6f1eda6275b68a4418bed284c8faa1b6da10937 | sha256:54d030f4e14cc94071d8d9c66c4f63aae2094dfea1023294ce26f7e5fead4bf6 |
| internal/uiserver/handlers.go | cfaad91a7efd40c7c54dafbdac4cbf5549e509e3 | sha256:6a312389e733c3720ec880ea6952d8944f60805902323dd0619bc78fa51d9176 |
| internal/uiserver/livepublish.go | 0775d4f86b59f97cabc88ce938da1242ccd5ae7a | sha256:bf7bfbd7b032dfa25e6fc7c944c9d55dedfb0a113620287a3c0108b17a8afb12 |
| internal/watch/watcher_darwin.go | ea30ddb46a489528740a5f9bc06095e675dcd867 | sha256:84625d46df5b6857d7d963e43b7e0c5eded35ed43d91c7cfc62dae78ebeaf7e2 |
| internal/watch/watcher_darwin_test.go | aa2823924e380ef7a1734ce95f8b25916b7cd097 | sha256:b4de2e760569ae6e2ea00020f5c376bf314b6babfc2b15e5cf87c481250d083c |
| internal/watch/watcher_fsnotify.go | 001da94b1025d92a67febdd383ceeaf679e92408 | sha256:f2ce6f4bca494f95624fe81ce090d4cf99d6510ce12f7d65605f207c14f65e3c |
| internal/watch/watcher_fsnotify_test.go | d03a4e6b1b2e7a01b59827674effc27617ce63c2 | sha256:d149ddded5fbb2b4b75904d3343006e3cdee9b0e9988266e92f4cee6fe7a145b |
| internal/wtindex/equality_test.go | d5436004cbd1fba24c31189f7d87f314d85618e2 | sha256:5ca6e51effb03eaa594860be7d0d560d6f58fe726f8c5c51e039bb1fa2e695fa |
| internal/wtindex/prepare_test.go | 75181d4eb9cac12ed1a7892e1a8e9231cc171967 | sha256:5406e3af8640977020ebf61ae3e8ce2b8fdf3e388c5295b8947f3309fb91792a |
| internal/wtindex/seeddir.go | 85fa7b66ccf69f30e18a2cebd3d431539b88c8fc | sha256:44c7d076e505b12c7c25ced02ad0ff1f93ec8c36eab9b8ca49e0f0e450bc058c |
| internal/wtindex/seeddir_test.go | 342ef2fb961873978f9cf989e2a77799505c004b | sha256:61b6ec68c4bc11757948d4573953e8a347fb6635974d714dddf59edbac80ea83 |
| internal/wtindex/wtindex.go | d9c34a4b7f56c433fde90effbdd13deb5770a147 | sha256:51193b4cf26bf67c6ddcc9613f0c33a2bfda4c8ff7b9a300389370b28408b9e0 |
| openspec/changes/scratch-directory-ownership/.openspec.yaml | 67f164f801e828129fc7d71a31403d062231a2dd |  |
| openspec/changes/scratch-directory-ownership/clarify.md | 7e5dabc3bba4b59844b6e5e92581a705c1c35374 |  |
| openspec/changes/scratch-directory-ownership/design.md | 7b1e9d69fdf72e3f4c18e35fa9b17f22b67ebbfa |  |
| openspec/changes/scratch-directory-ownership/explore.md | 1a8fdfed460b64da091cf0dfd53a4204584d5c38 |  |
| openspec/changes/scratch-directory-ownership/proposal.md | c69624583ec82f9b9ccb078b0cfc86d5c6bc499c |  |
| openspec/changes/scratch-directory-ownership/specs/index-build/spec.md | cb833d161f0e5334a857db20c928e80104e97a4f |  |
| openspec/changes/scratch-directory-ownership/specs/index-resolution/spec.md | 1e46864fc041047d8c85ae811904d1c66f1143c9 |  |
| openspec/changes/scratch-directory-ownership/tasks.md | sha256:0452e7e0c50d81f56ec14c1b6835fe19b8a34a1ce4d8a6e644794322e0fb906d |  |
| openspec/review.json | absent |  |
