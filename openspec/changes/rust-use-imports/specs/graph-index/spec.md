# Spec Delta

## ADDED Requirements

### Requirement: A Rust path names the files of the crate that a manifest declares

The indexer SHALL read the crate of a Rust file from the nearest `Cargo.toml` above the file that has a `[package]` section. The name of the crate SHALL be the `name` of its `[lib]` section, or else the package name with each `-` as `_`. A path that starts with that name SHALL name the module at that place under the source directory of the library. In a file of the crate, a path that starts with `crate` SHALL name a module of the same crate.

#### Scenario: A crate of a workspace

- **WHEN** `crates/printer/Cargo.toml` has the package name `grep-printer`, `crates/printer/src/util.rs` declares `pub fn trim() {}`, and `crates/core/src/main.rs` of another package holds `use grep_printer::util::trim;` and `fn run() { trim(); }`
- **THEN** `codegraph callers trim` lists `run`

#### Scenario: A library with a name and a path of its own

- **WHEN** the `[lib]` section of `Cargo.toml` has `name = "mylib"` and `path = "lib/root.rs"`, `lib/text.rs` declares `pub fn width() {}`, and `tests/t.rs` holds `use mylib::text::width;` and `fn check() { width(); }`
- **THEN** `codegraph callers width` lists `check`

#### Scenario: A module in a mod.rs file

- **WHEN** `src/text/mod.rs` declares `pub fn width() {}`, and `src/lib.rs` holds `use crate::text::width;` and `fn run() { width(); }`
- **THEN** `codegraph callers width` lists `run`

#### Scenario: A binary with a path of its own

- **WHEN** a `[[bin]]` section of `Cargo.toml` has `path = "cli/main.rs"`, `cli/flags.rs` declares `pub fn parse() {}`, and `cli/main.rs` holds `mod flags;` and `fn main() { flags::parse(); }`
- **THEN** `codegraph callers parse` lists `main`

#### Scenario: A test directory is no part of the library

- **WHEN** `src/util.rs` and `tests/util.rs` each declare `pub fn setup() {}`, and `tests/json.rs` holds `use crate::util::setup;` and `fn check() { setup(); }`
- **THEN** `check` has one call edge, to the `setup` of `tests/util.rs`

#### Scenario: A file outside each crate

- **WHEN** no `Cargo.toml` is above `scripts/gen.rs`, which holds `use crate::util::helper;` and `fn run() { helper(); }`, and `scripts/util.rs` declares `pub fn helper() {}`
- **THEN** `run` has no call edge

### Requirement: A call to an imported Rust function gets its call edge

WHEN a `use` declaration at the top level of a Rust file imports a function of the repository, a call to the local name of that function in the file SHALL get a call edge to it. This SHALL hold for a name in a list, for a name that `as` renames, and for a path that starts with `crate`, `self` or `super`. A name that the calling function declares as a local SHALL NOT resolve through the import.

#### Scenario: A name in a list

- **WHEN** `src/util.rs` declares `pub fn helper() {}` and `pub fn other() {}`, and `src/lib.rs` holds `use crate::util::{helper, other};` and `fn run() { helper(); other(); }`
- **THEN** `codegraph callees run` lists `helper` and `other`

#### Scenario: A name that as renames

- **WHEN** `src/util.rs` declares `pub fn helper() {}`, and `src/lib.rs` holds `use crate::util::helper as h;` and `fn run() { h(); }`
- **THEN** `codegraph callers helper` lists `run`

#### Scenario: A path that starts with self

- **WHEN** `src/a/b.rs` declares `pub fn f() {}`, and `src/a/mod.rs` holds `use self::b::f;` and `fn run() { f(); }`
- **THEN** `codegraph callers f` lists `run`

#### Scenario: A path that starts with super

- **WHEN** `src/a.rs` declares `pub fn helper() {}`, and `src/a/b.rs` holds `use super::helper;` and `fn run() { helper(); }`
- **THEN** `codegraph callers helper` lists `run`

#### Scenario: A local with the name of an import

- **WHEN** `src/util.rs` declares `pub fn helper() {}`, and `src/lib.rs` holds `use crate::util::helper;` and `fn run() { let helper = |x: u8| x; helper(1); }`
- **THEN** `codegraph callers helper` does not list `run`

### Requirement: A Rust call through an imported module or type gets its call edge

WHEN the first name of the path of a Rust call is a name that a `use`, an `extern crate` or a `mod` declaration at the top level of the file gives, the call SHALL resolve as the path that the declaration names. A call through a module SHALL get a call edge to the function of that module, and never to a method. A call through a type SHALL get a call edge to the method of that type.

#### Scenario: A call through a module

- **WHEN** `src/util.rs` declares `pub fn helper() {}`, and `src/lib.rs` holds `use crate::util;` and `fn run() { util::helper(); }`
- **THEN** `codegraph callers helper` lists `run`

#### Scenario: A call through a module of an imported module

