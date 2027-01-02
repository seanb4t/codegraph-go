# graph-index Specification

## Purpose
How the index represents the source code: which nodes a declaration gets, how node ids stay stable, and how a reference resolves to a declaration. Also how an incremental sync and the reported counts agree with the store.

## Requirements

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

### Requirement: The signature key is the same in every language

The signature key SHALL be the ordered parameter types as written, with a placeholder for an untyped parameter. It SHALL mark optional, default and variadic parameters. It SHALL NOT include parameter names. The same rule SHALL apply in every language.

#### Scenario: An untyped Python function

- **WHEN** a Python module declares `def f(a, b)`
- **THEN** its signature key is `(_,_)`

#### Scenario: A Go function

- **WHEN** a Go file declares `func f(a, b int)`
- **THEN** its signature key is `(int,int)`

#### Scenario: A Java variadic method

- **WHEN** a Java class declares `foo(int n, String... parts)`
- **THEN** its signature key is `(int,String...)`

### Requirement: Each declaration has its own node

When a file declares two or more symbols with the same kind and qualified name, the indexer SHALL store one node for each. Names and qualified names SHALL NOT change. A C# `partial` type SHALL keep one node for all of its parts, and a reopened Ruby class or module SHALL keep one node. In C and C++, a prototype whose definition is in the same file declares that definition, so it SHALL get no node of its own.

#### Scenario: A C prototype with its definition in the file

- **WHEN** a C file declares `int f(int a);`, defines `int f(int a)` below it, and `g` calls `f(1)`
- **THEN** `f` has one node, and the call in `g` targets it

#### Scenario: A helper declared in several callbacks

- **WHEN** a TypeScript file declares `function nextGeometry()` inside eight `it(...)` callbacks, and the repository is indexed
- **THEN** `codegraph search nextGeometry` lists eight results, each with its own line

#### Scenario: Overloads

- **WHEN** a Java class declares `log(String)` and `log(String, Throwable)`, and the repository is indexed
- **THEN** the index holds two `log` nodes, each with its own signature and location

#### Scenario: Two classes with one name

- **WHEN** a TypeScript file declares `class Model` with method `load` in one callback, and `class Model` with method `save` in another callback
- **THEN** the index holds two `Model` nodes, the first contains only `load`, and the second contains only `save`

#### Scenario: A C# partial class

- **WHEN** two files declare `partial class Order` in the same namespace
- **THEN** the index holds one node for `Order`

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

### Requirement: Every declaration records its signature as data

Each function and method node SHALL record its parameters as data: each parameter's name, type as written, and whether it is optional, has a default or is variadic. It SHALL record its return type as written. Each call SHALL record its argument count, whether an argument is spread, each argument's type where the extractor knows it, and for Swift its labels.

#### Scenario: A Java method with a variadic parameter

- **WHEN** a Java class declares `format(String fmt, Object... args)`
- **THEN** the stored node of `format` lists two parameters, the second marked variadic, and the return type `String`

### Requirement: A call resolves to the declaration the language selects (RES-01)

A call SHALL resolve among the candidates of its name under its owner. Arity SHALL filter first, with ranges for optional, default and variadic parameters and a lower bound under a spread argument. The argument types the extractor knows SHALL filter second. When one candidate remains, the call SHALL get an edge to it. The result SHALL NOT depend on the order in which files are indexed, and SHALL hold after `codegraph index` and after every `codegraph sync`.

#### Scenario: Resolution by arity

- **WHEN** a class declares `log(String)` and `log(String, Throwable)`, and a method calls `log("x", e)`
- **THEN** the call's edge targets `log(String, Throwable)` and `callers` on `log(String)` does not list it

#### Scenario: Resolution by argument type

- **WHEN** a class declares `add(int)` and `add(String)`, and a method with a parameter `String s` calls `add(s)`
- **THEN** the call's edge targets `add(String)`

#### Scenario: A variadic parameter

- **WHEN** a class declares `format(String, Object...)`, and a method calls `format("a", 1, 2, 3)`
- **THEN** the call's edge targets `format(String, Object...)`

### Requirement: A call that static analysis cannot decide targets the set

When several candidates remain after the arity and type filters, the call SHALL get an edge to the `overload_set` node, marked ambiguous. It SHALL NOT get an edge to any single overload. When no candidate remains, the call SHALL stay unresolved.

#### Scenario: An argument whose type is unknown

- **WHEN** a class declares `add(int)` and `add(String)`, and a method calls `add(null)`
- **THEN** the call's edge targets the `add` set, marked ambiguous, and `callers` on either overload lists it as ambiguous

#### Scenario: No overload fits

- **WHEN** a class declares `add(int)` and `add(String)`, and a method calls `add(1, 2)`
- **THEN** the call stays unresolved and no edge targets `add`

### Requirement: A call through a variable resolves through its declared type

When a call's receiver is a parameter, a local, a field or `this`, the indexer SHALL use the receiver's declared type. It SHALL resolve the call against the methods of that type. The indexer SHALL NOT read the receiver's capitalization to decide what it names. A receiver whose type is unknown SHALL stay unresolved.

#### Scenario: A call through a field

- **WHEN** a Java class declares a field `Logger logger` and a method calls `logger.log("x")`, and `Logger` is declared in the same package
- **THEN** the call's edge targets `Logger.log(String)`

#### Scenario: A call through a parameter

- **WHEN** a C# method has a parameter `ILogger log` and calls `log.Write(evt)` where `evt` is a parameter of type `LogEvent`
- **THEN** the call's edge targets `ILogger.Write(LogEvent)`

#### Scenario: A lowercase Go package

- **WHEN** a Go file imports `example.com/m/util` and calls `util.Parse(s)`
- **THEN** the call's edge targets `Parse` in package `util`

#### Scenario: An unknown receiver

- **WHEN** a Java method calls `x.run()` and `x` is the result of a call the indexer cannot resolve
- **THEN** the call stays unresolved and no edge targets any `run`

### Requirement: A local without a declared type takes the type of its initializer

A local with no declared type SHALL take the type of its initializer. The initializer SHALL be a literal, a `new`, a cast or a call with one possible target, or the type SHALL stay unknown.

#### Scenario: A local initialized with new

- **WHEN** a Java method declares `var b = new Builder()` and calls `b.add(s)` with a `String s`, and `Builder` is declared in the same package with `add(String)` and `add(int)`
- **THEN** the call's edge targets `Builder.add(String)`

#### Scenario: A local initialized from a call into another file

- **WHEN** `Factory.make()` in one file returns `Builder`, and a method in another file declares `var b = Factory.make()` and calls `b.add(s)` with a `String s`
- **THEN** the call's edge targets `Builder.add(String)`

#### Scenario: A local initialized from an unresolved call

- **WHEN** a Java method declares `var r = lookup()` where `lookup` does not resolve, and calls `r.run()`
- **THEN** the call stays unresolved

### Requirement: A same-file reference resolves by lexical scope

A same-file call SHALL resolve to the innermost declaration of its name whose scope encloses the call, before a module-level declaration, before the cross-file index. Only declarations that the language exports or declares at module level SHALL be reachable from another file.

#### Scenario: A function declared in a callback

- **WHEN** `a.ts` exports a module-level `function e()`, a callback in `a.ts` declares another `function e()` and calls `e()`, and `b.ts` imports `e` and calls it
- **THEN** the call in the callback targets the nested `e`, and the call in `b.ts` targets the exported `e`. The nested `e` has no caller from `b.ts`

#### Scenario: A nested declaration is not visible across files

- **WHEN** a TypeScript file declares `function helper()` only inside a callback, and `b.ts` calls `helper()` without an import
- **THEN** the call in `b.ts` stays unresolved

### Requirement: Repeats that are not overloads follow their language

In Python, Ruby and JavaScript, a call to a name that a module defines twice at module level SHALL resolve to the last definition. Declarations under different conditional-compilation blocks SHALL be alternatives, and a call to them SHALL target their set as ambiguous. The build constraint of a Go file is no such block, and Go declarations SHALL form no set. A Swift function's qualified name SHALL include its argument labels.

#### Scenario: A Python redefinition

- **WHEN** a Python module defines `def load()` twice at module level, and a function calls `load()`
- **THEN** the call's edge targets the second `load`

#### Scenario: Alternatives under `#if`

- **WHEN** a C# class declares `Process(string)` under `#if FEATURE_SPAN` and another `Process(string)` under `#else`, and a method calls `Process(s)`
- **THEN** the call's edge targets the `Process` set, marked ambiguous

#### Scenario: Swift labels

- **WHEN** a Swift file declares `func move(to point: Point)` and `func move(by delta: Vector)`
- **THEN** the index holds `move(to:)` and `move(by:)` as two functions with different qualified names

#### Scenario: Copies under Go build constraints

- **WHEN** two Go files with the constraints `cgo` and `!cgo` each declare `func Open()`
- **THEN** the index holds two functions and no overload set for `Open`

#### Scenario: Copies of a Go method with different parameters

- **WHEN** `put_linux.go` declares `func (Conn) Put(x int64)` and `put_darwin.go` declares `func (Conn) Put(x int)`
- **THEN** the index holds no overload set for `Put`, and the type `Conn` contains both methods

### Requirement: An incremental sync gives the same graph as a fresh index (INDX-03, INDX-04)

A user can create, edit, rename and delete files in any sequence and run `codegraph sync` after each step. After the last sync, the store SHALL hold the same nodes and edges as `codegraph index --force` over the final tree, except route nodes and their edges. Route detection runs only in a full index, a limitation that `docs/LANGUAGE-CAPABILITY-MATRIX.md` documents.

#### Scenario: A sequence of edits

- **WHEN** a user adds a file, renames a function in it, deletes a second file, and runs `codegraph sync` after each step
- **THEN** the store holds the same nodes and edges as a fresh index of the final tree

#### Scenario: A new overload changes a resolution

- **WHEN** a class declares `add(Object)` and another file calls `add(s)` with a `String s`, and then a user adds `add(String)` and runs `codegraph sync`
- **THEN** the store holds the same nodes and edges as a fresh index, so the call targets `add(String)`

#### Scenario: A repeated declaration is removed

- **WHEN** a file declares `function e()` twice, is indexed, and the first copy is then deleted and `codegraph sync` runs
- **THEN** the store holds the same nodes and edges as a fresh index of the final file

### Requirement: Each edge connects two stored nodes (INDX-04)

Each edge in the store SHALL have a source and a target that are nodes in the store, after `codegraph index` and after every `codegraph sync`.

#### Scenario: A file that other files call is deleted

- **WHEN** file `b.go` calls a function in `a.go`, and `a.go` is deleted and `codegraph sync` runs
- **THEN** no stored edge names a node from `a.go`

### Requirement: The reported node count equals the stored nodes

The `nodes=` count that `codegraph index` and `codegraph sync` print SHALL equal the number of nodes in the store, which `codegraph status` reports as `Nodes:`.

#### Scenario: A file with repeated declarations is synced many times

- **WHEN** a file that declares `function e()` three times is edited and synced ten times
- **THEN** the `nodes=` count of the last sync equals the `Nodes:` count of `codegraph status`

### Requirement: An index from before unique declaration ids is rebuilt once

A store written by a version without unique declaration ids SHALL be rebuilt from scratch by its next `codegraph sync`. Later syncs SHALL be incremental. The rebuild SHALL also correct the stored node count.

#### Scenario: The first sync after an upgrade

- **WHEN** a store written before this change has a drifted node count, and the new version runs `codegraph sync`
- **THEN** the sync rebuilds the whole graph, and its `nodes=` count equals the `Nodes:` count of `codegraph status`

#### Scenario: Records that a fresh index does not have

- **WHEN** a store written before this change still holds the node of a deleted file, and the new version runs `codegraph sync`
- **THEN** the store holds the same nodes and edges as a fresh index of the tree

#### Scenario: The syncs after the rebuild

- **WHEN** the new version runs `codegraph sync` a second and a third time, each with one file changed
- **THEN** each of those syncs reparses only that file

### Requirement: A full index of the same tree gives the same graph (INDX-02)

Run `codegraph index --force` twice over the same tree at the same commit. The two stores SHALL hold the same records, byte for byte: nodes, edges, file records and excluded-file records. The metadata record SHALL also be the same, except its last-sync time. The `--workers` value and the number of CPUs SHALL not change the result. The order in which the indexer reads and resolves files SHALL not change it either.

#### Scenario: Two fresh indexes

- **WHEN** a user runs `codegraph index --force` twice over one unchanged tree, into two empty stores
- **THEN** the two stores hold the same records, and their metadata differs only in the last-sync time

#### Scenario: A different worker count

- **WHEN** a user indexes one tree with `codegraph index --force --workers 1`, and then with `--workers 8`
- **THEN** the two stores hold the same records, and their metadata differs only in the last-sync time

#### Scenario: A different claim order

- **WHEN** one tree is indexed twice with 4 workers, once with the files taken in path order and once in reverse path order
- **THEN** the two stores hold the same records, and their metadata differs only in the last-sync time

#### Scenario: Duplicate edges at one position

- **WHEN** two references in one file resolve to the same source, kind and target at the same line and column
- **THEN** the store holds one edge for them, and two fresh indexes keep the same one

### Requirement: One node merges the copies of an id that several files emit
Two or more files can emit a node with one id, for example the parts of a C# partial type. The store SHALL then hold one node for that id. Its visibility SHALL be the first one in path order that differs from the language default. If no copy differs from the default, its visibility SHALL be the default. If any copy is exported, the node SHALL be exported. Its other fields SHALL come from the first copy in path order, and within one file from the first copy that the file emits.

#### Scenario: A public part and a part with no modifier
- **WHEN** `A.cs` declares `partial class Order` and `B.cs` declares `public partial class Order` in one namespace
- **THEN** the store holds one `Order` node with visibility `public`, and it is exported

#### Scenario: Every part has the default visibility
- **WHEN** `A.cs` and `B.cs` each declare `partial class Order` with no access modifier
- **THEN** the store holds one `Order` node with visibility `internal`

#### Scenario: A route that one file registers twice
- **WHEN** one Express file registers `GET /x` at line 3 and again at line 7
- **THEN** the store holds one route node for `GET /x`, and its start line is 3

#### Scenario: A sync of one part
- **WHEN** the two files of the public part scenario are indexed, `B.cs` drops `public`, and `codegraph sync` runs
- **THEN** the store holds the same records as `codegraph index --force` over the changed tree, and the `Order` node has visibility `internal`

#### Scenario: A sync adds a part to an indexed type
- **WHEN** `A.cs` declares `public partial class Order`, the tree is indexed, `B.cs` is added with `partial class Order` and no modifier, and `codegraph sync` runs
- **THEN** the store holds the same records as `codegraph index --force` over the changed tree, and the `Order` node has visibility `public`

#### Scenario: A sync after one part leaves the type
- **WHEN** `A.cs` declares `partial class Order : IA` and `B.cs` declares `public partial class Order : IB`, the tree is indexed, `B.cs` changes its declaration to `public class Invoice : IB`, and `codegraph sync` runs
- **THEN** the store holds the same records as `codegraph index --force` over the changed tree
- **AND** the `Order` node has visibility `internal`, and no edge from `Order` to `IB` remains

