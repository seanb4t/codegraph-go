# index-status Specification

## Purpose

Tells a person or an agent what the index holds and which source files it leaves out, so that a short answer of a query is not taken for a complete one.

## Requirements

### Requirement: Status counts the skipped source files

WHEN the index skipped at least one source file, `codegraph status` SHALL print one line with their number, the number for each reason, and the command that lists them. A skipped source file is a file with the extension of a supported language that the index left out for a reason other than an ignore rule, or a file whose extraction failed. The reason of the second kind is `extraction failed`. The reasons SHALL be in order of their number, the largest first, and then by name.

#### Scenario: Files with a build constraint and a large file

- **WHEN** the index records 343 files with the reason build tag and 1 source file with the reason size limit, and a user runs `codegraph status`
- **THEN** the output has the line `Skipped:   344 source files (build tag 343, size limit 1); list: codegraph status --skipped` directly after the line `Files:`

#### Scenario: The order of the reasons

- **WHEN** the index records 2 source files with the reason size limit and 1 with the reason build tag
- **THEN** the line has `(size limit 2, build tag 1)`

#### Scenario: Two reasons with one number

- **WHEN** the index records 1 source file with the reason size limit and 1 with the reason build tag
- **THEN** the line has `(build tag 1, size limit 1)`

#### Scenario: One skipped file

- **WHEN** the index records 1 file with the reason build tag, and a user runs `codegraph status`
- **THEN** the line starts with `Skipped:   1 source file (build tag 1)`

#### Scenario: Paths of no supported language

- **WHEN** the index records 1,359 files with an unsupported extension, 10 pruned directories and 2 ignored source files, and no other skipped path
- **THEN** the output of `codegraph status` has no line `Skipped:` and is the output from before this requirement, byte for byte

#### Scenario: A directory that the walk does not enter

- **WHEN** a module has `vendor/x/x.go` and no other skipped path, and a user runs `codegraph index` and then `codegraph status`
- **THEN** the output has no line `Skipped:`, because the index records only the directory

#### Scenario: The styled form

- **WHEN** a user runs `codegraph status` in a terminal with colors on the index of the first scenario
- **THEN** the output without its color codes is the plain output

#### Scenario: A file whose extraction failed

- **WHEN** the file record of `gen/deep.js` holds an extraction error, the index records 1 source file with the reason size limit, and a user runs `codegraph status`
- **THEN** the line has `2 source files (extraction failed 1, size limit 1)`

### Requirement: The status tool prints the skipped source files in one line

WHEN the index skipped at least one source file, `codegraph_status` SHALL print one line with the facts of the line of `codegraph status`. The tool SHALL accept no argument for a list.

#### Scenario: The tool on an index with skipped files

- **WHEN** the index records 343 files with the reason build tag, and a client calls `codegraph_status`
- **THEN** the result has the line `**Files skipped:** 343 source files (build tag 343); list: codegraph status --skipped` directly after the line `**Files indexed:**`
- **AND** the result names no skipped file

#### Scenario: The tool on an index with no skipped source file

- **WHEN** the index records only files with an unsupported extension, and a client calls `codegraph_status`
- **THEN** the result has no line `**Files skipped:**`

### Requirement: Status in JSON carries the counts of the skipped source files

`codegraph status --json` SHALL hold an object `skipped` with the number of skipped source files in `sourceFiles` and an object `byReason` from the name of a reason to its number. The other keys SHALL stay as they are. The name of a reason is in lower case with hyphens, such as `build-tag`, `size-limit` and `extraction-failed`.

#### Scenario: The counts

- **WHEN** the index records 343 files with the reason build tag and 1,359 files with an unsupported extension, and a user runs `codegraph status --json`
- **THEN** the value of `skipped` is `{"sourceFiles":343,"byReason":{"build-tag":343}}`

#### Scenario: Nothing skipped

- **WHEN** the index records no skipped source file, and a user runs `codegraph status --json`
- **THEN** the value of `skipped` is `{"sourceFiles":0,"byReason":{}}`

#### Scenario: A failed extraction in the counts

- **WHEN** the file record of one source file holds an extraction error, the index skipped no other source file, and a user runs `codegraph status --json`
- **THEN** the value of `skipped` is `{"sourceFiles":1,"byReason":{"extraction-failed":1}}`

### Requirement: Status lists the skipped source files on request

WHEN a user runs `codegraph status --skipped`, the output SHALL list each skipped source file with its reason after the output of `codegraph status`, in the order of the paths. It SHALL then give the number of the other skipped paths for each reason, in the order of the reasons in the line, and SHALL NOT list those paths. The list SHALL have no limit. The row of a file whose extraction failed SHALL give the text of the error, with no path outside the repository and at most 256 bytes long.

#### Scenario: The list

- **WHEN** the index of a darwin/arm64 machine records `test/a_test.go` with the reason build tag, `gen/big.go` with the reason size limit and 5,242,880 bytes, and 3 files with the extension `.md`, and a user runs `codegraph status --skipped`
- **THEN** the output has the row `gen/big.go  size limit, 5,242,880 bytes` and then the row `test/a_test.go  build tag, not in a darwin/arm64 build`
- **AND** the output has the row `unsupported extension: 3`, and names no `.md` file

#### Scenario: The list in JSON

- **WHEN** a user runs `codegraph status --skipped --json` on that index
- **THEN** `skipped.files` is a list of 2 objects, and the second is `{"path":"test/a_test.go","reason":"build-tag","detail":"darwin/arm64"}`
- **AND** `skipped.otherPaths` is `{"unsupported-extension":3}`

#### Scenario: The order of the list

- **WHEN** the index records `z.go` and `a/long_name.go` with the reason build tag, 2 files with an unsupported extension and 2 ignored files, and a user runs `codegraph status --skipped`
- **THEN** the row of `a/long_name.go` stands before the row of `z.go`
- **AND** the row `gitignored: 2` stands before the row `unsupported extension: 2`

#### Scenario: No skipped source file

- **WHEN** the index records no skipped source file, and a user runs `codegraph status --skipped`
- **THEN** the output has the line `The index skipped no source file.`
- **AND** with `--json`, `skipped.files` is `[]`

#### Scenario: A path with a control character

- **WHEN** the path of a skipped source file holds an escape character, and a user runs `codegraph status --skipped` in a terminal with colors
- **THEN** the output holds no escape character from the path

#### Scenario: A failed extraction in the list

- **WHEN** the file record of `gen/deep.js` holds the error `nested more than 10,000 levels deep`, and a user runs `codegraph status --skipped`
- **THEN** the output has the row `gen/deep.js  extraction failed, nested more than 10,000 levels deep`
- **AND** with `--json`, `skipped.files` holds `{"path":"gen/deep.js","reason":"extraction-failed","detail":"nested more than 10,000 levels deep"}`

### Requirement: Status claims nothing about an index with no record of skipped files

IF the index does not record the paths that it skipped, THEN `codegraph status` SHALL print no line `Skipped:`, its JSON form SHALL have no key `skipped`, and `--skipped` SHALL say that the index holds no such record.

#### Scenario: An index of an old version

- **WHEN** the index comes from a version that recorded no skipped path, and a user runs `codegraph status --skipped`
- **THEN** the output has the line `The index does not record skipped files; run codegraph index to record them.`, and it does not say that none was skipped
