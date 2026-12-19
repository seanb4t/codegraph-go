## ADDED Requirements

### Requirement: A store that is the repository directory is refused

A command that reads or builds an index SHALL refuse a directory whose `.codegraph/store` resolves to that directory itself. The refusal SHALL be an error with the same next step as every refusal of an index: it tells the user to remove the link or point it inside that directory. The command SHALL create no file anywhere before it refuses, and the parent of the directory included, because the lock files of a store sit beside it.

#### Scenario: A store link that leads to the repository directory

- **WHEN** `<repo>/.codegraph` is a directory and `<repo>/.codegraph/store` is a link to `<repo>`
- **AND** `codegraph status`, `codegraph callers`, `codegraph sync`, `codegraph index --force`, `codegraph init`, `codegraph daemon start` or `codegraph serve --mcp` runs in `<repo>`
- **THEN** the command exits non-zero with the refusal error, and the parent of `<repo>` holds no file that the command made