#### Scenario: A sync deletes the only part
- **WHEN** `A.cs` declares `partial class Order : IA` as the only part, the tree is indexed, `A.cs` is deleted, and `codegraph sync` runs
- **THEN** the store holds the same records as `codegraph index --force` over the changed tree, and no `Order` node and no edge from `Order` remains

#### Scenario: A sync deletes the only part of a type that another file names
- **WHEN** `A.cs` declares `partial class Order` as the only part, `C.cs` declares `class Sub : Order`, the tree is indexed, `A.cs` is deleted, and `codegraph sync` runs
- **THEN** the store holds the same records as `codegraph index --force` over the changed tree, and no edge from `Sub` to `Order` remains

#### Scenario: A sync after one part is deleted
- **WHEN** `A.cs` declares `partial class Order : IA` and `B.cs` declares `partial class Order : IB`, the tree is indexed, `B.cs` is deleted, and `codegraph sync` runs
- **THEN** the store holds the same records as `codegraph index --force` over the changed tree, and no edge from `Order` to `IB` remains

### Requirement: A quoted C include links two files

In C and C++, a `#include "path"` SHALL link the including file to the included file. The indexer SHALL look for `path` in the includer's directory, then from the repository root. A match SHALL give one `imports` edge between the two file nodes, and a file SHALL NOT link to itself. An angle-bracket include, a path that starts with `/`, a path that leaves the root and a path with no match SHALL link nothing. A path with an inner `.`, `..` or empty segment SHALL also link nothing.

#### Scenario: A header beside the source file

- **WHEN** `src/main.c` contains `#include "add.h"`, and `src/add.h` exists
- **THEN** the index holds an `imports` edge from the file node of `src/main.c` to the file node of `src/add.h`

#### Scenario: A path from the repository root

- **WHEN** `src/main.c` contains `#include "util/str.h"`, `src/util/str.h` does not exist, and `util/str.h` exists
- **THEN** the index holds an `imports` edge from `src/main.c` to `util/str.h`

#### Scenario: A sibling include directory

- **WHEN** `src/main.c` contains `#include "../include/add.h"` and `#include "../../x.h"`, and `include/add.h` exists
- **THEN** the index holds an `imports` edge from `src/main.c` to `include/add.h`, and none for `../../x.h`

#### Scenario: An absolute path

- **WHEN** `src/main.c` contains `#include "/usr/include/foo.h"`, and `src/usr/include/foo.h` exists
- **THEN** the index holds no `imports` edge from `src/main.c` for that directive

#### Scenario: A system header

- **WHEN** `src/main.c` contains `#include <stdio.h>`, and the repository has a file `stdio.h`
- **THEN** the index holds no `imports` edge from `src/main.c` for that directive

#### Scenario: An inner dot segment

- **WHEN** `src/main.c` holds `#include "util/../add.h"`, and `src/util/str.h` and `src/add.h` are indexed
- **THEN** `src/main.c` has no `imports` edge to `src/add.h`

#### Scenario: A header that includes itself

- **WHEN** `a.h` holds `#include "a.h"` and declares `void f(void);`, and `main.c` includes `a.h` and calls `f()` in `run`
- **THEN** `a.h` has no `imports` edge, and the call's edge targets `f` in `a.h`

### Requirement: A C call resolves through the files its file includes

In C and C++, a bare call that finds no candidate in its own file SHALL look in the files that its file includes. It SHALL then look deeper, one depth at a time. The files of one depth SHALL give one candidate set for the arity filter. The first depth that declares the name SHALL decide. In C, a `struct` tag SHALL NOT count as a declaration of the name for a call. An include cycle SHALL NOT repeat a file, and the result SHALL NOT depend on the order of indexing.

#### Scenario: A function defined in a header

- **WHEN** `util.h` defines `static inline int twice(int x)`, and `main.c` includes `util.h` and calls `twice(2)` in `run`
- **THEN** the call's edge targets `twice` in `util.h`, and `codegraph callers twice` lists `run`

#### Scenario: An include of an include

- **WHEN** `main.c` includes `api.h`, `api.h` includes `add.h`, `add.h` declares `int add(int a, int b);`, and `main.c` calls `add(1, 2)`
- **THEN** the call's edge targets `add` in `add.h`, the same target that a direct `#include "add.h"` in `main.c` gives

#### Scenario: A struct tag in a nearer header

- **WHEN** `main.c` holds `struct add { int x; };` and includes `a.h`, `a.h` holds only `struct add { int y; };` and includes `b.h`, `b.h` declares `int add(int a, int b);`, and `main.c` calls `add(1, 2)` in `run`
- **THEN** the call's edge targets `add` in `b.h`

#### Scenario: Include guards that form a cycle

- **WHEN** `a.h` includes `b.h`, `b.h` includes `a.h`, `main.c` includes `a.h`, and `b.h` declares `void f(void);` that `main.c` calls
- **THEN** indexing finishes, and the call's edge targets `f` in `b.h`

#### Scenario: The nearest header wins

- **WHEN** `main.c` includes `a.h` and `b.h`, `b.h` includes `c.h`, `a.h` declares `int f(int x);`, `c.h` declares `int f(int x);`, and `main.c` calls `f(1)`
- **THEN** the call's edge targets `f` in `a.h`

#### Scenario: Two headers at one depth

- **WHEN** `main.c` includes `a.h` and `b.h`, `a.h` declares `int f(int x);`, `b.h` declares `int f(int x, int y);`, and `main.c` calls `f(1, 2)`
- **THEN** the call's edge targets `f` in `b.h`

#### Scenario: A header at depth 1 and depth 2

- **WHEN** `main.c` includes `a.h` and `b.h`, `a.h` includes `b.h`, `a.h` declares `int f(int x);`, `b.h` declares `int f(int x, int y);`, and `main.c` calls `f(1, 2)`
- **THEN** the call's edge targets `f` in `b.h`

#### Scenario: The nearest header has the wrong arity

- **WHEN** `main.c` includes `a.h`, `a.h` declares `int f(int x);` and includes `b.h`, `b.h` declares `int f(int x, int y);`, and `main.c` calls `f(1, 2)`
- **THEN** the call's edge targets `f` in `a.h`, as a lone candidate in one file does today

#### Scenario: Every candidate at the first depth has the wrong arity

- **WHEN** `main.c` includes `a.h` and `b.h`, `a.h` and `b.h` each declare `int f(int x);`, `a.h` includes `c.h`, `c.h` declares `int f(int x, int y);`, and `main.c` calls `f(1, 2)`
- **THEN** the index holds no `calls` edge from the function in `main.c` that makes the call

#### Scenario: A name the file does not include

- **WHEN** `other.c` defines `int add(int a, int b)`, and `main.c` calls `add(1, 2)` but includes no file that declares `add`
- **THEN** the index holds no `calls` edge from the function in `main.c` that makes the call

### Requirement: A C static function is local to its file

In C and C++, a free function with internal linkage SHALL have `module` visibility and SHALL NOT be exported. A free function has internal linkage when its definition or an earlier declaration of it in its file says `static`. In C, any earlier declaration of the name counts. Any other free function, and any C++ member function, SHALL keep its visibility.

#### Scenario: A static helper

- **WHEN** `add.c` defines `static int clamp(int x)` and `int add(int a, int b)`
- **THEN** `clamp` has `module` visibility and is not exported, and `add` has `public` visibility and is exported

#### Scenario: A static forward declaration

- **WHEN** `util.c` declares `static int h(int);` and below it defines `int h(int x)` with no storage class
- **THEN** `h` has one node, with `module` visibility, and it is not exported

#### Scenario: A static declaration outside the definition's #if

- **WHEN** `util.c` declares `static int h(int);` at top level, and below it defines `int h(int x)` inside `#ifdef X`
- **THEN** the definition of `h` has `module` visibility, and it is not exported

#### Scenario: A C++ static member function

- **WHEN** `s.cpp` declares `class S { public: static int f() { return 0; } };`
- **THEN** `S.f` keeps `public` visibility and is exported

### Requirement: A C prototype resolves to its definition in another file

In C and C++, the extractor SHALL record whether a function node is a prototype. A call can reach a prototype that is not `static`. If exactly one non-`static` definition in another indexed C or C++ file has the same name and signature key, the call SHALL target that definition. With no such definition, or with several, the call SHALL target the prototype.

#### Scenario: The repro from #259

- **WHEN** `add.h` declares `int add(int a, int b);`, `add.c` includes `add.h` and defines `int add(int a, int b)`, and `main.c` includes `add.h` and calls `add(1, 2)` in `run`
- **THEN** the call's edge targets the definition in `add.c`, and `codegraph callers add` lists `run` as a caller of `add` in `add.c`

#### Scenario: A library prototype

- **WHEN** `vendor.h` declares `int vendor_init(void);`, no indexed file defines `vendor_init`, and `main.c` includes `vendor.h` and calls `vendor_init()`
- **THEN** the call's edge targets the prototype in `vendor.h`

#### Scenario: One definition for each platform

- **WHEN** `io.h` declares `int open_port(int n);`, both `io_posix.c` and `io_win.c` define `int open_port(int n)`, and `main.c` includes `io.h` and calls `open_port(1)`
- **THEN** the call's edge targets the prototype in `io.h`, and no edge from that call targets either definition

#### Scenario: A static definition of the same name

- **WHEN** `add.h` declares `int add(int a, int b);`, `add.c` defines only `static int add(int a, int b)`, and `main.c` includes `add.h` and calls `add(1, 2)`
- **THEN** the call's edge targets the prototype in `add.h`

#### Scenario: A prototype under an include guard

- **WHEN** `add.h` wraps `int add(int a, int b);` in `#ifndef ADD_H`, `#define ADD_H` and `#endif`, `add.c` defines `int add(int a, int b)` outside any `#if`, and `main.c` includes `add.h` and calls `add(1, 2)`
- **THEN** the call's edge targets the definition in `add.c`

#### Scenario: Pointer spacing and unnamed parameters

- **WHEN** `str.h` declares `int count(const char *);`, `str.c` defines `int count(const char* s)`, and `main.c` includes `str.h` and calls `count("x")`
- **THEN** the call's edge targets the definition in `str.c`

#### Scenario: Two definitions under #if in one file

- **WHEN** `io.h` declares `int open_port(int n);`, `io.c` defines `int open_port(int n)` under `#ifdef A` and again under `#else`, and `main.c` includes `io.h` and calls `open_port(1)`
- **THEN** the call's edge targets the prototype in `io.h`, because the count is of definitions and there are two

#### Scenario: A C++ default argument

- **WHEN** `f.hpp` declares `int f(int a, int b = 0);`, `f.cpp` defines `int f(int a, int b)`, and `main.cpp` includes `f.hpp` and calls `f(1)`
- **THEN** the call's edge targets the definition in `f.cpp`

#### Scenario: A static prototype

- **WHEN** `add.h` declares `static int add(int a, int b);`, `add.c` defines `int add(int a, int b)`, and `main.c` includes `add.h` and calls `add(1, 2)`
- **THEN** the call's edge targets the prototype in `add.h`

#### Scenario: A definition in the prototype's own file

- **WHEN** `add.h` declares `int add(int a, int b);` outside any `#if` and defines it inside `#ifdef X`, `add.c` also defines `int add(int a, int b)`, and `main.c` includes `add.h` and calls `add(1, 2)`
- **THEN** the call's edge targets the `overload_set` node named `add`, whose members are the prototype and the definition in `add.h`, as a pair under `#if` gets in one file today

#### Scenario: A C++ method of the same name

- **WHEN** `f.hpp` declares `int f(int x);`, `s.cpp` defines `int S::f(int x)` for `class S`, and `main.cpp` includes `f.hpp` and calls `f(1)`
- **THEN** the call's edge targets the prototype in `f.hpp`

#### Scenario: Another signature

- **WHEN** `add.h` declares `int add(int a, int b);`, `add.c` defines only `int add(long a, long b)`, and `main.c` includes `add.h` and calls `add(1, 2)`
- **THEN** the call's edge targets the prototype in `add.h`

### Requirement: A C prototype matches its definition by one rule

A prototype whose definition is in its own file SHALL get no node. The same-file match and the cross-file match SHALL compare the parameter types only. They SHALL ignore parameter names, the names inside a function-pointer parameter, comments, spacing and default arguments. A top-level qualifier of a parameter SHALL count. Alternatives under `#if` SHALL keep their rule.

#### Scenario: An array parameter with and without a name

- **WHEN** `arr.h` declares `int sum(int[10]);`, `arr.c` defines `int sum(int a[10])`, and `main.c` includes `arr.h` and calls `sum(v)` in `run`
- **THEN** the call's edge targets `sum` in `arr.c`

#### Scenario: A function-pointer parameter with and without names

- **WHEN** `cb.h` declares `void on(void (*)(int));`, `cb.c` defines `void on(void (*cb)(int x)) {}`, and `main.c` includes `cb.h` and calls `on(f)` in `run`
- **THEN** the call's edge targets `on` in `cb.c`

#### Scenario: Pointer spacing in one file

- **WHEN** `str.c` declares `int count(const char *);` and below it defines `int count(const char* s)`
- **THEN** `count` has one node in `str.c`

#### Scenario: A default argument in one file

- **WHEN** `s.cpp` declares `int f(int a, int b = 0);` and below it defines `int f(int a, int b)`
- **THEN** `f` has one node in `s.cpp`

### Requirement: A sync keeps C include resolution equal to a fresh index

A user can edit, add, rename or delete a C or C++ file, and run `codegraph sync` after each step. The file can be a header, an including file or a definition file. After each sync, the store SHALL hold the same nodes and edges as `codegraph index --force` over the same tree. In its scenarios, the repro from #259 is three files. `add.h` declares `int add(int a, int b);`. `add.c` includes `add.h` and defines `int add(int a, int b)`. `main.c` includes `add.h` and calls `add(1, 2)` in `run`.

#### Scenario: A definition appears after the call

- **WHEN** the repro from #259 is indexed without `add.c`, and then a user adds `add.c` with the definition and runs `codegraph sync`
- **THEN** the store holds the same nodes and edges as a fresh index, so the call targets the definition in `add.c`

#### Scenario: A header loses its prototype

- **WHEN** the repro from #259 is indexed, and then a user deletes the prototype from `add.h` and runs `codegraph sync`
- **THEN** the store holds the same nodes and edges as a fresh index, so the index holds no `calls` edge for the call in `main.c`

#### Scenario: An include is removed

- **WHEN** the repro from #259 is indexed, and then a user removes `#include "add.h"` from `main.c` and runs `codegraph sync`
- **THEN** the store holds the same nodes and edges as a fresh index, with no `imports` edge from `main.c` to `add.h`

#### Scenario: A header appears after its include

- **WHEN** `src/main.c` contains `#include "add.h"` and calls `add(1, 2)`, the repository is indexed without `src/add.h`, and then a user adds `src/add.h` with `int add(int a, int b);` and runs `codegraph sync`
- **THEN** the store holds the same nodes and edges as a fresh index, so the call targets the prototype in `src/add.h`

#### Scenario: An include cycle in a sync

