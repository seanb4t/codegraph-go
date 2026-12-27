# Proposal: resolve Rust names through `use` declarations

Issue: #344

## Why

Rust code imports most of what it calls. The Rust extractor records each `use` declaration as an `imports` reference and gives pass 2 no imports to resolve with. A call to an imported function, a call through an imported module or type, and a call with a full path such as `crate::util::helper()` then get no call edge. `codegraph callers`, `callees`, `impact` and `affected` miss most Rust calls that cross a file. The capability matrix calls this gap deliberate.

The module key of a Rust file is also no Rust path today. A file of a workspace member gets a key such as `ripgrep::crates::ignore::src::walk`, which no `use` path names.

A prototype fills the imports of each file. ripgrep goes from 1,003 call edges to about 1,630, and serde_json from 456 to 508. Of the 704 changed edge lines of ripgrep, 684 have the callee as a call on the cited line, and the other 20 are method chains that start on that line.

## What Changes

- The module key of a Rust file becomes its Rust path: the library name of its crate and then its module path, such as `ignore::walk`. The indexer reads the crate from the nearest `Cargo.toml` above the file, also in a workspace with many crates. It reads the package name, the name and the path of the library, and the path of each binary, test, bench and example target.
- The extractor gives pass 2 the imports of a file: each `use` leaf and each `extern crate` at the top level of the file, with `as` renames and lists, and each child module that the file declares with `mod`.
- A call to an imported function gets its call edge. A call through an imported module, such as `util::helper()`, and a call through an imported type, such as `Line::new()`, get their edges too.
- A call with a path of several segments resolves in the same way: a path that starts with `crate`, `self` or `super`, with a child module, or with the name of a crate of the repository.
- A type that an import names resolves in a type position: a parameter, a `let`, a struct expression and a field of a struct of the file. A method call on such a value gets its edge. The trait of an `impl Trait for Type` block resolves through an import too.
- A bare name in a Rust file resolves in its file and in its imports. It no longer resolves in another file that has the same module key.
- After a Rust file is added, changed or deleted, a sync gives the same graph as a full index. A file that imports a name that no file declares yet is parsed again after a file declares it.
- The capability matrix names what resolves through an import and what does not.

Out of scope:

- A glob import, such as `use crate::util::*`. Issue #512 covers it.
- The `use` paths of the 2015 edition, which start at the crate root.
- A path through a re-export, such as `pub use` and `pub extern crate ... as`. Issue #513 covers it. A path through a private `use` of another module stays unresolved with it.
- A module that a `#[path]` attribute or an `include!` places. Its file gets the key of its place on disk.
- A `use` declaration in a function body or in an inline `mod` block. The indexer follows the top level of a file only. A name that such a declaration gives resolves to nothing, and never to another declaration of that name. A glob import in a function body is the exception, until issue #512 is done.
- A crate outside the repository, such as `std` or a dependency from a registry. No file of it is indexed.
- An `impl` block in another file than its type. Its methods do not join the type today, and this change keeps that.
- Two packages of one repository with the same library name. An import of that name has the declarations of both as candidates.
- A change of `Cargo.toml` with no change to a Rust file. A sync does not see that the module keys moved. The same gap exists today for `go.mod`, and issue #518 covers it for each language.
- The `imports` references that the extractor writes for each `use` leaf. They stay as they are.
- The false edge of a bare call to a method of the same name. Issue #511 covers it, and its fix lands before this change.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `graph-index`: new requirements for the crate of a Rust path, for calls to imported names, for calls through an imported module or type, for calls with a full path, for imported types and traits, for the imports that the indexer does not follow, and for the sync.

## Impact

- `internal/indexer/extract/languages_rust.go`: the module key of a Rust file comes from the manifests above it. The module key of each Rust file in a store changes.
- `internal/indexer/mainstream/rustextract`: the names that the declarations of a file give, and the full path of each call, type and trait that uses one.
- `internal/indexer/resolve`: pass 2 reads the path of a Rust call or type. No other language changes, and this change edits no sync code. The sync must parse a file again after the file of its trait goes away, which is the fix of issue #519. The implementation depends on that fix.
- `internal/schema/extractor_revision_gen.go`: the indexer revision grows, so each store is rebuilt one time. The implementation depends on the implementation of #492.
- `internal/indexer/capability/matrix.go`, `docs/LANGUAGE-CAPABILITY-MATRIX.md`: the Rust rows.
- A Rust repository gets many more call edges, type references and `implements` edges. The numbers of the benchmark change.
- `internal/agents/toml.go`, `internal/tomlline` (new): the TOML line helpers of the Codex configuration editor move to a leaf package, and the manifest scan uses them. The editor keeps its behavior.
- No new dependency. The manifests are read with a line scan.
