package decumul

import (
	"context"
	"errors"
	"math"
	"testing"

	"github.com/bpineau/pofo/pkg/scenario"
)

func TestSolveStructuredFeasibility(t *testing.T) {
	p := Plan{Capital: 100, NeedAnnual: 10, Years: 10}
	d := Draws{Returns: []scenario.Sequence{make(scenario.Sequence, 10)}}
	cases := []struct {
		name     string
		axis     SolveAxis
		status   SolveStatus
		solution float64
	}{
		{"spend crossing", WithdrawalAxis(0, 30), SolveSolved, 10},
		{"spend boundary", WithdrawalAxis(0, 5), SolveBoundarySatisfies, 5},
		{"spend unreachable", WithdrawalAxis(20, 30), SolveTargetUnreachable, math.NaN()},
		{"capital crossing", CapitalAxis(1, 300), SolveSolved, 100},
		{"capital boundary", CapitalAxis(200, 300), SolveBoundarySatisfies, 200},
		{"capital unreachable", CapitalAxis(1, 50), SolveTargetUnreachable, math.NaN()},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			r, err := p.SolveOnContext(context.Background(), 0, tt.axis, d, 1, SolveOptions{AbsoluteTolerance: 0.001})
			if err != nil {
				t.Fatal(err)
			}
			if r.Status != tt.status {
				t.Fatalf("status %+v", r)
			}
			if math.IsNaN(tt.solution) {
				if !math.IsNaN(r.Solution) || !math.IsNaN(r.RuinProb) {
					t.Fatalf("unreachable result %+v", r)
				}
				return
			}
			if math.Abs(r.Solution-tt.solution) > 0.001 {
				t.Fatalf("solution %+v, want %v", r, tt.solution)
			}
			if ruin := tt.axis.Apply(p, r.Solution).RuinProbOn(d, 1); ruin > 0 || ruin != r.RuinProb {
				t.Fatalf("unverified candidate %+v ruin %v", r, ruin)
			}
		})
	}
}

func TestSolvePrecisionAndCancellation(t *testing.T) {
	p := Plan{Capital: 1e9, Years: 10}
	d := Draws{Returns: []scenario.Sequence{make(scenario.Sequence, 10)}}
	axis := WithdrawalAxis(0, 1e10)
	r, err := p.SolveOnContext(context.Background(), 0, axis, d, 1, SolveOptions{})
	if err != nil || r.Width > r.Tolerance || r.Iterations > 30 {
		t.Fatalf("API precision %+v %v", r, err)
	}
	r, err = p.SolveOnContext(context.Background(), 0, axis, d, 1, SolveOptions{Iterations: 18, PreferMidpoint: true})
	if err != nil || r.Iterations != 18 || r.Width != 1e10/math.Pow(2, 18) {
		t.Fatalf("legacy precision %+v %v", r, err)
	}
	old := p.SolveOn(0, axis, d, 1)
	if axis.Apply(p, old).RuinProbOn(d, 1) == 0 && r.Solution != old {
		t.Fatalf("feasible legacy midpoint changed: %v %v", old, r.Solution)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err = p.SolveOnContext(ctx, 0, axis, d, 1, SolveOptions{}); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestSolveFractionalAxisInvertedAndZeroRelative(t *testing.T) {
	ctx := context.Background()
	// Default options on a fractional axis (FlexCutAxis [0, 0.60]) must bisect
	// instead of stopping at iteration 0 because 0.60 <= 10.
	p := Plan{
		Capital: 100, NeedAnnual: 25, Years: 5,
		Flex: FlexRule{Threshold: 0.10},
	}
	seq := scenario.Sequence{-0.20, 0, 0, 0, 0}
	d := Draws{Returns: []scenario.Sequence{seq}}
	r, err := p.SolveOnContext(ctx, 0, FlexCutAxis(0, 0.60), d, 1, SolveOptions{})
	if err != nil {
		t.Fatalf("FlexCutAxis default opts: %v", err)
	}
	if r.Status != SolveSolved || r.Iterations == 0 || r.Solution >= 0.59 {
		t.Errorf("FlexCutAxis did not bisect under default opts: %+v", r)
	}

	// Inverted Increasing flag must return an explicit error.
	inv := WithdrawalAxis(0, 30)
	inv.Increasing = false
	pFlat := Plan{Capital: 100, NeedAnnual: 10, Years: 10}
	dFlat := Draws{Returns: []scenario.Sequence{make(scenario.Sequence, 10)}}
	if _, err := pFlat.SolveOnContext(ctx, 0, inv, dFlat, 1, SolveOptions{}); err == nil {
		t.Error("expected error on inverted axis.Increasing")
	}

	// RelativeTolerance > 0 with AbsoluteTolerance == 0 when feasible endpoint stays at 0.
	pZero := Plan{Capital: 100, NeedAnnual: 10, Years: 10}
	dFail := Draws{Returns: []scenario.Sequence{{-1, 0, 0, 0, 0, 0, 0, 0, 0, 0}}}
	// At spend 0 ruin is 0, at spend 100 ruin is 1 (since after year 0 spend 100, wait: spend 0.01 fails year 1).
	rZero, err := pZero.SolveOnContext(ctx, 0, WithdrawalAxis(0, 10), dFail, 1, SolveOptions{RelativeTolerance: 0.001})
	if err != nil {
		t.Fatalf("RelativeTolerance with zero feasible endpoint errored: %v", err)
	}
	if rZero.Status != SolveSolved {
		t.Errorf("status = %s, want solved", rZero.Status)
	}
}

func TestRuinAboveContextMatchesRuinProbAndCancels(t *testing.T) {
	ctx := context.Background()
	p := Plan{
		Capital: 600_000, NeedAnnual: 30_000, Years: 30,
		Buffer: BufferSleeve{Years: 2}, Tax: CTOFlatTax{Rate: 0.30},
		Source: scenario.ParametricSource{Mu: 0.045, Sigma: 0.13, Df: 5, Periods: 30},
	}
	d, err := p.DrawContext(ctx, 200, 4, 7)
	if err != nil {
		t.Fatal(err)
	}
	exact, err := p.RuinProbOnContext(ctx, d, 4)
	if err != nil {
		t.Fatal(err)
	}
	// Test exact boundary (target == exact), one step below/above, 0, and 1 across worker counts.
	step := 1.0 / float64(len(d.Returns))
	targets := []float64{0, max(0, exact-step), exact, min(1, exact+step), 1}
	for _, workers := range []int{1, 3, 8} {
		for _, target := range targets {
			got, err := p.ruinAboveContext(ctx, d, workers, target)
			if err != nil {
				t.Fatalf("workers=%d target=%g: %v", workers, target, err)
			}
			want := exact > target
			if got != want {
				t.Errorf("workers=%d target=%g (exact=%g): ruinAboveContext=%v, want %v", workers, target, exact, got, want)
			}
		}
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := p.ruinAboveContext(canceled, d, 4, 0.05); !errors.Is(err, context.Canceled) {
		t.Errorf("canceled ruinAboveContext err = %v, want context.Canceled", err)
	}
}
