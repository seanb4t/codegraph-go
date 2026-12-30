# Spec Delta

## MODIFIED Requirements

### Requirement: Ownership and initialization relationships

Data symbols MUST retain their declaring owner and statically resolvable initializer references. A callable value stored in a variable MUST retain a binding relationship to its target. Initialization MUST NOT create a call edge unless the initializer actually invokes a callable, or holds a function whose body invokes one in a language for which the capability `graph-index` gives that call to the variable.

#### Scenario: Function value assignment
- **WHEN** a Go package declares `var daemonList = daemon.List`
- **THEN** the graph links the variable to `daemon.List` as a reference
- **AND** the assignment alone does not create a caller of `daemon.List`

#### Scenario: Initializer invokes a function
- **WHEN** a data initializer calls a statically resolved function
- **THEN** the graph records that call separately from the initializer's value references

#### Scenario: Initializer holds a function that invokes a function
- **WHEN** a Go package declares `func Other() {}` and `var hooks = map[string]func(){"o": func() { Other() }}`
- **THEN** the graph records a call edge from the variable `hooks` to `Other`

#### Scenario: A function value in an initializer that calls nothing
- **WHEN** a Go package declares `func Other() {}` and `var keep = map[string]func(){"o": Other}`
- **THEN** the variable `keep` is no caller of `Other`
