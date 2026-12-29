# Spec Delta

## ADDED Requirements

### Requirement: A file record holds the build constraint of a Go file

The record of a Go file SHALL hold its whole build constraint as one expression: the `//go:build` line, or the `// +build` lines when there is no such line, together with the system and the architecture in the file name, and with `cgo` when the file imports `C`. The expression SHALL be the same on each machine. A file with no constraint SHALL have an empty one.

#### Scenario: A line and a name

- **WHEN** `disk_linux.go` starts with `//go:build !race`
- **THEN** its record holds `!race && linux`

#### Scenario: The old form

- **WHEN** a file has the lines `// +build linux darwin` and `// +build !race` above its package clause, and no `//go:build` line
- **THEN** its record holds `(linux || darwin) && !race`

#### Scenario: Both forms

- **WHEN** a file has `//go:build integration` and `// +build linux` above its package clause
- **THEN** its record holds `integration`

#### Scenario: cgo

- **WHEN** a file with no other constraint has `import "C"`
- **THEN** its record holds `cgo`

#### Scenario: A line that is no constraint

- **WHEN** a file holds `//go:build linux` below its package clause, or inside a comment block
- **THEN** its record holds an empty constraint

#### Scenario: A system in the middle of a name

- **WHEN** a module has `linux.go`, `linux_helper.go` and `disk_linux_test.go`, and none has a constraint line
- **THEN** only the record of `disk_linux_test.go` holds a constraint, which is `linux`

#### Scenario: An architecture in a name

- **WHEN** `x_arm64.go` starts with `//go:build linux || darwin`, and `x_linux_arm64.go` has no constraint line
- **THEN** the first record holds `(linux || darwin) && arm64`, and the second holds `linux && arm64`

### Requirement: A Go reference reaches only a declaration in the build of its file

A call, a type reference, a read, a write, a method owner or a route in a Go file SHALL reach only a declaration whose constraint holds in the build of that file, or a declaration of that file itself. If none does, the reference SHALL get no edge. The build of a file SHALL be the default build of the index with the fewest changes that its constraint needs. It SHALL have a system and an architecture that Go supports together, if such a build satisfies the constraint.

#### Scenario: Two copies and a caller with no constraint

- **WHEN** `a.go` has `//go:build cgo` and `b.go` has `//go:build !cgo`, each declares `func Open()`, and `run` in `main.go` calls `Open()`
- **THEN** the only edge of the call goes to `Open` of `a.go`

#### Scenario: A caller in the other build

- **WHEN** in that module `runPure` in a file with `//go:build !cgo` calls `Open()`
- **THEN** the only edge of the call goes to `Open` of `b.go`

#### Scenario: Copies for a custom tag

- **WHEN** `fake.go` with `//go:build integration` and `real.go` with `//go:build !integration` each declare `func Dial()`, and a test with `//go:build integration` and one with no constraint each call `Dial()`
- **THEN** the first test reaches `Dial` of `fake.go`, and the second reaches `Dial` of `real.go`

#### Scenario: A mixed constraint

- **WHEN** a test has `//go:build integration && !windows` and calls `Stat()`, which `stat_linux.go`, `stat_darwin.go` and `stat_windows.go` declare, and the index is made on macOS
- **THEN** the only edge of the call goes to `Stat` of `stat_darwin.go`

#### Scenario: A system with one architecture

- **WHEN** a file with `//go:build js` calls `now()`, which `now_wasm.go` and `now_amd64.go` declare, and the index is made on macOS with the architecture `amd64`
- **THEN** the only edge of the call goes to `now` of `now_wasm.go`

#### Scenario: No declaration in the build

- **WHEN** only `helper_test.go` with `//go:build integration` declares `func seed()`, and `unit_test.go` with no constraint calls `seed()`
- **THEN** the call has no edge

#### Scenario: A tagged file calls a file with no constraint

- **WHEN** `login_test.go` with `//go:build integration` calls `Login()` of a file with no constraint in another package
- **THEN** the call has an edge to `Login`, and `codegraph affected` on the file of `Login` lists the test

#### Scenario: The owner of a method

- **WHEN** `conn_linux.go` and `conn_windows.go` each declare `type Conn struct` and a method `Close` of it
- **THEN** each `Close` has its owner in its own file

#### Scenario: A constraint that no build satisfies

- **WHEN** a file with `//go:build linux && windows` calls `Open()` of a file with no constraint
- **THEN** the index holds the declarations of the file, and the call has an edge to `Open`

#### Scenario: A method with one copy for each system

