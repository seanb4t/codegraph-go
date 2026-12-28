# Proposal: index Rust declarations in inline modules, and resolve glob imports

Issue: #599, #512

## Why

The Rust extractor skips the body of an inline `mod name { ... }` block. So `codegraph callers` and `codegraph impact` miss each caller in such a block, and most Rust unit tests are in one: `mod tests { use super::*; ... }`. An agent that trusts the output then changes a function without its tests. In a sample of 500 functions of ripgrep 16.0.0, codegraph finds 904 of 2,570 real callers (35%). 1,290 of the callers that it misses are in an inline module.

These blocks usually get their names from a glob import, which the indexer does not follow (#512). So this change does both. A prototype gives these results, scored against rust-analyzer:

| real callers found | today | inline modules only | globs only | both |
|---|---|---|---|---|
| sample of 500 functions of ripgrep, of 2,570 | 904 (35%) | 1,621 (63%) | not measured | 1,740 (68%) |
| each caller pair of ripgrep, of 7,163 | 1,820 (25.4%) | 3,467 (48.4%) | 1,820 (25.4%) | 3,762 (52.5%) |
| each caller pair of serde_json 1.0.157, of 1,366 | 483 (35.4%) | 510 (37.3%) | 505 (37.0%) | 547 (40.0%) |

- The first row counts a caller in a macro at the top level of a file as found when `callers` lists the file. The other rows do not count it.
- No pair of a caller and a callee goes away in either repository, and no node id changes.
- In ripgrep, 14 pairs score as wrong instead of 10. A read of the source shows that the 4 new calls are real. They are in tests that run only on Linux or Windows, and the answer key comes from macOS. One of them reaches the Unix copy of a function where the Windows copy is meant (#604). In serde_json the number stays at 28.
- The store grows from 1,015 to 1,343 KiB in ripgrep and from 376 to 393 KiB in serde_json. The median time of a full index in nine runs goes from 165 to 184 ms in ripgrep, and from 103 to 101 ms in serde_json, which is no real difference.

## What Changes

- Each function, method and type that an inline module of a Rust file declares gets a node, up to 64 modules deep. A path has at most 128 names, a name follows at most 64 `use` declarations in a row, and the paths and globs of one file have a memory limit. `codegraph search`, `callers`, `callees` and `impact` then find it.
- A node gets a new stored field, `module`: the path of the module that the file declares around the declaration, such as `tests` or `a::b`. The qualified name stays as it is at the top level of a file, such as `width_is_one` or `Line.width`. Java works the same way today: the package `com.acme` is no part of the qualified name.
- The module is a part of the id. Two functions with one name in two modules of a file are two nodes with stable ids. The ids of all other declarations do not change.
- The field is for each language. In this change only Rust fills it.
- The rows of `search`, `callers`, `callees`, `impact` and `affected` show the module after the kind: `backslash (function in tests) crates/cli/src/escape.rs:96`. The tables of the MCP tools show the same text in the column Kind. `node` gets a line `**Module:** tests`, and each JSON entry gets a field `module`. A row with no module stays as it is.
- A path or a `use` declaration that goes through an inline module resolves, from the same file and from another file.
- Code in an inline module reads a name as Rust does: its own declarations and imports come first. A declaration around the module needs an import or a path such as `super::helper()`.
- A glob import, such as `use super::*` or `use crate::util::*`, gives the names of its module, in a file and in an inline module. A declaration and a named import come before it. A name that two globs give for two declarations gets no edge.
- A macro at the top level of an inline module has the file as the caller of its calls, as a macro at the top level of a file has today.
- A sync gives the same store as a full index. For that, a sync also looks again at a glob name when a declaration of that name goes away.
- Each Rust repository shows more, because its unit tests are now in the index. In ripgrep there are 501 more nodes, and 19 names that had one declaration now have more. `codegraph search test` prints 135 rows instead of 133. `explore` ranks more symbols: of six questions about ripgrep, four answers name each file that they named before, one answer has another file in place of one, and one answer loses a file.

Out of scope:

- The field `module` in other languages: the package of Java and Kotlin, the namespace of C#, PHP, C++ and TypeScript, and the module of Ruby. It changes ids or rows in each repository of these languages, so it needs measurements of its own (#608).
- The tests that `affected` lists and the note on covering tests in `explore` (#590). Both know a test only by the name of a Go test file, so `affected` lists no Rust test before or after this change. A Rust unit test is in the file of the code that it tests, so #590 needs a rule that is not the file name.
- The type of a call result whose function returns an imported type (#598). In ripgrep that would find 147 more pairs, 104 of them in inline modules.
- A set for the `#[cfg]` copies of a declaration (#604). A call to a function in one of two inline modules with one path reaches one copy, as a call to one of two such functions does today.
- A path through a re-export of another file, also when a glob names the module that re-exports (#513). A path through an import of an inline module of the same file does resolve, because the lookup that gives `use super::*` the imports of the file finds it too.
- A local with the name of a function of the file (#592), a typed closure parameter (#593), and the other open cases of names in a function body (#579, #582). In ripgrep, a rule that lets a local hide a function of the file takes 25 pairs away, and all 25 are right. So #592 gives no measured wrong edge in the new nodes.
- Items and `use` declarations in a function body. They stay out of the index, also inside an inline module.
- A node for a module, and a query by the name of a module. `codegraph node tests` and `codegraph node tests::backslash` still find nothing.
- The graph UI. It shows no module.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `graph-index`: new requirements for the node of a declaration in an inline Rust module, for the module that a node holds, for the paths that reach such a declaration, for the names that its code can use, for the names that a glob import gives, for the caller of a macro at the top level of an inline module, and for the sync of these. Four requirements change: the parts of a node id, the imports that the indexer does not follow, the scope of a bare Rust name, and the set node of overloads.
- `graph-queries`: new requirements for the module in the rows and in `node`. The requirement on the output of a name with one definition gets an exception for a row with a module.

## Impact

- `internal/schema/graph.proto`: the new field `module` of `Node`. `internal/schema/extractor_revision_gen.go`: the indexer revision grows, so the first sync rebuilds each store one time.
- `internal/indexer/mainstream/rustextract`: the names of one file become one scope for each module. The extractor reads the types, the `impl` blocks, the functions and the macros of each scope.
- `internal/indexer/goextract`: `FileResult` gets the names that a glob of another file can give.
- `internal/indexer/symbols`, `internal/indexer/resolve`, `internal/indexer`: the module key of a declaration comes from its file and its module, the lookup of a glob name, the choice among repeats, the grouping of overload sets, and the sync rules.
- `internal/query`, `internal/cli`: the rows, the tables, `node` and the JSON output.
- `internal/mcp/resources`, `.claude/skills/codegraph/SKILL.md`: one explanation of the row form.
- `internal/indexer/capability/matrix.go`, `docs/LANGUAGE-CAPABILITY-MATRIX.md`: the Rust rows.
- `corpora/observations.json`: no change, because no locked corpus has a Rust file.
- No new dependency. A reader of the text rows that matches `(function)` does not match a row with a module.
