package decumul

import (
	"context"
	"math"
	"testing"

	"github.com/bpineau/pofo/pkg/scenario"
)

func TestCTOFlatTaxGrossUp(t *testing.T) {
	tax := CTOFlatTax{Rate: 0.30}
	// growth 200k, cost 100k -> gain fraction 0.5; net 10k.
	gross, newCost, paid := tax.GrossUp(10000, 200000, 100000)
	// effective rate = 0.30*0.5 = 0.15 -> gross = 10000/0.85.
	wantGross := 10000 / 0.85
	if math.Abs(gross-wantGross) > 1e-6 {
		t.Errorf("gross = %.2f, want %.2f", gross, wantGross)
	}
	if math.Abs(paid-(gross-10000)) > 1e-6 {
		t.Errorf("paid = %.2f, want %.2f", paid, gross-10000)
	}
	// cost reduced pro rata of the sale: cost * (1 - gross/growth).
	wantCost := 100000 * (1 - gross/200000)
	if math.Abs(newCost-wantCost) > 1e-6 {
		t.Errorf("newCost = %.2f, want %.2f", newCost, wantCost)
	}
}

// When the sale is capped at the available growth, the gain fraction (and thus
// the tax) must be computed on the gross actually sold, not implied from the
// requested net; otherwise the reported tax can even go negative.
func TestCTOFlatTaxGrossUpCapped(t *testing.T) {
	tax := CTOFlatTax{Rate: 0.5}
	// Want 70k net but only 60k of growth available, all at a 0.5 gain
	// fraction (cost 30k): the sale is capped at the 60k market value.
	gross, newCost, paid := tax.GrossUp(70000, 60000, 30000)
	if math.Abs(gross-60000) > 1e-6 {
		t.Errorf("gross = %.2f, want 60000 (capped at growth)", gross)
	}
	// Effective rate 0.5*0.5 = 0.25 on the 60k sold -> 15k tax.
	if math.Abs(paid-15000) > 1e-6 {
		t.Errorf("paid = %.2f, want 15000", paid)
	}
	if paid < 0 {
		t.Errorf("paid = %.2f, must never be negative", paid)
	}
	// Net actually delivered is gross - tax = 45k, below the 70k requested.
	if net := gross - paid; net >= 70000 {
		t.Errorf("net delivered = %.2f, must be below the 70000 requested", net)
	}
	if math.Abs(newCost-0) > 1e-6 {
		t.Errorf("newCost = %.2f, want 0 (whole sleeve sold)", newCost)
	}
}

func TestNeedAtAppliesCashflows(t *testing.T) {
	p := Plan{NeedAnnual: 48000, Cashflows: []Cashflow{{FromYear: 12, Annual: 18000}}}
	if got := p.needAt(0, p.life(Lives{})); math.Abs(got-48000) > 1e-9 {
		t.Errorf("needAt(0) = %.0f, want 48000", got)
	}
	if got := p.needAt(12, p.life(Lives{})); math.Abs(got-30000) > 1e-9 {
		t.Errorf("needAt(12) = %.0f, want 30000", got)
	}
}

// A bounded cashflow (side income with a ToYear) applies only over [FromYear,
// ToYear); a zero ToYear keeps running to the horizon.
func TestNeedAtBoundedCashflow(t *testing.T) {
	p := Plan{NeedAnnual: 48000, Cashflows: []Cashflow{{FromYear: 0, ToYear: 5, Annual: 12000}}}
	if got := p.needAt(0, p.life(Lives{})); math.Abs(got-36000) > 1e-9 {
		t.Errorf("needAt(0) = %.0f, want 36000", got)
	}
	if got := p.needAt(4, p.life(Lives{})); math.Abs(got-36000) > 1e-9 {
		t.Errorf("needAt(4) = %.0f, want 36000", got)
	}
	if got := p.needAt(5, p.life(Lives{})); math.Abs(got-48000) > 1e-9 {
		t.Errorf("needAt(5) = %.0f, want 48000 (side income ended)", got)
	}
}

