## ADDED Requirements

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

## MODIFIED Requirements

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
