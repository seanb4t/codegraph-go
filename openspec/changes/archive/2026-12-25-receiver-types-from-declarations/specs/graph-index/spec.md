# Spec Delta

## ADDED Requirements

### Requirement: A call through a field or a variable of another declaration resolves through its recorded type

In Go, TypeScript, JavaScript and Java, the indexer SHALL use the recorded type of the declaration for these receivers: a field of a value whose type is known by the name that its module gives it, a variable of a module, a static field named through the simple name of its top-level class, and a chain of these. The declaration SHALL count in each file of the index. A recorded type SHALL give no edge for a field or a variable that the index does not hold.

#### Scenario: A Go field of a struct that another file declares

- **WHEN** `types.go` declares `type Set struct{}`, `func (s *Set) Inc(n int)` and `type DB struct { set *Set }`, and `use.go` of the same package declares `func crossField(d *DB) { d.set.Inc(1) }`
- **THEN** the call's edge targets `Set.Inc`

#### Scenario: A chain through a Go struct with no name

- **WHEN** `types.go` declares `type DB struct { mu struct { versions *Set } }`, and `use.go` of the same package declares `func crossNested(d *DB) { d.mu.versions.Inc(1) }`
- **THEN** the call's edge targets `Set.Inc`

#### Scenario: A Go variable of the package

- **WHEN** `a.go` declares `var counter *Set`, and `b.go` of the same package declares `func varCall() { counter.Inc(1) }`
- **THEN** the call's edge targets `Set.Inc`

#### Scenario: A Go variable and its call in one file

- **WHEN** one Go file declares `var counter = &Set{}` and `func varCall() { counter.Inc(1) }`
- **THEN** the call's edge targets `Set.Inc`

#### Scenario: A Go field whose type is in a third package

- **WHEN** package `db` declares `type DB struct { Versions *manifest.Set }`, and a file of package `tool` imports `db`, does not import `manifest`, and calls `d.Versions.Inc(1)` on a parameter `d *db.DB`
- **THEN** the call's edge targets `Set.Inc` of package `manifest`

#### Scenario: A TypeScript field of a parameter

- **WHEN** `holder.ts` exports `class Holder { counter: Counter }`, and `use.ts` imports `Holder` and declares `function fieldCall(h: Holder) { h.counter.bump(1) }`
- **THEN** the call's edge targets `Counter.bump`

#### Scenario: A TypeScript variable of the module

- **WHEN** one TypeScript file declares `const typed: Counter = make()` and `function varCall() { typed.bump(1) }`
- **THEN** the call's edge targets `Counter.bump`

#### Scenario: A Java static field through its class

- **WHEN** a Java class `Holder` declares `static Counter typed`, and a method of another class of the package calls `Holder.typed.bump(1)`
- **THEN** the call's edge targets `Counter.bump(int)`

#### Scenario: A TypeScript static field through its class

- **WHEN** `holder.ts` exports `class Holder { static typed: Counter }`, and `use.ts` imports `Holder` and declares `function staticCall() { Holder.typed.bump(1) }`
- **THEN** the call's edge targets `Counter.bump`

#### Scenario: A supertype of the caller has a method of the same name

- **WHEN** `Decl.java` declares `class Other { void bump(int n) {} }` and `class Base { protected Other counter; void bump(int n) {} }`, and a method of `class Sub extends Base` in `Use.java` calls `counter.bump(n)`
- **THEN** the call has one edge, and it targets `Other.bump(int)`

#### Scenario: A value with no such field

- **WHEN** a Go function with no receiver calls `d.missing.Inc(1)` on a parameter `d *DB`, and neither `DB` nor a struct that it embeds declares a field `missing`
- **THEN** the call stays unresolved and no edge targets any `Inc`

#### Scenario: A variable whose initializer is a call

- **WHEN** `a.go` declares `var pool = NewPool()`, and `b.go` of the same package calls `pool.Get()`
- **THEN** the call stays unresolved

#### Scenario: A receiver in parentheses

- **WHEN** a Go function calls `(counter).Inc(1)` on the package variable `counter *Set`
- **THEN** the call has an edge to `Set.Inc`

#### Scenario: A TypeScript variable from a module with a method of the same name

- **WHEN** a TypeScript file imports the constant `typed: Counter` by name from a module that also declares a class with a method `bump`, and calls `typed.bump(1)`
- **THEN** the call has an edge to `Counter.bump` and none to the method of that class

#### Scenario: A Go variable with the name of a method of the package

- **WHEN** one file of a Go package declares `var counter *Set`, another file declares the method `func (s *Stats) counter() int`, and a third file calls `counter.Inc(1)`
- **THEN** the call's edge targets `Set.Inc`

