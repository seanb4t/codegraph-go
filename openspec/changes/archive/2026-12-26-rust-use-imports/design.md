# Design

## Context

See `proposal.md` for the reason. Four facts of the code shape the approach.

- The Rust extractor reads one file. It gets the module key of the file and its path, and nothing about other files (`internal/indexer/mainstream/rustextract/rustextract.go`).
- Discovery asks a language for one descriptor for the index root, and then for the module key of each file (`internal/indexer/discover/discoverexclusion.go`). Today the Rust key comes from the `Cargo.toml` of the root only (`internal/indexer/extract/languages_rust.go`).
- Pass 2 resolves a reference through `FileResult.Imports`, a map from an alias to a module key. A call that does not resolve leaves one wait: a module key and a name. A later sync that declares that name in that module parses the waiting file again (`internal/indexer/resolve/resolver.go`, `internal/indexer/sync.go`).
- A node id holds the path of its file, not its module key. Two files with one key give no id twice.

The project adds no dependency and runs no Cargo command. The implementation needs the indexer revision of issue #492, the fix of issue #511 and the fix of issue #519 on its branch.

## Goals / Non-Goals

**Goals:**

- A `use` path, and a path in a call or a type, names the same file that the Rust compiler reads for it, for the layouts that Cargo finds with no extra attribute.
- A reading that the indexer cannot make gives a miss. It never gives an edge to another declaration of the same name.
- A sync after a change to Rust files gives the graph of a full index.
- Pass 2 changes for Rust only.

**Non-Goals:**

- The module tree that the `mod` declarations of a crate build. The place of a file gives its module path.
- A change to the `imports` references and the package nodes that a `use` leaf gives today.
- A new rule for the sync.

## Decisions

### D1: The module key of a Rust file

The key is the crate of the file and then its module path, with `::` between the names.

1. The package of a file is the nearest directory above it, up to the index root, whose `Cargo.toml` has a `[package]` section. A file with no package keeps its path as its key, as a Rust file does today in a tree with no root manifest. So does a file whose manifest cannot be read, or gives no name that a crate can have, such as the `{{project-name}}` of a template. The search stops at that manifest, because the package above it does not hold the file.
2. The library name `L` of a package is the `name` of its `[lib]` section, or else the package name with each `-` as `_`.
3. A package has source directories, and each one has a crate key:

   | source directory | crate key | root files |
   |---|---|---|
   | the directory of the `path` of `[lib]`, or else `src` | `L` | that path, or else `src/lib.rs` |
   | `src` | `L` | `src/main.rs` |
   | the directory of the `path` of a `[[bin]]`, `[[test]]`, `[[bench]]` or `[[example]]` section | `L/<directory>` | that path |
   | `src/bin`, `tests`, `benches`, `examples` | `L/<directory>` | none, unless a section names one |

   A directory that is also the library directory keeps the key `L`, and the path that a section names there is one more root file. `<directory>` is the path of the directory under the package, or `.` for the package directory itself. A target path is cleaned first, so `./src/main.rs` is `src/main.rs`. A target path that is absolute or that leaves the package is ignored.
4. A file belongs to the longest source directory that holds it. With `path = "lib.rs"` in `[lib]`, the package directory is the library directory, and each file of the package in no longer source directory belongs to it. A file of a package in no source directory, such as `build.rs` beside a `src` directory, keeps its path as its key.
5. A root file has the crate key as its module key. Each other file has the crate key, then `::`, then its path under the source directory with `::` for each `/`, with no `.rs`, and with no last `mod`.

6. Cargo makes each file directly in `src/bin`, `tests`, `benches` and `examples` a root file, and each `main.rs` one directory below. These files keep the key of step 5, such as `L/tests::json`, because a file that a section names can also hold `tests/json.rs` as its module. The extractor knows them from their key and their path. In such a file, `crate` names the directory key `L/tests`, or `L/src/bin::x` for `src/bin/x/main.rs`, and `mod common;` names a module below it. A function or a type that a root file declares comes before one of another file with the same path, for `crate::f` and for `self::f`.

So `crates/ignore/src/walk.rs` gets `ignore::walk`, `src/text/mod.rs` gets `L::text`, and `tests/json.rs` gets `L/tests::json`. A crate key with a `/` is one that no `use` path can name, which is right: no other crate can import a binary, a test, a bench or an example.

The key depends only on the path of the file and on the manifests above it. It does not depend on which other Rust files exist.

