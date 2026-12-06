package web

import (
	"github.com/bpineau/pofo/pkg/chart"
	"github.com/bpineau/pofo/pkg/scenario"
)

// FrontierResult is the ruin-vs-withdrawal-rate chart: one curve per model, with
// markers at the user's planned rate and the target ruin. It shows the slope of
// risk (how fast ruin rises as you spend more) and where the plan sits across
// models, rather than a single point.
type FrontierResult struct {
	SVG  string `json:"frontierSvg"` // the section's chart
	Note string `json:"note"`        // caveat; "" when none
}

// frontierWRs are the withdrawal rates (fractions of capital) sampled along the
// frontier's x-axis.
var frontierWRs = []float64{0.02, 0.025, 0.03, 0.035, 0.04, 0.045, 0.05, 0.055, 0.06, 0.065, 0.07}

// Frontier sweeps each model's ruin across withdrawal rates and renders them
// together. The y-axis is ruin %, the x-axis the withdrawal rate %.
func Frontier(pr Params, panel *scenario.Panel) FrontierResult {
	if pr.NPaths == 0 {
		pr.NPaths = 2000
	}
	if pr.Capital <= 0 {
		return FrontierResult{Note: "set a capital"}
	}
	base := pr.plan()
	base.Monthly = false
	paths := min(pr.NPaths, shapePaths)

	models := modelSources(pr, panel)
	series := make([]chart.XYSeries, len(models))
	// One color per model, chosen as a set so the curves stay tellable apart
	// (chart.PaletteFor), not as a running index into the palette.
	pal := chart.PaletteFor(len(models))
	concurrently(len(models), func(i int) {
		ns := models[i]
		// Only NeedAnnual (and the guardrails band) vary along a model's curve;
		// the Source is fixed, so draw its paths once and replay them at every
		// withdrawal rate instead of re-sampling eleven times.
		mp := base
		mp.Source = ns.source
		ctx := pr.computationContext()
		draws, err := mp.DrawContext(ctx, paths, simWorkers(), 7)
		if err != nil {
			return
		}
		xs := make([]float64, len(frontierWRs))
		ys := make([]float64, len(frontierWRs))
		for j, wr := range frontierWRs {
			// Rebuild the candidate plan from Params so every spend-anchored
			// policy field (Guard Floor/Cap/NetOfIncome, RiskGuard Floor/Cap,
			// Bounded Pct, Percent, Ratchet, Envelopes) follows wr. Reuse the
			// precomputed RiskGuard table, which is scale-invariant and does
			// not depend on NeedAnnual.
			q := pr
			q.NeedAnnual = wr * pr.Capital
			if q.Percent > 0 {
				q.Percent = wr
			}
			q.RiskGuard = false // avoid rebuilding the safe-rate table per point
			p := q.plan()
			p.Monthly = false
			p.Source = ns.source
			if pr.RiskGuard && pr.Capital > 0 {
				p.RiskGuard = base.RiskGuard
				p.RiskGuard.Floor = q.GKFloor * q.NeedAnnual
				p.RiskGuard.Cap = q.raiseCap()
			}
			xs[j] = wr * 100
			ruin, err := p.RuinProbOnContext(ctx, draws, simWorkers())
			if err != nil {
				return
			}
			ys[j] = ruin * 100
		}
		series[i] = chart.XYSeries{Name: ns.name, Xs: xs, Ys: ys, Color: pal[i]}
	})

	target := pr.TargetRuin
	if target <= 0 {
		target = 0.05
	}
	svg := darkMultiLine(
		chart.Options{Title: "Ruin vs withdrawal rate", Width: 720, Height: 360}, "Withdrawal rate %", "Ruin %", series,
		chart.Marker{Axis: 'x', Value: pr.NeedAnnual / pr.Capital * 100, Label: "your plan"},
		chart.Marker{Axis: 'y', Value: target * 100, Label: "target"},
	)
	return FrontierResult{SVG: svg}
}
