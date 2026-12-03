# Clarify

The ask is the `goal` of `.openspec.yaml`, in the requester's words.

## Questions

### Q1: How does codegraph decide that a path is gitignored?

Discovery, both file watchers, route detection and the stale check share `discover.DirFilter`, which needs an answer for one path at a time. The options were the go-git `gitignore` package, a call to the `git` binary, or an own matcher on top of `doublestar`.

**Answer:** Use the `plumbing/format/gitignore` package of `github.com/go-git/go-git/v5`, and import no other go-git package.
