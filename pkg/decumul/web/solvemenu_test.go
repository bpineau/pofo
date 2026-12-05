package web

import (
	"strings"
	"testing"
)

// At a comfortable spend the target is already met, so the menu reports the
// spending headroom (a single "Room to spare" option) rather than the nonsense
// reach-the-target levers (a 0% cut, a 0-year buffer).
func TestSolveMenuComfortable(t *testing.T) {
	pr := Params{Capital: 2_000_000, NeedAnnual: 40000, Years: 30,
		Mu: 0.05, Sigma: 0.11, Df: 5, TaxRate: 0.30, NPaths: 2000, TargetRuin: 0.05}

	m := SolveMenu(pr, nil)

	if !m.Met || m.CurrentRuin > m.TargetRuin {
		t.Errorf("expected the target met at a comfortable spend (ruin %.3f, target %.3f)", m.CurrentRuin, m.TargetRuin)
	}
	if len(m.Options) != 1 || m.Options[0].Lever != "Room to spare" {
		t.Fatalf("expected a single headroom option, got %+v", m.Options)
	}
}

// At an aggressive spend the target is missed, and the "spend less" lever offers
// a safe spend strictly below the plan to reach it.
func TestSolveMenuAggressiveSpendLessHelps(t *testing.T) {
	pr := Params{Capital: 1_000_000, NeedAnnual: 60000, Years: 40,
		Mu: 0.05, Sigma: 0.11, Df: 5, TaxRate: 0.30, NPaths: 2000, TargetRuin: 0.05}

	m := SolveMenu(pr, nil)

	if m.CurrentRuin <= m.TargetRuin {
		t.Fatalf("test setup: 6%% spend should miss a 5%% target (current %.3f)", m.CurrentRuin)
	}
	spend := m.Options[0]
	if spend.Lever != "Spend less" || !spend.OK {
		t.Errorf("first option should be a reachable spend-less lever, got %+v", spend)
	}
}

// Under an adaptive rule:
//   - when the adaptive rule meets the target above the fixed-rule safe spend,
//     the menu does not falsely label the lower fixed-rule spend "Room to spare";
//   - when the adaptive rule misses the target, the downturn-cut lever solves
//     on the fixed rule and labels itself as switching to the fixed rule.
func TestSolveMenuAdaptiveRules(t *testing.T) {
	met := Params{
		Capital: 1_000_000, NeedAnnual: 45_000, Years: 40,
		Mu: 0.05, Sigma: 0.11, Df: 5, TaxRate: 0.30, NPaths: 1500, TargetRuin: 0.05,
		Guardrails: true,
	}
	m := SolveMenu(met, nil)
	if !m.Met {
		t.Fatalf("expected unfloored guardrails at 4.5%% to meet 5%% ruin target, got %.3f", m.CurrentRuin)
	}
	if len(m.Options) != 1 || m.Options[0].Lever != "Target met (adaptive)" {
		t.Errorf("expected adaptive target-met option, got %+v", m.Options)
	}

	missed := Params{
		Capital: 1_000_000, NeedAnnual: 38_000, Years: 40,
		Mu: 0.05, Sigma: 0.11, Df: 5, TaxRate: 0.30, NPaths: 1500, TargetRuin: 0.05,
		Guardrails: true, GKFloor: 0.95,
	}
	m2 := SolveMenu(missed, nil)
	if m2.Met {
		t.Fatalf("test setup: floored 95%% guardrails at 3.8%% should miss 5%% target, got %.3f", m2.CurrentRuin)
	}
	var flexOpt *SolverOption
	for i := range m2.Options {
		if strings.Contains(m2.Options[i].Lever, "downturn cut") {
			flexOpt = &m2.Options[i]
		}
	}
	if flexOpt == nil || !flexOpt.OK || !strings.Contains(flexOpt.Text, "Switch to the fixed rule") {
		t.Errorf("expected reachable fixed-rule downturn-cut switch lever, got %+v", m2.Options)
	}
}
