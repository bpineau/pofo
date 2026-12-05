# FIRE and decumulation

The decumulation engine answers one question: can this capital fund this
spending, for how long, and with what chance of running out? It works in
four places: a web simulator, an HTTP/MCP API (`pkg/remote`), example
scripts and a Go library. The [book](#the-book) explains the ideas behind
every choice.

Everything is in **real** money: spending keeps its purchasing power, returns
are net of inflation, and pensions are entered in today's money. A pension
that is not fully indexed says so with its indexation drift: -0.5 %/yr is a
pension revalued at inflation minus half a point, which keeps 82 % of its
purchasing power after forty years.

## The simulator

The history badge describes coverage, not forecast confidence. A history
exactly as long as the plan contains just one full-horizon start window.
Longer records add overlapping windows, not independent retirements; drawing
more paths only reduces conditional simulation noise. The hover note reports
both the available starts and the maximum number of non-overlapping windows.
Portfolio preparation excludes months crossing a declared price or inflation
definition change, then retains the longest consecutive run. Coverage notes
report these exclusions. Library callers of `fire.BuildMonthlyPanel` supply
both kinds of change in each holding's `AssetSeries.Junctions`; the web and
remote adapters copy them from the loaded series.

```sh
./pofo -fire                                            # the simulator alone
./pofo -fire examples/portfolios/fire-decumulation-core.txt   # seeded from a portfolio
```

It opens in your browser, and every slider recomputes the plan: capital,
spending floor, cash-buffer years, expected real return and volatility, tail
thickness, horizon, pension (its amount, start year and indexation against
prices), spending rules and French taxes. Under the pension group, a "dated
flows" list takes what two sliders cannot: an inheritance or a house sale
(once, invested), a purchase (once, sold and taxed), children's studies over
a few years (a yearly expense), a rent (a yearly income with its own drift);
up to twelve rows, all carried in the page's URL. The engine runs
in Go, in parallel; the page only draws.

The page reads top to bottom as one argument:

1. the same plan under every **return model**: fat-tailed Student-t, a
   sequence stress, a broad sample of developed-market history, a lost
   decade;
2. today's **valuation** (the Shiller CAPE) and what it implies;
3. the simulated **wealth fans**, whose thin lines are single futures: click
   one to open it year by year (market return, income, what the portfolio
   paid, the sales and their tax, the buffer, the wealth);
4. the plan replayed through the **worst retirements on record** (USA 1929,
   1966 and 2000, Japan 1990);
5. ruin split by the **first decade's return**, which is where sequence risk
   lives;
6. the **spending** actually delivered, and how it was funded;
7. ruin crossed with **mortality**: at every age, the share of households
   gone, alive and broke, or alive and funded (split by wealth against the
   starting capital), one band where the two risks read side by side;
8. the **levers** that move ruin most, and the cash-buffer trade-off.

Given a portfolio file, the simulator derives its return assumptions from the
holdings' own history, reconstructed back with `SIM` and deflated by French
inflation. Three models then use it: a parametric fit, a historical bootstrap
(blocks of months resampled) and historical cohorts (every actual start
month). You can drag each holding's weight and watch ruin move.

That history is a fully invested mix of the holdings' monthly real returns,
on one unbroken stretch of complete months, starting no earlier than the
inflation series. What it cannot carry of the file is stated as a caveat on
the market pill rather than dropped in silence: a leverage read as fully
invested (no financing leg), extra fees not deducted, an optimizer's weights
replaced by the written ones, months left out. A holding that cannot be read
leaves no history at all, since the others alone are another portfolio.

The same page runs inside the web app at `/firesimulator/`
([web guide](web.md)), where each portfolio of a report links to it.

### Reading it honestly

The strip, planning curves and solver menu distinguish a verified crossing
from a search boundary. A spending result at the 15%-of-capital upper bound
is labeled as a bound; a capital target outside the 200000 to 6000000 search
interval is unavailable. These are search limits, not universal economic
limits. Web solves retain eighteen halvings and keep the old final midpoint
only when it satisfies the target; otherwise they select the feasible side.
The risk-guardrail table first searches up to 60% of capital, then extends a
saturated bracket to 101%: on its pension-free plan, withdrawing more than
initial wealth fails before any return. This prevents the final one-year
safe rate from being clipped to 60%.

Undefined metrics appear as `n/a`, including a worst-decade return without a
complete decade and an effective tax rate without gross withdrawals.

Read ruin probabilities as orders of magnitude, and compare models rather
than trusting one. The defaults were chosen to be cautious on purpose:

- a headline uses the **fixed** rule everyone means; flexible spending is an
  explicit opt-in;
- expected returns default low, and a broad-sample prior (developed markets,
  not only the United States) is one toggle away;
- a regime model clusters bad years, so a Japan-like decade can happen;
- the horizon defaults past a typical FIRE life expectancy.

Each of these was measured: switching them all to the optimistic side took
the ruin of a 4 % plan over 40 years from about 22 % to 83 %. The simulator
is a tool to explore hypotheses, not investment advice.

## From the command line, as scripts

Three [example scripts](../../examples/code/README.md) run the engine without
a browser, offline, on the bundled US 60/40 from 1954:

```sh
go run examples/code/fire.go -capital 1200000 -spend 42000 -years 40
```

```text
history: 72 real years, 1954 to 2025, 5.53 %/yr real, worst year -22.8 %

bootstrap: 5.8 % of 20000 paths ran out; median real wealth at the end 4161084, 5th percentile 0
spending at 5 % ruin: 41093 a year, 3.42 % of the capital

history: 33 start years, 0 ran out; the worst start, 1966, ended with 294154
```

`replay.go` answers a different question: what life would each withdrawal
rule have given, year by year, from a given start?

```sh
go run examples/code/replay.go -start 1966 -years 35
```

`fireholdout.go` checks the models against later realized history. For each
January origin it fits only on the preceding years, then emits JSON with the
held-out outcomes, predictive quantiles and ruin probabilities:

```sh
go run examples/code/fireholdout.go -train 20 -years 20 > /tmp/holdout.json
```

Its [protocol and measured limits](../specs/fire-holdout-validation.md)
separate retrospective model diagnostics from validated forecasts.

## From Go

Three packages share the work.

| Package | Role |
|---|---|
| `pkg/scenario` | draws real-return paths: parametric (`ParametricSource`), regime-switching (`MarkovRegime`), resampled history (`BlockBootstrap`, `StationaryBootstrap`, `PooledBootstrap`), every start date (`HistoricalCohorts`); `Deflate` turns prices and a price index into real returns |
| `pkg/decumul` | the withdrawal engine: a `Plan` over a `scenario.Source`, `Simulate` for ruin and outcomes, `Solve` for the spending or capital that meets a target, `Sweep1D`/`Sweep2D` for maps; `Draw` once and ask several questions `On` the same paths (`SimulateOn`, `RuinProbOn`, `SolveOn`), and `RuinProb` when the ruin is all you read |
| `pkg/replay` | the seven canonical withdrawal rules run over history as it happened, without randomness |

A plan, its ruin, and the spending that keeps ruin at 5 %:

```go
// from decumul.Example_fire
p := decumul.Plan{
	Capital: 1_000_000, NeedAnnual: 32_000, Years: 35,
	Tax:    decumul.CTOFlatTax{Rate: 0.314},
	Source: scenario.ParametricSource{Mu: 0.035, Sigma: 0.12, Df: 6, Periods: 35},
}
o := p.Simulate(20_000, 4, 7).Outcome() // paths, workers, seed
fmt.Printf("ruin %.0f%%, median terminal wealth %.1f M\n", o.RuinProb*100, o.TerminalP50/1e6)

spend := p.Solve(0.05, decumul.WithdrawalAxis(10_000, 100_000), 20_000, 4, 7)
fmt.Printf("5%% ruin at %.0f a year\n", math.Round(spend/500)*500)
```

```text
ruin 24%, median terminal wealth 0.5 M
5% ruin at 22000 a year
```

Rates are fractions (`0.035` is 3.5 %/yr real). `Tax` is optional; spending
rules (guardrails, a percentage of wealth, amortization) and pensions are
fields of the same `Plan`. A pension is a `Cashflow`, and its `Drift` is its
real revaluation per year from the first payment: a zero drift is a pension
indexed on prices, `-0.005` one that loses half a point a year, which on a
1 M plan spending 52 000 a year with a 24 000 pension raises ruin from 21 %
to 27 % and lowers the spending at 5 % ruin from 43 500 to 41 500 a year
(`decumul.ExampleCashflow_drift`).

For request-scoped work use `DrawContext`, `SimulateContext`,
`SimulateOnContext`, `RuinProbOnContext` and `Sweep1DContext`. Cancellation stops draws and
path steps and returns no partial result. `scenario.DrawContext` checks
built-in sources between periods; custom sources can provide their own
context-aware draw method. Otherwise an in-progress custom draw must finish
before cancellation can return.

Use `SolveWithContext` or `SolveOnContext` for a verified bounded solve.
`SolveResult.Status` is `solved`, `boundary_satisfies`, or
`target_unreachable_in_bounds`; the last has a NaN solution (JSON null).
The default amount tolerance is the greater of 10 units and 0.1% of the
feasible candidate. `SolveOptions` can set absolute/relative tolerances or
an exact halving count independently of Monte-Carlo sampling error.
`MCStandardErrorPP` is in percentage points and describes the sampled model,
not model uncertainty or a guarantee after choosing a candidate on those
same draws. Zero observed failures are not proof of zero risk. The scalar
`Solve`, `SolveOn` and `CapitalForRuin` retain their historical midpoint
semantics and cannot establish feasibility.

An axis must be monotonic and rebuild candidate-dependent rule settings.
Fixed-real capital grids include capped buffers, pension timing and nominal
gain taxes. Guyton-Klinger capital searches are not generally monotonic:
re-centering the bands does not prevent a larger initial capital from raising
the sampled failure rate. Compare adaptive plans by simulation instead of
claiming a bracketed global minimum.

`Ensemble.Outcome` reports NaN (JSON null) for every metric on an empty
ensemble and for decade metrics without a complete positive-start decade.
`Ensemble.LifeOutcome` also reports NaN on an empty ensemble, and its mean
income is undefined when no spending year was lived.
Its effective-tax rate is the median of tax divided by gross withdrawals,
over paths with positive gross withdrawals only; it is NaN if none qualify.
Median cumulative tax still includes zero-tax paths.

`SpendStats` reports NaN for conditional cut timing/duration when no path cut,
and `SpendCV` reports NaN without observations or with zero mean spending.
For a fixed-horizon household view, `Plan.HouseholdSpendBands` and
`Plan.HouseholdSpendCV` add the plan's deterministic cashflows to delivered
portfolio spending. They reuse the ensemble, include pensions in the year
they begin, and reject mortality-dependent plans whose individual incomes
cannot be recovered from the ensemble alone.

Money that arrives or leaves once is a `Lump`, not a one-year `Cashflow`:
a lump coming in is invested and compounds, a lump going out is a sale that
pays its tax, while income above a year's need is received and never
reinvested. On an 800 000 plan spending 26 000 a year, a 250 000
inheritance in year 12 takes ruin from 36 % to 12 % as a lump, and only to
33 % entered as a year of income (`decumul.ExampleLump`).

One simulated future can be read as a household would keep its accounts:
`Plan.RunLedger` runs a path and returns one `LedgerYear` per year (market
return, income, what the portfolio paid and how much of it came from the
buffer, the gross sales and their tax, the wealth at both ends), and
`Plan.DrawPath(seed, i)` replays path `i` of an ensemble alone. A fan's
samples carry their path `Index`, so the worst line of a fan opens as its own
ledger (`decumul.ExamplePlan_RunLedger`). Taxes bite nominal gains while the plan runs in
real euros: set `Inflation` (`0.02` for 2 %/yr) and every cost basis erodes
at that rate, so even a flat real path pays tax on its sales; the simulator's
Taxes group carries the same control, at 2 % by default.

### Lifetimes, couples and estates

By default a plan runs its `Years` for certain. Set `Plan.Lifetime` and the
household's lifespan is drawn inside every path instead. Ruin then counts
only while someone is alive, the estate at death becomes an output, and a
survivor can spend less:

```go
// from decumul.ExamplePlan_Simulate_lifetime
partner := decumul.Life{Age: 60}
p := decumul.Plan{
	Capital: 1_000_000, NeedAnnual: 32_000, Years: 50, PlanHorizon: 35,
	Tax:    decumul.CTOFlatTax{Rate: 0.314},
	Source: scenario.ParametricSource{Mu: 0.035, Sigma: 0.12, Df: 6, Periods: 50},
	Lifetime: &decumul.Lifetime{
		Self:          decumul.Life{Age: 60}, // FrenchMortality by default
		Partner:       &partner,
		SurvivorSpend: 0.7,
	},
}
o := p.Simulate(20_000, 4, 7).LifeOutcome()
fmt.Printf("broke while alive %.0f%%, for %.1f years on average\n", o.RuinAlive*100, o.BrokeYearsMean)
fmt.Printf("median life %.0f years, still alive at the horizon %.0f%%\n", o.MedianLifeYears, o.OutlivedPlan*100)
fmt.Printf("estate p50 %.1f M, nothing left %.0f%%\n", o.EstateP50/1e6, o.EstateZero*100)
```

```text
broke while alive 13%, for 1.2 years on average
median life 33 years, still alive at the horizon 0%
estate p50 0.7 M, nothing left 13%
```

`Years` is the simulation length and `PlanHorizon` the horizon the spending
rules plan over: the household never sees its own drawn death.

### History as it happened

`replay.Run` has no randomness: one start year, the real sequence of returns,
and the income each rule actually paid.

```go
// from replay.ExampleRun
res, err := replay.Run(replay.Setup{
	Start: 1973, Capital: 600000, Spend: 24000, Years: 40,
	Mu: 0.045, Sigma: 0.10, Df: 5, TargetRuin: 0.05, RaiseCap: 1.5,
})
if err != nil {
	panic(err)
}
fmt.Printf("%d-%d, real CAGR %.1f%%, worst year %d at %.0f%%\n",
	res.Start, res.End, res.CAGR*100, res.WorstAt, res.WorstYear*100)
for _, r := range res.Rules[:2] {
	fmt.Printf("%-10s mean %.0fk, leanest %.0fk, %d lean years, %.0fk left\n",
		r.Name, r.Mean/1000, r.Low/1000, r.LeanYears, r.Final/1000)
}
```

```text
1973-2012, real CAGR 4.7%, worst year 1974 at -23%
Fixed      mean 24k, leanest 24k, 0 lean years, 20k left
Flex -10%  mean 22k, leanest 22k, 33 lean years, 344k left
```

`go doc github.com/bpineau/pofo/pkg/decumul` holds the full design, including
the spending-rule precedence and the realism measurements above.

## The book

"Le FIRE tranquille" (French) and "The Quiet FIRE" (English) cover
decumulation from first principles: withdrawal rules, sequence risk,
resilient portfolios, cash buffers, taxes. Read it at
[pofo.zouh.org/firebook/en/](https://pofo.zouh.org/firebook/en/), in the
local web app, or as an EPUB (`pofo -export-epub the-quiet-fire.epub
-book-lang en`). Its article
[Using the FIRE simulator](https://pofo.zouh.org/firebook/en/using-the-fire-simulator)
is the page-by-page manual of the simulator.
