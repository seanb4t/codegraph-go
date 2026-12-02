---
verdict: approve
phase: implementation
reviewed_at: 2026-12-02T16:56:33+00:00
head: 252acd4360a58f716d1f3b57aae7076cd5aa6f41
round: 4
next_id: 30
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
| 1 | plan | pass | a4656a885506968b56b441c36c5e2c5e20b4707e | bbb58ffdb7c0c8885f7a76fe0052e9d0d3af334029b4503973ea6b65207d1514 | ad38dc5f0a1c | changes-requested | 18 | 0 | 0 | 0 |  |
| 2 | plan | check | 64b18df02d3d99bb394438b1394cf9bcabd53b4f | 936df1c22eeb6f97a5d701ba657f7a26aa96c69a7ad91c617677529ab85f892c | 30d923115a3c | approve | 0 | 0 | 0 | 0 |  |
| 3 | implementation | pass | 3c3fc9760843d788b614455a6231ffaf5215a225 | b82f361cdc2849a4379ddd1c4fc074aa5f493b59bbf231865964923e1ab813b1 | 30d923115a3c | changes-requested | 2 | 0 | 0 | 0 |  |
| 4 | implementation | retry | 252acd4360a58f716d1f3b57aae7076cd5aa6f41 | e8310a1f46292f2adb803f03d818dafb0609c07da71d8b55c2f174b9bfc9f7ab | 30d923115a3c | approve | 0 | 0 | 0 | 20 |  |

## Judge

judge: 0 questions, 0.000 USD

## Requirements