// A guardrails floor bounds the cut spiral: in a relentless bear, spending
// steps down 10% a year but never below the floor.
func TestGuardrailsFloor(t *testing.T) {
	crash := make(scenario.Sequence, 20)
	for i := range crash {
		crash[i] = -0.15 // a persistent bear: the upper guardrail stays breached
	}
	p := Plan{Capital: 1e6, NeedAnnual: 40000, Years: 20,
		Guard: Guardrails{Upper: 0.048, Lower: 0.032, Cut: 0.10, Raise: 0.10, Floor: 30000}}
	res := p.RunPath(crash, Lives{})
	minSpend := res.Spend[0]
	for k, s := range res.Spend {
		if res.Ruined && k >= res.RuinYear {
			break // after depletion nothing is delivered
		}
		if s < minSpend {
			minSpend = s
		}
	}
	if minSpend < 30000-1 {
		t.Errorf("spending fell below the floor: %.0f", minSpend)
	}
	// Same plan without a floor must go materially below it.
	p.Guard.Floor = 0
	res = p.RunPath(crash, Lives{})
	below := false
	for k, s := range res.Spend {
		if res.Ruined && k >= res.RuinYear {
			break
		}
		if s < 25000 {
			below = true
		}
	}
	if !below {
		t.Errorf("floorless guardrails should cut below 25k in a relentless bear")
	}
}

// The monthly kernel evaluates guardrails monthly at the pace-preserving
// step: after one fully-breached year, the level lands near the annual
// kernel's single -10% (not -72%), without waiting for an anniversary.
func TestGuardrailsMonthlyStepped(t *testing.T) {
	months := make(scenario.Sequence, 240)
	for i := range months {
		months[i] = -0.02 // ~-21%/yr: breached from the start, every month
	}
	p := Plan{Capital: 1e6, NeedAnnual: 40000, Years: 20, Monthly: true,
		Guard: Guardrails{Upper: 0.048, Lower: 0.032, Cut: 0.10, Raise: 0.10}}
	res := p.RunPathMonthly(months, Lives{})
	y0 := res.Spend[0]
	if y0 > 40000+1 || y0 < 36000 {
		t.Errorf("first-year delivered spending %.0f: monthly steps should land between the full level and one annual cut", y0)
	}
	if res.Spend[1] >= y0 {
		t.Errorf("second year should keep stepping down in a persistent bear (%.0f then %.0f)", y0, res.Spend[1])
	}
	// The stepped rule preserves the annual intensity exactly.
	g := Guardrails{Cut: 0.10, Raise: 0.10, Upper: 1, Lower: 0.5}.stepped(12)
	if got := math.Pow(1-g.Cut, 12); math.Abs(got-0.9) > 1e-9 {
		t.Errorf("12 monthly cuts compound to %.4f, want 0.90", got)
	}
	if got := math.Pow(1+g.Raise, 12); math.Abs(got-1.1) > 1e-9 {
		t.Errorf("12 monthly raises compound to %.4f, want 1.10", got)
	}
}

// Amortization (ABW): with the assumed return realised exactly, the payment
// is level and wealth lands on zero at the horizon, like a mortgage in
// reverse; and whatever the market does, the rule can never ruin early.
func TestAmortizeExactAndRuinFree(t *testing.T) {
	const r, years = 0.03, 30
	flat := make(scenario.Sequence, years)
	for i := range flat {
		flat[i] = r
	}
	p := Plan{Capital: 1e6, NeedAnnual: 40000, Years: years, Amortize: true, AmortReturn: r}
	res := p.RunPath(flat, Lives{})
	if res.Ruined {
		t.Fatalf("ABW must not ruin, got ruin at %d", res.RuinYear)
	}
	first, last := res.Spend[0], res.Spend[years-1]
	if math.Abs(first-last) > 1 {
		t.Errorf("with the assumed return realised, the payment must be level: %.2f vs %.2f", first, last)
	}
	if terminal := res.Wealth[years]; terminal > 1 {
		t.Errorf("wealth must be exhausted at the horizon, %.2f left", terminal)
	}
	// A brutal market cuts the payments but never ruins.
	crash := make(scenario.Sequence, years)
	for i := range crash {
		crash[i] = -0.10
	}
	res = p.RunPath(crash, Lives{})
	if res.Ruined {
		t.Errorf("ABW must not ruin even in a relentless bear (ruin year %d)", res.RuinYear)
	}
	for k, s := range res.Spend {
		if s <= 0 {
			t.Fatalf("ABW spending must stay positive (year %d: %.2f)", k, s)
		}
	}
}

