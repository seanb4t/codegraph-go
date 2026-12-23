---
verdict: approve
phase: plan
reviewed_at: 2026-12-23T03:14:39+00:00
head: 6e3e52ec1eba82ff49986dd565ed8abdf452228b
round: 2
next_id: 20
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
| A call through a name that a Rust `use` declaration imports resolves to its definition. | goal | A call to an imported Rust function gets its call edge; A Rust call through an imported module or type gets its call edge |
| The plan gives it a proposal and a capability matrix line. | goal | task 6.1 |
| What the module key of a Rust file is: "Real Rust paths as keys". | goal | A Rust path names the files of the crate that a manifest declares |
| Glob imports and re-exports in the first change: "Neither, file follow-ups". | goal | A Rust import that the indexer does not follow gives no edge |
| Two packages of one repository with the same library name: "Accept, name it as a limit". | goal | task 6.1 |
| A sync after a change of `Cargo.toml` with no change to a Rust file: "File a bug, keep #344 narrow". | goal | task 6.1 |
| The module key of a Rust file becomes its Rust path: the library name of its crate and then its module path, such as `ignore::walk`. The indexer reads the crate from the nearest `Cargo.toml` above the file, also in a workspace with many crates. It reads the package name, the name and the path of the library, and the path of each binary, test, bench and example target. | what-changes | A Rust path names the files of the crate that a manifest declares |
| The extractor gives pass 2 the imports of a file: each `use` leaf and each `extern crate` at the top level of the file, with `as` renames and lists, and each child module that the file declares with `mod`. | what-changes | A call to an imported Rust function gets its call edge; A Rust call through an imported module or type gets its call edge; A Rust import that the indexer does not follow gives no edge |
| A call to an imported function gets its call edge. A call through an imported module, such as `util::helper()`, and a call through an imported type, such as `Line::new()`, get their edges too. | what-changes | A call to an imported Rust function gets its call edge; A Rust call through an imported module or type gets its call edge |
| A call with a path of several segments resolves in the same way: a path that starts with `crate`, `self` or `super`, with a child module, or with the name of a crate of the repository. | what-changes | A Rust call with a full path gets its call edge; A Rust call through an imported module or type gets its call edge |
| A type that an import names resolves in a type position, so a method call on a value of an imported type gets its edge. The trait of an `impl Trait for Type` block resolves through an import too. | what-changes | An imported Rust type resolves where a type is written |
| A bare name in a Rust file resolves in its file and in its imports. It no longer resolves in another file that has the same module key. | what-changes | A bare Rust name resolves in its file and through its imports only |
| After a Rust file is added, changed or deleted, a sync gives the same graph as a full index. A file that imports a name that no file declares yet is parsed again after a file declares it. | what-changes | A sync resolves Rust imports as a full index does |
| The capability matrix names what resolves through an import and what does not. | what-changes | task 6.1 |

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
| 1 | plan | pass | 1307770750be27168015768e817114351c9b8e67 | ecc2a93ee57b06b77fb840d061b9bb1474a535fcc4d8889d3b2f466d2747955a | a16005851d04 | changes-requested | 19 | 0 | 0 | 0 |  |
| 2 | plan | check | 6e3e52ec1eba82ff49986dd565ed8abdf452228b | 2fdb9d84fd83cf3eefdc0de753a901e7ddcb456007cdb149875d28737da412ae | 7fa23a409e11 | approve | 0 | 0 | 0 | 0 |  |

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
| R-1 | 1 | 1 | blocker | deviates-design | unmet-requirement | ["artifact",["specs/graph-index/spec.md","Requirement: A sync resolves Rust imports as a full index does"],"a sync SHALL leave the same call edges, type edges and unresolved names for Rust imports as a full index of the same tree"] | fixed | 6e3e52ec1eba82ff49986dd565ed8abdf452228b | 1 |  |  | pap-1: When the file of an imported trait is deleted or moves, the unchanged sync does not parse the implementing file, so its implements edge keeps a target that is gone. The sync follows only calls and references edges into a pruned node, and it skips the candidate set of a deleted file whose File record declares no module key, as for Rust. D4 makes these cross-file implements edges common, and D7 says that the sync already covers them.; pap-3: D5 drops the wait on the file's own key, but D1 lets two files share one key. If src/lib.rs calls crate::helper() with no helper, and src/main.rs later gains fn helper, a full index gives the edge, because a path call reads each candidate of the key. The sync does not parse src/lib.rs, because it stored no wait, so the two graphs differ. The pair a.rs and a/mod.rs has the same fault. |
| R-2 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["proposal.md","What Changes"],"A type that an import names resolves in a type position, so a method call on a value of an imported type gets its edge."] | fixed | 6e3e52ec1eba82ff49986dd565ed8abdf452228b | 1 |  | severity? should-fix 0.72 | A struct field of an imported type gets no resolution. The extractor types self.field from the field declaration, but D4 rewrites types only for a parameter, a let, a closure parameter and a struct expression. D5 then reads the bare field type in its own file only, so self.line.width() with an imported Line misses. The proposal promises type positions in general, and Not covered does not list fields. |
| R-3 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/graph-index/spec.md","Requirement: A call to an imported Rust function gets its call edge"],"A name that the calling function declares as a local SHALL NOT resolve through the import."] | fixed | 6e3e52ec1eba82ff49986dd565ed8abdf452228b | 1 |  |  | A local bound by a pattern does not hide an import. The environment that D4 asks records a let, a for and a closure parameter only when its pattern is a plain identifier, and it records no match or if-let binding and no nested fn. With use crate::util::helper, the call in `if let Some(helper) = cb { helper(1) }` or `let (helper, n) = pair(); helper(1);` gets a false edge to the imported function. |
| R-4 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/graph-index/spec.md","Requirement: A Rust call through an imported module or type gets its call edge"],"the call SHALL resolve as the path that the declaration names"] | fixed | 6e3e52ec1eba82ff49986dd565ed8abdf452228b | 1 |  |  | ped-2: Two declarations of one file can give one local name in the two Rust namespaces, as `use crate::parse::{self, parse};` or `mod walk; pub use walk::walk;` do. D3 keeps one path for each local name, so one entry replaces the other. Then either parse() or parse::other() misses its edge.; ped-6: No case has a variable with the name of an imported module, as in `let flags = flags::parse();`. A Rust variable does not hide a module, so the call needs its edge. The path call of today asks the environment of the variables first and gives the variable's type as receiver, so the call would depend on its own result and miss. D4 does not say that a path call skips that lookup. |
| R-5 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/graph-index/spec.md","Requirement: An imported Rust type resolves where a type is written"],"a method call on that value SHALL get a call edge to the method of that type"] | fixed | 6e3e52ec1eba82ff49986dd565ed8abdf452228b | 1 |  | severity? should-fix 0.72 | A parameter with a named lifetime, `fn show<'a>(l: &'a Line)`, gets no edge. TypeName strips the & and leaves `'a Line`, which baseTypeName does not reduce, so no type has that name. D4 keeps the reference marks for pass 2 to remove, and no task or Not covered item names the lifetime. |
| R-6 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D6: A bare name stays in its file"],"Each Rust file had a key of its own before this change, except a pair such as `a.rs` and `a/mod.rs`, so no edge of today goes away."] | fixed | 6e3e52ec1eba82ff49986dd565ed8abdf452228b | 1 |  |  | D6 says that each Rust file has a key of its own today, except a pair such as a.rs and a/mod.rs, so no edge goes away. At head the key function drops lib and main too, so src/lib.rs and src/main.rs already share the crate key. Edges between them do go away, also the contains edge of an impl block in main.rs for a type of lib.rs, which D4 says has no edge today. |
| R-7 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["specs/graph-index/spec.md","Requirement: A Rust import that the indexer does not follow gives no edge"],"the indexer SHALL NOT take a declaration of the same name in its place"] | fixed | 6e3e52ec1eba82ff49986dd565ed8abdf452228b | 1 |  |  | The rule that a miss never becomes another declaration of the same name has no enforcement for a filled return type. D5 keeps the first step and then reads a one-name type in the calling file. If src/a.rs holds `use std::io::Error;` and `pub fn make() -> Error`, and src/b.rs declares its own Error with code(), then make().code() in src/b.rs gets an edge to the wrong Error. Not covered names only the miss. |
| R-8 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["specs/graph-index/spec.md","Requirement: A Rust import that the indexer does not follow gives no edge"],"or a `use` declaration inside a function body"] | fixed | 6e3e52ec1eba82ff49986dd565ed8abdf452228b | 1 |  |  | D3 reads each first name that the table does not hold as the name of a crate, and nothing marks a name that the file gives in a form the indexer does not follow. In a workspace with a crate named printer, `fn run() { use crate::fake::printer; printer::trim(); }` gets an edge to the trim of that crate. An inline `mod printer { }` gives the same false edge. |
| R-9 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["specs/graph-index/spec.md","Requirement: A Rust path names the files of the crate that a manifest declares"],"The name of the crate SHALL be the `name` of its `[lib]` section, or else the package name"] | fixed | 6e3e52ec1eba82ff49986dd565ed8abdf452228b | 1 |  |  | The manifest scan keeps the trim of today, which fails on two plain TOML forms. `name = "grep-printer" # note` gives the name `grep-printer" # note`, `name = 'grep-printer'` keeps its single quotes, and `[package] # note` is not seen as the section. Imports of that crate miss. D2 does not list these forms, and no case of tasks 2.1 and 2.3 holds one. |
| R-10 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D1: The module key of a Rust file"],"`<directory>` is the path of the directory under the package."] | fixed | 6e3e52ec1eba82ff49986dd565ed8abdf452228b | 1 |  |  | No case has a target path at the package root or with a leading ./, such as `[lib] path = "lib.rs"`, `[[bin]] path = "main.rs"` or `path = "./src/main.rs"`. The directory of the first two is the package itself, so the crate key `L/<directory>` of rule 3 has an empty directory and the source directory holds every other file of the package. D1 gives no result for it. |
| R-11 | 1 | 1 | should-fix | in-change | false-test | ["artifact",["design.md","Invariants"],"I4: A call through a module path never gets an edge to a method."] | fixed | 6e3e52ec1eba82ff49986dd565ed8abdf452228b | 1 |  |  | The test that I4 names passes without the enforcement. No scenario behind TestRustPathCalls puts a method alone at the called name in the called module: in the from_str case the module of src/lib.rs holds a function of that name, and the method is in the module value. Only a case of TestRustImportedModuleAndTypeCalls has that input, for an imported module and not for a full path. |
| R-12 | 1 | 1 | should-fix | deviates-design | drift | ["path","internal/agents/toml.go",513] | fixed | 6e3e52ec1eba82ff49986dd565ed8abdf452228b | 1 |  | scope? in-change 0.70 | D2 grows a second TOML line reader (headers, key/value, strings) in rustmanifest.go. internal/agents/toml.go already has these helpers, with comment, literal-string and multi-line-string handling that the Rust scan lacks. Neither D2 nor Reuse names them. |
| R-13 | 1 | 1 | should-fix | in-change | drift | ["path","internal/indexer/mainstream/rustextract/rustextract.go",201] | fixed | 6e3e52ec1eba82ff49986dd565ed8abdf452228b | 1 |  |  | names.go is planned as a second walk of the use tree that follows emitUseTree: same node kinds, list prefixes and `as` handling. The glob and re-export follow-ups (#512, #513) then have two walks that can change apart. |
| R-14 | 1 | 1 | should-fix | in-change | drift | ["path","internal/indexer/sync_cinclude_test.go",181] | fixed | 6e3e52ec1eba82ff49986dd565ed8abdf452228b | 1 |  |  | TestRustImportSyncEquivalence is planned `in the style of` the C include test, so its write/Run/edit/Sync/compare runner gets copied. The plan names neither a shared runner nor the existing requireSyncEqualsRun for the comparison. |
| R-15 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","Not covered"],"A sync that adds the second one keeps the edge to the first one, and a full index can pick the other."] | fixed | 6e3e52ec1eba82ff49986dd565ed8abdf452228b | 1 |  | severity? should-fix 0.62 | Not covered says that a sync that adds a second root declaration of a name keeps the old edge while a full index can pick the other. The sync at head parses each file with an edge into a candidate set that changed, so both graphs agree. D8 would copy this false limit into the capability matrix, and it contradicts I3. |
| R-16 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","Risks / Trade-offs"],"The task that measures both corpora records the count of unresolved names before and after."] | fixed | 6e3e52ec1eba82ff49986dd565ed8abdf452228b | 1 |  | severity? should-fix 0.81 | The mitigation for the growth of stored waits names a task that measures both corpora. No numbered task does that. Only an untracked bullet of the workflow follow-up asks for the numbers. |
| R-17 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","D3: The names that the declarations of a file give"],"A `super` in a file whose key is one name gives no entry."] | fixed | 6e3e52ec1eba82ff49986dd565ed8abdf452228b | 1 |  | severity? should-fix 0.80 | D3 gives no entry for super in a file whose key is one name, and D4 does not say what a call such as super::helper() becomes there. Today such a call has an empty alias and resolves as a bare name. A file with no package has a key of one name, so scripts/a/b.rs could keep a false edge to its own helper. |
| R-18 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","D4: A reference carries its full path"],"The extractor declares a name with a type for a parameter, a `let` declaration, a closure parameter and a struct expression."] | fixed | 6e3e52ec1eba82ff49986dd565ed8abdf452228b | 1 |  | severity? should-fix 0.64 | A call on a struct field of an imported type, such as self.line.width() with `line: Line`, stays without an edge. The extractor declares the types of fields too, D4 lists only a parameter, a let, a closure parameter and a struct expression, and Not covered does not name fields. |
| R-19 | 1 | 1 | suggestion | in-change |  | ["path","internal/indexer/extract/languages_typescript.go",104] | fixed | 6e3e52ec1eba82ff49986dd565ed8abdf452228b | 1 |  |  | Reuse names the TypeScript descriptor for a descriptor with state for the module key function, but tsModuleKey ignores its descriptor and the settings go to a package-level singleton. The Python descriptor, whose field its ModuleKey reads, is the closer pattern. |

## Reviewed files

| path | content | patch |
|---|---|---|
| openspec/changes/rust-use-imports/.openspec.yaml | 0f3a883107c9e5b4db9c725caa96fe012e254ce6 |  |
| openspec/changes/rust-use-imports/clarify.md | f3d7bb1b70094c789fbb070103403d70aaa90bf0 |  |
| openspec/changes/rust-use-imports/design.md | 062c2995e6e27badec15c12546f59228acecfbdb |  |
| openspec/changes/rust-use-imports/explore.md | d7712f41c73b6aff62c33b68bf9f861095454605 |  |
| openspec/changes/rust-use-imports/proposal.md | 617e45f2e424986ebdbf51f51f5201bb5aaada43 |  |
| openspec/changes/rust-use-imports/specs/graph-index/spec.md | 49b0798522b36ecd786852a40dd28198ae03a132 |  |
| openspec/changes/rust-use-imports/tasks.md | sha256:048d288f381ab90545bf423e792fa2b476125114990d7333f57655a2642393a0 |  |
