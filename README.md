# codegraph

codegraph is a pre-indexed code knowledge graph for coding agents. It is one
static binary. It needs no Node runtime and no `node_modules`, and an install
fetches nothing from the network.

A coding agent uses much of its context to find the same facts again: where a
symbol is defined, what calls it, and what a change to it breaks. `codegraph`
answers those questions from a local graph that it keeps current, so an agent
asks one question instead of running many searches.

```console
$ codegraph explore "release verification"
```

The command returns the source of the relevant symbols and the call paths
between them. It ranks them by graph relevance, not by string similarity.

---

## Supported platforms

| Platform | Architectures | Status |
|----------|---------------|--------|
| Linux | `amd64`, `arm64` | Supported |
| macOS | `amd64`, `arm64` | Supported |
| Windows | none | Not supported natively. Use WSL2. |

On Windows, run codegraph inside [WSL2](https://learn.microsoft.com/windows/wsl/install)
and install the `linux` binary for your architecture. Everything works there,
`codegraph upgrade` included, because WSL2 is Linux.

If your project is on a `/mnt/<drive>` Windows mount and not inside the WSL2
filesystem, codegraph turns the file watcher off, because recursive watching
across that mount is too slow to be reliable. Keep repositories on the WSL2
side (`~/...`, not `/mnt/c/...`), or pass `--watch` to `codegraph serve` to
turn the watcher on anyway.

## Install

### Homebrew (macOS)

```sh
brew tap seanb4t/tap && brew install codegraph
```

The cask installs the binary, the shell completions and the man pages.
[`docs/RELEASE.md`](docs/RELEASE.md#4-installing-via-homebrew-macos) covers
four things: the guarantees of the cask, a man path problem that can hide the
man pages from `man codegraph`, the `bash-completion` package that bash
completion needs, and the "untrusted tap" refusal of a first `brew install`.

Upgrade a Homebrew install with `brew upgrade codegraph`, not with
`codegraph upgrade`. On a Homebrew install, `codegraph upgrade` changes
nothing, names the brew command and exits non-zero. `codegraph upgrade --check`
prints the same pointer and exits zero.

### Release binary

Download the binary for your platform and its signature bundle from
[Releases](https://github.com/seanb4t/codegraph-go/releases/latest):

```sh
REPO=https://github.com/seanb4t/codegraph-go
TAG=$(curl -fsSLI -o /dev/null -w '%{url_effective}' "$REPO/releases/latest" | sed 's|.*/||')
OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m | sed 's/x86_64/amd64/;s/aarch64/arm64/')
FILE="codegraph_${TAG}_${OS}_${ARCH}"

curl -fLO "$REPO/releases/download/${TAG}/${FILE}"
curl -fLO "$REPO/releases/download/${TAG}/${FILE}.sigstore.json"
```

Every binary is signed. Before you run the binary, make sure that the
signature is good:

```sh
cosign verify-blob \
  --bundle "${FILE}.sigstore.json" \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  --certificate-identity-regexp \
    '^https://github\.com/seanb4t/codegraph-go/\.github/workflows/release\.ya?ml@refs/tags/v[0-9][^[:space:]]*$' \
  "${FILE}"
```

[`docs/RELEASE.md`](docs/RELEASE.md) explains this command and the other
checks: build provenance, the SBOM and macOS notarization. When cosign prints
`Verified OK`, make the file executable and move it to a directory on your
`PATH`:

```sh
chmod +x "${FILE}"
mv "${FILE}" ~/.local/bin/codegraph
```

After that, `codegraph upgrade` does the upgrades. It finds the latest
release, checks the signature against the identity that is compiled into the
binary, and replaces itself.

## Quick start

```sh
cd your-project
codegraph init                              # build the graph
codegraph explore "authentication middleware"
codegraph callers ParseToken
codegraph impact ParseToken                 # what a change to the symbol reaches
codegraph affected internal/auth/token.go   # the tests that a change to the file reaches
```

`init` indexes the repository and writes the index to `.codegraph/`. It skips
the files that `.gitignore` excludes. After that, codegraph keeps the graph
current, with an in-process watcher or with git hooks
(`codegraph githooks install`) where a watcher is not practical.

`.codegraph/` and its `store` can be symlinks, but only to a place inside
the directory that holds `.codegraph/`. If one leads outside it, commands
that read or build the index stop with an error that names the link. If the
store holds a symlink, they also stop, and the error names the link.
`index`, `sync` and the watcher do not build a store in a directory that
holds other files: they stop with an error that names that directory.

## Use it from an agent

`codegraph serve --mcp` speaks MCP over stdio. It syncs the index as files
change, unless you turn the watcher off.

```sh
codegraph install       # register with detected agents
codegraph serve --mcp   # or run it directly
```

`codegraph install` detects and configures these agents: Claude Code, Cursor,
Codex CLI, opencode, Gemini CLI, Antigravity, Hermes and Kiro.
[`docs/AGENT-CAPABILITIES.md`](docs/AGENT-CAPABILITIES.md) shows what each
agent receives at each scope: the MCP configuration, the instructions, the
skill and the hooks.

`install` writes the absolute path of the binary that runs it into the
configuration of each agent. For a binary that mise or Homebrew installed, it
writes the link that the package manager keeps across upgrades, so the
configuration still works after an upgrade. It refuses a binary that Go
deletes later: a test binary, or one that `go run` built. Build codegraph and
run `install` from the built binary. To record such a path anyway, set
`CODEGRAPH_ALLOW_EPHEMERAL_EXEC_PATH=1`. The refresh after `codegraph upgrade`
follows the same rule.

The server exposes eight tools: `codegraph_explore`, `codegraph_node`,
`codegraph_search`, `codegraph_callers`, `codegraph_callees`, `codegraph_impact`,
`codegraph_files` and `codegraph_status`. `codegraph_explore` answers most
questions in one call.

A smaller tool surface leaves more of the context of an agent for the work.
To expose fewer tools, set `CODEGRAPH_MCP_TOOLS` to the companion tools that
you want. It is a narrowing filter, not an allowlist: if you leave it unset,
you get all eight.

```sh
CODEGRAPH_MCP_TOOLS=node,status codegraph serve --mcp   # explore + node + status
CODEGRAPH_MCP_TOOLS= codegraph serve --mcp              # explore alone
```

`codegraph_explore` is always present, and the filter cannot remove it. An
empty tool list has a different cause: the repository has no index. Run
`codegraph init`, and the tools appear on the next request.

In a linked git worktree that has no index, the server makes one from the
index of the main checkout, so the answers match the files of the worktree.
`--no-worktree-index` or `CODEGRAPH_NO_WORKTREE_INDEX=1` turns this off, and
the server then uses the index of the main checkout.

## Graph UI

`codegraph ui` starts a local web server over the index of the repository and
opens it in your default browser. The UI is read-only: it never writes to the
graph. The server listens on a loopback port and runs in the foreground until
you press Ctrl-C. If you do not want it to open a browser, pass `--no-open`.
The UI can link a symbol to your editor. `--editor-url` or
`CODEGRAPH_EDITOR_URL` sets the link template.

## Commands

| Group | Commands |
|---|---|
| Query the graph | `explore` · `search` · `node` · `callers` · `callees` · `impact` · `affected` · `files` · `status` |
| Build the index | `init` · `index` · `sync` · `uninit` · `githooks` · `daemon` |
| Agents and serving | `install` · `uninstall` · `serve --mcp` · `ui` |
| Maintenance | `upgrade` · `version` · `completion` · `telemetry` |

Every command has `--help`. [`docs/CLI-REFERENCE.md`](docs/CLI-REFERENCE.md)
holds the full command and flag reference, which is generated from the command
tree of the binary. By default, output on a terminal has color and piped
output is plain, so agents and pipelines see no escape codes.

codegraph collects no telemetry. Only `codegraph upgrade` opens a network
connection, and you start that command yourself. `codegraph telemetry` prints
the full statement.

## Language support

Fourteen languages are registered, but they are not equally supported.
[`docs/LANGUAGE-CAPABILITY-MATRIX.md`](docs/LANGUAGE-CAPABILITY-MATRIX.md)
documents the differences for each language.

| Tier | Languages | Extraction | Cross-file resolution |
|---|---|---|---|
| Full | Go, Java, C#, TypeScript, TSX | full | full |
| Full extraction, no implements edges | Python, JavaScript | full | full |
| Partial | Rust, Ruby, PHP, C, C++, Swift, Kotlin | full | partial |

In `callers`, `impact` and `affected`, a call through an interface value is no
caller of an implementation. The capability matrix says what
[such a call gives in each language](docs/LANGUAGE-CAPABILITY-MATRIX.md#calls-through-an-interface-value).

## Performance

[`docs/BENCHMARKS.md`](docs/BENCHMARKS.md) describes how the project measures
four things on pinned commits of real repositories: indexing throughput, query
latency, peak memory and cold start. It also holds the measured figures. A
nightly job runs a synthetic benchmark against a committed baseline and
reports a regression, but it blocks no pull request, because throughput on the
CI runners varies too much from one run to the next.

## Supply chain

codegraph is one static binary and not a bundled runtime, so that each of
these properties can hold for the whole program:

- Every binary is signed with cosign keyless. The signing identity is the
  release workflow of this repository on a tag ref. The identity is compiled
  into the binary, so `codegraph upgrade` refuses a binary that was signed
  elsewhere.
- The macOS binaries are signed with a Developer ID and notarized by Apple.
- Each release has GitHub build provenance, made with
  `actions/attest-build-provenance` and published through the Attestations API
  of GitHub. `gh attestation verify` checks it.
- Each platform has an SPDX SBOM, published as a release asset. Releases after
  `v0.17.0` also attest each SBOM to its binary.
- `THIRD_PARTY_NOTICES.txt` holds the license text of every Go module and UI
  package in the binary. It ships in each `.zip` and as a release asset. If the
  file is stale, CI fails.
- The `linux/amd64` build is reproducible. CI builds that binary twice and
  fails on a hash difference. CI reports a difference in the `linux/arm64`
  build but does not fail on it, and it does not build the macOS binaries
  twice. [`docs/RELEASE.md`](docs/RELEASE.md#3-reproducibility-posture) gives
  the reasons.
- `govulncheck` gates every merge.

## Status

codegraph is pre-1.0. The core is in daily use, and the release pipeline is
signed and attested end to end, but the API and the CLI can still change
before 1.0. [`CHANGELOG.md`](CHANGELOG.md) lists the changes of each release,
with the breaking changes under their own heading.

## Contributing

Read [`CONTRIBUTING.md`](CONTRIBUTING.md) first. Open an issue before you open
a pull request, because every pull request must reference the issue that it
resolves.

A build from source needs a C toolchain, because tree-sitter is CGo.
[`PARSER-DECISION.md`](PARSER-DECISION.md) gives the reasons for that choice.
The build, test and lint tools are pinned in `mise.toml`, and
[mise](https://mise.jdx.dev) installs them:

```sh
mise trust && mise install
CGO_ENABLED=1 mise exec -- go build ./cmd/codegraph
mise exec -- task test
```

Read [`SECURITY.md`](SECURITY.md) before you report a security problem. Do
not open a public issue for a vulnerability.

## License

MIT. See [LICENSE](LICENSE). This project began as a Go rewrite of CodeGraph.
[NOTICE](NOTICE) holds the original copyright.
