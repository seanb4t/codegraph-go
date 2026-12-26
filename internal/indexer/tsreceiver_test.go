package indexer

import (
	"strings"
	"testing"
)

// tsDialect writes the declarations of one fixture in TypeScript or in
// JavaScript. TypeScript gives a type with an annotation. JavaScript has
// no annotation, so there a `new` initializer gives the type.
type tsDialect struct {
	ext string
}

// field declares a field of a class.
func (d tsDialect) field(name, typ string) string {
	if d.ext == "ts" {
		return name + ": " + typ
	}
	return name + " = new " + typ + "()"
}

// constant declares a constant of the module.
func (d tsDialect) constant(name, typ string) string {
	if d.ext == "ts" {
		return "const " + name + ": " + typ + " = make()\n"
	}
	return "const " + name + " = new " + typ + "()\n"
}

// method declares a method with one parameter.
func (d tsDialect) method(name string) string {
	if d.ext == "ts" {
		return name + "(n: number) {}"
	}
	return name + "(n) {}"
}

// fn declares the function name whose body reads the value val of the
// type typ. In TypeScript, val is a parameter. A JavaScript parameter has
// no type, so there val is a constant of the module.
func (d tsDialect) fn(name, val, typ, body string) string {
	if d.ext == "ts" {
		return "function " + name + "(" + val + ": " + typ + ") { " + body + " }\n"
	}
	return d.constant(val, typ) + "function " + name + "() { " + body + " }\n"
}

