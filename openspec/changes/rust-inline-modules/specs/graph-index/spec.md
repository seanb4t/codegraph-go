# Spec Delta

## ADDED Requirements

### Requirement: A declaration in an inline Rust module has a node

The indexer SHALL store a node for each function, method and type that an inline `mod` block of a Rust file declares, up to a depth of 64 such blocks. A declaration below that depth SHALL get no node. Its name and its qualified name SHALL be those that it has at the top level of a file. The file SHALL contain the node, or the type that owns a method. A module SHALL get no node.

#### Scenario: A test function

- **WHEN** `src/lib.rs` holds `#[cfg(test)] mod tests { #[test] fn width_is_one() {} }`, and a user runs `codegraph search width_is_one`
- **THEN** the output lists the function with its file and line, and its qualified name in the store is `width_is_one`

#### Scenario: A method in a nested module

- **WHEN** `src/lib.rs` holds `mod a { mod b { struct T; impl T { fn go(&self) {} } } }`
- **THEN** the store holds the struct `T` and the method `T.go`, and the struct contains the method

#### Scenario: Modules below the limit

- **WHEN** a Rust file holds 65 inline modules, each inside the one before, and each declares a function
- **THEN** the index run ends with no failure, and the store holds the functions of the outer 64 modules and not the function of the last one

#### Scenario: A module has no node

- **WHEN** the tree is as in the first scenario, and a user runs `codegraph node tests`
- **THEN** the command finds no symbol of that name

#### Scenario: A search for the name of a module

- **WHEN** the tree is as in the first scenario, and a user runs `codegraph search tests`
- **THEN** the output does not list `width_is_one`

### Requirement: A node holds the module that its file declares around it

Where a file declares a module around a declaration, the node SHALL hold the path of that module inside the file, from the outer module to the inner one. In Rust, the path SHALL be the names of the inline `mod` blocks, joined with `::` and without `r#`. A Rust declaration at the top level of a file, a file node and a node of another language SHALL hold no module.

#### Scenario: One function name in two modules

- **WHEN** `src/lib.rs` holds `fn make() {}`, `mod first { fn make() {} }` and `mod second { fn make() {} }`
- **THEN** the store holds three functions with the qualified name `make`: one with no module, one with the module `first` and one with the module `second`

#### Scenario: A nested module

- **WHEN** `src/lib.rs` holds `mod a { mod b { struct T; impl T { fn go(&self) {} } } }`
- **THEN** the struct and the method hold the module `a::b`

#### Scenario: A raw module name

- **WHEN** `src/lib.rs` holds `mod r#try { pub fn raw() {} }` and `fn run() { r#try::raw(); }`
- **THEN** the function `raw` holds the module `try`, and `codegraph callers raw` lists `run`

### Requirement: A Rust path reaches a declaration in an inline module

WHEN a path or a `use` declaration in a Rust file names a declaration through one or more inline modules, a reference SHALL resolve to that declaration as it does through a module file. This SHALL hold from the same file and from another file, for a call, for a written type and for the trait of an `impl` block. An inline module SHALL come before a crate of the same name.

#### Scenario: A call into a module of the file

- **WHEN** `src/lib.rs` holds `mod a { pub mod b { pub fn f() {} } }`, `fn run() { a::b::f(); }` and `fn full() { crate::a::b::f(); }`
- **THEN** `codegraph callers f` lists `run` and `full`

#### Scenario: A path from another file

- **WHEN** `src/util.rs` holds `pub mod inner { pub fn f() {} }`, and `src/lib.rs` holds `mod util;` and `fn run() { crate::util::inner::f(); }`
- **THEN** `codegraph callers f` lists `run`

#### Scenario: An import from another file

- **WHEN** `src/util.rs` holds `pub mod inner { pub fn f() {} pub struct T; impl T { pub fn go(&self) {} } }`, and `src/lib.rs` holds `use crate::util::inner::{f, T};` and `fn run(t: &T) { f(); t.go(); }`
- **THEN** `codegraph callees run` lists `f` and `go`

#### Scenario: A trait of the file around the module

- **WHEN** `src/lib.rs` declares `pub trait Area {}` and holds `mod inner { use super::Area; struct Sq; impl Area for Sq {} }`
- **THEN** the graph has an `implements` edge from `Sq` to `Area`

