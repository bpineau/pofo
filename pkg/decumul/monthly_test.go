package decumul

import (
	"context"
	"math"
	"slices"
	"testing"

	"github.com/bpineau/pofo/pkg/scenario"
)

// zeros returns n zero monthly returns.
func zeros(n int) scenario.Sequence { return make(scenario.Sequence, n) }

// With zero returns, no tax and no buffer, monthly withdrawals of NeedAnnual/12
// deplete the capital on the same schedule as the annual kernel.
func TestRunPathMonthlyDepletion(t *testing.T) {
	p := Plan{Capital: 100000, NeedAnnual: 25000, Years: 5, Tax: CTOFlatTax{Rate: 0}}
	res := p.RunPathMonthly(zeros(5*12), Lives{})
	if !res.Ruined {
		t.Errorf("expected ruin: 100k - 5*25k < 0")
	}
	if len(res.Wealth) != 6 {
		t.Fatalf("Wealth len = %d, want 6 (annual granularity)", len(res.Wealth))
	}
	if math.Abs(res.Wealth[0]-100000) > 1e-6 {
		t.Errorf("Wealth[0] = %.0f, want 100000", res.Wealth[0])
	}
}

// The growth sleeve compounds one monthly return per step: with no withdrawals
// and no buffer, a year of +1%/month ends at capital × 1.01¹².
func TestRunPathMonthlyGrowthCompounding(t *testing.T) {
	p := Plan{Capital: 100000, NeedAnnual: 0, Years: 1, Tax: CTOFlatTax{Rate: 0}}
	seq := scenario.Sequence{0.01, 0.01, 0.01, 0.01, 0.01, 0.01, 0.01, 0.01, 0.01, 0.01, 0.01, 0.01}
	res := p.RunPathMonthly(seq, Lives{})
	want := 100000 * math.Pow(1.01, 12)
	if math.Abs(res.Wealth[1]-want) > 1e-6 {
		t.Errorf("Wealth[1] = %.2f, want %.2f", res.Wealth[1], want)
	}
}

// The buffer's annual real return is applied monthly as its 12th root, so an
// all-buffer year compounds to exactly the annual figure.
func TestRunPathMonthlyBufferCompounding(t *testing.T) {
	p := Plan{
		Capital:    100000,
		NeedAnnual: 24000,
		Years:      1,
		// A pension fully covers the need (net need 0), and Years×Need > capital
		// so the whole capital is the buffer: it compounds untouched.
		Cashflows: []Cashflow{{FromYear: 0, Annual: 24000}},
		Buffer:    BufferSleeve{Years: 100, RealReturn: 0.1268},
		Tax:       CTOFlatTax{Rate: 0},
	}
	res := p.RunPathMonthly(zeros(12), Lives{})
	want := 100000 * 1.1268
	if math.Abs(res.Wealth[1]-want) > 1e-6 {
		t.Errorf("Wealth[1] = %.2f, want %.2f (annual buffer return applied monthly)", res.Wealth[1], want)
	}
}

// A large capital with positive returns survives, like the annual kernel.
func TestRunPathMonthlySurvives(t *testing.T) {
	p := Plan{Capital: 1_000_000, NeedAnnual: 20000, Years: 10, Tax: CTOFlatTax{Rate: 0}}
	seq := make(scenario.Sequence, 120)
	for i := range seq {
		seq[i] = 0.004 // ~4.9%/yr
	}
	res := p.RunPathMonthly(seq, Lives{})
	if res.Ruined {
		t.Errorf("did not expect ruin")
	}
	if res.Wealth[10] <= 0 {
		t.Errorf("final wealth = %.0f, want > 0", res.Wealth[10])
	}
}

