# Security Policy

## Reporting a vulnerability

**Please do not open a public issue for a security vulnerability.**

Report privately via GitHub's
[Security Advisories](https://github.com/seanb4t/codegraph-go/security/advisories/new)
form, which creates a channel visible only to maintainers.

Please include: what an attacker can do, how to reproduce it, the affected
version (`codegraph version`), and your platform. A proof of concept helps but
is not required to report.

This is a small project without a funded security team. You should expect an
acknowledgement within a week, and an honest estimate rather than a guaranteed
fix window. If a report is judged not to be a vulnerability, you'll get the
reasoning, not silence.

## Supported versions

Pre-1.0, only the **latest release** receives fixes. There are no maintained
release branches. Fixes ship as the next tagged release.

## Verifying what you run

Every release binary is signed with cosign keyless signing, and the signing
identity is compiled into the binary itself. Verification instructions are in
[`docs/RELEASE.md`](docs/RELEASE.md); the short version:

```sh
cosign verify-blob \
  --bundle codegraph_<tag>_<goos>_<goarch>.sigstore.json \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  --certificate-identity-regexp \
    '^https://github\.com/seanb4t/codegraph-go/\.github/workflows/release\.ya?ml@refs/tags/v[0-9][^[:space:]]*$' \
  codegraph_<tag>_<goos>_<goarch>
```

The identity regex is anchored at both ends and scoped to one workflow file and
a tag-triggered ref. That is deliberate: an unanchored or prefix-only pattern
would accept a signature produced by *any* workflow in this repository,
including ones running against untrusted pull-request code.

Build provenance is attested by GitHub's first-party attestor
(`actions/attest-build-provenance`) over every published binary and `.zip`
archive, published through GitHub's Attestations API, and is verifiable with
`gh attestation verify <asset> -R seanb4t/codegraph-go`. Add
`--signer-workflow seanb4t/codegraph-go/.github/workflows/release.yml` and
`--source-ref refs/tags/<tag>` to pin the check to the release workflow and
to one release. `docs/RELEASE.md` has the full commands.

The release workflow also attests the SBOM of each binary with
`actions/attest`. Releases after `v0.17.0` have this attestation. To verify
it, add `--predicate-type https://spdx.dev/Document/v2.3` to the same command
and name a raw binary.

The release job runs on a macOS runner that [Namespace](https://namespace.so)
manages, not on a GitHub-hosted runner. The provenance therefore records
`runnerEnvironment: self-hosted`, and `gh attestation verify` with
`--deny-self-hosted-runners` rejects these artifacts. The darwin binaries must
build on a macOS host, and that runner class supplies it.

**If verification fails, do not run the binary.** Report it through the channel
above — a signature that doesn't verify is itself a security report.

## Repository controls

These GitHub controls are on for this repository:

- Private vulnerability reporting, which the report form above uses.
- Secret scanning with push protection.
- Dependabot alerts for the Go modules, the `web/` packages and the workflow
  actions. Dependabot opens no pull requests here. Renovate opens the
  dependency pull requests. It merges minor, patch, digest and security updates
  itself when every check is green, and the maintainer reviews and merges the
  others.
- CodeQL code scanning in the default setup, for Go, TypeScript, Python and
  the workflow files.

Every workflow action is pinned to a commit SHA, and `zizmor` and `actionlint`
gate each change to a workflow.

## Threat model

What this project defends against:

- **Tampered release artifacts.** Signature verification is enforced by
  `codegraph upgrade` against a compiled-in identity, not a configurable one.
- **A malicious release built from elsewhere.** The SAN pattern binds signatures
  to this repository's release workflow at a tag ref.
- **Dependency vulnerabilities — two scanners, two disjoint trees, neither
  covers the other.** `govulncheck` gates every merge against the Go
  dependency graph; it is call-graph aware, so it flags reachable
  vulnerabilities rather than every CVE in the tree. `pnpm audit` (BLD-06)
  separately gates every merge against the JavaScript dependency tree
  declared in `web/pnpm-lock.yaml` — a tree `govulncheck` cannot see at all,
  just as `pnpm audit` cannot see anything in the Go module graph. Neither
  scanner is a superset of the other, and together they still do not cover
  everything: `pnpm audit` only sees dependencies resolved through
  `pnpm-lock.yaml`. Component source vendored directly into the repository
  (for example, a `shadcn-svelte add`-style copy-in) does not appear in that
  lockfile at all and is invisible to this scan — see the vendored-component
  gap noted below.
  `govulncheck` blocks merges on the main module graph only; the Go build
  tools pinned in `mise.toml` are scanned separately by the advisory
  `tool-vuln` job in `ci.yml`, which reports findings and never fails the
  build.

- **A repository that links an agent file to a file outside the project.** A
  repository can commit `AGENTS.md` or `.mcp.json` as a symlink to another
  file of yours. `codegraph install --location local` resolves each agent
  file that it edits. If the real location is outside the directory the
  command runs in, the install refuses that file, names both paths, and
  writes nothing to it. An uninstall leaves such a file as it is and adds a
  note. A symlink loop is an error.

What it does **not** defend against, stated plainly:

- **Malicious source code in a repository you index.** `codegraph` parses code;
  it does not execute it. But tree-sitter grammars include hand-written C
  scanners, and a memory-safety bug in one could in principle be reached by a
  crafted input file. Parsing runs in-process, so there is no sandbox boundary.
  Do not point `codegraph` at code you would not open in an editor.
- **A compromised GitHub account or Actions environment.** Signing identity is
  derived from the workflow; an attacker with commit access to the release
  workflow could produce validly-signed artifacts.
- **A compromised build runner.** The release job builds, signs and attests on
  a runner that Namespace operates. Someone who controls that runner during a
  release can change the binaries before they are signed. The reproducibility
  check in CI and the post-release verification job do not close this gap.
- **The graph as a confidentiality boundary.** `.codegraph/` contains source
  excerpts from the indexed repository, in plaintext. It inherits the
  filesystem's permissions and nothing more. Do not commit it, and do not treat
  it as safe to share when the source is not.
- **Files that `codegraph` owns, under a linked project directory.** The rule
  for a local install covers the agent files that `codegraph` edits in place
  and shares with you. It does not cover the files whose whole content
  `codegraph` writes: guard scripts, the skill package and the install
  manifest. If a project directory such as `.claude` is a symlink to an
  outside directory, a local install still writes those files there.
- **A link that changes during the command.** The install resolves a path
  and then writes. A process that replaces a link between those two steps
  can move the write. That needs write access to your directory while the
  command runs.
- **MCP transport security.** `serve --mcp` speaks stdio to a local client and
  performs no authentication, by design. Do not expose it over a network.
- **Registry-vendored UI component source bypassing `pnpm audit`.** Component
  source copied directly into the repository by a generator (for example,
  `shadcn-svelte add`) is not a `pnpm-lock.yaml` dependency and is invisible
  to the JS vulnerability scan — a structural gap, not an oversight. The gap
  is live: the graph UI ships vendored components under
  `web/src/lib/components/ui/`. One partial control exists. The scheduled
  `components-drift` workflow regenerates the components with the pinned
  generator and compares them with the committed source. It does not block a
  pull request, and it does not scan the components for known
  vulnerabilities.
- **Bidirectional-text tricks in terminal output.** Styled output, path
  messages and the `uninit` and `index` prompts escape bidi overrides and
  isolates (U+202E, U+2066 to U+2069) and other invisible format characters as
  `<U+XXXX>` (`sanitizeControl` and `SanitizeDisplay` in
  `internal/cli/present/sanitize.go`). Styled output covers repository text
  and store-derived labels. A crafted file cannot make a printed path, symbol
  or snippet display out of order (Trojan Source) without a visible mark. The
  sanitizers also stop terminal escape injection in those places. The plain
  query renderers (`files`, `search`, `node`, `explore`, `callers` and the
  like) still print repository text unsanitized, so under `--color=never` or
  `NO_COLOR` both attacks work against a terminal reader. Two other places
  still print paths unsanitized: the error text that `main.go` prints and the
  worktree path lines of `serve`. The `daemon start` error text from
  `internal/daemon` is a third. All of these are tracked in #392.
- **Codex hook trust covers the command, not the script.** Codex records trust
  for the hook command that `codegraph install` registers, and that command
  stays byte-stable across upgrades. If the guard script it runs changes,
  Codex does not ask for trust again.
- **An unfixable advisory in release tooling.** GoReleaser's binary has a
  reachable match for GO-2026-5932 in the unmaintained
  `golang.org/x/crypto/openpgp`, which has no fix. It is in build tooling,
  not in the `codegraph` binary. The advisory `tool-vuln` job reports it on
  every run.

## Scope

In scope: signature or provenance verification that can be bypassed; path
traversal or arbitrary write via indexing, migration, or the MCP surface;
privilege escalation through the installer or git hooks; anything letting a
crafted repository achieve code execution.

Out of scope: vulnerabilities requiring an already-compromised machine or
account; denial of service from deliberately pathological inputs on a local tool
you invoked yourself; findings in dependencies with no reachable call path from
this codebase (`govulncheck` is the arbiter).