- **WHEN** `a.h` includes `b.h`, `b.h` includes `a.h` and declares `void f(void);`, `main.c` includes `a.h` and calls `f()`, the repository is indexed, and then a user adds `void g(void);` to `b.h` and runs `codegraph sync`
- **THEN** the sync ends, and the store holds the same nodes and edges as a fresh index of the same tree

#### Scenario: A header is deleted

- **WHEN** the repro from #259 is indexed, and then a user deletes `add.h` and runs `codegraph sync`
- **THEN** the store holds the same nodes and edges as a fresh index, with no `imports` edge to `add.h` and no call edge from `run`

#### Scenario: A header moves to the repository root

- **WHEN** `src/main.c` includes `"add.h"`, `src/add.h` declares `int add(int a, int b);`, the repository is indexed, and then a user moves `src/add.h` to `add.h` and runs `codegraph sync`
- **THEN** the store holds the same nodes and edges as a fresh index, so the include of `src/main.c` links to `add.h`

#### Scenario: An indirect header is deleted

- **WHEN** `main.c` includes `api.h`, `api.h` includes `add.h`, `add.h` declares `int add(int a, int b);`, `add.c` defines it, `main.c` calls `add(1, 2)`, the repository is indexed, and then a user deletes `add.h` and runs `codegraph sync`
- **THEN** the store holds the same nodes and edges as a fresh index, so the index holds no `calls` edge for the call in `main.c`

#### Scenario: A header appears at the root

- **WHEN** `src/main.c` contains `#include "util/str.h"`, neither `src/util/str.h` nor `util/str.h` exists, the repository is indexed, and then a user adds `util/str.h` and runs `codegraph sync`
- **THEN** the store holds the same nodes and edges as a fresh index, so the include of `src/main.c` links to `util/str.h`

#### Scenario: A header's own include moves

- **WHEN** `main.c` includes `src/api.h`, `src/api.h` contains `#include "add.h"`, only `add.h` at the root exists and declares `int add(int a, int b);`, `main.c` calls `add(1, 2)`, the repository is indexed, and then a user adds `src/add.h` that declares `int add(int a);` and runs `codegraph sync`
- **THEN** the store holds the same nodes and edges as a fresh index, so the call in `main.c` targets `add` in `src/add.h`

#### Scenario: A nearer header appears

- **WHEN** `src/main.c` contains `#include "util/str.h"`, only `util/str.h` exists and is linked, and then a user adds `src/util/str.h` and runs `codegraph sync`
- **THEN** the store holds the same nodes and edges as a fresh index, so the include of `src/main.c` links to `src/util/str.h`

#### Scenario: A definition loses its body

- **WHEN** `p.h` declares `int add(int a, int b);`, `d.c` defines it, `main.c` includes `p.h` and calls `add(1, 2)`, the repository is indexed, and then a user removes the body of `add` in `d.c`, which leaves `int add(int a, int b);` at the same place, and runs `codegraph sync`
- **THEN** the store holds the same nodes and edges as a fresh index, so the call targets the prototype in `p.h`

#### Scenario: A prototype gains its body

- **WHEN** `p.h` declares `int add(int a, int b);`, `d.c` holds only `int add(int a, int b);`, `main.c` includes `p.h` and calls `add(1, 2)`, the repository is indexed, and then a user adds the body of `add` in `d.c` and runs `codegraph sync`
- **THEN** the store holds the same nodes and edges as a fresh index, so the call targets the definition in `d.c`

#### Scenario: A header with no symbols

- **WHEN** `main.c` includes `api.h`, `api.h` holds only `#include "add.h"`, `add.h` declares `int add(int a, int b);`, `main.c` calls `add(1, 2)`, the repository is indexed, and then a user adds the line `int y = 0;` to the body of `main` in `main.c` and runs `codegraph sync`
- **THEN** the store holds the same nodes and edges as a fresh index

#### Scenario: A definition loses static

- **WHEN** `add.h` declares `int add(int a, int b);`, `add.c` defines `static int add(int a, int b)`, `main.c` includes `add.h` and calls `add(1, 2)`, the repository is indexed, and then a user removes `static` from `add.c` and runs `codegraph sync`
- **THEN** the store holds the same nodes and edges as a fresh index, so the call targets the definition in `add.c`

#### Scenario: A second definition appears

- **WHEN** the repro from #259 is indexed, and then a user adds `add2.c` with another `int add(int a, int b)` and runs `codegraph sync`
- **THEN** the store holds the same nodes and edges as a fresh index, so the call targets the prototype in `add.h`

### Requirement: An index from before C prototypes are recorded is rebuilt once

A store written by a version that does not record C and C++ prototypes SHALL be rebuilt from scratch by its next `codegraph sync`. Later syncs SHALL be incremental.

#### Scenario: The first sync after an upgrade

- **WHEN** a store written before this change indexes the repro from #259, and the new version runs `codegraph sync`
- **THEN** the sync's `FilesReparsed` count, which `codegraph sync` prints after `reparsed=`, is the number of indexed files, and the store holds the same nodes and edges as a fresh index

#### Scenario: The syncs after the rebuild

- **WHEN** after that rebuild, a user changes the body of `void log_msg(void)` in `log.c`, which no other file calls, from `{}` to `{ int x = 1; }` and runs `codegraph sync`, then changes it to `{ int x = 2; }` and runs `codegraph sync` a third time
- **THEN** the `FilesReparsed` count of the second and the third sync, which `codegraph sync` prints after `reparsed=`, is 1

### Requirement: A store records the revision of the indexer that wrote it

WHEN a full index or a sync writes a store, the store SHALL record the revision of the binary that wrote it.

#### Scenario: A full index

- **WHEN** `codegraph index` builds a store
- **THEN** the store records the revision of the binary

#### Scenario: An incremental sync

- **WHEN** a user changes one file of an indexed tree and runs `codegraph sync`
- **THEN** the store still records the revision of the binary

#### Scenario: An exported store

- **WHEN** a store is exported and the export is imported into an empty store
- **THEN** the imported store records the revision of the exported store

### Requirement: A store from an older indexer is rebuilt once

WHEN a sync finds a store whose revision is lower than the revision of the binary, the sync SHALL rebuild the store from scratch. Later syncs SHALL be incremental. A store with no revision SHALL count as lower than every binary.

#### Scenario: A store with no revision

- **WHEN** a store has no revision and holds a method node `Put` that a fresh index of the same tree names `Gen.Put`, and no file changed, and the new version runs `codegraph sync`
- **THEN** the sync's `FilesReparsed` count, which `codegraph sync` prints after `reparsed=`, is the number of indexed files
- **AND** the store holds the same nodes and edges as a fresh index of the tree
- **AND** the store records the revision of the binary

#### Scenario: A store with a lower revision

- **WHEN** a store records a revision that is one lower than the revision of the binary, and no file changed, and that binary runs `codegraph sync`
- **THEN** the `FilesReparsed` count is the number of indexed files, and the store records the revision of the binary

#### Scenario: The syncs after the rebuild

- **WHEN** after that rebuild, a user changes one file and runs `codegraph sync`, then changes it again and runs `codegraph sync` a third time
- **THEN** the `FilesReparsed` count of the second and the third sync is 1

### Requirement: A sync refuses a store from a newer indexer

IF the revision of a store is higher than the revision of the binary, THEN a sync SHALL change nothing in the store and SHALL fail. The error SHALL name both revisions and the two exits: an upgrade of codegraph, and `codegraph index`. A daemon whose sync fails in this way SHALL stop its watcher and release the watcher lock.

#### Scenario: The refusal

- **WHEN** a store records a revision that is one higher than the revision of the binary, and a user changes one file and runs `codegraph sync`
- **THEN** the command exits with a non-zero status
- **AND** its error names the revision of the store, the revision of the binary, an upgrade of codegraph, and `codegraph index`
- **AND** the store holds the same nodes, edges and metadata as before the command

#### Scenario: A newer store that also lacks a record of an older rebuild

- **WHEN** a store records a higher revision than the binary and has no mark that C prototypes are recorded, and `codegraph sync` runs
- **THEN** the sync refuses the store, and does not rebuild it

#### Scenario: A newer indexer rebuilds the store while a sync waits

- **WHEN** a sync of an older binary passed its first look at the store, and a newer binary rebuilds the store before the sync gets the writer lock
- **THEN** the sync refuses the store, and the store still records the revision of the newer binary

#### Scenario: A full index is an exit

- **WHEN** `codegraph index` runs on a store that records a higher revision than the binary
- **THEN** the index builds the store from scratch, and the store records the revision of the binary
- **AND** a later `codegraph sync` with one file changed reparses only that file

#### Scenario: Queries keep working

- **WHEN** a store records a higher revision than the binary, and a user runs `codegraph callers` for a function that the store holds
- **THEN** the command lists the callers that the store holds

#### Scenario: A daemon meets a newer store

- **WHEN** the sync of a running daemon meets a store that records a higher revision than the binary
- **THEN** the daemon writes the error of the refusal to its log, stops its watcher and releases the watcher lock
- **AND** the index stays marked stale

#### Scenario: A newer session takes over

- **GIVEN** a session waits for the watcher lock that an older daemon holds
- **WHEN** the older daemon refuses the store, and a file then changes
- **THEN** the waiting session gets the lock, and its sync brings the changed file into the graph

#### Scenario: The server of the older session

- **WHEN** the watcher of an MCP server stopped because its sync refused the store
- **THEN** the server answers a tool call from the store
- **AND** its stderr has one line that names both revisions and says that auto-sync stays off until the server restarts

#### Scenario: A daemon in the foreground

- **WHEN** `codegraph daemon start` runs on a store that records a higher revision than the binary
- **THEN** the command exits with a non-zero status and the error of the refusal

### Requirement: A worktree index does not start from the store of another indexer revision

IF the store of the main working tree records a revision that differs from the revision of the binary, THEN a worktree index SHALL not start from a copy of that store, and SHALL index the worktree from scratch.

#### Scenario: A main store from a newer indexer

- **WHEN** the store of the main working tree records a higher revision than the binary, and the binary prepares the index of a worktree
- **THEN** the worktree's store holds the same nodes and edges as a fresh index of the worktree, and records the revision of the binary

#### Scenario: A main store from an older indexer

- **WHEN** the store of the main working tree records a lower revision than the binary, and the binary prepares the index of a worktree
- **THEN** the worktree's store holds the same nodes and edges as a fresh index of the worktree, and records the revision of the binary

### Requirement: Status shows the revision of the store and of the binary

`codegraph status` SHALL report the revision of the store as `index.builtWithExtractionVersion` and the revision of the binary as `index.currentExtractionVersion`. WHEN the two differ, `index.reindexRecommended` SHALL be true, and the text output and the `codegraph_status` tool SHALL say what the next sync does.

#### Scenario: Equal revisions

- **WHEN** the binary that wrote a store runs `codegraph status --json`
- **THEN** `index.builtWithExtractionVersion` equals `index.currentExtractionVersion`, and `index.reindexRecommended` is false

#### Scenario: A store from an older indexer

- **WHEN** a store records a lower revision than the binary, and the binary runs `codegraph status`
- **THEN** `index.builtWithExtractionVersion` is lower than `index.currentExtractionVersion`, and `index.reindexRecommended` is true
- **AND** the text output says that the next `codegraph sync` rebuilds the index
- **AND** the text output does not say that the index predates the schema version

#### Scenario: A store with no revision

- **WHEN** a store has no revision, and the binary runs `codegraph status --json`
- **THEN** `index.builtWithExtractionVersion` is 0, and `index.reindexRecommended` is true

#### Scenario: A store from a newer indexer

- **WHEN** a store records a higher revision than the binary, and the binary runs `codegraph status`
- **THEN** `index.builtWithExtractionVersion` is higher than `index.currentExtractionVersion`, and `index.reindexRecommended` is true
- **AND** the text output says that sync is off, and names an upgrade of codegraph and `codegraph index`
- **AND** the text output does not say that the index predates the schema version

#### Scenario: A stale store from a newer indexer

- **WHEN** a store records a higher revision than the binary, and a source file changed after the last sync, and the binary runs `codegraph status`
- **THEN** the text output says that sync is off, and does not advise a run of `codegraph sync`

#### Scenario: The MCP tool

- **WHEN** a store records a lower revision than the server's binary, and a client calls `codegraph_status`
- **THEN** the result says that the next `codegraph sync` rebuilds the index

### Requirement: The revision grows with each change of the indexer

The revision of a binary SHALL come from a committed record that a generator writes. WHEN the Go sources of the indexer or the versions of the tree-sitter modules differ from the ones that the record was written for, the generator SHALL raise the revision, and its check SHALL fail until the record is written again. The check SHALL also fail for a record with a lower revision than the record of the base branch, and for one with another hash than that record and a revision that is not higher.

#### Scenario: A changed source file

- **WHEN** a statement changes in a Go file of the indexer that is not a test file, and the generator runs
- **THEN** the record holds a revision that is one higher, and the hash of the new sources

#### Scenario: A change of comments or of spacing

- **WHEN** only comments, blank lines, indentation or the spaces between tokens of a Go file of the indexer change, and the generator runs
- **THEN** the record does not change

#### Scenario: A comment between two statements

- **WHEN** a comment line and a blank line are added between two adjacent statements of a Go file of the indexer, and the generator runs
- **THEN** the record does not change

#### Scenario: A changed build constraint

- **WHEN** the `//go:build` line of a Go file of the indexer changes, and the generator runs
- **THEN** the record holds a revision that is one higher

#### Scenario: A test file or a fixture

- **WHEN** only a `_test.go` file or a file under a `testdata` directory of the indexer changes, and the generator runs
- **THEN** the record does not change

#### Scenario: A renamed file

- **WHEN** a Go file of the indexer gets a new name with the same content, and the generator runs
- **THEN** the record holds a revision that is one higher

#### Scenario: A grammar update

- **WHEN** the version of a tree-sitter module in `go.mod` changes, and the generator runs
- **THEN** the record holds a revision that is one higher

#### Scenario: An update of another module

- **WHEN** only the version of a module that is not a tree-sitter module changes in `go.mod`, and the generator runs
- **THEN** the record does not change

#### Scenario: A second run

- **WHEN** the generator runs two times with no change between the runs
- **THEN** the second run does not change the record

#### Scenario: The check of a stale record

- **WHEN** a statement changes in a Go file of the indexer, and the check runs before the generator
- **THEN** the check fails, and its message names the task that writes the record

#### Scenario: The check of a current record

- **WHEN** the check runs on a tree whose record is current
- **THEN** the check passes, and reports the number of source files and of modules that it hashed

#### Scenario: A base record with a higher revision

- **WHEN** the sources differ from the record, the record holds the revision 6, the record of the base branch holds the revision 8, and the generator runs with that base record
- **THEN** the record holds the revision 9

#### Scenario: A merge that kept the older record

- **WHEN** the record holds the revision 7 and a current hash, the record of the base branch holds the revision 8 and another hash, and the check runs with that base record
- **THEN** the check fails

#### Scenario: A revert of an indexer change

- **WHEN** the record holds a current hash and the revision 6, the record of the base branch holds the revision 7, and the check runs with that base record
- **THEN** the check fails
- **AND** a run of the generator with that base record writes the revision 8

