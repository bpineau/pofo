package web

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/bpineau/pofo/pkg/chart"
	"github.com/bpineau/pofo/pkg/decumul"
	"github.com/bpineau/pofo/pkg/scenario"
)

func testParams() Params {
	return Params{
		Capital: 1_800_000, NeedAnnual: 60000, BufferYears: 2,
		Mu: 0.05, Sigma: 0.11, Df: 5, Years: 40,
		PensionYear: 15, PensionAnnual: 20000, TaxRate: 0.314,
		FlexCut: 0.15, NPaths: 400, Age: 52,
	}
}

// The spending endpoint returns the delivered-spending fan and the lived cost
// of the adaptive policy (how often, when and for how long the household cut).
func TestSpending(t *testing.T) {
	r := Spending(testParams(), nil)
	if !strings.HasPrefix(r.SVG, "<svg") {
		t.Fatalf("SVG missing: %.30q", r.SVG)
	}
	if len(r.Cards) < 3 {
		t.Errorf("cards = %d, want the cut statistics", len(r.Cards))
	}
	var found bool
	for _, c := range r.Cards {
		if strings.Contains(c.Label, "cut") || strings.Contains(c.Label, "Cut") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected a cut statistic card, got %+v", r.Cards)
	}
}

// The lifecycle endpoint returns the alive-broke-dead stacked area and the
// ruin-year histogram.
func TestLifecycle(t *testing.T) {
	r := Lifecycle(testParams(), nil)
	if !strings.HasPrefix(r.LifeSVG, "<svg") {
		t.Fatalf("LifeSVG missing: %.30q", r.LifeSVG)
	}
	if !strings.HasPrefix(r.RuinYearSVG, "<svg") {
		t.Fatalf("RuinYearSVG missing: %.30q", r.RuinYearSVG)
	}
	// The band names the two risks and the three wealth steps of the funded,
	// and its hover payload partitions every household at every age.
	for _, s := range []string{"Broke", "Gone", "≤ start", "1-2x start", "&gt; 2x start"} {
		if !strings.Contains(r.LifeSVG, s) {
			t.Errorf("LifeSVG misses the %q layer", s)
		}
	}
	m := regexp.MustCompile(`<metadata class="hover">(.*?)</metadata>`).FindStringSubmatch(r.LifeSVG)
	if m == nil {
		t.Fatal("LifeSVG carries no hover payload")
	}
	var hd struct {
		Rows   []string `json:"rows"`
		Series []struct {
			Ys []float64 `json:"ys"`
		} `json:"series"`
	}
	if err := json.Unmarshal([]byte(m[1]), &hd); err != nil {
		t.Fatal(err)
	}
	// One row per year of the run, which goes on to lifecycleEndAge.
	wantRows := max(testParams().Years, lifecycleEndAge-testParams().Age) + 1
	if len(hd.Series) != 5 || len(hd.Rows) != wantRows || !strings.HasPrefix(hd.Rows[0], "age ") {
		t.Fatalf("hover payload: %d layers, rows %v", len(hd.Series), hd.Rows)
	}
	for k := range hd.Rows {
		sum := 0.0
		for _, s := range hd.Series {
			sum += s.Ys[k]
		}
		if math.Abs(sum-100) > 1e-9 {
			t.Errorf("year %d: the band sums to %.6f%%", k, sum)
		}
	}
	// The view runs the exact lifetime kernel against its mortality-free twin:
	// both figures are there, and over the same horizon a drawn death can only
	// remove failures. The run goes on to lifecycleEndAge, so the same-horizon
	// comparison needs a household whose plan already ends there.
	same := testParams()
	same.Age = lifecycleEndAge - same.Years
	rs := Lifecycle(same, nil)
	pct := func(cards []Card, label string) float64 {
		for _, c := range cards {
			if c.Label == label {
				var v float64
				fmt.Sscanf(c.Value, "%f%%", &v)
				return v
			}
		}
		t.Fatalf("no %q card in %+v", label, cards)
		return 0
	}
	fixed, alive := pct(rs.Cards, "Ruin (ignoring mortality)"), pct(rs.Cards, "Ever alive and broke")
	if alive > fixed+1e-9 {
		t.Errorf("alive-ruin %.2f%% above the mortality-free ruin %.2f%%", alive, fixed)
	}
	if pct(r.Cards, "Still alive at horizon") <= 0 {
		t.Error("nobody survives to the horizon: the lifetime draw looks broken")
	}
}