- **WHEN** `src/a/b.rs` declares `pub fn f() {}`, and `src/lib.rs` holds `use crate::a;` and `fn run() { a::b::f(); }`
- **THEN** `codegraph callers f` lists `run`

#### Scenario: A call through a type

- **WHEN** `src/text.rs` declares `pub struct Line;` and `impl Line { pub fn new() -> Line { Line } }`, and `src/lib.rs` holds `use crate::text::Line;` and `fn run() { Line::new(); }`
- **THEN** `codegraph callers new` lists `run`

#### Scenario: A call through a type that as renames

- **WHEN** `src/text.rs` declares `Line` and its `new` as above, and `src/lib.rs` holds `use crate::text::Line as L;` and `fn run() { L::new(); }`
- **THEN** `codegraph callers new` lists `run`

#### Scenario: A list that imports the module itself

- **WHEN** `src/text.rs` declares `pub fn width() {}`, and `src/lib.rs` holds `use crate::text::{self};` and `fn run() { text::width(); }`
- **THEN** `codegraph callers width` lists `run`

#### Scenario: A module that the file declares

- **WHEN** `src/flags.rs` declares `pub fn parse() {}`, and `src/lib.rs` holds `mod flags;` and `fn run() { flags::parse(); }` with no `use` declaration
- **THEN** `codegraph callers parse` lists `run`

#### Scenario: A crate with another name

- **WHEN** `crates/printer/Cargo.toml` has the package name `grep-printer`, `crates/printer/src/util.rs` declares `pub fn trim() {}`, and a file of another package holds `extern crate grep_printer as printer;` and `fn run() { printer::util::trim(); }`
- **THEN** `codegraph callers trim` lists `run`

#### Scenario: A module with a method of that name

- **WHEN** `src/util.rs` declares `pub struct T;` and `impl T { pub fn helper(&self) {} }` and no function `helper`, and `src/lib.rs` holds `use crate::util;` and `fn run() { util::helper(); }`
- **THEN** `run` has no call edge

### Requirement: A Rust call with a full path gets its call edge

WHEN the path of a Rust call starts with `crate`, `self`, `super` or the name of a crate of the repository, the call SHALL get a call edge to the function at that path, or to the method of the type at that path. The call SHALL NOT resolve as a bare name does.

#### Scenario: A path from the crate root

- **WHEN** `src/util.rs` declares `pub fn helper() {}`, and `src/lib.rs` holds `fn run() { crate::util::helper(); }` with no `use` declaration
- **THEN** `codegraph callers helper` lists `run`

#### Scenario: A path from the parent module

- **WHEN** `src/a.rs` declares `pub fn helper() {}`, and `src/a/b.rs` holds `fn run() { super::helper(); }`
- **THEN** `codegraph callers helper` lists `run`

#### Scenario: The name of a crate with no use declaration

- **WHEN** the package `mylib` declares `pub fn run() {}` in `src/lib.rs`, and `tests/t.rs` holds `fn check() { mylib::run(); }`
- **THEN** `codegraph callers run` lists `check`

#### Scenario: A method of a type at a path

- **WHEN** `src/text.rs` declares `pub struct Line;` and `impl Line { pub fn new() -> Line { Line } }`, and `src/lib.rs` holds `fn run() { crate::text::Line::new(); }`
- **THEN** `codegraph callers new` lists `run`

#### Scenario: A path call with the name of the calling method

- **WHEN** `src/lib.rs` declares `pub fn from_str() {}`, and `src/value.rs` declares `pub struct Value;` and `impl Value { pub fn from_str() { crate::from_str(); } }`
- **THEN** `codegraph callers from_str` lists `Value.from_str` for the function of `src/lib.rs`, and `Value.from_str` has no call edge to itself

#### Scenario: A path that names nothing

- **WHEN** `src/lib.rs` declares `fn helper() {}` and holds `fn run() { crate::missing::helper(); }`, and no file is the module `missing`
- **THEN** `run` has no call edge

### Requirement: An imported Rust type resolves where a type is written

WHEN a parameter, a `let` declaration or a struct expression of a Rust function names a type through a name that a top-level declaration of the file gives, or through a path, a method call on that value SHALL get a call edge to the method of that type. WHEN an `impl` block names its trait in that way, its type SHALL get its edge to the trait.

#### Scenario: A parameter of an imported type

- **WHEN** `src/text.rs` declares `pub struct Line;` and `impl Line { pub fn width(&self) {} }`, and `src/lib.rs` holds `use crate::text::Line;` and `fn show(l: &Line) { l.width(); }`
- **THEN** `codegraph callers width` lists `show`

#### Scenario: A parameter of a type that as renames

- **WHEN** `src/text.rs` declares `Line` and its `width` as above, and `src/lib.rs` holds `use crate::text::Line as L;` and `fn show(l: L) { l.width(); }`
- **THEN** `codegraph callers width` lists `show`

#### Scenario: A type with a path through an imported module

