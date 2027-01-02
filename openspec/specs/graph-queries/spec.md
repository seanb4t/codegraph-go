# graph-queries Specification

## Purpose
How a query names a symbol that has several definitions, such as overloads or functions of one name in several files, and how it reports across them, in the CLI and the MCP tools.

## Requirements

### Requirement: A bare name that is a set reports across its overloads

A query can name a symbol by its bare name. When that name has an `overload_set` node, `callers`, `callees` and `impact` SHALL report across every overload in the set. Each result SHALL carry the signature of the overload it belongs to. The ambiguous callers of the set SHALL be included and marked ambiguous.

#### Scenario: Callers of an overloaded name

- **WHEN** `Logger` declares `log(String)` and `log(String, Throwable)`, one file calls `log("a")`, another calls `log("b", e)`, and a user runs `codegraph callers log`
- **THEN** both calls are listed, each with the signature of the overload it targets

#### Scenario: An ambiguous caller

- **WHEN** a file calls `add(null)` where `add(int)` and `add(String)` exist, and a user runs `codegraph callers add`
- **THEN** the call is listed once and marked ambiguous

### Requirement: A signature selects one overload

`node`, `callers`, `callees` and `impact` SHALL accept `--signature <types>`, which selects one overload by its parameter types. `callers` on one overload SHALL also list the set's ambiguous callers, marked ambiguous, and SHALL NOT list a caller that resolved to another overload.

#### Scenario: Callers of one overload

- **WHEN** `log(String)` and `log(String, Throwable)` exist, one file calls `log("a")` and another calls `log("b", e)`, and a user runs `codegraph callers log --signature "String, Throwable"`
- **THEN** only the call `log("b", e)` is listed

#### Scenario: A signature that matches no overload

- **WHEN** a user runs `codegraph callers log --signature "int"` and no `log(int)` exists
- **THEN** the command reports that no overload of `log` has that signature and lists the signatures that exist

### Requirement: The MCP tools expose the same selection

The MCP tools `codegraph_node`, `codegraph_callers`, `codegraph_callees` and `codegraph_impact` SHALL accept a `signature` input with the meaning of `--signature`. Their results SHALL carry the signature label of the CLI output.

#### Scenario: An MCP callers call on a set

- **WHEN** an agent calls `codegraph_callers` with `symbol: "log"` and no `signature`, and `log` has two overloads
- **THEN** the result lists the callers of both overloads, each with its signature

### Requirement: A bare name with several definitions reports across them

A definition of a name is a node with that name that is not an `overload_set` node. When a bare name has more than one definition and no `--signature` is given, `callers`, `callees` and `impact` SHALL report across every definition. The result SHALL NOT depend on the ids of the nodes. This rule includes the members of an overload set and a definition outside the set.

#### Scenario: Two functions of one name in two files

- **WHEN** `a.py` declares `def run()` whose body calls `load()`, `b.py` declares `def run()` whose body calls `save()`, and a user runs `codegraph callees run`
- **THEN** both `load` and `save` are listed

#### Scenario: A typing stub and the real function

- **GIVEN** `lib.py` declares `to_list` under `@overload` and then declares the real `to_list`
- **AND** the function `build` in `app.py` calls `to_list(x)`
- **WHEN** a user runs `codegraph callers to_list`
- **THEN** `build` is listed

#### Scenario: A method and a test helper of one name

- **GIVEN** a class declares the method `prepare_url`, which calls `requote_uri`
- **AND** a test file declares a function `prepare_url` with no call in its body
- **WHEN** a user runs `codegraph callees prepare_url`
- **THEN** `requote_uri` is listed

#### Scenario: Impact over two definitions

- **WHEN** `a.go` declares `func Reset()` called by `A`, `b.go` in another package declares `func Reset()` called by `B`, and a user runs `codegraph impact Reset`
- **THEN** both `A` and `B` are listed as affected

#### Scenario: An overload set and a definition outside it

- **WHEN** `Logger` declares `log(String)` and `log(String, Throwable)`, another file declares an unrelated function `log()` called by `main`, and a user runs `codegraph callers log`
- **THEN** the callers of both overloads are listed
- **AND** `main` is listed

### Requirement: A result over several definitions lists them

If a query starts from definitions that are not all members of one overload set, it spans definitions. The output of such a query SHALL list the definitions. If the query finds no result, the output SHALL still list them. The `--json` output SHALL carry the list in a `definitions` field. A query over one overload set alone SHALL NOT list definitions.