// A monthly Plan simulates end to end through the shared dispatcher: Simulate
// must run the monthly kernel and produce a plausible ruin probability.
func TestSimulateMonthly(t *testing.T) {
	p := Plan{
		Capital: 1_000_000, NeedAnnual: 45000, Years: 30, Buffer: BufferSleeve{Years: 2},
		Tax: CTOFlatTax{Rate: 0.30}, Monthly: true,
		Source: scenario.ParametricSource{Mu: 0.003, Sigma: 0.035, Df: 6, Periods: 30 * 12},
	}
	o := p.Simulate(3000, 4, 7).Outcome()
	if o.RuinProb < 0 || o.RuinProb > 1 {
		t.Errorf("ruin out of range: %.3f", o.RuinProb)
	}
	if len(p.Simulate(10, 1, 1).Paths[0].Wealth) != 31 {
		t.Errorf("monthly path wealth should be annual-granular (Years+1 points)")
	}
}

// Guardrails are a yearly decision in the monthly kernel too: a market drop
// pushes the withdrawal rate up and cuts the monthly spending.
func TestRunPathMonthlyGuardrails(t *testing.T) {
	base := Plan{Capital: 100000, NeedAnnual: 6000, Years: 3, Tax: CTOFlatTax{Rate: 0}}
	seq := make(scenario.Sequence, 36)
	for i := 0; i < 12; i++ {
		seq[i] = -0.03 // a deep first year pushes the withdrawal rate up
	}
	fixed := base.RunPathMonthly(seq, Lives{})
	guarded := base
	guarded.Guard = Guardrails{Upper: 0.06, Lower: 0.03, Cut: 0.10, Raise: 0.10}
	got := guarded.RunPathMonthly(seq, Lives{})
	if !(got.Withdrawn < fixed.Withdrawn) {
		t.Errorf("monthly guardrails should cut spending after the drop: guarded=%.0f fixed=%.0f", got.Withdrawn, fixed.Withdrawn)
	}
}

// Cashflows are year-valued: a pension from year 2 reduces the monthly need
// only once the second year begins.
func TestRunPathMonthlyCashflowYearValued(t *testing.T) {
	p := Plan{Capital: 500000, NeedAnnual: 24000, Years: 3,
		Cashflows: []Cashflow{{FromYear: 2, Annual: 12000}}, Tax: CTOFlatTax{Rate: 0}}
	// Year 0 and 1 withdraw 2000/mo; year 2 withdraws (24000-12000)/12 = 1000/mo.
	res := p.RunPathMonthly(zeros(36), Lives{})
	wantWithdrawn := 2*24000.0 + 1*12000.0
	if math.Abs(res.Withdrawn-wantWithdrawn) > 1e-6 {
		t.Errorf("Withdrawn = %.0f, want %.0f", res.Withdrawn, wantWithdrawn)
	}
}