Alternatives. The keys of today, with a search for the file of each `use` path in pass 2: the search needs the crate of each file anyway, and the stored waits need a key that a later file can match. The keys of today, with a match by name in the crate: it guesses, and the second goal forbids that. A read of each `mod` declaration to build the real module tree: it needs a pass over all files before the first key exists, and the layout rules above give a key to each file of both measured repositories with no two files on one key.

### D2: Reading the manifests

- The Rust descriptor is always present. It holds the index root and a cache from a directory to what its `Cargo.toml` says. The module key function reads the field of its descriptor, walks from the directory of the file up to the root, and reads each manifest one time. It adds no walk of the tree, so the exclusions of discovery hold.
- The reader is a line scan in `internal/indexer/extract/rustmanifest.go` (new), and `readRustDescriptor` moves there. It reads the section headers, the `name` of `[package]`, the `name` and the `path` of `[lib]`, and the `path` of each `[[bin]]`, `[[test]]`, `[[bench]]` and `[[example]]` section.
- The scan builds on the line helpers that `internal/agents/toml.go` has for the Codex configuration: the split into lines, the header path, the key and the value of a line, the trailing comment, the two string forms and the state of a string on several lines. They move to the leaf package `internal/tomlline` (new), and `internal/agents/toml.go` calls them there. The table editor stays in `internal/agents`. So the scan reads a comment after a header or a value, a string in single quotes, and a dotted key such as `lib.path`, and it skips the lines of a string on several lines.
- The scan does not read an inline table, such as `lib = { path = "x.rs" }`, or the `autobins` family of settings. A manifest in one of these forms gives a key that names no file of another package, so imports miss and no edge is wrong.
- `ModulePath` of the descriptor gives the package name of the root manifest, or an empty string. Discovery reads that value for Go only.
- The module key function has one caller, the file loop of discovery, so the cache needs no lock.

Alternatives. `cargo metadata` gives the exact targets, and the project runs no Cargo command. A TOML library reads each form, and the project adds no dependency for a few fields. A scan of its own in the Rust file repeats the comment and string handling that the Codex editor already has, and the operator chose the shared helpers.

### D3: The names that the declarations of a file give

One walk of a `use` tree gives each leaf: its written path, its local name, and whether it is a glob, an `as _` or a `self` in a list. It replaces the walk of `emitUseTree`. The `imports` references of today and the table below both read its leaves, so the references stay as they are.

The extractor builds one table for a file, in `internal/indexer/mainstream/rustextract/names.go` (new), before it reads a struct field or a function. Rust has one namespace for modules and types and one for functions, so a local name has two slots:

| slot | filled by | value |
|---|---|---|
| module | `mod x;` with no body | the key of the file and then `::x`, or the crate key of D1 step 6 and then `::x` |
| module | `extern crate a as b;` | `b` stands for `a` |
| module | `self` in a list, such as `use a::b::{self}` | the path of the list |
| module | an inline `mod x { }` | no path: the name is blocked |
| leaf | each other `use` leaf at the top level, with or without `pub` | the path of the leaf |

A leaf in a list gets the path of the list before it, and `as` gives the local name. A glob leaf and an `as _` leaf fill no slot. A leaf whose path has no full form, such as one through an inline module, blocks its name, so a crate of that name does not take its place. The first declaration that fills a slot keeps it.

A type or a function that the file itself declares hides an import of its name. The compiler takes both only when the import gives another kind of name, such as the derive macro of `use thiserror::Error;` beside `pub enum Error`. A declared function hides no module.

The first name of each path becomes a full path:

| first name | becomes |
|---|---|
| `crate` | the crate key of the file, which is its module key up to the first `::` |
| `self` | the module key of the file |
| `super` | the module key of the file with its last name removed, one name for each `super` |
| a name with a path in the module slot | that path |
| a blocked name | nothing: the path has no full form |
| any other name | itself: the name of a crate |

A `super` in a file whose key is one name has no full form either. A path of a `use` declaration reads the module slot first, and then the path of another leaf with that local name: after `use crate::a;`, `use a::b;` gives `b` the path `<crate>::a::b`. A chain of three such declarations blocks the name. A path with a leading `::` starts at the crates, also when only the list has it, as in `use ::{a::b};`. So `mod walk; pub use walk::walk;` gives `walk` the module `<key>::walk` and the leaf `<key>::walk::walk`.