// Bounded percent-of-portfolio: yearly real spending never moves more than
// +5%/-2.5%, and unlike VPW the rule can ruin in a deep persistent bear.
func TestBoundedPct(t *testing.T) {
	const years = 40
	seq := make(scenario.Sequence, years)
	for i := range seq {
		seq[i] = 0.06
		if i%7 < 2 {
			seq[i] = -0.25 // recurring two-year bears
		}
	}
	p := Plan{Capital: 1e6, NeedAnnual: 40000, Years: years,
		Bounded: BoundedPct{Pct: 0.04, Up: 0.05, Down: 0.025}}
	res := p.RunPath(seq, Lives{})
	for k := 1; k < years; k++ {
		if res.Ruined && k >= res.RuinYear {
			break
		}
		prev, cur := res.Spend[k-1], res.Spend[k]
		if cur > prev*1.05+1e-6 || cur < prev*0.975-1e-6 {
			t.Errorf("year %d: spending moved %.0f -> %.0f, outside the +5%%/-2.5%% bounds", k, prev, cur)
		}
	}
	// A relentless bear must eventually ruin the bounded rule (the floor-like
	// bounds keep spending high while wealth collapses).
	crash := make(scenario.Sequence, years)
	for i := range crash {
		crash[i] = -0.20
	}
	if res := p.RunPath(crash, Lives{}); !res.Ruined {
		t.Errorf("bounded rule should ruin in a relentless -20%%/yr bear")
	}
}

// The wealth-based rules set the HOUSEHOLD budget: active cashflows fund it
// first and only the remainder leaves the portfolio, like the fixed rule.
func TestWealthRulesNetCashflows(t *testing.T) {
	flat := make(scenario.Sequence, 10)
	base := Plan{Capital: 100000, NeedAnnual: 5000, Years: 10,
		Cashflows: []Cashflow{{FromYear: 0, Annual: 2000}}}

	vpw := base
	vpw.Percent = 0.05 // budget 5000, pension 2000 -> portfolio delivers 3000
	if got := vpw.RunPath(flat, Lives{}).Spend[0]; math.Abs(got-3000) > 1 {
		t.Errorf("VPW year-0 portfolio draw = %.0f, want 3000 (5000 budget - 2000 pension)", got)
	}

	bd := base
	bd.Bounded = BoundedPct{Pct: 0.05, Up: 0.05, Down: 0.025}
	if got := bd.RunPath(flat, Lives{}).Spend[0]; math.Abs(got-3000) > 1 {
		t.Errorf("bounded year-0 portfolio draw = %.0f, want 3000", got)
	}

	// ABW folds the PV of future cashflows into the amortized wealth: with a
	// lifelong pension the year-0 budget exceeds the no-pension one by about
	// the pension (portfolio draw stays near the no-pension payment).
	abw := base
	abw.Amortize, abw.AmortReturn = true, 0.02
	noPension := abw
	noPension.Cashflows = nil
	with := abw.RunPath(flat, Lives{}).Spend[0]
	without := noPension.RunPath(flat, Lives{}).Spend[0]
	if math.Abs(with-without) > 200 {
		t.Errorf("ABW portfolio draw with a lifelong pension = %.0f, want ~%.0f (budget rises by ~the pension, netting removes it)", with, without)
	}
}

