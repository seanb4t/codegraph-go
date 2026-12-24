# Spec Delta

## ADDED Requirements

### Requirement: A call through a field or a variable of another declaration resolves through its recorded type

In Go, TypeScript, JavaScript and Java, the indexer SHALL use the recorded type of the declaration for these receivers of a call: a field of a value whose type is known, a variable of a module, a static field named through its class, and a chain of these. The declaration SHALL count in each file of the index. In Go, TypeScript and JavaScript, a variable of another module that the file imports SHALL count. A receiver whose field or variable the index does not hold SHALL stay unresolved.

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

#### Scenario: A Go variable of another package

- **WHEN** package `store` declares `var Default *Set`, and a file of another package imports `store` and calls `store.Default.Inc(1)`
- **THEN** the call's edge targets `Set.Inc` of package `store`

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

#### Scenario: A TypeScript variable that the file imports

- **WHEN** `vars.ts` exports `const typed: Counter = make()`, and `use.ts` imports `typed` and declares `function importedCall() { typed.bump(1) }`
- **THEN** the call's edge targets `Counter.bump`

#### Scenario: A supertype of the caller has a method of the same name

- **WHEN** `Decl.java` declares `class Other { void bump(int n) {} }` and `class Base { protected Other counter; void bump(int n) {} }`, and a method of `class Sub extends Base` in `Use.java` calls `counter.bump(n)`
- **THEN** the call has one edge, and it targets `Other.bump(int)`

#### Scenario: A value with no such field

- **WHEN** a Go function calls `d.missing.Inc(1)` on a parameter `d *DB`, and neither `DB` nor a struct that it embeds declares a field `missing`
- **THEN** the call stays unresolved and no edge targets any `Inc`

#### Scenario: A variable whose initializer is a call

- **WHEN** `a.go` declares `var pool = NewPool()`, and `b.go` of the same package calls `pool.Get()`
- **THEN** the call stays unresolved

### Requirement: A recorded type resolves only where its node says

For the receiver of a call, the indexer SHALL look for the recorded type of a field or a variable only in the module that its node records. A type of the same name in the module of the calling file SHALL NOT count. A variable with more than one declaration in its module SHALL resolve as a read of that name resolves.

#### Scenario: A library type beside a type of the same name

- **WHEN** package `db` declares `type DB struct { mu sync.Mutex }`, package `tool` declares `type Mutex struct{}` with `func (m *Mutex) Lock()`, and a function of package `tool` calls `d.mu.Lock()` on a parameter `d *db.DB`
- **THEN** the call stays unresolved, and no edge targets the `Lock` of package `tool`

#### Scenario: A field whose type the index does not hold

- **WHEN** a Go struct declares a field `mu sync.Mutex`, and a function calls `d.mu.Lock()` on a parameter of that struct type
- **THEN** the call stays unresolved

#### Scenario: A Go variable that two files declare

- **WHEN** `counter_linux.go` and `counter_darwin.go` of one package each declare `var counter *Set`, and `use.go` of the package declares `func varCall() { counter.Inc(1) }`
- **THEN** the call's edge targets `Set.Inc`

### Requirement: A field that a supertype supplies counts for a receiver

For the receiver of a call, a field that an embedded Go struct promotes SHALL count as a field of the outer struct. In TypeScript, JavaScript and Java, a field that a superclass declares and that the subclass can reach SHALL count as a field of the subclass.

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

For the receiver of a call, a name that the body of the function declares SHALL NOT resolve as a variable of the module or as a field. This SHALL hold for each local name. In Go, that includes a named result, the name of a type switch, a name that a `select` case receives and a local constant. In TypeScript and JavaScript, that includes each name of a destructuring pattern. In Java, that includes a pattern variable. A Go named result SHALL give its written type.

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

### Requirement: A field or a variable records its type as data

In Go, TypeScript, JavaScript and Java, the node of a field and the node of a variable or a constant of a module SHALL record the type of the declaration as written. The node SHALL also record the module where that type resolves: the module that the import names for a type that the declaring file imports, and the module of the declaring file for each other type. The recorded type SHALL NOT change the id of the node.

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

A variable or a field with no written type SHALL record the type of its initializer for these initializers only: a Go composite literal, the address of one, a Go `new(T)`, and a `new` expression in TypeScript and JavaScript. Each other initializer SHALL record no type.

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

### Requirement: A field of a Go struct with no name has a node

The indexer SHALL write a field node for each named field of a Go struct type with no name that is the type of a field, or that a pointer type of a field points to. The qualified name of the node SHALL be the qualified name of the outer field, a dot and the name of the field. The outer field SHALL contain it.

#### Scenario: A nested field

- **WHEN** a Go file declares `type DB struct { mu struct { versions *Set } }`
- **THEN** the index holds a field node with the name `versions` and the qualified name `DB.mu.versions`, and the field `DB.mu` contains it

#### Scenario: Two levels

- **WHEN** a Go file declares `type DB struct { mu struct { log struct { queue *Set } } }`
- **THEN** the index holds the field nodes `DB.mu`, `DB.mu.log` and `DB.mu.log.queue`

#### Scenario: Search finds a nested field

- **WHEN** a user runs `codegraph search versions` on the index of the first scenario
- **THEN** the result lists the field `versions`

### Requirement: A call through a field or a variable records a read of it

For each field and each variable that the receiver of a call names and that the indexer finds, the indexer SHALL record a references edge with the access role read from the caller to it. This SHALL hold for a declaration in the file of the call and for a declaration in another file. The edge SHALL NOT depend on the method of the call: a call whose method does not resolve SHALL keep the edges of its receiver. A field or a variable that the indexer does not find SHALL add no references edge.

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

### Requirement: A sync keeps the calls through a field or a variable equal to a fresh index

After a sync, the call edges and the references edges that come from a receiver through a field or a variable SHALL be the edges that a fresh index of the same tree gives. This SHALL also hold for a sync that changes only the file that declares the field, the variable or one of the types, and not the file with the call.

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