- **WHEN** `src/text.rs` declares `Line` and its `width` as above, and `src/lib.rs` holds `use crate::text;` and `fn show(l: text::Line) { l.width(); }`
- **THEN** `codegraph callers width` lists `show`

#### Scenario: A struct expression of an imported type

- **WHEN** `src/text.rs` declares `pub struct Line { pub n: u8 }` and `impl Line { pub fn width(&self) {} }`, and `src/lib.rs` holds `use crate::text::Line;` and `fn show() { let l = Line { n: 1 }; l.width(); }`
- **THEN** `codegraph callers width` lists `show`

#### Scenario: Two types with one name

- **WHEN** `src/a.rs` and `src/b.rs` each declare `pub struct Error;` and `impl Error { pub fn code(&self) {} }`, and `src/b.rs` holds `fn show(e: crate::a::Error) { e.code(); }`
- **THEN** `show` has one call edge, to the `code` of `src/a.rs`

#### Scenario: An impl block for an imported trait

- **WHEN** `src/shape.rs` declares `pub trait Area {}`, and `src/square.rs` holds `use crate::shape::Area;`, `pub struct Square;` and `impl Area for Square {}`
- **THEN** the graph has an `implements` edge from `Square` to `Area`

### Requirement: A Rust import that the indexer does not follow gives no edge

The indexer SHALL NOT follow a glob import, a path through a `pub use` of another module, a path into a crate outside the repository, or a `use` declaration inside a function body. A reference that needs one of them SHALL get no edge, and the indexer SHALL NOT take a declaration of the same name in its place.

#### Scenario: A glob import

- **WHEN** `src/util.rs` declares `pub fn helper() {}`, and `src/lib.rs` holds `use crate::util::*;` and `fn run() { helper(); }`
- **THEN** `run` has no call edge

#### Scenario: A path through a re-export

- **WHEN** `src/util.rs` declares `pub fn helper() {}`, `src/lib.rs` of the package `mylib` holds `pub use crate::util::helper;`, and `tests/t.rs` holds `use mylib::helper;` and `fn check() { helper(); }`
- **THEN** `check` has no call edge

#### Scenario: A crate outside the repository

- **WHEN** `src/lib.rs` holds `use std::fs::read;` and `fn run() { read("a"); }`, and `src/io.rs` declares `pub fn read(p: &str) {}`
- **THEN** `run` has no call edge

#### Scenario: A use declaration in a function body

- **WHEN** `src/util.rs` declares `pub fn helper() {}`, and `src/lib.rs` holds `fn run() { use crate::util::helper; helper(); }`
- **THEN** `run` has no call edge

### Requirement: A bare Rust name resolves in its file and through its imports only

A bare name in a Rust file SHALL resolve to a declaration of that file, or to the declaration that an import of that file names. A declaration of another file that the file does not import SHALL NOT be its target. This SHALL hold for two files that are roots of one package.

#### Scenario: A library root and a binary root of one package

- **WHEN** `src/lib.rs` declares `pub fn run() {}`, and `src/main.rs` holds `fn main() { run(); }` with no `use` declaration and no declaration of `run`
- **THEN** `main` has no call edge

#### Scenario: The same call with an import

- **WHEN** `src/lib.rs` of the package `mylib` declares `pub fn run() {}`, and `src/main.rs` holds `use mylib::run;` and `fn main() { run(); }`
- **THEN** `codegraph callers run` lists `main`

### Requirement: A sync resolves Rust imports as a full index does

After a Rust file is added, changed or deleted, a sync SHALL leave the same call edges, type edges and unresolved names for Rust imports as a full index of the same tree. A file that imports a name that no file declares SHALL get its edge in the sync after a file declares that name.

#### Scenario: The imported function comes later

- **WHEN** `src/lib.rs` holds `use crate::util::helper;` and `fn run() { helper(); }`, a sync runs, then `src/util.rs` is added with `pub fn helper() {}`, and a sync runs again
- **THEN** `codegraph callers helper` lists `run`, and the store holds the same nodes and edges as `codegraph index --force` gives

#### Scenario: The method of an imported type comes later

- **WHEN** `src/text.rs` declares `pub struct Line;`, `src/lib.rs` holds `use crate::text::Line;` and `fn run() { Line::new(); }`, a sync runs, then `src/text.rs` gets `impl Line { pub fn new() -> Line { Line } }`, and a sync runs again
- **THEN** `codegraph callers new` lists `run`

#### Scenario: The imported module goes away

- **WHEN** `run` in `src/lib.rs` has its call edge to `helper` of `src/util.rs` through `use crate::util::helper;`, then `src/util.rs` is deleted, and a sync runs
- **THEN** `run` has no call edge, and the store holds the same nodes and edges as `codegraph index --force` gives

#### Scenario: A module file moves

- **WHEN** `run` in `src/lib.rs` has its call edge to `helper` of `src/util.rs` through `use crate::util::helper;`, then `src/util.rs` becomes `src/util/mod.rs` with the same content, and a sync runs
- **THEN** `codegraph callers helper` lists `run`