#### Scenario: The definitions are listed

- **WHEN** `a.py:1` and `b.py:1` each declare `def run()`, `main` calls the one in `a.py`, and a user runs `codegraph callers run`
- **THEN** the output states that `run` has 2 definitions and lists `a.py:1` and `b.py:1`

#### Scenario: A query that spans definitions and finds no result

- **WHEN** `a.py:1` and `b.py:1` each declare `def run()`, no function calls either, and a user runs `codegraph callers run`
- **THEN** the output states that `run` has 0 callers
- **AND** the output lists `a.py:1` and `b.py:1` as the 2 definitions of `run`

#### Scenario: JSON output over several definitions

- **WHEN** `a.py:1` and `b.py:1` each declare `def run()`, and a user runs `codegraph callers run --json`
- **THEN** the JSON object has a `definitions` list with both definitions

#### Scenario: One overload set alone

- **WHEN** `Logger` declares `log(String)` and `log(String, Throwable)`, no other node is named `log`, and a user runs `codegraph callers log --json`
- **THEN** each entry of `callers` has its `signature` field
- **AND** the JSON object has no `definitions` field, and no entry has a `definition` field

### Requirement: A definition is named by its file and line

Where the output names a definition, the name SHALL be the file and the line of the definition, as `<file>:<line>`. A package has no file, and a type whose parts are in several files has none. Such a definition SHALL be named by its kind and its qualified name.

#### Scenario: A function and a package of one name

- **WHEN** a Go module has the package `example.com/app/cache`, `main.go:3` declares `func cache()`, and a user runs `codegraph callers cache`
- **THEN** the output lists the 2 definitions `main.go:3` and `package example.com/app/cache`

### Requirement: A row of a query that spans definitions names its definition

When a query spans definitions, each result of `callers` and `callees` SHALL name the definition it belongs to. A result that belongs to two definitions SHALL appear once for each. A caller marked ambiguous calls an overload set and not one definition, and SHALL name no definition. A callee marked ambiguous is itself an overload set, and SHALL name the definition that makes the call. The `--json` output SHALL carry the name in a `definition` field of the entry.

#### Scenario: A caller names the definition it calls

- **WHEN** `a.py:1` and `b.py:1` each declare `def run()`, `main` calls the one in `a.py`, and a user runs `codegraph callers run --json`
- **THEN** the entry for `main` has a `definition` field that holds `a.py:1`

#### Scenario: A signature that matches in two files

- **GIVEN** `Logger.java:4` and `Audit.java:7` each declare `log(String)`
- **AND** `Main.start` calls the one in `Logger.java`, and `Job.run` calls the one in `Audit.java`
- **WHEN** a user runs `codegraph callers log --signature "String" --json`
- **THEN** the entry for `Main.start` has the `definition` `Logger.java:4`, and the entry for `Job.run` has the `definition` `Audit.java:7`

#### Scenario: An ambiguous callee in a query that spans definitions

- **GIVEN** `Job.java` and `Main.java` each declare a method `run`, at lines 3 and 8
- **AND** the `run` in `Job.java` calls `log(null)`, and `Logger` declares `log(String)` and `log(Throwable)`
- **WHEN** a user runs `codegraph callees run --json`
- **THEN** the entry for `log` is marked ambiguous and its `definition` field is `Job.java:3`

#### Scenario: An ambiguous caller in a query that spans definitions

- **GIVEN** `Calc` declares `add(int)` and `add(String)`, and `Run.go` calls `add(null)`
- **AND** another file declares an unrelated function `add()`
- **WHEN** a user runs `codegraph callers add --json`
- **THEN** the entry for `Run.go` is marked ambiguous and has no `definition` field

### Requirement: Impact names each start definition

When an `impact` query spans definitions, each definition SHALL be a result that names itself. A symbol that the walk reaches SHALL appear once and name no definition.

#### Scenario: Impact reaches one symbol from two definitions

- **WHEN** `a.go` and `b.go` in two packages each declare `func Reset()`, `main` calls both, and a user runs `codegraph impact Reset --json`
- **THEN** `affected` holds both `Reset` definitions, each with its `definition` field
- **AND** `affected` holds `main` once, with no `definition` field

### Requirement: The order of the results does not depend on node ids

