---
verdict: approve
phase: plan
reviewed_at: 2026-12-22T22:10:12+00:00
head: 28a4156d0053c68fb4cb1265b4ab3a83ad3d23bf
round: 2
next_id: 21
lenses:
  spec-lint: ok
  plan-approach: ok
  plan-fit: ok
  plan-edges: ok
  verify: not-applicable
  second-opinion: not-applicable
---
# Review

## Questions

None.

## Intent

| item | source | requirements |
|---|---|---|
| #483 and #485 in one proposal: "One change for both". | goal | A call through a field or a variable of another declaration resolves through its recorded type |
| Where the declared type of a field or a variable lives: "Type field on nodes". Its form: "Type text plus module". | goal | A field or a variable records its type as data |
| This change covers Go, TypeScript, JavaScript and Java. | goal | A call through a field or a variable of another declaration resolves through its recorded type; A field or a variable records its type as data |
| A variable of another Go package: "Yes, exported variables". | goal | A call through a field or a variable of another declaration resolves through its recorded type |
| The link that a sync needs between a caller and a field: "A references edge". | goal | A call through a field or a variable records a read of it; A sync keeps the calls through a field or a variable equal to a fresh index |
| A lookup that fails: "Yes, wait names". | goal | A sync keeps the calls through a field or a variable equal to a fresh index |
| A field that a superclass declares: "Where pass 2 walks owners". | goal | A field that a supertype supplies counts for a receiver |
| The rebuild of old stores: "Wait for #492". | goal | A sync keeps the calls through a field or a variable equal to a fresh index |
| Nodes for the fields of a Go struct with no name, and promoted fields: "Yes, both". | goal | A field of a Go struct with no name has a node; A field that a supertype supplies counts for a receiver |
| A variable whose initializer is a call: "A later change". | goal | A variable with no written type records the type of its initializer |
| The node of a field and of a variable records its type: the type as written, and the module that the package qualifier of the type names in the declaring file. | what-changes | A field or a variable records its type as data |
| A method call resolves through that type for three new receiver forms: a field of a typed value, a variable of a module or a static field of a class, and a chain of these, such as `d.mu.versions.incrementCompactions()`. The file that declares the field or the variable can be another file than the file with the call. This holds for Go, TypeScript, JavaScript and Java. | what-changes | A call through a field or a variable of another declaration resolves through its recorded type |
| In Go, a call on an exported variable of another package, `pkg.Var.Method()`, resolves in the same way. | what-changes | A call through a field or a variable of another declaration resolves through its recorded type |
| A variable with no written type takes the type of one of these initializers: a composite literal, the address of one, `new(T)` or a `new` expression. | what-changes | A variable with no written type records the type of its initializer |
| In Go, a field of a struct type with no name gets a node. `codegraph search` then finds it, under a qualified name such as `DB.mu.versions`. The lookup also finds a field that an embedded struct promotes. | what-changes | A field of a Go struct with no name has a node; A field that a supertype supplies counts for a receiver |
| In TypeScript, JavaScript and Java, the lookup finds a field that a superclass declares. | what-changes | A field that a supertype supplies counts for a receiver |
| A call that resolves through a field or a variable also records that its caller reads that field or variable. `codegraph references` on a field or a variable then lists these callers, which it does not list today. | what-changes | A call through a field or a variable records a read of it |
| A sync gives the same call edges as a full index after the type of a field or a variable changes in another file, and after a file adds a field or a variable that a call waits on. | what-changes | A sync keeps the calls through a field or a variable equal to a fresh index |
| The first sync after the upgrade rebuilds each store one time, through the indexer revision of #492. | what-changes | A sync keeps the calls through a field or a variable equal to a fresh index |

## Findings

| id | lens | severity | scope | claim | evidence | action | mark | judge | consequence |
|---|---|---|---|---|---|---|---|---|---|

## Repeats

None.

## Accepted

None.

## Rounds

