---
name: rust-use-imports
mode: full
status: adopted
recall: done
---
# Exploration: rust-use-imports

## Problem

Question: How does a call through a name that a Rust `use` declaration imports resolve to its definition in another module or another crate of the repository?

Why: Rust code imports most of what it calls. Without the imports, `callers`, `callees`, `impact` and `affected` miss most calls that cross a file. Issue 344 reports it, and the capability matrix calls the gap deliberate.

If nothing is done: a Rust repository keeps a graph where only calls inside one file resolve, and where some bare calls go to a wrong target (F7).

- K1: The extractor reads one file. It has the module key and the path of that file, and no other file.
- K2: The indexer runs no Cargo command and adds no dependency. Today it reads `Cargo.toml` with a line scan.
- K3: A sync must give the same graph as a full index, also after a file appears that changes where a path leads.
- K4: An existing store must gain the new edges without a manual rebuild, so the implementation needs the extractor revision of issue 492 on `main`.

## Parts

- The module key of a Rust file: which crate it is in, and its module path in that crate.
- The imports of a file: each `use` leaf gives a local name and the module that it comes from.
- The call and type references that use an imported name or a path with several segments.
- The trait of an `impl Trait for Type` block that an import names.
- What stays out: glob imports and re-exports.
- The capability matrix and the note in `rustextract/types.go`.

## Facts

<!-- F1, F2. The source is a path, a command or a link -->