#### Scenario: A generic type with a union as its type argument

- **WHEN** a TypeScript class declares the field `box: Box<string | null>`, and another file calls `h.box.open(1)` on a parameter of that class
- **THEN** the call's edge targets `Box.open`

#### Scenario: A TypeScript field of `this` beside a parameter of the same name

- **WHEN** a TypeScript class declares the field `counter: Counter`, and its method `run(counter: Other)` calls `this.counter.bump(1)`
- **THEN** the call's edge targets `Counter.bump`, and no edge targets `Other.bump`

#### Scenario: A Java field of `this` beside a parameter of the same name

- **WHEN** a Java class `Base` declares `protected Counter c`, and a method `run(Other c)` of a subclass calls `this.c.bump(1)`
- **THEN** the call's edge targets `Counter.bump(int)`, and no edge targets `Other.bump(int)`

### Requirement: A variable of another module counts through its import

For the receiver of a call, a variable of another module SHALL count in Go, TypeScript and JavaScript when the file imports the module in one of these forms: a Go import with an alias, a Go import whose path ends in the name of the package, and and, in TypeScript and JavaScript, a namespace import or a named import of the name that the module gives the variable.

#### Scenario: A Go variable of another package

- **WHEN** package `store` declares `var Default *Set`, and a file of another package imports `store` and calls `store.Default.Inc(1)`
- **THEN** the call's edge targets `Set.Inc` of package `store`

#### Scenario: A Go variable of a package under an alias

- **WHEN** the package `store` of the directory `store/v2` declares `var Default *Set`, and a file of another package holds `import store "example.com/m/store/v2"` and calls `store.Default.Inc(1)`
- **THEN** the call's edge targets `Set.Inc` of that package

#### Scenario: A TypeScript variable through a namespace import

- **WHEN** `vars.ts` exports `const typed: Counter = make()`, and `use.ts` holds `import * as vars from './vars'` and calls `vars.typed.bump(1)`
- **THEN** the call's edge targets `Counter.bump`

#### Scenario: A TypeScript variable that the file imports

- **WHEN** `vars.ts` exports `const typed: Counter = make()`, and `use.ts` imports `typed` and declares `function importedCall() { typed.bump(1) }`
- **THEN** the call's edge targets `Counter.bump`

### Requirement: A long receiver gets no receiver path

A receiver with more than 32 fields in its chain, or with a form longer than 512 bytes, SHALL get no receiver path. Such a call SHALL resolve only through the types that the calling file knows.

#### Scenario: A chain past the limit

- **WHEN** a Go function calls a method through a chain of 33 fields of a parameter
- **THEN** the call reference carries no receiver path and no deferred receiver type

#### Scenario: A chain at the limit

- **WHEN** a Go function calls a method through a chain of 32 fields of a parameter
- **THEN** the call reference carries one member form as its receiver type and as its receiver path

### Requirement: A recorded type resolves only where its node says

For the receiver of a call, the recorded type of a field or a variable SHALL resolve only in the module that its node records. In Go, TypeScript and JavaScript, a type that the calling file writes with a qualifier SHALL resolve only in the module that the qualifier imports there. A Java type whose qualifier names no type in reach of the file SHALL resolve only in the package of that name. A variable with more than one declaration in its module SHALL resolve as a read of that name resolves.

#### Scenario: A library type beside a type of the same name

- **WHEN** package `db` declares `type DB struct { mu sync.Mutex }`, package `tool` declares `type Mutex struct{}` with `func (m *Mutex) Lock()`, and a function of package `tool` calls `d.mu.Lock()` on a parameter `d *db.DB`
- **THEN** the call stays unresolved, and no edge targets the `Lock` of package `tool`

#### Scenario: A field whose type the index does not hold

- **WHEN** a Go struct declares a field `mu sync.Mutex`, and a function with no receiver calls `d.mu.Lock()` on a parameter of that struct type
- **THEN** the call stays unresolved

#### Scenario: A Go variable that two files declare

- **WHEN** `counter_linux.go` and `counter_darwin.go` of one package each declare `var counter *Set`, and `use.go` of the package declares `func varCall() { counter.Inc(1) }`
- **THEN** the call's edge targets `Set.Inc`

#### Scenario: Two classes of a package each declare a member class of one name

- **WHEN** two Java files of one package each declare a class with a member class `Node` and a field `Node head`, and a call goes through the field `head` of the class of the first file
- **THEN** the call has an edge to the method of the `Node` that the first file declares, and none to the other

#### Scenario: A type that a namespace import qualifies beside a type of the same name