// The risk-based guardrail reads the SAME withdrawal rate differently
// depending on the horizon left: a 4.5 % rate is a breach with forty years to
// fund and perfectly fine with five, which is exactly what the 2006 sensor
// cannot see.
func TestRiskGuardrailsHorizonAware(t *testing.T) {
	flat := make(scenario.Sequence, 40)
	safe := make([]float64, 40)
	for k := range safe {
		// A table that loosens as the horizon shortens, the shape any solve
		// produces: 3.5 % with forty years to go, 12 % with one.
		safe[k] = 0.035 + 0.085*float64(k)/39
	}
	rule := RiskGuardrails{SafeWR: safe, Band: 0.20, Cut: 0.10, Raise: 0.10}

	// Year 0: 45 k€ on 1 M€ is 4.5 %, above 3.5 % x 1.2 = 4.2 % -> cut.
	if got := rule.adjust(45000, 1e6, 0); got >= 45000 {
		t.Errorf("year 0: a 4.5%% rate must be cut, got %.0f", got)
	}
	// Year 39: the same rate is far below 12 % x 0.8 -> raise, not cut.
	if got := rule.adjust(45000, 1e6, 39); got <= 45000 {
		t.Errorf("year 39: a 4.5%% rate must be raised, got %.0f", got)
	}
	// Inside the band nothing moves.
	if got := rule.adjust(36000, 1e6, 0); got != 36000 {
		t.Errorf("inside the band spending must not move, got %.0f", got)
	}
	// The floor bounds the descent, as in the 2006 rule.
	floored := rule
	floored.Floor = 30000
	if got := floored.adjust(31000, 1e5, 0); got < 30000-1e-9 {
		t.Errorf("the floor must bound the cut, got %.0f", got)
	}
	// A pension still to come counts as wealth, so the plan is not cut for a
	// rate it only shows against the portfolio alone.
	p := Plan{Capital: 1e6, NeedAnnual: 45000, Years: 40,
		Cashflows: []Cashflow{{Annual: 25000, FromYear: 10}},
		RiskGuard: RiskGuardrails{SafeWR: safe, Band: 0.20, Cut: 0.10, Raise: 0.10, PVRate: 0.03}}
	noPension := p
	noPension.Cashflows = nil
	if a, b := p.RunPath(flat, Lives{}).Spend[1], noPension.RunPath(flat, Lives{}).Spend[1]; a <= b {
		t.Errorf("the discounted pension must hold the sensor back: %.0f vs %.0f", a, b)
	}
}

// The risk-based rule takes precedence over the 2006 one and over the flex
// cut, and it runs on both kernels with the same annual intensity.
func TestRiskGuardrailsPrecedenceAndMonthly(t *testing.T) {
	bear := make(scenario.Sequence, 20)
	for i := range bear {
		bear[i] = -0.15
	}
	safe := make([]float64, 20)
	for k := range safe {
		safe[k] = 0.035
	}
	base := Plan{Capital: 1e6, NeedAnnual: 40000, Years: 20,
		Guard:     Guardrails{Upper: 0.99, Lower: 0.98, Cut: 0.50, Raise: 0.50}, // never fires if ignored
		Flex:      FlexRule{Threshold: 0.10, Cut: 0.50},
		RiskGuard: RiskGuardrails{SafeWR: safe, Band: 0.20, Cut: 0.10, Raise: 0.10}}
	res := base.RunPath(bear, Lives{})
	if res.Spend[1] >= res.Spend[0] {
		t.Errorf("the risk rule must cut in a bear: %.0f then %.0f", res.Spend[0], res.Spend[1])
	}
	if res.Spend[1] < res.Spend[0]*0.85 {
		t.Errorf("the cut must be the rule's 10%%, not the flex rule's 50%%: %.0f then %.0f", res.Spend[0], res.Spend[1])
	}
	// Monthly, the first year lands between the uncut level and one annual cut.
	months := make(scenario.Sequence, 240)
	for i := range months {
		months[i] = -0.013
	}
	m := base
	m.Monthly = true
	y0 := m.RunPathMonthly(months, Lives{}).Spend[0]
	if y0 > 40000+1 || y0 < 36000 {
		t.Errorf("monthly first-year spending %.0f: expected between one annual cut and none", y0)
	}
}

