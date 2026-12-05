package marketdata_test

import (
	"context"
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/bpineau/pofo/pkg/marketdata"
)

func TestRateDayCountAndCurrencyRegistry(t *testing.T) {
	for _, sym := range []string{"^ESTR", "^EONIA", "^ECB-DFR", "^ECB-MRO", "^EURIBOR3M"} {
		dc, ok := marketdata.RateDayCount(sym)
		if !ok || dc != marketdata.Actual360 {
			t.Errorf("RateDayCount(%q) = (%q, %v), want (ACT/360, true)", sym, dc, ok)
		}
		if got := marketdata.RateCurrency(sym); got != "EUR" {
			t.Errorf("RateCurrency(%q) = %q, want EUR", sym, got)
		}
	}
	for _, sym := range []string{"^SOFR", "^FEDFUNDS", "^FED-TARGET", "^IRX", "TBILL-3M"} {
		dc, ok := marketdata.RateDayCount(sym)
		if !ok || dc != marketdata.Actual360 {
			t.Errorf("RateDayCount(%q) = (%q, %v), want (ACT/360, true)", sym, dc, ok)
		}
		if got := marketdata.RateCurrency(sym); got != "USD" {
			t.Errorf("RateCurrency(%q) = %q, want USD", sym, got)
		}
	}
	if _, ok := marketdata.RateDayCount("SP500-USD"); ok {
		t.Error("RateDayCount(SP500-USD) should be false")
	}
}

func TestSeriesAccrueAndKindGuards(t *testing.T) {
	d := func(day int) time.Time { return time.Date(2024, 1, day, 0, 0, 0, 0, time.UTC) }
	rate, err := marketdata.NewSeries("^ESTR", []time.Time{d(1), d(11), d(21)}, []float64{3.6, 3.6, 3.6})
	if err != nil {
		t.Fatal(err)
	}
	cash, err := rate.Accrue()
	if err != nil {
		t.Fatalf("Accrue(^ESTR): %v", err)
	}
	if cash.Kind != marketdata.KindPrice || cash.Currency != "EUR" {
		t.Fatalf("Accrue metadata = (kind=%q, ccy=%q), want (price, EUR)", cash.Kind, cash.Currency)
	}
	wantEnd := math.Pow(1.0001, 20)
	if math.Abs(cash.Last().Close-wantEnd) > 1e-12 {
		t.Fatalf("Accrue end = %.12f, want %.12f", cash.Last().Close, wantEnd)
	}

	// Custom rate without registered DayCount requires explicit override.
	customRate := &marketdata.Series{
		Symbol: "SONIA", Kind: marketdata.KindRate, Currency: "GBP",
		Points: []marketdata.Point{{Date: d(1), Close: 3.65}, {Date: d(11), Close: 3.65}},
	}
	if _, err := customRate.Accrue(); err == nil {
		t.Fatal("unregistered rate Accrue() without DayCount should fail")
	}
	if _, err := customRate.Accrue(marketdata.Actual365); err != nil {
		t.Fatalf("Accrue(Actual365) failed: %v", err)
	}

	// Existing methods must reject KindRate inputs.
	price, _ := marketdata.NewSeries("EQ", []time.Time{d(1), d(11), d(21)}, []float64{100, 105, 110})
	price.Currency = "EUR"
	if _, err := price.Deflate(rate, marketdata.AdjustmentOptions{}); err == nil {
		t.Error("Deflate by a rate must fail")
	}
	if _, err := rate.Deflate(price, marketdata.AdjustmentOptions{}); err == nil {
		t.Error("Deflate of a rate must fail")
	}
	if _, err := price.Excess(rate, marketdata.AdjustmentOptions{}); err == nil {
		t.Error("Excess over a raw rate must fail")
	}
	if _, err := rate.Excess(cash, marketdata.AdjustmentOptions{}); err == nil {
		t.Error("Excess of a rate must fail")
	}
	if _, err := rate.LessFee(0.01); err == nil {
		t.Error("LessFee on a rate must fail")
	}
	if _, err := price.Accrue(); err == nil {
		t.Error("Accrue on a price series must fail")
	}
}

