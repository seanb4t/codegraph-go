# Spec Delta

## ADDED Requirements

### Requirement: A call at the top level of a TypeScript or JavaScript file has the file as its caller

WHEN a statement at the top level of a TypeScript, TSX or JavaScript file is no import and no declaration of a variable, a function, a class or a type, the indexer SHALL record each call in it with the file node as the caller. This holds for a call in a function value at each depth, and for the value of `export default`. A call in a function or a method with a node of its own SHALL keep that node as its caller. A call inside a class expression is no part of this requirement.

#### Scenario: A call in the callback of a test

- **WHEN** `a.ts` holds `export function run() {}` and `export function go() { run(); }`, and `a.test.ts` holds `import { run } from "./a";` and `it("runs", () => { run(); });`
- **THEN** `codegraph callers run` lists `go` and `a.test.ts`

#### Scenario: A call in a callback inside two callbacks

- **WHEN** `a.ts` holds `export function nested() {}`, and `a.test.ts` imports `nested` and holds `describe("a", () => { describe("b", () => { it("deep", async () => { nested(); }); }); });`
- **THEN** `codegraph callers nested` lists `a.test.ts`

#### Scenario: A plain call at the top level

- **WHEN** `a.ts` holds `export function boot() {}`, and `plain.ts` imports `boot` and holds `boot();` at its top level
- **THEN** `codegraph callers boot` lists `plain.ts`

#### Scenario: A call in a statement with a condition

- **WHEN** `a.ts` holds `export function viaIf() {}`, and `plain.ts` imports `viaIf` and holds `if (process.env.X) { viaIf(); }` at its top level
- **THEN** `codegraph callers viaIf` lists `plain.ts`

#### Scenario: A function that the file calls at once

- **WHEN** `a.ts` holds `export function viaIife() {}`, and `plain.ts` imports `viaIife` and holds `(() => { viaIife(); })();` at its top level
- **THEN** `codegraph callers viaIife` lists `plain.ts`

#### Scenario: The value of a default export

- **WHEN** `a.ts` holds `export function viaDefault() {}`, and `conf.ts` imports `viaDefault` and holds `export default defineConfig({ plugins: [viaDefault()] });`
- **THEN** `codegraph callers viaDefault` lists `conf.ts`

#### Scenario: A function expression as the callback

- **WHEN** `a.ts` holds `export function viaExpr() {}`, and `a.test.ts` imports `viaExpr` and holds `it("fn", function () { viaExpr(); });`
- **THEN** `codegraph callers viaExpr` lists `a.test.ts`

#### Scenario: A callback in a JSX attribute

- **WHEN** `a.ts` holds `export function jsx() {}`, and `b.test.tsx` imports `jsx` and holds `render(<App onClick={() => jsx()} />);` at its top level
- **THEN** `codegraph callers jsx` lists `b.test.tsx`

#### Scenario: A JavaScript file

- **WHEN** `a.js` holds `export function run() {}`, and `a.test.js` holds `import { run } from "./a.js";` and `test("runs", () => { run(); });`
- **THEN** `codegraph callers run` lists `a.test.js`

#### Scenario: A function declared in a callback keeps its calls

- **WHEN** `a.ts` holds `export function inner() {}`, and `a.test.ts` imports `inner` and holds `it("helper", () => { function helper() { inner(); } helper(); });`
- **THEN** `codegraph callers inner` lists `helper` and does not list `a.test.ts`, and `codegraph callers helper` lists `a.test.ts`

#### Scenario: A method of a class declared in a callback keeps its calls

- **WHEN** `a.ts` holds `export function klass() {}`, and `a.test.ts` imports `klass` and holds `it("class", () => { class K { m() { klass(); } } new K().m(); });`
- **THEN** `codegraph callers klass` lists the method `m` and does not list `a.test.ts`

#### Scenario: A named function at the top level keeps its calls

- **WHEN** `a.ts` holds `export function run() {}` and `export function go() { run(); }` and no other call of `run`
- **THEN** `codegraph callers run` lists `go` and does not list `a.ts`

### Requirement: A call in the value of a Go blank variable has the file as its caller