The results of `callers`, `callees` and `impact` SHALL be ordered by file, then name, then line. Results that are equal in all three SHALL be ordered by the name of their definition, then by their signature, then by their kind, then by their module. The list of definitions SHALL be ordered by file, then line, then kind, qualified name and module.

#### Scenario: One caller of two definitions

- **WHEN** `a.go:1` and `b.go:1` in two packages each declare `func Reset()`, `main` calls both, and a user runs `codegraph callers Reset`
- **THEN** `main` is listed twice, first with the definition `a.go:1` and then with `b.go:1`

#### Scenario: Tied results of one definition

- **WHEN** one function `run` exists, a method `x` and a function `x` at the same line of `c.go` call it, and a user runs `codegraph callers run`
- **THEN** the function `x` is listed before the method `x`

#### Scenario: Tied results of two modules

- **WHEN** one line of `src/lib.rs` holds `fn f() {} mod b { fn run() { super::f(); } } mod a { fn run() { super::f(); } }`, and a user runs `codegraph callers f`
- **THEN** the `run` of `a` is listed before the `run` of `b`

### Requirement: A name with one definition keeps its output

When a bare name has exactly one definition, `callers`, `callees` and `impact` SHALL give the output they gave before this requirement. This holds byte for byte, for the text output and for `--json`, with three exceptions: results that are equal in file, name and line follow the order requirement above, `impact` follows only stored calls, and a row of a declaration with a module names the module. The `--json` output SHALL NOT contain the `definitions` field or a `definition` field.

#### Scenario: One definition in JSON

- **WHEN** one function `Alpha` exists, `Beta` calls it, and a user runs `codegraph callers Alpha --json`
- **THEN** the JSON object has exactly the keys `symbol` and `callers`
- **AND** the entry for `Beta` has exactly the keys `name`, `kind`, `filePath` and `startLine`

#### Scenario: One definition in text

- **WHEN** one function `Alpha` exists, `Beta` calls it, and a user runs `codegraph callers Alpha`
- **THEN** the first line is `Alpha has 1 caller(s):`
- **AND** the output has no line that lists definitions

#### Scenario: One definition and a caller in a module

- **WHEN** `src/lib.rs` holds `fn alpha() {}` and `mod tests { fn beta() { super::alpha(); } }`, and a user runs `codegraph callers alpha --json`
- **THEN** the JSON object has exactly the keys `symbol` and `callers`
- **AND** the entry for `beta` has exactly the keys `name`, `kind`, `module`, `filePath` and `startLine`

### Requirement: A file selects the definitions in it