### D4: A reference carries its full path

The extractor writes each reference that uses a name of the table in the form that pass 2 reads for the other languages. Each module path that a reference names is also an entry of `FileResult.Imports` with itself as its value, as `internal/indexer/csharpextract/csharpextract.go` does for a qualified name.

Two sets of names of a function body hide the table:

- **The value names.** Each identifier that a pattern binds: in a parameter, a `let`, a `for`, a `match` arm, an `if let`, a `while let` and a closure parameter, also inside a tuple, a struct or a reference pattern. Each nested `fn` name counts too. A value name hides the leaf slot for a bare call. It does not hide a module, so `let flags = flags::parse();` still reads `flags` in the table.
- **The body imports.** Each local name of a `use` declaration inside the body. A body import hides both slots. A path that starts with one has no full form, and a bare call of one gets the alias of `goextract.UnknownAlias`, so it gets no edge. The name of a type or of a module that the body declares counts as a body import, because it hides an import in the same way. So does the name of an `extern crate` declaration in the body.

Both sets hold for the whole function.

- **A bare call.** The reference of a called name with a path in the leaf slot gets the last name of that path as its name and the path before it as its alias. The path must have two names or more, and the name must be in neither set. This is the form that `internal/indexer/pyextract/pyextract.go` gives a `from m import f as g`.
- **A path call.** The extractor makes the path before the last `::` a full path: its first name reads `crate`, `self` and `super`, then the module slot, then the leaf slot, and is else the name of a crate. It never reads the variables of the function. The reference gets the full path as its alias and as its receiver type. This is the form that `goextract.Receiver` in `internal/indexer/goextract/typeenv.go` gives an imported name: pass 2 reads it as a type first and as a module second. A path of one name that fills no slot, such as `Line` in `Line::new()`, gets the same form. A path of `crate`, `self` and `super` alone always names a module, so its reference gets the alias and no receiver type: `crate::new()` in the crate `grep` never names a type `grep` of the file. A path with no full form gets the alias of `goextract.UnknownAlias`, which matches no import, so the call gets no edge. `Self`, a path with type arguments and a path in angle brackets stay as today. The module of a full path holds no `r#`, because the name of a file has none. The last name keeps it, because it can be a declaration such as `struct r#type`, whose node has that name. And `extern crate self as name` gives the crate of the file.
- **A type.** The extractor declares a name with a type for a parameter, a `let` declaration, a closure parameter, a struct expression and a struct field. A type whose first name fills a slot, or is `crate`, `self` or `super`, gets the full path in place of the written one. The extractor removes a lifetime after `&`, so `&'a Line` and `&'a mut Line` name `Line`. The reference marks and the type arguments around the name stay. A type of one name that fills no slot stays as written. A type whose path has no full form, or holds type arguments or angle brackets before its last name, is declared with no type, so a method call on it gets no edge. A field expression takes the type of the field in the struct of the file that is the type of its value, also when that type is written as `Self` or with the path of the file, so a parameter with the name of a field does not matter. The fields of a tuple struct have their indexes as names. A nested function has its own parameters and locals.
- **The receiver of a method call.** A name with a known type gives that type, as today. A name that a pattern binds and that has no known type gives `goextract.LocalAlias`. Any other name, such as a unit struct, is read as a type is. The extractor never looks a receiver up in `FileResult.Imports`, because an entry there is a module path and the receiver is a value: `printer.trim()` never names the crate `printer`.
- **The trait of an `impl` block.** The `embeds` reference gets the name of the trait and the module of its path as its alias.

The type of an `impl` block stays as written, so an `impl` block in another file than its type gives its type no method. An `impl` block whose type has a path to another module, such as `std::io::Error`, gives nothing to a type of the file with the same last name: its methods get no `contains` edge, its trait gives no edge, and its `self` has no type.

### D5: Pass 2 reads a Rust path

A new predicate beside `implicitThis` in `internal/indexer/resolve/resolver.go` names the languages whose aliases are paths. It is true for Rust only.