WHEN a Go variable declaration at the package level gives the blank name `_` a value, and the declaration has as many values as names, the indexer SHALL record each call in that value with the file node as the caller. This holds for a call in a function literal in the value, at each depth.

#### Scenario: A Ginkgo suite

- **WHEN** `g/g.go` declares `func Value(x int) int { return x }`, and `g/g_test.go` of the same package holds `var _ = Describe("a", func() { It("x", func() { Value(3) }) })` and declares `Describe` and `It`
- **THEN** `codegraph callers Value` lists `g/g_test.go`, and so do `codegraph callers Describe` and `codegraph callers It`

#### Scenario: A literal inside a second container

- **WHEN** `g/g.go` declares `func Nested() {}`, and `g/g_test.go` holds `var _ = Describe("a", func() { Context("deep", func() { It("y", func() { Nested() }) }) })`
- **THEN** `codegraph callers Nested` lists `g/g_test.go`

#### Scenario: A plain call as the value

- **WHEN** `g/g.go` declares `func Register() int { return 1 }` and holds `var _ = Register()`
- **THEN** `codegraph callers Register` lists `g/g.go`

#### Scenario: An interface check gives no call

- **WHEN** `g/g.go` declares `type T struct{}`, `type I interface{ M() }` and `func (T) M() {}`, and holds `var _ I = (*T)(nil)`
- **THEN** `codegraph callers M` lists no caller

#### Scenario: A blank name beside a named variable

- **WHEN** `g/g.go` declares `func Register() int { return 1 }` and `func Second() int { return 2 }`, and holds `var _, second = Register(), Second()`
- **THEN** `codegraph callers Register` lists `g/g.go`, and `codegraph callers Second` lists the variable `second` and does not list `g/g.go`

#### Scenario: A function of the package keeps its calls

- **WHEN** `g/g.go` declares `func InInit() int { return 1 }` and `func init() { InInit() }`
- **THEN** `codegraph callers InInit` lists `init` and does not list `g/g.go`

### Requirement: A call in a function that a variable holds has the variable as its caller

WHEN the initializer of a variable holds a function value at any depth, the indexer SHALL record each call in that function with the variable as the caller. This holds in TypeScript, TSX and JavaScript for a module variable with one name, and in Go for a named package variable whose declaration has as many values as names. A call in a function or a method with its own node SHALL keep only that caller. A class field SHALL get no such edge for a function value other than a method.

#### Scenario: A function in an object of a TypeScript constant

- **WHEN** `a.ts` holds `export function extra() {}`, and `vars.ts` imports `extra` and holds `export const table = { x: () => extra() };`
- **THEN** `codegraph callers extra` lists `table` with the kind `constant` and does not list `vars.ts`

#### Scenario: A function in the argument of a call

- **WHEN** `a.ts` holds `export function viaWrap() {}`, and `vars.ts` imports `viaWrap` and holds `export let handler = wrap(() => viaWrap());`
- **THEN** `codegraph callers viaWrap` lists `handler` with the kind `variable`

#### Scenario: A function in a map of a Go variable

- **WHEN** `g/g.go` declares `func Other() {}` and holds `var hooks = map[string]func(){"o": func() { Other() }}`
- **THEN** `codegraph callers Other` lists `hooks` with the kind `variable` and does not list `g/g.go`

#### Scenario: A function in a field of a Go struct value

- **WHEN** `g/g.go` declares `func Run() error { return nil }` and `type Command struct { RunE func() error }`, and holds `var cmd = &Command{RunE: func() error { return Run() }}`
- **THEN** `codegraph callers Run` lists `cmd` with the kind `variable`

#### Scenario: A Go variable whose value is a function literal

- **WHEN** `g/g.go` declares `func Direct() {}` and holds `var fn = func() { Direct() }`
- **THEN** `codegraph callers Direct` lists `fn` with the kind `variable`

#### Scenario: A TypeScript constant that is a function keeps its node

- **WHEN** `a.ts` holds `export function topArrow() {}`, and `misc.ts` imports `topArrow` and holds `const helper = () => { topArrow(); };`
- **THEN** `codegraph callers topArrow` lists `helper` with the kind `function`, and lists no other caller