func TestSeriesHedge(t *testing.T) {
	d := func(day int) time.Time { return time.Date(2024, 1, day, 0, 0, 0, 0, time.UTC) }
	ds := []time.Time{d(1), d(2), d(3)}
	asset, _ := marketdata.NewSeries("US-EQ", ds, []float64{100, 110, 110}) // +10%, 0%
	asset.Currency = "USD"
	usdCash, _ := marketdata.NewSeries("USD-CASH", ds, []float64{100, 102, 104.04}) // +2%, +2%
	usdCash.Currency = "USD"
	eurCash, _ := marketdata.NewSeries("EUR-CASH", ds, []float64{100, 101, 102.01}) // +1%, +1%
	eurCash.Currency = "EUR"

	h, err := asset.Hedge(usdCash, eurCash, marketdata.AdjustmentOptions{})
	if err != nil {
		t.Fatalf("Hedge: %v", err)
	}
	if h.Currency != "EUR" || h.Kind != marketdata.KindPrice {
		t.Fatalf("Hedge metadata = (ccy=%q, kind=%q)", h.Currency, h.Kind)
	}
	// Step 1: 1 + 0.10 - 0.02 + 0.01 = 1.09; Step 2: 1 + 0.00 - 0.02 + 0.01 = 0.99.
	want := 1.09 * 0.99
	if math.Abs(h.Last().Close-want) > 1e-12 {
		t.Fatalf("Hedge end = %.12f, want %.12f", h.Last().Close, want)
	}

	// Currency mismatch between asset and fromCash must fail.
	if _, err := asset.Hedge(eurCash, eurCash, marketdata.AdjustmentOptions{}); err == nil {
		t.Error("Hedge accepted EUR fromCash for USD asset")
	}
	// Missing currency on toCash must fail (never silently retain asset's currency).
	noCcyCash := eurCash.Clone()
	noCcyCash.Currency = ""
	if _, err := asset.Hedge(usdCash, noCcyCash, marketdata.AdjustmentOptions{}); err == nil {
		t.Error("Hedge accepted toCash with empty Currency")
	}
	// Raw rate rejected.
	rate, _ := marketdata.NewSeries("^IRX", ds, []float64{5, 5, 5})
	if _, err := asset.Hedge(rate, eurCash, marketdata.AdjustmentOptions{}); err == nil {
		t.Error("Hedge accepted raw rate as fromCash")
	}
	// Cash longer than asset must NOT extend output beyond asset.Last().Date.
	longCash, _ := marketdata.NewSeries("EUR-CASH", []time.Time{d(1), d(2), d(3), d(4), d(5)}, []float64{100, 101, 102, 103, 104})
	longCash.Currency = "EUR"
	h2, err := asset.Hedge(usdCash, longCash, marketdata.AdjustmentOptions{})
	if err != nil || !h2.Last().Date.Equal(asset.Last().Date) {
		t.Fatalf("Hedge did not stop at asset last date: err=%v last=%v", err, h2.Last().Date)
	}
}

func TestSeriesLever(t *testing.T) {
	d := func(y int) time.Time { return time.Date(y, 1, 1, 0, 0, 0, 0, time.UTC) }
	ds := []time.Time{d(2020), d(2021), d(2022)}
	asset, _ := marketdata.NewSeries("EQ", ds, []float64{100, 110, 121}) // +10% each year
	asset.Currency = "EUR"
	cash, _ := marketdata.NewSeries("CASH", ds, []float64{100, 102, 104.04}) // +2% each year
	cash.Currency = "EUR"

	lev, err := asset.Lever(cash, marketdata.LeverOptions{Multiple: 2, Spread: 0.01})
	if err != nil {
		t.Fatalf("Lever: %v", err)
	}
	// Step 1 (2020->2021 is 366 days, capped at 1 yr): 2*0.10 - 1*0.02 - 1*0.01*1.0 = 0.17
	// Step 2 (2021->2022 is 365/365.25): 2*0.10 - 1*0.02 - 1*0.01*(365/365.25)
	dt1 := 1.0 // 366/365.25 capped at 1
	dt2 := 365.0 / 365.25
	want := (1 + 0.20 - 0.02 - 0.01*dt1) * (1 + 0.20 - 0.02 - 0.01*dt2)
	if math.Abs(lev.Last().Close-want) > 1e-12 {
		t.Fatalf("Lever(2x) end = %.12f, want %.12f", lev.Last().Close, want)
	}

	// De-levering (k=0.5) must NOT charge borrowing spread.
	half, err := asset.Lever(cash, marketdata.LeverOptions{Multiple: 0.5, Spread: 0.05})
	if err != nil {
		t.Fatal(err)
	}
	wantHalf := math.Pow(1+0.5*0.10+0.5*0.02, 2)
	if math.Abs(half.Last().Close-wantHalf) > 1e-12 {
		t.Fatalf("Lever(0.5x) = %.12f, want %.12f (no spread when k<=1)", half.Last().Close, wantHalf)
	}

	// Bounds, wipeout, currency mismatch, and Kind checks.
	if _, err := asset.Lever(cash, marketdata.LeverOptions{Multiple: 6}); err == nil {
		t.Error("Multiple > 5 must fail")
	}
	crash, _ := marketdata.NewSeries("CRASH", ds[:2], []float64{100, 40}) // -60%
	crash.Currency = "EUR"
	if _, err := crash.Lever(cash, marketdata.LeverOptions{Multiple: 2}); err == nil {
		t.Error("wipeout (-120%) must fail")
	}
	usdCash := cash.Clone()
	usdCash.Currency = "USD"
	if _, err := asset.Lever(usdCash, marketdata.LeverOptions{Multiple: 2}); err == nil {
		t.Error("currency mismatch must fail")
	}
}