- **WHEN** a TypeScript file imports `* as ns` from a module that declares `Counter`, declares its own class `Counter`, and calls `this.spaced.bump(1)` through its field `spaced: ns.Counter`
- **THEN** the call's edge targets `Counter.bump` of the imported module, and no edge targets `Counter.bump` of the file

#### Scenario: A Go parameter whose qualifier names no import

- **WHEN** a Go file imports `example.com/dep/v2` with no name, declares its own type `DB` with the method `Get`, and calls `d.Get()` on a parameter `d *dep.DB`
- **THEN** the call has no edge to `DB.Get` of the file

#### Scenario: A qualified TypeScript type that the module of its qualifier does not declare

- **WHEN** a TypeScript file imports `* as ns` from a module that declares no `Counter`, declares its own class `Counter`, and calls `this.spaced.bump(1)` through its field `spaced: ns.Counter`
- **THEN** the call has no edge to `Counter.bump` of the file

#### Scenario: A qualified TypeScript type of a package outside the index

- **WHEN** a TypeScript file imports `* as http` from the package `http`, declares its own class `Server`, and calls `this.srv.listen(1)` through its field `srv: http.Server`
- **THEN** the call has no edge to `Server.listen` of the file

#### Scenario: A Java type with a package qualifier beside a type of the calling package

- **WHEN** the packages `p` and `q` each declare a class `Remote` with the method `run`, and a class of `p` calls `qualified.run()` through its field `q.Remote qualified`
- **THEN** the call's edge targets `Remote.run()` of `q`, and no edge targets `Remote.run()` of `p`

#### Scenario: A Java type that the file imports from a package outside the index

- **WHEN** a class of the package `p` imports `org.slf4j.Logger`, the index holds no such package, `p` declares its own class `Logger` with the method `info`, and the class calls `log.info(1)` through its field `Logger log`
- **THEN** the call has no edge to `Logger.info` of `p`

#### Scenario: A Java import of a nested class beside a class of that name in the calling package

- **WHEN** a class of the package `p` imports `q.Outer.Inner`, `p` declares its own class `Inner` with the method `run`, and the class calls `in.run()` through its field `Inner in`
- **THEN** the call's edge targets `Inner.run` of the file `Outer.java` of `q`, and no edge targets `Inner.run` of `p`. A call `u.in.run()` from another class of `p` has the same target

#### Scenario: A Java import from a package under an indexed package

- **WHEN** a class of the package `p` imports `com.acme.util.Logger`, the index holds the package `com.acme` with a class `Logger` and no package `com.acme.util`, and `p` declares its own class `Logger`
- **THEN** the call `log.info(1)` through the field `Logger log` has no edge

#### Scenario: A Java return type that names its package

- **WHEN** a class `Factory` of the package `p` declares `q.Remote make()`, and `p` and `q` each declare a class `Remote` with the method `run`
- **THEN** the call `f.make().run()` has its edge to `Remote.run` of `q`, and no edge to `Remote.run` of `p`

#### Scenario: A TypeScript new expression through a namespace import

- **WHEN** a TypeScript file imports `* as ns` from a module that declares `Counter`, declares its own class `Counter`, and calls `this.spaced.bump(1)` through its field `spaced = new ns.Counter()`
- **THEN** the call's edge targets `Counter.bump` of the imported module. A call `c.bump(1)` through the local `const c = new ns.Counter()` has the same target

### Requirement: A field that a supertype supplies counts for a receiver

For the receiver of a call, a field that an embedded Go struct promotes SHALL count as a field of the outer struct. This holds when the outer struct has a name and writes the embedded struct as a name with no tag and no type argument. In TypeScript, JavaScript and Java, a field that a superclass declares and that the subclass can reach SHALL count as a field of the subclass, when the index holds the extends edge from the subclass to the superclass.

#### Scenario: A field that an embedded Go struct promotes

- **WHEN** `type Base struct { set *Set }` and `type DB struct { Base }` are declared in one file, and another file of the package calls `d.set.Inc(1)` on a parameter `d *DB`
- **THEN** the call's edge targets `Set.Inc`

#### Scenario: A chain that names the embedded Go struct

- **WHEN** `type Base struct { set *Set }` and `type DB struct { Base }` are declared in one file, and another file of the package calls `d.Base.set.Inc(1)` on a parameter `d *DB`
- **THEN** the call's edge targets `Set.Inc`

#### Scenario: A Java field that a superclass declares

- **WHEN** `Base.java` declares `class Base { protected Counter counter; }`, `Holder.java` declares `class Holder extends Base`, and a method of a third class calls `h.counter.bump(1)` on a parameter `Holder h`
- **THEN** the call's edge targets `Counter.bump(int)`

### Requirement: A local name hides a variable of the module