// Wealth-based rules (Percent, Bounded, Amortize) always run on the annual
// kernel. Under Monthly, Simulate and RunLedger must compound each 12-month
// block into an annual return so the result matches the annual twin on the
// compounded sequence bit for bit.
func TestMonthlyWealthBasedRulesCompoundBy12(t *testing.T) {
	const years = 25
	monthlySrc := scenario.ParametricSource{Mu: 0.004, Sigma: 0.032, Df: 5, Periods: years * 12}
	annualSrc := scenario.Compounded{Inner: monthlySrc, Group: 12}

	rules := []struct {
		name  string
		apply func(*Plan)
	}{
		{"percent", func(p *Plan) { p.Percent = 0.04 }},
		{"bounded", func(p *Plan) { p.Bounded = BoundedPct{Pct: 0.04, Up: 0.05, Down: 0.025} }},
		{"amortize", func(p *Plan) { p.Amortize = true; p.AmortReturn = 0.04 }},
	}
	for _, rc := range rules {
		t.Run(rc.name, func(t *testing.T) {
			monthly := Plan{
				Capital: 1_000_000, NeedAnnual: 40_000, Years: years,
				Tax: CTOFlatTax{Rate: 0.30}, Monthly: true, Source: monthlySrc,
			}
			rc.apply(&monthly)
			annual := monthly
			annual.Monthly = false
			annual.Source = annualSrc

			mDraws, err := monthly.DrawContext(context.Background(), 200, 2, 7)
			if err != nil {
				t.Fatalf("monthly DrawContext: %v", err)
			}
			aDraws := Draws{Returns: make([]scenario.Sequence, len(mDraws.Returns))}
			for i, seq := range mDraws.Returns {
				aDraws.Returns[i] = scenario.Annualize(seq, 12)
			}

			mEns, err := monthly.SimulateOnContext(context.Background(), mDraws, 2)
			if err != nil {
				t.Fatalf("monthly SimulateOnContext: %v", err)
			}
			aEns, err := annual.SimulateOnContext(context.Background(), aDraws, 2)
			if err != nil {
				t.Fatalf("annual SimulateOnContext: %v", err)
			}
			for i := range mEns.Paths {
				if !slices.Equal(mEns.Paths[i].Wealth, aEns.Paths[i].Wealth) ||
					!slices.Equal(mEns.Paths[i].Spend, aEns.Paths[i].Spend) ||
					mEns.Paths[i].Ruined != aEns.Paths[i].Ruined {
					t.Fatalf("path %d differs from compounded annual twin", i)
				}
			}

			// RunLedger on a Monthly plan must also compound the monthly draw.
			mSeq, mLives := monthly.DrawPath(7, 3)
			mPath, mLed := monthly.RunLedger(mSeq, mLives)
			aPath, aLed := annual.RunLedger(scenario.Annualize(mSeq, 12), mLives)
			if !slices.Equal(mPath.Wealth, aPath.Wealth) || len(mLed) != len(aLed) {
				t.Fatalf("RunLedger on monthly plan differs from annual twin")
			}
		})
	}
}

// DrawContext, SimulateOnContext and RuinProbOnContext reject a source or draw
// shorter than the plan requires (Years*12 when Monthly, Years otherwise).
// Direct RunPath still accepts shorter sequences (used by historical vintages).
func TestDrawAndSimulateRejectShortSources(t *testing.T) {
	ctx := context.Background()
	p := Plan{Capital: 1_000_000, NeedAnnual: 40_000, Years: 20, Source: scenario.ParametricSource{Mu: 0.04, Sigma: 0.12, Df: 5, Periods: 10}}
	if _, err := p.DrawContext(ctx, 10, 1, 7); err == nil {
		t.Error("DrawContext accepted 10-period source for 20-year plan")
	}
	pNil := p
	pNil.Source = nil
	if _, err := pNil.DrawContext(ctx, 10, 1, 7); err == nil {
		t.Error("DrawContext accepted nil source")
	}
	pm := Plan{Capital: 1_000_000, NeedAnnual: 40_000, Years: 20, Monthly: true, Source: scenario.ParametricSource{Mu: 0.04, Sigma: 0.12, Df: 5, Periods: 20}}
	if _, err := pm.DrawContext(ctx, 10, 1, 7); err == nil {
		t.Error("DrawContext accepted 20-period annual source for 20-year Monthly plan")
	}

	shortDraws := Draws{Returns: []scenario.Sequence{make(scenario.Sequence, 20)}}
	if _, err := pm.SimulateOnContext(ctx, shortDraws, 1); err == nil {
		t.Error("SimulateOnContext accepted 20-period draw for 20-year Monthly plan")
	}
	if _, err := pm.RuinProbOnContext(ctx, shortDraws, 1); err == nil {
		t.Error("RuinProbOnContext accepted 20-period draw for 20-year Monthly plan")
	}

	// Direct RunPath keeps accepting shorter sequences (vintages).
	res := p.RunPath(make(scenario.Sequence, 10), Lives{})
	if len(res.Wealth) != 21 {
		t.Errorf("direct RunPath Wealth len = %d, want 21", len(res.Wealth))
	}
}
