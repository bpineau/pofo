package web

import (
	"context"
	"fmt"

	"github.com/bpineau/pofo/pkg/decumul"
	"github.com/bpineau/pofo/pkg/scenario"
)

// SolverOption is one controllable way to reach the target ruin: the lever, a
// human-readable instruction, and whether the target is reachable through it
// alone.
type SolverOption struct {
	Lever  string              `json:"lever"`            // what is moved (spend, capital, buffer, flex...)
	Text   string              `json:"text"`             // the instruction, for a human
	OK     bool                `json:"ok"`               // the target is reachable through this lever alone
	Status decumul.SolveStatus `json:"status,omitempty"` // bounded-search status, absent for the buffer grid
}

// SolverMenu answers "what do I need to keep ruin at my target?" per controllable
// lever, under the calibrated central (Student-t) model: the menu of equivalent
// ways to get there, rather than a single number. It evaluates at the user's
// planned spend, so the flex and buffer options keep that spend and change
// something else instead.
//
// When the plan already meets the target (Met), the levers to reach it would all
// collapse to "no change" (a 0% cut, a 0-year buffer), which reads as nonsense;
// the menu then reports the headroom instead: how much more could be spent while
// still meeting the target.
type SolverMenu struct {
	TargetRuin  float64        `json:"targetRuin"`  // the ruin target (fraction)
	CurrentRuin float64        `json:"currentRuin"` // ruin at the planned spend (fraction)
	Met         bool           `json:"met"`         // the plan already meets the target
	Options     []SolverOption `json:"options"`     // one per lever
}

// bufferCandidates are the buffer-years tried when solving the buffer lever.
var bufferCandidates = []float64{0, 1, 2, 3, 4, 5, 6, 8, 10}

// SolveMenu computes the per-lever menu for the central model. Capital, spend
// and allocation stay as the user set them except for the one lever each option
// varies.
func SolveMenu(pr Params, panel *scenario.Panel) SolverMenu {
	if pr.NPaths == 0 {
		pr.NPaths = 2000
	}
	target := pr.TargetRuin
	if target <= 0 {
		target = 0.05
	}
	const seed = uint64(7)

	base := pr.plan()
	base.Monthly = false
	base.Source = pr.detailSource(panel, pr.Years)

	// Every figure below varies a spending rule, the buffer or a cut, never the
	// return model, so they all read one set of drawn paths.
	ctx := pr.computationContext()
	draws, err := base.DrawContext(ctx, pr.NPaths, simWorkers, seed)
	if err != nil {
		return SolverMenu{}
	}
	menu := SolverMenu{TargetRuin: target}
	menu.CurrentRuin, err = base.RuinProbOnContext(ctx, draws, simWorkers)
	if err != nil {
		return SolverMenu{}
	}
	menu.Met = menu.CurrentRuin <= target

	// The safe spend at the target on the fixed rule (no flex/guardrails), the
	// monotonic and conventional safe withdrawal. Above the plan when the target
	// is already met on the fixed rule (headroom), below it when the plan is too
	// aggressive. When the target is missed, the two other levers are solved
	// alongside it.
	var safe float64
	var safeResult decumul.SolveResult
	var safeNote string
	var flex, buffer SolverOption
	adaptive := hasOverridingRule(base)
	flexBase := fixedRule(base)
	flexBase.Flex.Threshold = 0.20
	levers := []func(){
		func() {
			safeResult, safeNote = solveOn(ctx, fixedRule(base), target, decumul.WithdrawalAxis(0, pr.Capital*0.15), draws)
			safe = safeResult.Solution
		},
		// Temporary downturn cut (flex): keep the spend, accept a reversible cut
		// on the fixed rule (flex is overridden by adaptive rules in the kernel).
		func() {
			cut, note := solveOn(ctx, flexBase, target, decumul.FlexCutAxis(0, 0.60), draws)
			flex = flexOption(cut, note, adaptive)
		},
		// Buffer: keep the spend, hold N years of cash (scan; ruin is non-monotonic).
		func() { buffer = bufferOption(ctx, base, target, draws) },
	}
	if menu.Met {
		levers = levers[:1]
	}
	concurrently(len(levers), func(i int) { levers[i]() })
	if safeNote != "" {
		menu.Options = append(menu.Options, SolverOption{Lever: "Fixed-rule spending", Text: safeNote, OK: safeResult.Status == decumul.SolveBoundarySatisfies, Status: safeResult.Status})
		if !menu.Met {
			menu.Options = append(menu.Options, flex, buffer)
		}
		return menu
	}

	wrPct := func(spend float64) string {
		if pr.Capital <= 0 {
			return "n/a"
		}
		return fmt.Sprintf("%.1f%%", spend/pr.Capital*100)
	}

	// Met: the reach-the-target levers would all read "no change" (a 0% cut, a
	// 0-year buffer), so report the spending headroom instead of a nonsense menu.
	// When an adaptive rule met the target above the fixed-rule safe spend, say
	// so rather than reporting a lower number as "Room to spare".
	if menu.Met {
		if adaptive && safe < pr.NeedAnnual {
			menu.Options = append(menu.Options, SolverOption{
				Lever: "Target met (adaptive)", OK: true,
				Text: fmt.Sprintf("Your adaptive rule meets the target at %.0f k€/yr (%s); the fixed-rule safe spend is %.0f k€/yr (%s)",
					pr.NeedAnnual/1000, wrPct(pr.NeedAnnual), safe/1000, wrPct(safe)),
			})
			return menu
		}
		menu.Options = append(menu.Options, SolverOption{
			Lever: "Room to spare", OK: true,
			Text: fmt.Sprintf("You could spend up to %.0f k€/yr (%s) and still meet the target (you plan %.0f k€, %s)",
				safe/1000, wrPct(safe), pr.NeedAnnual/1000, wrPct(pr.NeedAnnual)),
		})
		return menu
	}

	// Missed: the equivalent ways to bring ruin down to the target.
	menu.Options = append(menu.Options, SolverOption{
		Lever: "Spend less", OK: true,
		Text: fmt.Sprintf("Spend down to %.0f k€/yr (%s) instead of %.0f k€ (%s)",
			safe/1000, wrPct(safe), pr.NeedAnnual/1000, wrPct(pr.NeedAnnual)),
	})

	menu.Options = append(menu.Options, flex, buffer)
	return menu
}