#### Scenario: An inline module with the name of a crate

- **WHEN** the package `printer` declares `pub fn trim() {}` in its `src/lib.rs`, and a file of another package holds `mod printer { pub fn trim() {} }` and `fn run() { printer::trim(); }`
- **THEN** `run` has one call edge, to the `trim` of its own file

### Requirement: Code in an inline Rust module reads names in that module

WHEN code in an inline module of a Rust file names a declaration, the name SHALL be read among the declarations and the imports of that module. `self` SHALL be that module, `super` the module around it, and `crate` the root of the crate. The rules for the receiver, the types and the macro arguments SHALL be those of code at the top level of a file.

#### Scenario: A call in the module

- **WHEN** `src/lib.rs` holds `mod inner { fn a() {} fn b() { a(); } }`
- **THEN** `codegraph callers a` lists `b`

#### Scenario: A call to the module around

- **WHEN** `src/lib.rs` holds `fn helper() {}` and `mod inner { fn b() { super::helper(); } }`
- **THEN** `codegraph callers helper` lists `b`

#### Scenario: An import of the module

- **WHEN** `src/util.rs` declares `pub fn helper() {}`, and `src/lib.rs` holds `mod util;`, `mod inner { use crate::util::helper; fn b() { helper(); } }` and `fn out() { helper(); }`
- **THEN** `codegraph callers helper` lists `b` and does not list `out`

#### Scenario: Two types with one name

- **WHEN** `src/lib.rs` holds `struct T; impl T { fn go(&self) {} }` and `mod inner { struct T; impl T { fn go(&self) {} } fn b(t: &T) { t.go(); } fn c(u: &super::T) { u.go(); } }`
- **THEN** `b` has one call edge, to the `T.go` of `inner`, and `c` has one, to the `T.go` with no module

#### Scenario: A method call on the result of a function

- **WHEN** `src/lib.rs` holds `struct T; impl T { fn go(&self) {} }` and `mod inner { struct T; impl T { fn go(&self) {} } fn make() -> T { T } fn b() { make().go(); } }`
- **THEN** `b` has two call edges, to `make` and to the `T.go` of `inner`

#### Scenario: A function of the module with the name of a local

- **WHEN** `src/lib.rs` holds `mod inner { fn helper() {} fn b() { let helper = |x: u8| x; helper(1); } }`
- **THEN** `codegraph callers helper` lists `b`, as it does for the same code at the top level of a file

#### Scenario: An impl block for a type of the module around

- **WHEN** `src/lib.rs` declares `pub struct Line;` and `impl Line { pub fn width(&self) {} }`, and holds `mod tests { use super::Line; impl Line { fn extra(&self) { self.width(); } } fn t(l: &Line) { l.extra(); } }`
- **THEN** `codegraph callers width` lists `extra`, and `codegraph callers extra` lists `t`

### Requirement: A glob import gives the names of its module

WHEN a glob import names a module of the repository, a name that no declaration and no named import of the importing module gives SHALL resolve to the declaration of that name in the glob module. A glob of an inline module or of the module around it in the same file SHALL also give the names that this module imports. A declaration with no `pub` SHALL count only when the importing module is inside the glob module.

#### Scenario: A glob of a module file

- **WHEN** `src/util.rs` declares `pub fn helper() {}`, and `src/lib.rs` holds `mod util;`, `use crate::util::*;` and `fn run() { helper(); }`
- **THEN** `codegraph callers helper` lists `run`

#### Scenario: A test module

- **WHEN** `src/lib.rs` holds `fn helper() -> u8 { 1 }` and `mod tests { use super::*; fn t() { assert_eq!(helper(), 1); } }`
- **THEN** `codegraph callers helper` lists `t`

#### Scenario: A type

- **WHEN** `src/text.rs` declares `pub struct Line;` and `impl Line { pub fn new() -> Line { Line } pub fn width(&self) {} }`, and `src/lib.rs` holds `mod text;`, `use crate::text::*;` and `fn run(l: &Line) { l.width(); Line::new(); }`
- **THEN** `codegraph callees run` lists `width` and `new`

#### Scenario: An import of the module around

- **WHEN** `src/util.rs` declares `pub fn helper() {}`, and `src/lib.rs` holds `mod util;`, `use crate::util::helper;` and `mod tests { use super::*; fn t() { helper(); } }`
- **THEN** `codegraph callers helper` lists `t`

