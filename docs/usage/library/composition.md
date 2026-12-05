# Composing series

`pkg/marketdata` provides strict, composable primitives on `*Series` and a
matching text identifier syntax (`<leaf>@<op>...`) accepted by
`Client.FetchExtended`, `Client.Load`, portfolio files, `/view`, and the
`pkg/remote` HTTP/MCP API.

Every Go primitive checks `Series.Kind` (`KindPrice`, `KindRate`,
`KindPriceIndex`), currency consistency, and definition junctions. Annual
rates, fees, and spreads are **fractions** in Go and **percent** in composite
identifier text.

## Go primitives

### Accrue a rate into a cash index

`Series.Accrue` compounds an annualized percent rate (`KindRate`) into a
base-one total-return cash index (`KindPrice`) using the rate's registered
market day-count convention (`RateDayCount`), or an explicit `DayCount`
override (synthetic):

```go
// from marketdata.ExampleSeries_Accrue
d := func(day int) time.Time { return time.Date(2024, 1, day, 0, 0, 0, 0, time.UTC) }
rate, _ := marketdata.NewSeries("^ESTR", []time.Time{d(1), d(11)}, []float64{3.6, 3.6})
cash, err := rate.Accrue()
if err != nil {
	panic(err)
}
fmt.Printf("%s %.4f\n", cash.Currency, cash.Last().Close)
```

### Currency hedging

`Series.Hedge` computes the currency-hedged return of a funded total-return
series on its own calendar: local return minus funding cash return plus target
cash return (synthetic):

```go
// from marketdata.ExampleSeries_Hedge
d := func(day int) time.Time { return time.Date(2024, 1, day, 0, 0, 0, 0, time.UTC) }
ds := []time.Time{d(1), d(2)}
usEq, _ := marketdata.NewSeries("US-EQ", ds, []float64{100, 110})
usEq.Currency = "USD"
usdCash, _ := marketdata.NewSeries("USD-CASH", ds, []float64{100, 102})
usdCash.Currency = "USD"
eurCash, _ := marketdata.NewSeries("EUR-CASH", ds, []float64{100, 101})
eurCash.Currency = "EUR"

hedged, err := usEq.Hedge(usdCash, eurCash, marketdata.AdjustmentOptions{})
if err != nil {
	panic(err)
}
fmt.Printf("%s %.2f\n", hedged.Currency, hedged.Last().Close)
```

### Constant-multiple leverage

`Series.Lever` applies a constant target exposure `k` in `[0, 5]`, financing
`(1 - k)` at `cash` and charging `LeverOptions.Spread` (a fraction per year) on
`(k - 1)` when `k > 1`. Exposure resets to `k` at **every step of `s`'s
calendar**: a daily series behaves like a daily-reset leveraged ETF, whereas a
monthly series behaves like a monthly-rebalanced levered portfolio.
Consequently, `IWDASIM@lever(2)` (daily) and `SP500-USD@lever(2)` (monthly) are
not directly comparable without resampling both to a common cadence first
(`Series.Resample`). Compose capital fees separately with `Series.LessFee`
(synthetic):

```go
// from marketdata.ExampleSeries_Lever
d := func(y int) time.Time { return time.Date(y, 1, 1, 0, 0, 0, 0, time.UTC) }
ds := []time.Time{d(2021), d(2022)}
eq, _ := marketdata.NewSeries("EQ", ds, []float64{100, 110})
eq.Currency = "EUR"
cash, _ := marketdata.NewSeries("CASH", ds, []float64{100, 102})
cash.Currency = "EUR"

lev, err := eq.Lever(cash, marketdata.LeverOptions{Multiple: 2, Spread: 0.01})
if err != nil {
	panic(err)
}
fmt.Printf("%.4f\n", lev.Last().Close)
```

### Synthetic return target

`Series.AddAnnual` compounds a fixed annual return (fraction per year) on top
of a positive level series such as a CPI (`^HICP-FR`) or cash index, producing
a base-one benchmark target (synthetic):

```go
// from marketdata.ExampleSeries_AddAnnual
d := func(y int) time.Time { return time.Date(y, 1, 1, 0, 0, 0, 0, time.UTC) }
cpi, _ := marketdata.NewSeries("^HICP-FR", []time.Time{d(2020), d(2024)}, []float64{100, 110})
target, err := cpi.AddAnnual(0.03)
if err != nil {
	panic(err)
}
fmt.Printf("%s %.4f\n", target.Currency, target.Last().Close)
```