| id | fact | source |
|---|---|---|
| F14 | A script gives each Rust file a key from the nearest `Cargo.toml` above it: the library name, then the module path under the source directory of the target. Each of the 105 files of ripgrep and the 73 of serde_json gets a key, and no two files share one. `crates/ignore/src/walk.rs` gets `ignore::walk`, and `crates/core/flags/mod.rs` of the binary gets `ripgrep/crates/core::flags`. With a lookup in these keys only, the use leaves of ripgrep are 454 items, 14 modules, 318 outside the repository and 11 with no match. serde_json has 132 items, 9 modules, 34 globs, 212 outside and 5 with no match | A script over both corpora, kept outside the repository |
| F15 | The 5 leaves of serde_json with no match are 4 through `#[path = "core.rs"] mod imp;` and 1 through a module that `include!` makes | `src/io/mod.rs:10-17` and `tests/test.rs:22-28` of serde_json 1.0.157 |
| F16 | Discovery asks for the descriptor of a language one time for a root, and for the module key of each file. A sync computes each key again and files an unchanged file under the new key | `discover/discoverexclusion.go:271-303`, `TestSyncFollowsModulePathRename` in `indexer/sync_test.go` |
| F17 | A call that does not resolve is stored as a wait on a module key and a name. A later sync that declares that name in that module parses the waiting file again | `resolve/resolver.go:64-72` |
| F18 | A root `Cargo.toml` with no `[package]` section gives no descriptor, and each Rust file then gets its path as its key | `extract/languages_rust.go:34-64`, `extract/languages_rust.go:97-101` |
| F19 | The File record of the store holds no module key, and a sync compares only the time, the size and the content of a file. After a module rename in `go.mod` with no change to a Go file, `codegraph sync` keeps a call edge that `codegraph index --force` drops | `schema/graph.proto:163-199`, `indexer/sync.go:137-161`, and a run of the binary of `main` on a small Go tree |
| F20 | A sync picks the files that depend on a removed node from `calls` and `references` edges only. After the file of a base class or of an interface is deleted or moved, the store of a sync holds one more record than a full index, for Python and for TypeScript | `indexer/sync.go:347-353`, and a scratch test on `main` that compares a sync with a fresh index |
| F21 | `internal/agents/toml.go` has line helpers for the Codex configuration edit: the header path, the key and the value of a line, the trailing comment and both string forms | `agents/toml.go:251`, `agents/toml.go:420`, `agents/toml.go:513` |
| F1 | The extractor emits one `imports` reference for each `use` leaf and never fills `FileResult.Imports` | `rustextract/rustextract.go:200-238`, `rustextract/types.go:31-44` |
| F2 | Pass 2 already resolves through `Imports`: a call whose `PkgAlias` is an imported name goes to that module, and a receiver type looks in `Imports` for its name | `resolve/resolver.go:245-258`, `resolve/resolver.go:676-697` |
| F3 | The module key of a Rust file is the package name of the root `Cargo.toml`, then the path of the file with a leading `src/` removed. A file of a member crate gets a key such as `ripgrep::crates::ignore::src::walk`, which is no Rust path | `extract/languages_rust.go:34-108` |
| F4 | ripgrep 16.0.0 is a workspace with 11 `Cargo.toml` files. Its binary crate has its root at `crates/core/main.rs` through `[[bin]] path`, and its test crate at `tests/tests.rs` through `[[test]] path` | `Cargo.toml` of ripgrep 16.0.0, lines 28-38 |
| F5 | A throwaway prototype fills `Imports` for each `use` leaf that names a file of the repository. It finds the file from the importing file upward, and it reads the package names of all `Cargo.toml` files. ripgrep 16.0.0: 1,003 call edges become 1,633. serde_json 1.0.157: 456 become 508 | The prototype in the worktree of issue 478, `codegraph status --json` |
| F6 | Of the 704 changed edge lines of ripgrep, 684 have the callee as a call on the cited line, and the other 20 are method chains that start on that line. 634 cross a file. All 67 of serde_json have the callee on the cited line | A script over the edge dumps of both stores |
| F7 | Today a bare call in a method body resolves to a method of the same name in the same file. `non_matching_bytes(&self.hir)` in `ConfiguredHIR.non_matching_bytes` (`crates/regex/src/config.rs:274`) calls the imported function and gets an edge to its own method. The prototype moves 4 such edges of ripgrep to the right function. A repro of 2 files shows the same on `main` | `codegraph callers helper` in the repro. `resolve/resolver.go:704-722` takes methods as same-file candidates for a bare name |
| F8 | The use leaves of ripgrep: 447 name an item of a repository module, 17 name a module, 315 name a crate outside the repository, and 11 do not map. The 11 go through a re-export, such as `grep::printer::ColorSpecs`, where `grep` holds `pub extern crate grep_printer as printer`. serde_json has 34 glob imports | The log of the prototype, `crates/grep/src/lib.rs:15-21` of ripgrep |
| F9 | The two changes add more together than apart. ripgrep: macro arguments alone add 41 edges, imports alone 630, both 713. serde_json: 79, 52 and 136 | `codegraph status --json` in the four modes |
| F10 | The module key is stored in the file records of a store, for the names that a file waits for. No command prints it | `internal/schema/graph.proto:193-227` |
| F11 | Other extractors take a module from the source and replace the key of discovery: Java, C#, Kotlin and PHP. TypeScript gets its path settings through a side channel | `extract/languages_java.go:82`, `mainstream/kotlinextract/kotlinextract.go:71`, `rustextract/types.go:38-40` |
| F12 | C links a quoted include to a file with the view of all files. It stores the link, waits on each nearer candidate path, and reparses the dependents in a sync | `symbols/includes.go:18-126`, `indexer/sync_includes.go:10` |
| F13 | An `impl Trait for Type` block gives an `embeds` reference with the bare trait name. `resolveRef` looks for a bare name in the file and in its module only, so an imported trait gets no `implements` edge. The prototype left the 3 `implements` edges of ripgrep as they were | `rustextract/rustextract.go:270-279`, `resolve/resolver.go:324-341` |

## Assumptions

<!-- A1, A2. The status is open, tested, accepted or broken. The memory is the id of the engram record, or none: <reason> -->

| id | assumption | if false | status | evidence | memory |
|---|---|---|---|---|---|
| A1 | The place of a file under the source directory of its crate gives its module path. No `mod` declaration is read | A file gets a key that no `use` path names, and each import of it misses | tested | F14, F15: on two corpora each miss is a re-export, a `#[path]` attribute or an `include!` | none: the design and the capability matrix hold it |
| A2 | A `use` path names a module, or else an item of the module before its last segment. The module reading comes first, because a module and a type share one namespace | A leaf resolves to the wrong one of the two | tested | F6, F14, and P2 and P3 read a path in this order | none: the design holds it |
| A3 | A line scan of `Cargo.toml` reads the package name, the name and the path of `[lib]`, and the path of each `[[bin]]`, `[[test]]`, `[[bench]]` and `[[example]]` | A crate gets a wrong key. Imports of it from other crates miss | tested | F14: the 14 manifests of both corpora, with `[[bin]] path` and `[[test]] path` in ripgrep (F4) | none: the design holds it |