`callers`, `callees` and `impact` SHALL accept `--file <path>`. With it, the query SHALL start only from the definitions whose file path contains the value. The comparison SHALL ignore letter case and SHALL treat `\` as `/`, as `node --file` does. `--file` and `--signature` together SHALL select the definitions that match both. When no definition matches, the command SHALL fail and list each file that holds a definition once.

#### Scenario: Callees of the definition in one file

- **WHEN** `a.py` declares `def run()` whose body calls `load()`, `b.py` declares `def run()` whose body calls `save()`, and a user runs `codegraph callees run --file a.py`
- **THEN** `load` is listed and `save` is not
- **AND** the output has no line that lists definitions

#### Scenario: A file named by the end of its path

- **WHEN** `src/app/models.py` and `tests/conftest.py` each declare `prepare_url`, and a user runs `codegraph callees prepare_url --file models.py`
- **THEN** only the callees of the definition in `src/app/models.py` are listed

#### Scenario: A file with no definition of the name

- **WHEN** `a.py` declares `def run()` twice, `b.py` declares `def run()`, and a user runs `codegraph callers run --file c.py`
- **THEN** the command exits non-zero and says that no definition of `run` is in a file that matches `c.py`
- **AND** the message lists `a.py` once and `b.py` once

#### Scenario: A file and a signature

- **GIVEN** `Logger.java` declares `log(String)` and `log(String, Throwable)`, and `Audit.java` declares `log(String)`
- **AND** `Main.start` calls `log("a")` of `Logger`, `Main.stop` calls `log("b", e)` of `Logger`, and `Job.run` calls `log("c")` of `Audit`
- **WHEN** a user runs `codegraph callers log --file Logger.java --signature "String"`
- **THEN** `Main.start` is listed, and `Main.stop` and `Job.run` are not

### Requirement: The MCP tools select by file

The MCP tools `codegraph_callers`, `codegraph_callees` and `codegraph_impact` SHALL accept an optional `file` input with the meaning of `--file`. Without it, they SHALL report across every definition of the name, as the CLI commands do.

#### Scenario: An MCP callers call on a name with two definitions

- **WHEN** `a.py` and `b.py` each declare `def run()`, each has one caller, and an agent calls `codegraph_callers` with `symbol: "run"` and no `file`
- **THEN** the result lists both callers

#### Scenario: An MCP callees call with a file

- **GIVEN** `a.py` declares `def run()` whose body calls `load()`
- **AND** `b.py` declares `def run()` whose body calls `save()`
- **WHEN** an agent calls `codegraph_callees` with `symbol: "run"` and `file: "a.py"`
- **THEN** the result lists `load` and does not list `save`

### Requirement: A line narrows the definitions that node shows (NODE-03)

`node` SHALL accept `--line <n>`, where `n` is a 1-based line number and `0` means no line. When the name has more than one definition, `node` SHALL keep the definitions whose lines contain `n`. When none contains `n`, it SHALL keep the one definition whose first line is nearest to `n`. The line SHALL never leave `node` with no definition. `callers`, `callees` and `impact` select by `--signature` and `--file` instead.

#### Scenario: A line inside one overload

- **WHEN** `Logger.java` declares `log(String msg)` on line 4 and `log(String msg, Throwable t)` on line 6, and a user runs `codegraph node log --line 6`
- **THEN** the output shows only `log` at `Logger.java:6`, with the signature `(String msg, Throwable t)`

#### Scenario: A line inside no definition

- **WHEN** a user runs `codegraph node log --line 7` on the same file
- **THEN** the output shows only `log` at `Logger.java:6`, the definition whose first line is nearest to line 7

#### Scenario: Line zero selects nothing

- **WHEN** a user runs `codegraph node log --line 0` on the same file
- **THEN** the output reports both definitions of `log`, as it does with no `--line`

### Requirement: Callers and impact follow only stored calls

`callers` SHALL list only symbols with a stored call of a definition that the query starts from, or of the overload set of that definition. `impact` SHALL follow only stored calls, at each step of its walk. Neither SHALL add the callers of a method of another type because the two types share an interface and the two methods share a name. This holds for each language.

#### Scenario: Two types that share an interface

- **GIVEN** a Go interface `Closer` declares `Close()`, and the types `File` in `file.go` and `Socket` in `socket.go` each declare the methods `Close()` and `Reset()`
- **AND** `closeFile` calls both methods of a `File`, and `closeSocket` calls both methods of a `Socket`
- **WHEN** a user runs `codegraph callers Reset`
- **THEN** the output has exactly two callers: `closeFile` with the definition in `file.go`, and `closeSocket` with the definition in `socket.go`

#### Scenario: A method that the interface declares

- **WHEN** a user runs `codegraph callers Close --file file.go` on the same module
- **THEN** `closeFile` is the only caller in the output
- **AND** `codegraph node Close --file file.go` names `closeFile` as the only caller

#### Scenario: Impact of a method

- **GIVEN** the same module, where `main` calls `closeFile` and `closeSocket`
- **WHEN** a user runs `codegraph impact Reset --file file.go --depth 2`
- **THEN** the affected symbols are exactly `Reset` of `File`, `closeFile` and `main`

#### Scenario: A later step of impact reaches a method

- **GIVEN** the same module, where `Close` of `File` calls the function `flush`
- **WHEN** a user runs `codegraph impact flush --depth 2`
- **THEN** the affected symbols are exactly `flush`, `Close` of `File` and `closeFile`

### Requirement: Affected follows only stored calls

`affected` SHALL list only tests that reach a symbol of a changed file, or the overload set of such a symbol, through a chain of stored calls. It SHALL NOT continue from a method to the callers of a method of another type because the two types share an interface and the two methods share a name.

#### Scenario: The tests of two types that share an interface

- **GIVEN** a Go interface `Closer` declares `Close()`, and the types `File` in `file.go` and `Socket` in `socket.go` each declare `Close()`
- **AND** `TestFile` calls `closeFile`, which closes a `File`, and `TestSocket` calls `closeSocket`, which closes a `Socket`
- **WHEN** a user runs `codegraph affected file.go`
- **THEN** `TestFile` is the only test in the output

#### Scenario: The other type changes

- **WHEN** a user runs `codegraph affected socket.go` on the same module
- **THEN** `TestSocket` is the only test in the output

### Requirement: A call through an interface value is no caller of an implementation

A call through a value of an interface type SHALL NOT be listed as a caller of a method that implements the interface. Where the index stores the call as a call of the method of the interface, the call SHALL be listed as a caller of that method.

#### Scenario: A Go call through an interface value

- **GIVEN** `closeAny(c Closer)` calls `c.Close()`, and `closeFile` calls `Close` of a `File`, which implements `Closer`
- **WHEN** a user runs `codegraph callers Close --file file.go`, where `file.go` declares `File`
- **THEN** `closeFile` is listed and `closeAny` is not

#### Scenario: A Java call through an interface value

- **GIVEN** four Java files of one package: `Runner.java` declares the interface `Runner` with the method `run()`, `A.java` and `B.java` declare the classes `A` and `B` that implement it, and `Use.java` holds the callers
- **AND** `useA(A a)` calls `a.run()`, and `useI(Runner r)` calls `r.run()`
- **WHEN** a user runs `codegraph callers run`
- **THEN** `useA` is listed only with the definition in `A.java`
- **AND** `useI` is listed only with the definition in `Runner.java`
- **AND** the output has no other caller

#### Scenario: A test that reaches a file only through an interface value

- **GIVEN** `TestFile` calls `closeFile`, which closes a `File`, and `TestAny` calls `closeAny(File{})`, and `closeAny` is not in `file.go`
- **WHEN** a user runs `codegraph affected file.go`, where `file.go` declares `File`
- **THEN** `TestFile` is listed and `TestAny` is not

### Requirement: Affected says when the index skipped test files

WHEN the index skipped a test file for its size, or its extraction failed, `affected` SHALL print one note with the number of such files and the command that lists them. A file is a test file by the naming convention of its language. A Go file that the go command ignores by its name does not count. The note SHALL also be in `notes` of the `--json` output. `--quiet` SHALL print no note.

#### Scenario: Skipped test files

- **WHEN** the index records 329 Go test files with the reason size limit, and a user runs `codegraph affected a.go`
- **THEN** the output has the line `note: the index skipped 329 test files, so a test can be missing; see codegraph status --skipped`

#### Scenario: One skipped test file of another language

- **WHEN** the index records `tests/test_big.py` with the reason size limit as its only skipped test file, and a user runs `codegraph affected a.go`
- **THEN** the output has the line `note: the index skipped 1 test file, so a test can be missing; see codegraph status --skipped`

#### Scenario: No affected test

- **WHEN** the index records skipped test files, no test in the index calls anything in `a.go`, and a user runs `codegraph affected a.go`
- **THEN** the first line of the output is `no test files found`, and the note follows

#### Scenario: A skipped file that is no test

- **WHEN** the index records `lib/tables.go` with the reason size limit as its only skipped source file, and a user runs `codegraph affected a.go`
- **THEN** the output is the output from before this requirement, byte for byte

#### Scenario: The note in JSON

- **WHEN** the index records 329 Go test files with the reason size limit, and a user runs `codegraph affected a.go --json`
- **THEN** `notes` holds the text of the note without `note: `

#### Scenario: Two notes

- **WHEN** the index records skipped test files, and the walk of `affected` also gives a note about the language of a file
- **THEN** the output has both notes, the note about the skipped files first

#### Scenario: Quiet

- **WHEN** the index records skipped test files, and a user runs `codegraph affected a.go --quiet`
- **THEN** the output holds only paths of test files

#### Scenario: A test file with an ignored name

- **WHEN** the index records `_old_test.go` with the reason ignored name as its only skipped source file, and a user runs `codegraph affected a.go`
- **THEN** the output has no note about skipped files

#### Scenario: A test file with a build constraint

- **WHEN** `a_test.go` has `//go:build integration`, the index skipped no file for its size, and a user runs `codegraph affected a.go`
- **THEN** the output has no note about skipped files

