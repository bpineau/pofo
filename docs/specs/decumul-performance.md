# FIRE Monte Carlo: performance record

What the profiler found in `pkg/decumul` and `pkg/decumul/web`, what was
changed, what was refused, and how a change is proven harmless. The design
itself is the godoc (`go doc ./pkg/decumul`, section "Performance and
determinism").

## The invariant

Determinism is a feature: on a given CPU architecture and Go version, a shared
`/view` or `-fire` URL reproduces byte for byte regardless of worker count
(`GOMAXPROCS`), and the solvers rely on common random numbers. So every
optimisation here is held to the same bits on the same architecture and Go
version, never to a tolerance:

- untouchable: the float summation order, the RNG calls and their order, and
  the seeding scheme (`seedPath`: each path's own PCG stream, its two words a
  SplitMix64 of the seed, the stream and the path index);
- free: which goroutine draws a path or runs it through the kernel, and in
  which order, since a path's draw depends on its index alone, the kernel is a
  pure function of its draw and the aggregates index their per-path figures by
  path. `TestResultsIndependentOfWorkers` holds every plan and source of the
  digests to the same bits at 1, 3 and 8 workers.

Until 2026-10 `Plan.Draw` dealt the paths to one RNG stream PER WORKER in a
fixed stride, so a draw's value was tied to its worker and every result to the
worker count. The page passes `GOMAXPROCS`, so a shared FIRE URL rendered at
four workers vs ten workers gave different figures (and a book plate had to
freeze its worker count). That was never a measured choice, only the shape the
code had, and the switch to per-path streams cost nothing
measurable: `BenchmarkSimulate` 1.09 to 0.96 ms/op, `BenchmarkSolve` 6.52 to
6.45, `BenchmarkDrawLifetime` 0.74 to 0.66, `BenchmarkSimulateBootstrap` 2.70
to 2.70, allocations unchanged (reseeding writes two words into a PCG each
worker owns; the draw now also claims chunks like the kernel, which is the
small gain). It moved every digest, as it must, and the package examples by at
most one point of ruin or one 500-step of solved spending (Monte-Carlo noise).

`TestDeterminismPlans` and `TestDeterminismSources` pin the `arm64` bits of
everything the package produces as a local regression guard (other architectures
skip the hash assertions while still running `TestResultsIndependentOfWorkers`,
and `UPDATE_DIGESTS=1 go test -run TestDeterminism ./pkg/decumul` regenerates
the hashes in one command after a Go upgrade); `TestShortcutsMatchEnsemble` pins
each shortcut below to the full computation it stands for. On a fixed
architecture and Go version, a change that moves a digest is a model change, not
an optimisation.

**Cross-architecture and Go-upgrade bounds.** Bit-exact identity does not hold
across CPU architectures (`arm64` vs `amd64`) or across Go compiler upgrades:
`arm64` contracts multiply-adds (`FMADDD`/`FMSUBD`/`FNMSUBD`) in both the
kernel (~60 instructions across `pkg/decumul`, `pkg/scenario`, `pkg/metrics`
and `pkg/decumul/web`) and Go's standard library (`math.Log`, `math.Pow`,
`math.Exp`, `math/rand/v2.(*Rand).NormFloat64`), whereas `GOAMD64=v1` emits zero
FMAs and `GOAMD64=v3` emits a different subset. Disabling FMA only inside `pofo`
still diverges via `math.Log` and costs +2.5-3 % CPU on `arm64`. Across 150 FIRE
web JSON responses (10 configs x 15 endpoints), FMA contraction introduces ~1
ULP (`~1e-16` relative) on continuous floats: 144/150 responses show zero
visible difference, and 6/150 shift by at most 0.5 px on discontinuous guardrail
thresholds or `1e-16` ABW terminal residuals.

## Proving a change harmless

Beyond the suite, a change to the engine is checked end to end: a JSON dump of
all fifteen `/api/*` endpoints over sixteen parameter sets (every return model,
monthly, ABW, both guardrails, VPW, bounded, ratchet, annuity, envelopes,
glidepath, CAPE, no panel), hashed, before and after, at `GOMAXPROCS` 1, 4 and
10; and the same at the kernel level (draws, per-path series, `Outcome`, `Fan`,
`LifeOutcome`, every `Solve` axis, `CapitalForRuin`, both sweeps, a `Draws`
without lifespans) over twenty-one plans at worker counts 1, 3 and 8. Both
were identical for every change below, also under `-race`. The harness is a
throwaway `_test.go` over the exported API, run once on a worktree of the
previous commit and once on the change.

