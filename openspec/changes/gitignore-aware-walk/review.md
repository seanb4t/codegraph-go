---
verdict: approve
phase: plan
reviewed_at: 2026-12-02T15:23:11+00:00
head: 64b18df02d3d99bb394438b1394cf9bcabd53b4f
round: 2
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
| Find and fix why codegraph is slow in mu-portal | goal | A walk skips the paths that git ignore rules exclude; The stale check considers only files that a walk indexes (QRY-09, SYNC-02); The watchers ignore the paths a walk skips |
| A walk under an index root skips each path that the repository's git ignore rules exclude: the `.gitignore` files of the root and its subdirectories, `.git/info/exclude`, and the user's global excludes file (`core.excludesFile`). One filter, `discover.DirFilter`, applies these rules, so discovery, both file watchers, route detection and the stale check skip the same paths. | what-changes | A walk skips the paths that git ignore rules exclude; The watchers ignore the paths a walk skips; The stale check considers only files that a walk indexes (QRY-09, SYNC-02) |
| The stale check uses the same filter as discovery and looks only at files whose extension a registered language claims. A change to a build artifact, an ignored file or an unsupported file no longer marks the index stale. | what-changes | The stale check considers only files that a walk indexes (QRY-09, SYNC-02) |
| Discovery records each path that an ignore rule prunes as an excluded file. The record has the new reason `EXCLUSION_REASON_GITIGNORED`, so the coverage view shows why the path is not indexed. | what-changes | An ignored path is recorded as excluded |
| The first sync after the upgrade removes ignored files that an earlier index stored, through the existing deleted-file path. No rebuild is needed. | what-changes | A sync removes files that became ignored |
| A directory that is not inside a git work tree has no ignore rules beyond the existing name rules, and its behavior does not change. | what-changes | A root outside a git work tree applies only the name rules; A walk skips directories by name (INDX-01) |
| The module `github.com/go-git/go-git/v5` joins `go.mod`. The binary imports only its `plumbing/format/gitignore` package. | what-changes | none |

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
| R-1 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["proposal.md","What Changes"],"The module `github.com/go-git/go-git/v5` joins `go.mod`. The binary imports only its `plumbing/format/gitignore` package."] | fixed | 64b18df02d3d99bb394438b1394cf9bcabd53b4f | 1 |  | severity? suggestion 0.65 | The What Changes item that adds go-git to go.mod and limits the binary to its gitignore package has no requirement in the delta spec. Only D1 and task 1.1 carry it. |
| R-2 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D4: Record an ignored path as excluded with a new reason"],"A pruned directory gets one record, and an ignored file gets one record, as the existing reasons do."] | fixed | 64b18df02d3d99bb394438b1394cf9bcabd53b4f | 1 |  | severity? blocker 0.62 | D4 gives one reason to both an ignored directory and an ignored file 'as the existing reasons do', but the coverage code tells a directory record from a file record by its reason alone, so each gitignored directory counts as one discovered file and the web view cannot tell the two apart. |
| R-3 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D6: Watchers reload rules when an ignore file changes"],"A watcher can see an event for a `.gitignore` file or for the `info/exclude` file."] | fixed | 64b18df02d3d99bb394438b1394cf9bcabd53b4f | 1 |  |  | pap-2: D6 says that a watcher can see an event for `info/exclude`. At head, the fsnotify backend never watches `.git`, and the darwin `relevant` drops every path under `.git`. So an edit to `info/exclude` leaves the watcher with stale rules, and it starts syncs for paths that the walk now skips.; ped-5: D6 reloads rules on an info/exclude event, but both watchers drop every path under .git through the name rule before any handler, and a .gitignore above an index root below the work tree root lies outside the watched tree. |
| R-4 | 1 | 1 | should-fix | deviates-design | wrong-behaviour | ["path","internal/uiproto/uiv1/ui.proto",1174] | fixed | 64b18df02d3d99bb394438b1394cf9bcabd53b4f | 1 |  |  | The coverage invariant discovered == indexed + extraction_failed + file-level excluded classifies records by reason alone, and one GITIGNORED reason covers both a pruned directory and a file, so no task keeps the count right. |
| R-5 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","Invariants"],"I3: Each path that an ignore rule prunes has exactly one excluded record with the `gitignored` reason"] | fixed | 64b18df02d3d99bb394438b1394cf9bcabd53b4f | 1 |  |  | I3 and the file branch of SkipFile are tested only with an ignored directory; no test records an ignored file, or checks that a dir-only pattern such as build/ keeps a regular file named build. |
| R-6 | 1 | 1 | should-fix | deviates-design | wrong-behaviour | ["artifact",["tasks.md","3. Discovery records and sync"],"Count a `gitignored` record as a directory prune only when it names a directory."] | fixed | 64b18df02d3d99bb394438b1394cf9bcabd53b4f | 1 |  | scope? in-change 0.80 | Task 3.3 counts a gitignored record as a directory prune only when it names a directory, but the UI receives only per-reason counts, so health-view.ts cannot tell a directory record from a file record. |
| R-7 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["specs/source-discovery/spec.md","Scenario: A query does not visit ignored files"],"**THEN** `codegraph explore` and `codegraph status` read no directory entry under `target/`"] | fixed | 64b18df02d3d99bb394438b1394cf9bcabd53b4f | 1 |  |  | The scenario says the stale check reads no directory entry under target/, but task 4.1 asserts only which files get stat'ed, which a walk that reads target/ and drops each file through SkipFile also passes. |
| R-8 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["design.md","D5: The stale check walks with DirFilter and the language registry"],"It then does what discovery does for the same path, except the build-tag and size checks, which need no extra file reads to skip."] | fixed | 64b18df02d3d99bb394438b1394cf9bcabd53b4f | 1 |  |  | D5 has the stale walk stat every claimed file, build-tag and oversize files included, yet the I1 test asserts it stats exactly what Discover returns; the fixture holds no such file, so the edge where the two sets differ is never run. |
| R-9 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["tasks.md","4. Stale check and watchers"],"Add a test per backend with `target/` ignored. A write to `target/debug/build/out.rs` produces no batch, and a write to `src/lib.rs` produces one."] | fixed | 64b18df02d3d99bb394438b1394cf9bcabd53b4f | 1 |  |  | Task 4.2 tests the watchers only with rules fixed before Open; no test edits a .gitignore while the watcher runs, so the reload of D6 and the drop of cached subdirectory rules are untested. |
| R-10 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["path","internal/watch/watcher_fsnotify.go",162] | fixed | 64b18df02d3d99bb394438b1394cf9bcabd53b4f | 1 |  |  | On fsnotify the event for the ignored directory itself goes through SkipFile with isDir false, which a dir-only pattern like target/ does not match, so a first build or cargo clean starts a sync; the 4.2 test can pre-create target/ and miss it. |
| R-11 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D3: Global and repository exclude files"],"There, `info/exclude` comes from the common directory that the `commondir` file of that git directory names."] | fixed | 64b18df02d3d99bb394438b1394cf9bcabd53b4f | 1 |  |  | D3 reads info/exclude from the common directory when .git is a file in a linked worktree, but task 2.1 adds rows per scenario only, so the .git-file lookup and the commondir path have no test. |
| R-12 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D3: Global and repository exclude files"],"If neither names `core.excludesFile`, the filter reads `$XDG_CONFIG_HOME/git/ignore`, or `~/.config/git/ignore` when `XDG_CONFIG_HOME` is unset"] | fixed | 64b18df02d3d99bb394438b1394cf9bcabd53b4f | 1 |  |  | D3's own fallback to $XDG_CONFIG_HOME/git/ignore or ~/.config/git/ignore, git's default global excludes when core.excludesFile is unset, has no test; the only global row names core.excludesFile. |
| R-13 | 1 | 1 | should-fix | in-change | drift | ["artifact",["design.md","D5: The stale check walks with DirFilter and the language registry"],"It calls `d.Info()` only for a file whose extension `extract.ByExt` claims."] | fixed | 64b18df02d3d99bb394438b1394cf9bcabd53b4f | 1 |  |  | The stale walk re-implements discovery's extension rule (lowercased ext, extract.ByExt) in newestSourceMtime. A second copy of 'which files are source' can drift from DiscoverAll; only a test guards it. |
| R-14 | 1 | 1 | should-fix | in-change | drift | ["artifact",["design.md","D2: DirFilter owns a lazy, per-directory rule cache"],"the nearest directory at or above root that holds a `.git` entry"] | fixed | 64b18df02d3d99bb394438b1394cf9bcabd53b4f | 1 |  | severity? suggestion 0.77 | D2's lookup of the nearest .git at or above the root repeats the upward .git stat loop of ResolveIndex, which already tells a .git file (linked worktree) from a directory. The design names no shared helper. |
| R-15 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","Reuse"],"The git directory lookup for a linked worktree follows the `.git` file and `gitdir` handling in `internal/gitmeta/worktree.go`."] | fixed | 64b18df02d3d99bb394438b1394cf9bcabd53b4f | 1 |  |  | Reuse points the linked-worktree lookup at `internal/gitmeta/worktree.go`, but that file runs the `git` binary and parses no `.git` file and no `commondir` file. Following it would call `git`, which the proposal puts out of scope. |
| R-16 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","Risks / Trade-offs"],"The sync already has a path for a change over that limit. The migration plan states it."] | fixed | 64b18df02d3d99bb394438b1394cf9bcabd53b4f | 1 |  | severity? should-fix 0.76 | The MaxChanged risk says that the migration plan states the over-limit path, but the Migration Plan does not mention it and no task names it. At head, MaxChanged is set only by the worktree seed in wtindex, not by `codegraph sync` or the daemon. |
| R-17 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","D3: Global and repository exclude files"],"the system and global excludes that `gitignore.LoadSystemPatterns` and `gitignore.LoadGlobalPatterns` read"] | fixed | 64b18df02d3d99bb394438b1394cf9bcabd53b4f | 1 |  | severity? should-fix 0.84 | D3 calls `gitignore.LoadSystemPatterns` and `gitignore.LoadGlobalPatterns`, which take a billy.Filesystem. So the filter needs a billy OS file system as well. This contradicts the proposal's 'imports only' statement and weakens D2's reason for rejecting ReadPatterns. |
| R-18 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","Reuse"],"follows the `.git` file and `gitdir` handling in `internal/gitmeta/worktree.go`"] | fixed | 64b18df02d3d99bb394438b1394cf9bcabd53b4f | 1 |  | severity? should-fix 0.80 | The Reuse row says the linked-worktree git directory lookup follows the '.git file and gitdir handling' of gitmeta/worktree.go. That file shells out to the git binary and never parses a .git file or a commondir file. D3 needs hand-written parsing that the Reuse row does not own, and the proposal puts the git binary out of scope. |
