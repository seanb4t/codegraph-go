# Spec Delta

## MODIFIED Requirements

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
