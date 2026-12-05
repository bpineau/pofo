package web

import (
	"fmt"
	"math"
	"strings"

	"github.com/bpineau/pofo/pkg/chart"
	"github.com/bpineau/pofo/pkg/decumul"
	"github.com/bpineau/pofo/pkg/scenario"
)

// CurvesResult carries the two planning curves: the safe withdrawal rate as
// the horizon stretches (how much a longer retirement costs), and the capital
// required at the target ruin as the planned spending moves (what one more
// k€/yr of lifestyle costs in capital).
type CurvesResult struct {
	HorizonSVG string `json:"horizonSvg"` // safe withdrawal rate against the horizon
	CapitalSVG string `json:"capitalSvg"` // required capital against the planned spend
	Note       string `json:"note"`       // caveat; "" when none
}

// curveHorizons are the retirement lengths sampled on the safe-WR curve.
var curveHorizons = []int{25, 30, 35, 40, 45, 50, 55, 60}

// Curves computes both planning curves on the fixed rule (the conventional
// definition of a safe withdrawal), for the central and the broad-sample
// models so the epistemic spread stays visible.
func Curves(pr Params, panel *scenario.Panel) CurvesResult {
	if pr.NPaths == 0 {
		pr.NPaths = 2000
	}
	target := pr.TargetRuin
	if target <= 0 {
		target = 0.05
	}
	const seed = uint64(7)
	paths := min(pr.NPaths, shapePaths)

	// Safe WR vs horizon, central Student-t and broad-sample regime curves.
	// slot pins each model to its hero-strip palette slot (Student-t 0,
	// Broad-sample 2) so a model keeps its color across every chart.
	type curveModel struct {
		name   string
		slot   int
		source func(q Params, years int) scenario.Source
	}
	models := []curveModel{
		{"Central (Student-t)", 0, func(q Params, years int) scenario.Source {
			hMu, hSigma, hDf := centralParams(q, panel)
			return centralSource(q, hMu, hSigma, hDf, years)
		}},
		{"Broad-sample", 2, func(_ Params, years int) scenario.Source {
			return broadSampleSource(years)
		}},
	}
	spends := curveSpends(pr.NeedAnnual)
	// Every point of both curves is its own solve, independent of the others,
	// so they all run at once (concurrently).
	nh := len(curveHorizons)
	notes := make([]string, len(models)*nh+len(spends))
	series := make([]chart.XYSeries, len(models))
	for i, m := range models {
		series[i] = chart.XYSeries{Name: m.name, Xs: make([]float64, nh), Ys: make([]float64, nh), Color: chart.PaletteColor(m.slot)}
	}
	concurrently(len(models)*nh, func(k int) {
		i, j := k/nh, k%nh
		years := curveHorizons[j]
		if pr.Capital <= 0 {
			series[i].Xs[j], series[i].Ys[j] = float64(years), math.NaN()
			return
		}
		q := pr
		q.Years = years
		p := fixedRule(q.plan())
		p.Monthly = false
		p.Source = models[i].source(q, years)
		draws, err := p.DrawContext(pr.computationContext(), paths, simWorkers, seed)
		if err != nil {
			return
		}
		safe, note := solveOn(pr.computationContext(), p, target, decumul.WithdrawalAxis(0, pr.Capital*0.15), draws)
		if note != "" {
			notes[k] = fmt.Sprintf("%s, %dy: %s", models[i].name, years, note)
		}
		series[i].Xs[j], series[i].Ys[j] = float64(years), safe.Solution/pr.Capital*100
	})
	for i := range series {
		series[i].Xs, series[i].Ys = definedPairs(series[i].Xs, series[i].Ys)
	}
	horizonSVG := darkMultiLine(
		chart.Options{Title: "Safe withdrawal rate vs horizon (at your target ruin)", Width: 720, Height: 360},
		"Horizon (years)", "Safe WR %", series,
		chart.Marker{Axis: 'x', Value: float64(pr.Years), Label: "your horizon"},
	)

	// Required capital vs annual spending, central model, at the target ruin.
	cMu, cSigma, cDf := centralParams(pr, panel)
	xs := make([]float64, len(spends))
	ys := make([]float64, len(spends))
	concurrently(len(spends), func(j int) {
		q := pr
		q.NeedAnnual = spends[j]
		p := fixedRule(q.plan())
		p.Monthly = false
		p.Source = centralSource(q, cMu, cSigma, cDf, pr.Years)
		// Ruin falls as capital rises: the smallest capital meeting the target.
		draws, err := p.DrawContext(pr.computationContext(), paths, simWorkers, seed)
		if err != nil {
			return
		}
		axis := decumul.CapitalAxis(solveLo, solveHi)
		if q.PEACapital > 0 || q.AVCapital > 0 {
			// Keep fixed PEA/AV euro amounts instead of scaling them pro-rata.
			axis.Apply = func(base decumul.Plan, v float64) decumul.Plan {
				cq := q
				cq.Capital = v
				base.Capital = v
				base.Envelopes = cq.envelopes()
				return base
			}
		}
		cap, note := solveOn(pr.computationContext(), p, target, axis, draws)
		if note != "" {
			notes[len(models)*nh+j] = fmt.Sprintf("Spending %.0f: %s", spends[j], note)
		}
		xs[j], ys[j] = spends[j]/1000, cap.Solution/1e6
	})
	xs, ys = definedPairs(xs, ys)
	capitalSVG := darkMultiLine(
		chart.Options{Title: "Capital required vs spending (central model, target ruin)", Width: 720, Height: 360},
		"Net spending k€/yr", "Required capital M€",
		[]chart.XYSeries{{Name: "", Xs: xs, Ys: ys, Color: chart.PaletteColor(0)}},
		chart.Marker{Axis: 'x', Value: pr.NeedAnnual / 1000, Label: "your plan"},
	)
	var limitations []string
	for _, note := range notes {
		if note != "" {
			limitations = append(limitations, note)
		}
	}
	return CurvesResult{HorizonSVG: horizonSVG, CapitalSVG: capitalSVG, Note: strings.Join(limitations, " ")}
}

// curveSpends builds nine evenly spaced spending levels centred on the user's
// planned NeedAnnual so plans below 36 k€/yr (such as the default 24 k€/yr)
// or above 84 k€/yr stay inside the required-capital curve.
func curveSpends(need float64) []float64 {
	if need <= 0 {
		return []float64{36000, 42000, 48000, 54000, 60000, 66000, 72000, 78000, 84000}
	}
	step := math.Round(need*0.125/1000) * 1000
	if step < 1000 {
		step = 1000
	}
	center := math.Round(need/1000) * 1000
	if center < 5*step {
		center = 5 * step
	}
	out := make([]float64, 9)
	for i := range out {
		out[i] = center + float64(i-4)*step
	}
	return out
}

func definedPairs(xs, ys []float64) ([]float64, []float64) {
	x, y := make([]float64, 0, len(xs)), make([]float64, 0, len(ys))
	for i, v := range ys {
		if !math.IsNaN(v) && !math.IsInf(v, 0) {
			x = append(x, xs[i])
			y = append(y, v)
		}
	}
	return x, y
}