For the receiver of a call, these local names SHALL NOT resolve as a variable of the module or as a field: a parameter, a local variable or constant, and a name of a loop, a `catch` clause or a pattern. In Go, also a named result, a type parameter, a local type and a name of a type switch or `select` case. In TypeScript and JavaScript, also a function, class or enum of a block. In Java, also a constant, field or parameter of a type inside a method. A Go named result SHALL give its written type.

#### Scenario: The name of a Go type switch

- **WHEN** a Go package declares `var v *Set`, and a function of the package declares `func pick(x any) { switch v := x.(type) { case *Other: v.Inc(1) } }`
- **THEN** no edge from that call targets `Set.Inc`

#### Scenario: A Go named result

- **WHEN** a Go package declares `var s *Set`, and a function of the package declares `func build() (s *Other) { s.Inc(1); return }`
- **THEN** the call's edge targets `Other.Inc`

#### Scenario: A TypeScript destructuring pattern

- **WHEN** a TypeScript file declares `const typed: Counter = make()` and `function local(o) { const { typed } = o; typed.bump(1) }`
- **THEN** no edge from that call targets `Counter.bump`

#### Scenario: A Java pattern variable

- **WHEN** a Java class `Base` declares `protected Counter c`, and a method of a subclass holds `if (o instanceof Other c) { c.bump(1); }`
- **THEN** no edge from that call targets `Counter.bump(int)`

#### Scenario: A Java pattern variable under a negation

- **WHEN** a Java class `Base` declares `protected Counter c`, and a method of a subclass holds `if (!(o instanceof Other c)) { return; }` and then `c.bump(1);`
- **THEN** no edge from that call targets `Counter.bump(int)`

#### Scenario: A TypeScript parameter of a function around the call with the name of an import

- **WHEN** a TypeScript file imports the variable `typed` from a module that also exports a class `Decoy` with the method `bump`, and a function `inner` inside `function outer(typed)` calls `typed.bump(1)`
- **THEN** no edge from that call targets `Decoy.bump`

#### Scenario: A name of a pattern under a TypeScript rest parameter

- **WHEN** a TypeScript module declares `const typed: Counter`, and `function local(...[typed]: any[])` calls `typed.bump(1)`
- **THEN** no edge from that call targets `Counter.bump`

#### Scenario: A field of a Java record, enum or interface inside a method

- **WHEN** a Java class `Base` declares `protected Counter c`, and a method of a subclass declares `record In(Other c)` whose method calls `c.bump(1)`
- **THEN** the call's edge targets `Other.bump(int)`, and no edge targets `Counter.bump(int)`. The same holds for a field `Other c` of an enum and of an interface inside the method

#### Scenario: A TypeScript class that a function around the call declares

- **WHEN** a TypeScript function declares the class `Local` with the static method `bump`, and a function inside it calls `Local.bump(1)`
- **THEN** the call's edge targets `Local.bump`

#### Scenario: A TypeScript parameter of a function around the call

- **WHEN** a TypeScript module declares `const typed: Counter`, and a function with the parameter `typed` holds an inner function that calls `typed.bump(1)`
- **THEN** the call has no edge to `Counter.bump`

#### Scenario: A parameter of a method of a Java anonymous class

- **WHEN** a Java class inherits the field `counter` of the type `Counter`, and a method of an anonymous class in it has the parameter `Other counter` and calls `counter.bump(1)`
- **THEN** the call has an edge to `Other.bump` and none to `Counter.bump`

#### Scenario: A bare name beside a TypeScript field of that name

- **WHEN** a TypeScript class declares the field `typed: Counter`, and a method of the class calls `typed.bump(1)` with no `this`
- **THEN** no edge from that call targets `Counter.bump` through the field. With a constant `typed: Other` of the module, the call's edge targets `Other.bump`

#### Scenario: A TypeScript for loop and a variable of the module

- **WHEN** a TypeScript module declares `let current: Counter`, and a function runs `for (current of xs) { current.bump(1) }`
- **THEN** the call's edge targets `Counter.bump`, because the loop declares no name. After a loop `for (var typed of xs) {}` in a function, a call `typed.bump(1)` has no edge to the type of a module variable `typed`

#### Scenario: A Java pattern variable outside an if statement

- **WHEN** a Java class `Base` declares `protected Counter c`, and a subclass declares the field `boolean n = o instanceof Other c && c.bump(1)`
- **THEN** no edge from that call targets `Counter.bump(int)`. The same holds for a call `c.bump(1)` after the loop `for (; !(o instanceof Other c); o = null) {}`, and with a `break` in that loop the call's edge targets `Counter.bump(int)`