- **WHEN** `conn.go` declares `type Conn struct`, `close_linux.go` and `close_darwin.go` each declare the method `Close` of it, and a file with no constraint calls `Close` on a `Conn` in an index made on macOS
- **THEN** the only edge of the call goes to `Close` of `close_darwin.go`

#### Scenario: A type with one copy for each system

- **WHEN** `opts_linux.go` and `opts_darwin.go` each declare `type Opts struct` with a field `Size`, and a function in a file with no constraint has a parameter of the type `Opts`, builds an `Opts{}` and writes its field `Size`, in an index made on macOS
- **THEN** each reference of the function goes to `opts_darwin.go`

#### Scenario: An embedded struct with one copy for each system

- **WHEN** `db.go` declares `type DB struct { Base }`, `base_linux.go` and `base_darwin.go` each declare `Base` with a method `Inc`, and a function in `use_linux.go` calls `d.Base.Inc()` on a `DB` in an index made on macOS
- **THEN** the function has no edge into `base_darwin.go`

#### Scenario: A function variable that each system sets

- **WHEN** `hook.go` declares `var Hook func()`, `init` in `hook_linux.go` sets it to `openLinux`, `init` in `hook_darwin.go` sets it to `openDarwin`, and `main.go` calls `Hook()` in an index made on macOS
- **THEN** the derived edge of the call goes to `openDarwin`, and none goes to `openLinux`

#### Scenario: An unknown value in a file of another system

- **WHEN** in that module `init` in `hook_linux.go` sets `Hook` to the result of a call instead
- **THEN** the derived edge of the call still goes to `openDarwin`

#### Scenario: The handler of a route

- **WHEN** a gin module registers `r.GET("/a", Handle)` in a file with no constraint, and `handle_linux.go`, `handle_darwin.go` and `handle_windows.go` each declare `func Handle`, in an index made on macOS
- **THEN** the only edge of the route goes to `Handle` of `handle_darwin.go`

### Requirement: The default build of an index is the system of its machine

The default build SHALL have the system and the architecture of the binary that writes the index, with `cgo`, the compiler `gc` and each release tag `go1.<n>` on, and each other tag off. The environment SHALL NOT change it. `codegraph index` SHALL store the system and the architecture.

#### Scenario: The copy of the machine

- **WHEN** `open_linux.go` and `open_darwin.go` each declare `func Open()`, a file with no constraint calls `Open()`, and a user indexes the module on macOS
- **THEN** the only edge of the call goes to `Open` of `open_darwin.go`

#### Scenario: Variables of the go command

- **WHEN** a user runs `codegraph index` on macOS with `GOOS=linux`, `CGO_ENABLED=0` and `GOFLAGS=-tags=integration` in the environment
- **THEN** the store holds the same nodes and edges as an index with none of them

#### Scenario: A release tag

- **WHEN** `new.go` with `//go:build go1.21` and `old.go` with `//go:build !go1.21` each declare `func clone()`, and a file with no constraint calls `clone()`
- **THEN** the only edge of the call goes to `clone` of `new.go`

### Requirement: A store of another system is rebuilt

WHEN a sync finds a store that another system or another architecture wrote, the sync SHALL rebuild the store from scratch and store its own system. `codegraph status` SHALL recommend a new index for such a store.

#### Scenario: One folder and two systems

- **WHEN** a store records `linux/arm64`, no file changed, and a darwin/arm64 machine runs `codegraph sync`
- **THEN** the `FilesReparsed` count is the number of indexed files, and the store holds the nodes and edges of a new index on that machine

#### Scenario: The next sync

- **WHEN** after that rebuild a user changes one file and runs `codegraph sync` on the same machine
- **THEN** the `FilesReparsed` count is 1

### Requirement: A Go type implements only an interface of a common build

An `implements` edge SHALL connect a Go type and an interface only if some build has the files of both. A struct that embeds an interface names it, so that edge SHALL follow the requirement on references instead.

#### Scenario: Two systems

- **WHEN** `a_linux.go` declares an interface `Closer` with `Close()`, `b_windows.go` declares a struct `File` with a method `Close()`, and `c.go` with no constraint declares a struct `Sock` with a method `Close()`
- **THEN** the index holds an `implements` edge from `Sock` to `Closer`, and none from `File`

#### Scenario: An embedded interface in a file that no build has

- **WHEN** `never.go` with `//go:build linux && windows` declares `type Wrap struct { Opener }` and a struct `Plain` with a method `Open()`, and `i.go` with no constraint declares the interface `Opener` with `Open()`
- **THEN** the index holds an `implements` edge from `Wrap` to `Opener`, and none from `Plain`

