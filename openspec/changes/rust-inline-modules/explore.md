---
name: rust-inline-modules
mode: full
status: adopted
recall: done
---
# Exploration: rust-inline-modules

## Problem

Question: How does the index hold the Rust declarations of an inline `mod name { ... }` block, and how does a name that a glob import brings in resolve, so that the callers in these blocks are found and no wrong edge is added?

Why: An agent that asks for the callers of a Rust function does not see the callers in an inline module. Most of these are unit tests. In a sample of 500 ripgrep functions, 1,290 of the 1,670 missed callers are in an inline module.

If nothing is done: `callers` and `impact` find 904 of 2,570 real callers in that sample (35%), and no test function in a `mod tests` block can be found by name.

- K1: The ids and the qualified names of declarations at the top level of a file stay as they are.
- K2: A miss is better than a guess. A name that the rules do not settle gets no edge.
- K3: A sync gives the same store as a new index.
- K4: Which tests `affected` and `explore` know stays with #590. The rows can change, because #601 is merged (`60e47345`).
- K5: #513, #579, #582, #592, #593 and #598 stay separate issues.

## Parts

- The declarations of an inline module and their stored names
- The names that code in an inline module can use: its own items, `self`, `super`, `crate`, its `use` declarations
- Glob imports, inside one file and across files
- The sync rules for both
- The effects on `search`, `callers`, `affected` and `explore`

## Facts

| id | fact | source |
|---|---|---|
| F1 | The Rust extractor skips the body of an inline module, so its declarations, calls and types are not in the index. | `internal/indexer/mainstream/rustextract/rustextract.go` |
| F2 | The spec says that an import through an inline module and a glob import give no edge. | `openspec/specs/graph-index/spec.md`, "A Rust import that the indexer does not follow gives no edge" |
| F3 | The id of a node is a hash of its kind, qualified name, file path and signature. Two declarations with equal parts get a number by their order in the source. | `internal/indexer/nodeid` |
| F4 | The second pass finds a declaration by module key and bare name. Each file has one module key today. | `internal/indexer/symbols/builder.go`, `internal/indexer/symbols/view.go` |
| F5 | Overload sets group functions by file and bare name, so two modules of one file with one function name would share a set. | `internal/indexer/symbols/hierarchy.go` |
| F6 | With a prototype, the share of real callers found in ripgrep goes from 25.4% to 48.4% with #599 alone, stays at 25.4% with #512 alone, and goes to 52.5% with both. In serde_json it goes from 35.4% to 37.3%, 37.0% and 40.0%. | prototype, scored against rust-analyzer 0.3.3162 on every caller pair of ripgrep 16.0.0 and serde_json 1.0.157 |
| F7 | The 500-function sample of #599 goes from 904 to 1,621 with #599 alone and to 1,740 with both, of 2,570 real callers. Precision stays at 1.00. | the same prototype, asked through the MCP server |
| F8 | No caller pair of the old index goes away, and no node id goes away, in both repositories. | comparison of the two stores |
| F9 | The answer key misses 4 of the 14 pairs that score as wrong in ripgrep only because their code is off on macOS (`cfg(target_os = "linux")`, `cfg(windows)`). These 4 are new. They are right for the platform that compiles them, with one limit: the Windows call reaches the Unix copy of `HyperlinkPath::from_path`. | `crates/ignore/src/walk.rs:2801`, `crates/printer/src/hyperlink/mod.rs:1114` |
| F10 | ripgrep gets 501 more nodes (17%), 2,454 more edges (51%) and a store of 1,343 KiB instead of 1,015 KiB. serde_json gets 33 more nodes, 102 more edges and 393 KiB instead of 376 KiB. | nine runs of `codegraph init` and a dump of the stores |
| F11 | The median time of a full index over nine runs is 165 ms without and 184 ms with both in ripgrep, and 103 ms and 101 ms in serde_json. | nine runs in turn |
| F12 | When a local variable hides a function of the file, ripgrep loses 25 pairs, and all 25 are right. So the wrong edges of #592 do not become more frequent here. | prototype with the rule on |
| F13 | `affected` knows a test only by a file name that ends in `_test.go`. For a Rust file it prints "no test files affected" before and after this change. | `internal/query/traverse.go`, `isTestSymbol` |
| F14 | 19 names of ripgrep and 3 of serde_json had one declaration and get more, such as `max_columns`. | comparison of the two stores |
| F15 | When two globs give a name and one of the two declarations goes away, a sync that wakes waiting files only for new names keeps a store that differs from a new index. | prototype: a step test over 25 states of two glob modules, with callers outside and inside them. 12 of 600 steps differ without the extra rule, 0 of 600 with it |
| F17 | 60 inline modules that glob each other, and 60 files that glob each other, index in 0.09 s and 0.08 s with the prototype. | two generated crates |
| F18 | The spec resolves C# `#if` copies to a set marked ambiguous. A call to a Rust `#[cfg]` copy goes to one copy with no mark. 7 calls in ripgrep and 7 in serde_json do this, and no repeated inline module has a caller. | `openspec/specs/graph-index/spec.md`, "Repeats that are not overloads follow their language"; dump of the stores |
| F19 | The types that functions return account for 147 more pairs in ripgrep, 104 of them in inline modules. | prototype with a switch |
| F20 | `search` compares its term with the qualified name too. With the module in the qualified name, `search test` in ripgrep prints 622 rows. With the module in a field of its own it prints 135, and today it prints 133. | `internal/query/search.go`, `lexicalMatchTier`; three builds on ripgrep |
| F21 | No language stores a package, a namespace or a module in a qualified name: Java, C#, C++, TypeScript and Ruby give `Line.width` in each case. | an index of one small file for each language |
| F22 | `File.declared_module_key` holds the package or the namespace of a Java, Kotlin, C# or PHP file, one for each file. | `internal/schema/graph.proto` |
| F23 | The module in a field and the module in the qualified name give equal ids and equal edges in both repositories. | comparison of two builds of the prototype |
| F24 | Of six `explore` questions about ripgrep, four answers name each file that they named before, one has another file in place of one, and one loses a file. | two builds on ripgrep |
| F25 | The index time grows with about the third power of the depth of nested modules: 200 take 0.7 s, 400 take 5 s, and 800 do not end in 30 s. Java, C# and TypeScript have the same growth on `main` (#609). | runs of the prototype and of `main`, and a CPU profile |
| F16 | Earlier changes name several issues in the `Issue:` line. | `openspec/changes/archive/2026-12-25-receiver-types-from-declarations/proposal.md` |

