# Spec Delta

## ADDED Requirements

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