#### Scenario: A constant of a Java enum inside a method

- **WHEN** a Java class `Base` declares `protected Counter c`, and a method of a subclass declares `enum In { c; void go() { c.bump(1); } }`
- **THEN** no edge from that call targets `Counter.bump(int)`

#### Scenario: A Go type that a function declares

- **WHEN** a Go package declares `var counter *Set`, and a function declares `type counter struct{ Other }` and calls `counter.Inc(counter{}, 1)`
- **THEN** no edge from that call targets `Set.Inc`

### Requirement: A field or a variable records its type as data

In Go, TypeScript, JavaScript and Java, the node of a field and of a variable or a constant of a module SHALL record the written type of the declaration, unless a requirement here gives it none. A type imported under another name SHALL have the name that its module exports. The node SHALL also record the module of that type: the module that an import of its file gives the name or the qualifier of the type, and else the module of its file. The recorded type SHALL NOT change the id of the node.

#### Scenario: A Go field with a pointer type

- **WHEN** a Go file of the package `example.com/m/internal/db` declares a struct with the field `set *Set`
- **THEN** the node of the field records the type `*Set` and the module `example.com/m/internal/db`

#### Scenario: A Go field with a qualified type

- **WHEN** a Go file imports `example.com/m/internal/manifest` and declares a struct field `Versions *manifest.Set`
- **THEN** the node of the field records the type `*manifest.Set` and the module `example.com/m/internal/manifest`

#### Scenario: A TypeScript field

- **WHEN** a TypeScript class declares the field `counter: Counter`
- **THEN** the node of the field records the type `Counter`

#### Scenario: A Java field

- **WHEN** a Java class declares `static Counter typed = new Counter();`
- **THEN** the node of the field records the type `Counter`

#### Scenario: The id of the node

- **WHEN** the type of a field changes from `*Set` to `*Other` and nothing else changes
- **THEN** the node of the field keeps its id

### Requirement: A variable with no written type records the type of its initializer

A variable or a field with no written type SHALL record the type of its initializer for these initializers only: a Go composite literal, the address of one, a Go `new` call with one argument, read as a type, and a `new` expression in TypeScript and JavaScript. Each other initializer SHALL record no type.

#### Scenario: A Go variable with an initializer

- **WHEN** a Go file declares `var counter = &Set{}`
- **THEN** the node of `counter` records the type `*Set`

#### Scenario: A Go variable with `new`

- **WHEN** a Go file declares `var counter = new(Set)`
- **THEN** the node of `counter` records the type `*Set`

#### Scenario: A Go variable with a composite literal

- **WHEN** a Go file declares `var counter = Set{}`
- **THEN** the node of `counter` records the type `Set`

#### Scenario: A variable with a literal

- **WHEN** a Go file declares `var limit = 10`
- **THEN** the node of `limit` records no type

#### Scenario: A TypeScript constant with a type assertion

- **WHEN** a TypeScript file declares `const loose = make() as Counter`
- **THEN** the node of `loose` records no type

#### Scenario: A variable with a call as its initializer

- **WHEN** a Go file declares `var pool = NewPool()`
- **THEN** the node of `pool` records no type

#### Scenario: A TypeScript constant with a new expression

- **WHEN** a TypeScript file declares `const inferred = new Counter()`
- **THEN** the node of `inferred` records the type `Counter`

### Requirement: A written type that can mislead records nothing

A declaration SHALL record no type and no module when its type text is longer than 512 bytes, or when the qualifier of its Go or TypeScript type gets no module from an import of its file. In Java, the qualifier of a type counts as its package. A TypeScript type SHALL also record none when it has no type name at its head and is no predefined type, literal type, union, intersection, tuple, array or type in parentheses. A call through such a declaration SHALL NOT resolve through a recorded type.

#### Scenario: A type text past the limit

- **WHEN** a Go file declares one variable with a type text of 512 bytes and one with a type text of 513 bytes
- **THEN** the node of the first variable records its type, and the node of the second records no type

#### Scenario: A qualifier that names no import

- **WHEN** a Go file imports `example.com/dep/v2` with no name and declares the field `db *dep.DB`
- **THEN** the node of the field records no type, and a call `d.db.Get()` has no edge to a method `Get` of a type `DB` of the declaring package

#### Scenario: A Go channel and a Go array of a type whose qualifier names no import

- **WHEN** a Go file imports `example.com/dep/v2` with no name and declares the field `sent chan dep.DB` and the variable `var table = [...]dep.DB{}`
- **THEN** the node of the field and the node of the variable record no type and no module

#### Scenario: A Java type with a package qualifier