## Where the time went (2026-09, M1 Max, 8 performance + 2 efficiency cores)

Profiling the endpoints, not the kernel benchmarks, is what showed it:

- **Allocation, not arithmetic.** Every `SimulateOn` allocated all its paths'
  series (about 1 MB at 2 000 thirty-year paths), and the solvers call it
  eighteen times a bisection: on one core, `madvise` (the heap returning pages
  to the OS and taking them back) was 55 % of `/api/sim`. The bisections, the
  ruin grids and the sweeps read only the ruin, or the ruin and the median
  terminal: `RuinProbOn`, `ruinAbove` and `ruinAndMedianOn` run the kernel
  through one reused scratch window per goroutine and keep a count.
- **A fixed stride waits for its slowest core.** Path `i` went to worker
  `i mod W`, so each barrier waited for the goroutines on the efficiency cores:
  ten cores ran the kernel 4.2 times faster than one. The drivers over drawn
  paths now hand out chunks of consecutive paths from an atomic counter
  (`forEachPath`); `Plan.Draw` kept the stride until its paths got their own
  streams (2026-10, above), and now claims chunks too.
- **A bisection step reads one bit.** `ruinAbove` stops as soon as the count
  settles `ruin > target` (enough failures, or too few paths left to reach
  it). The count does not depend on the order, so the verdict is exact; it
  saves the steps far above the crossing, about half of them.
- **Per-year figures shared by every path.** Without a `Lifetime`, a year's
  income and its present value are the same on every path; the drivers
  tabulate them once per run (`Plan.withTables`) instead of rescanning the
  cashflows each year of each path.
- **Serial aggregates.** `Outcome` and `Fan` cost more than the simulation
  they summarised (0.58 and 1.47 ms against 1.1 ms). Their per-path and
  per-year work is now spread over the cores, and the drawdown walk divides
  once per underwater episode rather than once per point (under one peak the
  deepest loss is the lowest trough, division and subtraction being monotone
  once rounded).
- **Independent work queued in series.** An endpoint's simulations (the
  strip's six models, the curves' twenty-five solves, the frontier's models,
  the sensitivity levers) now run concurrently, and the endpoints that drew
  the same paths several times (`solvemenu` up to thirteen) draw once and ask
  every question `On` them (`Plan.SolveOn`).

Totals over the sixteen parameter sets and fifteen endpoints (the sum of one
render per set), before and after, results identical:

| GOMAXPROCS | before | after | change |
|---|---|---|---|
| 1 (CPU work) | 24.0 s | 18.2 s | -24 % |
| 4 (a small server) | 8.4 s | 5.1 s | -40 % |
| 10 | 7.1 s | 2.75 s | -61 % |

Benchmarks at ten cores: `BenchmarkSolve` 11.9 to 6.6 ms/op (23.9 to 0.65
MB/op), `BenchmarkComputeParametric` (`/api/sim`) 16.1 to 6.4 ms/op,
`BenchmarkModelsStrip` 92 to 38 ms/op, `/api/curves` about 210 to 80 ms,
`BenchmarkOutcome` 0.59 to 0.26 ms/op, `BenchmarkFan` 1.47 to 0.60 ms/op.

## What was refused

- **Per-path monotonic pruning of the bisections.** If each path's ruin were
  monotone in the solved value, a step could skip the paths an earlier step
  already settled, most of the work. It is not guaranteed: the buffer target
  scales with the spending, so a higher spend carves out a larger buffer that
  can spare a path a sale at the bottom. Refused, since it would change
  results.
- **A cheaper kernel for the ruin-only drivers** (skipping `Ret10`'s `Pow`,
  stopping a path at its first failure): about 4 %, for a second contract on
  `PathResult`. Not taken.
- **Earlier findings (2026-09-10):** blocked rather than striped assignment
  inside `Draw` (nothing, and it would move the draws), an arena for the
  drawn sequences behind a `DrawInto` on `Source` (1 to 2 %, not worth the
  public API), hoisting the regime source's per-period sigma (the compiler
  already had).
- **Arena-free policy-frontier driver (`pkg/decumul`, 2026-12).** After
  filtering `PolicyFrontier` paths in place and pooling `Compounded` monthly
  scratches, `/api/policyfrontier` leaves only ~5.8 MiB/burst and sits off the
  critical path of the last updated section: adding a single-consumer public
  driver to `decumul` would not clear 3 MiB Peak RSS or 5 % end-to-end latency.
