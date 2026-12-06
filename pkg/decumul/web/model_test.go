package web

import (
	"math"
	"testing"

	"github.com/bpineau/pofo/pkg/decumul"
	"github.com/bpineau/pofo/pkg/scenario"
)

func TestComputeWithPanelBootstrap(t *testing.T) {
	panel := scenario.Panel{
		Returns: [][]float64{
			{0.08, -0.10, 0.15, 0.05, 0.20, -0.05, 0.12, 0.03},
			{0.02, 0.01, 0.03, 0.00, 0.02, 0.01, 0.02, 0.01},
		},
		Weights: []float64{0.6, 0.4},
	}
	pr := Params{Capital: 1_500_000, NeedAnnual: 48000, BufferYears: 3, Years: 30,
		TaxRate: 0.30, NPaths: 2000, Model: "bootstrap", Weights: []float64{0.6, 0.4}}
	res := ComputeWithPanel(pr, &panel)
	if len(res.Cards) == 0 {
		t.Errorf("empty result for bootstrap model")
	}
}

// monthlyPanel builds a single-asset panel of n monthly real returns.
func monthlyPanel(n int) scenario.Panel {
	row := make([]float64, n)
	for i := range row {
		row[i] = 0.004 * float64((i%7)-3) // a small varying return
	}
	return scenario.Panel{Returns: [][]float64{row}, Weights: []float64{1}}
}

func TestComputeWithPanelCohortsTooShort(t *testing.T) {
	// 240 months (~20 years) of history, 30-year horizon: cohorts cannot
	// extrapolate, so a note replaces any misleading figure.
	panel := monthlyPanel(240)
	pr := Params{Capital: 1_500_000, NeedAnnual: 48000, Years: 30, TaxRate: 0.30,
		NPaths: 1000, Model: "cohorts", Weights: []float64{1}}
	res := ComputeWithPanel(pr, &panel)
	if res.Note == "" {
		t.Errorf("expected a note about insufficient history")
	}
	if len(res.Cards) != 0 {
		t.Errorf("should not report misleading figures, got %+v", res.Cards)
	}
}

func TestMonthlyCohortsManyWindows(t *testing.T) {
	// 240 months of history, 15-year (180-month) horizon: monthly sampling
	// yields 240-180+1 = 61 cohort windows (vs <=6 with annual sampling), so
	// the model runs without the insufficient-history note.
	panel := monthlyPanel(240)
	inner := scenario.HistoricalCohorts{Panel: panel, Weights: []float64{1}, Periods: 15 * 12}
	if got := inner.Count(); got < 30 {
		t.Errorf("cohort windows = %d, want many (>30)", got)
	}
	pr := Params{Capital: 1_800_000, NeedAnnual: 48000, Years: 15, TaxRate: 0.30,
		NPaths: 1000, Model: "cohorts", Weights: []float64{1}}
	if res := ComputeWithPanel(pr, &panel); res.Note != "" {
		t.Errorf("did not expect a note at a 15y horizon, got %q", res.Note)
	}
}

func TestSurvivingSpendCVMatchesSurvivors(t *testing.T) {
	cases := []struct {
		name string
		e    decumul.Ensemble
	}{
		{"empty", decumul.Ensemble{}},
		{"all-ruined", decumul.Ensemble{Years: 3, Paths: []decumul.PathResult{
			{Spend: []float64{40, 30, 0}, Ruined: true},
		}}},
		{"zero-mean", decumul.Ensemble{Years: 2, Paths: []decumul.PathResult{
			{Spend: []float64{0, 0}},
		}}},
		{"mixed-and-lifetime", decumul.Ensemble{Years: 4, Paths: []decumul.PathResult{
			{Spend: []float64{40_000, 36_000, 42_000, 44_000}},
			{Spend: []float64{40_000, 0, 0, 0}, Ruined: true},
			{Spend: []float64{40_000, 38_000, 0, 0}, LifeYears: 2},
			{Spend: []float64{41_250, 39_500, 40_750, 42_100}},
		}}},
	}
	for _, tc := range cases {
		want := survivors(tc.e).SpendCV()
		got := survivingSpendCV(tc.e)
		if math.IsNaN(want) && math.IsNaN(got) {
			continue
		}
		if math.Float64bits(got) != math.Float64bits(want) {
			t.Errorf("%s: survivingSpendCV = %.17g (%x), want %.17g (%x)",
				tc.name, got, math.Float64bits(got), want, math.Float64bits(want))
		}
	}
}