| requirement | grade | evidence | reason | round |
|---|---|---|---|---|
| A walk skips directories by name (INDX-01) | MET | internal/indexer/discover/dirfilter.go:66 — "case ShouldSkipDir(filepath.Base(path)):"; internal/indexer/discover/discover_test.go:128 — "t.Fatalf("RelPaths = %v, want %v (vendor/.hidden must be excluded)", got, want)"; internal/indexer/discover/dirfilter_test.go:190 — "for dir, want := range map[string]Skip{"vendor": SkipName, ".cache": SkipName, "out": SkipIgnored, "src": Keep} {" |  | 3 |
| A walk skips the paths that git ignore rules exclude | MET | internal/indexer/discover/gitignore.go:86 — "return gitignore.NewMatcher(patterns).Match(parts, isDir)"; internal/indexer/discover/gitignore.go:68 — "r.base, r.rootParts, r.top = abs, nil, nil"; internal/indexer/discover/gitignore.go:59 — "r.top = append(globalPatterns(), readPatterns(filepath.Join(gitDir(git), "info", "exclude"), nil)...)"; internal/indexer/discover/gitignore_test.go:224 — "t.Errorf("Discover returned %s, want it skipped (got %v)", p, got)"; internal/indexer/discover/gitignore_test.go:229 — "t.Errorf("Discover did not return %s (got %v)", p, got)" |  | 3 |
| A root outside a git work tree applies only the name rules | MET | internal/indexer/discover/gitignore.go:45 — "git, ok := indexdir.NearestGit(abs)"; internal/indexer/discover/dirfilter.go:70 — "case f.ignore != nil && f.ignore.match(path, true):"; internal/indexer/discover/gitignore_test.go:245 — "if !slices.Contains(got, "out/a.go") {" |  | 3 |
| An ignored path is recorded as excluded | MET | internal/indexer/discover/discoverexclusion.go:191 — "excluded = append(excluded, newExcludedFile(relPath, schema.ExclusionReason_EXCLUSION_REASON_DIR_GITIGNORED, d.Name(), 0"; internal/indexer/discover/discoverexclusion.go:218 — "excluded = append(excluded, newExcludedFile(relPath, schema.ExclusionReason_EXCLUSION_REASON_GITIGNORED, d.Name(), info."; internal/indexer/discover/discoverexclusion_test.go:341 — "if len(ignored) != 1 {"; internal/indexer/discover/discoverexclusion_test.go:373 — "if want := []string{"a.log EXCLUSION_REASON_GITIGNORED"}; !slices.Equal(gitignored, want) {" |  | 3 |
| The coverage count treats an ignored directory as a pruned directory | MET | internal/schema/exclusion.go:14 — "ExclusionReason_EXCLUSION_REASON_DIR_GITIGNORED:"; web/src/lib/health-view.ts:171 — "'EXCLUSION_REASON_DIR_GITIGNORED'"; internal/query/coverage_test.go:1407 — "if want := summary.Indexed + summary.ExtractionFailed + summary.Excluded - dirRecords; summary.Discovered != want {"; internal/query/coverage_test.go:1394 — "if got := summary.ExcludedByReason["EXCLUSION_REASON_DIR_GITIGNORED"]; got != 1 {" |  | 3 |
| A sync removes files that became ignored | MET | internal/indexer/discover/discoverexclusion.go:160 — "filter, err := NewDirFilter(root)"; internal/indexer/sync_gitignore_test.go:61 — "if _, err := r.GetFile(ignored); err == nil {"; internal/indexer/sync_gitignore_test.go:79 — "if before[e.GetSource()] \|\| before[e.GetTarget()] {" |  | 3 |
| The watchers ignore the paths a walk skips | MET | internal/watch/watcher_darwin.go:98 — "filter.ForgetIgnoreRules(filepath.Dir(ev.Path))"; internal/watch/watcher_fsnotify.go:211 — "return w.filter.SkipFile(path) \|\| w.filter.DirVerdict(path) == discover.SkipIgnored"; internal/watch/watcher_fsnotify.go:166 — "w.filter.ForgetIgnoreRules(filepath.Dir(ev.Name))"; internal/watch/watcher_gitignore_test.go:120 — "if got := h.flushedUnder(target); len(got) > 0 {"; internal/watch/watcher_gitignore_test.go:165 — "if got := h.flushedUnder(gen); len(got) > 0 {" |  | 3 |
| The stale check considers only files that a walk indexes (QRY-09, SYNC-02) | MET | internal/query/status.go:127 — "if p != root && filter.SkipDir(p) {"; internal/query/status.go:132 — "if _, ok := discover.SourceSpec(d.Name()); !ok \|\| filter.SkipFile(p) {"; internal/query/status_staleness_test.go:172 — "if !maps.Equal(got, want) {"; internal/query/status_staleness_test.go:191 — "if _, err := newestSourceMtime(root); err != nil {"; internal/query/status_staleness_test.go:215 — "if staleAfterTouch(t, "target/debug/out.rs") {" |  | 3 |

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|
| A vendor directory | internal/indexer/discover/discover_test.go: TestDiscover_SkipsVendorAndDotDirs | covered | pass | 3 |
| A dot-named directory | internal/indexer/discover/discover_test.go: TestDiscover_SkipsVendorAndDotDirs | covered | pass | 3 |
| An ignored build directory | internal/indexer/discover/gitignore_test.go: TestGitignoreRules/ignored build directory | covered | pass | 3 |
| A nested .gitignore | internal/indexer/discover/gitignore_test.go: TestGitignoreRules/nested gitignore | covered | pass | 3 |
| A negated pattern | internal/indexer/discover/gitignore_test.go: TestGitignoreRules/negated pattern | covered | pass | 3 |
| A pattern in info/exclude | internal/indexer/discover/gitignore_test.go: TestGitignoreRules/pattern in info/exclude | covered | pass | 3 |
| A pattern in the global excludes file | internal/indexer/discover/gitignore_test.go: TestGitignoreRules/pattern in the global excludes file | covered | pass | 3 |
| An index root that an ignore rule matches | internal/indexer/discover/gitignore_test.go: TestGitignoreRules/index root that an ignore rule matches | covered | pass | 3 |
| An index root below the work tree root | internal/indexer/discover/gitignore_test.go: TestGitignoreRules/index root below the work tree root | covered | pass | 3 |
| A .gitignore without a repository | internal/indexer/discover/gitignore_test.go: TestNoWorkTreeAppliesNameRulesOnly | covered | pass | 3 |
| An ignored directory in the coverage view | internal/indexer/discover/discoverexclusion_test.go: TestGitignoredPathsGetOneRecord/ignored directory | covered | pass | 3 |
| An ignored file | internal/indexer/discover/discoverexclusion_test.go: TestGitignoredPathsGetOneRecord/ignored file and a directory-only pattern | covered | pass | 3 |
| Coverage with an ignored directory and an ignored file | internal/query/coverage_test.go: TestCoverageCountsGitignoredRecords | covered | pass | 3 |
| An index built before the ignore rules | internal/indexer/sync_gitignore_test.go: TestSyncRemovesNewlyIgnoredFiles | covered | pass | 3 |
| A build writes into an ignored directory | internal/watch/watcher_gitignore_test.go: TestWatcherSkipsIgnoredBuildOutput | covered | pass | 3 |
| A build creates and a clean removes the ignored directory | internal/watch/watcher_gitignore_test.go: TestWatcherSkipsIgnoredBuildOutput | covered | pass | 3 |
| A .gitignore edit while the daemon runs | internal/watch/watcher_gitignore_test.go: TestWatcherReloadsGitignore | covered | pass | 3 |
| A build after the last sync | internal/query/status_staleness_test.go: TestStaleIgnoresBuildOutput | covered | pass | 3 |
| An unsupported file changes | internal/query/status_staleness_test.go: TestStaleIgnoresUnsupportedFile | covered | pass | 3 |
| A source file changes | internal/query/status_staleness_test.go: TestStaleSeesSourceChange | covered | pass | 3 |
| A query does not visit ignored files | internal/query/status_staleness_test.go: TestStaleWalkDoesNotReadIgnoredDir | covered | pass | 3 |

### Not run

None.

## Verification runs