- **Contiguous backing array in `Plan.DrawContext` (2026-12).** Keeps the same
  byte volume (2000 paths x 30 floats) and would require an exported `DrawInto`
  entry point on `scenario.Source` across the `scenario`/`decumul` boundary.

## What is left

The kernel is a chain of dependent floating-point operations at about 25 ns a
path-year, with three divisions per taxed sale. Further CPU gains would need a
structure-of-arrays kernel running many paths in lockstep, which Go cannot
vectorise portably; the next large gain would be not recomputing, i.e. caching
responses per parameter set, which touches the web layer's no-stored-state
rule and is a product decision rather than an optimisation.

## Second pass: server memory footprint and FIRE tail latency (2026-12, M1 Max, Go 1.27)

Profiling `pofo -serve -offline -serve-api -serve-mcp` under a realistic
low-concurrency sequential workload (`/view`, `/firebook/{fr,en}/`, FIRE slider
bursts on five portfolios at `nPaths=2000`, and `/mcp`) at `GOMAXPROCS=2`
revealed two distinct bottlenecks: process RSS (~110 MiB on 2 cores, ~122 MiB on
10 cores) and end-to-end FIRE latency to the last updated section (~863 ms on 2
cores, ~520 ms on 10 cores).

### Memory changes (RSS and heap)

- **Precomputed dataset revision.** `datasets.Revision()` is now generated into
  `pkg/datasets/revision_gen.go` (`go generate ./pkg/datasets`,
  `TestRevisionUpToDate`), removing the runtime SHA-256 walk over the entire
  embedded dataset that faulted ~11.3 MiB into RSS on the first MCP
  `search_assets` call.
- **Shared parsed asset catalog and unpinned example titles.**
  `datasets.Catalog()` and `suggest.BundledMeta()` parse `assets.json` once per
  process (`sync.OnceValue`); `examples/portfolios` extracts the title line from
  `[]byte` before converting to `string` so example bodies are not pinned.
- **Byte-bounded LRU series memo.** `marketdata.Client.MemoMaxBytes` bounds
  `Client.memo` by approximate slice bytes with LRU eviction and TTL purge on
  write (4 MiB default when `MemoTTL > 0`; unbounded when `MemoTTL == 0` so
  stable-snapshot callers keep their exact contract). On repeated multi-portfolio
  `/view` combinations over 23 observed 10-year fund caches (plus FX and CPI),
  the cap sweep at `GOMAXPROCS=2` showed a clear elbow at 4 MiB:

  | `MemoMaxBytes` | Warm 3-view avg | Post-GC `HeapAlloc` | Peak RSS | GC count |
  |---|---|---|---|---|
  | 2 MiB | 242 ms | 3.36 MiB | 61.11 MiB | 204 |
  | **4 MiB** | **217 ms** | **4.88 MiB** | **66.28 MiB** | **170** |
  | 8 MiB | 222 ms | 5.99 MiB | 66.53 MiB | 155 |
  | 16 MiB | 222 ms | 6.00 MiB | 66.94 MiB | 153 |

  At 2 MiB a multi-portfolio `/view` evicts its own series mid-request; 4 MiB
  hits the warm latency minimum while keeping long-term retained heap bounded,
  so `-serve` sets `MemoMaxBytes = 4 << 20`.
- **Lightweight EPUB metadata cache.** `pkg/firebook` caches only the verified
  deterministic `(size, etag)` pair instead of retaining the full FR and EN EPUB
  archives in RAM (`TestEPUBDeterministic`), serving `304 Not Modified` without
  rebuilding and rebuilding bytes on download.
- **Zero-copy sorted fast path in `marketdata.ReadCSV`.** Sorted inputs (all
  bundled `simdata` and provider caches) stream directly from
  `bufio.Scanner.Bytes()` into a pre-sized `[]Point` slice via byte-level
  `YYYY-MM-DD` parsing, falling back to `[]csvRow` + stable sort only when rows
  arrive out of order (`BenchmarkReadBundledSimdata` on 14k-row `IWDASIM`:
  1.54 ms/op, 564 KB/op, 22 allocs/op).

### FIRE engine and scheduling changes (all bit-for-bit identical)

