# Spec Delta

## ADDED Requirements

### Requirement: A Rust call in macro arguments gets its call edge

WHEN the arguments of a Rust macro invocation are in parentheses or brackets and parse as Rust with no error, the indexer SHALL record each call in them as it records the same call outside a macro. The caller SHALL be the enclosing function or method, the rules for the receiver and the arguments SHALL be the same, and the edge SHALL have the provenance `ast`. This SHALL hold for a macro that the project declares and for a macro inside the arguments of a macro.

#### Scenario: A function call in an assertion

- **WHEN** a file declares `pub fn free() -> usize { 1 }` and `pub fn macro_free() { assert_eq!(free(), 1); }`
- **THEN** `codegraph callers free` lists `macro_free`, and the edge has the provenance `ast`

#### Scenario: A method call on a typed parameter

- **WHEN** a file declares `Line` with the method `width`, and `pub fn macro_method(l: &Line) { println!("{}", l.width()); }`
- **THEN** `codegraph callers width` lists `macro_method`

#### Scenario: A method call on a local of the function

- **WHEN** a file declares `Line` with the method `width`, and `pub fn local_in_macro() { let l = Line { end: 1 }; dbg!(l.width()); }`
- **THEN** `codegraph callers width` lists `local_in_macro`

#### Scenario: A method call on self in a macro of the project

- **WHEN** a file declares `macro_rules! tri`, and a method `parse` of `Reader` holds `tri!(self.skip_space());`, where `skip_space` is a method of `Reader`
- **THEN** `codegraph callers skip_space` lists `parse`

#### Scenario: Arguments in brackets

- **WHEN** a function `total(l: &Line)` holds `let v = vec![l.width(), free()];`
- **THEN** `codegraph callees total` lists `width` and `free`

#### Scenario: A macro inside the arguments of a macro

- **WHEN** a function `nested` holds `println!("{}", format!("{}", free()));`
- **THEN** `codegraph callers free` lists `nested`

#### Scenario: A macro with a path

- **WHEN** a function `logged` holds `log::debug!("{}", free());`
- **THEN** `codegraph callers free` lists `logged`

#### Scenario: A call in a closure in macro arguments

- **WHEN** a function `mapped` holds `assert!(items.iter().all(|i| free() > 0));`
- **THEN** `codegraph callers free` lists `mapped`

#### Scenario: A path call with a type

- **WHEN** a file declares `Line` with the associated function `fn new(end: usize) -> Line`, and a function `built` holds `assert_eq!(Line::new(1).width(), 1);`
- **THEN** `codegraph callees built` lists `new` and `width`

#### Scenario: A call to an imported function

- **WHEN** in the package `mylib`, `src/util.rs` declares `pub fn helper() -> u8 { 1 }`, and `src/lib.rs` holds `use crate::util::helper;` and `fn run() { assert_eq!(helper(), 1); }`
- **THEN** `codegraph callers helper` lists `run`

### Requirement: Macro arguments that are not Rust give no edge

IF the arguments of a Rust macro invocation are in braces, or do not parse as Rust without an error, THEN the indexer SHALL record no call from any part of them. IF macro invocations nest more than eight deep, THEN the indexer SHALL record no call from the ninth invocation or from one inside it. The calls of the function outside those arguments SHALL keep their edges.

#### Scenario: Arguments that do not parse

- **WHEN** a function `encoded` holds `let v = json!({ "size": free() });`
- **THEN** `codegraph callers free` does not list `encoded`

#### Scenario: Arguments of which one part parses

- **WHEN** a function `traced` holds `tracing::info!(%id, size = free());`
- **THEN** `codegraph callers free` does not list `traced`

#### Scenario: Arguments in braces

- **WHEN** a function `chosen` holds `select! { v = free() => v }`, and a file holds `lazy_static! { static ref SIZE: usize = free(); }` at its top level
- **THEN** `codegraph callers free` lists no caller

#### Scenario: The other calls of the function

- **WHEN** a function `mixed` holds `let v = json!({ "size": free() });` and, on the next line, `other();`
- **THEN** `codegraph callees mixed` lists `other` and does not list `free`

#### Scenario: Eight invocations deep

- **WHEN** a function `deep8` holds a call of `free()` inside eight nested `dbg!` invocations
- **THEN** `codegraph callers free` lists `deep8`

#### Scenario: Nine invocations deep

- **WHEN** a function `deep9` holds a call of `free()` inside nine nested `dbg!` invocations
- **THEN** `codegraph callers free` does not list `deep9`

### Requirement: A macro that does not run its arguments gives no edge

WHEN the last segment of the name of an invoked Rust macro is `cfg`, `stringify`, `quote`, `quote_spanned`, `parse_quote`, `parse_quote_spanned`, `matches`, `assert_matches`, `debug_assert_matches`, `asm`, `global_asm` or `naked_asm`, the indexer SHALL record no call from the arguments of that invocation, also from a macro inside them.

#### Scenario: A configuration predicate