- exit 0: `mise exec -- go test ./internal/indexer/discover/ -count=1 -run '^TestDiscover_SkipsVendorAndDotDirs$' -v`
- exit 0: `mise exec -- go test ./internal/indexer/discover/ -count=1 -run '^TestGitignoredPathsGetOneRecord$/^ignored_directory$' -v`
- exit 0: `mise exec -- go test ./internal/indexer/discover/ -count=1 -run '^TestGitignoredPathsGetOneRecord$/^ignored_file_and_a_directory-only_pattern$' -v`
- exit 0: `mise exec -- go test ./internal/indexer/discover/ -count=1 -run '^TestGitignoreRules$/^ignored_build_directory$' -v`
- exit 0: `mise exec -- go test ./internal/indexer/discover/ -count=1 -run '^TestGitignoreRules$/^index_root_below_the_work_tree_root$' -v`
- exit 0: `mise exec -- go test ./internal/indexer/discover/ -count=1 -run '^TestGitignoreRules$/^index_root_that_an_ignore_rule_matches$' -v`
- exit 0: `mise exec -- go test ./internal/indexer/discover/ -count=1 -run '^TestGitignoreRules$/^negated_pattern$' -v`
- exit 0: `mise exec -- go test ./internal/indexer/discover/ -count=1 -run '^TestGitignoreRules$/^nested_gitignore$' -v`
- exit 0: `mise exec -- go test ./internal/indexer/discover/ -count=1 -run '^TestGitignoreRules$/^pattern_in_info/exclude$' -v`
- exit 0: `mise exec -- go test ./internal/indexer/discover/ -count=1 -run '^TestGitignoreRules$/^pattern_in_the_global_excludes_file$' -v`
- exit 0: `mise exec -- go test ./internal/indexer/discover/ -count=1 -run '^TestNoWorkTreeAppliesNameRulesOnly$' -v`
- exit 0: `mise exec -- go test ./internal/indexer/ -count=1 -run '^TestSyncRemovesNewlyIgnoredFiles$' -v`
- exit 0: `mise exec -- go test ./internal/query/ -count=1 -run '^TestCoverageCountsGitignoredRecords$' -v`
- exit 0: `mise exec -- go test ./internal/query/ -count=1 -run '^TestStaleIgnoresBuildOutput$' -v`
- exit 0: `mise exec -- go test ./internal/query/ -count=1 -run '^TestStaleIgnoresUnsupportedFile$' -v`
- exit 0: `mise exec -- go test ./internal/query/ -count=1 -run '^TestStaleSeesSourceChange$' -v`
- exit 0: `mise exec -- go test ./internal/query/ -count=1 -run '^TestStaleWalkDoesNotReadIgnoredDir$' -v`
- exit 0: `mise exec -- go test ./internal/watch/ -count=1 -run '^TestWatcherReloadsGitignore$' -v`
- exit 0: `mise exec -- go test ./internal/watch/ -count=1 -run '^TestWatcherSkipsIgnoredBuildOutput$' -v`
- exit 0: `mise exec -- task licenses:drift`
- exit 0: `mise exec -- task proto:drift`
- exit 0: `mise exec -- go test ./internal/schema/ -run TestIsDirectoryExclusionCoversTheClosedEnum`
- exit 0: `mise exec -- go test ./internal/indexdir/ ./internal/query/ -run 'Worktree|Resolve'`
- exit 0: `mise exec -- go test ./internal/indexer/discover/ -run TestGitignoreRules`
- exit 0: `mise exec -- go test ./internal/indexer/discover/ -run TestNoWorkTreeAppliesNameRulesOnly`
- exit 0: `mise exec -- go test ./internal/indexer/discover/`
- exit 0: `mise exec -- go test ./internal/indexer/discover/ -run TestGitignoredPathsGetOneRecord`
- exit 0: `mise exec -- go test ./internal/query/ -run TestCoverageCountsGitignoredRecords`
- exit 0: `mise exec -- go test ./internal/indexer/ -run TestSyncRemovesNewlyIgnoredFiles`
- exit 0: `mise exec -- task web:test`
- exit 0: `mise exec -- go test ./internal/query/ -run TestStaleWalkVisitsOnlyDiscoveredFiles`
- exit 0: `mise exec -- go test ./internal/query/ -run 'TestStale'`
- exit 0: `mise exec -- go test ./internal/watch/ -run TestWatcherSkipsIgnoredBuildOutput`
- exit 0: `mise exec -- go test ./internal/watch/ -run 'TestWatcherReloadsGitignore|TestWatcherCoversEveryDirectory'`
- exit 0: `mise exec -- task test`
- exit 0: `time codegraph status`
- exit 0: `grep -i verdict openspec/changes/gitignore-aware-walk/review.md`
- exit 0: `mise exec -- task changie -- batch auto --dry-run`
- exit 0: `mise exec -- go test ./internal/indexer/discover/ -count=1 -v -run 'TestDiscover_SkipsVendorAndDotDirs'`
- exit 0: `mise exec -- go test ./internal/indexer/discover/ -count=1 -v -run 'TestGitignoredPathsGetOneRecord/ignored directory'`
- exit 0: `mise exec -- go test ./internal/indexer/discover/ -count=1 -v -run 'TestGitignoredPathsGetOneRecord/ignored file and a directory-only pattern'`
- exit 0: `mise exec -- go test ./internal/indexer/discover/ -count=1 -v -run 'TestGitignoreRules/ignored build directory'`
- exit 0: `mise exec -- go test ./internal/indexer/discover/ -count=1 -v -run 'TestGitignoreRules/index root below the work tree root'`
- exit 0: `mise exec -- go test ./internal/indexer/discover/ -count=1 -v -run 'TestGitignoreRules/index root that an ignore rule matches'`
- exit 0: `mise exec -- go test ./internal/indexer/discover/ -count=1 -v -run 'TestGitignoreRules/negated pattern'`
- exit 0: `mise exec -- go test ./internal/indexer/discover/ -count=1 -v -run 'TestGitignoreRules/nested gitignore'`
- exit 0: `mise exec -- go test ./internal/indexer/discover/ -count=1 -v -run 'TestGitignoreRules/pattern in info/exclude'`
- exit 0: `mise exec -- go test ./internal/indexer/discover/ -count=1 -v -run 'TestGitignoreRules/pattern in the global excludes file'`
- exit 0: `mise exec -- go test ./internal/indexer/discover/ -count=1 -v -run 'TestNoWorkTreeAppliesNameRulesOnly'`
- exit 0: `mise exec -- go test ./internal/indexer/ -count=1 -v -run 'TestSyncRemovesNewlyIgnoredFiles'`
- exit 0: `mise exec -- go test ./internal/query/ -count=1 -v -run 'TestCoverageCountsGitignoredRecords'`
- exit 0: `mise exec -- go test ./internal/query/ -count=1 -v -run 'TestStaleIgnoresBuildOutput'`
- exit 0: `mise exec -- go test ./internal/query/ -count=1 -v -run 'TestStaleIgnoresUnsupportedFile'`
- exit 0: `mise exec -- go test ./internal/query/ -count=1 -v -run 'TestStaleSeesSourceChange'`
- exit 0: `mise exec -- go test ./internal/query/ -count=1 -v -run 'TestStaleWalkDoesNotReadIgnoredDir'`
- exit 0: `mise exec -- go test ./internal/watch/ -count=1 -v -run 'TestWatcherReloadsGitignore'`
- exit 0: `mise exec -- go test ./internal/watch/ -count=1 -v -run 'TestWatcherSkipsIgnoredBuildOutput'`
- exit 0: `docker run --rm -v /Volumes/Code/github.com/seanb4t/codegraph-go:/src:ro -v /Users/sean/go/pkg/mod:/go/pkg/mod:ro -w /src -e GOFLAGS=-mod=readonly -e GOTOOLCHAIN=local -e GOCACHE=/tmp/gocache golang:1.26.11 go test ./internal/watch/ -count=1 -run '^TestWatcherSkipsIgnoredBuildOutput$' -v`
- exit 0: `docker run --rm -v /Volumes/Code/github.com/seanb4t/codegraph-go:/src:ro -v /Users/sean/go/pkg/mod:/go/pkg/mod:ro -w /src -e GOFLAGS=-mod=readonly -e GOTOOLCHAIN=local -e GOCACHE=/tmp/gocache golang:1.26.11 go test ./internal/watch/ -count=1 -run '^TestWatcherReloadsGitignore$' -v`
- exit 0: `docker run --rm -v /Volumes/Code/github.com/seanb4t/codegraph-go:/src:ro -v /Users/sean/go/pkg/mod:/go/pkg/mod:ro -w /src -e GOFLAGS=-mod=readonly -e GOTOOLCHAIN=local -e GOCACHE=/tmp/gocache golang:1.26.11 go test ./internal/watch/ -count=1 -run '^TestWatcherCoversEveryDirectory$' -v`

