## ADDED Requirements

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

## MODIFIED Requirements

### Requirement: A name with one definition keeps its output

When a bare name has exactly one definition, `callers`, `callees` and `impact` SHALL give the output they gave before this requirement. This holds byte for byte, for the text output and for `--json`, with two exceptions: results that are equal in file, name and line follow the order requirement above, and `impact` follows only stored calls. The `--json` output SHALL NOT contain the `definitions` field or a `definition` field.

#### Scenario: One definition in JSON

- **WHEN** one function `Alpha` exists, `Beta` calls it, and a user runs `codegraph callers Alpha --json`
- **THEN** the JSON object has exactly the keys `symbol` and `callers`
- **AND** the entry for `Beta` has exactly the keys `name`, `kind`, `filePath` and `startLine`

#### Scenario: One definition in text

- **WHEN** one function `Alpha` exists, `Beta` calls it, and a user runs `codegraph callers Alpha`
- **THEN** the first line is `Alpha has 1 caller(s):`
- **AND** the output has no line that lists definitions