// TestTSReceiverThroughDeclarations checks the TypeScript and JavaScript
// calls whose receiver is a field or a variable that a declaration types:
// the calls that resolve through the recorded type, a field that a
// superclass declares, the calls that stay unresolved, and the names of
// a destructuring pattern, which hide a variable of the module.
func TestTSReceiverThroughDeclarations(t *testing.T) {
	for _, d := range []tsDialect{{ext: "ts"}, {ext: "js"}} {
		counters := "export class Counter { " + d.method("bump") + " }\n" +
			"export class Other { " + d.method("bump") + " }\n"
		hidden := "\n" + d.constant("typed", "Counter")
		cases := []struct {
			scenario string
			// decl holds the exported declarations, and names the ones
			// that the calling code imports in the layout of two files.
			decl, names string
			// vars holds declarations for a file of their own, which
			// imports Counter. The calling code then imports names from
			// that file.
			vars   string
			use    string
			caller string
			// want is the qualified name of the target among decl, or ""
			// for a call that stays unresolved.
			want     string
			two, one bool
		}{
			{scenario: "a field of a value",
				decl: counters + "export class Holder { " + d.field("counter", "Counter") + " }\n", names: "Holder",
				use:    d.fn("fieldCall", "h", "Holder", "h.counter.bump(1)"),
				caller: "fieldCall", want: "Counter.bump", two: true, one: true},
			{scenario: "a variable of the module",
				decl:   counters,
				use:    d.constant("typed", "Counter") + "function varCall() { typed.bump(1) }\n",
				caller: "varCall", want: "Counter.bump", one: true},
			{scenario: "a variable in parentheses",
				decl:   counters,
				use:    d.constant("typed", "Counter") + "function parCall() { (typed).bump(1) }\n",
				caller: "parCall", want: "Counter.bump", one: true},
			{scenario: "a variable that the file imports under another name",
				decl: counters, vars: "export " + d.constant("typed", "Counter"), names: "typed as renamed",
				use:    "function renamedCall() { renamed.bump(1) }\n",
				caller: "renamedCall", want: "Counter.bump", two: true},
			{scenario: "a variable that the file imports",
				decl: counters, vars: "export " + d.constant("typed", "Counter"), names: "typed",
				use:    "function importedCall() { typed.bump(1) }\n",
				caller: "importedCall", want: "Counter.bump", two: true},
			{scenario: "a variable that the file imports from a module with a method of the same name",
				decl: counters, names: "typed",
				vars:   "export " + d.constant("typed", "Counter") + "export class Decoy { " + d.method("bump") + " }\n",
				use:    "function importedCall() { typed.bump(1) }\n",
				caller: "importedCall", want: "Counter.bump", two: true},
			{scenario: "a static field through its class",
				decl: counters + "export class Holder { static " + d.field("typed", "Counter") + " }\n", names: "Holder",
				use:    "function staticCall() { Holder.typed.bump(1) }\n",
				caller: "staticCall", want: "Counter.bump", two: true, one: true},
			{scenario: "a field of a superclass through this",
				decl: counters + "export class Base { " + d.field("counter", "Other") + " }\n", names: "Base",
				use:    "class Holder extends Base { run() { this.counter.bump(1) } }\n",
				caller: "Holder.run", want: "Other.bump", two: true, one: true},
			{scenario: "a field of a superclass through a value",
				decl: counters + "export class Base { " + d.field("counter", "Counter") + " }\n" +
					"export class Holder extends Base {}\n", names: "Holder",
				use:    d.fn("viaValue", "h", "Holder", "h.counter.bump(1)"),
				caller: "viaValue", want: "Counter.bump", two: true, one: true},
			{scenario: "a method of the same name on a superclass of the caller",
				decl: counters + "export class Base { " + d.field("counter", "Other") + "; " + d.method("bump") + " }\n", names: "Base",
				use:    "class Sub extends Base { own() { this.counter.bump(1) } }\n",
				caller: "Sub.own", want: "Other.bump", two: true, one: true},
			{scenario: "a chain of two fields",
				decl: counters + "export class Inner { " + d.field("counter", "Other") + " }\n" +
					"export class Holder { " + d.field("inner", "Inner") + " }\n", names: "Holder",
				use:    d.fn("chain", "h", "Holder", "h.inner.counter.bump(1)"),
				caller: "chain", want: "Other.bump", two: true, one: true},
			{scenario: "a field whose type its file does not export",
				decl: "class Counter { " + d.method("bump") + " }\n" +
					"export class Holder { " + d.field("counter", "Counter") + " }\n", names: "Holder",
				use:    d.fn("privateType", "h", "Holder", "h.counter.bump(1)"),
				caller: "privateType", want: "Counter.bump", two: true},
			{scenario: "a value with no such field",
				decl: counters + "export class Holder { " + d.field("counter", "Counter") + " }\n", names: "Holder",
				use:    d.fn("noField", "h", "Holder", "h.missing.bump(1)"),
				caller: "noField", two: true, one: true},
			{scenario: "a parameter with no type",
				decl: counters + "export class Holder { " + d.field("counter", "Counter") + " }\n", names: "Holder",
				use:    "function loose(h) { h.counter.bump(1) }\n",
				caller: "loose", two: true, one: true},

			// Each name of a destructuring pattern hides a variable of the
			// module.
			{scenario: "a pattern in a declarator",
				decl:   counters,
				use:    hidden + "function local(o) { const { typed } = o; typed.bump(1) }\n",
				caller: "local", one: true},
			{scenario: "an array pattern in a declarator",
				decl:   counters,
				use:    hidden + "function local(o) { const [first, typed] = o; typed.bump(1) }\n",
				caller: "local", one: true},
			{scenario: "a pattern in a parameter",
				decl:   counters,
				use:    hidden + "function local({ typed }) { typed.bump(1) }\n",
				caller: "local", one: true},
			{scenario: "a pattern with a default in a parameter",
				decl:   counters,
				use:    hidden + "function local({ typed } = {}) { typed.bump(1) }\n",
				caller: "local", one: true},
			{scenario: "a pattern in a for loop",
				decl:   counters,
				use:    hidden + "function local(xs) { for (const { typed } of xs) { typed.bump(1) } }\n",
				caller: "local", one: true},
			{scenario: "a pattern in a catch clause",
				decl:   counters,
				use:    hidden + "function local() { try {} catch ({ typed }) { typed.bump(1) } }\n",
				caller: "local", one: true},
			{scenario: "the variable after the scope of a pattern",
				decl:   counters,
				use:    hidden + "function local(xs) { for (const { typed } of xs) {}\n typed.bump(1) }\n",
				caller: "local", want: "Counter.bump", one: true},
			{scenario: "a pattern in a parameter of an inner function",
				decl:   counters,
				use:    hidden + "function local(xs) { xs.forEach(({ typed }) => { typed.bump(1) }) }\n",
				caller: "local", one: true},

			// A local name of a scope around the call hides a variable of
			// the module, also where another function declares the name.
			{scenario: "a parameter of a generator function",
				decl:   counters,
				use:    hidden + "function* local(typed) { typed.bump(1) }\n",
				caller: "local", one: true},
			{scenario: "a parameter of a generator expression",
				decl:   counters,
				use:    hidden + "function local() { return function* (typed) { typed.bump(1) } }\n",
				caller: "local", one: true},
			{scenario: "a parameter of a function around a class",
				decl:   counters,
				use:    hidden + "function local(typed) { class In { run() { typed.bump(1) } }\n return In }\n",
				caller: "In.run", one: true},
			{scenario: "a constant that a later line of the block declares",
				decl:   counters,
				use:    hidden + "function local(o) { const run = () => { typed.bump(1) }\n const typed = o\n return run }\n",
				caller: "local", one: true},
			{scenario: "a local of a function around a function",
				decl:   counters,
				use:    hidden + "function outer(o) { const typed = o\n function inner() { typed.bump(1) }\n return inner }\n",
				caller: "inner", one: true},
			{scenario: "a function of the same name in a block",
				decl:   counters,
				use:    hidden + "function local() { function typed() {}\n typed.bump(1) }\n",
				caller: "local", one: true},
			{scenario: "a var that a nested block declares",
				decl:   counters,
				use:    hidden + "function local(o) { if (o) { var typed = o }\n typed.bump(1) }\n",
				caller: "local", one: true},
			{scenario: "a parameter that hides a variable that the file imports",
				decl: counters, vars: "export " + d.constant("typed", "Counter"), names: "typed",
				use:    "function local() { return function* (typed) { typed.bump(1) } }\n",
				caller: "local", two: true},
			{scenario: "a parameter after a function with a parameter of the same name",
				decl:   counters,
				use:    hidden + "function outer(typed) { function first(typed) {}\n function inner() { typed.bump(1) }\n return [first, inner] }\n",
				caller: "inner", one: true},
			{scenario: "the variable in a generator function",
				decl:   counters,
				use:    hidden + "function* local() { typed.bump(1) }\n",
				caller: "local", want: "Counter.bump", one: true},
			{scenario: "the variable in a function inside a function",
				decl:   counters,
				use:    hidden + "function outer(o) { function inner() { typed.bump(1) }\n return inner }\n",
				caller: "inner", want: "Counter.bump", one: true},
			{scenario: "the variable beside a block that declares the name",
				decl:   counters,
				use:    hidden + "function local(o) { { const typed = o }\n typed.bump(1) }\n",
				caller: "local", want: "Counter.bump", one: true},
		}
		for _, c := range cases {
			declFile, useFile := "src/decl."+d.ext, "src/use."+d.ext
			layouts := map[string]map[string]string{}
			if c.two {
				from := "./decl"
				files := map[string]string{declFile: c.decl}
				if c.vars != "" {
					from = "./vars"
					files["src/vars."+d.ext] = "import { Counter } from './decl'\n\n" + c.vars
				}
				files[useFile] = "import { " + c.names + " } from '" + from + "'\n\n" + c.use
				layouts["two files"] = files
			}
			if c.one {
				layouts["one file"] = map[string]string{useFile: strings.ReplaceAll(c.decl, "export ", "") + "\n" + c.use}
			}
			if len(layouts) == 0 {
				t.Fatalf("the case %q has no layout", c.scenario)
			}
			for layout, files := range layouts {
				t.Run(d.ext+"/"+c.scenario+"/"+layout, func(t *testing.T) {
					rc := receiverCase{scenario: c.scenario, files: files, caller: useFile + " " + c.caller}
					if c.want != "" {
						rc.want = declFile + " " + c.want
						if layout == "one file" {
							rc.want = useFile + " " + c.want
						}
					}
					requireReceiverCase(t, rc)
				})
			}
		}
	}
}