## Dropped

None.

## Lens notes

- verify: Retry requirements: none, so this retry grades no requirement and writes no matrix row; the merge keeps the earlier grades.
- verify: R-1: the go-git dependency moved from What Changes to Impact of proposal.md, so What Changes no longer lists an item without a requirement.
- verify: R-2, R-4, R-6: DIR_GITIGNORED = 6 and GITIGNORED = 7 exist in both protos; schema.IsDirectoryExclusion returns true only for DIR_GITIGNORED (internal/schema/exclusion.go:13-14); health-view.ts lists only EXCLUSION_REASON_DIR_GITIGNORED in DIRECTORY_REASON_KEYS (line 171).
- verify: R-3: D6 now says an info/exclude edit reaches no watcher, and Not covered lists it.
- verify: R-5: TestGitignoredPathsGetOneRecord has a subtest with *.log and gen/ that asserts one GITIGNORED record for a.log only and gen.go in the files (discoverexclusion_test.go:352-383).
- verify: R-7: TestStaleWalkDoesNotReadIgnoredDir sets target/ to mode 0000 and asserts newestSourceMtime returns no error; WalkDir would return the ReadDir error if the walk entered it (status_staleness_test.go:177-194).
- verify: R-8: TestStaleWalkVisitsOnlyDiscoveredFiles adds tagged.go with //go:build ignore and an oversize big.go, asserts both are recorded, and compares the stale walk set with files plus BUILD_TAG and SIZE_LIMIT records (status_staleness_test.go:134-175).
- verify: R-9: TestWatcherReloadsGitignore caches the rules of web/ through a first flush, writes web/.gitignore, then asserts no flush under web/gen/ (watcher_gitignore_test.go:128-168); both watchers call ForgetIgnoreRules on a .gitignore event.
- verify: R-10: skipEvent in watcher_fsnotify.go:199-215 asks SkipDir for a watched or Lstat-directory path, and for a gone path also skips on DirVerdict == SkipIgnored; TestWatcherSkipsIgnoredBuildOutput opens before target/ exists and removes it.
- verify: R-11, R-12: TestGitignoreRules has rows for info/exclude in a linked worktree's common directory, a .gitignore in a linked worktree, XDG_CONFIG_HOME/git/ignore, ~/.config/git/ignore with XDG unset, and core.excludesFile over the XDG file (gitignore_test.go:119-189).
- verify: R-13: discover.SourceSpec is the one extension rule; DiscoverAll (discoverexclusion.go:223) and walkSourceFiles (status.go:132) both call it.
- verify: R-14: indexdir.NearestGit is the one .git lookup; ResolveIndex (resolve.go:80) and newIgnoreRules (gitignore.go:45) both call it.
- verify: R-15, R-18: the Reuse row now says the .git and commondir parsing is new code in gitignore.go, and gitDir/readPointer parse them with os, running no git command.
- verify: R-16: the Migration Plan now states that only the worktree seed sets MaxChanged and reports ReasonTooManyChanges over it.
- verify: R-17: gitignore.go no longer calls LoadGlobalPatterns or LoadSystemPatterns; globalPatterns reads core.excludesFile with the go-git config decoder and falls back to the XDG default.
- verify: R-19, R-29: .changes/unreleased/Fixes-20261202-114443.117095000.yaml exists with the body of task 6.1, and the run of changie batch auto --dry-run exited 0.
- verify: The fix of R-17 imports github.com/go-git/go-git/v5/plumbing/format/config (gitignore.go:11), while the answer to Q1 in clarify.md says to import no other go-git package; proposal Impact and D3 record the extra package, but clarify.md is unchanged, so the requester may want to confirm it.
- verify: Task 5.3 is open, and it is this review, so it gets no open-task finding.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| R-1 | 1 | 4 | blocker | in-change | unmet-requirement | ["artifact",["proposal.md","What Changes"],"The module `github.com/go-git/go-git/v5` joins `go.mod`. The binary imports only its `plumbing/format/gitignore` package."] | resolved | resolved in round 4 from fixed 64b18df02d3d99bb394438b1394cf9bcabd53b4f | 1 |  | severity? suggestion 0.65 | The What Changes item that adds go-git to go.mod and limits the binary to its gitignore package has no requirement in the delta spec. Only D1 and task 1.1 carry it. |
| R-2 | 1 | 4 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D4: Record an ignored path as excluded with a new reason"],"A pruned directory gets one record, and an ignored file gets one record, as the existing reasons do."] | resolved | resolved in round 4 from fixed 64b18df02d3d99bb394438b1394cf9bcabd53b4f | 1 |  | severity? blocker 0.62 | D4 gives one reason to both an ignored directory and an ignored file 'as the existing reasons do', but the coverage code tells a directory record from a file record by its reason alone, so each gitignored directory counts as one discovered file and the web view cannot tell the two apart. |
| R-3 | 1 | 4 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D6: Watchers reload rules when an ignore file changes"],"A watcher can see an event for a `.gitignore` file or for the `info/exclude` file."] | resolved | resolved in round 4 from fixed 64b18df02d3d99bb394438b1394cf9bcabd53b4f | 1 |  |  | pap-2: D6 says that a watcher can see an event for `info/exclude`. At head, the fsnotify backend never watches `.git`, and the darwin `relevant` drops every path under `.git`. So an edit to `info/exclude` leaves the watcher with stale rules, and it starts syncs for paths that the walk now skips.; ped-5: D6 reloads rules on an info/exclude event, but both watchers drop every path under .git through the name rule before any handler, and a .gitignore above an index root below the work tree root lies outside the watched tree. |
| R-4 | 1 | 4 | should-fix | deviates-design | wrong-behaviour | ["path","internal/uiproto/uiv1/ui.proto",1174] | resolved | resolved in round 4 from fixed 64b18df02d3d99bb394438b1394cf9bcabd53b4f | 1 |  |  | The coverage invariant discovered == indexed + extraction_failed + file-level excluded classifies records by reason alone, and one GITIGNORED reason covers both a pruned directory and a file, so no task keeps the count right. |
| R-5 | 1 | 4 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","Invariants"],"I3: Each path that an ignore rule prunes has exactly one excluded record with the `gitignored` reason"] | resolved | resolved in round 4 from fixed 64b18df02d3d99bb394438b1394cf9bcabd53b4f | 1 |  |  | I3 and the file branch of SkipFile are tested only with an ignored directory; no test records an ignored file, or checks that a dir-only pattern such as build/ keeps a regular file named build. |
| R-6 | 1 | 4 | should-fix | deviates-design | wrong-behaviour | ["artifact",["tasks.md","3. Discovery records and sync"],"Count a `gitignored` record as a directory prune only when it names a directory."] | resolved | resolved in round 4 from fixed 64b18df02d3d99bb394438b1394cf9bcabd53b4f | 1 |  | scope? in-change 0.80 | Task 3.3 counts a gitignored record as a directory prune only when it names a directory, but the UI receives only per-reason counts, so health-view.ts cannot tell a directory record from a file record. |
| R-7 | 1 | 4 | should-fix | in-change | false-test | ["artifact",["specs/source-discovery/spec.md","Scenario: A query does not visit ignored files"],"**THEN** `codegraph explore` and `codegraph status` read no directory entry under `target/`"] | resolved | resolved in round 4 from fixed 64b18df02d3d99bb394438b1394cf9bcabd53b4f | 1 |  |  | The scenario says the stale check reads no directory entry under target/, but task 4.1 asserts only which files get stat'ed, which a walk that reads target/ and drops each file through SkipFile also passes. |
| R-8 | 1 | 4 | should-fix | in-change | false-test | ["artifact",["design.md","D5: The stale check walks with DirFilter and the language registry"],"It then does what discovery does for the same path, except the build-tag and size checks, which need no extra file reads to skip."] | resolved | resolved in round 4 from fixed 64b18df02d3d99bb394438b1394cf9bcabd53b4f | 1 |  |  | D5 has the stale walk stat every claimed file, build-tag and oversize files included, yet the I1 test asserts it stats exactly what Discover returns; the fixture holds no such file, so the edge where the two sets differ is never run. |
| R-9 | 1 | 4 | should-fix | in-change | unmet-requirement | ["artifact",["tasks.md","4. Stale check and watchers"],"Add a test per backend with `target/` ignored. A write to `target/debug/build/out.rs` produces no batch, and a write to `src/lib.rs` produces one."] | resolved | resolved in round 4 from fixed 64b18df02d3d99bb394438b1394cf9bcabd53b4f | 1 |  |  | Task 4.2 tests the watchers only with rules fixed before Open; no test edits a .gitignore while the watcher runs, so the reload of D6 and the drop of cached subdirectory rules are untested. |
| R-10 | 1 | 4 | should-fix | in-change | wrong-behaviour | ["path","internal/watch/watcher_fsnotify.go",162] | resolved | resolved in round 4 from fixed 64b18df02d3d99bb394438b1394cf9bcabd53b4f | 1 |  |  | On fsnotify the event for the ignored directory itself goes through SkipFile with isDir false, which a dir-only pattern like target/ does not match, so a first build or cargo clean starts a sync; the 4.2 test can pre-create target/ and miss it. |
| R-11 | 1 | 4 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D3: Global and repository exclude files"],"There, `info/exclude` comes from the common directory that the `commondir` file of that git directory names."] | resolved | resolved in round 4 from fixed 64b18df02d3d99bb394438b1394cf9bcabd53b4f | 1 |  |  | D3 reads info/exclude from the common directory when .git is a file in a linked worktree, but task 2.1 adds rows per scenario only, so the .git-file lookup and the commondir path have no test. |
| R-12 | 1 | 4 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D3: Global and repository exclude files"],"If neither names `core.excludesFile`, the filter reads `$XDG_CONFIG_HOME/git/ignore`, or `~/.config/git/ignore` when `XDG_CONFIG_HOME` is unset"] | resolved | resolved in round 4 from fixed 64b18df02d3d99bb394438b1394cf9bcabd53b4f | 1 |  |  | D3's own fallback to $XDG_CONFIG_HOME/git/ignore or ~/.config/git/ignore, git's default global excludes when core.excludesFile is unset, has no test; the only global row names core.excludesFile. |
| R-13 | 1 | 4 | should-fix | in-change | drift | ["artifact",["design.md","D5: The stale check walks with DirFilter and the language registry"],"It calls `d.Info()` only for a file whose extension `extract.ByExt` claims."] | resolved | resolved in round 4 from fixed 64b18df02d3d99bb394438b1394cf9bcabd53b4f | 1 |  |  | The stale walk re-implements discovery's extension rule (lowercased ext, extract.ByExt) in newestSourceMtime. A second copy of 'which files are source' can drift from DiscoverAll; only a test guards it. |
| R-14 | 1 | 4 | should-fix | in-change | drift | ["artifact",["design.md","D2: DirFilter owns a lazy, per-directory rule cache"],"the nearest directory at or above root that holds a `.git` entry"] | resolved | resolved in round 4 from fixed 64b18df02d3d99bb394438b1394cf9bcabd53b4f | 1 |  | severity? suggestion 0.77 | D2's lookup of the nearest .git at or above the root repeats the upward .git stat loop of ResolveIndex, which already tells a .git file (linked worktree) from a directory. The design names no shared helper. |
| R-15 | 1 | 4 | suggestion | in-change |  | ["artifact",["design.md","Reuse"],"The git directory lookup for a linked worktree follows the `.git` file and `gitdir` handling in `internal/gitmeta/worktree.go`."] | resolved | resolved in round 4 from fixed 64b18df02d3d99bb394438b1394cf9bcabd53b4f | 1 |  |  | Reuse points the linked-worktree lookup at `internal/gitmeta/worktree.go`, but that file runs the `git` binary and parses no `.git` file and no `commondir` file. Following it would call `git`, which the proposal puts out of scope. |
| R-16 | 1 | 4 | suggestion | in-change |  | ["artifact",["design.md","Risks / Trade-offs"],"The sync already has a path for a change over that limit. The migration plan states it."] | resolved | resolved in round 4 from fixed 64b18df02d3d99bb394438b1394cf9bcabd53b4f | 1 |  | severity? should-fix 0.76 | The MaxChanged risk says that the migration plan states the over-limit path, but the Migration Plan does not mention it and no task names it. At head, MaxChanged is set only by the worktree seed in wtindex, not by `codegraph sync` or the daemon. |
| R-17 | 1 | 4 | suggestion | in-change |  | ["artifact",["design.md","D3: Global and repository exclude files"],"the system and global excludes that `gitignore.LoadSystemPatterns` and `gitignore.LoadGlobalPatterns` read"] | resolved | resolved in round 4 from fixed 64b18df02d3d99bb394438b1394cf9bcabd53b4f | 1 |  | severity? should-fix 0.84 | D3 calls `gitignore.LoadSystemPatterns` and `gitignore.LoadGlobalPatterns`, which take a billy.Filesystem. So the filter needs a billy OS file system as well. This contradicts the proposal's 'imports only' statement and weakens D2's reason for rejecting ReadPatterns. |
| R-18 | 1 | 4 | suggestion | in-change |  | ["artifact",["design.md","Reuse"],"follows the `.git` file and `gitdir` handling in `internal/gitmeta/worktree.go`"] | resolved | resolved in round 4 from fixed 64b18df02d3d99bb394438b1394cf9bcabd53b4f | 1 |  | severity? should-fix 0.80 | The Reuse row says the linked-worktree git directory lookup follows the '.git file and gitdir handling' of gitmeta/worktree.go. That file shells out to the git binary and never parses a .git file or a commondir file. D3 needs hand-written parsing that the Reuse row does not own, and the proposal puts the git binary out of scope. |
| R-19 | 3 | 4 | blocker | in-change | unmet-requirement | ["artifact",["tasks.md","6. Changelog"],"- [ ] 6.1 Add the changelog fragment: `task changie -- new --interactive=false -k Fixes -b"] | resolved | resolved in round 4 from fixed d29204b72aaef18cfb80bf81102dae2c966a6e61 | 3 |  | severity? should-fix 0.66 | Task 6.1 is not done: no changelog fragment for this change exists under .changes/unreleased, and its verification run (changie batch --dry-run) failed with exit 201. |
| R-29 | 3 | 4 | blocker | in-change | unmet-requirement | ["artifact",["review","unmatched-failure"],"mise exec -- task changie -- batch --dry-run"] | resolved | resolved in round 4 from fixed d29204b72aaef18cfb80bf81102dae2c966a6e61 | 3 |  |  | a verification run failed and matches no matrix row: exit 201 |