- **Dynamic admission limit.** `fire.Acquire` reads `runtime.GOMAXPROCS(0)`
  dynamically instead of sizing a static channel at init time, honoring Go 1.25+
  cgroup CPU quota updates and `-cpu` tests.
- **Early-stop bisection in `SolveOnContext`.** `Plan.ruinAboveContext` stops
  each bisection step as soon as `ruin > target` is settled and reuses already
  evaluated endpoint/midpoint ruin values, matching `SolveOnContext` bit for bit.
- **Shared draws and bounded worker pool in `/api/curves`.** `PooledBootstrap`
  now implements `scenario.Prepare` (precomputing cumulative series endpoints
  once per draw loop); `Curves` draws once at 60 years for Broad-sample and
  deduplicates prefix-identical Central draws across horizons and all nine
  capital-vs-spending solves, running all 25 solves in one `GOMAXPROCS`-bounded
  worker pool (longest horizons first) with no barrier between the two curves.
- **Arena-free summaries and in-place quantiles.** `metrics.QuantilesInPlace`
  reorders caller-owned scratch slices without cloning (`BenchmarkFan-2` allocs
  563 to 53 KB/op, -90.6 %). `Plan.SummaryOnContext` computes `RuinProb` and
  `TerminalP50` without allocating the per-path series arena (used in
  `decumul/web.Models` and `Sweep1DContext`); `Lifecycle` switched its
  mortality-free twin to `RuinProbOnContext`; `Models` and `PolicyFrontier`
  bound concurrency to `GOMAXPROCS`.
- **Annual kernel hot loop (`runPathAnnual`).** Three isolated changes, each
  held to exact SHA-256 digests (`TestDeterminismPlans`, `TestDeterminismSources`):
  1. Skip per-year `ctx.Err()` for built-in taxes on horizons <= 200 years
     (cancellation stays checked between paths every ~1-2 us in
     `forEachPathContext`, and every month in `runPathMonthly`); run
     `workers <= 1` inline in `forEachPathContext`.
  2. Hoist loop invariants (`incTable`, `hasAnnuity`, `hasLumps`,
     `hasPrimaryRule`, `marketDD`, `bufferGrowth`), skip `total/peak` division
     at new highs and unused market index tracking, and read `ret(returns, k)`
     once per year.
  3. Inlineable single-pocket `CTOFlatTax` fast path (`sellSingleCTO`), guarding
     `paid := float64(gross * eff)` so arm64 FMA contraction cannot fuse across
     the former `Tax.GrossUp` interface boundary.
- **UI stale indicators and Tier 3 chaining.** Every `/api/*`-backed section
  dims with an updating badge after a 120 ms grace period until its own fresh
  response lands; `/api/curves` now starts immediately after Tier 2 settles
  instead of waiting on a fixed 600 ms timer.

### Measured results (before `v0.4.0` vs after, M1 Max, Go 1.27)

Go micro-benchmarks (`-cpu=2`, medians of 5 runs):

| Benchmark | `v0.4.0` | After | Change |
|---|---|---|---|
| `BenchmarkRunPath-2` | 1045 ns/op | 934 ns/op | -10.6 % |
| `BenchmarkSimulate-2` | 2.14 ms/op | 1.95 ms/op | -9.0 % |
| `BenchmarkSolve-2` | 20.01 ms/op | 16.52 ms/op | -17.4 % |
| `BenchmarkSolveContext-2` (deadline ctx) | 24.42 ms/op (pre-F5) | 18.84 ms/op | -22.8 % |
| `BenchmarkOutcome-2` | 357 us, 232 KB/op | 351 us, 150 KB/op | -1.7 %, -35.2 % B |
| `BenchmarkFan-2` | 989 us, 563 KB/op | 908 us, 53 KB/op | -8.2 %, -90.6 % B |
| `BenchmarkModelsStrip-2` | 161.35 ms, 26.30 MB/op | 113.15 ms, 15.81 MB/op | -29.9 %, -39.9 % B |
| `BenchmarkCurves-2` | 380.39 ms, 15.63 MB/op | 282.92 ms, 3.88 MB/op | -25.6 %, -75.2 % B |

End-to-end `-serve` workload (`nPaths=2000`, `all-weather-dalio` cold burst):