- **WHEN** a Java class of the package `p` declares the field `q.Remote qualified`
- **THEN** the node of the field records the type `q.Remote` and the module `q`

#### Scenario: A TypeScript function type and a readonly array type

- **WHEN** a TypeScript class declares the fields `handler: (n: number) => void` and `frozen: readonly Counter[]`
- **THEN** the node of `handler` records no type and no module, and the node of `frozen` records the type `readonly Counter[]`

#### Scenario: A TypeScript readonly array of a predefined type

- **WHEN** a TypeScript class declares the field `names: readonly string[]`
- **THEN** the node of `names` records the type `readonly string[]`, as the node of a field `string[]` records its type

#### Scenario: A TypeScript indexed access type

- **WHEN** a TypeScript class declares the field `indexed: Counter["x"]`
- **THEN** the node of the field records no type

#### Scenario: A TypeScript object type

- **WHEN** a TypeScript class declares the field `object: { items: Counter[] }`
- **THEN** the node of the field records no type

### Requirement: A field of a Go struct with no name has a node

The indexer SHALL write a field node for each named field of a Go struct type with no name that is the type of a field, or that a pointer type of a field points to. The qualified name of the node SHALL be the qualified name of the outer field, a dot and the name of the field. The outer field SHALL contain it and SHALL record no type. Past 32 levels of such structs, the indexer SHALL write no node. When one declaration gives the struct to several names, only the first SHALL contain its fields.

#### Scenario: A nested field

- **WHEN** a Go file declares `type DB struct { mu struct { versions *Set } }`
- **THEN** the index holds a field node with the name `versions` and the qualified name `DB.mu.versions`, and the field `DB.mu` contains it

#### Scenario: Two levels

- **WHEN** a Go file declares `type DB struct { mu struct { log struct { queue *Set } } }`
- **THEN** the index holds the field nodes `DB.mu`, `DB.mu.log` and `DB.mu.log.queue`

#### Scenario: Search finds a nested field

- **WHEN** a user runs `codegraph search versions` on the index of the first scenario
- **THEN** the result lists the field `versions`

#### Scenario: A struct with no name past the depth limit

- **WHEN** a Go struct holds a field whose type nests structs with no name 40 levels deep
- **THEN** the index holds a field node for each of the first 32 levels and none below

#### Scenario: Two names for one struct with no name

- **WHEN** a Go struct declares `left, right struct{ side *Set }`
- **THEN** the field `left` contains the field `side`, and the field `right` contains no field

### Requirement: A call through a field or a variable records a read of it

For each field and each variable that the receiver of a call names in a chain of selections, and that the indexer finds, the indexer SHALL record a references edge with the access role read from the caller to it. This SHALL hold in the file of the declaration and in another file. A step that names an embedded Go struct SHALL give such an edge to the struct. The edge SHALL NOT depend on the method of the call. A field or a variable that the indexer does not find SHALL add no references edge.

#### Scenario: A call through one field

- **WHEN** `use.go` declares `func crossField(d *DB) { d.set.Inc(1) }` and the call resolves to `Set.Inc`
- **THEN** a references edge goes from `crossField` to the field `DB.set`, and `codegraph node set` lists `crossField` among the functions that access the field

#### Scenario: The field and the call in one file

- **WHEN** one Go file declares `type DB struct { set *Set }` and `func sameFile(d *DB) { d.set.Inc(1) }`
- **THEN** a references edge goes from `sameFile` to the field `DB.set`

#### Scenario: A caller that also writes the field

- **WHEN** one function holds `d.set = nil` and `d.set.Inc(1)`
- **THEN** one references edge goes from the function to the field `DB.set`, with the access role `read_write`

#### Scenario: A chain

- **WHEN** a function calls `d.mu.versions.Inc(1)` and the call resolves
- **THEN** references edges go from the function to the field `DB.mu` and to the field `DB.mu.versions`

#### Scenario: A variable

- **WHEN** `b.go` declares `func varCall() { counter.Inc(1) }`, and `counter` is a variable of the package that `a.go` declares
- **THEN** a references edge goes from `varCall` to the variable `counter`

#### Scenario: The method does not resolve

- **WHEN** a function calls `d.set.Missing()`, `DB` declares the field `set *Set`, and `Set` has no method `Missing`
- **THEN** a references edge goes from the function to the field `DB.set`, and the call has no call edge

#### Scenario: The field does not exist

- **WHEN** a function calls `d.missing.Inc(1)` and no field `missing` exists
- **THEN** the call adds no references edge

#### Scenario: Two calls through one field

- **WHEN** one function calls `d.set.Inc(1)` two times
- **THEN** one references edge goes from the function to the field `DB.set`

#### Scenario: A chain that names an embedded struct