#### Scenario: A private function of another module

- **WHEN** `src/util.rs` declares `fn helper() {}` and `pub fn open() {}`, and `src/lib.rs` holds `use crate::util::*;` and `fn run() { helper(); open(); }`
- **THEN** `codegraph callees run` lists `open` only

#### Scenario: A private function of the module around, in another file

- **WHEN** `src/util.rs` holds `fn helper() {}` and `mod tests;`, and `src/util/tests.rs` holds `use super::*;` and `fn t() { helper(); }`
- **THEN** `codegraph callers helper` lists `t`

#### Scenario: An impl block for a type that a glob gives

- **WHEN** `src/lib.rs` declares `pub struct Line;`, and holds `mod tests { use super::*; impl Line { fn extra(&self) {} } fn t(l: &Line) { l.extra(); } }`
- **THEN** `codegraph callers extra` lists `t`

#### Scenario: Two modules that glob each other

- **WHEN** `src/lib.rs` holds `mod a { use super::b::*; pub fn fa() { fb(); none(); } }` and `mod b { use super::a::*; pub fn fb() { fa(); } }`
- **THEN** `fa` has one call edge, to `fb`, and `fb` has one, to `fa`

### Requirement: A declaration and a named import come before a glob name

WHEN a module declares a name, or a named import or a name of the calling function gives it, a glob import SHALL NOT give another declaration for that name. This SHALL hold too when the named import goes to a crate outside the repository. A function of an `extern` block is a declaration of its module, and a type parameter is a name of its function, `impl` block or struct.

#### Scenario: A declaration of the file

- **WHEN** `src/util.rs` declares `pub fn helper() {}`, and `src/lib.rs` holds `use crate::util::*;`, `fn helper() {}` and `fn run() { helper(); }`
- **THEN** `run` has one call edge, to the `helper` of `src/lib.rs`

#### Scenario: A named import

- **WHEN** `src/util.rs` and `src/other.rs` each declare `pub fn helper() {}`, and `src/lib.rs` holds `use crate::util::*;`, `use crate::other::helper;` and `fn run() { helper(); }`
- **THEN** `run` has one call edge, to the `helper` of `src/other.rs`

#### Scenario: A function of an extern block

- **WHEN** `src/util.rs` declares `pub fn helper() {}`, and `src/lib.rs` holds `use crate::util::*;`, `extern "C" { fn helper(); }` and `fn run() { helper(); }`
- **THEN** `run` has no call edge

#### Scenario: A type parameter

- **WHEN** `src/regs.rs` declares `pub struct R;` with a method `go`, and `src/lib.rs` holds `use crate::regs::*;` and `fn run<R>(r: &R) { r.go(); }`
- **THEN** `run` has no call edge

#### Scenario: A named import from outside the repository

- **WHEN** `src/util.rs` declares `pub fn swap() {}`, and `src/lib.rs` holds `use std::mem::swap;`, `use crate::util::*;` and `fn run() { swap(); }`
- **THEN** `run` has no call edge

#### Scenario: A local of the function

- **WHEN** `src/util.rs` declares `pub fn helper() {}`, and `src/lib.rs` holds `use crate::util::*;`, `fn run() { let helper = |x: u8| x; helper(1); }` and `fn ok() { helper(); }`
- **THEN** `codegraph callers helper` lists `ok` only

### Requirement: A name that glob imports give for two declarations gets no edge

IF the glob imports of a module give two declarations for one name, THEN a reference to that name SHALL get no edge. A declaration that the module cannot see SHALL NOT count. One declaration that two globs give SHALL count one time, and so SHALL the copies of a declaration in one module.

#### Scenario: Two globs with one name

- **WHEN** `src/util.rs` declares `pub fn helper() {}`, `src/other.rs` declares `pub fn helper() {}` and `pub fn one() {}`, and `src/lib.rs` holds `use crate::util::*;`, `use crate::other::*;` and `fn run() { helper(); one(); }`
- **THEN** `run` has one call edge, to `one`

#### Scenario: A private declaration does not count

- **WHEN** `src/lib.rs` holds `mod a { fn f() {} pub fn g() {} }`, `mod b { pub fn f() {} }` and `mod c { use super::a::*; use super::b::*; fn t() { f(); g(); } }`
- **THEN** `t` has two call edges, to the `f` of `b` and to the `g` of `a`

