# Spec Delta

## ADDED Requirements

### Requirement: A Rust path names the files of the crate that a manifest declares

The indexer SHALL read the crate of a Rust file from the nearest `Cargo.toml` above the file that has a `[package]` section. The name of the crate SHALL be the `name` of its `[lib]` section, or else the package name with each `-` as `_`. A path that starts with that name SHALL name the module at that place under the source directory of the library. In a file of the crate, a path that starts with `crate` SHALL name a module of the same crate. Each path SHALL have its meaning of the 2018 edition.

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

#### Scenario: A manifest with a comment and single quotes

- **WHEN** `crates/printer/Cargo.toml` holds `[package] # the printer` and `name = 'grep-printer' # the name`, `crates/printer/src/util.rs` declares `pub fn trim() {}`, and a file of another package holds `use grep_printer::util::trim;` and `fn run() { trim(); }`
- **THEN** `codegraph callers trim` lists `run`

#### Scenario: A library at the package directory

- **WHEN** the `[lib]` section of `Cargo.toml` of the package `mylib` has `path = "lib.rs"`, `text.rs` beside it declares `pub fn width() {}`, and `tests/t.rs` holds `use mylib::text::width;` and `fn check() { width(); }`
- **THEN** `codegraph callers width` lists `check`

#### Scenario: A target path with a leading dot

- **WHEN** a `[[bin]]` section of `Cargo.toml` has `path = "./cli/main.rs"`, `cli/flags.rs` declares `pub fn parse() {}`, and `cli/main.rs` holds `mod flags;` and `fn main() { flags::parse(); }`
- **THEN** `codegraph callers parse` lists `main`

#### Scenario: A test directory is no part of the library

- **WHEN** `src/util.rs` and `tests/util.rs` each declare `pub fn setup() {}`, and `tests/json.rs` holds `use crate::util::setup;` and `fn check() { setup(); }`
- **THEN** `check` has one call edge, to the `setup` of `tests/util.rs`

#### Scenario: A file outside each crate

- **WHEN** no `Cargo.toml` is above `scripts/gen.rs`, which holds `use crate::util::helper;` and `fn run() { helper(); }`, and `scripts/util.rs` declares `pub fn helper() {}`
- **THEN** `run` has no call edge

### Requirement: A Rust target file that Cargo finds is the root of a crate

Each Rust file directly in `tests`, `benches`, `examples` or `src/bin` of a package SHALL be the root of a crate of its own, and so SHALL each `main.rs` one directory below. In such a file, a path that starts with `crate` SHALL name a declaration of the file first, and a child module SHALL be the module beside the file.

#### Scenario: A test that the manifest does not declare

- **WHEN** `tests/a.rs` and `tests/b.rs` each declare `fn helper() {}`, `Cargo.toml` has a `[[test]]` section for `tests/b.rs` only, `tests/common/mod.rs` declares `pub fn setup() {}`, and `tests/a.rs` holds `mod common;`, `fn own() { crate::helper(); }` and `fn child() { common::setup(); }`
- **THEN** `own` has one call edge, to the `helper` of `tests/a.rs`, and `child` has one call edge, to `setup`

#### Scenario: A binary in a directory of its own

- **WHEN** `src/bin/util.rs` and `src/bin/x/util.rs` each declare `pub fn helper() {}`, and `src/bin/x/main.rs` holds `mod util;` and `fn main() { crate::util::helper(); }`
- **THEN** `main` has one call edge, to the `helper` of `src/bin/x/util.rs`

### Requirement: A Rust manifest with no usable name gives its files no crate

WHEN the nearest `Cargo.toml` above a Rust file cannot be read, or its package name is one that no crate can have, the file SHALL belong to no crate, and never to the crate of a package above that manifest.

#### Scenario: A package with a name that no crate has

- **WHEN** `Cargo.toml` of the package `mylib` has `path = "lib.rs"` in its `[lib]` section, `lib.rs` declares `pub fn helper() {}`, `sub/Cargo.toml` has the package name `{{project-name}}`, and `sub/src/a.rs` holds `fn run() { crate::helper(); }`
- **THEN** `run` has no call edge

### Requirement: A call to an imported Rust function gets its call edge