#### Scenario: A method of an object literal

- **WHEN** `a.ts` holds `export function viaMethod() {}`, and `vars.ts` imports `viaMethod` and holds `export const o = { m() { viaMethod(); } };`
- **THEN** `codegraph callers viaMethod` lists `o` with the kind `constant`

#### Scenario: A function declared in a function of a constant keeps its calls

- **WHEN** `a.ts` holds `export function deep() {}`, and `vars.ts` imports `deep` and holds `export const t = { x: () => { function h() { deep(); } h(); } };`
- **THEN** `codegraph callers deep` lists `h` and does not list `t`, and `codegraph callers h` lists `t`

#### Scenario: A function declared in a method of an object literal keeps its calls

- **WHEN** `a.ts` holds `export function deeper() {}`, and `vars.ts` imports `deeper` and holds `export const q = { m() { function h() { deeper(); } h(); } };`
- **THEN** `codegraph callers deeper` lists `h` and does not list `q`

#### Scenario: A method of a class declared in a function of a constant keeps its calls

- **WHEN** `a.ts` holds `export function inClass() {}`, and `vars.ts` imports `inClass` and holds `export const u = wrap(() => { class K { k() { inClass(); } } return K; });`
- **THEN** `codegraph callers inClass` lists the method `k` and does not list `u`

#### Scenario: A Go declaration with more names than values

- **WHEN** `g/g.go` declares `func Twice() {}` and `func Pair(f func()) (int, int) { return 1, 2 }`, and holds `var a, b = Pair(func() { Twice() })`
- **THEN** `codegraph callers Twice` lists no caller

#### Scenario: Callees of the variable

- **WHEN** the file `vars.ts` of the first scenario is indexed, and a user runs `codegraph callees table`
- **THEN** the output lists `extra`

#### Scenario: A function in the value of a class field

- **WHEN** `a.ts` holds `export function viaField() {}`, and `vars.ts` imports `viaField` and holds `export class Service { f = () => viaField(); }`
- **THEN** `codegraph callers viaField` lists no caller

### Requirement: A name that a callback declares hides a function of the module

WHEN a call that gets the file or a variable as its caller names a parameter of a function value around it, or a variable that a function value, a block or a loop around it declares in a statement before the call, the indexer SHALL read the name as that local. Such a call SHALL get no edge to a function of the module or of the package with the same name. A name that a function declaration gives, and a variable that a later statement declares, are no part of this requirement.

#### Scenario: A constant of the callback

- **WHEN** `a.ts` holds `export function hidden() {}`, and `a.test.ts` imports `hidden` and holds `it("hidden", () => { const hidden = () => {}; hidden(); });` and no other use of the name
- **THEN** `codegraph callers hidden` lists no caller

#### Scenario: A parameter of the callback

- **WHEN** `a.ts` holds `export function param() {}`, and `a.test.ts` imports `param` and holds `it("param", (param) => { param(); });` and no other use of the name
- **THEN** `codegraph callers param` lists no caller

#### Scenario: A constant of the callback around it

- **WHEN** `a.ts` holds `export function outerHidden() {}`, and `a.test.ts` imports `outerHidden` and holds `describe("outer", () => { const outerHidden = () => {}; it("x", () => { outerHidden(); }); });`
- **THEN** `codegraph callers outerHidden` lists no caller

#### Scenario: The same name in a second callback is not hidden

- **WHEN** `a.ts` holds `export function hidden() {}`, and `a.test.ts` imports `hidden` and holds `it("one", () => { const hidden = () => {}; hidden(); });` and `it("two", () => { hidden(); });`
- **THEN** `codegraph callers hidden` lists `a.test.ts`

#### Scenario: A variable of a loop at the top level

- **WHEN** `a.ts` holds `export function impl() {}` and `export function shown() {}`, and `a.test.ts` imports both and holds `for (const impl of impls) { it("x", () => { impl(); shown(); }); }`
- **THEN** `codegraph callers impl` lists no caller, and `codegraph callers shown` lists `a.test.ts`

