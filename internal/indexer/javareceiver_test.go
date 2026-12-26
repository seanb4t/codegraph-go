package indexer

import (
	"maps"
	"testing"
)

// TestJavaReceiverThroughDeclarations checks the Java calls whose
// receiver is a field that a declaration types: the calls that resolve
// through the recorded type, a field that a superclass declares, the
// calls that stay unresolved, and the pattern variables, which hide a
// field.
func TestJavaReceiverThroughDeclarations(t *testing.T) {
	const counters = "class Counter { void bump(int n) {} }\n\nclass Other { void bump(int n) {} }\n"
	const base = "\nclass Base { protected Counter c; }\n"
	cases := []struct {
		scenario string
		// decl holds the declarations, and use the classes with the
		// calling code.
		decl, use string
		caller    string
		// want is the qualified name of the target among decl, or "" for
		// a call that stays unresolved.
		want string
	}{
		{"a field of a parameter", counters + "\nclass Holder { Counter counter; }\n",
			"class Use { void fieldCall(Holder h) { h.counter.bump(1); } }\n", "Use.fieldCall", "Counter.bump"},
		{"a static field through its class", counters + "\nclass Holder { static Other typed; }\n",
			"class Use { void staticCall() { Holder.typed.bump(1); } }\n", "Use.staticCall", "Other.bump"},
		{"a constant of an interface", counters + "\ninterface Consts { Other SHARED = new Other(); }\n",
			"class Use { void constCall() { Consts.SHARED.bump(1); } }\n", "Use.constCall", "Other.bump"},
		{"a field of a superclass through this", counters + "\nclass Base { protected Other counter; }\n",
			"class Sub extends Base { void viaThis() { this.counter.bump(1); } }\n", "Sub.viaThis", "Other.bump"},
		{"a field of a superclass through a bare name", counters + "\nclass Base { protected Counter counter; }\n",
			"class Sub extends Base { void bare() { counter.bump(1); } }\n", "Sub.bare", "Counter.bump"},
		{"a field of a superclass through a parameter", counters + "\nclass Base { protected Counter counter; }\n\nclass Holder extends Base {}\n",
			"class Use { void viaParam(Holder h) { h.counter.bump(1); } }\n", "Use.viaParam", "Counter.bump"},
		{"a private field of a superclass through a parameter", counters + "\nclass Base { private Counter counter; }\n\nclass Holder extends Base {}\n",
			"class Use { void priv(Holder h) { h.counter.bump(1); } }\n", "Use.priv", ""},
		{"a private field of a superclass through a bare name", counters + "\nclass Base { private Counter counter; }\n",
			"class Sub extends Base { void priv() { counter.bump(1); } }\n", "Sub.priv", ""},
		{"a chain of two fields", counters + "\nclass Inner { Other counter; }\n\nclass Holder { Inner inner; }\n",
			"class Use { void chain(Holder h) { h.inner.counter.bump(1); } }\n", "Use.chain", "Other.bump"},
		{"a chain through a field of the class", counters + "\nclass Holder { Other counter; }\n",
			"class Use {\n  Holder holder;\n  void own() { holder.counter.bump(1); }\n}\n", "Use.own", "Other.bump"},
		{"a method of the same name on a superclass of the caller", counters + "\nclass Base {\n  protected Other counter;\n  void bump(int n) {}\n}\n",
			"class Sub extends Base { void own(int n) { counter.bump(n); } }\n", "Sub.own", "Other.bump"},
		{"a field with an array type", counters + "\nclass Holder { Counter[] many; }\n",
			"class Use { void arr(Holder h) { h.many.bump(1); } }\n", "Use.arr", ""},
		{"a value with no such field", counters + "\nclass Holder { Counter counter; }\n",
			"class Use { void noField(Holder h) { h.missing.bump(1); } }\n", "Use.noField", ""},

		// A pattern variable hides a field.
		{"a pattern variable of instanceof", counters + base,
			"class Sub extends Base { void pattern(Object o) { if (o instanceof Other c) { c.bump(1); } } }\n", "Sub.pattern", ""},
		{"a pattern variable in the condition that declares it", counters + base,
			"class Sub extends Base { void pattern(Object o) { if (o instanceof Other c && c.bump(1)) {} } }\n", "Sub.pattern", ""},
		{"a pattern variable of a switch rule", counters + base,
			"class Sub extends Base { void pattern(Object o) { switch (o) { case Other c -> c.bump(1); default -> {} } } }\n", "Sub.pattern", ""},
		{"a pattern variable of a switch group", counters + base,
			"class Sub extends Base { void pattern(Object o) { switch (o) { case Other c: c.bump(1); break; default: } } }\n", "Sub.pattern", ""},
		{"a pattern variable in the initializer of a field", counters + base,
			"class Sub extends Base {\n  Object o;\n  boolean n = o instanceof Other c && c.bump(1);\n  void none() {}\n}\n", "Sub.n", ""},
		{"a pattern variable under a negation in the condition of a for statement", counters + base,
			"class Sub extends Base { void pattern(Object o) { for (; !(o instanceof Other c); o = null) {}\n c.bump(1); } }\n", "Sub.pattern", ""},
		{"the field after a for statement with a break and a pattern under a negation", counters + base,
			"class Sub extends Base { void pattern(Object o) { for (; !(o instanceof Other c); o = null) { break; }\n c.bump(1); } }\n", "Sub.pattern", "Counter.bump"},
		{"the field after a lambda with a parameter of its name", counters + base,
			"class Sub extends Base { void each(java.util.List<Other> xs) { xs.forEach(c -> {});\n c.bump(1); } }\n", "Sub.each", "Counter.bump"},
		{"a field of that name through this in an anonymous class", counters + base,
			"class Sub extends Base { Object anon() { return new Object() { Other c; void run() { this.c.bump(1); } }; } }\n", "Sub.anon", ""},
		{"the field after a declaration with a pattern variable", counters + base,
			"class Sub extends Base { void pattern(Object o) { boolean b = o instanceof Other c;\n c.bump(1); } }\n", "Sub.pattern", "Counter.bump"},
		{"the field after an if statement with a pattern under a negation whose body completes", counters + base,
			"class Sub extends Base { void pattern(Object o) { if (!(o instanceof Other c)) { o = null; }\n c.bump(1); } }\n", "Sub.pattern", "Counter.bump"},
		{"the field in the body of an if statement with a pattern under a negation", counters + base,
			"class Sub extends Base { void pattern(Object o) { if (!(o instanceof Other c)) { c.bump(1); return; } } }\n", "Sub.pattern", "Counter.bump"},
		{"the field in the else branch of an if statement with a pattern", counters + base,
			"class Sub extends Base { void pattern(Object o) { if (o instanceof Other c) {} else { c.bump(1); } } }\n", "Sub.pattern", "Counter.bump"},
		{"a pattern variable in the else branch of an if statement under a negation", counters + base,
			"class Sub extends Base { void pattern(Object o) { if (!(o instanceof Other c)) {} else { c.bump(1); } } }\n", "Sub.pattern", ""},
		{"the field in the body of a loop with a pattern under a negation", counters + base,
			"class Sub extends Base { void pattern(Object o) { while (!(o instanceof Other c)) { c.bump(1); } } }\n", "Sub.pattern", "Counter.bump"},
		{"a variable from a field through this after an anonymous class with a parameter of its name", counters + base,
			"class Sub extends Base { Counter own; void local() { Object o = new Object() { void accept(Other own) {} };\n var x = this.own;\n x.bump(1); } }\n", "Sub.local", "Counter.bump"},
		{"an inherited field through this in one of two member classes of one name", counters + base + "\nclass Wide { protected Other c; }\n",
			"class A { static class Node extends Wide {} }\nclass B { static class Node extends Base { void run() { this.c.bump(1); } } }\n", "Node.run", "Counter.bump"},
		{"a constant of an enum inside a method", counters + base,
			"class Sub extends Base { void local() { enum In { c; void bump(int n) {} void go() { c.bump(1); } } } }\n", "Sub.local", ""},
		{"a variable of a record pattern", counters + base + "\nrecord Pair(int x, Other y) {}\n",
			"class Sub extends Base { void pattern(Object o) { if (o instanceof Pair(int x, Other c)) { c.bump(1); } } }\n", "Sub.pattern", ""},
		{"the field after the scope of a pattern variable", counters + base,
			"class Sub extends Base { void pattern(Object o) { if (o instanceof Other c) {}\n c.bump(1); } }\n", "Sub.pattern", "Counter.bump"},
		{"the field after the switch rule of a pattern variable", counters + base,
			"class Sub extends Base { void pattern(Object o) { switch (o) { case Other c -> {} default -> c.bump(1); } } }\n", "Sub.pattern", "Counter.bump"},
		{"a variable of a nested record pattern", counters + base + "\nrecord Pair(Object x, Other y) {}\n",
			"class Sub extends Base { void pattern(Object o) { if (o instanceof Pair(Pair(Object a, Other c), Other d)) { c.bump(1); } } }\n", "Sub.pattern", ""},
		{"a variable of a record pattern of a switch rule", counters + base + "\nrecord Pair(Object x, Other y) {}\n",
			"class Sub extends Base { void pattern(Object o) { switch (o) { case Pair(Object a, Other c) -> c.bump(1); default -> {} } } }\n", "Sub.pattern", ""},
		{"the field after the scope of a record pattern", counters + base + "\nrecord Pair(Object x, Other y) {}\n",
			"class Sub extends Base { void pattern(Object o) { if (o instanceof Pair(Pair(Object a, Other c), Other d)) {}\n c.bump(1); } }\n", "Sub.pattern", "Counter.bump"},

		// A parameter and a field of a class inside the method hide a
		// field of the class around it.
		{"a parameter of a method of an anonymous class", counters + base,
			"class Sub extends Base { Object anon() { return new Object() { void accept(Other c) { c.bump(1); } }; } }\n", "Sub.anon", "Other.bump"},
		{"a field of an anonymous class", counters + base,
			"class Sub extends Base { Object anon() { return new Object() { Other c; void run() { c.bump(1); } }; } }\n", "Sub.anon", "Other.bump"},
		{"a parameter of a method of a local class", counters + base,
			"class Sub extends Base { void local() { class In { void accept(Other c) { c.bump(1); } } } }\n", "Sub.local", "Other.bump"},
		{"the field after an anonymous class", counters + base,
			"class Sub extends Base { void after() { Object o = new Object() { void accept(Other c) {} };\n c.bump(1); } }\n", "Sub.after", "Counter.bump"},
		{"a field in parentheses", counters + base,
			"class Sub extends Base { void par() { (c).bump(1); } }\n", "Sub.par", "Counter.bump"},
	}
	for _, c := range cases {
		layouts := map[string]map[string]string{
			"two files": {"p/Decl.java": "package p;\n\n" + c.decl, "p/Use.java": "package p;\n\n" + c.use},
			"one file":  {"p/Use.java": "package p;\n\n" + c.decl + "\n" + c.use},
		}
		for layout, files := range layouts {
			t.Run(c.scenario+"/"+layout, func(t *testing.T) {
				rc := receiverCase{scenario: c.scenario, files: files, caller: "p/Use.java " + c.caller}
				if c.want != "" {
					rc.want = "p/Decl.java " + c.want
					if layout == "one file" {
						rc.want = "p/Use.java " + c.want
					}
				}
				requireReceiverCase(t, rc)
			})
		}
	}

	t.Run("member classes of one name in two classes of a package", func(t *testing.T) {
		member := func(outer string) string {
			return "package p;\n\nclass " + outer + " {\n  Node head;\n  static class Node { void link() {} }\n}\n"
		}
		for _, outer := range []string{"A", "B"} {
			requireReceiverCase(t, receiverCase{
				files: map[string]string{
					"p/A.java":   member("A"),
					"p/B.java":   member("B"),
					"p/Use.java": "package p;\n\nclass Use { void run(" + outer + " v) { v.head.link(); } }\n",
				},
				caller: "p/Use.java Use.run", want: "p/" + outer + ".java Node.link",
			})
		}
	})

	t.Run("a pattern variable after its if statement", func(t *testing.T) {
		use := func(condition string) map[string]string {
			return map[string]string{
				"p/Counter.java": "package p;\n\npublic class Counter { public void bump(int n) {} }\n",
				"p/Other.java":   "package p;\n\npublic class Other { public void bump(int n) {} }\n",
				"p/Base.java":    "package p;\n\npublic class Base { protected Counter c; }\n",
				"p/Use.java":     "package p;\n\nclass Use extends Base {\n  void run(Object o) {\n    if (" + condition + ") {\n      return;\n    }\n    c.bump(1);\n  }\n}\n",
			}
		}
		// Under a negation the pattern variable is in scope after the
		// statement, and it hides the field that Use inherits.
		requireReceiverCase(t, receiverCase{files: use("!(o instanceof Other c)"), caller: "p/Use.java Use.run"})
		requireReceiverCase(t, receiverCase{files: use("o instanceof Other c"), caller: "p/Use.java Use.run", want: "p/Counter.java Counter.bump"})
	})

	t.Run("a field of this beside a parameter of the same name", func(t *testing.T) {
		const (
			counter = "package p;\n\npublic class Counter { public void bump(int n) {} }\n"
			other   = "package p;\n\npublic class Other { public void bump(int n) {} }\n"
		)
		requireReceiverCase(t, receiverCase{
			files: map[string]string{
				"p/Counter.java": counter,
				"p/Other.java":   other,
				"p/Use.java":     "package p;\n\nclass Use {\n  Counter c;\n  void run(Other c) {\n    this.c.bump(1);\n  }\n}\n",
			},
			caller: "p/Use.java Use.run", want: "p/Counter.java Counter.bump",
		})
		requireReceiverCase(t, receiverCase{
			files: map[string]string{
				"p/Counter.java": counter,
				"p/Other.java":   other,
				"p/Base.java":    "package p;\n\npublic class Base { protected Counter c; }\n",
				"p/Use.java":     "package p;\n\nclass Use extends Base {\n  void run(Other c) {\n    this.c.bump(1);\n  }\n}\n",
			},
			caller: "p/Use.java Use.run", want: "p/Counter.java Counter.bump",
		})
	})

	t.Run("a field whose type a package qualifies beside a type of the calling package", func(t *testing.T) {
		use := func(typ string) map[string]string {
			return map[string]string{
				"p/Remote.java": "package p;\n\npublic class Remote { public void run() {} }\n",
				"q/Remote.java": "package q;\n\npublic class Remote { public void run() {} }\n",
				"p/Use.java":    "package p;\n\nclass Use {\n  " + typ + " qualified;\n  void go() {\n    qualified.run();\n  }\n}\n",
			}
		}
		requireReceiverCase(t, receiverCase{files: use("q.Remote"), caller: "p/Use.java Use.go", want: "q/Remote.java Remote.run"})
		// A package that the index does not hold gives no type.
		requireReceiverCase(t, receiverCase{files: use("r.Remote"), caller: "p/Use.java Use.go"})
	})

	t.Run("a field of an imported type that the index does not hold beside a type of the calling package", func(t *testing.T) {
		requireReceiverCase(t, receiverCase{
			files: map[string]string{
				"p/Logger.java": "package p;\n\npublic class Logger { public void info(int n) {} }\n",
				"p/Use.java":    "package p;\n\nimport org.slf4j.Logger;\n\nclass Use {\n  Logger log;\n  void go() {\n    log.info(1);\n  }\n}\n",
			},
			caller: "p/Use.java Use.go",
		})
	})

	t.Run("a field of a nested class that the file imports", func(t *testing.T) {
		requireReceiverCase(t, receiverCase{
			files: map[string]string{
				"p/Outer.java": "package p;\n\npublic class Outer {\n  public static class Inner { public void run() {} }\n}\n",
				"p/Use.java":   "package p;\n\nimport p.Outer.Inner;\n\nclass Use {\n  Inner in;\n  void go() {\n    in.run();\n  }\n}\n",
			},
			caller: "p/Use.java Use.go", want: "p/Outer.java Inner.run",
		})
		requireReceiverCase(t, receiverCase{
			files: map[string]string{
				"p/Kind.java": "package p;\n\nenum Kind {\n  A;\n  static class Inner { void run() {} }\n}\n",
				"p/Use.java":  "package p;\n\nimport p.Kind.Inner;\n\nclass Use {\n  Inner in;\n  void go() {\n    in.run();\n  }\n}\n",
			},
			caller: "p/Use.java Use.go", want: "p/Kind.java Inner.run",
		})
		// The calling package declares a class of that name too, and
		// another file calls through the field.
		for _, caller := range []string{"p/Use.java Use.go", "p/Far.java Far.go"} {
			requireReceiverCase(t, receiverCase{
				files: map[string]string{
					"q/Outer.java": "package q;\n\npublic class Outer {\n  public static class Inner { public void run() {} }\n}\n",
					"p/Inner.java": "package p;\n\nclass Inner { void run() {} }\n",
					"p/Use.java":   "package p;\n\nimport q.Outer.Inner;\n\nclass Use {\n  Inner in;\n  void go() {\n    in.run();\n  }\n}\n",
					"p/Far.java":   "package p;\n\nclass Far {\n  void go(Use u) {\n    u.in.run();\n  }\n}\n",
				},
				caller: caller, want: "q/Outer.java Inner.run",
			})
		}
	})

	t.Run("a field of a type that the file imports from a package under an indexed package", func(t *testing.T) {
		requireReceiverCase(t, receiverCase{
			files: map[string]string{
				"com/acme/Logger.java": "package com.acme;\n\npublic class Logger { public void info(int n) {} }\n",
				"p/Logger.java":        "package p;\n\nclass Logger { void info(int n) {} }\n",
				"p/Use.java":           "package p;\n\nimport com.acme.util.Logger;\n\nclass Use {\n  Logger log;\n  void go() {\n    log.info(1);\n  }\n}\n",
			},
			caller: "p/Use.java Use.go",
		})
	})

	t.Run("a call on the result of a method whose return type names a package", func(t *testing.T) {
		g := indexTree(t, map[string]string{
			"q/Remote.java":  "package q;\n\npublic class Remote { public void run() {} }\n",
			"p/Remote.java":  "package p;\n\nclass Remote { void run() {} }\n",
			"p/Factory.java": "package p;\n\nclass Factory {\n  q.Remote make() { return null; }\n}\n",
			"p/Use.java":     "package p;\n\nclass Use {\n  void go(Factory f) {\n    f.make().run();\n  }\n}\n",
		})
		want := map[string]bool{g.qualified(t, "p/Factory.java", "Factory.make").Id: false, g.qualified(t, "q/Remote.java", "Remote.run").Id: false}
		if got := g.callTargets(g.qualified(t, "p/Use.java", "Use.go")); !maps.Equal(got, want) {
			t.Errorf("go calls %v, want Factory.make and Remote.run of q", got)
		}
	})

	t.Run("a field of a local record, enum or interface beside an inherited field of that name", func(t *testing.T) {
		for _, local := range []string{
			"record In(Other c) { void accept() { c.bump(1); } }",
			"enum In { A; Other c; void accept() { c.bump(1); } }",
			"interface In { Other c = null; default void accept() { c.bump(1); } }",
		} {
			requireReceiverCase(t, receiverCase{
				files: map[string]string{
					"p/Counter.java": "package p;\n\npublic class Counter { public void bump(int n) {} }\n",
					"p/Other.java":   "package p;\n\npublic class Other { public void bump(int n) {} }\n",
					"p/Base.java":    "package p;\n\npublic class Base { protected Counter c; }\n",
					"p/Use.java":     "package p;\n\nclass Use extends Base {\n  void local() {\n    " + local + "\n  }\n}\n",
				},
				caller: "p/Use.java Use.local", want: "p/Other.java Other.bump",
			})
		}
	})

	t.Run("a static field of a class of another package", func(t *testing.T) {
		requireReceiverCase(t, receiverCase{
			files: map[string]string{
				"p/Counter.java": "package p;\n\npublic class Counter { public void bump(int n) {} }\n",
				"p/Holder.java":  "package p;\n\npublic class Holder { public static Counter typed; }\n",
				"q/Counter.java": "package q;\n\npublic class Counter { public void bump(int n) {} }\n",
				"q/Use.java":     "package q;\n\nimport p.Holder;\n\nclass Use { void staticCall() { Holder.typed.bump(1); } }\n",
			},
			caller: "q/Use.java Use.staticCall", want: "p/Counter.java Counter.bump",
		})
	})
}
