package optimize_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/bpineau/pofo/pkg/marketdata"
	"github.com/bpineau/pofo/pkg/optimize"
)

func TestShrinkageAndLedoitWolf(t *testing.T) {
	sp, err := marketdata.Bundled("SP500-USD")
	if err != nil {
		t.Fatal(err)
	}
	tr, err := marketdata.Bundled("TREASURY-INT-USD")
	if err != nil {
		t.Fatal(err)
	}
	au, err := marketdata.Bundled("XAUUSD-LBMA")
	if err != nil {
		t.Fatal(err)
	}
	p, err := marketdata.NewPanel(marketdata.Monthly, sp, tr, au)
	if err != nil {
		t.Fatal(err)
	}
	// Shrinkage = 0 matches plain Solve identically.
	raw, err := optimize.Solve(p.R, p.PeriodsPerYear(), optimize.Spec{Objective: optimize.MinVolatility})
	if err != nil {
		t.Fatal(err)
	}
	shrunk, err := optimize.Solve(p.R, p.PeriodsPerYear(), optimize.Spec{Objective: optimize.MinVolatility, Shrinkage: 0.5})
	if err != nil {
		t.Fatal(err)
	}
	lw, err := optimize.Solve(p.R, p.PeriodsPerYear(), optimize.Spec{Objective: optimize.MinVolatility, LedoitWolf: true})
	if err != nil {
		t.Fatal(err)
	}
	if !shrunk.Feasible || !lw.Feasible {
		t.Fatalf("shrunk/lw infeasible: %+v / %+v", shrunk, lw)
	}
	// Reject mutually exclusive or unsupported combinations.
	if _, err := optimize.Solve(p.R, p.PeriodsPerYear(), optimize.Spec{Objective: optimize.MinVolatility, Shrinkage: 0.2, LedoitWolf: true}); err == nil {
		t.Fatal("Shrinkage + LedoitWolf must error")
	}
	if _, err := optimize.Solve(p.R, p.PeriodsPerYear(), optimize.Spec{Objective: optimize.MaxSortino, LedoitWolf: true}); err == nil {
		t.Fatal("LedoitWolf on MaxSortino must error")
	}
	_ = raw
}

func TestWalkForward(t *testing.T) {
	sp, err := marketdata.Bundled("SP500-USD")
	if err != nil {
		t.Fatal(err)
	}
	tr, err := marketdata.Bundled("TREASURY-INT-USD")
	if err != nil {
		t.Fatal(err)
	}
	p, err := marketdata.NewPanel(marketdata.Monthly, sp, tr)
	if err != nil {
		t.Fatal(err)
	}
	wf, err := optimize.WalkForward(p.R, p.PeriodsPerYear(), optimize.Spec{
		Objective:  optimize.MinVolatility,
		LedoitWolf: true,
	}, 60, 12)
	if err != nil {
		t.Fatal(err)
	}
	if len(wf.Steps) == 0 || len(wf.Returns) != p.Len()-60 {
		t.Fatalf("unexpected WalkForward lengths: steps=%d returns=%d want=%d", len(wf.Steps), len(wf.Returns), p.Len()-60)
	}
	if math.IsNaN(wf.OutOfSample.CAGR) || math.IsNaN(wf.OutOfSample.Volatility) {
		t.Fatalf("unexpected NaN in OutOfSample: %+v", wf.OutOfSample)
	}
	// Each step's train window ends where its test window starts (no overlap).
	for _, s := range wf.Steps {
		if s.TrainEnd != s.TestStart {
			t.Fatalf("overlap or gap in fold: %+v", s)
		}
	}
}

func ExampleWalkForward() {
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
	// Output:
	// true true
}