### Requirement: A Go method overrides only a method in the build of its file

An `overrides` edge from a Go method SHALL go only to a method whose constraint holds in the build of the file of the first method, or to a method of that file itself.

#### Scenario: The embedded type has a method for each system

- **WHEN** `c.go` declares `type Conn struct` and `type W struct { Conn }` with a method `Close` of `W`, `close_linux.go` and `close_darwin.go` each declare `Close` of `Conn`, and a user indexes the module on macOS
- **THEN** the only `overrides` edge from `Close` of `W` goes to `close_darwin.go`

#### Scenario: Two methods in a file that no build has

- **WHEN** `never.go` with `//go:build linux && windows` declares a type `N` and `type O struct { N }`, each with a method `Stop`
- **THEN** the index holds an `overrides` edge from `Stop` of `O` to `Stop` of `N`

### Requirement: A sync follows a change of a build constraint

WHEN only the build constraint of a file changes, a sync SHALL give the nodes, the edges and the file records of a new index of the tree.

#### Scenario: A copy comes into view

- **WHEN** `lib.go` with `//go:build slow` is the only file that declares `func Open()`, `main.go` with no constraint calls `Open()`, and a user removes the constraint of `lib.go` and runs `codegraph sync`
- **THEN** the call has an edge to `Open`

#### Scenario: A copy goes out of view

- **WHEN** a user then adds `//go:build slow` to `lib.go` again and runs `codegraph sync`
- **THEN** the call has no edge

#### Scenario: Two copies change places

- **WHEN** `a.go` with `//go:build cgo` and `b.go` with `//go:build !cgo` each declare `func Open()` and `var Dial = Open`, a file with no constraint uses both, and a user swaps the two constraints and runs `codegraph sync`
- **THEN** the store holds the same nodes, edges and file records as a new index, so the references go to `b.go`

#### Scenario: The constraint of an interface

- **WHEN** a struct in `b_windows.go` has the methods of an interface in `a.go`, and a user adds `//go:build linux` to `a.go` and runs `codegraph sync`
- **THEN** the store has no `implements` edge from the struct to the interface

#### Scenario: A type behind a function

- **WHEN** `a.go` with `//go:build cgo` declares `type T struct { BaseA }`, `b.go` with `//go:build !cgo` declares `type T struct { BaseB }`, both embedded types have a method `Foo`, `mk.go` has `func mk() T`, `main.go` calls `mk().Foo()`, and a user swaps the two constraints and runs `codegraph sync`
- **THEN** the call goes to `Foo` of `BaseB`, and no longer to `Foo` of `BaseA`

#### Scenario: A method in a third file

- **WHEN** `a.go` with `//go:build cgo` and `b.go` with `//go:build !cgo` each declare `type Conn struct`, `m.go` with no constraint declares the method `Close` of it, and a user swaps the two constraints and runs `codegraph sync`
- **THEN** the owner of `Close` is `Conn` of `b.go`

## MODIFIED Requirements

### Requirement: Repeats that are not overloads follow their language

In Python, Ruby and JavaScript, a call to a name that a module defines twice at module level SHALL resolve to the last definition. Declarations under different conditional-compilation blocks SHALL be alternatives, and a call to them SHALL target their set as ambiguous. The build constraint of a Go file is no such block, and Go declarations SHALL form no set. A Swift function's qualified name SHALL include its argument labels.

#### Scenario: A Python redefinition

- **WHEN** a Python module defines `def load()` twice at module level, and a function calls `load()`
- **THEN** the call's edge targets the second `load`

#### Scenario: Alternatives under `#if`

- **WHEN** a C# class declares `Process(string)` under `#if FEATURE_SPAN` and another `Process(string)` under `#else`, and a method calls `Process(s)`
- **THEN** the call's edge targets the `Process` set, marked ambiguous

#### Scenario: Swift labels

- **WHEN** a Swift file declares `func move(to point: Point)` and `func move(by delta: Vector)`
- **THEN** the index holds `move(to:)` and `move(by:)` as two functions with different qualified names

#### Scenario: Copies under Go build constraints

- **WHEN** two Go files with the constraints `cgo` and `!cgo` each declare `func Open()`
- **THEN** the index holds two functions and no overload set for `Open`

#### Scenario: Copies of a Go method with different parameters

- **WHEN** `put_linux.go` declares `func (Conn) Put(x int64)` and `put_darwin.go` declares `func (Conn) Put(x int)`
- **THEN** the index holds no overload set for `Put`, and the type `Conn` contains both methods
