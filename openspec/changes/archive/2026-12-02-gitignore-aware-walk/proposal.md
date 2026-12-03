# Proposal: Honor .gitignore in discovery, the watchers and the stale check

Issue: #400

## Why

Codegraph skips only directories named `vendor` or whose name starts with a dot. It does not read `.gitignore`. One Rust workspace has a gitignored `target/` of 1.6 million files. There, each `explore` and `status` call takes about 12 seconds, because the stale check walks and stats every file in the tree. The index also holds build output: 761 of 1,226 indexed files came from `target/`. Each build then marks the index stale, because the stale check looks at every file, not only source files.

## What Changes

- A walk under an index root skips each path that the repository's git ignore rules exclude: the `.gitignore` files of the root and its subdirectories, `.git/info/exclude`, and the user's global excludes file (`core.excludesFile`). One filter, `discover.DirFilter`, applies these rules, so discovery, both file watchers, route detection and the stale check skip the same paths.
- The stale check uses the same filter as discovery and looks only at files whose extension a registered language claims. A change to a build artifact, an ignored file or an unsupported file no longer marks the index stale.
- Discovery records each path that an ignore rule prunes as an excluded entry. An ignored directory gets the new reason `EXCLUSION_REASON_DIR_GITIGNORED`, and an ignored file gets `EXCLUSION_REASON_GITIGNORED`. The coverage view then shows why the path is not indexed, and its file counts stay correct.
- The first sync after the upgrade removes ignored files that an earlier index stored, through the existing deleted-file path. No rebuild is needed.
- A directory that is not inside a git work tree has no ignore rules beyond the existing name rules, and its behavior does not change.

## Capabilities

### New Capabilities

- `source-discovery`: Which files a walk under an index root visits, indexes and records as excluded, and which files the stale check compares to the last sync.

### Modified Capabilities

None.

## Impact

- Code: `internal/indexer/discover` (`DirFilter`, `DiscoverAll`, exclusion reasons), `internal/query/status.go` (`newestSourceMtime`, `computeStale`), `internal/watch` (both backends through `DirFilter`), `internal/indexer/routes_detect.go`.
- Schema: two new values in `ExclusionReason` in `internal/schema/graph.proto` and `internal/uiproto/uiv1/ui.proto`, with regenerated Go and TypeScript code. The web UI shows the new reason.
- Output: `files`, `status` counts and `explore` results no longer include ignored files. This is a behavior change on a compatibility surface. Frozen goldens over fixtures that contain no ignored files do not change.
- Dependencies: the module `github.com/go-git/go-git/v5` joins `go.mod`. The binary imports its `plumbing/format/gitignore` and `plumbing/format/config` packages. `github.com/go-git/go-billy/v5` comes in as an indirect dependency, and go-git raises several `golang.org/x` modules to the versions it requires. The SBOM and the license notices pick them up through the existing release pipeline.

## Out of scope

- A codegraph-specific ignore file such as `.codegraphignore`, or a configuration that indexes ignored files on purpose. If a user needs generated code that git ignores in the index, file a follow-up issue.
- Calling the `git` binary. Rules are read and matched in Go.
- Making the stale check cheaper beyond the filter, such as caching directory mtimes or letting the daemon own staleness.
- Native Windows paths.
