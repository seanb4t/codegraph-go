# Proposal: callers, impact and affected follow only stored calls

Issue: #583

## Why

For a method, `callers`, `impact` and `affected` also follow the callers of another type's method of the same name, when the two types share an interface. Such a caller calls another concrete type and cannot reach the method in the question. In pebble the rule adds 6,206 wrong callers and 15 right ones, and `callers` disagrees with `node` about the same method.

## What Changes

- `callers` lists only the callers with a stored call of the method. In the example of the issue, `callers Reset` lists two rows and not four.
- `impact` walks only stored calls, at each step. Its node count and its edge count go down with it.
- `affected` walks only stored calls. It lists fewer wrong tests, and it also misses some tests that reach the changed file only through an interface value. The design holds the numbers.
- The MCP tools `codegraph_callers` and `codegraph_impact` and the pages of the graph UI give the same shorter answers, because they use the same queries. No output shape changes.
- The spec text that keeps the output of a name with one definition byte for byte gets a second exception, for `impact`.
- The capability document, the help of `affected`, the MCP reference texts of `callers` and `impact`, the README and the agent skill say that a call through an interface value is no caller of an implementation.

Out of scope:

- The storage of the methods of an interface and of the calls through it.
- The `implements` edges and their use in `explore`.
- The receivers whose type the Go index does not know. The 15 right callers of pebble come from them, and not from an interface.
- A change of the indexer. No index is rebuilt.
- The size of an `explore` answer (#584), the Rust calls in macro arguments (#478) and the benchmark (#473).

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `graph-queries`: new requirements say which calls `callers`, `impact` and `affected` follow, and what a call through an interface value gives. The requirement for a name with one definition names the exception for `impact`.

## Impact

- `internal/query/traverse.go`: the rule and its three uses go away.
- `internal/query/detail.go` and `internal/query/seeding.go`: they call a helper that returns one value less.
- `internal/cli/affected.go` and `docs/CLI-REFERENCE.md`: the help text.
- `internal/mcp/resources/callers.md`, `internal/mcp/resources/impact.md` and their two wire transcripts.
- `.claude/skills/codegraph/SKILL.md`, which ships in the binary.
- `docs/LANGUAGE-CAPABILITY-MATRIX.md`, `docs/AGENT-CAPABILITIES.md`, `README.md`, and comments in `internal/indexer/capability/matrix.go`.
- No golden file of `testdata/golden`, no case of `testdata/semantic` and no call transcript changes.