- **WHEN** `type DB struct { Base }` embeds `type Base struct { set *Set }`, and a function of another file calls `d.Base.set.Inc(1)` on a parameter `d *DB`
- **THEN** the function has a references edge with the access role read to the struct `Base` and one to the field `Base.set`

### Requirement: A sync keeps the calls through a field or a variable equal to a fresh index

After a sync, the call edges and the references edges that come from a receiver through a field or a variable SHALL be the edges that a fresh index of the same tree gives. This SHALL also hold for a sync that changes only the file that declares the field, the variable, one of the types or a method of one of the types, and not the file with the call.

#### Scenario: The type of a field changes

- **WHEN** `use.go` calls `d.set.Inc(1)`, `types.go` changes the field from `set *Set` to `set *Other`, `Other` declares `Inc`, and a sync runs
- **THEN** the call's edge targets `Other.Inc`, and no edge from that call targets `Set.Inc`

#### Scenario: The type of a field changes to a type that has the method

- **WHEN** `use.go` calls `d.set.Inc(1)`, `types.go` declares `set *Set`, `Set` has no method `Inc` and `Other` has one, a sync runs, `types.go` then changes the field to `set *Other`, and a second sync runs
- **THEN** the call's edge targets `Other.Inc`

#### Scenario: An embedded struct is removed

- **WHEN** `use.go` calls `d.set.Inc(1)` through a field `set` that the embedded struct `Base` promotes to `DB`, `types.go` removes `Base` from `DB`, and a sync runs
- **THEN** the call has no edge

#### Scenario: A superclass is removed

- **WHEN** a Java method calls `h.counter.bump(1)` through a field that `Base` declares, `Holder.java` removes `extends Base`, and a sync runs
- **THEN** the call has no edge

#### Scenario: A field that the call waits on is added

- **WHEN** `use.go` calls `d.set.Inc(1)`, `DB` has no field `set`, a sync runs, `types.go` then adds the field `set *Set` to `DB`, and a second sync runs
- **THEN** the call's edge targets `Set.Inc`

#### Scenario: The field is removed

- **WHEN** `use.go` calls `d.set.Inc(1)` and the call has an edge, `types.go` removes the field `set` from `DB`, and a sync runs
- **THEN** the call has no edge, and no references edge goes from the caller to a field `set`

#### Scenario: A variable is added in another file

- **WHEN** `b.go` calls `counter.Inc(1)`, no file of the package declares `counter`, a sync runs, a new file `a.go` then declares `var counter *Set`, and a second sync runs
- **THEN** the call's edge targets `Set.Inc`

#### Scenario: The type in the middle of a chain changes

- **WHEN** `use.go` calls `d.mu.versions.Inc(1)`, `types.go` changes the nested field to `versions *Other`, and a sync runs
- **THEN** the call's edge targets `Other.Inc`

#### Scenario: The type that a field names is declared later

- **WHEN** `use.go` calls `d.set.Inc(1)`, `types.go` declares `set *Set`, no file declares `Set`, a sync runs, a new file then declares `Set` with the method `Inc`, and a second sync runs
- **THEN** the call's edge targets `Set.Inc`

#### Scenario: A struct gains an embedded struct of another file

- **WHEN** `use.go` calls `d.set.Inc(1)`, `base.go` declares `type Base struct { set *Set }`, `types.go` declares `type DB struct{}`, a sync runs, `types.go` then changes to `type DB struct { Base }`, and a second sync runs
- **THEN** the call's edge targets `Set.Inc`

#### Scenario: The type of a field drops the struct with the method

- **WHEN** `use.go` calls `d.set.Inc(1)`, `types.go` declares the field `set *Set`, `set.go` declares `type Set struct { Base }`, `base.go` declares `Base` with the method `Inc`, `set.go` then removes `Base` from `Set`, and a sync runs
- **THEN** the call has no edge

#### Scenario: The type of a field gains the struct with the method

- **WHEN** `use.go` calls `d.set.Inc(1)`, `types.go` declares the field `set *Set`, `set.go` declares `type Set struct{}`, `base.go` declares `Base` with the method `Inc`, a sync runs, `set.go` then changes to `type Set struct { Base }`, and a second sync runs
- **THEN** the call's edge targets `Base.Inc`

#### Scenario: A second declaration of a variable is added

- **WHEN** `use.go` calls `counter.Inc(1)`, `a.go` declares `var counter *Set`, a sync runs, a new file `b.go` of the package then declares `var counter *Other`, and a second sync runs
- **THEN** the call's edges are the edges that a fresh index of the tree gives

#### Scenario: The declaration that a call used is removed