### Relative strength ratio

`Series.Ratio` computes `(a[t]/a[0]) / (b[t]/b[0])` on the strict date
intersection of both series (no forward-fill, dimensionless):

```go
// from marketdata.ExampleSeries_Ratio
sp, err := marketdata.Bundled("SP500-USD")
if err != nil {
	panic(err)
}
bd, err := marketdata.Bundled("TREASURY-INT-USD")
if err != nil {
	panic(err)
}
r, err := sp.Ratio(bd)
if err != nil {
	panic(err)
}
fmt.Println(r.Len() > 100, r.First().Close == 1, r.Last().Close > 1)
```

## Composite identifiers

Composite identifiers chain 1 to 4 operators left to right with no nesting and
a 160-byte cap: `<leaf-id>@<op>[@<op>...]`.

```go
// from marketdata.ExampleParseComposite
expr, err := marketdata.ParseComposite("IWDASIM@hedge(EUR)@fee(0.25)")
if err != nil {
	panic(err)
}
fmt.Println("base:", expr.Base)
fmt.Println("ops:", expr.Ops[0].Kind, expr.Ops[0].Currency, expr.Ops[1].Kind, expr.Ops[1].Rate)
fmt.Println("label:", expr.DisplayName("iShares Core MSCI World"))
```

Evaluate any composite identifier through `Client.Load` or
`Client.FetchExtended`. Results are memoized in memory only and never written
to the disk quote cache:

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

### Operator reference

| Operator | Text unit / bounds | Go primitive | Notes |
|---|---|---|---|
| `@plus(<pct>)` | percent in `[-50, 50]` | `Series.AddAnnual(pct/100)` | Synthetic target; emits a warning if used as a portfolio holding |
| `@fee(<pct>)` | percent in `[0, 20]` | `Series.LessFee(pct/100)` | Nonnegative fee drag only |
| `@real(<cpi-id>)` | CPI leaf ID | `Series.Deflate(cpi, ...)` | Trims to CPI start; tolerates monthly publication tail with warning |
| `@excess(<cash-id>)` | cash index or rate leaf ID | `Series.Excess(cash, ...)` | Auto-accrues `KindRate` leaves via `Series.Accrue` |
| `@hedge(<CCY>[~from=<id>][~to=<id>])` | 3-letter ISO currency | `Series.Hedge(from, to, ...)` | Uses built-in deep cash chains when `~from`/`~to` are omitted |
| `@lever(<k>[~cash=<id>][~spread=<pct>])` | `k` in `[0, 5]`, spread `%` in `[0, 20]` | `Series.Lever(cash, ...)` | Resets exposure to `k` on each step of the base series' cadence (daily vs monthly are not directly comparable); spread charged on `(k - 1)` when `k > 1` |
| `@ratio(<other-id>)` | price leaf ID | `Series.Ratio(other)` | Strict date intersection, dimensionless |
| `@cash` / `@cash(ACT360\|ACT365\|ACT36525)` | optional day-count token | `Series.Accrue(...)` | Uses `RateDayCount` when omitted |

### Rate day-count registry

| Symbols | Currency | Day count |
|---|---|---|
| `^ESTR`, `^EONIA`, `^ECB-DFR`, `^ECB-MRO`, `^EURIBOR3M` | `EUR` | `ACT/360` |
| `^SOFR`, `^FEDFUNDS`, `^FED-TARGET`, `^IRX`, `TBILL-3M` | `USD` | `ACT/360` |

### Default deep cash chains

When `@hedge` or `@lever` omits explicit cash legs, `Client` builds a deep
offline-capable cash index for four currencies and returns an explicit error
for any other currency (never fabricating 0 % cash):

| Currency | Chain | Coverage |
|---|---|---|
| `USD` | `^IRX` (when cached/reachable) extended by `TBILL-3M` (`ACT/360`) | 1934-01 onward |
| `EUR` | `EURCASH-EUR` extended by `DECASH-EUR` | 1959-12 onward |
| `GBP` | `GBCASH-GBP` | 1977-12 onward |
| `JPY` | `JPCASH-JPY` | 1985-06 onward |
