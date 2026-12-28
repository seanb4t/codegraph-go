# Spec Delta

## ADDED Requirements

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

## MODIFIED Requirements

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