- **A type** (`findType`). A type text with a path names the type of that name in the module of that path, and no other. A type text of one name names the declaration of the file that is in scope, and no other. A filled return type names the type of that name in the module where it was written, and no other. A filled return type with a path that starts with `crate`, `self` or `super` names the type at that path, read from the module where it was written. Any other path names no type, because its first name needs the imports of another file. `crate` names no type in a module of a crate key with a `/`, because that file can be a root file of its own. The lookup by an import of the same name and the lookup in the whole module do not run. The rule is a branch of its own at the start of `findType`, before the rules for the qualifier of a type in Go, TypeScript and Java.
- **A path call.** A path that names a type sends the call to the members of that type. Any other path is a module, and the candidates are the declarations of that name in that module with the methods removed, through `bareTargets` of the fix of #511. A Rust module and a Rust type cannot have the same path, so the order of the two readings changes no result.
- **A bare call of an imported name** takes the existing branch for an alias. Its candidates lose their methods in the same way.
- **The waits.** A path call that resolves by neither reading waits on the module of each reading: the path for a function, and the path before its last name for a method of a type. Both waits have the name of the call, so `callOutcome` gets a second module beside `waitModule`. The `pendingRef` of `internal/indexer/resolve/calls.go` holds a list of waits in place of one, and `internal/indexer/resolve/units.go` stores each of them. This is apart from `pathWait`, which belongs to the receiver path of a call, and the Rust extractor gives no receiver path. A wait on the key of the file itself is stored like each other wait, because a second file can have the same key.

Alternatives. The form of Python and TypeScript alone, `Imports[local] = module`: one alias cannot say whether the last name of `use a::b` is a module or an item, and Rust code uses both forms on most lines. The raw path in `Imports` with a split at each site that reads the map: it changes each of those sites for each language. A view method that says whether a module exists, to choose one reading at once: a later sync can add that module, so the file must wait on both readings anyway.

### D6: A bare name stays in its file

For Rust, the last step of a bare call and of a bare reference keeps only the candidates of the file itself. A name that the file imports resolves through D4 before that step.

Two files can have one key, with D1 and also today: the key function of today drops `lib`, `main` and `mod`, so `src/lib.rs` and `src/main.rs` share a key, as `a.rs` and `a/mod.rs` do. Between two such files these edges of today go away: the edge of a bare call, the edge of a bare type reference, and the `contains` edge of an `impl` block for a type of the other file. The first two are false edges, because Rust resolves no bare name across those files. The third is the limit that D4 names for each other pair of files.

Three places read the reference from a method to its type in another file: `internal/indexer/resolve/types.go`, `internal/indexer/symbols/declarations.go` and `internal/indexer/sync_methods.go`. So the Rust extractor gives no such reference, and none of the three needs a rule for Rust. The method keeps its node and has no `contains` edge.

### D7: The sync

This change does not edit `internal/indexer/sync.go`. A sync counts a name as new under the module key of the file that declares it. Each miss of D5 waits on that pair:

| the reference | resolves after | the wait |
|---|---|---|
| a call of an imported function | the module gains the function | the module, the function |
| a path call, read as a module | the module gains the function | the path, the function |
| a path call, read as a type | the file of the type gains the method, or the module gains the type with its method | the path before its last name, the method |
| a method call on a value of an imported type | the same | the module of the type, the method |
| the trait of an `impl` block | the module gains the trait | the module, the trait |

A file that goes away takes its nodes with it. The sync parses each file that had a `calls` or a `references` edge to one of them. It does not yet parse a file that had an inheritance edge to one, such as the `embeds` edge of an `impl` block to its trait. That is issue #519, which exists for Python and TypeScript today, and its fix is a precondition of this change. A file that moves is a file that goes away and a file that appears.

The model of `TestSyncEqualsFreshIndex` in `internal/indexer/sync_property_test.go` gets Rust files with imports and with an `impl` of an imported trait, so each generated sequence of edits compares a sync with a fresh index.

A change of `Cargo.toml` alone moves the keys of files that the sync does not parse. The store holds no key to compare, and the same gap exists for `go.mod` today. Issue #518 covers it.

### D8: The capability matrix and the rebuild

- The Rust entry of `internal/indexer/capability/matrix.go` loses the gap that says `use` declarations never give imports. It gains gaps that name what resolves through a path and each limit of the section `Not covered`. `docs/LANGUAGE-CAPABILITY-MATRIX.md` and the package comment of `internal/indexer/mainstream/rustextract/types.go` say the same.
- The module key of each Rust file changes, so a store of an older release holds stale keys. The change edits files under `internal/indexer`, so `task indexer:revision` gives a new indexer revision, and the first sync of the new release rebuilds each store one time, as #492 specifies.

## Risks / Trade-offs