WHEN a `use` declaration at the top level of a Rust file imports a function of the repository, a call to the local name of that function in the file SHALL get a call edge to it. This SHALL hold for a name in a list, for a name that `as` renames, and for a path that starts with `crate`, `self` or `super`, in the reading of the 2018 edition. A name that the calling function binds in a pattern, or declares as a nested function, SHALL NOT resolve through the import.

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

#### Scenario: A name that an if let binds

- **WHEN** `src/util.rs` declares `pub fn helper() {}`, and `src/lib.rs` holds `use crate::util::helper;` and `fn run(cb: Option<fn(u8)>) { if let Some(helper) = cb { helper(1); } }`
- **THEN** `codegraph callers helper` does not list `run`

#### Scenario: A name that a tuple pattern binds

- **WHEN** `src/util.rs` declares `pub fn helper() {}`, and `src/lib.rs` holds `use crate::util::helper;` and `fn run(pair: (fn(u8), u8)) { let (helper, n) = pair; helper(n); }`
- **THEN** `codegraph callers helper` does not list `run`

#### Scenario: A nested function with the name of an import

- **WHEN** `src/util.rs` declares `pub fn helper() {}`, and `src/lib.rs` holds `use crate::util::helper;` and `fn run() { fn helper() {} helper(); }`
- **THEN** `run` has no call edge to the `helper` of `src/util.rs`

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

#### Scenario: A module and a function with one name

- **WHEN** `src/parse.rs` declares `pub fn parse() {}` and `pub fn other() {}`, and `src/lib.rs` holds `use crate::parse::{self, parse};` and `fn run() { parse(); parse::other(); }`
- **THEN** `codegraph callees run` lists `parse` and `other`

#### Scenario: A child module and its function with one name

- **WHEN** `src/walk.rs` declares `pub fn walk() {}`, and `src/lib.rs` holds `mod walk;`, `pub use walk::walk;` and `fn run() { walk(); }`
- **THEN** `codegraph callers walk` lists `run`

#### Scenario: A variable with the name of a module

- **WHEN** `src/flags.rs` declares `pub fn parse() -> u8 { 1 }`, and `src/lib.rs` holds `mod flags;` and `fn run() { let flags = flags::parse(); }`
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

#### Scenario: A full path to a module with a method of that name

- **WHEN** `src/util.rs` declares `pub struct T;` and `impl T { pub fn helper() {} }` and no function `helper`, and `src/lib.rs` holds `fn run() { crate::util::helper(); }` and `fn other() { crate::util::T::helper(); }`
- **THEN** `run` has no call edge, and `codegraph callers helper` lists `other`

### Requirement: An imported Rust type resolves where a type is written

WHEN a parameter, a `let` declaration, a struct expression or a field of a struct of the file names a type through a name that a top-level declaration of the file gives, or through a path, a method call on that value SHALL get a call edge to the method of that type. A lifetime in the type SHALL NOT change this. Exceptions are a field of a call result, and a name that a function declares with two types. WHEN an `impl` block names its trait in that way, its type SHALL get its edge to the trait.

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

#### Scenario: A struct field of an imported type

- **WHEN** `src/text.rs` declares `pub struct Line;` and `impl Line { pub fn width(&self) {} }`, and `src/page.rs` holds `use crate::text::Line;`, `pub struct Page { line: Line }` and `impl Page { pub fn show(&self) { self.line.width(); } }`
- **THEN** `codegraph callers width` lists `Page.show`

#### Scenario: A parameter with a named lifetime

- **WHEN** `src/text.rs` declares `Line` and its `width` as above, and `src/lib.rs` holds `use crate::text::Line;`, `fn show<'a>(l: &'a Line) { l.width(); }` and `fn edit<'a>(l: &'a mut Line) { l.width(); }`
- **THEN** `codegraph callers width` lists `show` and `edit`

#### Scenario: Two types with one name

- **WHEN** `src/a.rs` and `src/b.rs` each declare `pub struct Error;` and `impl Error { pub fn code(&self) {} }`, and `src/b.rs` holds `fn show(e: crate::a::Error) { e.code(); }`
- **THEN** `show` has one call edge, to the `code` of `src/a.rs`

#### Scenario: An impl block for an imported trait

- **WHEN** `src/shape.rs` declares `pub trait Area {}`, and `src/square.rs` holds `use crate::shape::Area;`, `pub struct Square;` and `impl Area for Square {}`
- **THEN** the graph has an `implements` edge from `Square` to `Area`

