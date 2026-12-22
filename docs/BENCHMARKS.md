# Benchmarks

This document publishes codegraph-go's own absolute performance figures —
indexing throughput, query latency, peak RSS, and cold start — and
describes the CI regression gate that protects against silently getting
slower or heavier over time.

## 1. Methodology

### What is measured

Four metrics, per `internal/bench.Metrics`:

| Metric | What it measures | How |
|---|---|---|
| Indexing throughput | files/s and bytes/s on a **from-scratch** `index --force` | Self-measured file/byte count of the corpus, divided by wall-clock duration of the `index --force` run |
| Query latency | median wall-clock time of a single `search --full <term>` invocation | A fixed, real symbol name confirmed present in the corpus at the pinned commit (never an arbitrary string that may or may not match) |
| Peak RSS | peak resident set size of the **`index --force`** subprocess | OS-level, external measurement — see below |
| Cold start | median wall-clock time of `--version` | A trivial subcommand that still exercises full binary/process startup cost |

### median-of-5

Every measured command is run **5 times** (`medianRuns` in
`tools/bench/runner/main.go`), and each metric's median is reported
independently over its own sorted sample — not "the run whose total
duration happened to be the median," but the median duration and the
median peak RSS computed separately. This is this project's own choice to
damp run-to-run OS noise (disk cache state, GC pause timing, scheduler
jitter) without needing a large sample size.

### Peak RSS is measured at the OS level, not in-process

Peak RSS is read via `bench.PeakRSSBytes(cmd.ProcessState)` — i.e.
`getrusage`'s `ru_maxrss`, exposed through Go's `os.ProcessState`, on the
**completed child process** — never via the runner's own in-process
`runtime.MemStats`.

An in-process `runtime.MemStats` reading measures the harness's own Go
runtime rather than the subprocess actually doing the work, and it would
not survive a future change to how the runner invokes the binary
(in-process call vs. subprocess). An externally observed `rusage` figure,
taken from the parent `runner` process's point of view via the OS's own
process-accounting API, is the only peak-RSS number that stays comparable
across runs and machines — which is exactly what makes it usable as a
first-class, externally-observable CI metric for the regression gate
(INDX-06).

### Pinned real repos

Two real, publicly-available repos, each pinned by full 40-character
commit SHA (`CommitSHA` in `tools/bench/realcorpus/manifest.go`) — never a
branch or tag alone — so a published number stays reproducible run-to-run
and machine-to-machine:

| Name | Source | Commit SHA | Selection | Why this repo |
|---|---|---|---|---|
| `weft-go` | `github.com/seanb4t/weft` | `f89ae3ea4e4c37509f7302fd4e37986212a72079` | entire repo (~84 files, mostly Go) | Compact, already-pinned corpus (reused from `testdata/golden`'s Phase-3 oracle) |
| `cockroachdb-pebble` | `github.com/cockroachdb/pebble` | `dbdc1acb859689dc4237b40ef8fcdbb877526a84` (`v2.1.6`) | entire repo | A real, substantially larger Go codebase — also this project's own storage dependency — chosen to exercise scale beyond `weft-go`'s compact size |

Each entry also carries a fixed query-latency probe term (a real symbol
confirmed present at that pinned commit — see `manifest.go` for the exact
terms) and a `License`/`SelectionRule` field.

### Regenerating the numbers

```sh
go run ./tools/bench/runner -mode publish
```

This builds a fresh Go `codegraph` binary, resolves (or shallow-clones, at
exactly the pinned commit — never `HEAD`) each of the two repos above, and
measures the freshly-built Go binary over each, printing a JSON array of
`bench.Metrics` to stdout. `.github/workflows/bench.yml`'s `publish` job
(dispatched with `-f job=publish`, or run automatically on the weekly
`schedule` — never on `pull_request`/`push`) runs this exact mode and
publishes the raw output as both a job-summary table and a downloadable
artifact.

## 2. Absolute numbers

**These figures are old.** They come from one local run at the commit and
date below. Later releases changed the indexer, so the figures do not
describe the current release. To measure again, run the `publish` job (§1,
"Regenerating the numbers").

**Provenance.** Measured at commit `e771e67858624d865d52f81a1852977b6211534b`
on 2026-08-16. `goos=darwin`, `goarch=arm64`, `runner`: unset — local
measurement, `scratch_fs`: unset, `median_of_trials=1` for both records.
Corpus pins measured: `weft-go` at `CommitSHA`
`f89ae3ea4e4c37509f7302fd4e37986212a72079`; `cockroachdb-pebble` at
`CommitSHA` `dbdc1acb859689dc4237b40ef8fcdbb877526a84`.

**Locally measured, unpinned runner.** This run took the local fallback
path (the source branch was not pushed to a remote at measurement time, so
the pinned CI `publish` job could not be dispatched — see §1
"Regenerating the numbers" for that job). These figures are reproducible
only against a comparable host, not machine-to-machine like the pinned CI
profile's numbers would be. Host conditions: macOS 27.0 (build 26A5406e),
CPU Apple M4 Max, 16 cores, 64 GiB memory, running on battery power (67%
charge, discharging) rather than AC.

Rows below are generated mechanically by
`go run ./tools/bench/publishcheck -file <capture> -emit-rows`, never
hand-typed:

| Repo | Files/s | Bytes/s | Query latency (median, ms) | Peak RSS (bytes) | Cold start (ms) |
|---|---|---|---|---|---|
| cockroachdb-pebble | 2349.4 | 37021648.3 | 55.141 | 172359680 | 7.723 |
| weft-go | 2611.5 | 23178982.0 | 47.385 | 53182464 | 8.127 |

### The one real, committed number: the synthetic regression baseline

`tools/bench/baseline.json` — the PERF-02/INDX-06 regression baseline — is
real, committed runner output, captured at the full 120,000-file
production scale (see `tools/bench/BASELINE.md` for full provenance):

This document does not copy the values, because each rebless changes them.
Read `tools/bench/baseline.json` for the current values, and the "Status"
section of `tools/bench/BASELINE.md` for the run that recorded them.

The baseline is a from-scratch `index --force` of a deterministic,
network-free, 120,000-file synthetic corpus. `bench.yml`'s `rebless` job
records it on `ubuntu-latest`, the runner class that the regression job also
runs on. Its peak RSS is under the regression check's absolute ceiling (§3
below).