#### Scenario: A record that equals the base record

- **WHEN** the record holds a current hash and the revision 7, the record of the base branch holds the same hash and the revision 7, and the check runs with that base record
- **THEN** the check passes

#### Scenario: A changed indexer above the base record

- **WHEN** the record holds a current hash and the revision 8, the record of the base branch holds another hash and the revision 7, and the check runs with that base record
- **THEN** the check passes

#### Scenario: A record with a conflict

- **WHEN** the record holds conflict markers and two revisions, and the generator runs
- **THEN** the generator fails and writes nothing

#### Scenario: Nothing to hash

- **WHEN** the check finds no Go source file of the indexer, or no tree-sitter module in `go.mod`
- **THEN** the check fails

### Requirement: A call through a field or a variable of another declaration resolves through its recorded type

In Go, TypeScript, JavaScript and Java, the indexer SHALL use the recorded type of the declaration for these receivers: a field of a value whose type is known by the name that its module gives it, a variable of a module, a static field named through the simple name of its top-level class, and a chain of these. The declaration SHALL count in each file of the index. A recorded type SHALL give no edge for a field or a variable that the index does not hold.

#### Scenario: A Go field of a struct that another file declares

- **WHEN** `types.go` declares `type Set struct{}`, `func (s *Set) Inc(n int)` and `type DB struct { set *Set }`, and `use.go` of the same package declares `func crossField(d *DB) { d.set.Inc(1) }`
- **THEN** the call's edge targets `Set.Inc`

#### Scenario: A chain through a Go struct with no name

- **WHEN** `types.go` declares `type DB struct { mu struct { versions *Set } }`, and `use.go` of the same package declares `func crossNested(d *DB) { d.mu.versions.Inc(1) }`
- **THEN** the call's edge targets `Set.Inc`

#### Scenario: A Go variable of the package

- **WHEN** `a.go` declares `var counter *Set`, and `b.go` of the same package declares `func varCall() { counter.Inc(1) }`
- **THEN** the call's edge targets `Set.Inc`

#### Scenario: A Go variable and its call in one file

- **WHEN** one Go file declares `var counter = &Set{}` and `func varCall() { counter.Inc(1) }`
- **THEN** the call's edge targets `Set.Inc`

#### Scenario: A Go field whose type is in a third package

- **WHEN** package `db` declares `type DB struct { Versions *manifest.Set }`, and a file of package `tool` imports `db`, does not import `manifest`, and calls `d.Versions.Inc(1)` on a parameter `d *db.DB`
- **THEN** the call's edge targets `Set.Inc` of package `manifest`

#### Scenario: A TypeScript field of a parameter

- **WHEN** `holder.ts` exports `class Holder { counter: Counter }`, and `use.ts` imports `Holder` and declares `function fieldCall(h: Holder) { h.counter.bump(1) }`
- **THEN** the call's edge targets `Counter.bump`

#### Scenario: A TypeScript variable of the module

- **WHEN** one TypeScript file declares `const typed: Counter = make()` and `function varCall() { typed.bump(1) }`
- **THEN** the call's edge targets `Counter.bump`

#### Scenario: A Java static field through its class

- **WHEN** a Java class `Holder` declares `static Counter typed`, and a method of another class of the package calls `Holder.typed.bump(1)`
- **THEN** the call's edge targets `Counter.bump(int)`

#### Scenario: A TypeScript static field through its class

- **WHEN** `holder.ts` exports `class Holder { static typed: Counter }`, and `use.ts` imports `Holder` and declares `function staticCall() { Holder.typed.bump(1) }`
- **THEN** the call's edge targets `Counter.bump`

#### Scenario: A supertype of the caller has a method of the same name

- **WHEN** `Decl.java` declares `class Other { void bump(int n) {} }` and `class Base { protected Other counter; void bump(int n) {} }`, and a method of `class Sub extends Base` in `Use.java` calls `counter.bump(n)`
- **THEN** the call has one edge, and it targets `Other.bump(int)`

#### Scenario: A value with no such field

- **WHEN** a Go function with no receiver calls `d.missing.Inc(1)` on a parameter `d *DB`, and neither `DB` nor a struct that it embeds declares a field `missing`
- **THEN** the call stays unresolved and no edge targets any `Inc`

#### Scenario: A variable whose initializer is a call

- **WHEN** `a.go` declares `var pool = NewPool()`, and `b.go` of the same package calls `pool.Get()`
- **THEN** the call stays unresolved

#### Scenario: A receiver in parentheses

- **WHEN** a Go function calls `(counter).Inc(1)` on the package variable `counter *Set`
- **THEN** the call has an edge to `Set.Inc`

#### Scenario: A TypeScript variable from a module with a method of the same name

- **WHEN** a TypeScript file imports the constant `typed: Counter` by name from a module that also declares a class with a method `bump`, and calls `typed.bump(1)`
- **THEN** the call has an edge to `Counter.bump` and none to the method of that class

#### Scenario: A Go variable with the name of a method of the package

- **WHEN** one file of a Go package declares `var counter *Set`, another file declares the method `func (s *Stats) counter() int`, and a third file calls `counter.Inc(1)`
- **THEN** the call's edge targets `Set.Inc`

#### Scenario: A generic type with a union as its type argument

- **WHEN** a TypeScript class declares the field `box: Box<string | null>`, and another file calls `h.box.open(1)` on a parameter of that class
- **THEN** the call's edge targets `Box.open`

#### Scenario: A TypeScript field of `this` beside a parameter of the same name

- **WHEN** a TypeScript class declares the field `counter: Counter`, and its method `run(counter: Other)` calls `this.counter.bump(1)`
- **THEN** the call's edge targets `Counter.bump`, and no edge targets `Other.bump`

#### Scenario: A Java field of `this` beside a parameter of the same name

- **WHEN** a Java class `Base` declares `protected Counter c`, and a method `run(Other c)` of a subclass calls `this.c.bump(1)`
- **THEN** the call's edge targets `Counter.bump(int)`, and no edge targets `Other.bump(int)`

### Requirement: A variable of another module counts through its import

For the receiver of a call, a variable of another module SHALL count in Go, TypeScript and JavaScript when the file imports the module in one of these forms: a Go import with an alias, a Go import whose path ends in the name of the package, and and, in TypeScript and JavaScript, a namespace import or a named import of the name that the module gives the variable.

#### Scenario: A Go variable of another package

- **WHEN** package `store` declares `var Default *Set`, and a file of another package imports `store` and calls `store.Default.Inc(1)`
- **THEN** the call's edge targets `Set.Inc` of package `store`

#### Scenario: A Go variable of a package under an alias

- **WHEN** the package `store` of the directory `store/v2` declares `var Default *Set`, and a file of another package holds `import store "example.com/m/store/v2"` and calls `store.Default.Inc(1)`
- **THEN** the call's edge targets `Set.Inc` of that package

#### Scenario: A TypeScript variable through a namespace import

- **WHEN** `vars.ts` exports `const typed: Counter = make()`, and `use.ts` holds `import * as vars from './vars'` and calls `vars.typed.bump(1)`
- **THEN** the call's edge targets `Counter.bump`

#### Scenario: A TypeScript variable that the file imports

- **WHEN** `vars.ts` exports `const typed: Counter = make()`, and `use.ts` imports `typed` and declares `function importedCall() { typed.bump(1) }`
- **THEN** the call's edge targets `Counter.bump`

### Requirement: A long receiver gets no receiver path

A receiver with more than 32 fields in its chain, or with a form longer than 512 bytes, SHALL get no receiver path. Such a call SHALL resolve only through the types that the calling file knows.

#### Scenario: A chain past the limit

- **WHEN** a Go function calls a method through a chain of 33 fields of a parameter
- **THEN** the call reference carries no receiver path and no deferred receiver type

#### Scenario: A chain at the limit

- **WHEN** a Go function calls a method through a chain of 32 fields of a parameter
- **THEN** the call reference carries one member form as its receiver type and as its receiver path

### Requirement: A recorded type resolves only where its node says

For the receiver of a call, the recorded type of a field or a variable SHALL resolve only in the module that its node records. In Go, TypeScript and JavaScript, a type that the calling file writes with a qualifier SHALL resolve only in the module that the qualifier imports there. A Java type whose qualifier names no type in reach of the file SHALL resolve only in the package of that name. A variable with more than one declaration in its module SHALL resolve as a read of that name resolves.

#### Scenario: A library type beside a type of the same name

- **WHEN** package `db` declares `type DB struct { mu sync.Mutex }`, package `tool` declares `type Mutex struct{}` with `func (m *Mutex) Lock()`, and a function of package `tool` calls `d.mu.Lock()` on a parameter `d *db.DB`
- **THEN** the call stays unresolved, and no edge targets the `Lock` of package `tool`

#### Scenario: A field whose type the index does not hold

- **WHEN** a Go struct declares a field `mu sync.Mutex`, and a function with no receiver calls `d.mu.Lock()` on a parameter of that struct type
- **THEN** the call stays unresolved

#### Scenario: A Go variable that two files declare

- **WHEN** `counter_linux.go` and `counter_darwin.go` of one package each declare `var counter *Set`, and `use.go` of the package declares `func varCall() { counter.Inc(1) }`
- **THEN** the call's edge targets `Set.Inc`

#### Scenario: Two classes of a package each declare a member class of one name

- **WHEN** two Java files of one package each declare a class with a member class `Node` and a field `Node head`, and a call goes through the field `head` of the class of the first file
- **THEN** the call has an edge to the method of the `Node` that the first file declares, and none to the other

#### Scenario: A type that a namespace import qualifies beside a type of the same name

- **WHEN** a TypeScript file imports `* as ns` from a module that declares `Counter`, declares its own class `Counter`, and calls `this.spaced.bump(1)` through its field `spaced: ns.Counter`
- **THEN** the call's edge targets `Counter.bump` of the imported module, and no edge targets `Counter.bump` of the file

#### Scenario: A Go parameter whose qualifier names no import

- **WHEN** a Go file imports `example.com/dep/v2` with no name, declares its own type `DB` with the method `Get`, and calls `d.Get()` on a parameter `d *dep.DB`
- **THEN** the call has no edge to `DB.Get` of the file

#### Scenario: A qualified TypeScript type that the module of its qualifier does not declare

- **WHEN** a TypeScript file imports `* as ns` from a module that declares no `Counter`, declares its own class `Counter`, and calls `this.spaced.bump(1)` through its field `spaced: ns.Counter`
- **THEN** the call has no edge to `Counter.bump` of the file

#### Scenario: A qualified TypeScript type of a package outside the index

- **WHEN** a TypeScript file imports `* as http` from the package `http`, declares its own class `Server`, and calls `this.srv.listen(1)` through its field `srv: http.Server`
- **THEN** the call has no edge to `Server.listen` of the file

#### Scenario: A Java type with a package qualifier beside a type of the calling package

- **WHEN** the packages `p` and `q` each declare a class `Remote` with the method `run`, and a class of `p` calls `qualified.run()` through its field `q.Remote qualified`
- **THEN** the call's edge targets `Remote.run()` of `q`, and no edge targets `Remote.run()` of `p`

#### Scenario: A Java type that the file imports from a package outside the index

- **WHEN** a class of the package `p` imports `org.slf4j.Logger`, the index holds no such package, `p` declares its own class `Logger` with the method `info`, and the class calls `log.info(1)` through its field `Logger log`
- **THEN** the call has no edge to `Logger.info` of `p`

#### Scenario: A Java import of a nested class beside a class of that name in the calling package

- **WHEN** a class of the package `p` imports `q.Outer.Inner`, `p` declares its own class `Inner` with the method `run`, and the class calls `in.run()` through its field `Inner in`
- **THEN** the call's edge targets `Inner.run` of the file `Outer.java` of `q`, and no edge targets `Inner.run` of `p`. A call `u.in.run()` from another class of `p` has the same target

#### Scenario: A Java import from a package under an indexed package

- **WHEN** a class of the package `p` imports `com.acme.util.Logger`, the index holds the package `com.acme` with a class `Logger` and no package `com.acme.util`, and `p` declares its own class `Logger`
- **THEN** the call `log.info(1)` through the field `Logger log` has no edge

#### Scenario: A Java return type that names its package

- **WHEN** a class `Factory` of the package `p` declares `q.Remote make()`, and `p` and `q` each declare a class `Remote` with the method `run`
- **THEN** the call `f.make().run()` has its edge to `Remote.run` of `q`, and no edge to `Remote.run` of `p`

#### Scenario: A TypeScript new expression through a namespace import

- **WHEN** a TypeScript file imports `* as ns` from a module that declares `Counter`, declares its own class `Counter`, and calls `this.spaced.bump(1)` through its field `spaced = new ns.Counter()`
- **THEN** the call's edge targets `Counter.bump` of the imported module. A call `c.bump(1)` through the local `const c = new ns.Counter()` has the same target

### Requirement: A field that a supertype supplies counts for a receiver

For the receiver of a call, a field that an embedded Go struct promotes SHALL count as a field of the outer struct. This holds when the outer struct has a name and writes the embedded struct as a name with no tag and no type argument. In TypeScript, JavaScript and Java, a field that a superclass declares and that the subclass can reach SHALL count as a field of the subclass, when the index holds the extends edge from the subclass to the superclass.

#### Scenario: A field that an embedded Go struct promotes

- **WHEN** `type Base struct { set *Set }` and `type DB struct { Base }` are declared in one file, and another file of the package calls `d.set.Inc(1)` on a parameter `d *DB`
- **THEN** the call's edge targets `Set.Inc`

#### Scenario: A chain that names the embedded Go struct

- **WHEN** `type Base struct { set *Set }` and `type DB struct { Base }` are declared in one file, and another file of the package calls `d.Base.set.Inc(1)` on a parameter `d *DB`
- **THEN** the call's edge targets `Set.Inc`

#### Scenario: A Java field that a superclass declares

- **WHEN** `Base.java` declares `class Base { protected Counter counter; }`, `Holder.java` declares `class Holder extends Base`, and a method of a third class calls `h.counter.bump(1)` on a parameter `Holder h`
- **THEN** the call's edge targets `Counter.bump(int)`

### Requirement: A local name hides a variable of the module

For the receiver of a call, these local names SHALL NOT resolve as a variable of the module or as a field: a parameter, a local variable or constant, and a name of a loop, a `catch` clause or a pattern. In Go, also a named result, a type parameter, a local type and a name of a type switch or `select` case. In TypeScript and JavaScript, also a function, class or enum of a block. In Java, also a constant, field or parameter of a type inside a method. A Go named result SHALL give its written type.

#### Scenario: The name of a Go type switch

- **WHEN** a Go package declares `var v *Set`, and a function of the package declares `func pick(x any) { switch v := x.(type) { case *Other: v.Inc(1) } }`
- **THEN** no edge from that call targets `Set.Inc`

#### Scenario: A Go named result

- **WHEN** a Go package declares `var s *Set`, and a function of the package declares `func build() (s *Other) { s.Inc(1); return }`
- **THEN** the call's edge targets `Other.Inc`

#### Scenario: A TypeScript destructuring pattern