#### Scenario: A test file whose extraction failed

- **WHEN** the file record of `a_test.go` holds an extraction error, the index skipped no other file, and a user runs `codegraph affected a.go`
- **THEN** the output has the line `note: the index skipped 1 test file, so a test can be missing; see codegraph status --skipped`

### Requirement: A row names the module of its declaration

Where a declaration has a module, each text row that shows its kind in `search`, `callers`, `callees`, `impact` and `affected` SHALL show the kind, the word `in` and the module, as `(function in tests)`. The Kind cell of the tables of the MCP tools SHALL hold the same text. Each JSON entry SHALL carry the module in a field `module`, and its `kind` SHALL stay the kind alone. A row of a declaration with no module SHALL stay as it was, and its JSON entry SHALL have no such field.

#### Scenario: A caller in a module

- **WHEN** `src/lib.rs` holds `fn escape() {}` on line 1 and `mod tests { fn backslash() { super::escape(); } }` on line 2, and a user runs `codegraph callers escape`
- **THEN** the output holds the row `backslash (function in tests) src/lib.rs:2`

#### Scenario: Two functions with one name

- **WHEN** `src/lib.rs` holds `fn make() {}` on line 1 and `mod a { mod b { fn make() {} } }` on line 2, and a user runs `codegraph search make`
- **THEN** the output holds the rows `make (function) src/lib.rs:1` and `make (function in a::b) src/lib.rs:2`

