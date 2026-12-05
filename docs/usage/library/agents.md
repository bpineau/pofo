# Using pofo from AI agents

`pofo` serves AI agents in two ways:

1. **Structured MCP / JSON tools (`pkg/remote`)** -- eight read-only operations
   over HTTP (`/mcp`, `/api/v1/`) or local stdio (`pofo -mcp-stdio -offline`),
   plus typed Go invocation via `remote.Call`.
2. **Direct Go library (`pkg/*`)** -- deterministic, offline-capable analysis
   with explicit errors, shared read-only cached series (call `Series.Clone`
   before mutating `Points` elements in place), and high-level entry points.

## Safe defaults for agent code

- **Offline first:** start from `marketdata.NewOfflineClient("")` (embedded
  bundle and snapshots only) or `marketdata.NewOfflineClient(marketdata.DefaultCacheDir())`
  (cache plus bundle). Never read cache JSON files directly.
- **Treat loaded `Points` as read-only:** `Client.Fetch`, `FetchExtended`,
  `Load` and `Bundled` return series whose `Points` slice must not be mutated
  in place (memoized reads share clipped backing arrays). Call
  `Series.Clone()` before editing elements in place.
- **Discover IDs before querying:** call `marketdata.SearchCatalog` for catalog
  funds/indices and `marketdata.DescribeBundled` for bundled references, rates,
  inflation indices and SIM reconstructions.
- **Distinguish prices from rates:** `Series.Kind` (`KindPrice`, `KindRate`,
  `KindPriceIndex`) travels with the series across `WithSymbol` and CSV
  exports; `Series.Stats` and `Series.Returns` reject rate levels and
  definition junctions. Convert a rate with `marketdata.CashIndex` and an
  explicit `DayCount`.
- **Use strict boundaries:** `portfolio.Build` and `analyze.Portfolio` reject
  mixed currencies by default (opt out only with `AllowMixedCurrency: true`);
  pass `analyze.Options.Simulation` to control rebalancing and execution costs;
  context-aware `decumul` drivers (`DrawContext`, `SimulateOnContext`,
  `SolveWithContext`) run `Plan.Validate()` automatically.
- **Unified Go units:** weights, returns, annual fees (`Line.Fees`,
  `EnvelopeFees`, `BorrowSpread`, `Client.Fees`, `Series.LessFee`,
  `datasets.Asset.Fees`) and `RiskFree` are all fractions in Go; `MaxDrawdown`
  is always negative in `[-1, 0]` (including `optimize.Limits.MaxDrawdown`).
  Percentages appear only in text portfolio files and JSON `*_pct` fields.
- **Surface `Warnings` and `NaN`:** never treat `NaN` (JSON `null`) as zero,
  and always report `Warnings` alongside numbers.

## Discover IDs and split panels cleanly

```go
// from marketdata.ExampleSearchCatalog
hits := marketdata.SearchCatalog(marketdata.CatalogQuery{Query: "IWDA"})
fmt.Println(hits[0].ID, hits[0].Currency)
```

```go
// from marketdata.ExamplePanel_Split
sp, err := marketdata.Bundled("SP500-USD")
if err != nil {
	panic(err)
}
tr, err := marketdata.Bundled("TREASURY-INT-USD")
if err != nil {
	panic(err)
}
p, err := marketdata.NewPanel(marketdata.Monthly, sp, tr)
if err != nil {
	panic(err)
}
train, test := p.Split(time.Date(2015, 12, 31, 0, 0, 0, 0, time.UTC))
fmt.Println(train.Len() > 0, test.Len() > 0, train.Len()+test.Len() == p.Len())
```

## One-call portfolio optimization with train/test split

```go
// from analyze.ExampleOptimizePortfolio
client := marketdata.NewOfflineClient("")
spec, err := portfolio.NewSpec("60/40",
	portfolio.Line{ID: "SP500-USD", Weight: 0.6},
	portfolio.Line{ID: "TREASURY-INT-USD", Weight: 0.4},
)
if err != nil {
	panic(err)
}
st, err := analyze.OptimizePortfolio(context.Background(), client, spec, analyze.OptimizeOptions{
	Frequency: marketdata.Monthly,
	Optimize:  optimize.Spec{Objective: optimize.MinVolatility},
	TrainEnd:  time.Date(2015, 12, 31, 0, 0, 0, 0, time.UTC),
})
if err != nil {
	panic(err)
}
fmt.Println(st.Fit.Feasible, st.OutOfSample != nil, len(st.Fit.Weights))
```

## Rolling walk-forward evaluation and drift-band simulation