- [A manifest edit with no source edit leaves a store behind] → Issue #518. Until its fix, `codegraph index --force` gives the new keys. The matrix names the limit.
- [The line scan misreads a manifest] → The key then names no file of another package, so the result is a miss. The matrix names the forms that the scan reads.
- [The move of the line helpers changes the Codex configuration edit] → The helpers move with their tests and keep their behavior, and the tests of the table editor in `internal/agents` stay as they are.
- [A file keeps more waits] → An import of a crate outside the repository never resolves, so its wait stays. The workflow follow-up of `tasks.md` asks for the count of unresolved names of both corpora, before and after, in the implementation pull request.
- [Two root files of one package declare the same name] → A path such as `crate::run` from a module can name either one, and pass 2 picks one. Section `Not covered` names it.
- [The numbers of the benchmark and the golden files of Rust change] → The change adds edges and changes each Rust module key. The golden task records the new files, and no golden of another language changes.
- [A path of one name, such as `Vec::new()`, is now read as a crate root too] → No file has the key `Vec`, so the result is a miss, and the wait names `Vec` in place of the key of the file.

## Migration Plan

No flag and no command. The new indexer revision rebuilds each store on its first sync. A rollback is a revert of the change: the older release refuses the newer store and names both ways out, as #492 specifies.

## Requirement map

| Requirement | Decision |
|---|---|
| A Rust path names the files of the crate that a manifest declares | D1, D2, D3 |
| A Rust target file that Cargo finds is the root of a crate | D1, D3 |
| A Rust manifest with no usable name gives its files no crate | D1 |
| A call to an imported Rust function gets its call edge | D3, D4, D5 |
| A Rust call through an imported module or type gets its call edge | D3, D4, D5 |
| A Rust call with a full path gets its call edge | D4, D5 |
| An imported Rust type resolves where a type is written | D4, D5 |
| The result of a Rust call has the type that its function names | D5 |
| A Rust import that the indexer does not follow gives no edge | D3, D5 |
| A bare Rust name resolves in its file and through its imports only | D6 |
| A sync resolves Rust imports as a full index does | D7 |

## Reuse

- The manifest reader in `internal/indexer/extract/rustmanifest.go` (new) reads lines with `internal/tomlline` (new), which holds the line helpers that move out of `internal/agents/toml.go`. `readRustDescriptor` of `internal/indexer/extract/languages_rust.go` moves to the reader.
- The descriptor that carries state for the module key function follows `internal/indexer/extract/languages_python.go`, whose module key function reads a field of its descriptor. The state stays in the descriptor value, and no package variable holds it.
- The table of names in `internal/indexer/mainstream/rustextract/names.go` (new) reads the leaves of the one walk that replaces `emitUseTree` in `internal/indexer/mainstream/rustextract/rustextract.go`, and it follows the origin map of `internal/indexer/pyextract/pyextract.go`.
- A module path as an entry of `FileResult.Imports` with itself as its value follows `internal/indexer/csharpextract/csharpextract.go`.
- The alias that is also the receiver type follows `goextract.Receiver` in `internal/indexer/goextract/typeenv.go`.
- The predicate for path aliases follows `implicitThis` in `internal/indexer/resolve/resolver.go`, and the method filter is `bareTargets` of the same file.
- The sync test and `TestCIncludeSyncEquivalence` call one helper for their case loop. It moves out of `internal/indexer/sync_cinclude_test.go` and uses `syncStep`, `edit`, `drop` and `requireSyncEqualsRun` as they are. The property model is the one of `internal/indexer/sync_property_test.go`.
- The scenario tests use `indexTree` as `internal/indexer/rustself_test.go` does.

## Invariants

- I1: The module key of a Rust file depends only on its path and on the `Cargo.toml` files above it. Other Rust files, and the order of the calls, do not change it. Enforced: `internal/indexer/extract/rustmanifest.go`. Test: `TestRustModuleKeyProperty`.
- I2: The manifest scan does not fail on any bytes, and each crate key that it gives holds no `::`. Enforced: `internal/indexer/extract/rustmanifest.go`. Test: `TestRustManifestScanProperty`.
- I6: A name that a function body binds or imports never resolves through a top-level import of the file. Enforced: `internal/indexer/mainstream/rustextract/names.go`. Test: `TestRustImportedFunctionCalls`.
- I7: The Codex configuration edit gives the same bytes as before the line helpers moved. Enforced: `internal/agents/toml.go`. Test: `TestSpliceTOMLTable_ReplacesOnlyExistingBlock_PreservesEverythingElse`.
- I3: A sync leaves the same nodes, edges and unresolved names as a fresh index of the same tree, for each sequence of adds, edits and deletes of Rust files that import from each other. Enforced: `internal/indexer/resolve/resolver.go`. Test: `TestSyncEqualsFreshIndex`.
- I4: A call through a module path never gets an edge to a method. Enforced: `internal/indexer/resolve/resolver.go`. Test: `TestRustPathCalls`.
- I5: A tree with no Rust file gives the same graph as before the change. Enforced: `internal/indexer/resolve/resolver.go`. Test: `TestLinkUnitsMatchGolden`.

