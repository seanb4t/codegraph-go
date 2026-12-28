# Spec Delta

## ADDED Requirements

### Requirement: A walk takes in each Go file whatever its build constraint

A walk SHALL take in each Go file that no other rule excludes, whatever its `//go:build` line, its `// +build` lines, its `import "C"` or the system in its name say. The files that a walk takes in SHALL be the same on each machine.

#### Scenario: A custom tag

- **WHEN** `login_test.go` starts with `//go:build integration`, and a user runs `codegraph index`
- **THEN** the index holds the declarations of `login_test.go`, and no record says that the file was excluded

#### Scenario: Another system

- **WHEN** a module has `open_linux.go`, `open_windows.go` and `open_darwin.go`, and a user indexes it on Linux and on macOS
- **THEN** each of the two indexes holds the declarations of all three files

#### Scenario: A tool file

- **WHEN** `gen.go` starts with `//go:build ignore` and declares `func main()`
- **THEN** the index holds `main` of `gen.go`

#### Scenario: The constraint changes after a sync

- **WHEN** a user adds `//go:build slow` to an indexed file after the last sync
- **THEN** `codegraph status` reports that a sync is recommended, and the sync keeps the file in the index

### Requirement: A malformed build constraint does not stop the index

IF a Go file has a `//go:build` line that is not valid, or two such lines, THEN the index SHALL take the file in as a file without such a line and without `// +build` lines, and SHALL index all other files.

#### Scenario: A constraint with a missing operand

- **WHEN** `b.go` starts with `//go:build linux &&`, `a.go` is a valid file, and a user runs `codegraph index`
- **THEN** the command succeeds, and the index holds the declarations of `a.go` and of `b.go`
- **AND** the record of `b.go` holds no build constraint

### Requirement: A Go file that the go command ignores by name stays out

A walk SHALL leave out a Go file whose name starts with `_` or `.`, and SHALL record it with the reason ignored name. `codegraph status` SHALL count such a file as a skipped source file. The note of `affected` about skipped test files SHALL NOT count it.

#### Scenario: A name with an underscore

- **WHEN** a module has `_draft.go` and `_draft_test.go`, and a user runs `codegraph index` and then `codegraph status`
- **THEN** the index holds no declaration of the two files, and the output has the line `Skipped:   2 source files (ignored name 2); list: codegraph status --skipped`
- **AND** `codegraph affected a.go` prints no note about skipped test files

#### Scenario: A name with a dot, and another language

- **WHEN** a module has `.gen.go` and `_draft.py`, and a user runs `codegraph index`
- **THEN** the index holds no declaration of `.gen.go`, and it holds those of `_draft.py`

#### Scenario: An edit of an ignored name

- **WHEN** a user edits `_draft.go` after a sync, and then runs `codegraph status`
- **THEN** the output recommends no sync