## Assumptions

| id | assumption | if false | status | evidence | memory |
|---|---|---|---|---|---|
| A1 | Only the id and the choice among repeats take the qualified name of a declaration as unique in its file. | Two functions of two modules are taken as one. | tested | A search for each use of the qualified name in `internal/indexer`, and F23. | none: the design holds it |
| A2 | The first sync after the upgrade rebuilds each store. | Old and new names mix in one store. | tested | The indexer revision covers the changed packages, `internal/schema/extractor_revision_gen.go`, and #492 rebuilds on a new revision. | none: the spec holds it |
| A3 | In code that compiles, one visible name comes from one glob only, or the compiler rejects its use. | The one declaration that the index finds can be the wrong one. | accepted | The Rust reference, "Glob imports" and "Name resolution ambiguities". The index does not see names from macros and from crates outside the repository. | none: the design holds it |
| A4 | The rust-analyzer key is right for the code that it compiles. | The accuracy numbers move. | accepted | Key made with build scripts and procedural macros off. It covers 48 of 73 files of serde_json. | none: the measurement is of one time |

## Choices

| id | question | answer | decided | hard | notice | shown |
|---|---|---|---|---|---|---|
| C1 | One change or two? | One change with `Issue: #599, #512`. | operator | no | no | yes |
| C2 | How does the index hold the module of a declaration? | In a new stored field `module`, for each language and filled by Rust first. The qualified name stays as in each other language. The id includes the module. This replaces the first answer, `tests::Type.method` in the qualified name, which the operator questioned after F20 and F21. | operator | yes | yes | yes |
| C3 | What is the caller for a macro at the top level of an inline module? | The file. The names in the macro are read from inside the module. A module gets no node. | operator | no | yes | yes |
| C4 | How does the change meet #590? | It states the effect and does not change which tests `affected` and `explore` know. #590 needs a rule that is not the file name. | operator | no | yes | yes |
| C5 | Does the change resolve the types that functions return? | No. #598 covers them. | operator | no | yes | yes |
| C6 | What does a call to one of several `#[cfg]` copies do? | It reaches one copy, by the rule of today for repeated declarations. #604 covers the set of all copies for all of Rust. | operator | no | yes | yes |
| C7 | What does a name do that two glob modules declare? | It stays without an edge. | operator | no | yes | yes |
| C8 | Which name comes first? | A declaration of the module and a named import come before a glob name. | operator | no | yes | yes |
| C9 | Are items and `use` declarations in a function body in scope? | No, as today. | agent | no | yes | yes |
| C10 | How does a raw module name go into the field? | Without `r#`: `mod r#try` gives `try`. | agent | yes | no | yes |
| C11 | When does a sync parse a file again that waits on a glob name? | When a declaration of that module and name appears or changes its visibility, and when any Rust declaration of that name goes away, private ones too. A new method wakes each Rust file that waits on its name, in any module. | agent | no | no | yes |
| C12 | How does a restricted visibility such as `pub(crate)` count for a glob? | As public. | agent | no | no | yes |
| C13 | Does a path go through a module that a glob of another file brings in? | No. Inside one file it does. | agent | no | yes | yes |
| C14 | Do the other languages fill the field in this change? | No. #608 covers Java, Kotlin, C#, PHP, C++, TypeScript and Ruby, because ids or rows change in each of their repositories. | operator | no | yes | yes |
| C15 | How does a row show the module? | With the kind: `backslash (function in tests) crates/cli/src/escape.rs:96`. `node` gets a line, and JSON gets a key. The MCP references and the skill explain the form. | operator | no | yes | yes |
| C16 | How deep does the indexer read nested inline modules? | 64 modules. A deeper declaration gets no node. | operator | no | yes | yes |

