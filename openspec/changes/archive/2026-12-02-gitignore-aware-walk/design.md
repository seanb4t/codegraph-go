# Design

## Context

See proposal.md for the problem. The current state that shapes the approach:

- `discover.DirFilter` (`internal/indexer/discover/dirfilter.go`) is the prune authority for discovery, both watcher backends and the C# manifest scan in `internal/indexer/routes_detect.go`. It applies the name rule of `indexdir.SkipDirName` and the index-path rule of `indexdir.Filter`.
- `newestSourceMtime` (`internal/query/status.go`) does not use `DirFilter`. It repeats the name rule and calls `d.Info()` on every file it reaches, whatever its extension. When `.codegraph/.sync-pending` is absent, `computeStale` calls it on each `explore` and `status`.
- `DiscoverAll` (`internal/indexer/discover/discoverexclusion.go`) records a pruned directory as an excluded entry. It does this only for a directory that `dirExclusionReason` names a reason for. A sync treats a stored file that discovery no longer returns as deleted.
- The coverage summary tells a directory record from a file record by its reason alone, through `schema.IsDirectoryExclusion` (`internal/schema/exclusion.go`). The UI receives only a count per reason.
- The watchers keep one `DirFilter` for their whole life. `relevant` in `internal/watch/watcher_darwin.go` checks the event path and each directory on the way with `SkipDir` and `SkipFile`. The fsnotify loop checks an event path with `SkipFile` only. Both drop every path under `.git` through the name rule.
- `ResolveIndex` (`internal/query/resolve.go`) already finds the nearest `.git` entry at or above a directory, and tells a `.git` file from a `.git` directory.

## Goals / Non-Goals

**Goals:**

- One ignore-aware filter that every walk and every watcher event uses.
- A stale check that costs one `readdir` per visited directory and one `lstat` per candidate source file, and nothing under a skipped directory.

**Non-Goals:**

- Exact parity with `git status` for every git configuration. The rule set is the one in the spec. The gaps are under Not covered.
- A persistent cache of ignore rules across processes.

## Decisions

### D1: Match with the go-git gitignore package

Use `github.com/go-git/go-git/v5/plumbing/format/gitignore`: `ParsePattern(line, domain)` for each line of an ignore file and `NewMatcher(patterns).Match(pathParts, isDir)` for a decision. The package gives git's rules for anchoring, `**`, directory-only patterns and negation, with the last matching pattern deciding. Before it parses a line, the filter strips a trailing carriage return, as git does for a file with CRLF line ends.

Alternatives: the `git` binary (`git check-ignore --stdin`) gives exact semantics, but it adds a runtime dependency and a subprocess, and a watcher needs a per-event answer. An own matcher on `doublestar` adds no module, but it reimplements gitignore rules by hand. The requester chose go-git (clarify.md, Q1).

### D2: DirFilter owns a lazy, per-directory rule cache

`NewDirFilter(root)` finds the git work tree of root with a new helper in `internal/indexdir`. The helper returns the nearest directory at or above root that holds a `.git` entry, and whether that entry is a file. `ResolveIndex` calls the same helper in place of its own `.git` stat, so the lookup has one copy. When there is no work tree, the filter keeps today's behavior.

When there is a work tree, the filter loads rules lazily. The rules of a directory are the rules of its parent plus the patterns of its own `.gitignore`. The filter parses those patterns with that directory as the domain. The work tree root starts with the global patterns and `info/exclude` (D3). A map from directory to pattern slice, guarded by a mutex, caches each result. Directories between the work tree root and the index root load their `.gitignore` files, so a rule above the index root applies.

Those rules can match the index root itself. Then the filter drops the rules of each directory above the index root, the global patterns and the `info/exclude` patterns. It keeps only the `.gitignore` files at and below the index root. Without this, every path under an ignored index root matches through its ancestor, and the index is empty.

`SkipDir(path)` returns true for the name rule, the index rule, or a match with `isDir = true` against the rules of the parent directory. `SkipFile(path)` keeps the index rule and adds a match with `isDir = false` against the rules of the file's directory. `SkipFile` applies no name rule, as before.

A walk asks only about paths whose ancestors it did not prune, so a file under an ignored directory needs no second check. `relevant` already checks each directory on the way for watcher events.

Alternative: `gitignore.ReadPatterns`, which reads every `.gitignore` in one recursive pass. It walks the tree a second time, so the filter reads `.gitignore` files with `os` as the walk reaches them.

### D3: Global and repository exclude files

The work tree root's rules start with the patterns of the global excludes file. Git uses one value of `core.excludesFile`, and the last file that sets it wins. So the filter reads the key from `~/.gitconfig`, and from `/etc/gitconfig` only when the first file does not set it. It reads the key with the config decoder of go-git, `plumbing/format/config`, and expands a leading `~/`. If neither file sets the key, the filter reads `$XDG_CONFIG_HOME/git/ignore`, or `~/.config/git/ignore` when `XDG_CONFIG_HOME` is unset, which is git's default. The loaders `gitignore.LoadGlobalPatterns` and `gitignore.LoadSystemPatterns` are not used. They return nothing both for an unset key and for a missing file, so they cannot tell when to fall back to the default file. They also load both files, where git uses one value. Then it reads `info/exclude` from the git directory.