| Metric | `v0.4.0` | After (default) | After (`GOMEMLIMIT=48MiB`) | After (`GOMEMLIMIT=32MiB`) |
|---|---|---|---|---|
| Peak RSS (2 CPUs) | 109.50 MiB | 76.39 MiB (-30.2 %) | 72.08 MiB (-34.2 %) | 64.77 MiB (-40.8 %) |
| Peak RSS (10 CPUs) | 121.97 MiB | 83.98 MiB (-31.1 %) | - | - |
| Post-GC `HeapAlloc` (2 CPUs) | 11.9 MiB | 8.2 MiB | 8.2 MiB | 8.2 MiB |
| FIRE Tier 1 (2 CPUs / 10 CPUs) | 206 ms / 55 ms | 170 ms / 42 ms | 170 ms | 167 ms |
| FIRE Tier 2 (2 CPUs / 10 CPUs) | 698 ms / 125 ms | 344 ms / 96 ms | 343 ms | 341 ms |
| FIRE `/api/curves` (2 CPUs / 10 CPUs) | 462 ms / 119 ms | 306 ms / 79 ms | 309 ms | 307 ms |
| FIRE last section (2 CPUs / 10 CPUs) | 863 ms / 520 ms | **650 ms (-24.7 %) / 175 ms (-66.3 %)** | 653 ms | 648 ms |

Concurrent bursts on a warmed server at `GOMAXPROCS=2` (all endpoints returning
HTTP 200; post-GC live `HeapAlloc` returns to 7.0-7.1 MiB in every case):

| Concurrent workload | `nPaths` | Default (Peak RSS / `HeapSys` / wall) | `GOMEMLIMIT=48MiB` (Peak RSS / `HeapSys` / wall) | `GOMEMLIMIT=32MiB` |
|---|---|---|---|---|
| FIRE page + MCP `simulate_fire` (6 models) | 2000 | 69.84 MiB / 39.5 MiB / 811 ms | 70.03 MiB / 43.4 MiB / 808 ms | - |
| Two FIRE pages (`all-weather-dalio` + `golden-butterfly`) | 2000 | 70.64 MiB / 43.4 MiB / 1214 ms | 70.00 MiB / 43.4 MiB / 1214 ms | 61.89 MiB / 31.4 MiB / 1214 ms |
| FIRE page + 2-portfolio `/view` | 2000 | 85.55 MiB / 55.5 MiB / 685 ms | 78.27 MiB / 47.5 MiB / 709 ms | - |
| FIRE page + MCP `simulate_fire` | 5000 | 86.58 MiB / 59.5 MiB / 1360 ms | 73.95 MiB / 43.5 MiB / 1361 ms | - |
| Two FIRE pages | 5000 | 92.42 MiB / 63.4 MiB / 1892 ms | 74.16 MiB / 43.4 MiB / 1905 ms | - |

At `nPaths=2000`, `fire.Acquire` caps simultaneous FIRE work to `GOMAXPROCS`
slots, so two concurrent FIRE bursts queue instead of doubling transient heap
(~70 MiB Peak RSS). Running `/view` alongside a FIRE page uses a separate
admission semaphore and lifts Peak RSS to 85.55 MiB without a limit; raising
`nPaths` to 5000 across two concurrent FIRE bursts peaks at 92.42 MiB without a
limit, whereas `GOMEMLIMIT=48MiB` caps Peak RSS at 74.16 MiB (-18.3 MiB) with
under 1 % wall-clock overhead (1905 vs 1892 ms).

### Container `GOMEMLIMIT` recommendation

On a 2-CPU container, post-GC live heap sits around 8-10 MiB (including the
4 MiB series memo cap) and non-heap RSS (binary text, runtime, goroutine stacks)
adds ~25-30 MiB. In the sweep above, `GOGC=50` cut Peak RSS to 64.47 MiB only by
doubling GC cycles (121 to 250) and adding +112 ms (+17 %) to FIRE burst latency,
whereas `GOMEMLIMIT=48MiB` and `GOMEMLIMIT=32MiB` achieved 72.08 MiB and
64.77 MiB Peak RSS with zero latency regression.

For a small 2-CPU container deployment, leave `GOGC` at its default (`100`) and
set `GOMEMLIMIT` to 65-75 % of the container memory limit (for instance
`GOMEMLIMIT=180MiB` in a 256 MiB container, or `GOMEMLIMIT=96MiB` in a 128 MiB
container): the soft limit stays inactive during normal traffic (zero steady-state
GC tax) while preventing transient heap spikes from triggering an OOM kill.

## Third pass: `/view` allocations and `Compounded` scratch reuse (2026-12, `v0.5.1`)

