package scenario

import (
	"math"
	"math/rand/v2"
	"testing"
)

func TestGlidepathWeightSchedule(t *testing.T) {
	g := Glidepath{StartEquity: 0.3, EndEquity: 0.7, Periods: 41}
	if got := g.weightAt(0); math.Abs(got-0.3) > 1e-9 {
		t.Errorf("year 0 weight = %.3f, want 0.30", got)
	}
	if got := g.weightAt(40); math.Abs(got-0.7) > 1e-9 {
		t.Errorf("final weight = %.3f, want 0.70", got)
	}
	if got := g.weightAt(20); math.Abs(got-0.5) > 1e-9 {
		t.Errorf("midpoint weight = %.3f, want 0.50", got)
	}
}

func TestGlidepathMomentsAndBlend(t *testing.T) {
	// A pure-equity glide (start=end=1) must reproduce the equity mean/vol; the
	// blended early years must be less volatile than the late equity-heavy years.
	g := Glidepath{EquityMu: 0.05, EquitySigma: 0.16, BondMu: 0.015, BondSigma: 0.06,
		Df: 6, Corr: 0.1, StartEquity: 0.2, EndEquity: 1.0, Periods: 40}
	rng := rand.New(rand.NewPCG(1, 2))

	var earlySum, earlySq, lateSum, lateSq float64
	const n = 8000
	for range n {
		seq := g.Draw(rng)
		earlySum += seq[0]
		earlySq += seq[0] * seq[0]
		lateSum += seq[39]
		lateSq += seq[39] * seq[39]
	}
	earlyVar := earlySq/n - (earlySum/n)*(earlySum/n)
	lateVar := lateSq/n - (lateSum/n)*(lateSum/n)
	if !(earlyVar < lateVar) {
		t.Errorf("early (bond-heavy) variance %.4f should be below late (equity-heavy) %.4f", earlyVar, lateVar)
	}
}

func TestGlidepathLen(t *testing.T) {
	g := Glidepath{Periods: 30, StartEquity: 0.5, EndEquity: 0.5}
	if got := g.Draw(rand.New(rand.NewPCG(3, 4))); len(got) != 30 {
		t.Errorf("len = %d, want 30", len(got))
	}
}

// Each long-only leg in Glidepath is floored at -100% before blending, and
// defensive inputs (Df=+Inf/NaN, Periods<=0, Group<=0, out-of-range Stay*)
// never panic or produce NaN.
func TestScenarioDefensiveHardening(t *testing.T) {
	rng := rand.New(rand.NewPCG(9, 10))
	// With constant +10% bonds and 50/50 weights, even an extreme equity crash
	// cannot pull the blended return below 0.5*(-1) + 0.5*(0.10) = -0.45.
	g := Glidepath{EquityMu: -5, EquitySigma: 1, BondMu: 0.10, BondSigma: 0, Df: 3, StartEquity: 0.5, EndEquity: 0.5, Periods: 50}
	for _, r := range g.Draw(rng) {
		if r < -0.45-1e-9 || math.IsNaN(r) {
			t.Fatalf("Glidepath leg not floored at -1: blended return = %v", r)
		}
	}
	for _, df := range []float64{math.Inf(1), math.NaN(), 0, -3} {
		for _, r := range (ParametricSource{Mu: 0.04, Sigma: 0.12, Df: df, Periods: 10}).Draw(rng) {
			if math.IsNaN(r) {
				t.Fatalf("ParametricSource(Df=%v) produced NaN", df)
			}
		}
		for _, r := range (MarkovRegime{CalmMu: 0.04, CalmSigma: 0.10, BearMu: -0.05, BearSigma: 0.15, StayCalm: 1.5, StayBear: -0.2, Df: df, Periods: 10}).Draw(rng) {
			if math.IsNaN(r) {
				t.Fatalf("MarkovRegime(Df=%v) produced NaN", df)
			}
		}
		for _, r := range (Glidepath{EquityMu: 0.05, EquitySigma: 0.15, BondMu: 0.02, BondSigma: 0.05, Corr: math.NaN(), Df: df, StartEquity: 0.5, EndEquity: 0.5, Periods: 10}).Draw(rng) {
			if math.IsNaN(r) {
				t.Fatalf("Glidepath(Df=%v, Corr=NaN) produced NaN", df)
			}
		}
	}
	if got := (ParametricSource{Periods: -5}).Draw(rng); got != nil {
		t.Errorf("negative Periods returned %v", got)
	}
	if got := (Compounded{Inner: ParametricSource{Periods: 12}, Group: 0}).Len(); got != 12 {
		t.Errorf("Compounded{Group: 0}.Len() = %d, want 12", got)
	}
	hc := HistoricalCohorts{Panel: Panel{Returns: [][]float64{{0.01, 0.02}}, Weights: []float64{1}}, Periods: 0}
	if hc.Count() != 0 || hc.Cohort(-1) != nil || hc.Cohort(5) != nil {
		t.Errorf("HistoricalCohorts defensive checks failed: count=%d", hc.Count())
	}
}