In a linked worktree, `.git` is a file whose `gitdir:` line names the git directory. There, `info/exclude` comes from the common directory that the `commondir` file of that git directory names, relative to the git directory. `gitignore.go` parses both files itself, with `os`. It runs no `git` command.

An exclude file that cannot be read adds no patterns and is not an error. A missing file is the common case.

### D4: Two new exclusion reasons, one for a directory and one for a file

Add `EXCLUSION_REASON_DIR_GITIGNORED = 6` and `EXCLUSION_REASON_GITIGNORED = 7` to `ExclusionReason` in `internal/schema/graph.proto` and `internal/uiproto/uiv1/ui.proto`. A pruned directory gets one `DIR_GITIGNORED` record, and an ignored file gets one `GITIGNORED` record. Two values keep the rule that the reason alone tells a directory record from a file record. `schema.IsDirectoryExclusion` returns true for `DIR_GITIGNORED` and false for `GITIGNORED`, so the coverage count `discovered == indexed + extraction_failed + file-level excluded` stays true.

`DirFilter` gets a method that tells why it skipped a path. With it, `dirExclusionReason` and the file branch of `DiscoverAll` name the reason without a second match. The web UI adds the labels "Directory ignored by git (pruned)" and "Ignored by git" to `REASON_LABELS`, and adds `EXCLUSION_REASON_DIR_GITIGNORED` to `DIRECTORY_REASON_KEYS`. The coverage map `excluded_by_reason` of the UI API gains a key for each reason that has a record.

`TestDirExclusionReasonAgreesWithShouldSkipDir` keeps checking the name rule. `TestIsDirectoryExclusionCoversTheClosedEnum` gets both new values.

### D5: The stale check walks with DirFilter and one source predicate

`discover` exports one predicate that maps a file name to the language that claims its extension. `DiscoverAll` and `newestSourceMtime` both call it, so the rule that says which files are source has one copy.

`newestSourceMtime` builds a `discover.DirFilter` for the root and prunes with `SkipDir` and `SkipFile`. It calls `d.Info()` only for a file that the predicate claims. It does not apply the build-tag and size checks, because each needs more reads than the stat it saves. So the stale walk stats each file that `DiscoverAll` returns. It also stats each file that `DiscoverAll` records with the reason `BUILD_TAG` or `SIZE_LIMIT`, and no other file.

`internal/query` can import `internal/indexer/discover`. The test-only cycle that moved index path code into `internal/indexdir` comes from indexer tests that import query, not from this direction. The import is checked with `go vet ./...` and `go test ./internal/query/...` in the same task.

### D6: Watchers reload rules when a .gitignore changes, and treat a directory event as a directory

A watcher can see an event for a `.gitignore` file inside the watched tree. Then it drops the cached rules of that directory and of each directory below it. The event still starts a sync, which builds a fresh filter for discovery.

The fsnotify loop asks `SkipDir` for an event path that it watches as a directory, or that `os.Lstat` reports as a directory. It asks `SkipFile` for any other path. Then a `Create` of `target/` matches a directory-only pattern such as `target/`. A path that is gone and that the loop never watched gets `SkipFile`, and it is also skipped when the ignore rules match it as a directory. An ignored `target/` is never watched, so the `Remove` from `cargo clean` needs this rule. The `Create` of a `target/` that is removed before the loop handles the event needs it too. Name rules do not apply to a gone path, so the removal of an indexed file such as `.eslintrc.js` still starts a sync.

An edit to `info/exclude` reaches no watcher, because the name rule drops `.git` paths. An edit to a `.gitignore` above the index root is outside the watched tree. They are under Not covered.

## Risks / Trade-offs

- [In-repo fixtures pick up the ignore rules of this repository. A fixture under `testdata/` is in the codegraph-go work tree. Its `*.out` or `*.test` files become ignored.] → The task that adds the filter runs the full golden and behavioral suites. A fixture that needs such a file moves into a `t.TempDir()` tree or gets a negation in its own `.gitignore`.
- [A test that walks a tree with a `.git` reads the real `~/.gitconfig` and `/etc/gitconfig` excludes. Its result can then differ between a laptop and CI.] → `TestMain` of each package that walks sets `HOME` and `XDG_CONFIG_HOME` to temporary directories. `/etc/gitconfig` stays a known gap of the test setup.
- [A user gitignores generated code on purpose and wants it in the graph.] → The proposal puts an opt-out out of scope. The gitignored exclusion records make the reason visible in the coverage view, and a follow-up issue tracks the need.
- [A malformed pattern line.] → `ParsePattern` accepts any line. A pattern that matches nothing is harmless.
- [A new module in the supply chain.] → go-git is a widely used, maintained module. The binary links its `gitignore` and `config` packages and the go-billy packages that `gitignore` imports. The license notice is added in the same task. Version v5.19.4 of go-git requires newer `golang.org/x` modules, so minimal version selection raises them too.

## Migration Plan

