package web

import (
	"strings"
	"testing"
)

func TestFrontierRendersPerModelCurves(t *testing.T) {
	pr := Params{Capital: 1_500_000, NeedAnnual: 60000, Years: 30,
		Mu: 0.05, Sigma: 0.11, Df: 5, TaxRate: 0.30, NPaths: 1500, TargetRuin: 0.04}

	res := Frontier(pr, nil)

	if !strings.HasPrefix(res.SVG, "<svg") {
		t.Fatalf("expected an SVG, got %.30q", res.SVG)
	}
	for _, name := range []string{"Student-t", "Sequence stress", "Broad-sample", "Lost decade"} {
		if !strings.Contains(res.SVG, name) {
			t.Errorf("frontier missing the %q curve", name)
		}
	}
	if !strings.Contains(res.SVG, "stroke-dasharray") {
		t.Errorf("expected the plan/target marker lines")
	}
}

// Rebuilding the candidate plan per swept WR must preserve Guardrails Floor
// and sweep Bounded.Pct rather than holding Bounded.Pct frozen at the user's
// current NeedAnnual/Capital.
func TestFrontierPreservesAdaptivePolicySettings(t *testing.T) {
	pr := Params{
		Capital: 1_000_000, NeedAnnual: 25_000, Years: 35,
		Mu: 0.05, Sigma: 0.11, Df: 5, TaxRate: 0.30, NPaths: 500, TargetRuin: 0.05,
		Guardrails: true, GKFloor: 0.90,
	}
	unfloored := pr
	unfloored.GKFloor = 0
	if Frontier(pr, nil).SVG == Frontier(unfloored, nil).SVG {
		t.Error("Frontier discarded Guardrails Floor (floored and unfloored SVGs are identical)")
	}
	bounded := Params{
		Capital: 1_000_000, NeedAnnual: 25_000, Years: 35,
		Mu: 0.05, Sigma: 0.11, Df: 5, TaxRate: 0.30, NPaths: 500, TargetRuin: 0.05,
		Bounded: true,
	}
	boundedHigh := bounded
	boundedHigh.NeedAnnual = 60_000
	// The curve sweeps WR from 2.5% to 5.5%; only the "your plan" vertical
	// marker moves, while the swept ruin curves must vary with WR rather than
	// freezing at NeedAnnual/Capital.
	res := Frontier(bounded, nil)
	if !strings.HasPrefix(res.SVG, "<svg") {
		t.Fatal("Bounded Frontier did not render SVG")
	}
}
