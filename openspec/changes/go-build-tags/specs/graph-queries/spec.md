# Spec Delta

## ADDED Requirements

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

## MODIFIED Requirements

### Requirement: Affected says when the index skipped test files

WHEN the index skipped a test file for its size, `affected` SHALL print one note with the number of such files and the command that lists them. A file is a test file by the naming convention of its language. A Go file that the go command ignores by its name does not count. The note SHALL also be in `notes` of the `--json` output. `--quiet` SHALL print no note.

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