// hasOverridingRule reports whether p carries a spending rule that takes
// precedence over FlexRule and Ratchet in the kernel.
func hasOverridingRule(p decumul.Plan) bool {
	return p.Amortize ||
		p.Bounded.Pct > 0 ||
		p.Percent > 0 ||
		(p.Guard.Upper > 0 && (p.Guard.Cut > 0 || p.Guard.Raise > 0)) ||
		(len(p.RiskGuard.SafeWR) > 0 && p.RiskGuard.Band > 0 && (p.RiskGuard.Cut > 0 || p.RiskGuard.Raise > 0))
}

// flexOption describes the smallest downturn cut reaching the target, checking
// reachability at the solved depth. When an overriding adaptive rule is active,
// it labels the lever honestly as switching to the fixed rule with a cut.
func flexOption(cut decumul.SolveResult, note string, adaptive bool) SolverOption {
	lever := "Cut in downturns"
	if adaptive {
		lever = "Fixed rule + downturn cut"
	}
	if cut.Status != decumul.SolveSolved {
		return SolverOption{Lever: lever, OK: cut.Status == decumul.SolveBoundarySatisfies, Status: cut.Status, Text: note}
	}
	if adaptive {
		return SolverOption{Lever: lever, OK: true, Status: cut.Status,
			Text: fmt.Sprintf("Switch to the fixed rule with up to a %.0f%% cut in downturns (drawdowns over 20%%)", cut.Solution*100)}
	}
	return SolverOption{Lever: lever, OK: true, Status: cut.Status,
		Text: fmt.Sprintf("Keep the spend but accept up to a %.0f%% cut in downturns (drawdowns over 20%%)", cut.Solution*100)}
}

// bufferOption finds the smallest cash buffer (in years) that reaches the target
// at the current spend, or reports it is not reachable by buffer alone.
func bufferOption(ctx context.Context, p decumul.Plan, target float64, draws decumul.Draws) SolverOption {
	for _, years := range bufferCandidates {
		q := p
		q.Buffer.Years = years
		ruin, err := q.RuinProbOnContext(ctx, draws, simWorkers)
		if err != nil {
			return SolverOption{}
		}
		if ruin <= target {
			return SolverOption{Lever: "Cash buffer", OK: true,
				Text: fmt.Sprintf("Keep the spend but hold a %.0f-year cash buffer", years)}
		}
	}
	return SolverOption{Lever: "Cash buffer", OK: false,
		Text: "A cash buffer up to 10 years does not reach the target alone"}
}