// TestTSReceiverOfWrittenForms checks the forms that only TypeScript
// writes, and a variable through a namespace import: a field with an
// array type names no owner, and a non-null assertion changes nothing.
func TestTSReceiverOfWrittenForms(t *testing.T) {
	const (
		counters = "export class Counter { bump(n: number) {} }\n"
		holder   = "export class Holder { counter: Counter = new Counter(); items: Counter[] = [] }\n"
		others   = "export class Other { bump(n: number) {} }\n"
	)
	cases := []receiverCase{
		{scenario: "a field with an array type",
			files:  map[string]string{"src/use.ts": counters + holder + "function arr(h: Holder) { h.items.bump(1) }\n"},
			caller: "src/use.ts arr"},
		{scenario: "a field of that class with one type",
			files:  map[string]string{"src/use.ts": counters + holder + "function one(h: Holder) { h.counter.bump(1) }\n"},
			caller: "src/use.ts one", want: "src/use.ts Counter.bump"},
		{scenario: "a field after a non-null assertion",
			files:  map[string]string{"src/use.ts": counters + holder + "function sure(h: Holder) { h.counter!.bump(1) }\n"},
			caller: "src/use.ts sure", want: "src/use.ts Counter.bump"},
		{scenario: "a variable of a non-null assertion",
			files:  map[string]string{"src/use.ts": counters + "const typed: Counter = new Counter()\nfunction sure() { typed!.bump(1) }\n"},
			caller: "src/use.ts sure", want: "src/use.ts Counter.bump"},
		{scenario: "a variable through a namespace import",
			files: map[string]string{
				"src/decl.ts": counters,
				"src/vars.ts": "import { Counter } from './decl'\n\nexport const typed: Counter = new Counter()\n",
				"src/use.ts":  "import * as vars from './vars'\n\nfunction ns() { vars.typed.bump(1) }\n",
			},
			caller: "src/use.ts ns", want: "src/decl.ts Counter.bump"},
		{scenario: "a field of a generic type with a union as its type argument",
			files: map[string]string{
				"src/box.ts":    "export class Box<T> { open(n: number) {} }\n",
				"src/holder.ts": "import { Box } from './box'\n\nexport class Holder { box: Box<string | null> = new Box() }\n",
				"src/use.ts":    "import { Holder } from './holder'\n\nfunction generic(h: Holder) { h.box.open(1) }\n",
			},
			caller: "src/use.ts generic", want: "src/box.ts Box.open"},
		{scenario: "a field of that file whose type a namespace import qualifies",
			files: map[string]string{
				"src/ns.ts":  counters,
				"src/use.ts": "import * as ns from './ns'\n\n" + counters + "export class Spaced {\n  spaced: ns.Counter = new ns.Counter()\n  run() { this.spaced.bump(1) }\n}\n",
			},
			caller: "src/use.ts Spaced.run", want: "src/ns.ts Counter.bump"},
		{scenario: "a qualified type that the module of its qualifier does not declare",
			files: map[string]string{
				"src/decl.ts":  counters,
				"src/index.ts": "export { Counter } from './decl'\n",
				"src/use.ts":   "import * as ns from './index'\n\n" + counters + "export class Spaced {\n  spaced: ns.Counter = new ns.Counter()\n  run() { this.spaced.bump(1) }\n}\n",
			},
			caller: "src/use.ts Spaced.run"},
		{scenario: "a qualified type of a package beside a type of that name in the file",
			files: map[string]string{
				"src/use.ts": "import * as http from 'http'\n\nexport class Server { listen(n: number) {} }\nexport class App {\n  srv: http.Server = http.createServer()\n  run() { this.srv.listen(1) }\n}\n",
			},
			caller: "src/use.ts App.run"},
		{scenario: "a field of this beside a parameter of the same name",
			files: map[string]string{
				"src/use.ts": counters + others + "export class Holder {\n  counter: Counter = new Counter()\n  run(counter: Other) { this.counter.bump(1) }\n}\n",
			},
			caller: "src/use.ts Holder.run", want: "src/use.ts Counter.bump"},
		{scenario: "an inherited field of this beside a parameter of the same name",
			files: map[string]string{
				"src/use.ts": counters + others + "export class Base { counter: Counter = new Counter() }\nexport class Holder extends Base {\n  run(counter: Other) { this.counter.bump(1) }\n}\n",
			},
			caller: "src/use.ts Holder.run", want: "src/use.ts Counter.bump"},
		{scenario: "a parameter of a function around the call with the name of an import",
			files: map[string]string{
				"src/vars.ts": "export class Decoy { bump(n: number) {} }\nexport const typed: Decoy = new Decoy()\n",
				"src/use.ts":  "import { typed } from './vars'\n\nfunction outer(typed: any) {\n  function inner() { typed.bump(1) }\n  inner()\n}\n",
			},
			caller: "src/use.ts inner"},
		{scenario: "a pattern under a rest parameter with the name of a variable of the module",
			files: map[string]string{
				"src/use.ts": "class Counter { bump(n: number) {} }\nfunction make(): any { return null }\nconst typed: Counter = make()\nfunction local(...[typed]: any[]) { typed.bump(1) }\n",
			},
			caller: "src/use.ts local"},
		{scenario: "a field with a new expression through a namespace import beside a class of that name",
			files: map[string]string{
				"src/ns.ts":  "export class Counter { bump(n: number) {} }\n",
				"src/use.ts": "import * as ns from './ns'\n\nclass Counter { bump(n: number) {} }\n\nclass Holder {\n  spaced = new ns.Counter()\n  run() { this.spaced.bump(1) }\n}\n",
			},
			caller: "src/use.ts Holder.run", want: "src/ns.ts Counter.bump"},
		{scenario: "a local with a new expression through a namespace import beside a class of that name",
			files: map[string]string{
				"src/ns.ts":  "export class Counter { bump(n: number) {} }\n",
				"src/use.ts": "import * as ns from './ns'\n\nclass Counter { bump(n: number) {} }\n\nclass Holder {\n  run() { const c = new ns.Counter(); c.bump(1) }\n}\n",
			},
			caller: "src/use.ts Holder.run", want: "src/ns.ts Counter.bump"},
		{scenario: "a bare name with the name of a field beside a parameter of the function around the class",
			files: map[string]string{
				"src/counter.ts": "export class Counter { bump(n: number) {} }\n",
				"src/use.ts":     "import { Counter } from './counter'\n\nexport function local(typed: any) {\n  class In {\n    typed: Counter = new Counter()\n    run() { typed.bump(1) }\n  }\n  return In\n}\n",
			},
			caller: "src/use.ts In.run"},
		{scenario: "a bare name with the name of a field beside a constant of the module",
			files: map[string]string{
				"src/counter.ts": "export class Counter { bump(n: number) {} }\n",
				"src/other.ts":   "export class Other { bump(n: number) {} }\n",
				"src/use.ts":     "import { Counter } from './counter'\nimport { Other } from './other'\n\nconst typed: Other = new Other()\n\nclass In {\n  typed: Counter = new Counter()\n  run() { typed.bump(1) }\n}\n",
			},
			caller: "src/use.ts In.run", want: "src/other.ts Other.bump"},
		{scenario: "a for loop that assigns to a variable of the module",
			files: map[string]string{
				"src/counter.ts": "export class Counter { bump(n: number) {} }\n",
				"src/use.ts":     "import { Counter } from './counter'\n\nlet current: Counter = new Counter()\n\nexport function run(xs: Counter[]) {\n  for (current of xs) { current.bump(1) }\n}\n",
			},
			caller: "src/use.ts run", want: "src/counter.ts Counter.bump"},
		{scenario: "a var of a for loop with the name of a variable of the module, after the loop",
			files: map[string]string{
				"src/counter.ts": "export class Counter { bump(n: number) {} }\n",
				"src/use.ts":     "import { Counter } from './counter'\n\nconst typed: Counter = new Counter()\n\nexport function local(xs: any[]) {\n  for (var typed of xs) {}\n  typed.bump(1)\n}\n",
			},
			caller: "src/use.ts local"},
		{scenario: "a field of that name through this in a method of an object",
			files: map[string]string{
				"src/use.ts": "class Counter { bump(n: number) {} }\nclass Base { counter: Counter = new Counter() }\nclass Sub extends Base {\n  run() {\n    return { counter: null as any, go() { this.counter.bump(1) } }\n  }\n}\n",
			},
			caller: "src/use.ts Sub.run"},
		{scenario: "a field through this in a method of an object in the initializer of a field",
			files: map[string]string{
				"src/use.ts": "class Counter { bump(n: number) {} }\nclass Base { counter: Counter = new Counter() }\nclass Sub extends Base {\n  handlers = { counter: null as any, go() { this.counter.bump(1) } }\n}\n",
			},
			caller: "src/use.ts Sub.handlers"},
		{scenario: "a field through this in a function expression",
			files: map[string]string{
				"src/use.ts": "class Counter { bump(n: number) {} }\nclass Base { counter: Counter = new Counter() }\nclass Sub extends Base {\n  run() {\n    return function (this: any) { this.counter.bump(1) }\n  }\n}\n",
			},
			caller: "src/use.ts Sub.run"},
		{scenario: "a field through this in an arrow function",
			files: map[string]string{
				"src/use.ts": "class Counter { bump(n: number) {} }\nclass Base { counter: Counter = new Counter() }\nclass Sub extends Base {\n  run() {\n    return () => { this.counter.bump(1) }\n  }\n}\n",
			},
			caller: "src/use.ts Sub.run", want: "src/use.ts Counter.bump"},
		{scenario: "an enum that a function declares with the name of a variable of the module",
			files: map[string]string{
				"src/use.ts": "class Counter { bump(n: number) {} }\nconst typed: Counter = new Counter()\nfunction local() {\n  enum typed { A }\n  typed.bump(1)\n}\n",
			},
			caller: "src/use.ts local"},
		{scenario: "a using declaration of a function around the call with the name of a variable of the module",
			files: map[string]string{
				"src/use.js": "class Counter { bump(n) {} }\nconst typed = new Counter()\nfunction outer(o) {\n  using typed = o\n  function inner() { typed.bump(1) }\n  inner()\n}\n",
			},
			caller: "src/use.js inner"},
		{scenario: "a static field of a class that the module declares with declare",
			files: map[string]string{
				"src/use.ts": "class Counter { bump(n: number) {} }\ndeclare class Holder { static typed: Counter }\nfunction viaStatic() { Holder.typed.bump(1) }\n",
			},
			caller: "src/use.ts viaStatic", want: "src/use.ts Counter.bump"},
		{scenario: "a class that a function around the call declares",
			files: map[string]string{
				"src/use.ts": "function outer() {\n  class Local { static bump(n: number) {} }\n  function inner() { Local.bump(1) }\n  inner()\n}\n",
			},
			caller: "src/use.ts inner", want: "src/use.ts Local.bump"},
	}
	for _, c := range cases {
		t.Run(c.scenario, func(t *testing.T) { requireReceiverCase(t, c) })
	}
}