### Requirement: The result of a Rust call has the type that its function names

WHEN a function of the repository has a return type of its own module, or one with a path that starts with `crate`, `self` or `super`, a method call on the result of a call of that function SHALL get a call edge to the method of that type. The exception is a path that starts with `crate` in a module file of a test, a bench, an example or a binary.

#### Scenario: A return type with a path of the repository

- **WHEN** `src/text.rs` declares `Line` with its method `width` as above and `pub fn root() -> crate::text::Line { todo!() }`, and `src/lib.rs` holds `use crate::text::root;` and `fn show() { root().width(); }`
- **THEN** `codegraph callers width` lists `show`

### Requirement: A Rust import that the indexer does not follow gives no edge

The indexer SHALL NOT follow a glob import, a path through a `pub use` of another module, a path into a crate outside the repository, a `use` declaration in a function body, or an inline `mod` block. A reference that needs one of them SHALL get no edge, and never one to a declaration, a crate or a type of the same name. The exceptions are the cases that the Rust entry of the capability matrix names.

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

#### Scenario: A body import with the name of a function of the file

- **WHEN** `src/util.rs` declares `pub fn helper() {}`, and `src/lib.rs` declares `fn helper() {}` and holds `fn run() { use crate::util::helper; helper(); }`
- **THEN** `run` has no call edge

#### Scenario: A body import with the name of a crate

- **WHEN** `crates/printer/Cargo.toml` has the package name `printer`, `crates/printer/src/lib.rs` declares `pub fn trim() {}`, and a file of another package holds `fn run() { use crate::fake::printer; printer::trim(); }`
- **THEN** `run` has no call edge

#### Scenario: An inline module with the name of a crate

- **WHEN** the package `printer` declares `pub fn trim() {}` as above, and a file of another package holds `mod printer { pub fn trim() {} }` and `fn run() { printer::trim(); }`
- **THEN** `run` has no call edge

#### Scenario: A return type from outside the repository

- **WHEN** `src/a.rs` holds `use std::io::Error;` and `pub fn make() -> Error { todo!() }`, and `src/b.rs` declares `pub struct Error;` and `impl Error { pub fn code(&self) {} }` and holds `use crate::a::make;` and `fn show() { make().code(); }`
- **THEN** `show` has one call edge, to `make`

### Requirement: A bare Rust name resolves in its file and through its imports only

A bare name in a Rust file SHALL resolve to a declaration of that file, or to the declaration that an import of that file names. A declaration of another file that the file does not import SHALL NOT be its target. This SHALL hold for two files that are roots of one package. WHEN the file declares a function or a type with the name of an import, the name SHALL be the declaration of the file.

#### Scenario: A library root and a binary root of one package

- **WHEN** `src/lib.rs` declares `pub fn run() {}`, and `src/main.rs` holds `fn main() { run(); }` with no `use` declaration and no declaration of `run`
- **THEN** `main` has no call edge

#### Scenario: A type of the file and a derive macro with its name

- **WHEN** `src/lib.rs` holds `use thiserror::Error;`, `pub enum Error { A }`, `impl Error { pub fn code(&self) {} }` and `fn show(e: &Error) { e.code(); }`
- **THEN** `codegraph callers code` lists `show`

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

#### Scenario: The file of an imported trait goes away

- **WHEN** `src/shape.rs` declares `pub trait Area {}`, `src/square.rs` holds `use crate::shape::Area;`, `pub struct Square;` and `impl Area for Square {}`, the graph has the `implements` edge from `Square` to `Area`, then `src/shape.rs` is deleted, and a sync runs
- **THEN** `Square` has no `implements` edge, and the store holds the same nodes and edges as `codegraph index --force` gives

#### Scenario: The file of an imported trait moves

- **WHEN** the tree is as above with the `implements` edge, then `src/shape.rs` becomes `src/shape/mod.rs` with the same content, and a sync runs
- **THEN** the graph has an `implements` edge from `Square` to `Area`, and the store holds the same nodes and edges as `codegraph index --force` gives

#### Scenario: A second root file declares the called name

- **WHEN** `src/lib.rs` holds `fn run() { crate::helper(); }` and no file declares `helper`, a sync runs, then `src/main.rs` is added with `fn helper() {}`, and a sync runs again
- **THEN** the store holds the same nodes and edges as `codegraph index --force` gives