- **WHEN** a file declares `fn any() -> bool`, and a function `gated` holds `if cfg!(any(unix, windows)) { }`
- **THEN** `codegraph callers any` does not list `gated`

#### Scenario: Tokens that the macro turns into text

- **WHEN** a function `named` holds `let s = stringify!(free());`
- **THEN** `codegraph callers free` does not list `named`

#### Scenario: A pattern macro

- **WHEN** a function `matched` holds `matches!(free(), 1)`
- **THEN** `codegraph callers free` does not list `matched`

#### Scenario: A name with a path

- **WHEN** a function `named` holds `let s = core::stringify!(free());`
- **THEN** `codegraph callers free` does not list `named`

#### Scenario: A listed macro inside a macro that is read

- **WHEN** a file declares `fn any() -> bool`, and a function `gated` holds `assert!(cfg!(any(unix, windows)));`
- **THEN** `codegraph callers any` does not list `gated`

#### Scenario: A macro inside a listed macro

- **WHEN** a function `named` holds `let s = stringify!(dbg!(free()));`
- **THEN** `codegraph callers free` does not list `named`

### Requirement: A function that macro arguments declare gives its calls to the caller of the invocation

WHEN macro arguments that the indexer reads declare a function, the indexer SHALL record each call in the body of that function with the caller of the invocation, as it does for a function nested in a function body.

#### Scenario: A function that the arguments declare

- **WHEN** a file declares `Line` with the method `width`, and a function `outer` holds `run!({ fn inner(l: &Line) { l.width(); dbg!(free()); } });`
- **THEN** `codegraph callees outer` lists `width` and `free`

### Requirement: A name that macro arguments declare is a local

WHEN a closure parameter, a `let` binding or a `for` pattern in macro arguments that the indexer reads declares one name, its written type or typed initializer SHALL type the receiver for the calls in those arguments. IF the code around the invocation gives the name another type, THEN the name SHALL have no known type there. A name with no known type SHALL NOT resolve as a type or a module of that name. The declaration SHALL NOT change the type of a name outside those arguments.

#### Scenario: A closure parameter with a written type

- **WHEN** a file declares `Line` with the method `width`, and a function `checked` holds `run!(|l: &Line| l.width());`
- **THEN** `codegraph callers width` lists `checked`

#### Scenario: A mutable closure parameter with a written type

- **WHEN** a file declares `Line` with the method `width`, and a function `edited` holds `run!(|n: u8, mut l: Line| l.width());`
- **THEN** `codegraph callers width` lists `edited`

#### Scenario: A let binding in a block

- **WHEN** a file declares `Line` with the method `width`, and a function `blocked` holds `assert!({ let l = Line { end: 1 }; l.width() } == 1);`
- **THEN** `codegraph callers width` lists `blocked`

#### Scenario: A closure parameter with no type and the name of a type

- **WHEN** a file declares a struct `item` with the method `width`, and a function `each` holds `run!(|item| item.width());`
- **THEN** no call edge from `each` targets `item.width`

#### Scenario: A for pattern with the name of a type

- **WHEN** a file declares a struct `item` with the method `width`, and a function `looped` holds `run!({ for item in rows() { item.width(); } });`
- **THEN** no call edge from `looped` targets `item.width`

#### Scenario: A closure parameter with the name of a typed parameter

- **WHEN** a file declares `Line` with the method `width`, and a function `shadowed` with the parameter `line: &Line` holds `run!(|line| line.trim());` and, on the next line, `line.width();`
- **THEN** `codegraph callers width` lists `shadowed`

#### Scenario: A call before a closure parameter with the same name and another type

- **WHEN** a file declares `Line` and `Page`, each with a method `width`, a function `first` with the parameter `l: &Line` holds `run!(l.width(), |l: &Page| 1);`, and a function `plain` with the parameter `l: &Line` holds `l.width();`
- **THEN** `codegraph callers width` lists `plain` for `Line.width`, and no call edge from `first` targets `Page.width`

#### Scenario: Two invocations declare one name with two types

- **WHEN** a file declares `Line` with the method `width` and `Page` with the method `count`, and a function `both` holds `run!(|l: &Line| l.width());` and `run!(|l: &Page| l.count());`
- **THEN** `codegraph callees both` lists `width` and `count`

#### Scenario: A typed closure parameter in a nested function

- **WHEN** a file declares `Line` with the method `width`, and a function `outer` holds a nested function `inner` whose body holds `run!(|l: &Line| l.width());`
- **THEN** `codegraph callers width` lists `outer`

#### Scenario: A closure parameter with the name of a type in a nested function

- **WHEN** a file declares a struct `item` with the method `width`, and a function `outer` holds a nested function `inner` whose body holds `run!(|item| item.width());`
- **THEN** no call edge from `outer` targets `item.width`

### Requirement: A name that macro arguments bind hides an import in those arguments only