Re-profiling `-serve` (`GOMAXPROCS=2`) after `v0.5.0` pointed to allocation
churn in `/view` (~115 MiB per request) and in monthly-to-annual `Compounded`
resampling (~235 MiB of discarded monthly slices across the burst), plus two
remaining guards in `runPathAnnual`. All changes preserve exact bit-for-bit
parity (`TestDeterminism*`, 150/150 FIRE web views, 36/36 bundled portfolio
reports):

- **Compact cached monthly macro-regime table (`pkg/compare/regime.go`).**
  `monthQuadrants` previously re-parsed the 25k-row embedded `macropanel.csv`
  on every portfolio of every `/view` request. `loadMacroRegimes` now caches a
  dense 1-byte-per-month slice (~860 B, zero maps/pointers) via
  `sync.OnceValues` and discards the parsed panel immediately:
  `BenchmarkMonthQuadrants` 25.6 ms, 9.32 MB/op to 9.1 us, 10.9 KB/op, with
  zero increase in post-GC `HeapAlloc` (8.3 to 8.3 MiB).
- **Streaming `DivergingStack` SVG coordinates (`pkg/chart/divergingstack.go`).**
  Replaced per-point `fmt.Sprintf` + `[]string` + `strings.Join` with
  `strconv.AppendFloat` directly into `strings.Builder`:
  `BenchmarkDivergingStack` 2.52 to 1.13 ms/op (-55.3 %), 3.57 to 1.38 MB/op
  (-61.2 %), 38 800 to 714 allocs/op (-98.2 %).
- **Preallocated `survivors` and in-place `PolicyFrontier` filtering
  (`pkg/decumul/web`).** Preallocating `survivors` cut
  `BenchmarkComputeParametric-2` allocs from 4.44 to 3.87 MB/op (-12.8 %);
  filtering `e.Paths` in place via `slices.DeleteFunc` in `PolicyFrontier`
  dropped ~70 MiB of `PathResult` copies while keeping `decumul.Ensemble.SpendCV`.
- **Annual kernel drawdown and schedule/lifetime guards (`pkg/decumul/run.go`).**
  Hoisted `hasSchedule`/`hasLifetime` (preserving `netAfter` FMA pairing when
  active) and skipped `1 - total/peak` when drawdown is unread
  (`!marketDD && total < peak && (alwaysNeedDD || buffer > 0)`):
  `BenchmarkRunPath-2` 977 to 944 ns/op (-3.4 %), `BenchmarkSolve-2` 16.87 to
  16.45 ms/op (-2.5 %).
- **Dynamic `simWorkers()` (`pkg/decumul/web`).** Reads `runtime.GOMAXPROCS(0)`
  per call instead of freezing at `init()`.
- **Pooled monthly scratch inside `scenario.Compounded` (`pkg/scenario`).**
  Unexported `intoDrawer` fast path for `BlockBootstrap`, `StationaryBootstrap`
  and `HistoricalCohorts` (read-only view into prepared history) backed by a
  bounded `sync.Pool` in `Compounded`, with no public API change:
  `BenchmarkStationaryBootstrapPrepared` 3 312 to 240 B/op (-92.8 %),
  `BenchmarkSimulateBootstrap-2` 5.15 to 3.43 ms/op (-33.4 %, 7.99 to 1.85
  MB/op), `BenchmarkComputeBootstrap-2` 18.54 to 15.58 ms/op (-16.0 %, 17.18 to
  3.82 MB/op), `BenchmarkModelsStrip-2` 113.1 to 108.3 ms/op (-4.2 %, 15.81 to
  3.53 MB/op, -77.7 % B).

End-to-end `-serve` (`GOMAXPROCS=2`, no `GOMEMLIMIT`, `v0.5.0` vs `v0.5.1`):
Peak RSS 77.31 to **75.81 MiB (-1.5 MiB)**, post-GC `HeapAlloc` unchanged at
**8.3 MiB**, total `alloc_space` 1 891 to **1 553 MiB (-17.9 %)**, GC cycles
221 to **190 (-14.0 %)**, warm `/view` 136 to **89 ms (-34.6 %)** and 63 to
**46 ms (-27.0 %)**, FIRE `all-weather-dalio` last section 655 to **638 ms**
cold (627 to **614 ms** warm median) and `modern-all-weather-ucits` 675 to
**643 ms (-4.7 %)**.