- **WHEN** a TypeScript file declares `const typed: Counter = make()` and `function local(o) { const { typed } = o; typed.bump(1) }`
- **THEN** no edge from that call targets `Counter.bump`

#### Scenario: A Java pattern variable

- **WHEN** a Java class `Base` declares `protected Counter c`, and a method of a subclass holds `if (o instanceof Other c) { c.bump(1); }`
- **THEN** no edge from that call targets `Counter.bump(int)`

#### Scenario: A Java pattern variable under a negation

- **WHEN** a Java class `Base` declares `protected Counter c`, and a method of a subclass holds `if (!(o instanceof Other c)) { return; }` and then `c.bump(1);`
- **THEN** no edge from that call targets `Counter.bump(int)`

#### Scenario: A TypeScript parameter of a function around the call with the name of an import

- **WHEN** a TypeScript file imports the variable `typed` from a module that also exports a class `Decoy` with the method `bump`, and a function `inner` inside `function outer(typed)` calls `typed.bump(1)`
- **THEN** no edge from that call targets `Decoy.bump`

#### Scenario: A name of a pattern under a TypeScript rest parameter

- **WHEN** a TypeScript module declares `const typed: Counter`, and `function local(...[typed]: any[])` calls `typed.bump(1)`
- **THEN** no edge from that call targets `Counter.bump`

#### Scenario: A field of a Java record, enum or interface inside a method

- **WHEN** a Java class `Base` declares `protected Counter c`, and a method of a subclass declares `record In(Other c)` whose method calls `c.bump(1)`
- **THEN** the call's edge targets `Other.bump(int)`, and no edge targets `Counter.bump(int)`. The same holds for a field `Other c` of an enum and of an interface inside the method

#### Scenario: A TypeScript class that a function around the call declares

- **WHEN** a TypeScript function declares the class `Local` with the static method `bump`, and a function inside it calls `Local.bump(1)`
- **THEN** the call's edge targets `Local.bump`

#### Scenario: A TypeScript parameter of a function around the call

- **WHEN** a TypeScript module declares `const typed: Counter`, and a function with the parameter `typed` holds an inner function that calls `typed.bump(1)`
- **THEN** the call has no edge to `Counter.bump`

#### Scenario: A parameter of a method of a Java anonymous class

- **WHEN** a Java class inherits the field `counter` of the type `Counter`, and a method of an anonymous class in it has the parameter `Other counter` and calls `counter.bump(1)`
- **THEN** the call has an edge to `Other.bump` and none to `Counter.bump`

#### Scenario: A bare name beside a TypeScript field of that name

- **WHEN** a TypeScript class declares the field `typed: Counter`, and a method of the class calls `typed.bump(1)` with no `this`
- **THEN** no edge from that call targets `Counter.bump` through the field. With a constant `typed: Other` of the module, the call's edge targets `Other.bump`

#### Scenario: A TypeScript for loop and a variable of the module

- **WHEN** a TypeScript module declares `let current: Counter`, and a function runs `for (current of xs) { current.bump(1) }`
- **THEN** the call's edge targets `Counter.bump`, because the loop declares no name. After a loop `for (var typed of xs) {}` in a function, a call `typed.bump(1)` has no edge to the type of a module variable `typed`

#### Scenario: A Java pattern variable outside an if statement

- **WHEN** a Java class `Base` declares `protected Counter c`, and a subclass declares the field `boolean n = o instanceof Other c && c.bump(1)`
- **THEN** no edge from that call targets `Counter.bump(int)`. The same holds for a call `c.bump(1)` after the loop `for (; !(o instanceof Other c); o = null) {}`, and with a `break` in that loop the call's edge targets `Counter.bump(int)`

#### Scenario: A constant of a Java enum inside a method

- **WHEN** a Java class `Base` declares `protected Counter c`, and a method of a subclass declares `enum In { c; void go() { c.bump(1); } }`
- **THEN** no edge from that call targets `Counter.bump(int)`

#### Scenario: A Go type that a function declares

- **WHEN** a Go package declares `var counter *Set`, and a function declares `type counter struct{ Other }` and calls `counter.Inc(counter{}, 1)`
- **THEN** no edge from that call targets `Set.Inc`

### Requirement: A field or a variable records its type as data

In Go, TypeScript, JavaScript and Java, the node of a field and of a variable or a constant of a module SHALL record the written type of the declaration, unless a requirement here gives it none. A type imported under another name SHALL have the name that its module exports. The node SHALL also record the module of that type: the module that an import of its file gives the name or the qualifier of the type, and else the module of its file. The recorded type SHALL NOT change the id of the node.

#### Scenario: A Go field with a pointer type

- **WHEN** a Go file of the package `example.com/m/internal/db` declares a struct with the field `set *Set`
- **THEN** the node of the field records the type `*Set` and the module `example.com/m/internal/db`

#### Scenario: A Go field with a qualified type

- **WHEN** a Go file imports `example.com/m/internal/manifest` and declares a struct field `Versions *manifest.Set`
- **THEN** the node of the field records the type `*manifest.Set` and the module `example.com/m/internal/manifest`

#### Scenario: A TypeScript field

- **WHEN** a TypeScript class declares the field `counter: Counter`
- **THEN** the node of the field records the type `Counter`

#### Scenario: A Java field

- **WHEN** a Java class declares `static Counter typed = new Counter();`
- **THEN** the node of the field records the type `Counter`

#### Scenario: The id of the node

- **WHEN** the type of a field changes from `*Set` to `*Other` and nothing else changes
- **THEN** the node of the field keeps its id

### Requirement: A variable with no written type records the type of its initializer

A variable or a field with no written type SHALL record the type of its initializer for these initializers only: a Go composite literal, the address of one, a Go `new` call with one argument, read as a type, and a `new` expression in TypeScript and JavaScript. Each other initializer SHALL record no type.

#### Scenario: A Go variable with an initializer

- **WHEN** a Go file declares `var counter = &Set{}`
- **THEN** the node of `counter` records the type `*Set`

#### Scenario: A Go variable with `new`

- **WHEN** a Go file declares `var counter = new(Set)`
- **THEN** the node of `counter` records the type `*Set`

#### Scenario: A Go variable with a composite literal

- **WHEN** a Go file declares `var counter = Set{}`
- **THEN** the node of `counter` records the type `Set`

#### Scenario: A variable with a literal

- **WHEN** a Go file declares `var limit = 10`
- **THEN** the node of `limit` records no type

#### Scenario: A TypeScript constant with a type assertion

- **WHEN** a TypeScript file declares `const loose = make() as Counter`
- **THEN** the node of `loose` records no type

#### Scenario: A variable with a call as its initializer

- **WHEN** a Go file declares `var pool = NewPool()`
- **THEN** the node of `pool` records no type

#### Scenario: A TypeScript constant with a new expression

- **WHEN** a TypeScript file declares `const inferred = new Counter()`
- **THEN** the node of `inferred` records the type `Counter`

### Requirement: A written type that can mislead records nothing

A declaration SHALL record no type and no module when its type text is longer than 512 bytes, or when the qualifier of its Go or TypeScript type gets no module from an import of its file. In Java, the qualifier of a type counts as its package. A TypeScript type SHALL also record none when it has no type name at its head and is no predefined type, literal type, union, intersection, tuple, array or type in parentheses. A call through such a declaration SHALL NOT resolve through a recorded type.

#### Scenario: A type text past the limit

- **WHEN** a Go file declares one variable with a type text of 512 bytes and one with a type text of 513 bytes
- **THEN** the node of the first variable records its type, and the node of the second records no type

#### Scenario: A qualifier that names no import

- **WHEN** a Go file imports `example.com/dep/v2` with no name and declares the field `db *dep.DB`
- **THEN** the node of the field records no type, and a call `d.db.Get()` has no edge to a method `Get` of a type `DB` of the declaring package

#### Scenario: A Go channel and a Go array of a type whose qualifier names no import

- **WHEN** a Go file imports `example.com/dep/v2` with no name and declares the field `sent chan dep.DB` and the variable `var table = [...]dep.DB{}`
- **THEN** the node of the field and the node of the variable record no type and no module

#### Scenario: A Java type with a package qualifier

- **WHEN** a Java class of the package `p` declares the field `q.Remote qualified`
- **THEN** the node of the field records the type `q.Remote` and the module `q`

#### Scenario: A TypeScript function type and a readonly array type

- **WHEN** a TypeScript class declares the fields `handler: (n: number) => void` and `frozen: readonly Counter[]`
- **THEN** the node of `handler` records no type and no module, and the node of `frozen` records the type `readonly Counter[]`

#### Scenario: A TypeScript readonly array of a predefined type

- **WHEN** a TypeScript class declares the field `names: readonly string[]`
- **THEN** the node of `names` records the type `readonly string[]`, as the node of a field `string[]` records its type

#### Scenario: A TypeScript indexed access type

- **WHEN** a TypeScript class declares the field `indexed: Counter["x"]`
- **THEN** the node of the field records no type

#### Scenario: A TypeScript object type

- **WHEN** a TypeScript class declares the field `object: { items: Counter[] }`
- **THEN** the node of the field records no type

### Requirement: A field of a Go struct with no name has a node

The indexer SHALL write a field node for each named field of a Go struct type with no name that is the type of a field, or that a pointer type of a field points to. The qualified name of the node SHALL be the qualified name of the outer field, a dot and the name of the field. The outer field SHALL contain it and SHALL record no type. Past 32 levels of such structs, the indexer SHALL write no node. When one declaration gives the struct to several names, only the first SHALL contain its fields.

#### Scenario: A nested field

- **WHEN** a Go file declares `type DB struct { mu struct { versions *Set } }`
- **THEN** the index holds a field node with the name `versions` and the qualified name `DB.mu.versions`, and the field `DB.mu` contains it

#### Scenario: Two levels

- **WHEN** a Go file declares `type DB struct { mu struct { log struct { queue *Set } } }`
- **THEN** the index holds the field nodes `DB.mu`, `DB.mu.log` and `DB.mu.log.queue`

#### Scenario: Search finds a nested field

- **WHEN** a user runs `codegraph search versions` on the index of the first scenario
- **THEN** the result lists the field `versions`

#### Scenario: A struct with no name past the depth limit

- **WHEN** a Go struct holds a field whose type nests structs with no name 40 levels deep
- **THEN** the index holds a field node for each of the first 32 levels and none below

#### Scenario: Two names for one struct with no name

- **WHEN** a Go struct declares `left, right struct{ side *Set }`
- **THEN** the field `left` contains the field `side`, and the field `right` contains no field

### Requirement: A call through a field or a variable records a read of it

For each field and each variable that the receiver of a call names in a chain of selections, and that the indexer finds, the indexer SHALL record a references edge with the access role read from the caller to it. This SHALL hold in the file of the declaration and in another file. A step that names an embedded Go struct SHALL give such an edge to the struct. The edge SHALL NOT depend on the method of the call. A field or a variable that the indexer does not find SHALL add no references edge.

#### Scenario: A call through one field

- **WHEN** `use.go` declares `func crossField(d *DB) { d.set.Inc(1) }` and the call resolves to `Set.Inc`
- **THEN** a references edge goes from `crossField` to the field `DB.set`, and `codegraph node set` lists `crossField` among the functions that access the field

#### Scenario: The field and the call in one file

- **WHEN** one Go file declares `type DB struct { set *Set }` and `func sameFile(d *DB) { d.set.Inc(1) }`
- **THEN** a references edge goes from `sameFile` to the field `DB.set`

#### Scenario: A caller that also writes the field

- **WHEN** one function holds `d.set = nil` and `d.set.Inc(1)`
- **THEN** one references edge goes from the function to the field `DB.set`, with the access role `read_write`

#### Scenario: A chain

- **WHEN** a function calls `d.mu.versions.Inc(1)` and the call resolves
- **THEN** references edges go from the function to the field `DB.mu` and to the field `DB.mu.versions`

#### Scenario: A variable

- **WHEN** `b.go` declares `func varCall() { counter.Inc(1) }`, and `counter` is a variable of the package that `a.go` declares
- **THEN** a references edge goes from `varCall` to the variable `counter`

#### Scenario: The method does not resolve

- **WHEN** a function calls `d.set.Missing()`, `DB` declares the field `set *Set`, and `Set` has no method `Missing`
- **THEN** a references edge goes from the function to the field `DB.set`, and the call has no call edge

#### Scenario: The field does not exist

- **WHEN** a function calls `d.missing.Inc(1)` and no field `missing` exists
- **THEN** the call adds no references edge

#### Scenario: Two calls through one field

- **WHEN** one function calls `d.set.Inc(1)` two times
- **THEN** one references edge goes from the function to the field `DB.set`

#### Scenario: A chain that names an embedded struct

- **WHEN** `type DB struct { Base }` embeds `type Base struct { set *Set }`, and a function of another file calls `d.Base.set.Inc(1)` on a parameter `d *DB`
- **THEN** the function has a references edge with the access role read to the struct `Base` and one to the field `Base.set`

### Requirement: A sync keeps the calls through a field or a variable equal to a fresh index

After a sync, the call edges and the references edges that come from a receiver through a field or a variable SHALL be the edges that a fresh index of the same tree gives. This SHALL also hold for a sync that changes only the file that declares the field, the variable, one of the types or a method of one of the types, and not the file with the call.

#### Scenario: The type of a field changes

- **WHEN** `use.go` calls `d.set.Inc(1)`, `types.go` changes the field from `set *Set` to `set *Other`, `Other` declares `Inc`, and a sync runs
- **THEN** the call's edge targets `Other.Inc`, and no edge from that call targets `Set.Inc`

#### Scenario: The type of a field changes to a type that has the method

- **WHEN** `use.go` calls `d.set.Inc(1)`, `types.go` declares `set *Set`, `Set` has no method `Inc` and `Other` has one, a sync runs, `types.go` then changes the field to `set *Other`, and a second sync runs
- **THEN** the call's edge targets `Other.Inc`

#### Scenario: An embedded struct is removed

- **WHEN** `use.go` calls `d.set.Inc(1)` through a field `set` that the embedded struct `Base` promotes to `DB`, `types.go` removes `Base` from `DB`, and a sync runs
- **THEN** the call has no edge

#### Scenario: A superclass is removed

- **WHEN** a Java method calls `h.counter.bump(1)` through a field that `Base` declares, `Holder.java` removes `extends Base`, and a sync runs
- **THEN** the call has no edge

#### Scenario: A field that the call waits on is added

- **WHEN** `use.go` calls `d.set.Inc(1)`, `DB` has no field `set`, a sync runs, `types.go` then adds the field `set *Set` to `DB`, and a second sync runs
- **THEN** the call's edge targets `Set.Inc`

#### Scenario: The field is removed

- **WHEN** `use.go` calls `d.set.Inc(1)` and the call has an edge, `types.go` removes the field `set` from `DB`, and a sync runs
- **THEN** the call has no edge, and no references edge goes from the caller to a field `set`

#### Scenario: A variable is added in another file

- **WHEN** `b.go` calls `counter.Inc(1)`, no file of the package declares `counter`, a sync runs, a new file `a.go` then declares `var counter *Set`, and a second sync runs
- **THEN** the call's edge targets `Set.Inc`