## 3. Regression gate (PERF-02, INDX-06)

`.github/workflows/bench.yml`'s `regression` job runs every night and on
manual dispatch. It runs `task bench:regression`, which calls the runner:

```sh
go run ./tools/bench/runner -mode regression \
  -baseline tools/bench/baseline.json \
  -ceiling-bytes 4294967296
```

This is **entirely offline and deterministic** — it materializes the
synthetic corpus via `tools/bench/gencorpus` (seed `42`, `120000` files by
default, matching `ProductionFileCount`, INDX-06's own 100k+ requirement)
and never clones a remote repo or touches the network. The same seed always
produces a byte-identical corpus, so the gate never flakes on corpus
variance.

`internal/bench.CheckRegression` fails the run when:

- **Throughput regresses more than `DefaultThroughputTolerance` (10%)**
  relative to the committed baseline's `files_per_sec`.
- **Peak RSS grows more than `DefaultRSSTolerance` (15%)** relative to the
  committed baseline's `peak_rss_bytes`.
- **Peak RSS exceeds the absolute ceiling** (`-ceiling-bytes`, default
  4 GiB / `4294967296` bytes) — checked **independently** of the relative
  15% tolerance band, so a baseline that already sits close to the ceiling
  can't mask further unbounded growth behind a large denominator (a
  baseline near 950 MB growing "only" 10% would still be well within the
  15% band, but could still be pushed over an absolute budget the relative
  check alone would never catch).

A passing run prints `regression gate passed`; a failing run exits
non-zero with the specific tolerance or ceiling that was exceeded, plus the
measured metrics, to stderr.

### Re-blessing the baseline (explicit, human-invoked only)

Only `-rebless` writes `tools/bench/baseline.json`. A normal run of the
check never changes it. Re-bless only to accept a new normal on purpose,
for example after a real, expected performance change to the indexer.

Record the new baseline with `bench.yml`'s `rebless` job (Actions → bench
→ Run workflow, `job: rebless`), not on your own machine. The job runs on
`ubuntu-latest`, the runner class of the regression job, and uploads a
`baseline-candidate` artifact. Commit that file as
`tools/bench/baseline.json` in its own PR, apart from any feature or fix,
so that a reviewer can judge the performance change alone.
`tools/bench/BASELINE.md` gives the full procedure.

The baseline and the runner must match. `CheckRegression` refuses to
compare a run whose `GOOS`/`GOARCH` differs from the baseline's. For that
reason, the check does not run on a macOS development machine. Throughput on
`ubuntu-latest` also varies from one runner to the next by more than the
10% budget. That variance is why the check runs nightly and blocks no
pull request.
