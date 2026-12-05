package decumul

import (
	"fmt"
	"math"
	"strings"
)

// Validate checks a Plan for configuration mistakes that would otherwise be
// ignored silently or yield degenerate results: non-positive capital or
// horizon, non-finite inputs, missing or too-short return source, an Annuity
// configured without a Lifetime, invalid Envelope books, multiple mutually
// exclusive primary spending rules enabled at once, or Flex/Ratchet combined
// with a primary rule that overrides them (see [Plan.OverridesFlex]).
//
// Context-aware drivers ([Plan.DrawContext], [Plan.SimulateContext],
// [Plan.SolveWithContext]) call Validate automatically; [Plan.SimulateOnContext]
// and [Plan.RuinProbOnContext] run the same checks except Source presence
// (since pre-drawn returns are supplied directly).
func (p Plan) Validate() error { return p.validate(true) }

func (p Plan) validate(requireSource bool) error {
	finite := func(v float64) bool { return !math.IsNaN(v) && !math.IsInf(v, 0) }
	if !finite(p.Capital) || p.Capital <= 0 {
		return fmt.Errorf("decumul: capital must be finite and positive, got %v", p.Capital)
	}
	if !finite(p.NeedAnnual) || p.NeedAnnual < 0 {
		return fmt.Errorf("decumul: annual spending must be finite and nonnegative, got %v", p.NeedAnnual)
	}
	if p.Years <= 0 {
		return fmt.Errorf("decumul: years must be positive, got %d", p.Years)
	}
	if !finite(p.Inflation) || p.Inflation <= -1 {
		return fmt.Errorf("decumul: inflation must be finite and above -1, got %v", p.Inflation)
	}
	if requireSource {
		if p.Source == nil {
			return fmt.Errorf("decumul: plan has no return source")
		}
		if want := p.requiredPeriods(); want > 0 && p.Source.Len() < want {
			return fmt.Errorf("decumul: source yields %d periods, need at least %d", p.Source.Len(), want)
		}
	}
	if p.Annuity != nil && p.Lifetime == nil {
		return fmt.Errorf("decumul: Annuity requires Lifetime (without Lifetime an annuity is ignored)")
	}
	if err := p.validateEnvelopes(); err != nil {
		return err
	}
	if p.Percent < 0 || p.Percent >= 1 || !finite(p.Percent) {
		return fmt.Errorf("decumul: Percent must be a finite fraction in [0,1), got %v", p.Percent)
	}
	var active []string
	if p.Amortize {
		active = append(active, "Amortize")
	}
	if p.Percent > 0 {
		active = append(active, "Percent")
	}
	if p.Bounded.active() {
		active = append(active, "Bounded")
	}
	if p.RiskGuard.active() {
		active = append(active, "RiskGuard")
	}
	if p.Guard.active() {
		active = append(active, "Guard")
	}
	if len(active) > 1 {
		return fmt.Errorf("decumul: conflicting spending rules enabled simultaneously (%s); enable only one primary rule", strings.Join(active, ", "))
	}
	if p.OverridesFlex() {
		if p.Flex.Cut > 0 {
			return fmt.Errorf("decumul: Flex.Cut (%v) is ignored when %s is active; clear Flex or disable the overriding rule", p.Flex.Cut, active[0])
		}
		if p.Ratchet.active() {
			return fmt.Errorf("decumul: Ratchet is ignored when %s is active; clear Ratchet or disable the overriding rule", active[0])
		}
	}
	return nil
}