## Choices

<!-- C1, C2. A thing that the change leaves out is a choice too. decided is operator or agent. hard (hard to undo), notice (the operator notices it in use) and shown (the operator saw it) are yes or no -->

| id | question | answer | decided | hard | notice | shown |
|---|---|---|---|---|---|---|
| C1 | What is the module key of a Rust file? | "Real Rust paths as keys": the crate name and then the module path, read from each `Cargo.toml`. A `use` path is then a key | operator | yes | no | yes |
| C2 | Are glob imports and re-exports in this change? | "Neither, file follow-ups". Issue 512 holds the glob imports, and issue 513 holds the re-exports | operator | no | yes | yes |
| C3 | What happens to the false edge of F7? | "Own issue and fix PR". Issue 511 holds it, and its fix comes before this change | operator | no | yes | yes |
| C4 | Who makes a key from a `use` path? | The extractor. It replaces `crate`, `self` and `super` with the key of its file, which it has (K1), and it gives pass 2 the full path of each name that a reference uses. The sync gets no new rule | agent | no | no | no |
| C5 | How does pass 2 read the path of a call? | The path before the last name is a type when its module declares that type, and a module otherwise. An imported function is the function with that name in the module before it. A type name with a path names the type in that module only | agent | no | no | no |
| C6 | Which key does a file outside the library get? | The files of `src/bin`, `tests`, `benches` and `examples`, and of the directory of a target path in the manifest, get the crate key `<library>/<directory>`, which no `use` path can name. `src/lib.rs` and `src/main.rs` of one package share the crate key. A file in no source directory of its package keeps its path as its key | agent | no | no | no |
| C7 | How does discovery find the manifests? | For each file it reads the `Cargo.toml` files on the way up to the root, one time each, with a line scan. It walks no tree of its own and adds no TOML library (K2). A root with no `[package]` section is no longer a failure (F18). C13 says which line helpers the scan uses | agent | no | no | no |
| C8 | Which declarations give imports? | Each `use`, each `extern crate` and each `mod x;` at the top level of a file, with `as` renames, lists and `self` in a list. A local name has a slot for a module and a slot for a `use` leaf, because `use a::b::{self, b}` gives one name to a module and to a function. A `use` in a function body or in an inline `mod` block gives no import, and C15 says what its names hide | agent | no | no | no |
| C9 | What happens to a path into a crate outside the repository? | It stays unresolved, and the file waits on it (F17). A crate that joins the repository later then resolves in a sync (K3) | agent | no | no | no |
| C10 | Does a bare name still look in other files with the same key? | No. In Rust one file is one module, so a bare name looks in its file and in its imports. The files that share a key (C6) then give each other no edge | agent | no | no | no |
| C11 | Which references use the imports? | Calls, type references, and the trait of an `impl Trait for Type` block (F13). A call with a full path, such as `crate::util::helper()`, resolves in the same way | agent | no | no | no |
| C12 | What happens to a path that goes through a private `use` of another module, or through `#[path]` or `include!`? | It stays unresolved. P3 counts 2 such leaves in ripgrep, and F15 counts 5 in serde_json. The matrix names the three forms | agent | no | yes | yes |
| C13 | Does the manifest scan share the TOML line helpers of the Codex configuration editor (F21)? | "Share the helpers": they move to a leaf package that the editor and the scan both use. The scan then reads a trailing comment, a string in single quotes and a dotted key | operator | no | no | yes |
| C14 | Where does the fix of the sync bug of F20 go? | "Own issue and fix PR": issue 519. Its fix is a precondition of this change, and the trait of an `impl` block keeps its sync scenarios | operator | no | no | yes |
| C15 | Which names of a function body hide an import, and which type positions get the full path? | Each name that a pattern binds and each nested `fn` hide an imported function for a bare call. A name of a body-level `use` hides the import for a bare call and for a path. A parameter, a `let`, a closure parameter, a struct expression and a field of a struct of the file get the full path of an imported type, and a lifetime does not change that | agent | no | yes | yes |

## Options

<!-- Two rows or more for each choice with hard: yes. One of them does not take for granted what the others do. depends on holds assumption ids, or none -->