| round | phase | kind | head | digest | specs | verdict | new | repeats | regressions | resolved | decision |
|---|---|---|---|---|---|---|---|---|---|---|---|
| 1 | plan | pass | 6de0e117cf52ec7671a11989bb41be73f63cff4e | c119ac96792f8db1feb561120dc2e0844fe8903f78aef8ce718c759fc17cf870 | 8bcd0df009cf | changes-requested | 20 | 0 | 0 | 0 |  |
| 2 | plan | check | 28a4156d0053c68fb4cb1265b4ab3a83ad3d23bf | 42869923e88bfde339cc684d69c79f53ba096faa3bfb585c4464d042652fe439 | 0ba48c0e7b80 | approve | 0 | 0 | 0 | 0 |  |

## Judge

judge: 0 questions, 0.000 USD

## Coverage matrix

| scenario | covered by | status | verified | added |
|---|---|---|---|---|

### Not run

Plan phase: no verification runs.

## Verification runs

None.

## Dropped

None.

## Ledger

| id | first | last | severity | scope | consequence | location | disposition | basis | fixed_after | override | judge | claim |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| R-1 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/graph-index/spec.md","Scenario: An embedded struct is removed"],"`types.go` removes `Base` from `DB`, and a sync runs"] | fixed | 28a4156d0053c68fb4cb1265b4ab3a83ad3d23bf | 1 |  |  | D8 widens only ownerFacts, but ownerDependents looks the affected types up in storeIndex.types, which holds no Go type, so an embedded struct that another file declares can go without a reparse of the caller. |
| R-2 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/graph-index/spec.md","Requirement: A sync keeps the calls through a field or a variable equal to a fresh index"],"This SHALL also hold for a sync that changes only the file that declares the field, the variable or one of the types"] | fixed | 28a4156d0053c68fb4cb1265b4ab3a83ad3d23bf | 1 |  |  | No sync rule of D6 to D8 wakes a caller when a type gains an embedded struct or a superclass that an unchanged file declares: no new node has the name of the field, and ownerDependents matches waits only on the fields of the changed file. |
| R-3 | 1 | 1 | blocker | in-change | wrong-behaviour | ["artifact",["specs/graph-index/spec.md","Scenario: A field whose type the index does not hold"],"a Go struct declares a field `mu sync.Mutex`, and a function calls `d.mu.Lock()` on a parameter of that struct type"] | fixed | 28a4156d0053c68fb4cb1265b4ab3a83ad3d23bf | 1 |  |  | D5 reuses findType, which goes on to the module of the calling file when the recorded module holds no such type, so a field `mu sync.Mutex` resolves to a type Mutex that the package of the caller declares. |
| R-4 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/graph-index/spec.md","Requirement: A call through a field or a variable of another declaration resolves through its recorded type"],"a static field named through its class, and a chain of these"] | fixed | 28a4156d0053c68fb4cb1265b4ab3a83ad3d23bf | 1 |  | severity? should-fix 0.67 | In TypeScript and JavaScript, a static field through its class never resolves: D4 turns the class name into a variable form, and D5 looks a variable form up among variables and constants only. |
| R-5 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/graph-index/spec.md","Scenario: Two calls through one field"],"one references edge goes from the function to the field `DB.set`"] | fixed | 28a4156d0053c68fb4cb1265b4ab3a83ad3d23bf | 1 |  | severity? should-fix 0.71 | pap-5: A call through a field that the calling file itself declares gets no references edge: D4 keeps such a field out of the deferred forms, and D6 writes edges only for nodes that the fill read. The scenarios name no such limit.; ped-4: A call through a field that the same file declares never reaches the fill, so it writes no references edge. The scenario names no file split, and in one file it gives zero edges, not one. |
| R-6 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/graph-index/spec.md","Scenario: A Go variable with an initializer"],"the node of `counter` records the type `&Set{}` gives, a pointer to `Set`"] | fixed | 28a4156d0053c68fb4cb1265b4ab3a83ad3d23bf | 1 |  | severity? should-fix 0.65 | pap-6: D2 takes the initializer type from exprType, which returns `Set` for both `&Set{}` and `new(Set)`, so the node of `var counter = &Set{}` does not record a pointer to Set.; ped-1: D2 records `Set` for `&Set{}` and for `new(Set)`, because exprType drops the pointer. The scenario asks for a pointer to `Set`, and task 2.1 names the input but no expected value. |
| R-7 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/graph-index/spec.md","Requirement: A sync keeps the calls through a field or a variable equal to a fresh index"],"SHALL be the edges that a fresh index of the same tree gives"] | fixed | 28a4156d0053c68fb4cb1265b4ab3a83ad3d23bf | 1 |  | severity? should-fix 0.62 | A name with more than one variable candidate gives no type, no references edge and no wait name, so a sync that deletes one of the two declarations leaves the call unresolved while a fresh index resolves it. |
| R-8 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/graph-index/spec.md","Requirement: A variable with no written type records the type of its initializer"],"Each other initializer SHALL record no type."] | fixed | 28a4156d0053c68fb4cb1265b4ab3a83ad3d23bf | 1 |  |  | D2 filters only deferred results of exprType, so a literal, a type assertion and a TypeScript `as` expression also record a type. `var n = 1` records `int`, which the requirement forbids. |
| R-9 | 1 | 1 | blocker | in-change | wrong-behaviour | ["artifact",["specs/graph-index/spec.md","Scenario: A field whose type the index does not hold"],"the call stays unresolved"] | fixed | 28a4156d0053c68fb4cb1265b4ab3a83ad3d23bf | 1 |  | severity? should-fix 0.67 | When the recorded module does not hold the type, findType goes on to the module of the calling file. With `mu sync.Mutex` and a type `Mutex` with `Lock` in the calling package, `d.mu.Lock()` gets an edge to that local type. |
| R-10 | 1 | 1 | blocker | in-change | wrong-behaviour | ["artifact",["specs/graph-index/spec.md","Requirement: A sync keeps the calls through a field or a variable equal to a fresh index"],"This SHALL also hold for a sync that changes only the file that declares the field, the variable or one of the types, and not the file with the call."] | fixed | 28a4156d0053c68fb4cb1265b4ab3a83ad3d23bf | 1 |  |  | ped-5: A sync misses a call when a struct gains an embedded struct, or a class gains a superclass, whose own file already declares the field. The caller waits on the field name, but only fields of the changed file wake a waiting file.; ped-6: A sync keeps a stale call edge when the type of the field changes its embedded struct or superclass and the method came from there. `Set` drops `Base`, and the caller has edges only to `DB.set` and `Base.Inc`, whose files do not change. |
| R-11 | 1 | 1 | blocker | in-change | wrong-behaviour | ["artifact",["specs/graph-index/spec.md","Requirement: A sync keeps the calls through a field or a variable equal to a fresh index"],"SHALL be the edges that a fresh index of the same tree gives."] | fixed | 28a4156d0053c68fb4cb1265b4ab3a83ad3d23bf | 1 |  | severity? should-fix 0.71 | Two declarations of one package variable give no type, no references edge and no wait name. When a sync deletes one of them, a fresh index gives the call edge and the sync does not extract the caller. Files with build tags have this form. |
| R-12 | 1 | 1 | blocker | deviates-design | unmet-requirement | ["artifact",["specs/graph-index/spec.md","Requirement: A call through a field or a variable of another declaration resolves through its recorded type"],"The declaration SHALL count in each file of the index."] | fixed | 28a4156d0053c68fb4cb1265b4ab3a83ad3d23bf | 1 |  | scope? in-change 0.93 | A TypeScript variable that the calling file imports gets no lookup of its recorded type, because its receiver carries an import alias. `typed.bump(1)` stays unresolved when the class `Counter` is in a third file. |
| R-13 | 1 | 1 | blocker | in-change | unmet-requirement | ["artifact",["specs/graph-index/spec.md","Requirement: A call through a field or a variable of another declaration resolves through its recorded type"],"a variable of a module, a static field named through its class, and a chain of these."] | fixed | 28a4156d0053c68fb4cb1265b4ab3a83ad3d23bf | 1 |  |  | A static field through its class stays unresolved in TypeScript and JavaScript. D4 turns the class name into a variable form, and D5 lets that form find only a variable or a constant. |
| R-14 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","Invariants"],"Each call that resolves without this change resolves to the same target with it."] | fixed | 28a4156d0053c68fb4cb1265b4ab3a83ad3d23bf | 1 |  |  | The design treats the new forms as receivers only, but exprType also types call arguments and resolveCall fills them. A Java call `sink.add(h.counter)` that targets the overload set today then targets one overload, against I2. |
| R-15 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["design.md","D2: Where pass 1 reads the type"],"Each result that is a deferred type gives no type. So a call as the initializer records nothing."] | fixed | 28a4156d0053c68fb4cb1265b4ab3a83ad3d23bf | 1 |  |  | D2 drops only deferred results of exprType, but exprType also types literals, type assertions and TypeScript `as` expressions, so `var n = 5` records `int` where the requirement wants no type. |
| R-16 | 1 | 1 | should-fix | in-change | unmet-requirement | ["artifact",["design.md","D3: Fields of a Go struct with no name"],"The table `extractor.fields` and its keys for a struct with no name stay."] | fixed | 28a4156d0053c68fb4cb1265b4ab3a83ad3d23bf | 1 |  | severity? blocker 0.67 | pap-9: The fields table has no key for a struct with no name at head: the fix of #476 that adds it is not on the branch. A chain `d.mu.versions.Inc(1)` in the file of DB then keeps the struct text as its type and stays unresolved.; pfi-2: D3 and D4 build on the unmerged #476 walk of Go structs with no name (namelessStructType, recursive structFieldsOf), but Reuse does not name it and no task or migration step orders #476 first. |
| R-17 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","Not covered"],"the local wins, and the call stays unresolved, as today."] | fixed | 28a4156d0053c68fb4cb1265b4ab3a83ad3d23bf | 1 |  |  | The design says that a local always wins over a variable of the module, but bodyEnv does not record every local. A destructured TypeScript name and a named Go result are in no environment, so the new fallback gives their calls the type of the module variable. |
| R-18 | 1 | 1 | should-fix | in-change | wrong-behaviour | ["artifact",["design.md","D6: Each node that the fill reads gives a references edge"],"pass 2 writes one references edge from the caller to the node."] | fixed | 28a4156d0053c68fb4cb1265b4ab3a83ad3d23bf | 1 |  |  | D6 does not give its references edge the access role that each existing caller-to-data-symbol read edge carries, so the node detail's accessed-by list would omit these readers. |
| R-19 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","D5: The fill in pass 2"],"With no such member, Go walks the embedded structs with `WalkSupertypes`"] | fixed | 28a4156d0053c68fb4cb1265b4ab3a83ad3d23bf | 1 |  |  | D5's supertype walk for a Go promoted field is the walk in membersOf with the opposite member filter; the filter is the parameter. |
| R-20 | 1 | 1 | suggestion | in-change |  | ["artifact",["design.md","D2: Where pass 1 reads the type"],"Each result that is a deferred type gives no type."] | fixed | 28a4156d0053c68fb4cb1265b4ab3a83ad3d23bf | 1 |  |  | D2 reads a TypeScript field type as annotation, else initializer, which fieldsOf (and bodyEnv for locals) already does; they differ only in whether a deferred result is kept. |

## Reviewed files

| path | content | patch |
|---|---|---|
| openspec/changes/receiver-types-from-declarations/.openspec.yaml | b2d6bb609cd497ade6a5905c78461f642d775c79 |  |
| openspec/changes/receiver-types-from-declarations/clarify.md | 039e737027de263d2abbab5a8e60f5f3ab4224cc |  |
| openspec/changes/receiver-types-from-declarations/design.md | 39bf445d21425b98eb7dbd4bba5229803b06aa20 |  |
| openspec/changes/receiver-types-from-declarations/explore.md | 90ecf6693af14d7f58fca3112df2fe728b982ff3 |  |
| openspec/changes/receiver-types-from-declarations/proposal.md | 55e7cf4bc7d64586b75e83e47360fdfe9732be9e |  |
| openspec/changes/receiver-types-from-declarations/specs/graph-index/spec.md | 2121caa7b44850a2c9f04a68f8ec7536bf1fc386 |  |
| openspec/changes/receiver-types-from-declarations/tasks.md | sha256:757806fef6871e8b58d9ee0099a761269d8cf92586239726a221ef81c03aa9cb |  |