// A drifting flow compounds from its OWN first year, not from year 0, and a
// zero drift is the plain flat flow.
func TestCashflowAmountAtDrift(t *testing.T) {
	c := Cashflow{FromYear: 10, ToYear: 30, Annual: 20_000, Drift: -0.01}
	cases := []struct {
		year int
		want float64
	}{
		{9, 0},
		{10, 20_000},
		{11, 19_800},
		{20, 20_000 * math.Pow(0.99, 10)},
		{29, 20_000 * math.Pow(0.99, 19)},
		{30, 0},
	}
	for _, tc := range cases {
		if got := c.AmountAt(tc.year); math.Abs(got-tc.want) > 1e-9 {
			t.Errorf("AmountAt(%d) = %.4f, want %.4f", tc.year, got, tc.want)
		}
	}
	flat := Cashflow{FromYear: 3, Annual: 12_000}
	if got := flat.AmountAt(40); got != 12_000 {
		t.Errorf("flat AmountAt(40) = %v, want 12000", got)
	}
}

// The drift is applied before the reversion: a survivor receives the share
// of the amount the flow had reached, not of its first payment.
func TestCashflowDriftThenReversion(t *testing.T) {
	c := Cashflow{FromYear: 0, Annual: 10_000, Owner: Self, Reversion: 0.5, Drift: 0.02}
	l := life{horizon: 40, self: 5, partner: 40, survivor: 1, annYear: -1}
	if got, want := c.paidAt(4, l), 10_000*math.Pow(1.02, 4); math.Abs(got-want) > 1e-9 {
		t.Errorf("paidAt(4) alive = %.4f, want %.4f", got, want)
	}
	if got, want := c.paidAt(8, l), 0.5*10_000*math.Pow(1.02, 8); math.Abs(got-want) > 1e-9 {
		t.Errorf("paidAt(8) reverted = %.4f, want %.4f", got, want)
	}
}

// The household's own forecast discounts the drifted amounts: a drift equal
// to the discount rate makes every year worth exactly the first payment, and
// an eroding pension is worth less than an indexed one.
func TestCashflowPVReadsDrift(t *testing.T) {
	r := 0.03
	p := Plan{Years: 20, Cashflows: []Cashflow{{FromYear: 0, Annual: 1000, Drift: r}}}
	if got := p.cashflowPV(0, r, p.life(Lives{})); math.Abs(got-20_000) > 1e-6 {
		t.Errorf("PV with drift == rate = %.6f, want 20000", got)
	}
	flat := Plan{Years: 20, Cashflows: []Cashflow{{FromYear: 0, Annual: 1000}}}
	eroding := Plan{Years: 20, Cashflows: []Cashflow{{FromYear: 0, Annual: 1000, Drift: -0.005}}}
	if a, b := flat.cashflowPV(0, r, flat.life(Lives{})), eroding.cashflowPV(0, r, eroding.life(Lives{})); b >= a {
		t.Errorf("an eroding pension is worth %.0f, not less than the indexed one's %.0f", b, a)
	}
}

