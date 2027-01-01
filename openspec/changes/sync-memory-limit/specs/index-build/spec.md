# Spec Delta

## ADDED Requirements

### Requirement: A full index and a sync run with a low collector target

WHILE at least one full index or sync runs in a process, and the environment variable `GOGC` is not set or is empty, the target of the garbage collector of the process SHALL be 25 %. WHEN the last of them ends, with or without an error, the target SHALL be the value from before the first of them started.

#### Scenario: A full index

- **WHEN** a full index runs in a process with a target of 100 %
- **THEN** the target is 25 % during the run and 100 % after it

#### Scenario: A sync

- **WHEN** a sync runs in a process with a target of 100 %
- **THEN** the target is 25 % during the run and 100 % after it

#### Scenario: A run that fails

- **WHEN** a full index or a sync ends with an error
- **THEN** the target is the value from before the run

#### Scenario: Two runs that overlap

- **WHEN** a second run starts during a first one, and the first one ends before the second
- **THEN** the target stays at 25 % until the second one ends, and is then the value from before the first one started

### Requirement: The collector target of the user stays

WHERE the environment variable `GOGC` is set and is not empty, a full index and a sync SHALL NOT change the target of the garbage collector.

#### Scenario: A higher target

- **WHEN** a full index or a sync runs with `GOGC=200`
- **THEN** the target is 200 % during the run

#### Scenario: A collector that is off

- **WHEN** a full index or a sync runs with `GOGC=off`
- **THEN** the collector stays off during the run