## Options

| choice | option | depends on | source |
|---|---|---|---|
| C2 | A stored field `module`, and the qualified name of today | A1, A2 | `File.declared_module_key`, and the names of each other language (F21) |
| C2 | `tests::Type.method`: the module path is a part of the qualified name | A1, A2 | the SCIP format gives a symbol one part for each level of the syntax tree |
| C2 | The full path from the crate, `krate::file::tests::Type.method` | none | the paths of Rust itself |
| C2 | The name of today, and the order in the source tells copies apart | none | `internal/indexer/nodeid`, the rule for repeated declarations |
| C10 | Without `r#` | A1 | the module keys of files drop `r#` too |
| C10 | With `r#`, and each comparison drops it | none | names of functions keep `r#` today |

## Stored names

| id | name | renamed | moved | copied | merged | made again |
|---|---|---|---|---|---|---|
| N1 | The id and the field `module` of a declaration of an inline module | A new name of the module or the item gives a new id. The sync drops the old node and parses each caller again. | The id holds the file path, so a move gives a new id, as for each node. | Two files have two paths, so two ids. | Two modules with one path in one file: the second equal declaration gets a number. | The same id as before. |
| N2 | A wait of a file: module key and name | The wait names the new module after the file is parsed again. | The sync parses a moved file as a new file. | Each file has its own waits. | One wait for one pair. | The new declaration wakes the wait. |
| N3 | The id of an overload set | As N1, because it holds the module path. | As N1. | As N1. | Functions of two modules never share a set. | The same id as before. |

## Prior art

| id | problem | verdict | queries | sources | reason |
|---|---|---|---|---|---|
| P1 | How an index names a symbol that is nested in modules of one file | borrow | code index symbol naming scheme Rust inline module path namespace descriptor | https://raw.githubusercontent.com/scip-code/scip/main/scip.proto | SCIP gives each level between the file and the symbol one part, and marks a namespace and a type with different characters. The field `module` and the qualified name do the same here. |
| P2 | Which name a glob import gives, and which name hides it | borrow | Rust reference use declarations glob imports | https://doc.rust-lang.org/reference/items/use-declarations.html | Items and named imports hide a glob name of the same namespace. |
| P3 | How an indexer that parses each file alone resolves `use super::*` | borrow | tree-sitter based name resolution wildcard glob import Rust incremental index per file | https://raw.githubusercontent.com/shivyadavus/open-kioku/main/CHANGELOG.md | It keeps the order "nearest scope, then explicit before glob". It also reports a crate whose modules glob each other and that ran for more than 15 minutes, because each lookup walked each path. |
| P4 | Use of a full name resolver such as rust-analyzer | build | established Rust code indexer modules glob imports architecture | https://rust-analyzer.github.io/book/contributing/architecture.html | It needs a crate graph and a toolchain, and it is a Rust program. The product is one static Go binary. |