```go
// from optimize.ExampleWalkForward
sp, err := marketdata.Bundled("SP500-USD")
if err != nil {
	panic(err)
}
tr, err := marketdata.Bundled("TREASURY-INT-USD")
if err != nil {
	panic(err)
}
p, err := marketdata.NewPanel(marketdata.Monthly, sp, tr)
if err != nil {
	panic(err)
}
wf, err := optimize.WalkForward(p.R, p.PeriodsPerYear(), optimize.Spec{
	Objective:  optimize.MinVolatility,
	LedoitWolf: true,
}, 60, 12)
if err != nil {
	panic(err)
}
fmt.Println(len(wf.Steps) > 10, wf.OutOfSample.Volatility > 0)
```

```go
// from portfolio.ExampleSimulateWith_driftBand
sp, err := marketdata.Bundled("SP500-USD")
if err != nil {
	panic(err)
}
bd, err := marketdata.Bundled("TREASURY-INT-USD")
if err != nil {
	panic(err)
}
p := &portfolio.Portfolio{
	Name: "60/40",
	Assets: []portfolio.Asset{
		{ID: "SP500-USD", Symbol: sp.Symbol, Weight: 0.6, Series: sp},
		{ID: "TREASURY-INT-USD", Symbol: bd.Symbol, Weight: 0.4, Series: bd},
	},
}
res, err := portfolio.SimulateWith(p, portfolio.SimOptions{DriftBand: 0.05})
if err != nil {
	panic(err)
}
fmt.Println(len(res.Dates) > 100, res.Index[len(res.Index)-1] > 100)
```

For scheduled weight transitions (such as a retirement glidepath), supply
`SimOptions.TargetWeights` alongside a rebalancing trigger:

```go
// from portfolio.ExampleSimulateWith_glidepath
sp, err := marketdata.Bundled("SP500-USD")
if err != nil {
	panic(err)
}
bd, err := marketdata.Bundled("TREASURY-INT-USD")
if err != nil {
	panic(err)
}
p := &portfolio.Portfolio{
	Name: "glidepath",
	Assets: []portfolio.Asset{
		{ID: "SP500-USD", Symbol: sp.Symbol, Weight: 0.8, Series: sp},
		{ID: "TREASURY-INT-USD", Symbol: bd.Symbol, Weight: 0.2, Series: bd},
	},
}
startYear, endYear := 1990.0, 2020.0
res, err := portfolio.SimulateWith(p, portfolio.SimOptions{
	RebalancePeriod: portfolio.Yearly,
	TargetWeights: func(st portfolio.RebalanceState) ([]float64, error) {
		t := (float64(st.Date.Year()) - startYear) / (endYear - startYear)
		if t < 0 {
			t = 0
		} else if t > 1 {
			t = 1
		}
		eq := 0.8 - 0.3*t // linear glidepath from 80/20 to 50/50
		return []float64{eq, 1 - eq}, nil
	},
})
if err != nil {
	panic(err)
}
fmt.Println(len(res.Dates) > 100, res.Index[len(res.Index)-1] > 100)
```

## Validate FIRE plans before simulating

```go
// from decumul.ExamplePlan_Validate
plan := decumul.Plan{
	Capital:    1_000_000,
	NeedAnnual: 35_000,
	Years:      30,
	Source:     scenario.ParametricSource{Mu: 0.04, Sigma: 0.12, Df: 5, Periods: 30},
}
fmt.Println(plan.Validate() == nil)
```

## Compose derived series in one identifier

Pass composite identifiers (`<leaf>@<op>...`, max 4 ops, percent in text) to
`Client.Load`, `Client.FetchExtended`, portfolio files, `/view`, or MCP tools
such as `analyze_assets` and `compare_pair`. See
[Composition](composition.md) for the full grammar, day-count registry, and
default cash chains:

```go
// from marketdata.ExampleClient_Load_composite
c := marketdata.NewClient("")
c.Offline = true
from := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
to := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)

s, err := c.Load(context.Background(), "EURCASH-EUR@plus(3)", marketdata.FetchOptions{
	From: from,
	To:   to,
})
if err != nil {
	panic(err)
}
fmt.Printf("symbol=%s currency=%s source=%s base=%.2f\n", s.Symbol, s.Currency, s.Source, s.First().Close)
```

## MCP stdio setup

Point any local MCP client at the binary with `-mcp-stdio` (add `-offline` to
prohibit all network calls):

```sh
./pofo -mcp-stdio -offline
```

See [API and MCP](remote.md) for the full list of eight tools, units and limits.