#### Scenario: The JSON output

- **WHEN** the tree is as in the first scenario, and a user runs `codegraph callers escape --json`
- **THEN** the entry for `backslash` has the `kind` `function` and the `module` `tests`

#### Scenario: The full JSON output of search

- **WHEN** the tree is as in the first scenario, and a user runs `codegraph search backslash --full --json`
- **THEN** the node has the `qualifiedName` `backslash` and the `module` `tests`

#### Scenario: A table of an MCP tool

- **WHEN** the tree is as in the first scenario, and an agent calls `codegraph_callers` with `symbol: "escape"`
- **THEN** the table has the columns Name, Kind and Location, and the row of `backslash` holds `function in tests` under Kind

#### Scenario: A repository with no module

- **WHEN** a Go file declares `func Alpha() {}` and `func Beta() { Alpha() }`, and a user runs `codegraph callers Alpha`
- **THEN** the row of `Beta` holds `(function)`

### Requirement: Node names the module of a definition

Where a definition has a module, `codegraph node` and `codegraph_node` SHALL give a line `**Module:** <module>` directly after the location line of the definition. An entry in the list of the other definitions SHALL show its kind as a row does. A definition with no module SHALL get no such line.

#### Scenario: A definition in a module

- **WHEN** `src/lib.rs` holds `mod tests { fn backslash() {} }`, and a user runs `codegraph node backslash`
- **THEN** the line after `**Location:** src/lib.rs:1` is `**Module:** tests`

#### Scenario: Two definitions of one name

- **WHEN** `src/lib.rs` holds `fn make() {}` on line 1 and `mod a { fn make() {} }` on line 2, and a user runs `codegraph node make`
- **THEN** the section of line 2 has the line `**Module:** a`, and the section of line 1 has no module line

#### Scenario: One file with a name inside and outside a module

- **WHEN** `src/lib.rs` holds `mod a { fn make() {} }` on line 1 and `fn make() {}` on line 2, and a user runs `codegraph node make --file src/lib.rs`
- **THEN** the output is the definition of line 2

### Requirement: The list of definitions shows the build constraint of a file

WHERE the output of `callers`, `callees` or `impact` lists the definitions of a name, each definition in a file with a build constraint SHALL have the constraint in brackets after its name. In the `--json` output, its entry in `definitions` SHALL have the constraint in the field `build`. A definition in a file with no constraint SHALL have neither.

#### Scenario: Two copies

- **WHEN** `open_cgo.go:3` with the constraint `cgo` and `open_nocgo.go:3` with `!cgo` declare `func Open()`, and a user runs `codegraph callers Open`
- **THEN** the output has the line `2 definitions named "Open": open_cgo.go:3 [cgo], open_nocgo.go:3 [!cgo]`
- **AND** the MCP tool `codegraph_callers` prints the same list

#### Scenario: JSON

- **WHEN** a user runs `codegraph callers Open --json` on that module
- **THEN** the two entries of `definitions` have the `build` values `cgo` and `!cgo`, and no entry of `callers` has a field `build`

#### Scenario: Files with no constraint

- **WHEN** `a.go:3` and `lib/a.go:3` have no constraint and declare `func Open()`, and a user runs `codegraph callers Open --json`
- **THEN** no entry of `definitions` has a field `build`