No step for users. After the upgrade, the next `codegraph sync`, or the next sync of the daemon, removes ignored files from an existing index. `codegraph sync` and the daemon set no `MaxChanged` limit, so a large removal goes through the normal deleted-file path. Only the seed of a worktree index sets that limit, and over it the seed reports `ReasonTooManyChanges` as it does today. A user who wants an immediate clean index runs `codegraph index --force`. Rollback is a downgrade: the older binary indexes the ignored files again on its next sync. An index with gitignored records opens in an older binary, which shows each unknown enum value as its number.

## Requirement map

| Requirement | Decision |
|---|---|
| A walk skips directories by name (INDX-01) | D2 |
| A walk skips the paths that git ignore rules exclude | D1, D2, D3 |
| A root outside a git work tree applies only the name rules | D2 |
| An ignored path is recorded as excluded | D4 |
| The coverage count treats an ignored directory as a pruned directory | D4 |
| A sync removes files that became ignored | D2, D4 |
| The watchers ignore the paths a walk skips | D2, D6 |
| The stale check considers only files that a walk indexes (QRY-09, SYNC-02) | D5 |

## Reuse

- The ignore matcher is the gitignore package of the go-git v5 module, a new require in `go.mod`.
- The rule cache extends `internal/indexer/discover/dirfilter.go` and sits in `internal/indexer/discover/gitignore.go` (new), with tests in `internal/indexer/discover/gitignore_test.go` (new). The parsing of the `.git` file and the `commondir` file is new code in that file.
- The work tree lookup moves out of `internal/query/resolve.go` into `internal/indexdir/worktree.go` (new), which both callers use.
- The exclusion reasons follow the existing values in `internal/schema/graph.proto` and `internal/uiproto/uiv1/ui.proto`, the directory test in `internal/schema/exclusion.go`, and the reason mapping in `internal/indexer/discover/discoverexclusion.go`.
- The source predicate comes out of `internal/indexer/discover/discoverexclusion.go`, and `internal/query/status.go` calls it.
- The watcher changes follow the event filtering in `internal/watch/watcher_darwin.go` and `internal/watch/watcher_fsnotify.go`.
- The UI labels follow the reason labels in `web/src/lib/health-view.ts`.

## Invariants

- I1: The stale walk stats exactly the files that `DiscoverAll` returns plus the files it records with the reason `BUILD_TAG` or `SIZE_LIMIT`. Enforced: `internal/query/status.go`. Test: `TestStaleWalkVisitsOnlyDiscoveredFiles` in `internal/query/status_staleness_test.go`, over a tree with ignored, unsupported, build-tag, oversized and source files. It asserts that this set is not empty.
- I2: The stale walk reads no directory under a skipped directory. Enforced: `internal/query/status.go`. Test: `TestStaleWalkDoesNotReadIgnoredDir` in `internal/query/status_staleness_test.go`, which makes the ignored directory unreadable and asserts that the walk returns no error.
- I3: A root outside a git work tree gives the same discovery result as before this change. Enforced: `internal/indexer/discover/gitignore.go`. Test: `TestNoWorkTreeAppliesNameRulesOnly` in `internal/indexer/discover/gitignore_test.go`.
- I4: Each path that an ignore rule prunes has exactly one excluded record. A directory gets `DIR_GITIGNORED` and a file gets `GITIGNORED`. No path under a pruned directory has a record. Enforced: `internal/indexer/discover/discoverexclusion.go`. Test: `TestGitignoredPathsGetOneRecord` in `internal/indexer/discover/discoverexclusion_test.go`.
- I5: The coverage count `discovered == indexed + extraction_failed + file-level excluded` holds with gitignored records. Enforced: `internal/schema/exclusion.go`. Test: `TestCoverageCountsGitignoredRecords` in `internal/query/coverage_test.go`.
- I6: An unreadable or missing exclude file adds no patterns and no error. Enforced: `internal/indexer/discover/gitignore.go`. Test: a row of `TestGitignoreRules` in `internal/indexer/discover/gitignore_test.go` with an `info/exclude` of mode `0o000`.

## Not covered

- `core.excludesFile` set only in `$XDG_CONFIG_HOME/git/config`, in a repository's own `.git/config`, or through an `include` directive. go-git's loaders read `~/.gitconfig` and `/etc/gitconfig` only, and parsing more git configuration files by hand is outside this change.
- A tracked file that an ignore pattern matches. Git keeps tracking such a file, but the filter reads rules, not the git index, so it skips the file.
- A `.gitignore` inside a git submodule or a nested repository. The filter finds one work tree, at or above the index root, and does not stop at a nested `.git`.
- An edit to `info/exclude`, or to a `.gitignore` above the index root, while the daemon runs. No watcher sees it. The next sync of another change applies it to discovery, and the watcher applies it after a restart.
- On Linux, a directory that an edit to `.gitignore` un-ignores gets no fsnotify watch until the daemon restarts. The next sync still indexes it, because discovery builds a fresh filter.
- Case-insensitive matching on APFS. git matches patterns case-sensitively unless `core.ignoreCase` is set, and the filter always matches case-sensitively.