WHEN a pattern of any form in macro arguments that the indexer reads binds a name, a call of that name in those arguments, or in a macro inside them, SHALL NOT resolve through an import of that name, and a method call on it SHALL NOT resolve as a type of that name. A function, a type or a `use` declaration in the arguments SHALL hide an import of its name in the same way. A call outside those arguments SHALL resolve as it does without them.

#### Scenario: A closure parameter with the name of an import

- **WHEN** in the package `mylib`, `src/util.rs` declares `pub fn helper(n: u8) -> u8 { n }`, and `src/lib.rs` holds `use crate::util::helper;`, `fn hidden() { run!(|helper| helper(1)); }`, `fn inside() { run!(|helper| dbg!(helper(1))); }` and `fn called() { run!(helper(1)); }`
- **THEN** `codegraph callers helper` lists `called`, and does not list `hidden` or `inside`

#### Scenario: The import outside the arguments that hide it

- **WHEN** `src/util.rs` declares `helper` and `src/lib.rs` imports it as above, and `src/lib.rs` holds `fn plain() { run!(|helper| helper(1)); helper(2); }` and `fn next() { run!(|helper| helper(1)); run!(helper(2)); }`
- **THEN** `codegraph callers helper` lists `plain` and `next`

#### Scenario: A pattern of more than one name with the name of a type

- **WHEN** a file declares a struct `item` with the method `width`, and a function `paired` holds `run!(|(n, item)| item.width());`
- **THEN** no call edge from `paired` targets `item.width`

### Requirement: A call in a macro at the top level of a file has the file as its caller

WHEN a Rust macro invocation is an item at the top level of a file and the indexer reads its arguments, the indexer SHALL record each call in them with the file node as the caller. `callers`, `callees` and `impact` SHALL report that file as they report each other caller, with the kind `file` and the path of the file as its name. A sync SHALL keep these edges equal to a fresh index.

#### Scenario: Callers lists the file

- **WHEN** `tests/t.rs` declares `fn setup() -> usize { 1 }` and holds `check!(setup());` at its top level, and a user runs `codegraph callers setup`
- **THEN** the output lists `tests/t.rs` with the kind `file`

#### Scenario: The JSON row of a file

- **WHEN** the same file is indexed, and a user runs `codegraph callers setup --json`
- **THEN** the one caller has `"name":"tests/t.rs"`, `"kind":"file"` and `"filePath":"tests/t.rs"`

#### Scenario: Callees of the file

- **WHEN** the same file is indexed, and a user runs `codegraph callees tests/t.rs`
- **THEN** the output lists `setup`

#### Scenario: Impact reaches the file

- **WHEN** the same file is indexed, and a user runs `codegraph impact setup`
- **THEN** the output lists `tests/t.rs` with the kind `file`

#### Scenario: A closure in a macro at the top level

- **WHEN** `tests/t.rs` declares `fn decode() -> usize { 1 }` and holds `rgtest!(basic, |dir: Dir| { let n = decode(); });` at its top level
- **THEN** `codegraph callers decode` lists `tests/t.rs` with the kind `file`

#### Scenario: A method call on a typed closure parameter at the top level

- **WHEN** in the package `mylib`, `src/text.rs` declares `pub struct Line;` and `impl Line { pub fn width(&self) {} }`, and `src/lib.rs` holds `use crate::text::Line;` and, at its top level, `rgtest!(basic, |n: u8, mut l: Line| { l.width(); });`
- **THEN** `codegraph callers width` lists `src/lib.rs` with the kind `file`

#### Scenario: A closure parameter with the name of an import at the top level

- **WHEN** in the package `mylib`, `src/util.rs` declares `pub fn helper(n: u8) -> u8 { n }`, and `src/lib.rs` holds `use crate::util::helper;`, `fn called() { helper(1); }` and, at its top level, `check!(|helper| helper(1));`
- **THEN** `codegraph callers helper` lists `called` and does not list `src/lib.rs`

#### Scenario: A macro in a function of the same file

- **WHEN** `tests/t.rs` holds `check!(setup());` at its top level and `fn inner() { check!(setup()); }`
- **THEN** `codegraph callers setup` lists `tests/t.rs` and `inner`

#### Scenario: A sync after the macro changes

- **WHEN** `tests/t.rs` is indexed with `check!(setup());` at its top level, a user changes that line to `check!(1);`, and `codegraph sync` runs
- **THEN** `codegraph callers setup` lists no caller, and the store holds the same nodes and edges as a fresh index of the tree

#### Scenario: A sync after the callee goes away in another file

- **WHEN** in the package `mylib`, with a `Cargo.toml`, `src/a.rs` declares `pub fn setup() {}` and `pub fn other() {}`, `src/b.rs` holds `check!(crate::a::setup());` at its top level, and both are indexed
- **THEN** `codegraph callers setup` lists `src/b.rs` with the kind `file`
- **WHEN** a user then removes `setup` from `src/a.rs`, and `codegraph sync` runs
- **THEN** the store holds no call edge from `src/b.rs`, and the same nodes and edges as a fresh index of the tree