#### Scenario: A constant of a block at the top level

- **WHEN** `a.ts` holds `export function blockHidden() {}` and `export function shown() {}`, and `plain.ts` imports both and holds `if (process.env.X) { const blockHidden = () => {}; blockHidden(); shown(); }`
- **THEN** `codegraph callers blockHidden` lists no caller, and `codegraph callers shown` lists `plain.ts`

#### Scenario: A parameter of a method of an object literal

- **WHEN** `a.ts` holds `export function viaParam() {}` and `export function shown() {}`, and `vars.ts` imports both and holds `export const o = { m(viaParam) { viaParam(); shown(); } };`
- **THEN** `codegraph callers viaParam` lists no caller, and `codegraph callers shown` lists `o`

#### Scenario: A constant of a method of an object literal

- **WHEN** `a.ts` holds `export function viaLocal() {}`, and `vars.ts` imports `viaLocal` and holds `export const o = { m() { const viaLocal = () => {}; viaLocal(); } };`
- **THEN** `codegraph callers viaLocal` lists no caller

#### Scenario: A Go local of the function literal around it

- **WHEN** `g/g.go` declares `func Hidden(x int) int { return x }`, and `g/g_test.go` holds `var _ = Describe("hidden", func() { Hidden := func(x int) int { return x }; It("h", func() { Hidden(1) }) })`
- **THEN** `codegraph callers Hidden` lists no caller

#### Scenario: A Go parameter of the function literal

- **WHEN** `g/g.go` declares `func Param(x int) int { return x }`, and `g/g_test.go` holds `var _ = Describe("param", func() { It("p", func(Param func(int) int) { Param(2) }) })`
- **THEN** `codegraph callers Param` lists no caller

#### Scenario: A local of the function that a variable holds

- **WHEN** `g/g.go` declares `func Other() {}` and holds `var hooks = map[string]func(){"o": func() { Other := func() {}; Other() }}`
- **THEN** `codegraph callers Other` lists no caller

### Requirement: An assignment in a callback counts for a call through its variable

WHEN a function value whose calls get the file or a variable as their caller assigns a value to a variable of the module or of the package, the indexer SHALL record that assignment with the same node as its source. A call through a variable that has more than one assigned function SHALL get no `calls` edge to one of them, as in the body of a named function.

#### Scenario: A callback sets the variable

- **WHEN** `a.ts` holds `export function real() {}` and `export function stub() {}`, and `a.test.ts` imports both and holds `let run = real;`, `beforeEach(() => { run = stub; });` and `it("x", () => { run(); });`
- **THEN** `codegraph callers real` lists no caller, and `codegraph callers stub` lists no caller

#### Scenario: No callback sets the variable

- **WHEN** `a.ts` holds `export function real() {}`, and `a.test.ts` imports `real` and holds `let run = real;` and `it("x", () => { run(); });`
- **THEN** `codegraph callers real` lists `a.test.ts`

#### Scenario: A Ginkgo container sets the variable

- **WHEN** `g/g.go` declares `func Real() {}`, `func Stub() {}` and `var run = Real`, and `g/g_test.go` holds `var _ = Describe("a", func() { BeforeEach(func() { run = Stub }); It("x", func() { run() }) })`
- **THEN** `codegraph callers Real` lists no caller

#### Scenario: No Ginkgo container sets the variable

- **WHEN** `g/g.go` declares `func Real() {}` and `var run = Real`, and `g/g_test.go` holds `var _ = Describe("a", func() { It("x", func() { run() }) })`
- **THEN** `codegraph callers Real` lists `g/g_test.go`

#### Scenario: A function of a variable sets a second variable

- **WHEN** `g/g.go` declares `func Real() {}`, `func Stub() {}`, `var run = Real` and `func Use() { run() }`, and holds `var hooks = map[string]func(){"swap": func() { run = Stub }}`
- **THEN** `codegraph callers Real` lists no caller

### Requirement: A TypeScript, JavaScript or Go file that is a caller has the row of a file