| choice | option | depends on | source |
|---|---|---|---|
| C1 | The crate name and the module path as the key, read from each `Cargo.toml` | A1, A3 | F3, F14, P1, P2 |
| C1 | The keys of today, and pass 2 finds the file of each `use` path with a view of all files, as C does for an include | none | F12 |
| C1 | The keys of today, and an imported name resolves when one declaration in the crate has that name | none | P4 |

## Stored names

<!-- N1, N2. Each thing whose name or key is stored, and what happens for each event. "not supported: <reason>" is an answer -->

| id | name | renamed | moved | copied | merged | made again |
|---|---|---|---|---|---|---|
| N1 | The module key of a Rust file, in its file record and in each wait | A package gets another name in `Cargo.toml` and no Rust file changes: not supported. The sync does not see it (F19), and issue 518 holds the fix. `codegraph index --force` gives each file its new key | The file gets the key of its new place. A file that imports the old path stops resolving, as the code stops compiling | Each copy has the key of its own place | `a.rs` and `a/mod.rs`, or `src/lib.rs` and `src/main.rs`, share one key. Their declarations are candidates of one module | The file gets the same key again, and each file that waits on one of its names is parsed again (F17) |
| N2 | The path of an imported name, in the file record of the importing file | The same as N1: the paths of a file change with its key | The same | not supported: a path belongs to one file | not supported: a path belongs to one file | The file is parsed again, as each changed file is |

## Prior art

<!-- P1, P2. The verdict is adopt, wrap, borrow, build or not-searched. A source is an https link that was opened -->

| id | problem | verdict | queries | sources | reason |
|---|---|---|---|---|---|
| P1 | Rust module paths for each file of a workspace, with no compiler | borrow | static code indexer that resolves Rust use paths to source files without running cargo or rustc, by mapping Cargo.toml targets and module file layout to module paths | https://docs.rs/lean-ctx-engine/latest/src/lean_ctx/core/graph_index/rust_modules.rs.html | It takes the crate roots from each `Cargo.toml`, and names a workspace crate by its library name with `-` as `_`. It also reads each `mod` declaration, which this change does not do |
| P2 | The module path of a file from its place alone, and a `use` leaf read as a module first and as an item second | borrow | the same query | https://github.com/garthdb/ferrograph/blob/main/src/pipeline/modules.rs | It strips `src/`, `lib`, `main` and `mod`, makes `tests` and its like crates of their own, and probes the module before the item. It is Rust code, so only the method is taken |
| P3 | The limits of a layout resolver, measured on a real workspace | borrow | the same query | https://docs.rs/arthron/latest/arthron/track_rust/resolve/index.html | It names the same misses as F8: a path through `pub extern crate ... as`, a glob re-export, and a private `use` that a child module names |
| P4 | A resolver that keeps the path as written and resolves in a later pass | borrow | the same query | https://github.com/Graphify-Labs/graphify/issues/4439 | It deletes no edge and guesses none. Its one fallback, a name that the crate defines one time, is the third option of C1 |
| P5 | The rules of Cargo and of Rust that the mapping follows | borrow | none: the two pages are the reference for the rules | https://doc.rust-lang.org/cargo/reference/cargo-targets.html, https://doc.rust-lang.org/reference/items/modules.html | The target discovery, the `name` and `path` fields, the module source file names and the `path` attribute |

## Walkthrough

<!-- One real session of use from its first command, as a list, with each visible thing -->

- The operator installs the release that holds this change and runs `codegraph sync` in a checkout of ripgrep 16.0.0. The store has an older extractor revision, so the sync rebuilds it one time, as issue 492 specifies.
- `codegraph callers trim_ascii_prefix` on `main` lists one caller, a method of the same name that calls itself (F7). After issue 511 it lists none. After this change it prints:

  ```text
  trim_ascii_prefix has 2 caller(s):
    StandardImpl.trim_ascii_prefix (method) crates/printer/src/standard.rs:1594
    StandardImpl.write_line (method) crates/printer/src/standard.rs:1201
  ```

  `standard.rs` imports the function with `use crate::util::{...}`, and the function is in `crates/printer/src/util.rs`.