#### Scenario: Two conditional copies of one function

- **WHEN** `src/util.rs` holds `#[cfg(unix)] pub fn helper() {}` and `#[cfg(windows)] pub fn helper() {}`, and `src/lib.rs` holds `use crate::util::*;` and `fn run() { helper(); }`
- **THEN** `run` has one call edge, to the first `helper` of `src/util.rs`

#### Scenario: One declaration through two globs

- **WHEN** `src/util.rs` declares `pub fn helper() {}`, and `src/lib.rs` holds `use crate::util::helper;` and `mod tests { use super::*; use crate::util::*; fn t() { helper(); } }`
- **THEN** `codegraph callers helper` lists `t`

### Requirement: A call in a macro at the top level of an inline module has the file as its caller

WHEN a Rust macro invocation is an item of an inline module and the indexer reads its arguments, the indexer SHALL record each call in them with the file node as the caller. The names in the arguments SHALL be read in that inline module.

#### Scenario: A function of the module

- **WHEN** `src/lib.rs` holds `fn f() {}` and `mod inner { fn f() {} check!(f()); }`
- **THEN** `src/lib.rs` has one call edge, to the `f` of `inner`

#### Scenario: A function around the module

- **WHEN** `src/lib.rs` holds `fn f() {}`, `fn plain() { f(); }` and `mod inner { check!(f()); }`
- **THEN** `codegraph callers f` lists `plain` only

### Requirement: A sync resolves inline modules and glob names as a full index does

After a Rust file is added, changed or deleted, a sync SHALL leave the same nodes, edges and unresolved names for inline modules and glob imports as a full index of the same tree. This SHALL hold too when a declaration goes away or changes its visibility, and a glob name then has another declaration or none.

#### Scenario: A glob name comes later

- **WHEN** `src/lib.rs` holds `mod util;`, `use crate::util::*;` and `fn run() { helper(); }`, a sync runs, then `src/util.rs` is added with `pub fn helper() {}`, and a sync runs again
- **THEN** `codegraph callers helper` lists `run`, and the store holds the same nodes and edges as `codegraph index --force` gives

#### Scenario: A second glob gives the name

- **WHEN** `run` has its call edge to `helper` of `src/util.rs` through `use crate::util::*;`, and `src/lib.rs` also holds `use crate::other::*;`, then `src/other.rs` gets `pub fn helper() {}`, and a sync runs
- **THEN** `run` has no call edge, and the store holds the same nodes and edges as `codegraph index --force` gives

#### Scenario: One of two glob declarations goes away

- **WHEN** `src/util.rs` and `src/other.rs` each declare `pub fn helper() {}`, `src/lib.rs` holds a glob import of both and `fn run() { helper(); }`, then `src/other.rs` loses its `helper`, and a sync runs
- **THEN** `run` has one call edge, to the `helper` of `src/util.rs`, and the store holds the same nodes and edges as `codegraph index --force` gives

#### Scenario: A glob file is deleted

- **WHEN** the tree is as in the scenario before, then `src/other.rs` is deleted, and a sync runs
- **THEN** `run` has one call edge, to the `helper` of `src/util.rs`, and the store holds the same nodes and edges as `codegraph index --force` gives

#### Scenario: A declaration loses its pub

- **WHEN** `src/util.rs` and `src/other.rs` each declare `pub fn helper() {}`, `src/lib.rs` holds a glob import of both and `fn run() { helper(); }`, then the `helper` of `src/other.rs` loses its `pub`, and a sync runs
- **THEN** `run` has one call edge, to the `helper` of `src/util.rs`

#### Scenario: A private declaration of the module around goes away

- **WHEN** `src/util.rs` holds `mod tests;` and `fn helper() {}`, `src/other.rs` declares `pub fn helper() {}`, `src/util/tests.rs` holds a glob import of `super` and of `crate::other` and `fn t() { helper(); }`, then `src/util.rs` loses its `helper`, and a sync runs
- **THEN** `t` has one call edge, to the `helper` of `src/other.rs`, and the store holds the same nodes and edges as `codegraph index --force` gives

#### Scenario: A method arrives in another module than its type