func TestSeriesAddAnnualAndRatio(t *testing.T) {
	c := marketdata.NewOfflineClient("")
	hicp, err := c.Load(context.Background(), "^HICP-FR", marketdata.FetchOptions{})
	if err != nil {
		t.Fatal(err)
	}
	target, err := hicp.AddAnnual(0.03)
	if err != nil {
		t.Fatalf("AddAnnual: %v", err)
	}
	if target.Kind != marketdata.KindPrice || target.Currency != "EUR" {
		t.Fatalf("AddAnnual metadata = (kind=%q, ccy=%q), want (price, EUR)", target.Kind, target.Currency)
	}
	yrs := hicp.Last().Date.Sub(hicp.First().Date).Hours() / 24 / 365.25
	want := (hicp.Last().Close / hicp.First().Close) * math.Pow(1.03, yrs)
	if math.Abs(target.Last().Close-want)/want > 1e-12 {
		t.Fatalf("AddAnnual end = %v, want %v", target.Last().Close, want)
	}
	if _, err := hicp.AddAnnual(-1); err == nil {
		t.Error("AddAnnual(-1) must fail")
	}

	d := func(day int) time.Time { return time.Date(2024, 1, day, 0, 0, 0, 0, time.UTC) }
	a, _ := marketdata.NewSeries("A", []time.Time{d(1), d(2), d(3), d(4)}, []float64{100, 120, 130, 150})
	a.Currency = "EUR"
	b, _ := marketdata.NewSeries("B", []time.Time{d(1), d(3), d(4)}, []float64{50, 65, 60})
	b.Currency = "EUR"
	r, err := a.Ratio(b)
	if err != nil {
		t.Fatalf("Ratio: %v", err)
	}
	// Shared dates are d(1), d(3), d(4) — d(2) must be skipped (no forward-fill).
	if r.Len() != 3 || !r.Points[1].Date.Equal(d(3)) || r.Currency != "" {
		t.Fatalf("Ratio shared dates wrong: len=%d pts=%+v ccy=%q", r.Len(), r.Points, r.Currency)
	}
	// At d(3): (130/100)/(65/50) = 1.3/1.3 = 1.0; at d(4): (150/100)/(60/50) = 1.5/1.2 = 1.25.
	if math.Abs(r.Points[1].Close-1.0) > 1e-12 || math.Abs(r.Points[2].Close-1.25) > 1e-12 {
		t.Fatalf("Ratio values = %v, want [1 1 1.25]", r.Values())
	}
	// Currency mismatch must fail.
	bUSD := b.Clone()
	bUSD.Currency = "USD"
	if _, err := a.Ratio(bUSD); err == nil || !strings.Contains(err.Error(), "currencies differ") {
		t.Fatalf("Ratio with mismatched currencies = %v", err)
	}
}

func ExampleSeries_Accrue() {
	d := func(day int) time.Time { return time.Date(2024, 1, day, 0, 0, 0, 0, time.UTC) }
	rate, _ := marketdata.NewSeries("^ESTR", []time.Time{d(1), d(11)}, []float64{3.6, 3.6})
	cash, err := rate.Accrue()
	if err != nil {
		panic(err)
	}
	fmt.Printf("%s %.4f\n", cash.Currency, cash.Last().Close)
	// Output:
	// EUR 1.0010
}

func ExampleSeries_Hedge() {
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
	// Output:
	// EUR 1.09
}

func ExampleSeries_Lever() {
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
	// Output:
	// 1.1700
}

func ExampleSeries_AddAnnual() {
	d := func(y int) time.Time { return time.Date(y, 1, 1, 0, 0, 0, 0, time.UTC) }
	cpi, _ := marketdata.NewSeries("^HICP-FR", []time.Time{d(2020), d(2024)}, []float64{100, 110})
	target, err := cpi.AddAnnual(0.03)
	if err != nil {
		panic(err)
	}
	fmt.Printf("%s %.4f\n", target.Currency, target.Last().Close)
	// Output:
	// EUR 1.2381
}

func ExampleSeries_Ratio() {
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
	// Output:
	// true true true
}