- `codegraph status` shows more call edges: 1,003 become about 1,630 (F5).
- `codegraph callers ColorSpecs` still misses the uses in `crates/core`, because `grep::printer` is a re-export (C2, issue 513).
- The operator adds `use crate::util::helper;` and a call to a file and saves it. The next sync adds the edge. Then the operator adds `helper` to `util.rs` in a later edit, and the sync parses the waiting file again (F17).

## Risks

<!-- R1, R2. The outcome is tested, designed-out or accepted -->

| id | risk | outcome | evidence |
|---|---|---|---|
| R1 | A sync gives another graph than a full index after a Rust file appears, changes or goes away (K3) | designed-out | C4 and C9: a Rust path names one thing, so the waits of F17 cover each case. The tasks need a sync test against a fresh index |
| R2 | An existing store keeps the old keys and misses the new edges (K4) | designed-out | The extractor revision of issue 492 rebuilds the store one time. The implementation waits for it on `main` |
| R3 | `src/lib.rs` and `src/main.rs` share a key, and a bare call in one reaches a function of the other | designed-out | C10 |
| R4 | Each import of an outside crate is a stored wait that never resolves | tested | F8: 315 leaves in about 100 files of ripgrep. A wait is one small record of its file |
| R5 | A manifest that the line scan cannot read gives a wrong key | designed-out | A wrong key names no file of another crate, so imports miss and no edge is wrong. The matrix names the forms that the scan reads (A3) |
| R6 | A change of `Cargo.toml` alone moves the keys of Rust files, and the sync does not follow it (F19) | accepted | The operator: "File a bug, keep #344 narrow". Issue 518 holds the fix, and the design names the limit |
| R7 | A sync keeps an inheritance edge to a removed node (F20), and the trait of an `impl` block now resolves across files | designed-out | C14: the fix of issue 519 is a precondition in the tasks, and the sync test has a case for a trait file that goes away and for one that moves |

## Attack

<!-- The session attacks its own record. looked at names the rows and files that you read for the check. found is none, or ids of ## Objections -->

| check | looked at | found |
|---|---|---|
| premise | C1, C4, C6, C7, the three options of C1, N1, N2, `extract/languages_rust.go`, `discover/discoverexclusion.go:271-303`, `indexer/sync.go:137-161` | O1, O3, O4 |
| old-data | K4, R2, N1, F10, F16 | none |
| evidence | A1 to A3 against F6, F14 and F15. C1, C2 and C3 against the answers of the operator in the conversation | none |
| cells | C4 to C12, F10 for `notice`, issue 492 for `hard` | none |
| undecided | The walkthrough, the parts, R1 to R5, `rustextract/rustextract.go:185-238` | O2, O5 |
| unasked | C10, C11 and the trait part against the question and issue 344 | none |
| prior-art | P1 to P5 and the text of each source | none |
| contradiction | K1 against C4, K2 against C7, C6 against C10, C9 against R4 | none |

## Objections

<!-- O1, O2. What the attack found. A point that a builder can settle alone is no objection. against is a row id. The answer is fixed, refuted or accepted. shown is yes or no -->

| id | against | claim | answer | evidence | shown |
|---|---|---|---|---|---|
| O1 | C1 | Two packages of one repository can have the same library name, for example a vendored copy of a crate. Their files then share keys, and an import of that name has the declarations of both packages as candidates | accepted | The operator: "Accept, name it as a limit". The capability matrix names it | yes |
| O2 | C8 | `extern crate a as b;` gave no import in the first draft of C8, so a path through `b` did not resolve | fixed | C8 now reads `extern crate` at the top level of a file. `pub extern crate` as a re-export stays in issue 513 | no |
| O3 | C4 | The first draft of C4 said that a sync parses a file again when its key changed. The store holds no key to compare (F19), so a builder cannot do that | fixed | C4, N1 and R1 no longer promise it. R6 holds the gap, and issue 518 holds the fix | yes |
| O4 | C4 | C4 says that the sync gets no new rule. The plan review found that a sync does not parse a file again after the file of its trait goes away (F20) | fixed | C14 and R7. The rule comes with the fix of issue 519, and this change edits no sync code | yes |
| O5 | C8 | The first draft of C8 kept one path for each local name, so `use a::b::{self, b}` lost the module or the function. It also let a name that a pattern binds resolve through an import | fixed | C8 now has two slots, and C15 names what hides an import | yes |

## Not yet specified

<!-- What is still open, as a list. None. when nothing is -->

None.