// The curves endpoint returns safe-WR-vs-horizon and capital-vs-spending.
func TestCurves(t *testing.T) {
	pr := testParams()
	pr.NPaths = 300 // two solves per point: keep the test quick
	r := Curves(pr, nil)
	if !strings.HasPrefix(r.HorizonSVG, "<svg") {
		t.Fatalf("HorizonSVG missing: %.30q", r.HorizonSVG)
	}
	if !strings.HasPrefix(r.CapitalSVG, "<svg") {
		t.Fatalf("CapitalSVG missing: %.30q", r.CapitalSVG)
	}
}

// TestCurvesSharedDrawsMatchFreshDraws pins the prefix-sharing invariant in
// Curves: deduplicating draws across horizons and spending levels must produce
// byte-identical SVGs and notes to drawing fresh paths for every single point,
// regardless of GOMAXPROCS, panel length, or glidepath mode.
func TestCurvesSharedDrawsMatchFreshDraws(t *testing.T) {
	shortPanel := &scenario.Panel{
		Returns: [][]float64{make([]float64, 180)},
		Weights: []float64{1},
	}
	for i := range shortPanel.Returns[0] {
		shortPanel.Returns[0][i] = 0.004 + 0.02*math.Sin(float64(i)/5)
	}
	cases := []struct {
		name  string
		pr    Params
		panel *scenario.Panel
	}{
		{name: "parametric", pr: testParams(), panel: nil},
		{name: "panel-40y", pr: testParams(), panel: benchPanel()},
		{name: "panel-15y", pr: testParams(), panel: shortPanel},
		{name: "glidepath", pr: func() Params { p := testParams(); p.Glidepath = true; return p }(), panel: nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pr := tc.pr
			pr.NPaths = 120
			got := Curves(pr, tc.panel)

			// Independent per-point reference (no shared draws).
			const seed = uint64(7)
			target := pr.TargetRuin
			if target <= 0 {
				target = 0.05
			}
			paths := min(pr.NPaths, shapePaths)
			spends := curveSpends(pr.NeedAnnual)
			nh := len(curveHorizons)
			var notes []string
			series := []chart.XYSeries{
				{Name: "Central (Student-t)", Xs: make([]float64, nh), Ys: make([]float64, nh), Color: chart.PaletteColor(0)},
				{Name: "Broad-sample", Xs: make([]float64, nh), Ys: make([]float64, nh), Color: chart.PaletteColor(2)},
			}
			for i := range series {
				for j, years := range curveHorizons {
					q := pr
					q.Years = years
					p := fixedRule(q.plan())
					p.Monthly = false
					if i == 0 {
						hMu, hSigma, hDf := centralParams(q, tc.panel)
						p.Source = centralSource(q, hMu, hSigma, hDf, years)
					} else {
						p.Source = broadSampleSource(years)
					}
					draws, err := p.DrawContext(pr.computationContext(), paths, 1, seed)
					if err != nil {
						t.Fatalf("draw: %v", err)
					}
					safe, note := solveOnWorkers(pr.computationContext(), p, target, decumul.WithdrawalAxis(0, pr.Capital*0.15), draws, 1)
					if note != "" {
						notes = append(notes, fmt.Sprintf("%s, %dy: %s", series[i].Name, years, note))
					}
					series[i].Xs[j], series[i].Ys[j] = float64(years), safe.Solution/pr.Capital*100
				}
				series[i].Xs, series[i].Ys = definedPairs(series[i].Xs, series[i].Ys)
			}
			wantHorizon := darkMultiLine(
				chart.Options{Title: "Safe withdrawal rate vs horizon (at your target ruin)", Width: 720, Height: 360},
				"Horizon (years)", "Safe WR %", series,
				chart.Marker{Axis: 'x', Value: float64(pr.Years), Label: "your horizon"},
			)
			cMu, cSigma, cDf := centralParams(pr, tc.panel)
			xs, ys := make([]float64, len(spends)), make([]float64, len(spends))
			for j, sp := range spends {
				q := pr
				q.NeedAnnual = sp
				p := fixedRule(q.plan())
				p.Monthly = false
				p.Source = centralSource(q, cMu, cSigma, cDf, pr.Years)
				draws, err := p.DrawContext(pr.computationContext(), paths, 1, seed)
				if err != nil {
					t.Fatalf("draw cap: %v", err)
				}
				capRes, note := solveOnWorkers(pr.computationContext(), p, target, decumul.CapitalAxis(solveLo, solveHi), draws, 1)
				if note != "" {
					notes = append(notes, fmt.Sprintf("Spending %.0f: %s", sp, note))
				}
				xs[j], ys[j] = sp/1000, capRes.Solution/1e6
			}
			xs, ys = definedPairs(xs, ys)
			wantCapital := darkMultiLine(
				chart.Options{Title: "Capital required vs spending (central model, target ruin)", Width: 720, Height: 360},
				"Net spending k€/yr", "Required capital M€",
				[]chart.XYSeries{{Name: "", Xs: xs, Ys: ys, Color: chart.PaletteColor(0)}},
				chart.Marker{Axis: 'x', Value: pr.NeedAnnual / 1000, Label: "your plan"},
			)
			wantNote := strings.Join(notes, " ")
			if got.HorizonSVG != wantHorizon {
				t.Fatalf("HorizonSVG diverged from fresh-draw reference")
			}
			if got.CapitalSVG != wantCapital {
				t.Fatalf("CapitalSVG diverged from fresh-draw reference")
			}
			if got.Note != wantNote {
				t.Fatalf("Note = %q, want %q", got.Note, wantNote)
			}
			prev := runtime.GOMAXPROCS(1)
			single := Curves(pr, tc.panel)
			runtime.GOMAXPROCS(prev)
			if single != got {
				t.Fatalf("Curves differed between GOMAXPROCS=1 and GOMAXPROCS=%d", prev)
			}
		})
	}
}