#### Scenario: The type in the middle of a chain changes

- **WHEN** `use.go` calls `d.mu.versions.Inc(1)`, `types.go` changes the nested field to `versions *Other`, and a sync runs
- **THEN** the call's edge targets `Other.Inc`

#### Scenario: The type that a field names is declared later

- **WHEN** `use.go` calls `d.set.Inc(1)`, `types.go` declares `set *Set`, no file declares `Set`, a sync runs, a new file then declares `Set` with the method `Inc`, and a second sync runs
- **THEN** the call's edge targets `Set.Inc`

#### Scenario: A struct gains an embedded struct of another file

- **WHEN** `use.go` calls `d.set.Inc(1)`, `base.go` declares `type Base struct { set *Set }`, `types.go` declares `type DB struct{}`, a sync runs, `types.go` then changes to `type DB struct { Base }`, and a second sync runs
- **THEN** the call's edge targets `Set.Inc`

#### Scenario: The type of a field drops the struct with the method

- **WHEN** `use.go` calls `d.set.Inc(1)`, `types.go` declares the field `set *Set`, `set.go` declares `type Set struct { Base }`, `base.go` declares `Base` with the method `Inc`, `set.go` then removes `Base` from `Set`, and a sync runs
- **THEN** the call has no edge

#### Scenario: The type of a field gains the struct with the method

- **WHEN** `use.go` calls `d.set.Inc(1)`, `types.go` declares the field `set *Set`, `set.go` declares `type Set struct{}`, `base.go` declares `Base` with the method `Inc`, a sync runs, `set.go` then changes to `type Set struct { Base }`, and a second sync runs
- **THEN** the call's edge targets `Base.Inc`

#### Scenario: A second declaration of a variable is added

- **WHEN** `use.go` calls `counter.Inc(1)`, `a.go` declares `var counter *Set`, a sync runs, a new file `b.go` of the package then declares `var counter *Other`, and a second sync runs
- **THEN** the call's edges are the edges that a fresh index of the tree gives

#### Scenario: The declaration that a call used is removed

- **WHEN** `use.go` calls `counter.Inc(1)`, `a.go` and `b.go` each declare `var counter *Set`, the file whose variable the call's references edge targets is then deleted, and a sync runs
- **THEN** the call's edge targets `Set.Inc`, and the call's references edge targets the variable of the other file

#### Scenario: A supertype in another file gains the method

- **WHEN** a call `d.set.inc(1)` goes through the field `set: Set1`, `Set1` extends `Base` of another file, and a sync adds the method `inc` to `Base`
- **THEN** the call has an edge to `Base.inc`, as in a fresh index

#### Scenario: A type between the recorded type and its base gains the method

- **WHEN** `Set1` extends `Mid`, `Mid` extends `Base` with the method `inc`, the call `d.set.inc(1)` has its edge to `Base.inc`, and a sync adds `inc` to `Mid`
- **THEN** the call has an edge to `Mid.inc` and none to `Base.inc`

#### Scenario: A struct of another package that the type of a field embeds is declared later

- **WHEN** a call `d.set.Inc(1)` goes through the field `set *Set`, `Set` embeds `b.Base`, the package `b` declares no `Base`, and a sync adds a file of `b` that declares `Base` with the method `Inc`
- **THEN** the call has an edge to `Base.Inc`, as in a fresh index

#### Scenario: A struct gains the embedded struct that a receiver names

- **WHEN** a call `d.Base.set.Inc(1)` has no edge because `type DB struct{}` embeds nothing, and a sync changes the declaration to `type DB struct { Base }` in a file without the call
- **THEN** the call has an edge to `Set.Inc`, as in a fresh index

#### Scenario: A struct drops the embedded struct whose method a call names

- **WHEN** a call `d.Base.Inc(1)` has its edge to `Base.Inc`, and a sync changes `type DB struct { Base }` to `type DB struct{}` in a file without the call
- **THEN** the call has no call edge, as in a fresh index

#### Scenario: The struct that the type of a field embeds moves to another package

- **WHEN** a call `d.set.Inc(1)` has its edge to `Base.Inc` of the package `b`, because `Set` embeds `b.Base`, and a sync changes `Set` to embed `c.Base` of a package `c` that also declares `Base` with `Inc`
- **THEN** the call has its edge to `Base.Inc` of `c`, as in a fresh index

#### Scenario: A struct gains the embedded struct that a receiver names through a struct between them

- **WHEN** a call `d.Base.set.Inc(1)` has no edge, `Mid` embeds `Base`, and a sync changes `type DB struct{}` to `type DB struct { Mid }` in a file without the call
- **THEN** the call has an edge to `Set.Inc`, as in a fresh index

#### Scenario: A struct above the embedded struct that a receiver names drops the struct with the method

- **WHEN** a call `d.Base.Inc(1)` has its edge to `Root.Inc`, because `Base` embeds `Mid` and `Mid` embeds `Root`, and a sync changes `Mid` to embed nothing
- **THEN** the call has no call edge, as in a fresh index

#### Scenario: The type of a field loses its export

- **WHEN** a TypeScript call `d.set.inc(1)` has its edge to `Base.inc` through the field `set: Set1` of another module, and a sync removes `export` from the class `Set1`
- **THEN** the call has no call edge, as in a fresh index

#### Scenario: The embedded struct that gives a field moves to another package

- **WHEN** a call `d.Set.Inc(1)` has its edge to `Set.Inc` of the package `b`, because `DB` embeds `b.Base` with the field `Set *Set`, and a sync changes `DB` to embed `c.Base` of a package `c` with the same declarations
- **THEN** the call has its edge to `Set.Inc` of `c`, as in a fresh index

#### Scenario: The superclass that gives a field moves to another module

- **WHEN** a TypeScript call `d.set.inc(1)` has its edge to `Set1.inc` of the module `b`, because `DB` extends `Base` of `b`, and a sync changes the import of `Base` to a module `c` with the same declarations
- **THEN** the call has its edge to `Set1.inc` of `c`, as in a fresh index

#### Scenario: One struct of a file gains the embedded struct that another struct of the file has

- **WHEN** a file declares `type A struct{ Base }` and `type DB struct{}`, `Base` has the field `set *Set`, another file calls `d.set.Inc(1)`, and a sync changes `DB` to embed `Base`
- **THEN** the call has its edge to `Set.Inc`, as in a fresh index

#### Scenario: A class loses the import of its superclass

- **WHEN** a Java class `Holder` of the package `p` imports `q.Base` and extends `Base`, `p` and `q` each declare `Base` with a field `counter`, and a sync removes the import
- **THEN** a call `h.counter.bump(1)` has its edge to `Counter.bump` of `p`, as in a fresh index

### Requirement: A successful sync removes the stale mark

WHEN a sync or a full index succeeds, codegraph SHALL remove the stale mark that the index had before the run began. Codegraph SHALL keep a mark that was set or renewed while the run was in progress. IF the run fails, THEN codegraph SHALL keep the mark. This rule covers `codegraph sync`, `codegraph index`, the startup sync of the server and each sync of the daemon.

#### Scenario: A mark from a daemon that failed

- **GIVEN** `.codegraph/.sync-pending` exists, no daemon runs, and no file changed since the last sync
- **WHEN** a user runs `codegraph sync` and then `codegraph status`
- **THEN** `codegraph status` reports that the index is up to date

#### Scenario: A full index

- **GIVEN** `.codegraph/.sync-pending` exists
- **WHEN** a user runs `codegraph index --force`
- **THEN** `.codegraph/.sync-pending` is gone

#### Scenario: The startup sync of the server

- **GIVEN** `.codegraph/.sync-pending` exists
- **WHEN** the server starts and its startup sync succeeds
- **THEN** `.codegraph/.sync-pending` is gone

#### Scenario: A daemon renews the mark during the sync

- **GIVEN** `.codegraph/.sync-pending` exists
- **WHEN** a daemon touches it while `codegraph sync` runs, and the sync succeeds
- **THEN** `.codegraph/.sync-pending` still exists

#### Scenario: A daemon sets the mark during the sync

- **GIVEN** `.codegraph/.sync-pending` does not exist
- **WHEN** a daemon creates it while `codegraph sync` runs, and the sync succeeds
- **THEN** `.codegraph/.sync-pending` still exists

#### Scenario: The next flush of the same daemon

- **WHEN** the next flush of a daemon touches the mark while a sync of that daemon still runs, and the sync succeeds
- **THEN** `.codegraph/.sync-pending` still exists

#### Scenario: A failed sync

- **GIVEN** `.codegraph/.sync-pending` exists
- **WHEN** `codegraph sync` fails
- **THEN** `.codegraph/.sync-pending` still exists

#### Scenario: The mark is a symbolic link

- **GIVEN** `.codegraph/.sync-pending` is a symbolic link to a file outside the index
- **WHEN** `codegraph sync` succeeds
- **THEN** the link is gone, and the file it pointed to is unchanged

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

### Requirement: A file record holds the build constraint of a Go file

The record of a Go file SHALL hold its whole build constraint as one expression: the `//go:build` line, or the `// +build` lines when there is no such line, together with the system and the architecture in the file name, and with `cgo` when the file imports `C`. The expression SHALL be the same on each machine. A file with no constraint SHALL have an empty one.

#### Scenario: A line and a name

- **WHEN** `disk_linux.go` starts with `//go:build !race`
- **THEN** its record holds `!race && linux`

#### Scenario: The old form

- **WHEN** a file has the lines `// +build linux darwin` and `// +build !race` above its package clause, and no `//go:build` line
- **THEN** its record holds `(linux || darwin) && !race`

#### Scenario: Both forms

- **WHEN** a file has `//go:build integration` and `// +build linux` above its package clause
- **THEN** its record holds `integration`

#### Scenario: cgo

- **WHEN** a file with no other constraint has `import "C"`
- **THEN** its record holds `cgo`

#### Scenario: A line that is no constraint

- **WHEN** a file holds `//go:build linux` below its package clause, or inside a comment block
- **THEN** its record holds an empty constraint

#### Scenario: A system in the middle of a name

- **WHEN** a module has `linux.go`, `linux_helper.go` and `disk_linux_test.go`, and none has a constraint line
- **THEN** only the record of `disk_linux_test.go` holds a constraint, which is `linux`

#### Scenario: An architecture in a name

- **WHEN** `x_arm64.go` starts with `//go:build linux || darwin`, and `x_linux_arm64.go` has no constraint line
- **THEN** the first record holds `(linux || darwin) && arm64`, and the second holds `linux && arm64`

### Requirement: A Go reference reaches only a declaration in the build of its file

A call, a type reference, a read, a write, a method owner or a route in a Go file SHALL reach only a declaration whose constraint holds in the build of that file, or a declaration of that file itself. If none does, the reference SHALL get no edge. The build of a file SHALL be the default build of the index with the fewest changes that its constraint needs. It SHALL have a system and an architecture that Go supports together, if such a build satisfies the constraint.

#### Scenario: Two copies and a caller with no constraint

- **WHEN** `a.go` has `//go:build cgo` and `b.go` has `//go:build !cgo`, each declares `func Open()`, and `run` in `main.go` calls `Open()`
- **THEN** the only edge of the call goes to `Open` of `a.go`

#### Scenario: A caller in the other build

- **WHEN** in that module `runPure` in a file with `//go:build !cgo` calls `Open()`
- **THEN** the only edge of the call goes to `Open` of `b.go`

#### Scenario: Copies for a custom tag

- **WHEN** `fake.go` with `//go:build integration` and `real.go` with `//go:build !integration` each declare `func Dial()`, and a test with `//go:build integration` and one with no constraint each call `Dial()`
- **THEN** the first test reaches `Dial` of `fake.go`, and the second reaches `Dial` of `real.go`

#### Scenario: A mixed constraint

- **WHEN** a test has `//go:build integration && !windows` and calls `Stat()`, which `stat_linux.go`, `stat_darwin.go` and `stat_windows.go` declare, and the index is made on macOS
- **THEN** the only edge of the call goes to `Stat` of `stat_darwin.go`

#### Scenario: A system with one architecture

- **WHEN** a file with `//go:build js` calls `now()`, which `now_wasm.go` and `now_amd64.go` declare, and the index is made on macOS with the architecture `amd64`
- **THEN** the only edge of the call goes to `now` of `now_wasm.go`

#### Scenario: No declaration in the build

- **WHEN** only `helper_test.go` with `//go:build integration` declares `func seed()`, and `unit_test.go` with no constraint calls `seed()`
- **THEN** the call has no edge

#### Scenario: A tagged file calls a file with no constraint

- **WHEN** `login_test.go` with `//go:build integration` calls `Login()` of a file with no constraint in another package
- **THEN** the call has an edge to `Login`, and `codegraph affected` on the file of `Login` lists the test

#### Scenario: The owner of a method

- **WHEN** `conn_linux.go` and `conn_windows.go` each declare `type Conn struct` and a method `Close` of it
- **THEN** each `Close` has its owner in its own file

#### Scenario: A constraint that no build satisfies

- **WHEN** a file with `//go:build linux && windows` calls `Open()` of a file with no constraint
- **THEN** the index holds the declarations of the file, and the call has an edge to `Open`

#### Scenario: A method with one copy for each system

- **WHEN** `conn.go` declares `type Conn struct`, `close_linux.go` and `close_darwin.go` each declare the method `Close` of it, and a file with no constraint calls `Close` on a `Conn` in an index made on macOS
- **THEN** the only edge of the call goes to `Close` of `close_darwin.go`

#### Scenario: A type with one copy for each system

- **WHEN** `opts_linux.go` and `opts_darwin.go` each declare `type Opts struct` with a field `Size`, and a function in a file with no constraint has a parameter of the type `Opts`, builds an `Opts{}` and writes its field `Size`, in an index made on macOS
- **THEN** each reference of the function goes to `opts_darwin.go`

#### Scenario: An embedded struct with one copy for each system

- **WHEN** `db.go` declares `type DB struct { Base }`, `base_linux.go` and `base_darwin.go` each declare `Base` with a method `Inc`, and a function in `use_linux.go` calls `d.Base.Inc()` on a `DB` in an index made on macOS
- **THEN** the function has no edge into `base_darwin.go`

#### Scenario: A function variable that each system sets

- **WHEN** `hook.go` declares `var Hook func()`, `init` in `hook_linux.go` sets it to `openLinux`, `init` in `hook_darwin.go` sets it to `openDarwin`, and `main.go` calls `Hook()` in an index made on macOS
- **THEN** the derived edge of the call goes to `openDarwin`, and none goes to `openLinux`

#### Scenario: An unknown value in a file of another system

- **WHEN** in that module `init` in `hook_linux.go` sets `Hook` to the result of a call instead
- **THEN** the derived edge of the call still goes to `openDarwin`

#### Scenario: The handler of a route

- **WHEN** a gin module registers `r.GET("/a", Handle)` in a file with no constraint, and `handle_linux.go`, `handle_darwin.go` and `handle_windows.go` each declare `func Handle`, in an index made on macOS
- **THEN** the only edge of the route goes to `Handle` of `handle_darwin.go`