- **WHEN** `src/util.rs` declares `pub struct T;`, `src/lib.rs` holds `mod util;`, `use util::*;` and `fn run(t: &T) { t.go(); }`, a sync runs, then `src/util.rs` also gets `mod ext { impl super::T { pub fn go(&self) {} } }`, and a sync runs again
- **THEN** `codegraph callers go` lists `run`, and the store holds the same nodes and edges as `codegraph index --force` gives

#### Scenario: A second glob gives a trait

- **WHEN** `src/util.rs` declares `pub trait Area {}`, `src/lib.rs` holds a glob import of `crate::util` and of `crate::other`, and `struct Sq; impl Area for Sq {}`, then `src/other.rs` gets `pub trait Area {}`, and a sync runs
- **THEN** `Sq` has no `implements` edge, and the store holds the same nodes and edges as `codegraph index --force` gives

#### Scenario: An inline module gets another name

- **WHEN** `src/util.rs` holds `pub mod inner { pub fn f() {} }`, `src/lib.rs` holds `fn run() { crate::util::inner::f(); }`, a sync runs, then `inner` in `src/util.rs` becomes `outer`, and a sync runs again
- **THEN** `run` has no call edge, and the store holds the same nodes and edges as `codegraph index --force` gives

## MODIFIED Requirements

### Requirement: A node id depends only on the declaration (D-02)

The indexer SHALL compute a function or method id from the declaration's kind, module, qualified name, file path and signature key. A declaration with no module SHALL keep the id that it had before nodes held a module. Only declarations with identical keys SHALL get an ordinal. An edit elsewhere in the file SHALL NOT change the id of a declaration whose key stays the same. Two runs of `codegraph index` over the same tree SHALL produce the same ids.

#### Scenario: An edit above a declaration

- **WHEN** a file declares `function load()`, and a user adds ten lines above it and runs `codegraph sync`
- **THEN** `load` keeps the node id it had before the edit

#### Scenario: An overload is added above another

- **WHEN** a Java class declares `foo(int)`, is indexed, and a user adds `foo(long)` above it and runs `codegraph sync`
- **THEN** `foo(int)` keeps its node id and `foo(long)` gets a different id

#### Scenario: Two full indexes of one tree

- **WHEN** `codegraph index --force` runs twice over the same tree
- **THEN** both runs store the same set of node ids

#### Scenario: A declaration in an inline module above another

- **WHEN** `src/lib.rs` declares `pub struct Line;`, `impl Line { pub fn width(&self) {} }` and `fn helper() {}`, is indexed, and a user adds `mod tests { fn helper() {} }` above them and runs `codegraph sync`
- **THEN** `Line`, `Line.width` and the first `helper` keep their ids, and the `helper` in `tests` gets a different id

#### Scenario: Two modules change places

- **WHEN** `src/lib.rs` holds `mod first { fn make() {} }` above `mod second { fn make() {} }`, is indexed, and a user puts `second` above `first` and runs `codegraph sync`
- **THEN** each `make` keeps its id

### Requirement: Overloads of one name have a set node

When two or more functions or methods share a name under one owner, the indexer SHALL store one `overload_set` node for the name. The owner SHALL contain the set, and the set SHALL contain each overload. A name with one declaration SHALL NOT have a set node. Functions of two modules of one Rust file SHALL NOT share a set.

#### Scenario: A set under a class

- **WHEN** a C# class `Logger` declares three `Write` overloads
- **THEN** the index holds one `overload_set` node named `Write` under `Logger`, which contains the three overloads, and `Logger` contains the set

#### Scenario: A set across the parts of a partial type

- **WHEN** two files declare `partial class Order` and each declares a `Save` overload
- **THEN** the index holds one `overload_set` node for `Save` under `Order`

#### Scenario: One declaration has no set

- **WHEN** a class declares one method `close`
- **THEN** the class contains `close` directly, and no `overload_set` node exists for it

#### Scenario: One function name in two inline modules

- **WHEN** a Rust file holds `mod first { fn make() {} fn go() { make(); } }` and `mod second { fn make() {} fn go() { make(); } }`
- **THEN** the index holds no `overload_set` node, and each `go` has one call edge, to the `make` of its own module

### Requirement: A Rust import that the indexer does not follow gives no edge