// A pension that loses purchasing power must raise ruin: the drift reaches
// the kernel, in both the shared-table path and the monthly kernel.
func TestCashflowDriftRaisesRuin(t *testing.T) {
	for _, monthly := range []bool{false, true} {
		periods := 40
		if monthly {
			periods = 40 * 12
		}
		src := scenario.ParametricSource{Mu: 0.035, Sigma: 0.12, Df: 6, Periods: periods}
		if monthly {
			src = scenario.ParametricSource{Mu: math.Pow(1.035, 1.0/12) - 1, Sigma: 0.12 / math.Sqrt(12), Df: 6, Periods: periods}
		}
		mk := func(drift float64) Plan {
			return Plan{
				Capital: 1_000_000, NeedAnnual: 42_000, Years: 40, Monthly: monthly,
				Cashflows: []Cashflow{{FromYear: 12, Annual: 18_000, Drift: drift}},
				Source:    src,
			}
		}
		indexed, eroding := mk(0), mk(-0.01)
		a := indexed.Simulate(4000, 4, 7).Outcome().RuinProb
		b := eroding.Simulate(4000, 4, 7).Outcome().RuinProb
		if b <= a {
			t.Errorf("monthly=%v: ruin with an eroding pension %.3f, not above the indexed one's %.3f", monthly, b, a)
		}
	}
}

// pmt handles negative real returns exactly (exhausting wealth on a constant
// negative-return path), avoids 0/0 NaN for tiny positive rates, and guards r<=-1.
func TestPMTRateEdgeCases(t *testing.T) {
	const r, years = -0.02, 30
	flat := make(scenario.Sequence, years)
	for i := range flat {
		flat[i] = r
	}
	p := Plan{Capital: 1e6, NeedAnnual: 40_000, Years: years, Amortize: true, AmortReturn: r}
	res := p.RunPath(flat, Lives{})
	if res.Ruined {
		t.Fatalf("ABW at -2%% ruined at %d", res.RuinYear)
	}
	wantPay := pmt(1e6, r, years)
	if !(wantPay < 1e6/float64(years)*0.8) {
		t.Errorf("pmt(-2%%, 30) = %.2f, should be materially below linear 1M/30", wantPay)
	}
	for k, s := range res.Spend {
		if math.Abs(s-wantPay) > 1.0 {
			t.Errorf("year %d spend = %.2f, want constant %.2f", k, s, wantPay)
			break
		}
	}
	if res.Wealth[years] > 1.0 {
		t.Errorf("terminal wealth = %.2f, want ~0 (exact exhaustion)", res.Wealth[years])
	}
	if tiny := pmt(1e6, 1e-17, 20); math.IsNaN(tiny) || math.Abs(tiny-50_000) > 1e-6 {
		t.Errorf("pmt(1e-17) = %v, want 50000", tiny)
	}
	if wipe := pmt(1e6, -1.0, 20); wipe != 1e6 {
		t.Errorf("pmt(-1) = %v, want 1e6", wipe)
	}
}

// Guardrails.move and RiskGuardrails.adjust never invert direction when
// spending already sits outside [Floor, Cap].
func TestGuardrailBoundsDoNotInvertDirection(t *testing.T) {
	g := Guardrails{Upper: 0.05, Lower: 0.03, Cut: 0.10, Raise: 0.10, Floor: 30_000, Cap: 50_000}
	if got := g.move(25_000, 0.08); got != 25_000 {
		t.Errorf("Guardrails cut below floor raised spending: got %.0f, want 25000", got)
	}
	if got := g.move(60_000, 0.02); got != 60_000 {
		t.Errorf("Guardrails raise above cap cut spending: got %.0f, want 60000", got)
	}
	rg := RiskGuardrails{SafeWR: []float64{0.04}, Band: 0.20, Cut: 0.10, Raise: 0.10, Floor: 30_000, Cap: 50_000}
	if got := rg.adjust(25_000, 200_000, 0); got != 25_000 {
		t.Errorf("RiskGuardrails cut below floor raised spending: got %.0f, want 25000", got)
	}
	if got := rg.adjust(60_000, 5_000_000, 0); got != 60_000 {
		t.Errorf("RiskGuardrails raise above cap cut spending: got %.0f, want 60000", got)
	}
}