### Requirement: The default build of an index is the system of its machine

The default build SHALL have the system and the architecture of the binary that writes the index, with `cgo`, the compiler `gc` and each release tag `go1.<n>` on, and each other tag off. The environment SHALL NOT change it. `codegraph index` SHALL store the system and the architecture.

#### Scenario: The copy of the machine

- **WHEN** `open_linux.go` and `open_darwin.go` each declare `func Open()`, a file with no constraint calls `Open()`, and a user indexes the module on macOS
- **THEN** the only edge of the call goes to `Open` of `open_darwin.go`

#### Scenario: Variables of the go command

- **WHEN** a user runs `codegraph index` on macOS with `GOOS=linux`, `CGO_ENABLED=0` and `GOFLAGS=-tags=integration` in the environment
- **THEN** the store holds the same nodes and edges as an index with none of them

#### Scenario: A release tag

- **WHEN** `new.go` with `//go:build go1.21` and `old.go` with `//go:build !go1.21` each declare `func clone()`, and a file with no constraint calls `clone()`
- **THEN** the only edge of the call goes to `clone` of `new.go`

### Requirement: A store of another system is rebuilt

WHEN a sync finds a store that another system or another architecture wrote, the sync SHALL rebuild the store from scratch and store its own system. `codegraph status` SHALL recommend a new index for such a store.

#### Scenario: One folder and two systems

- **WHEN** a store records `linux/arm64`, no file changed, and a darwin/arm64 machine runs `codegraph sync`
- **THEN** the `FilesReparsed` count is the number of indexed files, and the store holds the nodes and edges of a new index on that machine

#### Scenario: The next sync

- **WHEN** after that rebuild a user changes one file and runs `codegraph sync` on the same machine
- **THEN** the `FilesReparsed` count is 1

### Requirement: A Go type implements only an interface of a common build

An `implements` edge SHALL connect a Go type and an interface only if some build has the files of both. A struct that embeds an interface names it, so that edge SHALL follow the requirement on references instead.

#### Scenario: Two systems

- **WHEN** `a_linux.go` declares an interface `Closer` with `Close()`, `b_windows.go` declares a struct `File` with a method `Close()`, and `c.go` with no constraint declares a struct `Sock` with a method `Close()`
- **THEN** the index holds an `implements` edge from `Sock` to `Closer`, and none from `File`

#### Scenario: An embedded interface in a file that no build has

- **WHEN** `never.go` with `//go:build linux && windows` declares `type Wrap struct { Opener }` and a struct `Plain` with a method `Open()`, and `i.go` with no constraint declares the interface `Opener` with `Open()`
- **THEN** the index holds an `implements` edge from `Wrap` to `Opener`, and none from `Plain`

### Requirement: A Go method overrides only a method in the build of its file

An `overrides` edge from a Go method SHALL go only to a method whose constraint holds in the build of the file of the first method, or to a method of that file itself.

#### Scenario: The embedded type has a method for each system

- **WHEN** `c.go` declares `type Conn struct` and `type W struct { Conn }` with a method `Close` of `W`, `close_linux.go` and `close_darwin.go` each declare `Close` of `Conn`, and a user indexes the module on macOS
- **THEN** the only `overrides` edge from `Close` of `W` goes to `close_darwin.go`

#### Scenario: Two methods in a file that no build has

- **WHEN** `never.go` with `//go:build linux && windows` declares a type `N` and `type O struct { N }`, each with a method `Stop`
- **THEN** the index holds an `overrides` edge from `Stop` of `O` to `Stop` of `N`

### Requirement: A sync follows a change of a build constraint

WHEN only the build constraint of a file changes, a sync SHALL give the nodes, the edges and the file records of a new index of the tree.

#### Scenario: A copy comes into view

- **WHEN** `lib.go` with `//go:build slow` is the only file that declares `func Open()`, `main.go` with no constraint calls `Open()`, and a user removes the constraint of `lib.go` and runs `codegraph sync`
- **THEN** the call has an edge to `Open`

#### Scenario: A copy goes out of view

- **WHEN** a user then adds `//go:build slow` to `lib.go` again and runs `codegraph sync`
- **THEN** the call has no edge

#### Scenario: Two copies change places

- **WHEN** `a.go` with `//go:build cgo` and `b.go` with `//go:build !cgo` each declare `func Open()` and `var Dial = Open`, a file with no constraint uses both, and a user swaps the two constraints and runs `codegraph sync`
- **THEN** the store holds the same nodes, edges and file records as a new index, so the references go to `b.go`

#### Scenario: The constraint of an interface

- **WHEN** a struct in `b_windows.go` has the methods of an interface in `a.go`, and a user adds `//go:build linux` to `a.go` and runs `codegraph sync`
- **THEN** the store has no `implements` edge from the struct to the interface

#### Scenario: A type behind a function

- **WHEN** `a.go` with `//go:build cgo` declares `type T struct { BaseA }`, `b.go` with `//go:build !cgo` declares `type T struct { BaseB }`, both embedded types have a method `Foo`, `mk.go` has `func mk() T`, `main.go` calls `mk().Foo()`, and a user swaps the two constraints and runs `codegraph sync`
- **THEN** the call goes to `Foo` of `BaseB`, and no longer to `Foo` of `BaseA`

#### Scenario: A method in a third file

- **WHEN** `a.go` with `//go:build cgo` and `b.go` with `//go:build !cgo` each declare `type Conn struct`, `m.go` with no constraint declares the method `Close` of it, and a user swaps the two constraints and runs `codegraph sync`
- **THEN** the owner of `Close` is `Conn` of `b.go`

### Requirement: A call at the top level of a TypeScript or JavaScript file has the file as its caller

WHEN a statement at the top level of a TypeScript, TSX or JavaScript file is no import and no declaration of a variable, a function, a class or a type, the indexer SHALL record each call in it with the file node as the caller. This holds for a call in a function value at each depth, and for the value of `export default`. A call in a function or a method with a node of its own SHALL keep that node as its caller. A call inside a class expression is no part of this requirement.

#### Scenario: A call in the callback of a test

- **WHEN** `a.ts` holds `export function run() {}` and `export function go() { run(); }`, and `a.test.ts` holds `import { run } from "./a";` and `it("runs", () => { run(); });`
- **THEN** `codegraph callers run` lists `go` and `a.test.ts`

#### Scenario: A call in a callback inside two callbacks

- **WHEN** `a.ts` holds `export function nested() {}`, and `a.test.ts` imports `nested` and holds `describe("a", () => { describe("b", () => { it("deep", async () => { nested(); }); }); });`
- **THEN** `codegraph callers nested` lists `a.test.ts`

#### Scenario: A plain call at the top level

- **WHEN** `a.ts` holds `export function boot() {}`, and `plain.ts` imports `boot` and holds `boot();` at its top level
- **THEN** `codegraph callers boot` lists `plain.ts`

#### Scenario: A call in a statement with a condition

- **WHEN** `a.ts` holds `export function viaIf() {}`, and `plain.ts` imports `viaIf` and holds `if (process.env.X) { viaIf(); }` at its top level
- **THEN** `codegraph callers viaIf` lists `plain.ts`

#### Scenario: A function that the file calls at once

- **WHEN** `a.ts` holds `export function viaIife() {}`, and `plain.ts` imports `viaIife` and holds `(() => { viaIife(); })();` at its top level
- **THEN** `codegraph callers viaIife` lists `plain.ts`

#### Scenario: The value of a default export

- **WHEN** `a.ts` holds `export function viaDefault() {}`, and `conf.ts` imports `viaDefault` and holds `export default defineConfig({ plugins: [viaDefault()] });`
- **THEN** `codegraph callers viaDefault` lists `conf.ts`

#### Scenario: A function expression as the callback

- **WHEN** `a.ts` holds `export function viaExpr() {}`, and `a.test.ts` imports `viaExpr` and holds `it("fn", function () { viaExpr(); });`
- **THEN** `codegraph callers viaExpr` lists `a.test.ts`

#### Scenario: A callback in a JSX attribute

- **WHEN** `a.ts` holds `export function jsx() {}`, and `b.test.tsx` imports `jsx` and holds `render(<App onClick={() => jsx()} />);` at its top level
- **THEN** `codegraph callers jsx` lists `b.test.tsx`

#### Scenario: A JavaScript file

- **WHEN** `a.js` holds `export function run() {}`, and `a.test.js` holds `import { run } from "./a.js";` and `test("runs", () => { run(); });`
- **THEN** `codegraph callers run` lists `a.test.js`

#### Scenario: A function declared in a callback keeps its calls

- **WHEN** `a.ts` holds `export function inner() {}`, and `a.test.ts` imports `inner` and holds `it("helper", () => { function helper() { inner(); } helper(); });`
- **THEN** `codegraph callers inner` lists `helper` and does not list `a.test.ts`, and `codegraph callers helper` lists `a.test.ts`

#### Scenario: A method of a class declared in a callback keeps its calls

- **WHEN** `a.ts` holds `export function klass() {}`, and `a.test.ts` imports `klass` and holds `it("class", () => { class K { m() { klass(); } } new K().m(); });`
- **THEN** `codegraph callers klass` lists the method `m` and does not list `a.test.ts`

#### Scenario: A named function at the top level keeps its calls

- **WHEN** `a.ts` holds `export function run() {}` and `export function go() { run(); }` and no other call of `run`
- **THEN** `codegraph callers run` lists `go` and does not list `a.ts`

### Requirement: A call in the value of a Go blank variable has the file as its caller

WHEN a Go variable declaration at the package level gives the blank name `_` a value, and the declaration has as many values as names, the indexer SHALL record each call in that value with the file node as the caller. This holds for a call in a function literal in the value, at each depth.

#### Scenario: A Ginkgo suite

- **WHEN** `g/g.go` declares `func Value(x int) int { return x }`, and `g/g_test.go` of the same package holds `var _ = Describe("a", func() { It("x", func() { Value(3) }) })` and declares `Describe` and `It`
- **THEN** `codegraph callers Value` lists `g/g_test.go`, and so do `codegraph callers Describe` and `codegraph callers It`

#### Scenario: A literal inside a second container

- **WHEN** `g/g.go` declares `func Nested() {}`, and `g/g_test.go` holds `var _ = Describe("a", func() { Context("deep", func() { It("y", func() { Nested() }) }) })`
- **THEN** `codegraph callers Nested` lists `g/g_test.go`

#### Scenario: A plain call as the value

- **WHEN** `g/g.go` declares `func Register() int { return 1 }` and holds `var _ = Register()`
- **THEN** `codegraph callers Register` lists `g/g.go`

#### Scenario: An interface check gives no call

- **WHEN** `g/g.go` declares `type T struct{}`, `type I interface{ M() }` and `func (T) M() {}`, and holds `var _ I = (*T)(nil)`
- **THEN** `codegraph callers M` lists no caller

#### Scenario: A blank name beside a named variable

- **WHEN** `g/g.go` declares `func Register() int { return 1 }` and `func Second() int { return 2 }`, and holds `var _, second = Register(), Second()`
- **THEN** `codegraph callers Register` lists `g/g.go`, and `codegraph callers Second` lists the variable `second` and does not list `g/g.go`

#### Scenario: A function of the package keeps its calls

- **WHEN** `g/g.go` declares `func InInit() int { return 1 }` and `func init() { InInit() }`
- **THEN** `codegraph callers InInit` lists `init` and does not list `g/g.go`

### Requirement: A call in a function that a variable holds has the variable as its caller

WHEN the initializer of a variable holds a function value at any depth, the indexer SHALL record each call in that function with the variable as the caller. This holds in TypeScript, TSX and JavaScript for a module variable with one name, and in Go for a named package variable whose declaration has as many values as names. A call in a function or a method with its own node SHALL keep only that caller. A class field SHALL get no such edge for a function value other than a method.

#### Scenario: A function in an object of a TypeScript constant

- **WHEN** `a.ts` holds `export function extra() {}`, and `vars.ts` imports `extra` and holds `export const table = { x: () => extra() };`
- **THEN** `codegraph callers extra` lists `table` with the kind `constant` and does not list `vars.ts`

#### Scenario: A function in the argument of a call

- **WHEN** `a.ts` holds `export function viaWrap() {}`, and `vars.ts` imports `viaWrap` and holds `export let handler = wrap(() => viaWrap());`
- **THEN** `codegraph callers viaWrap` lists `handler` with the kind `variable`

#### Scenario: A function in a map of a Go variable

- **WHEN** `g/g.go` declares `func Other() {}` and holds `var hooks = map[string]func(){"o": func() { Other() }}`
- **THEN** `codegraph callers Other` lists `hooks` with the kind `variable` and does not list `g/g.go`

#### Scenario: A function in a field of a Go struct value

- **WHEN** `g/g.go` declares `func Run() error { return nil }` and `type Command struct { RunE func() error }`, and holds `var cmd = &Command{RunE: func() error { return Run() }}`
- **THEN** `codegraph callers Run` lists `cmd` with the kind `variable`

#### Scenario: A Go variable whose value is a function literal

- **WHEN** `g/g.go` declares `func Direct() {}` and holds `var fn = func() { Direct() }`
- **THEN** `codegraph callers Direct` lists `fn` with the kind `variable`

#### Scenario: A TypeScript constant that is a function keeps its node

- **WHEN** `a.ts` holds `export function topArrow() {}`, and `misc.ts` imports `topArrow` and holds `const helper = () => { topArrow(); };`
- **THEN** `codegraph callers topArrow` lists `helper` with the kind `function`, and lists no other caller

#### Scenario: A method of an object literal

- **WHEN** `a.ts` holds `export function viaMethod() {}`, and `vars.ts` imports `viaMethod` and holds `export const o = { m() { viaMethod(); } };`
- **THEN** `codegraph callers viaMethod` lists `o` with the kind `constant`

#### Scenario: A function declared in a function of a constant keeps its calls

- **WHEN** `a.ts` holds `export function deep() {}`, and `vars.ts` imports `deep` and holds `export const t = { x: () => { function h() { deep(); } h(); } };`
- **THEN** `codegraph callers deep` lists `h` and does not list `t`, and `codegraph callers h` lists `t`

#### Scenario: A function declared in a method of an object literal keeps its calls

- **WHEN** `a.ts` holds `export function deeper() {}`, and `vars.ts` imports `deeper` and holds `export const q = { m() { function h() { deeper(); } h(); } };`
- **THEN** `codegraph callers deeper` lists `h` and does not list `q`

#### Scenario: A method of a class declared in a function of a constant keeps its calls

- **WHEN** `a.ts` holds `export function inClass() {}`, and `vars.ts` imports `inClass` and holds `export const u = wrap(() => { class K { k() { inClass(); } } return K; });`
- **THEN** `codegraph callers inClass` lists the method `k` and does not list `u`

#### Scenario: A Go declaration with more names than values

- **WHEN** `g/g.go` declares `func Twice() {}` and `func Pair(f func()) (int, int) { return 1, 2 }`, and holds `var a, b = Pair(func() { Twice() })`
- **THEN** `codegraph callers Twice` lists no caller

#### Scenario: Callees of the variable

- **WHEN** the file `vars.ts` of the first scenario is indexed, and a user runs `codegraph callees table`
- **THEN** the output lists `extra`