The indexer SHALL NOT follow a path through a `pub use` of another file, a path into a crate outside the repository, a `use` declaration in a function body, a path into a module that a function body declares, or a path whose first module comes from a glob import of another file. A reference that needs one of them SHALL get no edge, and never one to a declaration, a crate or a type of the same name. The exceptions are the cases that the Rust entry of the capability matrix names.

#### Scenario: A glob import

- **WHEN** `src/util.rs` declares `pub fn helper() {}`, and `src/lib.rs` holds `use std::io::*;` and `fn run() { helper(); }`
- **THEN** `run` has no call edge

#### Scenario: A path through a re-export

- **WHEN** `src/util.rs` declares `pub fn helper() {}`, `src/lib.rs` of the package `mylib` holds `pub use crate::util::helper;`, and `tests/t.rs` holds `use mylib::helper;` and `fn check() { helper(); }`
- **THEN** `check` has no call edge

#### Scenario: A re-export of an inline module of the same file

- **WHEN** `src/util.rs` declares `pub fn helper() {}`, and `src/lib.rs` holds `mod util;`, `mod a { pub use crate::util::helper; }` and `fn run() { a::helper(); }`
- **THEN** `run` has one call edge, to `helper`

#### Scenario: A path of too many names

- **WHEN** a Rust file of 4 MiB holds one call whose path has more than 128 names, up to as many as the file can hold
- **THEN** the index run ends with no failure, and the call gives no edge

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

- **WHEN** the package `printer` declares `pub fn trim() {}` as above, and a file of another package holds `mod printer { pub fn other() {} }` and `fn run() { printer::trim(); }`
- **THEN** `run` has no call edge

#### Scenario: A return type from outside the repository

- **WHEN** `src/a.rs` holds `use std::io::Error;` and `pub fn make() -> Error { todo!() }`, and `src/b.rs` declares `pub struct Error;` and `impl Error { pub fn code(&self) {} }` and holds `use crate::a::make;` and `fn show() { make().code(); }`
- **THEN** `show` has one call edge, to `make`

#### Scenario: A module in a function body

- **WHEN** `src/lib.rs` holds `fn run() { mod deep { pub fn x() {} } deep::x(); }`
- **THEN** `run` has no call edge, and `codegraph search x` lists no function `x`

#### Scenario: A module that a glob of another file gives

- **WHEN** `src/a/b.rs` declares `pub fn f() {}`, `src/a.rs` holds `pub mod b;`, and `src/lib.rs` holds `mod a;`, `use crate::a::*;` and `fn run() { b::f(); }`
- **THEN** `run` has no call edge

#### Scenario: A glob of a module that re-exports

- **WHEN** `src/util.rs` declares `pub fn helper() {}`, `src/pre.rs` holds `pub use crate::util::helper;`, and `src/lib.rs` holds `use crate::pre::*;` and `fn run() { helper(); }`
- **THEN** `run` has no call edge

### Requirement: A bare Rust name resolves in its file and through its imports only

A bare name in a Rust file SHALL resolve to a declaration of the module that holds it, or to the declaration that an import of that module gives. A module is a file or an inline `mod` block. A declaration of another file or another module that the module does not import SHALL NOT be its target. This SHALL hold for two files that are roots of one package. WHEN the module declares a function or a type with the name of an import, the name SHALL be the declaration of the module.

#### Scenario: A library root and a binary root of one package

- **WHEN** `src/lib.rs` declares `pub fn run() {}`, and `src/main.rs` holds `fn main() { run(); }` with no `use` declaration and no declaration of `run`
- **THEN** `main` has no call edge

#### Scenario: A type of the file and a derive macro with its name

- **WHEN** `src/lib.rs` holds `use thiserror::Error;`, `pub enum Error { A }`, `impl Error { pub fn code(&self) {} }` and `fn show(e: &Error) { e.code(); }`
- **THEN** `codegraph callers code` lists `show`

#### Scenario: The same call with an import

- **WHEN** `src/lib.rs` of the package `mylib` declares `pub fn run() {}`, and `src/main.rs` holds `use mylib::run;` and `fn main() { run(); }`
- **THEN** `codegraph callers run` lists `main`

#### Scenario: A function around an inline module

- **WHEN** `src/lib.rs` holds `fn helper() {}`, `fn plain() { helper(); }` and `mod inner { fn b() { helper(); } }`
- **THEN** `codegraph callers helper` lists `plain` and does not list `b`
