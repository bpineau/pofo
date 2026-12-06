package web

import (
	"fmt"
	"slices"
	"sort"

	"github.com/bpineau/pofo/pkg/chart"
	"github.com/bpineau/pofo/pkg/decumul"
	"github.com/bpineau/pofo/pkg/scenario"
)

// SensitivityResult is the "greeks" chart: the change in ruin (percentage
// points) from nudging one controllable lever at a time, under the central
// model. It answers "what is the most effective way to make my plan robust?".
type SensitivityResult struct {
	SVG  string `json:"sensitivitySvg"` // the section's chart
	Note string `json:"note"`           // caveat; "" when none
}

// Sensitivity nudges each lever once and measures the resulting change in ruin,
// at the user's planned spend under the calibrated central Student-t. Bars are
// signed: negative (green) lowers ruin, positive (red) raises it.
func Sensitivity(pr Params, panel *scenario.Panel) SensitivityResult {
	if pr.NPaths == 0 {
		pr.NPaths = 2000
	}
	const seed = uint64(7)
	base := pr.plan()
	base.Monthly = false
	base.Source = pr.detailSource(panel, pr.Years)
	// Every nudge below keeps the same Source (they move capital, horizon, a
	// spending rule or a cashflow, never the return model), so the paths drawn
	// from base serve the baseline and all nudges: draw once, replay per lever.
	// Sharing the paths also makes each ruin delta a paired difference, so the
	// common Monte-Carlo noise cancels out of the bars.
	paths := min(pr.NPaths, shapePaths)
	ctx := pr.computationContext()
	draws, err := base.DrawContext(ctx, paths, simWorkers(), seed)
	if err != nil {
		return SensitivityResult{Note: err.Error()}
	}
	baseRuin, err := base.RuinProbOnContext(ctx, draws, simWorkers())
	if err != nil {
		return SensitivityResult{Note: err.Error()}
	}

	// Each nudge is a single-lever change. The source's path length (Periods) is
	// at least Years, so shortening the horizon needs no source rebuild.
	rebuild := func(q Params) decumul.Plan {
		q.RiskGuard = false // reuse base's precomputed safe-rate table below
		p := q.plan()
		p.Monthly = false
		p.Source = base.Source
		if pr.RiskGuard && q.Capital > 0 {
			p.RiskGuard = base.RiskGuard
			p.RiskGuard.Floor = q.GKFloor * q.NeedAnnual
			p.RiskGuard.Cap = q.raiseCap()
		}
		return p
	}
	type nudge struct {
		label string
		apply func(decumul.Plan) decumul.Plan
	}
	nudges := []nudge{
		{"Spend -5 k€/yr", func(_ decumul.Plan) decumul.Plan {
			q := pr
			q.NeedAnnual = max(0, q.NeedAnnual-5000)
			return rebuild(q)
		}},
		{"Capital +100 k€", func(_ decumul.Plan) decumul.Plan {
			q := pr
			q.Capital += 100000
			return rebuild(q)
		}},
		// Floored at zero: a horizon shorter than the nudge would otherwise
		// hand the kernel a negative year count, which is not a shorter plan
		// but an invalid one (it panics allocating the path).
		{"Horizon -5 y", func(p decumul.Plan) decumul.Plan {
			p.Years = max(0, p.Years-5)
			p.RiskGuard = shortenedTable(p.RiskGuard, 5)
			return p
		}},
		{"Buffer +2 y", func(_ decumul.Plan) decumul.Plan {
			q := pr
			q.BufferYears += 2
			return rebuild(q)
		}},
		{"Pension +500 €/m", func(p decumul.Plan) decumul.Plan {
			p.Cashflows = append(slices.Clip(p.Cashflows), decumul.Cashflow{FromYear: pr.PensionYear, Annual: 6000, Drift: pr.PensionDrift})
			return p
		}},
		{"Side income 12 k€ ×8 y", func(p decumul.Plan) decumul.Plan {
			p.Cashflows = append(slices.Clip(p.Cashflows), decumul.Cashflow{FromYear: 0, ToYear: 8, Annual: 12000})
			return p
		}},
		// No annuity lever here, deliberately. Every bar above is a paired
		// delta in the SAME fixed-horizon ruin on the SAME draws, which is what
		// makes them comparable to each other. An annuity has no price and
		// nothing to insure under a fixed horizon (see annuity.go), so its bar
		// would either read zero or read the free lunch of an income paid past
		// the date it was priced to; measuring it properly means a different
		// kernel and a different definition of ruin, which cannot share this
		// axis. The lifecycle view carries that measurement, before and after,
		// as its own readout.
	}
	var note string
	if base.OverridesFlex() {
		note = "Downturn-cut and ratchet levers are omitted: overridden by the active spending rule."
	} else {
		// Never reduce an existing stronger downturn cut.
		if pr.FlexCut < 0.20 {
			nudges = append(nudges, nudge{"Cut 20% in downturns", func(p decumul.Plan) decumul.Plan {
				p.Flex.Threshold = 0.20
				p.Flex.Cut = 0.20
				return p
			}})
		}
		nudges = append(nudges,
			nudge{"Also cut above WR 3.6%", func(p decumul.Plan) decumul.Plan {
				p.Flex.WRThreshold = 0.036
				if p.Flex.Cut == 0 {
					p.Flex.Cut = 0.15
				}
				return p
			}},
			nudge{"Ratchet lifestyle up when rich", func(p decumul.Plan) decumul.Plan {
				p.Ratchet = decumul.Ratchet{Trigger: 1.2, Step: 0.10 * p.NeedAnnual, Cap: 1.2 * p.NeedAnnual, Cooldown: 2, MaxWR: 0.022}
				return p
			}},
		)
	}

	bars := make([]chart.Bar, len(nudges))
	concurrently(len(nudges), func(i int) {
		ruin, err := nudges[i].apply(base).RuinProbOnContext(ctx, draws, simWorkers())
		if err != nil {
			return
		}
		d := (ruin - baseRuin) * 100
		bars[i] = chart.Bar{Label: nudges[i].label, Value: d, Text: signedPP(d)}
	})
	// Most ruin-reducing levers first (most negative at the top).
	sort.SliceStable(bars, func(i, j int) bool { return bars[i].Value < bars[j].Value })

	svg := darkHbars(chart.Options{Title: "One change at a time", XLabel: "change in ruin, percentage points",
		Width: 720, Height: 380}, bars)
	return SensitivityResult{SVG: svg, Note: note}
}

// shortenedTable re-indexes the risk guardrail's safe-rate table for a plan
// whose horizon is n years shorter.
//
// The table is indexed by PLAN YEAR and holds the rate still safe for the
// horizon REMAINING there (safeRateTable builds entry k for Years-k years
// left), so shortening the plan without shifting the table leaves every year
// quoting the rate of a retirement five years longer than the one being
// simulated, and the shortfall compounds toward the end: the last year of a
// 37-year plan would be banded at the 6-years-left rate instead of the
// 1-year-left one. Reading it that way turned the "Horizon -5 y" bar into the
// page's most effective lever, -24.8 points of ruin where the honest answer is
// -1.3, because the stale band made the rule cut early and hard. Entry k+n is
// exactly the rate the shortened plan wants at year k.
func shortenedTable(g decumul.RiskGuardrails, n int) decumul.RiskGuardrails {
	if n < len(g.SafeWR) {
		g.SafeWR = g.SafeWR[n:]
	}
	return g
}

// signedPP formats a percentage-point delta with an explicit sign.
func signedPP(pp float64) string { return fmt.Sprintf("%+.1fpp", pp) }