// plan() must translate the envelope, ratchet, WR-trigger and schedule params
// into the decumul plan.
func TestPlanBuildsEnrichedPolicy(t *testing.T) {
	pr := testParams()
	pr.PEACapital = 175000
	pr.AVCapital = 50000
	pr.GainFrac = 0.4
	pr.Ratchet = true
	pr.WRTrigger = 0.036
	pr.SpendDrift = 0.003

	p := pr.plan()
	if len(p.Envelopes) != 3 {
		t.Fatalf("envelopes = %d, want 3 (CTO, PEA, AV)", len(p.Envelopes))
	}
	if p.Envelopes[0].Name != "CTO" || p.Envelopes[1].Name != "PEA" || p.Envelopes[2].Name != "AV" {
		t.Errorf("drain order = %v, want CTO, PEA, AV", []string{p.Envelopes[0].Name, p.Envelopes[1].Name, p.Envelopes[2].Name})
	}
	if p.Envelopes[1].Amount != 175000 {
		t.Errorf("PEA amount = %.0f, want 175000", p.Envelopes[1].Amount)
	}
	if p.Ratchet.Trigger == 0 || p.Ratchet.Step == 0 {
		t.Errorf("ratchet not configured: %+v", p.Ratchet)
	}
	if p.Flex.WRThreshold != 0.036 {
		t.Errorf("WRThreshold = %v, want 0.036", p.Flex.WRThreshold)
	}
	if len(p.SpendSchedule) != pr.Years {
		t.Errorf("schedule length = %d, want %d", len(p.SpendSchedule), pr.Years)
	}
}

// Without the new params, the plan keeps the legacy single sleeve and constant
// spending (no envelopes, no schedule, no ratchet).
func TestPlanLegacyDefaults(t *testing.T) {
	p := testParams().plan()
	if p.Envelopes != nil {
		t.Errorf("expected nil envelopes, got %+v", p.Envelopes)
	}
	if p.SpendSchedule != nil {
		t.Errorf("expected nil schedule")
	}
	if p.Ratchet.Trigger != 0 {
		t.Errorf("expected inactive ratchet")
	}
}