## Not covered

- A glob import. Issue #512 covers it. Until then a name that a glob import gives can reach another declaration in two cases. After `use crate::util::*;` in a function body, `helper()` reaches a `helper` that the file declares or imports, and Rust calls the one of `util`. A first name of a path that a glob import gives, such as `printer` in `printer::trim()`, reaches a crate `printer` of the repository. To give no edge in each function with a glob import would drop right edges, such as those after `use Kind::*;`. The operator accepted this limit.
- A `use` path of the 2015 edition in a file that is not a root of its crate. There `use util::helper;` starts at the crate root, and the extractor reads `util` as a crate, so the path misses. When a crate of the repository has that name, the path reaches it. The operator accepted this limit.
- A path through a `pub use`, a `pub extern crate ... as`, or a private `use` of another module. Issue #513 covers it.
- A chain of three `use` declarations of one file in which each path starts with the name of the next one. The name of the first one is blocked.
- A module that a `#[path]` attribute or an `include!` places, and a module that a macro generates. The file gets the key of its place on disk.
- A `use` declaration in a function body, and each item of an inline `mod` block. The extractor does not follow them. A name that one of them gives resolves to nothing, as D3 and D4 say.
- A crate outside the repository, and a crate of the repository that a dependency line gives another name with `package = "..."`. A crate outside the repository with the library name of a crate in it, such as a published version of that crate, reaches the one in the repository.
- Two packages of one repository with the same library name. An import of that name has the declarations of both as candidates. The operator accepted this limit.
- Two root files of one package that declare the same name, such as `run` in `src/lib.rs` and in `src/main.rs`. A path to that name from a module of the package can name either one. The same holds when one root re-exports the name and the other declares it: with `pub use crate::app::run;` in `src/lib.rs`, `mylib::run()` reaches a `run` of `src/main.rs`. The operator accepted this limit.
- A change of `Cargo.toml` with no change to a Rust file. Issue #518 covers it.
- A `Cargo.toml` above the index root. A file whose package is above the root keeps its path as its key.
- A manifest that writes `[lib]` or a target as an inline table, and a package that turns off target discovery with `autobins`, `autotests`, `autobenches` or `autoexamples`.
- A path that starts with `crate` in a module file of a target that has a directory of its own, such as `src/bin/x/util.rs`. It names the directory `src/bin`, so it misses, or reaches a module of another binary there. The key of the file does not say that `src/bin/x/main.rs` exists.
- An `impl` block in another file than its type. Its methods do not join the type. Today they join it only between two files with one key, such as `a.rs` and `a/mod.rs`, and D6 ends that. A sync could not follow them, because the wait of a method call names the module of the type.
- A field of the result of a call, such as `p.line` after `let p = Page::new();`. Pass 2 gives the type of the call, and only pass 1 knows the fields, so a method call on the field gets no edge. The operator accepted this limit.
- A name that a function declares twice with different types, such as a parameter `line: &str` and then `let line: Line`. The extractor keeps one type for a name in a function, so the name has no type, and a method call on it gets no edge. The operator accepted this limit.
- A field of a struct that another file declares. The extractor reads the fields of the structs of its own file only, as today.
- Two `use` leaves of one file that give the same local name, one for a module or a type and one for a function, with no `self` in a list. The first one counts, and a reference that needs the second one misses.
- A method call on the result of a function whose return type is a type that the file of the function imports. The type is looked up in the module of that file. With two root files of one package, that module holds the types of both.
- A path with type arguments, such as `Vec::<u8>::new()`, and a path in angle brackets, such as `<T as Trait>::f()`.
- A local that shadows an imported name in one block only. The extractor keeps one set of locals for a function, so the import is hidden in the whole function.
