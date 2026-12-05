package decumul_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/bpineau/pofo/pkg/decumul"
	"github.com/bpineau/pofo/pkg/scenario"
)

func TestPlanValidate(t *testing.T) {
	base := decumul.Plan{
		Capital:    1_000_000,
		NeedAnnual: 40_000,
		Years:      30,
		Source:     scenario.ParametricSource{Mu: 0.04, Sigma: 0.12, Df: 5, Periods: 30},
	}
	if err := base.Validate(); err != nil {
		t.Fatalf("valid plan rejected: %v", err)
	}

	noSrc := base
	noSrc.Source = nil
	if err := noSrc.Validate(); err == nil {
		t.Fatal("nil source must fail Validate")
	}

	annuityNoLife := base
	annuityNoLife.Annuity = &decumul.Annuity{}
	if err := annuityNoLife.Validate(); err == nil || !strings.Contains(err.Error(), "Lifetime") {
		t.Fatalf("Annuity without Lifetime = %v, want Lifetime error", err)
	}

	conflict := base
	conflict.Percent = 0.04
	conflict.Guard = decumul.Guardrails{Upper: 0.05, Lower: 0.03, Cut: 0.10, Raise: 0.10}
	if err := conflict.Validate(); err == nil || !strings.Contains(err.Error(), "conflicting") {
		t.Fatalf("conflicting rules = %v, want conflict error", err)
	}

	flexOverride := base
	flexOverride.Guard = decumul.Guardrails{Upper: 0.05, Lower: 0.03, Cut: 0.10, Raise: 0.10}
	flexOverride.Flex = decumul.FlexRule{Threshold: 0.20, Cut: 0.15}
	if err := flexOverride.Validate(); err == nil || !strings.Contains(err.Error(), "Flex.Cut") {
		t.Fatalf("Flex with overriding rule = %v, want Flex.Cut error", err)
	}

	ratchetOverride := base
	ratchetOverride.Amortize = true
	ratchetOverride.AmortReturn = 0.03
	ratchetOverride.Ratchet = decumul.Ratchet{Trigger: 1.2, Step: 2000}
	if err := ratchetOverride.Validate(); err == nil || !strings.Contains(err.Error(), "Ratchet") {
		t.Fatalf("Ratchet with overriding rule = %v, want Ratchet error", err)
	}

	// Context-aware drivers must enforce Validate automatically.
	ctx := context.Background()
	d, err := base.DrawContext(ctx, 10, 1, 7)
	if err != nil {
		t.Fatalf("base.DrawContext: %v", err)
	}
	for name, bad := range map[string]decumul.Plan{
		"conflict":        conflict,
		"flexOverride":    flexOverride,
		"ratchetOverride": ratchetOverride,
		"annuityNoLife":   annuityNoLife,
	} {
		if _, err := bad.DrawContext(ctx, 10, 1, 7); err == nil {
			t.Errorf("%s: DrawContext accepted invalid plan", name)
		}
		if _, err := bad.SimulateOnContext(ctx, d, 1); err == nil {
			t.Errorf("%s: SimulateOnContext accepted invalid plan", name)
		}
		if _, err := bad.RuinProbOnContext(ctx, d, 1); err == nil {
			t.Errorf("%s: RuinProbOnContext accepted invalid plan", name)
		}
		if _, err := bad.SolveWithContext(ctx, 0.05, decumul.WithdrawalAxis(10_000, 60_000), 10, 1, 7, decumul.SolveOptions{}); err == nil {
			t.Errorf("%s: SolveWithContext accepted invalid plan", name)
		}
	}
}

func ExamplePlan_Validate() {
	plan := decumul.Plan{
		Capital:    1_000_000,
		NeedAnnual: 35_000,
		Years:      30,
		Source:     scenario.ParametricSource{Mu: 0.04, Sigma: 0.12, Df: 5, Periods: 30},
	}
	fmt.Println(plan.Validate() == nil)
	// Output:
	// true
}