## Walkthrough

1. A user upgrades and runs `codegraph sync` in ripgrep. The store is built again one time, because the indexer revision is new.
2. `codegraph callers escape` also lists the unit tests: `backslash (function in tests) crates/cli/src/escape.rs:96 (definition crates/cli/src/escape.rs:26)`.
3. `codegraph search same_file_system` lists the method and the test: `same_file_system (method) crates/ignore/src/walk.rs:1034` and `same_file_system (function in tests) crates/ignore/src/walk.rs:2801`. The second row shows its module (C15).
4. `codegraph node tests` answers `symbol "tests" not found` (C3).
5. `codegraph affected crates/globset/src/lib.rs` still prints `no test files affected` (C4).
6. The user adds `pub fn helper()` to a second module that `mod tests` imports with a glob, and syncs. The call to `helper` loses its edge (C7). The user deletes the function and syncs, and the edge is back (C11).

## Risks

| id | risk | outcome | evidence |
|---|---|---|---|
| R1 | Modules that glob each other make a lookup walk many paths. | designed-out | A lookup visits each module once. F17 measures it, and a test holds it. |
| R2 | A sync differs from a new index after a clash of two globs ends. | designed-out | F15 and C11. All 600 steps between 25 states give equal stores, for functions, types, methods and traits, and 480 random edit runs pass. A first form of the rule that woke only for public declarations failed for a caller inside the glob module, and a form that compared the module too failed for a deleted file. |
| R3 | The wrong edges of #592 and #593 become more frequent, because tests have many local names. | tested | F12 for #592. For #593 no new pair that scores as wrong has this cause; its rate was not measured alone. |
| R8 | A search for a part of a module name lists the whole module. | designed-out | F20 and C2. |
| R9 | A file with very deep modules holds up the index. | designed-out | F25 and C16. |
| R4 | A name that had one declaration gets more, and a query by the bare name shows more rows. | accepted | F14. The operator saw the effect in the issue. A signature or a file still selects one. |
| R5 | A large index grows more than these two. | accepted | F10. The growth follows the share of test code. No larger Rust repository was measured. |
| R6 | A marker for a glob name equals the name of a real crate. | designed-out | The first prototype used `glob` and lost 38 calls to the crate `globset`. The marker must be text that no Rust path can hold. |
| R7 | A name from a macro or from a crate outside the repository hides or equals a glob name. | accepted | A3 |

## Attack

| check | looked at | found |
|---|---|---|
| premise | C2, C10, A1, A2, N1, N2, N3, F21, `internal/indexer/symbols/hierarchy.go` | O1, O4 |
| old-data | A2, F3, F8, `internal/schema/extractor_revision_gen.go` | none |
| evidence | A1 to A4, R1 to R7, C1 to C8 against the answers of the operator | O2 |
| cells | C1 to C16 | none |
| undecided | the walkthrough, the parts, R1 to R7 | none |
| unasked | the parts against the two issues | none |
| prior-art | P1 to P4 and their sources | none |
| contradiction | C6 against C7, K1 against C2, C11 against K3 | O3 |

## Objections

| id | against | claim | answer | evidence | shown |
|---|---|---|---|---|---|
| O1 | C2 | Overload sets group functions by file and bare name (F5). With no change there, the `make` of two modules share one set, and a call reaches the set instead of its function. | fixed | N3: the group and the id of the set hold the module path. The prototype does this, and each `go` reaches only the `make` of its module. | yes |
| O2 | C11 | The property test passes with and without the rule for removed names, so it does not prove the rule. | fixed | R2 rests on the steps between all states, which fail without the rule (F15). The tasks must hold a scenario for it. | yes |
| O3 | C6 | A call to a copy of a module picks one of two, and C7 gives no edge for two. | accepted | Copies of one path are one declaration under conditions, and two globs name two declarations. The operator chose the first copy until #604. | yes |
| O4 | C2 | The first answer put the module into the qualified name. No other language does that, and it changes `search` and `explore` for each word that is a part of a module name. | fixed | F20, F21, F23. The operator chose the field. | yes |

## Not yet specified

None.