### Requirement: Node shows the build constraint of a file

`node` SHALL print the build constraint of the file of a definition in a line `Build` below its location, and SHALL print no such line for a file with no constraint. An entry in the list of the other definitions SHALL have the constraint in brackets after its location instead. `codegraph_node` SHALL give the same.

#### Scenario: A definition in a tagged file

- **WHEN** `TestLogin` is in a file with the constraint `integration`, and a user runs `codegraph node TestLogin`
- **THEN** the output has the line ``**Build:** `integration` `` directly after the line `**Location:**`

#### Scenario: A definition in a file with no constraint

- **WHEN** `Login` is in a file with no constraint, and a user runs `codegraph node Login`
- **THEN** the output has no line `**Build:**`

#### Scenario: A definition in the list of the others

- **WHEN** `read_darwin.go` and `read_linux.go` each declare `Read`, the first one is so long that `node` prints only that one in full, and a user runs `codegraph node Read`
- **THEN** the entry under `**Other definitions**` ends with `read_linux.go:3 [linux]`

### Requirement: Affected shows the build constraint of a test

A row of `affected` for a test in a file with a build constraint SHALL end with the constraint in brackets, and its entry in the `--json` output SHALL have it in the field `build`. A row for a file with no constraint SHALL NOT change. `--quiet` SHALL print paths only.

#### Scenario: A test behind a tag

- **WHEN** `TestLogin` at `test/a_test.go:5` with the constraint `integration` calls `Login` in `login.go`, and a user runs `codegraph affected login.go`
- **THEN** the output has the row `TestLogin (function) test/a_test.go:5 [integration]`

#### Scenario: JSON and quiet

- **WHEN** a user runs the command with `--json`, and then with `--quiet`
- **THEN** the entry of `TestLogin` has the `build` value `integration`, and the second output holds the line `test/a_test.go`

#### Scenario: A test with no constraint

- **WHEN** `TestUnit` at `login_test.go:9` with no constraint calls `Login`, and a user runs `codegraph affected login.go --json`
- **THEN** its entry has exactly the keys `name`, `kind`, `filePath` and `startLine`

### Requirement: Affected says when the index skipped a given file

WHEN the index skipped a file that the user gave to `affected`, for its size or because its extraction failed, `affected` SHALL print one note with the number of such files and the command that lists them, before the note about skipped test files. The note SHALL also be in `notes` of the `--json` output. `--quiet` SHALL print no note.

#### Scenario: A given file whose extraction failed

- **WHEN** the file record of `big.go` holds an extraction error, the index skipped no test file, and a user runs `codegraph affected big.go`
- **THEN** the first line of the output is `no test files found`
- **AND** the output has the line `note: the index skipped 1 given file, so a test that reaches it can be missing; see codegraph status --skipped`

#### Scenario: Several given files that the index skipped

- **WHEN** the index records `big0.go`, `big1.go` and `big2.go` with the reason size limit, and a user runs `codegraph affected big0.go big1.go a.go`
- **THEN** the output has the affected tests of `a.go`, and the line `note: the index skipped 2 given files, so a test that reaches them can be missing; see codegraph status --skipped`

#### Scenario: A given test file that the index skipped

- **WHEN** the index records 329 Go test files with the reason size limit, and a user runs `codegraph affected` with one of them
- **THEN** the output has the note about the given file and then the note about the 329 test files

#### Scenario: A given file with an ignored name

- **WHEN** the index records `_old.go` with the reason ignored name as its only skipped source file, and a user runs `codegraph affected _old.go`
- **THEN** the output has no note about skipped files

### Requirement: Affected lists a test file whose calls no named function makes

WHEN a chain of stored calls from a symbol of a given file reaches the file node of a test file, `affected` SHALL list that file with the kind `file` and its path as its name. A file is a test file by the naming convention of its language, so `affected` SHALL list no file node of a file with another name.

#### Scenario: A test in a callback

- **WHEN** `a.ts` holds `export function run() {}`, `a.test.ts` holds `import { run } from "./a";` and `it("runs", () => { run(); });`, and a user runs `codegraph affected a.ts`
- **THEN** the output starts with `1 affected test(s):` and `  a.test.ts (file) a.test.ts:1`

#### Scenario: The JSON row of a test file