#### Scenario: A function in the value of a class field

- **WHEN** `a.ts` holds `export function viaField() {}`, and `vars.ts` imports `viaField` and holds `export class Service { f = () => viaField(); }`
- **THEN** `codegraph callers viaField` lists no caller

### Requirement: A name that a callback declares hides a function of the module

WHEN a call that gets the file or a variable as its caller names a parameter of a function value around it, or a variable that a function value, a block or a loop around it declares in a statement before the call, the indexer SHALL read the name as that local. Such a call SHALL get no edge to a function of the module or of the package with the same name. A name that a function declaration gives, and a variable that a later statement declares, are no part of this requirement.

#### Scenario: A constant of the callback

- **WHEN** `a.ts` holds `export function hidden() {}`, and `a.test.ts` imports `hidden` and holds `it("hidden", () => { const hidden = () => {}; hidden(); });` and no other use of the name
- **THEN** `codegraph callers hidden` lists no caller

#### Scenario: A parameter of the callback

- **WHEN** `a.ts` holds `export function param() {}`, and `a.test.ts` imports `param` and holds `it("param", (param) => { param(); });` and no other use of the name
- **THEN** `codegraph callers param` lists no caller

#### Scenario: A constant of the callback around it

- **WHEN** `a.ts` holds `export function outerHidden() {}`, and `a.test.ts` imports `outerHidden` and holds `describe("outer", () => { const outerHidden = () => {}; it("x", () => { outerHidden(); }); });`
- **THEN** `codegraph callers outerHidden` lists no caller

#### Scenario: The same name in a second callback is not hidden

- **WHEN** `a.ts` holds `export function hidden() {}`, and `a.test.ts` imports `hidden` and holds `it("one", () => { const hidden = () => {}; hidden(); });` and `it("two", () => { hidden(); });`
- **THEN** `codegraph callers hidden` lists `a.test.ts`

#### Scenario: A variable of a loop at the top level

- **WHEN** `a.ts` holds `export function impl() {}` and `export function shown() {}`, and `a.test.ts` imports both and holds `for (const impl of impls) { it("x", () => { impl(); shown(); }); }`
- **THEN** `codegraph callers impl` lists no caller, and `codegraph callers shown` lists `a.test.ts`

#### Scenario: A constant of a block at the top level

- **WHEN** `a.ts` holds `export function blockHidden() {}` and `export function shown() {}`, and `plain.ts` imports both and holds `if (process.env.X) { const blockHidden = () => {}; blockHidden(); shown(); }`
- **THEN** `codegraph callers blockHidden` lists no caller, and `codegraph callers shown` lists `plain.ts`

#### Scenario: A parameter of a method of an object literal

- **WHEN** `a.ts` holds `export function viaParam() {}` and `export function shown() {}`, and `vars.ts` imports both and holds `export const o = { m(viaParam) { viaParam(); shown(); } };`
- **THEN** `codegraph callers viaParam` lists no caller, and `codegraph callers shown` lists `o`

#### Scenario: A constant of a method of an object literal

- **WHEN** `a.ts` holds `export function viaLocal() {}`, and `vars.ts` imports `viaLocal` and holds `export const o = { m() { const viaLocal = () => {}; viaLocal(); } };`
- **THEN** `codegraph callers viaLocal` lists no caller

#### Scenario: A Go local of the function literal around it

- **WHEN** `g/g.go` declares `func Hidden(x int) int { return x }`, and `g/g_test.go` holds `var _ = Describe("hidden", func() { Hidden := func(x int) int { return x }; It("h", func() { Hidden(1) }) })`
- **THEN** `codegraph callers Hidden` lists no caller

#### Scenario: A Go parameter of the function literal

- **WHEN** `g/g.go` declares `func Param(x int) int { return x }`, and `g/g_test.go` holds `var _ = Describe("param", func() { It("p", func(Param func(int) int) { Param(2) }) })`
- **THEN** `codegraph callers Param` lists no caller

#### Scenario: A local of the function that a variable holds

- **WHEN** `g/g.go` declares `func Other() {}` and holds `var hooks = map[string]func(){"o": func() { Other := func() {}; Other() }}`
- **THEN** `codegraph callers Other` lists no caller

### Requirement: An assignment in a callback counts for a call through its variable

WHEN a function value whose calls get the file or a variable as their caller assigns a value to a variable of the module or of the package, the indexer SHALL record that assignment with the same node as its source. A call through a variable that has more than one assigned function SHALL get no `calls` edge to one of them, as in the body of a named function.

#### Scenario: A callback sets the variable

- **WHEN** `a.ts` holds `export function real() {}` and `export function stub() {}`, and `a.test.ts` imports both and holds `let run = real;`, `beforeEach(() => { run = stub; });` and `it("x", () => { run(); });`
- **THEN** `codegraph callers real` lists no caller, and `codegraph callers stub` lists no caller

#### Scenario: No callback sets the variable

- **WHEN** `a.ts` holds `export function real() {}`, and `a.test.ts` imports `real` and holds `let run = real;` and `it("x", () => { run(); });`
- **THEN** `codegraph callers real` lists `a.test.ts`

#### Scenario: A Ginkgo container sets the variable

- **WHEN** `g/g.go` declares `func Real() {}`, `func Stub() {}` and `var run = Real`, and `g/g_test.go` holds `var _ = Describe("a", func() { BeforeEach(func() { run = Stub }); It("x", func() { run() }) })`
- **THEN** `codegraph callers Real` lists no caller

#### Scenario: No Ginkgo container sets the variable

- **WHEN** `g/g.go` declares `func Real() {}` and `var run = Real`, and `g/g_test.go` holds `var _ = Describe("a", func() { It("x", func() { run() }) })`
- **THEN** `codegraph callers Real` lists `g/g_test.go`

#### Scenario: A function of a variable sets a second variable

- **WHEN** `g/g.go` declares `func Real() {}`, `func Stub() {}`, `var run = Real` and `func Use() { run() }`, and holds `var hooks = map[string]func(){"swap": func() { run = Stub }}`
- **THEN** `codegraph callers Real` lists no caller

### Requirement: A TypeScript, JavaScript or Go file that is a caller has the row of a file

WHEN the file node is the caller of a call in a TypeScript, TSX, JavaScript or Go file, `callers`, `callees` and `impact` SHALL report that file as they report each other caller, with the kind `file` and the path of the file as its name.

#### Scenario: Callers lists the file

- **WHEN** `a.ts` holds `export function run() {}` and `export function go() { run(); }`, `a.test.ts` holds `import { run } from "./a";` and `it("runs", () => { run(); });`, and a user runs `codegraph callers run`
- **THEN** the output is `run has 2 caller(s):`, then `  a.test.ts (file) a.test.ts:1`, then `  go (function) a.ts:2`

#### Scenario: The JSON row of the file

- **WHEN** the same files are indexed, and a user runs `codegraph callers run --json`
- **THEN** one caller has `"name":"a.test.ts"`, `"kind":"file"`, `"filePath":"a.test.ts"` and `"startLine":1`

#### Scenario: Callees of the file

- **WHEN** the same files are indexed, and a user runs `codegraph callees a.test.ts`
- **THEN** the output lists `run`

#### Scenario: Impact reaches the file

- **WHEN** the same files are indexed, and a user runs `codegraph impact run`
- **THEN** the output lists `a.test.ts` with the kind `file`

#### Scenario: A Go file

- **WHEN** `g/g.go` declares `func Value(x int) int { return x }`, `g/g_test.go` holds `var _ = Describe("a", func() { It("x", func() { Value(3) }) })`, and a user runs `codegraph callers Value`
- **THEN** the output lists `g/g_test.go (file) g/g_test.go:1`

### Requirement: A sync keeps the calls of a file and of a variable equal to a fresh index

A sync SHALL give the same graph as a fresh index of the same tree for each call that has a file or a variable as its caller in TypeScript, TSX, JavaScript and Go. This holds when the file of the caller did not change and the declaration that its call names did.

#### Scenario: The callee gets a new name

- **WHEN** `a.ts` holds `export function run() {}`, `a.test.ts` holds `import { run } from "./a";` and `it("runs", () => { run(); });`, both are indexed, and an edit of `a.ts` gives the function the name `run2` before a sync
- **THEN** `a.test.ts` has no call edge, as in a fresh index

#### Scenario: The callee gets its name back

- **WHEN** the tree of the scenario before is synced, and an edit of `a.ts` gives the function the name `run` again before a second sync
- **THEN** `codegraph callers run` lists `a.test.ts`, as in a fresh index

#### Scenario: The file of the callee appears

- **WHEN** `a.test.ts` holds `import { later } from "./late";` and `later();`, it is indexed while `late.ts` does not exist, and a sync runs after `late.ts` is added with `export function later() {}`
- **THEN** `codegraph callers later` lists `a.test.ts`

#### Scenario: A callback calls another function

- **WHEN** `a.test.ts` is indexed with `it("runs", () => { run(); });`, and an edit changes that line to `it("goes", () => { go(); });` before a sync
- **THEN** `codegraph callers go` lists `a.test.ts`, and `codegraph callers run` does not

#### Scenario: The test file moves

- **WHEN** `a.test.ts` is indexed with a call of `run` in a callback, and the file moves to `sub/a.test.ts` with its import changed to `"../a"` before a sync
- **THEN** `codegraph callers run` lists `sub/a.test.ts` and does not list `a.test.ts`

#### Scenario: A file with a plain call is deleted

- **WHEN** `plain.ts` is indexed with `run();` at its top level, and the file is deleted before a sync
- **THEN** `codegraph callers run` does not list `plain.ts`

#### Scenario: A Go callee gets a new name

- **WHEN** `g/g.go` and `g/g_test.go` of the scenario "A Ginkgo suite" are indexed, and an edit of `g/g.go` gives `Value` the name `Value2` before a sync
- **THEN** the file `g/g_test.go` has no call edge to `Value2`, and its other call edges are those of a fresh index

#### Scenario: A Go variable with a function goes away

- **WHEN** `g/g_test.go` is indexed with `var hooks = map[string]func(){"o": func() { Other() }}`, and an edit removes that line before a sync
- **THEN** `codegraph callers Other` lists no caller

### Requirement: A sync of a large part of a large repository runs a full index

WHEN a sync must reparse more than 1,000 files and more than 25 % of the source files of the repository, the sync SHALL write nothing and SHALL run a full index in its place. The files to reparse are the added files, the changed files and each other file that the sync reparses because of them. A deleted file does not count.

#### Scenario: Many changed files

- **WHEN** a repository has 4,000 source files, 1,001 of them changed, and a sync runs
- **THEN** the sync runs a full index
- **AND** the store holds the same nodes, edges and file records as a fresh index of the tree

#### Scenario: Exactly 1,000 files

- **WHEN** a repository has 1,200 source files, and a sync must reparse 1,000 of them
- **THEN** the sync reparses those files and runs no full index

#### Scenario: Exactly 25 % of the files

- **WHEN** a repository has 4,004 source files, and a sync must reparse 1,001 of them
- **THEN** the sync reparses those files and runs no full index

#### Scenario: The files that depend on one change

- **WHEN** one file changes, and the files that the sync must reparse because of it bring the count above both limits
- **THEN** the sync runs a full index
- **AND** the store holds the same nodes, edges and file records as a fresh index of the tree

#### Scenario: A count that passes the limits late

- **WHEN** the first files of a sync are below the limits, and the files that it adds after it parsed them bring the count above both limits
- **THEN** the sync runs a full index
- **AND** the store holds the same nodes, edges and file records as a fresh index of the tree

#### Scenario: Many deleted files

- **WHEN** more than 1,000 files and more than 25 % of the files are deleted, and the sync must reparse fewer than 1,000 files
- **THEN** the sync removes the records of the deleted files and runs no full index

#### Scenario: The counts of the summary

- **WHEN** a sync ran a full index because of the limits
- **THEN** its summary counts each indexed file as reparsed

#### Scenario: The full index fails

- **WHEN** a sync runs a full index because of the limits, and the full index fails
- **THEN** the sync returns the error of the full index, and the store holds the graph from before the sync

### Requirement: A caller that limits a sync gets no full index from its size

WHERE the caller of a sync sets a limit on the number of changed files, and the repository has more source files than that limit, a sync that must reparse more files than the limits for a full index SHALL return an error in place of the full index. The error SHALL hold the number of files to reparse and the number of source files. The store SHALL stay as it was.

#### Scenario: The dependents pass the limits

- **WHEN** a caller allows 50 changed files, one file changed, and the files that depend on it bring the sync above the limits for a full index
- **THEN** the sync returns the error and runs no full index
- **AND** the store holds the graph from before the sync

#### Scenario: The dependents pass the limits late

- **WHEN** a caller allows 50 changed files, one file changed, and the files that the sync adds after it parsed the first ones bring the count above the limits for a full index
- **THEN** the sync returns the error and runs no full index
- **AND** the store holds the graph from before the sync

#### Scenario: The changed files pass the limit of the caller

- **WHEN** a caller allows 50 changed files, and 2,000 of 4,000 files changed
- **THEN** the sync returns the error for too many changed files, as before this change

#### Scenario: A repository that is not larger than the limit of the caller

- **WHEN** a caller allows 4,000 changed files, the repository has 4,000 source files, and 2,000 of them changed
- **THEN** the sync runs a full index

#### Scenario: A repository with one file more than the limit of the caller

- **WHEN** a caller allows 3,999 changed files, the repository has 4,000 source files, and 2,000 of them changed
- **THEN** the sync returns the error and runs no full index

### Requirement: A sync says that it became a full index

WHEN a sync ran a full index because of the limits on the files to reparse, and the full index succeeded, `codegraph sync` and the startup sync of `codegraph serve` SHALL write the line `sync: <n> of <total> files to reparse, so a full index ran` to stderr one time, and the daemon and the file watcher SHALL write it to their log. `<n>` is the number of files to reparse that the sync knew when it stopped, and `<total>` is the number of source files.

#### Scenario: The sync command

- **WHEN** a user runs `codegraph sync` after 3,000 of 4,761 files changed
- **THEN** stderr holds the line `sync: 3000 of 4761 files to reparse, so a full index ran`
- **AND** stdout holds the two lines of the summary in the form from before this change, with `reparsed=4761`

#### Scenario: The quiet flag

- **WHEN** a user runs `codegraph sync --quiet`, and the sync runs a full index because of the limits
- **THEN** the command does not write the line

#### Scenario: The startup sync of the server

- **WHEN** `codegraph serve --mcp` starts, and its startup sync runs a full index because of the limits
- **THEN** stderr holds the line, and stdout holds only protocol messages

#### Scenario: The daemon and the watcher

- **WHEN** files change while the daemon or the file watcher of the server runs, and its sync runs a full index because of the limits
- **THEN** the log holds the line one time

#### Scenario: Another reason for a full index

- **WHEN** a sync runs a full index because an older indexer wrote the store, or because a build constraint changed
- **THEN** no output holds the line

#### Scenario: A full index that fails

- **WHEN** a sync runs a full index because of the limits, and the full index fails
- **THEN** no output holds the line, and the error is reported as before this change