- **WHEN** `use.go` calls `counter.Inc(1)`, `a.go` and `b.go` each declare `var counter *Set`, the file whose variable the call's references edge targets is then deleted, and a sync runs
- **THEN** the call's edge targets `Set.Inc`, and the call's references edge targets the variable of the other file

#### Scenario: A supertype in another file gains the method

- **WHEN** a call `d.set.inc(1)` goes through the field `set: Set1`, `Set1` extends `Base` of another file, and a sync adds the method `inc` to `Base`
- **THEN** the call has an edge to `Base.inc`, as in a fresh index

#### Scenario: A type between the recorded type and its base gains the method

- **WHEN** `Set1` extends `Mid`, `Mid` extends `Base` with the method `inc`, the call `d.set.inc(1)` has its edge to `Base.inc`, and a sync adds `inc` to `Mid`
- **THEN** the call has an edge to `Mid.inc` and none to `Base.inc`

#### Scenario: A struct of another package that the type of a field embeds is declared later

- **WHEN** a call `d.set.Inc(1)` goes through the field `set *Set`, `Set` embeds `b.Base`, the package `b` declares no `Base`, and a sync adds a file of `b` that declares `Base` with the method `Inc`
- **THEN** the call has an edge to `Base.Inc`, as in a fresh index

#### Scenario: A struct gains the embedded struct that a receiver names

- **WHEN** a call `d.Base.set.Inc(1)` has no edge because `type DB struct{}` embeds nothing, and a sync changes the declaration to `type DB struct { Base }` in a file without the call
- **THEN** the call has an edge to `Set.Inc`, as in a fresh index

#### Scenario: A struct drops the embedded struct whose method a call names

- **WHEN** a call `d.Base.Inc(1)` has its edge to `Base.Inc`, and a sync changes `type DB struct { Base }` to `type DB struct{}` in a file without the call
- **THEN** the call has no call edge, as in a fresh index

#### Scenario: The struct that the type of a field embeds moves to another package

- **WHEN** a call `d.set.Inc(1)` has its edge to `Base.Inc` of the package `b`, because `Set` embeds `b.Base`, and a sync changes `Set` to embed `c.Base` of a package `c` that also declares `Base` with `Inc`
- **THEN** the call has its edge to `Base.Inc` of `c`, as in a fresh index

#### Scenario: A struct gains the embedded struct that a receiver names through a struct between them

- **WHEN** a call `d.Base.set.Inc(1)` has no edge, `Mid` embeds `Base`, and a sync changes `type DB struct{}` to `type DB struct { Mid }` in a file without the call
- **THEN** the call has an edge to `Set.Inc`, as in a fresh index

#### Scenario: A struct above the embedded struct that a receiver names drops the struct with the method

- **WHEN** a call `d.Base.Inc(1)` has its edge to `Root.Inc`, because `Base` embeds `Mid` and `Mid` embeds `Root`, and a sync changes `Mid` to embed nothing
- **THEN** the call has no call edge, as in a fresh index

#### Scenario: The type of a field loses its export

- **WHEN** a TypeScript call `d.set.inc(1)` has its edge to `Base.inc` through the field `set: Set1` of another module, and a sync removes `export` from the class `Set1`
- **THEN** the call has no call edge, as in a fresh index

#### Scenario: The embedded struct that gives a field moves to another package

- **WHEN** a call `d.Set.Inc(1)` has its edge to `Set.Inc` of the package `b`, because `DB` embeds `b.Base` with the field `Set *Set`, and a sync changes `DB` to embed `c.Base` of a package `c` with the same declarations
- **THEN** the call has its edge to `Set.Inc` of `c`, as in a fresh index

#### Scenario: The superclass that gives a field moves to another module

- **WHEN** a TypeScript call `d.set.inc(1)` has its edge to `Set1.inc` of the module `b`, because `DB` extends `Base` of `b`, and a sync changes the import of `Base` to a module `c` with the same declarations
- **THEN** the call has its edge to `Set1.inc` of `c`, as in a fresh index

#### Scenario: One struct of a file gains the embedded struct that another struct of the file has

- **WHEN** a file declares `type A struct{ Base }` and `type DB struct{}`, `Base` has the field `set *Set`, another file calls `d.set.Inc(1)`, and a sync changes `DB` to embed `Base`
- **THEN** the call has its edge to `Set.Inc`, as in a fresh index

#### Scenario: A class loses the import of its superclass

- **WHEN** a Java class `Holder` of the package `p` imports `q.Base` and extends `Base`, `p` and `q` each declare `Base` with a field `counter`, and a sync removes the import
- **THEN** a call `h.counter.bump(1)` has its edge to `Counter.bump` of `p`, as in a fresh index