// Multi-pocket Plan.Envelopes with zero total Amount panics instead of
// duplicating starting capital across pockets. Empty PathResult.Wealth does
// not panic in Outcome or RecoveryTimeDistribution.
func TestKernelDefensiveInvariants(t *testing.T) {
	defer func() {
		if r := recover(); r == nil {
			t.Error("expected panic for multi-pocket Envelopes with zero total Amount")
		}
	}()
	// Empty Wealth must not panic before we trigger the envelope panic.
	e := Ensemble{Years: 3, Paths: []PathResult{{}}}
	_ = e.Outcome()
	_ = e.RecoveryTimeDistribution()

	bad := Plan{
		Capital: 1e6, NeedAnnual: 40_000, Years: 5,
		Envelopes: []Envelope{{Name: "A", Amount: 0}, {Name: "B", Amount: 0}},
	}
	bad.RunPath(zeros(5), Lives{})
}

// OverridesFlex must agree with the kernel's rule precedence: under any rule
// it names, a flex cut changes nothing in RunPath, and the context-aware
// drivers reject the conflicting combination explicitly.
func TestOverridesFlexMatchesKernel(t *testing.T) {
	base := Plan{Capital: 1e6, NeedAnnual: 45000, Years: 30,
		Source: scenario.ParametricSource{Mu: 0.04, Sigma: 0.14, Df: 5, Periods: 30}}
	rules := map[string]func(*Plan){
		"fixed":      func(*Plan) {},
		"amortize":   func(p *Plan) { p.Amortize, p.AmortReturn = true, 0.03 },
		"bounded":    func(p *Plan) { p.Bounded = BoundedPct{Pct: 0.045, Up: 0.05, Down: 0.025} },
		"percent":    func(p *Plan) { p.Percent = 0.04 },
		"guardrails": func(p *Plan) { p.Guard = Guardrails{Upper: 0.054, Lower: 0.036, Cut: 0.1, Raise: 0.1} },
		"riskguard": func(p *Plan) {
			p.RiskGuard = RiskGuardrails{SafeWR: []float64{0.04}, Band: 0.2, Cut: 0.1, Raise: 0.1}
		},
	}
	for name, set := range rules {
		p := base
		set(&p)
		flex := p
		flex.Flex = FlexRule{Threshold: 0.2, Cut: 0.3}
		d := p.Draw(50, 2, 3)
		moved := false
		for _, seq := range d.Returns {
			r1, r2 := p.RunPath(seq, Lives{}), flex.RunPath(seq, Lives{})
			if r1.Ruined != r2.Ruined || r1.Wealth[len(r1.Wealth)-1] != r2.Wealth[len(r2.Wealth)-1] {
				moved = true
				break
			}
		}
		if p.OverridesFlex() == moved {
			t.Errorf("%s: OverridesFlex = %v but a flex cut moved RunPath: %v", name, p.OverridesFlex(), moved)
		}
		_, err := flex.SimulateOnContext(context.Background(), d, 1)
		if p.OverridesFlex() && err == nil {
			t.Errorf("%s: SimulateOnContext accepted Flex.Cut with overriding rule", name)
		}
		if !p.OverridesFlex() && err != nil {
			t.Errorf("%s: SimulateOnContext rejected fixed+Flex plan: %v", name, err)
		}
	}
}

// An envelope book that cannot split the sleeve is an error from the
// context-aware drivers, not a panic deep in a worker.
func TestInvalidEnvelopesAreErrors(t *testing.T) {
	for name, envs := range map[string][]Envelope{
		"negative":   {{Name: "CTO", Amount: -1}},
		"zero total": {{Name: "CTO"}, {Name: "PEA"}},
	} {
		p := Plan{Capital: 1e6, NeedAnnual: 40000, Years: 10, Envelopes: envs,
			Source: scenario.ParametricSource{Mu: 0.04, Sigma: 0.1, Df: 5, Periods: 10}}
		if _, err := p.DrawContext(context.Background(), 10, 1, 1); err == nil {
			t.Errorf("%s: DrawContext accepted the book", name)
		}
		valid := p
		valid.Envelopes = nil
		d := valid.Draw(10, 1, 1)
		if _, err := p.SimulateOnContext(context.Background(), d, 1); err == nil {
			t.Errorf("%s: SimulateOnContext accepted the book", name)
		}
	}
}