## Reviewed files

| path | content |
|---|---|
| .changes/unreleased/Fixes-20261202-114443.117095000.yaml | 0a083577599c2b2a97249497778f3ecfed1230b9 |
| THIRD_PARTY_NOTICES.txt | aa924c2159bdea545cc021658d7e7d57cbf0f97c |
| go.mod | d0c3b2c24a76ce2f8d9b36530ae8258fe66f3d8c |
| go.sum | c23a883cab2406305c2f85ede6dd109b5f5c45d3 |
| internal/indexdir/worktree.go | 0f6cc9fff10993414a758566f0d9886e65fe9753 |
| internal/indexdir/worktree_test.go | 8fe38b66ba2bab74831532253e7383e9ac6b959f |
| internal/indexer/discover/dirfilter.go | 049480a653f8da955df5700153b3516692950005 |
| internal/indexer/discover/dirfilter_test.go | 9c4e37fe2e803da273fe5767866a5d977070bc32 |
| internal/indexer/discover/discoverexclusion.go | 959e3b01dbc877f1118c746fe12babdee1df5484 |
| internal/indexer/discover/discoverexclusion_test.go | 1f946c049d289cfeb50027b595f4434852741788 |
| internal/indexer/discover/gitignore.go | d1e76364c406ca01038b491264989618482d91c2 |
| internal/indexer/discover/gitignore_test.go | c98e47a047b7f79ceba4ccdd7b7aa27c7aebab37 |
| internal/indexer/discover/main_test.go | 2f0b7efdf88f248ba24d0187d160fb51634f73f9 |
| internal/indexer/sync_gitignore_test.go | 9f4488951515b3266d65d9ba0818533d6388ffc2 |
| internal/query/coverage_test.go | 70b295712afe4e6470d1cadf034534a9dcf99cb4 |
| internal/query/main_test.go | f897e52904c1edec3fc16b4e444a4c889381ce15 |
| internal/query/resolve.go | c746cc1529e879911f2955a5151513f57e587930 |
| internal/query/status.go | 5f9e986192ab1f9eb0b0d0141847a87737c08abb |
| internal/query/status_staleness_test.go | 73c7d7cc88b66df3ba1c79556d18ab49e7bc12f3 |
| internal/schema/exclusion.go | 662860f035127497735875fe372254745e5cb497 |
| internal/schema/exclusion_test.go | e3401a631187b328af59926e63838e2667f4dcc9 |
| internal/schema/graph.pb.go | b06c202a8594e624dd9631156eb7dc9877ee6b25 |
| internal/schema/graph.proto | c093be1e3b2e2a7b3577aeef274185441ab11138 |
| internal/uiproto/uiv1/ui.pb.go | eb84795decbf4a5c0a6bdf98f783de6976480421 |
| internal/uiproto/uiv1/ui.proto | 4e8bc468fbd6ce2f039f853a6a808adebd2ed3de |
| internal/uiserver/coverage_test.go | 1a96bdd92fce93bed90dcc4d4a4e69f295d2acb9 |
| internal/watch/watcher_darwin.go | b1ee6f98d903bef369d63b9c0b61505815df5997 |
| internal/watch/watcher_fsnotify.go | 8571c8646951659560678f0ca27d332f45faa487 |
| internal/watch/watcher_gitignore_test.go | 37e1a79c34f7c22f69827311a29abcd6b37800da |
| internal/watch/watcher_property_test.go | b22c23391cd22bfc3b01bedd18a519af245253d4 |
| openspec/changes/gitignore-aware-walk/.openspec.yaml | 578a7fe407c3aec45374f768d1587b92f96570e7 |
| openspec/changes/gitignore-aware-walk/clarify.md | dc455629e032e28375e11d747c9967b03e749349 |
| openspec/changes/gitignore-aware-walk/design.md | 3eabd5d6b9fc5b664ad54b166c3c6751bc6b5c53 |
| openspec/changes/gitignore-aware-walk/proposal.md | 2b8d777bf2257fd31ca8fce6252b6ef9f1818883 |
| openspec/changes/gitignore-aware-walk/specs/source-discovery/spec.md | ae13299466fd9ba084c81ac2fca5e7c8fe7427bd |
| openspec/changes/gitignore-aware-walk/tasks.md | sha256:c2400aa5bca6458ab6b402e97cfed25a7e197267fc02af76185f70642e8f87e9 |
| openspec/review.json | absent |
| web/build/.build-manifest | 6e98d00a3d05556dabbbdd84e511dfbd427b4c9f |
| web/build/_app/immutable/chunks/3HzxIcio.js | absent |
| web/build/_app/immutable/chunks/B2-Ed66b.js | 0b1a3a4cd21fe3fdcf3e56f1d68131979fbd20f3 |
| web/build/_app/immutable/chunks/CIdgU3X-.js | absent |
| web/build/_app/immutable/chunks/CP_b5s6s.js | absent |
| web/build/_app/immutable/chunks/CdSdR1u5.js | absent |
| web/build/_app/immutable/chunks/CyNKifve.js | dc4f8bee82a838698e6b8cacc5d1b7556b0fbf7b |
| web/build/_app/immutable/chunks/DL6akY_4.js | 48b8f4982fcb1f2dc85aac995354c787e5b083ec |
| web/build/_app/immutable/chunks/H3AvsHtO.js | 5614dbf65679bead98478720b54b037772a47b00 |
| web/build/_app/immutable/chunks/MViQ3Ih8.js | 0a42997d416341b2a5f3839e2f33c2c48cb72ec7 |
| web/build/_app/immutable/chunks/vbw9EFQY.js | absent |
| web/build/_app/immutable/entry/app.D7TQYOG7.js | 6c58a6ddb1b8cf66720c950e94d7ef8eea15921f |
| web/build/_app/immutable/entry/app.zCtTAGUf.js | absent |
| web/build/_app/immutable/nodes/0.Cj7voCYw.js | absent |
| web/build/_app/immutable/nodes/0.DIt5Gdhj.js | 40219cae479953c6b406d8daf081a5976ccbf08f |
| web/build/_app/immutable/nodes/2.DkI25E8X.js | absent |
| web/build/_app/immutable/nodes/2.fMruLPly.js | ee1d4098bd1e15df75165d76be17f39ad38e7234 |
| web/build/_app/immutable/nodes/3.BIT1LOzK.js | absent |
| web/build/_app/immutable/nodes/3.KnVBuLFP.js | e5d338118d4f2a4e6f0d194dced74d17734960d8 |
| web/build/_app/immutable/nodes/4.BorZQIvU.js | absent |
| web/build/_app/immutable/nodes/4.C0jIxPLa.js | 853d52715fbe2889a73ae7a5d084b78400451d51 |
| web/build/_app/immutable/nodes/5.CtNR1SBx.js | absent |
| web/build/_app/immutable/nodes/5.D1oP2I0m.js | c10431e90349807cc1633b3ad2570a7d4fe55844 |
| web/build/_app/immutable/nodes/6.BaswH2vS.js | absent |
| web/build/_app/immutable/nodes/6.CFEyDckb.js | ee3d68cae93d5c40ea1d72d15e2a52dde9ea1dbf |
| web/build/_app/version.json | 020cdaec367e79c6f772f80e4137dd01623b0113 |
| web/build/index.html | 34e88db1db43c162ebd77a6400c67122019a90ad |
| web/src/lib/gen/ui_pb.ts | 663e95cb9904d7c79fdb01229c1fac867c994115 |
| web/src/lib/health-view.ts | b27f0d2b6afb6c63ad7c1a067beb8623e2acd8cb |
| web/tests/health-view.test.ts | cb646d5c3b75fc79e9364d09b52153b6479569cc |

## Plan review (2026-12-02)

Verdict approve at head 64b18df02d3d99bb394438b1394cf9bcabd53b4f.

### Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|

### Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|

### Not run

Plan phase: no verification runs.