- **WHEN** the same files are indexed, and a user runs `codegraph affected a.ts --json`
- **THEN** `affectedTests` holds one row with `"name":"a.test.ts"`, `"kind":"file"`, `"filePath":"a.test.ts"` and `"startLine":1`

#### Scenario: A Ginkgo suite

- **WHEN** `g/g.go` declares `func Value(x int) int { return x }`, `g/g_test.go` holds `var _ = Describe("a", func() { It("x", func() { Value(3) }) })`, and a user runs `codegraph affected g/g.go`
- **THEN** the output lists `g/g_test.go (file) g/g_test.go:1`

#### Scenario: A callback in a product file is no test

- **WHEN** `a.ts` holds `export function boot() {}`, `plain.ts` imports `boot` and holds `setup(() => { boot(); });` at its top level, no other file calls `boot`, and a user runs `codegraph affected a.ts`
- **THEN** the first line of the output is `no test files found`

#### Scenario: A test file with a function and a callback

- **WHEN** `a.ts` holds `export function run() {}` and `export function inner() {}`, `a.test.ts` holds `it("runs", () => { run(); });` and `function helper() { inner(); }` with both names imported, and a user runs `codegraph affected a.ts`
- **THEN** the output lists `a.test.ts (file) a.test.ts:1` and `helper (function) a.test.ts:3`

#### Scenario: A variable of a test file

- **WHEN** `g/g.go` declares `func Other() {}`, `g/g_test.go` holds `var hooks = map[string]func(){"o": func() { Other() }}`, and a user runs `codegraph affected g/g.go`
- **THEN** the output lists `hooks (variable) g/g_test.go:3`

### Requirement: Explore names a test file whose calls no named function makes

WHEN the file node of a test file is a direct caller of a symbol, the blast radius of `explore` SHALL name that file by its path among the test files of the symbol. It SHALL name no file with another name there.

#### Scenario: A test in a callback

- **WHEN** `a.ts` holds `export function run() {}` and `export function go() { run(); }`, `a.test.ts` holds `import { run } from "./a";` and `it("runs", () => { run(); });`, and a user runs `codegraph explore run`
- **THEN** the blast radius has the line ``- `run` (a.ts:1) — 2 callers in `a.ts`; tests: `a.test.ts` ``

#### Scenario: A callback in a product file is no test

- **WHEN** `a.ts` holds `export function boot() {}`, `plain.ts` imports `boot` and holds `setup(() => { boot(); });` at its top level, no other file calls `boot`, and a user runs `codegraph explore boot`
- **THEN** the blast radius has the line ``- `boot` (a.ts:1) — 1 caller in `a.ts`; no test file among the callers``

### Requirement: The note of TypeScript and JavaScript names the limits that remain

WHEN `affected` or `explore` prints the note of the language for a TypeScript, TSX or JavaScript file, the text of the note SHALL be `codegraph follows calls only, and not each call through an import of a directory or of a package name, so it can miss a test`. For a Go file, they SHALL print no note of the language.

#### Scenario: The note of affected

- **WHEN** `a.ts` holds `export function run() {}`, `a.test.ts` holds `import { run } from "./a";` and `it("runs", () => { run(); });`, and a user runs `codegraph affected a.ts`
- **THEN** the last line of the output is `note: codegraph follows calls only, and not each call through an import of a directory or of a package name, so it can miss a test`

#### Scenario: The note in JSON

- **WHEN** the same files are indexed, and a user runs `codegraph affected a.ts --json`
- **THEN** `notes` holds `codegraph follows calls only, and not each call through an import of a directory or of a package name, so it can miss a test`

#### Scenario: A JavaScript file

- **WHEN** `a.js` holds `export function run() {}`, no file calls `run`, and a user runs `codegraph affected a.js`
- **THEN** the output is `no test files found` and then the same note

#### Scenario: The note of explore

- **WHEN** `a.ts` holds `export function run() {}` and `export function go() { run(); }`, and a user runs `codegraph explore run`
- **THEN** the blast radius has the line `- note: codegraph follows calls only, and not each call through an import of a directory or of a package name, so it can miss a test`

#### Scenario: A Go file gets no note

- **WHEN** `g/g.go` declares `func Value(x int) int { return x }`, `g/g_test.go` holds `var _ = Describe("a", func() { It("x", func() { Value(3) }) })`, and a user runs `codegraph affected g/g.go`
- **THEN** the output has no line that starts with `note:`
