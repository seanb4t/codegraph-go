---
verdict: approve
phase: plan
reviewed_at: 2026-12-28T17:44:57+00:00
head: 8e142010c68c00341dcaa52bdb8b41d264f038ba
round: 2
next_id: 17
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
| #599 indexes Rust declarations inside inline `mod name { ... }` blocks. | goal | A declaration in an inline Rust module has a node; A Rust path reaches a declaration in an inline module; Code in an inline Rust module reads names in that module; A bare Rust name resolves in its file and through its imports only |
| #512 resolves names that a glob import such as `use super::*` brings in. | goal | A glob import gives the names of its module |
| Two functions with one name in two modules of a file need different stored names. | goal | A node holds the module that its file declares around it; A node id depends only on the declaration (D-02); Overloads of one name have a set node |
| Say what the caller is for a macro at the top level of an inline module. | goal | A call in a macro at the top level of an inline module has the file as its caller |
| Test functions become visible. | goal | A declaration in an inline Rust module has a node |
| A name that two glob modules declare must stay without an edge. | goal | A name that glob imports give for two declarations gets no edge |
| A name that the file declares itself comes before a glob name. | goal | A declaration and a named import come before a glob name |
| An incremental sync must give the same store as a new index. | goal | A sync resolves inline modules and glob names as a full index does |
| It may mean that we should formalize the 'package/module' concept and have a field for it, make it first class for those languages that have it? | goal | A node holds the module that its file declares around it; A row names the module of its declaration; Node names the module of a definition |
| Each function, method and type that an inline module of a Rust file declares gets a node, at any depth of modules. `codegraph search`, `callers`, `callees` and `impact` then find it. | what-changes | A declaration in an inline Rust module has a node |
| A node gets a new stored field, `module`: the path of the module that the file declares around the declaration, such as `tests` or `a::b`. The qualified name stays as it is at the top level of a file, such as `width_is_one` or `Line.width`. Java works the same way today: the package `com.acme` is no part of the qualified name. | what-changes | A node holds the module that its file declares around it; A declaration in an inline Rust module has a node |
| The module is a part of the id. Two functions with one name in two modules of a file are two nodes with stable ids. The ids of all other declarations do not change. | what-changes | A node id depends only on the declaration (D-02); Overloads of one name have a set node |
| The field is for each language. In this change only Rust fills it. | what-changes | A node holds the module that its file declares around it |
| The rows of `search`, `callers`, `callees`, `impact` and `affected` show the module after the kind: `backslash (function in tests) crates/cli/src/escape.rs:96`. The tables of the MCP tools show the same text in the column Kind. `node` gets a line `**Module:** tests`, and each JSON entry gets a field `module`. A row with no module stays as it is. | what-changes | A row names the module of its declaration; Node names the module of a definition; A name with one definition keeps its output |
| A path or a `use` declaration that goes through an inline module resolves, from the same file and from another file. | what-changes | A Rust path reaches a declaration in an inline module; A Rust import that the indexer does not follow gives no edge |
| Code in an inline module reads a name as Rust does: its own declarations and imports come first. A declaration around the module needs an import or a path such as `super::helper()`. | what-changes | Code in an inline Rust module reads names in that module; A bare Rust name resolves in its file and through its imports only |
| A glob import, such as `use super::*` or `use crate::util::*`, gives the names of its module, in a file and in an inline module. A declaration and a named import come before it. A name that two globs give for two declarations gets no edge. | what-changes | A glob import gives the names of its module; A declaration and a named import come before a glob name; A name that glob imports give for two declarations gets no edge; A Rust import that the indexer does not follow gives no edge |
| A macro at the top level of an inline module has the file as the caller of its calls, as a macro at the top level of a file has today. | what-changes | A call in a macro at the top level of an inline module has the file as its caller |
| A sync gives the same store as a full index. For that, a sync also looks again at a glob name when a declaration of that name goes away. | what-changes | A sync resolves inline modules and glob names as a full index does |
| Each Rust repository shows more, because its unit tests are now in the index. In ripgrep there are 501 more nodes, and 19 names that had one declaration now have more. `codegraph search test` prints 135 rows instead of 133. `explore` ranks more symbols: of six questions about ripgrep, four answers name each file that they named before, one answer has another file in place of one, and one answer loses a file. | what-changes | A declaration in an inline Rust module has a node |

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
| 1 | plan | pass | 040c77bf61dc2e6f49f43744f16083616eeebb56 | fa1bff13c116c75da13bb13f3cd309c7bd92936251a9f238b1df833450263476 | ef9a61ef58dd | changes-requested | 16 | 0 | 0 | 0 |  |
| 2 | plan | check | 8e142010c68c00341dcaa52bdb8b41d264f038ba | 87d15bee0b1823b6c7ac7a48ac887a3c182e97dd2f045ce555b709715bee5047 | fca375d6c63f | approve | 0 | 0 | 0 | 0 |  |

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
| R-1 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/graph-index/spec.md","Requirement: Code in an inline Rust module reads names in that module"],"The rules for the receiver, the types and the macro arguments SHALL be those of code at the top level of a file."] | fixed | b5c7b6f6b07e9d7b7c433073fa601b4f5a292738 | 1 |  |  | No decision or task changes how pass 2 reads the return type of a function in an inline module. The resolver looks that type up under the key of the file, but D2 stores the type under the key of the module. So `mod inner { struct T; impl T { fn go(&self) {} } fn mk() -> T { T } fn b() { mk().go(); } }` loses the edge to `go`, and when the file also declares a `T` with a `go`, the edge goes to that wrong method. `super::T` as a return type is read one module too high. The same code at the top level of a file resolves today. |
| R-2 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/graph-index/spec.md","Requirement: A sync resolves inline modules and glob names as a full index does"],"a sync SHALL leave the same nodes, edges and unresolved names for inline modules and glob imports as a full index of the same tree"] | fixed | b5c7b6f6b07e9d7b7c433073fa601b4f5a292738 | 1 |  | severity? should-fix 0.63 | A sync misses a call to a method that arrives in an `impl` block of another module than its type. A caller in another file waits on the method under the module of the type. The new method has the module of its `impl` block (D5), and newNames uses that key (D7, D2), so no waiting file is parsed again. A full index finds the call through the members of the type. Example: `src/util.rs` holds `pub struct T;`, `src/lib.rs` holds `fn run(t: &crate::util::T) { t.go(); }`, then `src/util.rs` gets `mod ext { impl super::T { pub fn go(&self) {} } }`. The wait is (mylib::util, go) and the new name is (mylib::util::ext, go). |
| R-3 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D3: One scope for each module of a file"],"1. A name that the function body gives, as today."] | fixed | b5c7b6f6b07e9d7b7c433073fa601b4f5a292738 | 1 |  |  | D3 puts each name that the function body gives before a declaration of the scope and says that this is so today. At head, a name that a pattern binds or a nested function gives does not hide a function of the file: it hides imports only. Built as the list says, a local hides a function of the file, which is the rule of #592 that the proposal keeps out because it takes 25 right pairs away in ripgrep. |
| R-4 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["tasks.md","2. Inline modules"],"No other existing case changes."] | fixed | b5c7b6f6b07e9d7b7c433073fa601b4f5a292738 | 1 |  |  | Task 2.2 says that no other existing case changes, but a fixture of `internal/indexer` holds an inline module with a struct and a function. After task 2.1, `TestEveryDeclarationHasOneNode` reports both nodes as nodes with no declaration, because its Rust table counts top-level items only, and `TestLinkUnitsMatchGolden` differs from `censusfixture.golden`. No task names either test. |
| R-5 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["tasks.md","2. Inline modules"],"with the scopes of design D3 and take `nameTable` away."] | fixed | b5c7b6f6b07e9d7b7c433073fa601b4f5a292738 | 1 |  | severity? blocker 0.83 | Task 2.1 takes `nameTable` away and task 2.2 says that no other existing case changes, but `TestRustNames` calls `newNameTable` and compares its slots in 31 cases. The test package does not compile after task 2.1, and two of the cases expect that an inline module blocks a name. |
| R-6 | 1 | 1 | should-fix | in-change | unmet-requirement | ["path","internal/indexer/resolve/resolver.go",199] | fixed | b5c7b6f6b07e9d7b7c433073fa601b4f5a292738 | 1 |  |  | No task gives the resolver the module of a callee in an inline module. The type of a call result is looked up in the module of the callee, which fillDeferred reads from the file. D2 and task 1.2 name the builder, the store view and the sync only, and I4 names only scope.go. So with a `T` around the module and a `T` in `inner`, `make().go()` in `inner`, where `make` returns the `T` of `inner`, reaches the outer `T.go`. With no outer `T` the call gets no edge. This is not #598, because the type is not imported. |
| R-7 | 1 | 1 | should-fix | in-change | unmet-requirement | ["path","internal/indexer/resolve/types.go",98] | fixed | b5c7b6f6b07e9d7b7c433073fa601b4f5a292738 | 1 |  |  | No sync test has a clash of two globs for a type or a trait. Each sync scenario and each state of TestRustGlobSyncSteps uses a function. A trait takes another path: Types writes a wait only when the reference has no target, while D4 needs a wait on each path also when one gave a declaration. So a sync can keep an old `implements` edge after a second glob gives the trait, and every planned step test passes. Task 4.3 cannot stand in, because the design says that the random test does not prove the rules. |
| R-8 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["design.md","Invariants"],"I5: The marker of a glob name is in no node, edge or wait of a store."] | fixed | b5c7b6f6b07e9d7b7c433073fa601b4f5a292738 | 1 |  |  | The test of I5 checks less than I5 says. I5 says that the marker of a glob name is in no node, edge or wait. The task checks the waits only, and the comparison with a new index cannot find a marker that both stores hold. The trees of the test have only bare calls of functions, so no type with the marker reaches a receiver type. |
| R-9 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["specs/graph-index/spec.md","Scenario: A raw module name"],"the function `raw` holds the module `try`, and `codegraph callers raw` lists `run`"] | fixed | b5c7b6f6b07e9d7b7c433073fa601b4f5a292738 | 1 |  |  | No task proves the call of the scenario `A raw module name`. Task 2.1 covers the requirement and compares nodes only. The test of task 2.2 has one case for each scenario of another requirement, so no planned case has the edge from `run` to `r#try::raw()`. An extractor that stores `try` and looks for `r#try` passes. |
| R-10 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["specs/graph-index/spec.md","Scenario: A search for the name of a module"],"the output does not list `width_is_one`"] | fixed | b5c7b6f6b07e9d7b7c433073fa601b4f5a292738 | 1 |  |  | No task runs `codegraph search tests`. The THEN step of the scenario is about the output of the search. The covering task 2.1 compares stored names, and TestKindLabelRows compares rows of declarations that the term finds. A search that also compares its term with the new field `module` passes each planned test, and this is the behaviour that the design rejects. |
| R-11 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["specs/graph-index/spec.md","Scenario: An impl block for a type of the module around"],"`mod tests { use super::*; impl Line { fn extra(&self) { self.width(); } } fn t(l: &Line) { l.extra(); } }`"] | fixed | b5c7b6f6b07e9d7b7c433073fa601b4f5a292738 | 1 |  |  | The test of task 2.3 cannot pass when task 2.3 ends. Its scenario `An impl block for a type of the module around` gets the type `Line` from `use super::*`, and the glob lookup of D4 arrives in task 3.1. So the verification of task 2.3 fails with the work of the task correct. |
| R-12 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["specs/graph-queries/spec.md","Requirement: A row names the module of its declaration"],"each text row that shows its kind in `search`, `callers`, `callees`, `impact` and `affected` SHALL show the kind, the word `in` and the module"] | fixed | b5c7b6f6b07e9d7b7c433073fa601b4f5a292738 | 1 |  |  | No test shows an `affected` row with a module, although the requirement names `affected`. The task says that its rows have no module, because the command lists only Go test files. The plain and the styled row of `affected` have their own format code, so both can miss KindLabel with each planned test green. The gap then shows when #590 lets the command list Rust tests. |
| R-13 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","Invariants"],"I2: The extractor ends and does not fail on any bytes"] | fixed | b5c7b6f6b07e9d7b7c433073fa601b4f5a292738 | 1 |  | scope? deviates-design 0.64 | No test takes I2 to the largest depth of modules, and the plan sets no limit. Each node stores its whole module path, so the size grows with the square of the depth. A file of 4 MiB, which the parser accepts, can nest `mod a{fn f(){}` about 280,000 times. The stored paths alone are then more than 100 GB. The seeds of FuzzRustModules and the case with 60 modules are small. |
| R-14 | 1 | 1 | should-fix | in-change | drift | ["artifact",["design.md","D1: The module is a stored field and a part of the id"],"One function in `internal/indexer/nodeid` makes this text, and the extractor and `symbols.Pick` both call it."] | fixed | b5c7b6f6b07e9d7b7c433073fa601b4f5a292738 | 1 |  |  | D1 gives one function for the module-qualified id text, but only the extractor and Pick call it. D2 also puts the module into the overload set id, which setOf and SetFor each compute on their own, with no shared form named. |
| R-15 | 1 | 1 | should-fix | in-change | drift | ["artifact",["design.md","D9: The module in the output"],"`Location` gets the field `Module` with the JSON key `module`, which is left out when it is empty."] | fixed | b5c7b6f6b07e9d7b7c433073fa601b4f5a292738 | 1 |  |  | Search builds its own Location literal beside the nodeLocation projection of callers, callees, impact and affected. D9 adds Module to Location without naming either, so the field must be set in two copies and one can miss it. |
| R-16 | 1 | 1 | suggestion | in-change |  | ["artifact",["specs/graph-index/spec.md","Requirement: A name that glob imports give for two declarations gets no edge"],"IF the glob imports of a module give two declarations for one name, THEN a reference to that name SHALL get no edge."] | fixed | b5c7b6f6b07e9d7b7c433073fa601b4f5a292738 | 1 |  | severity? should-fix 0.74 | The plan does not say what a glob gives for two `#[cfg]` copies of one function in one module. The requirement says that two declarations for one name give no edge. `explore.md` O3 says that copies of one path are one declaration. `Not covered` lists only the copies of a module. An implementer that counts candidates gives no edge for a common form in Rust. |

## Reviewed files

| path | content | patch |
|---|---|---|
| openspec/changes/rust-inline-modules/.openspec.yaml | ccca5e6281080865cc3b4aea38a19add9ac3b393 |  |
| openspec/changes/rust-inline-modules/clarify.md | fa88502bb7d418a96c27b2ae7a585c20ea2fa115 |  |
| openspec/changes/rust-inline-modules/design.md | c56ac6431a8fa980324e10ed97fc6fbb784fb1bb |  |
| openspec/changes/rust-inline-modules/explore.md | 362f576902a614f90fdff7701b57d77ef95f0723 |  |
| openspec/changes/rust-inline-modules/proposal.md | 8a5b51a46b77b5b6a23adb79b716222cea2b3e76 |  |
| openspec/changes/rust-inline-modules/specs/graph-index/spec.md | 59f64da4e6382436807467cf7ae3189b41ff9397 |  |
| openspec/changes/rust-inline-modules/specs/graph-queries/spec.md | 4997d46582c21255e6cdca1f08561f5de0b8b88c |  |
| openspec/changes/rust-inline-modules/tasks.md | sha256:f090dbcaec5551f98decd10e192b331a7763c6f1e1d77432f1e117ccf52ca14e |  |
