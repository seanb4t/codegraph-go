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

`node` SHALL print the build constraint of the file of a definition in a line `Build` below its location, and SHALL print no such line for a file with no constraint. `codegraph_node` SHALL give the same.

#### Scenario: A definition in a tagged file

- **WHEN** `TestLogin` is in a file with the constraint `integration`, and a user runs `codegraph node TestLogin`
- **THEN** the output has the line ``**Build:** `integration` `` directly after the line `**Location:**`

#### Scenario: A definition in a file with no constraint

- **WHEN** `Login` is in a file with no constraint, and a user runs `codegraph node Login`
- **THEN** the output has no line `**Build:**`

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
