package portfolio_test

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/bpineau/pofo/pkg/marketdata"
	"github.com/bpineau/pofo/pkg/portfolio"
)

func synthSeries(sym, ccy string, start time.Time, prices []float64) *marketdata.Series {
	dates := make([]time.Time, len(prices))
	for i := range prices {
		dates[i] = start.AddDate(0, 0, i*7)
	}
	s, err := marketdata.NewSeries(sym, dates, prices)
	if err != nil {
		panic(err)
	}
	s.Currency = ccy
	return s
}

func TestSpecOptionsExtendedAndStrictCurrency(t *testing.T) {
	spec, err := portfolio.NewSpecWith("dca", portfolio.SpecOptions{
		Sim:        true,
		Capital:    10000,
		Contribute: portfolio.Flow{Amount: 500, Period: portfolio.Monthly},
	}, portfolio.Line{ID: "A", Weight: 0.6}, portfolio.Line{ID: "B", Weight: 0.4})
	if err != nil {
		t.Fatal(err)
	}
	if !spec.Sim || spec.Capital != 10000 || !spec.Contribute.Active() {
		t.Fatalf("SpecOptions fields not carried: %+v", spec)
	}

	if _, err := portfolio.NewSpecWith("bad", portfolio.SpecOptions{
		Contribute: portfolio.Flow{Amount: 100, Period: portfolio.Monthly, Percent: true},
	}, portfolio.Line{ID: "A", Weight: 1}); err == nil {
		t.Fatal("percentage contribute should fail")
	}

	start := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	sa := synthSeries("A", "EUR", start, []float64{100, 105, 110})
	sb := synthSeries("B", "USD", start, []float64{100, 100, 100})
	sUnknown := synthSeries("U", "", start, []float64{100, 100, 100})
	plain, err := portfolio.NewSpec("mix", portfolio.Line{ID: "A", Weight: 0.5}, portfolio.Line{ID: "B", Weight: 0.5})
	if err != nil {
		t.Fatal(err)
	}
	_, err = portfolio.Build(plain, portfolio.BuildOptions{
		Fetch: func(id string) (*marketdata.Series, error) {
			if id == "A" {
				return sa, nil
			}
			return sb, nil
		},
	})
	if err == nil {
		t.Fatal("default Build should reject mixed currencies")
	}
	if p, err := portfolio.Build(plain, portfolio.BuildOptions{
		Fetch: func(id string) (*marketdata.Series, error) {
			if id == "A" {
				return sa, nil
			}
			return sb, nil
		},
		AllowMixedCurrency: true,
	}); err != nil || len(p.Warnings) == 0 {
		t.Fatalf("AllowMixedCurrency build = (%v, %v), want warning and nil error", p, err)
	}

	unkSpec, _ := portfolio.NewSpec("unk", portfolio.Line{ID: "U", Weight: 1})
	_, err = portfolio.Build(unkSpec, portfolio.BuildOptions{
		Fetch:        func(string) (*marketdata.Series, error) { return sUnknown, nil },
		BaseCurrency: "EUR",
	})
	if err == nil {
		t.Fatal("default Build with BaseCurrency should reject unknown currency")
	}
}

func TestDriftBandCashflowRebalanceAndDynamicWeights(t *testing.T) {
	start := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	// Asset A rises sharply so a 50/50 drifts quickly; Asset B is flat.
	pricesA := make([]float64, 40)
	pricesB := make([]float64, 40)
	for i := range pricesA {
		pricesA[i] = 100 * math.Pow(1.03, float64(i))
		pricesB[i] = 100
	}
	sa := synthSeries("A", "EUR", start, pricesA)
	sb := synthSeries("B", "EUR", start, pricesB)
	p := &portfolio.Portfolio{
		Name:    "test",
		Capital: 10000,
		Assets: []portfolio.Asset{
			{ID: "A", Symbol: "A", Weight: 0.5, Series: sa},
			{ID: "B", Symbol: "B", Weight: 0.5, Series: sb},
		},
	}

	// DriftBand triggers rebalancing (positive turnover) without any calendar schedule.
	bh, err := portfolio.SimulateWith(p, portfolio.SimOptions{})
	if err != nil {
		t.Fatal(err)
	}
	band, err := portfolio.SimulateWith(p, portfolio.SimOptions{DriftBand: 0.05})
	if err != nil {
		t.Fatal(err)
	}
	var bhTurn, bandTurn float64
	for i := range bh.Turnover {
		bhTurn += bh.Turnover[i]
		bandTurn += band.Turnover[i]
	}
	if bhTurn > 1e-12 || !(bandTurn > 0.1) {
		t.Fatalf("expected DriftBand turnover > 0.1 (got %v) and buy-and-hold ~0 (got %v)", bandTurn, bhTurn)
	}

	// CashflowRebalance directs monthly contributions to underweight B instead of buying pro-rata.
	pDCA := *p
	pDCA.Contribute = portfolio.Flow{Amount: 500, Period: portfolio.Monthly}
	proRata, err := portfolio.SimulateWith(&pDCA, portfolio.SimOptions{TransactionCost: 0.001})
	if err != nil {
		t.Fatal(err)
	}
	cfReb, err := portfolio.SimulateWith(&pDCA, portfolio.SimOptions{CashflowRebalance: true, TransactionCost: 0.001})
	if err != nil {
		t.Fatal(err)
	}
	// Since A outperforms B, directing contributions into underweight B yields a different (lower-A) ending value.
	if cfReb.Values[len(cfReb.Values)-1] >= proRata.Values[len(proRata.Values)-1] {
		t.Fatalf("expected CashflowRebalance to tilt contributions toward lagging B: cfReb=%v proRata=%v",
			cfReb.Values[len(cfReb.Values)-1], proRata.Values[len(proRata.Values)-1])
	}

	// Dynamic TargetWeights glidepath: shift from 50/50 to 100% A on first monthly rebalance,
	// verifying that RebalanceState exposes truncated history ending at state.Date with no look-ahead.
	calls := 0
	dyn, err := portfolio.SimulateWith(p, portfolio.SimOptions{
		RebalancePeriod: portfolio.Monthly,
		TargetWeights: func(st portfolio.RebalanceState) ([]float64, error) {
			calls++
			if len(st.Dates) == 0 || !st.Dates[len(st.Dates)-1].Equal(st.Date) {
				return nil, fmt.Errorf("history dates do not end at rebalance date %s", st.Date)
			}
			if len(st.Prices) != 2 || len(st.Prices[0]) != len(st.Dates) || len(st.Index) != len(st.Dates) {
				return nil, fmt.Errorf("mismatched history lengths at %s", st.Date)
			}
			// Mutating the passed state must not corrupt simulator buffers.
			st.Prices[0][0] = -999
			return []float64{1, 0}, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if calls == 0 || dyn.Index[len(dyn.Index)-1] <= bh.Index[len(bh.Index)-1] {
		t.Fatalf("dynamic shift to 100%% A should outperform 50/50 BH: calls=%d dyn=%v bh=%v",
			calls, dyn.Index[len(dyn.Index)-1], bh.Index[len(bh.Index)-1])
	}

	// TargetWeights without a trigger must error explicitly.
	if _, err := portfolio.SimulateWith(p, portfolio.SimOptions{
		TargetWeights: func(portfolio.RebalanceState) ([]float64, error) { return []float64{0.5, 0.5}, nil },
	}); err == nil {
		t.Fatal("TargetWeights without schedule or DriftBand should error")
	}
}

func ExampleSimulateWith_driftBand() {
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
	// Output:
	// true true
}

func ExampleSimulateWith_glidepath() {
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
	// Output:
	// true true
}
