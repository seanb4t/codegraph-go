# Proposal
Issue: #473

## Why

The repository claims that codegraph answers code questions better than a text search, and it has no measurement of that. `docs/BENCHMARKS.md` measures codegraph alone. A pilot shows large differences in both directions: codegraph is much more precise and its answers are much shorter, and it misses callers that `rg` finds. Maintainers need numbers that they can repeat, with a written method, to publish either result.

## What Changes

- Add the task `bench:compare`. It asks codegraph, `rg` and ast-grep the same questions about three pinned repositories: pebble (Go), ripgrep (Rust) and the main source files of Cassandra (Java).
- Score each answer against a key that compiler-based indexers make on each run. The key never comes from codegraph and is not committed.
- Ask two questions: who calls function X, and where is function X defined.
- Report precision, recall, output size in o200k tokens and in bytes, and latency for each tool. Report the index time and the fixed token cost of the MCP tools apart.
- Run the comparison in the weekly publish job as a report that gates nothing.
- Document the method, the scoring rules, the known biases and the results in `docs/BENCHMARKS.md`, whether or not codegraph wins.

Out of scope:

- A test where a model does work with each tool. It is a later issue, and it also takes the "how does Y work" questions.
- Questions about text, such as a log message, because the correct answer is the output of `rg` itself.
- A gate on any number of the comparison.
- Fixes for the callers that codegraph misses. #598 and #599 hold two causes in Rust.
- The existing publish benchmark, its corpora and its metrics.

## Capabilities

### New Capabilities

- `search-comparison`: A repeatable comparison of codegraph with text and syntax search, scored against an independent answer key, with the cost of each answer.

### Modified Capabilities

None.

## Impact

- New code in `tools/bench/compare`, and a new package for the clone helpers that the publish benchmark has today.
- `tools/semantic-eval` exports the function that prints a SCIP index.
- Development tools: `rg`, ast-grep, rust-analyzer and a Rust toolchain get pins in a tool file of the comparison, so a normal `mise install` does not install them.
- One new Go module, a tokenizer. Only the comparison imports it, so the released binary does not change.
- `Taskfile.yml`, `.github/workflows/bench.yml` and `docs/BENCHMARKS.md`.
- No change of the CLI output, the MCP output or the index format.