WHEN the file node is the caller of a call in a TypeScript, TSX, JavaScript or Go file, `callers`, `callees` and `impact` SHALL report that file as they report each other caller, with the kind `file` and the path of the file as its name.

#### Scenario: Callers lists the file

- **WHEN** `a.ts` holds `export function run() {}` and `export function go() { run(); }`, `a.test.ts` holds `import { run } from "./a";` and `it("runs", () => { run(); });`, and a user runs `codegraph callers run`
- **THEN** the output is `run has 2 caller(s):`, then `  a.test.ts (file) a.test.ts:1`, then `  go (function) a.ts:2`

#### Scenario: The JSON row of the file

- **WHEN** the same files are indexed, and a user runs `codegraph callers run --json`
- **THEN** one caller has `"name":"a.test.ts"`, `"kind":"file"`, `"filePath":"a.test.ts"` and `"startLine":1`

#### Scenario: Callees of the file

- **WHEN** the same files are indexed, and a user runs `codegraph callees a.test.ts`
- **THEN** the output lists `run`

#### Scenario: Impact reaches the file

- **WHEN** the same files are indexed, and a user runs `codegraph impact run`
- **THEN** the output lists `a.test.ts` with the kind `file`

#### Scenario: A Go file

- **WHEN** `g/g.go` declares `func Value(x int) int { return x }`, `g/g_test.go` holds `var _ = Describe("a", func() { It("x", func() { Value(3) }) })`, and a user runs `codegraph callers Value`
- **THEN** the output lists `g/g_test.go (file) g/g_test.go:1`

### Requirement: A sync keeps the calls of a file and of a variable equal to a fresh index

A sync SHALL give the same graph as a fresh index of the same tree for each call that has a file or a variable as its caller in TypeScript, TSX, JavaScript and Go. This holds when the file of the caller did not change and the declaration that its call names did.

#### Scenario: The callee gets a new name

- **WHEN** `a.ts` holds `export function run() {}`, `a.test.ts` holds `import { run } from "./a";` and `it("runs", () => { run(); });`, both are indexed, and an edit of `a.ts` gives the function the name `run2` before a sync
- **THEN** `a.test.ts` has no call edge, as in a fresh index

#### Scenario: The callee gets its name back

- **WHEN** the tree of the scenario before is synced, and an edit of `a.ts` gives the function the name `run` again before a second sync
- **THEN** `codegraph callers run` lists `a.test.ts`, as in a fresh index

#### Scenario: The file of the callee appears

- **WHEN** `a.test.ts` holds `import { later } from "./late";` and `later();`, it is indexed while `late.ts` does not exist, and a sync runs after `late.ts` is added with `export function later() {}`
- **THEN** `codegraph callers later` lists `a.test.ts`

#### Scenario: A callback calls another function

- **WHEN** `a.test.ts` is indexed with `it("runs", () => { run(); });`, and an edit changes that line to `it("goes", () => { go(); });` before a sync
- **THEN** `codegraph callers go` lists `a.test.ts`, and `codegraph callers run` does not

#### Scenario: The test file moves

- **WHEN** `a.test.ts` is indexed with a call of `run` in a callback, and the file moves to `sub/a.test.ts` with its import changed to `"../a"` before a sync
- **THEN** `codegraph callers run` lists `sub/a.test.ts` and does not list `a.test.ts`

#### Scenario: A file with a plain call is deleted

- **WHEN** `plain.ts` is indexed with `run();` at its top level, and the file is deleted before a sync
- **THEN** `codegraph callers run` does not list `plain.ts`

#### Scenario: A Go callee gets a new name

- **WHEN** `g/g.go` and `g/g_test.go` of the scenario "A Ginkgo suite" are indexed, and an edit of `g/g.go` gives `Value` the name `Value2` before a sync
- **THEN** the file `g/g_test.go` has no call edge to `Value2`, and its other call edges are those of a fresh index

#### Scenario: A Go variable with a function goes away

- **WHEN** `g/g_test.go` is indexed with `var hooks = map[string]func(){"o": func() { Other() }}`, and an edit removes that line before a sync
- **THEN** `codegraph callers Other` lists no caller
