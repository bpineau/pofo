package analyze_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/bpineau/pofo/pkg/analyze"
	"github.com/bpineau/pofo/pkg/marketdata"
	"github.com/bpineau/pofo/pkg/optimize"
	"github.com/bpineau/pofo/pkg/portfolio"
)

func TestOptimizePortfolio(t *testing.T) {
	ctx := context.Background()
	client := marketdata.NewOfflineClient("")
	spec, err := portfolio.NewSpec("60/40",
		portfolio.Line{ID: "SP500-USD", Weight: 0.6},
		portfolio.Line{ID: "TREASURY-INT-USD", Weight: 0.4},
	)
	if err != nil {
		t.Fatal(err)
	}

	st, err := analyze.OptimizePortfolio(ctx, client, spec, analyze.OptimizeOptions{
		Frequency: marketdata.Monthly,
		Optimize: optimize.Spec{
			Objective:  optimize.MinVolatility,
			LedoitWolf: true,
			Bounds:     map[string][2]float64{"SP500-USD": {0.2, 0.8}},
		},
		TrainEnd: time.Date(2010, 12, 31, 0, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatal(err)
	}
	if !st.Fit.Feasible || st.OutOfSample == nil {
		t.Fatalf("expected feasible split study: %+v", st)
	}
	if st.Fit.Weights[0] < 0.2-1e-6 || st.Fit.Weights[0] > 0.8+1e-6 {
		t.Fatalf("resolved bound violated: w[0]=%v", st.Fit.Weights[0])
	}
	if !st.TestStart.After(st.TrainEnd) && !st.TestStart.Equal(st.TrainEnd) {
		t.Fatalf("train/test dates inverted: trainEnd=%s testStart=%s", st.TrainEnd, st.TestStart)
	}

	// Missing objective must fail explicitly instead of guessing.
	if _, err := analyze.OptimizePortfolio(ctx, client, spec, analyze.OptimizeOptions{Frequency: marketdata.Monthly}); err == nil {
		t.Fatal("missing objective should error")
	}
}

func ExampleOptimizePortfolio() {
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
	// Output:
	// true true 2
}
