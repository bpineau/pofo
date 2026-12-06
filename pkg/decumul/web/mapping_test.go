package web

import (
	"fmt"
	"math"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/bpineau/pofo/pkg/decumul"
	"github.com/bpineau/pofo/pkg/scenario"
)

// Each spending rule is a distinct field of the kernel's plan, and the page
// lets only one of them be ticked at a time. This pins which field each
// checkbox reaches, and that an unticked box reaches none: a rule wired to
// the wrong field silently simulates a different household.
func TestPlanMapsEachSpendingRule(t *testing.T) {
	base := Params{Capital: 1_000_000, NeedAnnual: 40_000, Years: 30,
		Mu: 0.05, Sigma: 0.12, Df: 5}
	cases := []struct {
		name  string
		tune  func(*Params)
		check func(*testing.T, decumul.Plan)
	}{
		{"percent", func(p *Params) { p.Percent = 0.045 }, func(t *testing.T, p decumul.Plan) {
			if p.Percent != 0.045 {
				t.Errorf("Percent = %v, want 0.045", p.Percent)
			}
		}},
		{"bounded", func(p *Params) { p.Bounded = true }, func(t *testing.T, p decumul.Plan) {
			// The target share is the initial withdrawal rate, with the
			// Vanguard +5%/-2.5% yearly bounds on the spending level.
			if p.Bounded.Pct != 0.04 || p.Bounded.Up != 0.05 || p.Bounded.Down != 0.025 {
				t.Errorf("Bounded = %+v", p.Bounded)
			}
		}},
		{"abw", func(p *Params) { p.ABW = true }, func(t *testing.T, p decumul.Plan) {
			// The amortization rate is the GEOMETRIC mean the central model
			// delivers (TestABWReturnIsTheSourceGeometricMean pins it).
			want := base.abwReturn()
			if !p.Amortize || p.AmortReturn != want {
				t.Errorf("Amortize = %v, AmortReturn = %v, want %v", p.Amortize, p.AmortReturn, want)
			}
		}},
		{"guardrails", func(p *Params) { p.Guardrails = true; p.GKFloor = 0.8 },
			func(t *testing.T, p decumul.Plan) {
				if p.Guard.Floor != 0.8*40_000 || p.Guard.Cut != 0.10 {
					t.Errorf("Guard = %+v", p.Guard)
				}
			}},
		{"riskguard", func(p *Params) { p.RiskGuard = true }, func(t *testing.T, p decumul.Plan) {
			if len(p.RiskGuard.SafeWR) != 30 || p.RiskGuard.Band != 0.20 {
				t.Errorf("RiskGuard band = %v, table = %d rates", p.RiskGuard.Band, len(p.RiskGuard.SafeWR))
			}
		}},
		{"ratchet", func(p *Params) { p.Ratchet = true }, func(t *testing.T, p decumul.Plan) {
			if p.Ratchet.Step != 0.10*40_000 || p.Ratchet.Cap != 1.2*40_000 ||
				p.Ratchet.Cooldown != 2 || p.Ratchet.MaxWR != 0.022 {
				t.Errorf("Ratchet = %+v", p.Ratchet)
			}
		}},
		{"flex", func(p *Params) { p.FlexCut = 0.15; p.WRTrigger = 0.036 },
			func(t *testing.T, p decumul.Plan) {
				if p.Flex.Cut != 0.15 || p.Flex.Threshold != 0.20 || p.Flex.WRThreshold != 0.036 {
					t.Errorf("Flex = %+v", p.Flex)
				}
			}},
	}
	// Nothing ticked: every rule field stays at its zero value.
	bare := base.plan()
	if bare.Percent != 0 || bare.Amortize || bare.Bounded.Pct != 0 ||
		bare.Guard.Cut != 0 || bare.RiskGuard.SafeWR != nil || bare.Ratchet.Step != 0 {
		t.Errorf("an untouched plan carries a spending rule: %+v", bare)
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			pr := base
			c.tune(&pr)
			p := pr.plan()
			if err := p.Validate(); err != nil {
				t.Fatalf("plan failed Validate: %v", err)
			}
			c.check(t, p)
		})
	}
	// Combining multiple rules or flex/ratchet with an overriding rule must
	// still produce a non-conflicting Plan that passes Validate.
	t.Run("precedence never builds conflicting plan", func(t *testing.T) {
		combos := []func(*Params){
			func(p *Params) { p.Guardrails = true; p.FlexCut = 0.2; p.Ratchet = true },
			func(p *Params) { p.RiskGuard = true; p.Guardrails = true; p.FlexCut = 0.15 },
			func(p *Params) { p.Percent = 0.04; p.RiskGuard = true; p.Ratchet = true },
			func(p *Params) { p.Bounded = true; p.Percent = 0.04; p.FlexCut = 0.2 },
			func(p *Params) {
				p.ABW = true
				p.Bounded = true
				p.Guardrails = true
				p.FlexCut = 0.2
				p.Ratchet = true
			},
		}
		for i, tune := range combos {
			pr := base
			tune(&pr)
			if err := pr.plan().Validate(); err != nil {
				t.Errorf("combo %d built conflicting plan: %v", i, err)
			}
		}
	})
}

// The band rules read the withdrawal rate off the capital, so they cannot be
// built without one: a zero capital must leave them off rather than divide by
// it.
func TestPlanRulesNeedACapital(t *testing.T) {
	pr := Params{NeedAnnual: 40_000, Years: 30, Guardrails: true, RiskGuard: true, Bounded: true}
	p := pr.plan()
	if p.Guard.Upper != 0 || p.RiskGuard.SafeWR != nil || p.Bounded.Pct != 0 {
		t.Errorf("a capital-free plan built a rate-based rule: %+v", p)
	}
}

// abwReturn is the rate the amortization rule spreads wealth at: the
// geometric mean the selected return model actually delivers, measured on an
// independent, larger draw here, whatever the model (a fat-tailed Student-t,
// the clustered stress regime, the broad sample, the bond-tent glidepath, the
// CAPE anchor). The sliders' mu - sigma^2/2 overstated the last four by 0.4 to
// 1.3 points. It is never negative: a grim assumption degrades to
// straight-line spreading, it does not invert the annuity.
func TestABWReturnIsTheSourceGeometricMean(t *testing.T) {
	base := Params{Capital: 1_000_000, NeedAnnual: 40_000, Years: 40, Mu: 0.05, Sigma: 0.11, Df: 5}
	cases := []struct {
		name string
		tune func(*Params)
	}{
		{"student-t df 4", func(p *Params) { p.Sigma, p.Df = 0.15, 4 }},
		{"stress regime", func(p *Params) { p.Central = "stress" }},
		{"broad sample", func(p *Params) { p.Central = "broad" }},
		{"glidepath", func(p *Params) { p.Glidepath = true }},
		{"CAPE anchor", func(p *Params) { p.CapeAdjust = true }},
	}
	for _, c := range cases {
		pr := base
		c.tune(&pr)
		want := decumul.GeoMean(pr.detailSource(nil, pr.Years), 40_000, rand.New(rand.NewPCG(99, 3)))
		if got := pr.abwReturn(); math.Abs(got-want) > 0.0015 {
			t.Errorf("%s: abwReturn = %.4f, the model's geometric mean is %.4f", c.name, got, want)
		}
	}
	if got := (Params{Mu: -0.02, Sigma: 0.20, Years: 30}).abwReturn(); got != 0 {
		t.Errorf("grim assumption = %v, want the 0 floor", got)
	}
}

// The spending schedule is nil while spending is constant, and otherwise
// carries one real multiplier per plan year: the health-cost drift compounds,
// and the Blanchett smile falls through the go-go years, plateaus and climbs
// back.
func TestSpendScheduleDriftAndSmile(t *testing.T) {
	if s := (Params{Years: 10}).spendSchedule(); s != nil {
		t.Errorf("constant spending built a schedule: %v", s)
	}
	drift := Params{Years: 4, SpendDrift: 0.01}.spendSchedule()
	if len(drift) != 4 || drift[0] != 1 || math.Abs(drift[3]-math.Pow(1.01, 3)) > 1e-12 {
		t.Errorf("drift schedule = %v", drift)
	}
	smile := Params{Years: 40, Smile: true}.spendSchedule()
	if len(smile) != 40 {
		t.Fatalf("smile schedule = %d years, want 40", len(smile))
	}
	// -1%/yr to year 15, a 0.85 plateau to year 25, then back up, capped at
	// 1.05 and never above it.
	for _, c := range []struct {
		k    int
		want float64
	}{
		{0, 1.0}, {10, 0.90}, {15, 0.85}, {20, 0.85}, {30, 0.91}, {39, 1.018},
	} {
		if math.Abs(smile[c.k]-c.want) > 1e-9 {
			t.Errorf("smile year %d = %.4f, want %.4f", c.k, smile[c.k], c.want)
		}
	}
	if got := smile[len(smile)-1]; got > 1.05 {
		t.Errorf("smile exceeds its cap: %v", got)
	}
	if got := smileAt(100); got != 1.05 {
		t.Errorf("smileAt(100) = %v, want the 1.05 cap", got)
	}
	// Drift and smile multiply rather than replace each other.
	both := Params{Years: 4, SpendDrift: 0.02, Smile: true}.spendSchedule()
	if want := math.Pow(1.02, 3) * smileAt(3); math.Abs(both[3]-want) > 1e-12 {
		t.Errorf("drift x smile = %v, want %v", both[3], want)
	}
}

// central() is the one place the strip selection is resolved, and it has to
// keep the legacy params (the old regime checkbox, the bootstrap/cohorts
// selector) meaning what they meant, or every shared URL changes model.
func TestCentralResolvesLegacySelectors(t *testing.T) {
	for _, c := range []struct {
		pr      Params
		want    string
		monthly bool
	}{
		{Params{}, "", true},
		{Params{Central: "broad"}, "broad", false},
		{Params{Central: "lost"}, "lost", false},
		{Params{Regime: true}, "stress", false},
		{Params{Model: "bootstrap"}, "boot", true},
		{Params{Model: "cohorts"}, "hist", true},
		{Params{Model: "parametric"}, "", true},
		{Params{Glidepath: true}, "", false},
		// An explicit selection wins over both legacy fields.
		{Params{Central: "hist", Regime: true, Model: "bootstrap"}, "hist", true},
	} {
		if got := c.pr.central(); got != c.want {
			t.Errorf("%+v: central = %q, want %q", c.pr, got, c.want)
		}
		if got := c.pr.monthlyCapable(); got != c.monthly {
			t.Errorf("%+v: monthlyCapable = %v, want %v", c.pr, got, c.monthly)
		}
	}
	// A model with no monthly form cannot step the monthly kernel, whatever
	// the checkbox says.
	if p := (Params{Monthly: true, Regime: true, Years: 10}).plan(); p.Monthly {
		t.Error("the annual regime source must not step a monthly plan")
	}
	if p := (Params{Monthly: true, Glidepath: true, Years: 10}).plan(); p.Monthly {
		t.Error("the annual glidepath source must not step a monthly plan")
	}
}

// In monthly mode the panel models are resampled at monthly frequency rather
// than run annually: the source is the monthly one and its length is the
// horizon in months.
func TestSourceMonthlyPanelModels(t *testing.T) {
	panel := monthlyPanel(600)
	pr := Params{Capital: 1e6, NeedAnnual: 4e4, Years: 20, Mu: 0.04, Sigma: 0.12, Df: 5,
		Monthly: true, Weights: []float64{1}}
	for _, c := range []struct {
		central string
		want    scenario.Source
	}{
		{"boot", scenario.StationaryBootstrap{}},
		{"hist", scenario.HistoricalCohorts{}},
	} {
		pr.Central = c.central
		src := pr.source(&panel)
		if got, want := fmt.Sprintf("%T", src), fmt.Sprintf("%T", c.want); got != want {
			t.Errorf("%s monthly source = %s, want %s", c.central, got, want)
		}
		if got := src.Len(); got != 20*12 {
			t.Errorf("%s monthly source Len = %d, want %d", c.central, got, 20*12)
		}
	}
	// Without explicit weights, the panel's own weights are used so the
	// monthly plan keeps a monthly source (never an annual/monthly mismatch).
	pr.Central, pr.Weights = "boot", nil
	if got := pr.source(&panel).Len(); got != 20*12 {
		t.Errorf("weightless monthly source Len = %d, want %d", got, 20*12)
	}
	if res := ComputeWithPanel(pr, &panel); res.Note != "" && len(res.Cards) == 0 {
		t.Errorf("weightless monthly bootstrap failed: %s", res.Note)
	}

	// Monthly central mode must apply centralParams (short-panel blend and CAPE)
	// rather than raw slider values.
	shortPanel := monthlyPanel(120) // 10y < 20y triggers short-history blend
	prCentral := Params{Capital: 1e6, NeedAnnual: 4e4, Years: 20, Mu: 0.08, Sigma: 0.08, Df: 20, Monthly: true}
	src, ok := prCentral.source(&shortPanel).(scenario.ParametricSource)
	if !ok {
		t.Fatalf("monthly central source = %T, want ParametricSource", prCentral.source(&shortPanel))
	}
	wantMu, wantSigma, wantDf := centralParams(prCentral, &shortPanel)
	if math.Abs(math.Pow(1+src.Mu, 12)-1-wantMu) > 1e-9 || math.Abs(src.Sigma*math.Sqrt(12)-wantSigma) > 1e-9 || math.Abs(src.Df-wantDf) > 1e-9 {
		t.Errorf("monthly central source (%v, %v, %v) does not match centralParams (%v, %v, %v)",
			math.Pow(1+src.Mu, 12)-1, src.Sigma*math.Sqrt(12), src.Df, wantMu, wantSigma, wantDf)
	}
	prCentral.CapeAdjust = true
	srcCape, ok := prCentral.source(nil).(scenario.ParametricSource)
	if !ok {
		t.Fatalf("monthly CAPE source = %T, want ParametricSource", prCentral.source(nil))
	}
	capeMu, _, _ := centralParams(prCentral, nil)
	if math.Abs(math.Pow(1+srcCape.Mu, 12)-1-capeMu) > 1e-9 {
		t.Errorf("monthly CAPE source annualised mu = %v, want %v", math.Pow(1+srcCape.Mu, 12)-1, capeMu)
	}
}

// The card readouts each have a "nothing happened" form, and it must be a
// dash or a zero rather than a formatted zero pretending to be a measurement.
func TestReadoutFormatters(t *testing.T) {
	if got := fmtPctShare(0.04); got != "0%" {
		t.Errorf("fmtPctShare(0.04) = %q, want %q (rounds to nothing)", got, "0%")
	}
	if got := fmtPctShare(12.34); got != "12.3%" {
		t.Errorf("fmtPctShare(12.34) = %q", got)
	}
	if got := brokeYearsIfRuined(decumul.LifeOutcome{}); got != 0 {
		t.Errorf("no failure: broke years = %v, want 0", got)
	}
	if got := brokeYearsIfRuined(decumul.LifeOutcome{RuinAlive: 0.25, BrokeYearsMean: 1.5}); got != 6 {
		t.Errorf("conditional broke years = %v, want 6", got)
	}
	if got := firstCutText(0, 12); got != "-" {
		t.Errorf("no path cut: first cut = %q, want a dash", got)
	}
	if got := firstCutText(0.3, 12); got != "year 12" {
		t.Errorf("first cut = %q", got)
	}
	if got := cutYearsText(0, 4); got != "-" {
		t.Errorf("no path cut: cut years = %q, want a dash", got)
	}
	if got := cutYearsText(0.3, 4.2); got != "4 y" {
		t.Errorf("cut years = %q", got)
	}
	if got := floorText(nil, 0); got != "-" {
		t.Errorf("no bands: floor = %q, want a dash", got)
	}
	if got := floorText([][]float64{{32000, 31000}}, 5); got != "-" {
		t.Errorf("year past the bands: floor = %q, want a dash", got)
	}
	if got := floorText([][]float64{{32000, 31000}}, 1); got != "31.0 k€" {
		t.Errorf("floor = %q", got)
	}
}

// A vintage replay ends one of three ways, and each verdict has to say which:
// ruined (with the year, counted from one), out of record, or survived.
func TestVintageVerdict(t *testing.T) {
	for _, c := range []struct {
		want string
		got  string
	}{
		{"ruined in year 8", vintageVerdict(true, 7, 30, 30, 0)},
		{"solvent when the record ends (year 22)", vintageVerdict(false, 0, 22, 30, 1.2e6)},
		{"survived all 30 years", vintageVerdict(false, 0, 30, 30, 1.2e6)},
	} {
		if !strings.HasPrefix(c.got, c.want) {
			t.Errorf("verdict = %q, want it to start with %q", c.got, c.want)
		}
	}
}

// cashflowAt mirrors the plan's cashflow construction for the spending fan:
// the pension starts at its year and never stops, the side income runs to its
// exclusive end, and both can overlap.
func TestCashflowAt(t *testing.T) {
	pr := Params{PensionAnnual: 12_000, PensionYear: 5, SideAnnual: 6_000, SideUntilYear: 6}
	for _, c := range []struct {
		year int
		want float64
	}{
		{0, 6_000}, {4, 6_000}, {5, 18_000}, {6, 12_000}, {40, 12_000},
	} {
		if got := pr.cashflowAt(c.year); got != c.want {
			t.Errorf("year %d: cashflow = %.0f, want %.0f", c.year, got, c.want)
		}
	}
	if got := (Params{}).cashflowAt(3); got != 0 {
		t.Errorf("no income: cashflow = %.0f, want 0", got)
	}
}

// The pension's drift reaches the plan's cashflow and every view that sums the
// pension by itself (the spending fan, the funding layers): one construction,
// read by all.
func TestPensionDriftReachesPlanAndViews(t *testing.T) {
	pr := Params{PensionAnnual: 12_000, PensionYear: 5, PensionDrift: -0.01, Years: 30}
	p := pr.plan()
	if len(p.Cashflows) != 1 || p.Cashflows[0].Drift != -0.01 || p.Cashflows[0].FromYear != 5 {
		t.Fatalf("plan cashflows = %+v", p.Cashflows)
	}
	want := 12_000 * math.Pow(0.99, 10)
	if got := pr.cashflowAt(15); math.Abs(got-want) > 1e-9 {
		t.Errorf("cashflowAt(15) = %.4f, want %.4f", got, want)
	}
	if got := pr.cashflowAt(5); got != 12_000 {
		t.Errorf("cashflowAt(5) = %.4f, want the first payment 12000", got)
	}
}

// The mortality age defaults to an early retiree rather than to zero, which
// would price an annuity for a newborn.
func TestAgeDefault(t *testing.T) {
	if got := (Params{}).age(); got != 52 {
		t.Errorf("default age = %v, want 52", got)
	}
	if got := (Params{Age: 64}).age(); got != 64 {
		t.Errorf("age = %v, want 64", got)
	}
}

// When no simulated household runs out while alive, "Years broke, when it
// happens" must show a dash rather than "0 y".
func TestLifecycleCardsNoFailureShowsDash(t *testing.T) {
	p := decumul.Plan{
		Capital: 1e6, NeedAnnual: 10_000, Years: 20,
		Source:   scenario.ParametricSource{Mu: 0.05, Sigma: 0.001, Df: 30, Periods: 20},
		Lifetime: &decumul.Lifetime{Self: decumul.Life{Age: 50}},
	}
	e := p.Simulate(20, 1, 7)
	cards := lifecycleCards(e, e.RuinProb(), false, 20, 70)
	for _, c := range cards {
		if c.Label == "Years broke, when it happens" {
			if c.Value != "-" {
				t.Errorf("zero failures: value = %q, want %q", c.Value, "-")
			}
			return
		}
	}
	t.Fatal("missing 'Years broke, when it happens' card")
}

// Wealth-trajectory cards are labelled as wealth metrics, and under ABW (which
// amortizes capital to zero by design) they report n/a instead of meaningless
// drawdown figures.
func TestWealthCardsLabelAndABWAnnotation(t *testing.T) {
	base := Params{
		Capital: 1e6, NeedAnnual: 30_000, Years: 30,
		Mu: 0.05, Sigma: 0.11, Df: 5, NPaths: 100,
	}
	fixed := ComputeWithPanel(base, nil)
	findCard := func(cards []Card, label string) (Card, bool) {
		for _, c := range cards {
			if c.Label == label {
				return c, true
			}
		}
		return Card{}, false
	}
	for _, label := range []string{"Median years below peak wealth", "Worst 10y real wealth CAGR (surviving p5)"} {
		c, ok := findCard(fixed.Cards, label)
		if !ok {
			t.Fatalf("fixed plan missing card %q", label)
		}
		if strings.HasPrefix(c.Value, "n/a") {
			t.Errorf("fixed plan card %q = %q, want numeric value", label, c.Value)
		}
	}

	abwParams := base
	abwParams.ABW = true
	abw := ComputeWithPanel(abwParams, nil)
	for _, label := range []string{"Median years below peak wealth", "Worst 10y real wealth CAGR (surviving p5)"} {
		c, ok := findCard(abw.Cards, label)
		if !ok {
			t.Fatalf("ABW plan missing card %q", label)
		}
		if c.Value != "n/a (draws down by design)" {
			t.Errorf("ABW plan card %q = %q, want %q", label, c.Value, "n/a (draws down by design)")
		}
	}
}

// The lifecycle view simulates to lifecycleEndAge, past the plan's horizon: a
// pot that lasts 22 years outlives a 20-year plan (no ruin ignoring
// mortality) yet leaves alive households broke in their eighties.
func TestLifecycleRunsPastThePlanHorizon(t *testing.T) {
	pr := Params{Capital: 1_000_000, NeedAnnual: 45_000, Years: 20, Age: 60,
		Mu: 0, Sigma: 0.0001, Df: 30, NPaths: 400}
	cards := map[string]string{}
	for _, c := range Lifecycle(pr, nil).Cards {
		cards[c.Label] = c.Value
	}
	if got := cards["Ruin (ignoring mortality)"]; got != "0.0%" {
		t.Errorf("ruin over the 20-year plan = %s, want 0.0%%", got)
	}
	if got := cards["Ever alive and broke"]; got == "" || got == "0.0%" {
		t.Errorf("alive and broke = %q, want households outliving the pot past age 80", got)
	}
	if got := cards["Still alive at horizon"]; got == "0%" || got == "" {
		t.Errorf("alive at the plan horizon (age 80) = %q, want most couples", got)
	}
}

// The lifecycle run is longer than the plan, so its source must keep the
// plan's own first years: the "ignoring mortality" card must equal the plan's
// ruin on a plan-length source, under every lens that has a longer form.
func TestLifecycleTwinMatchesPlanLengthRuin(t *testing.T) {
	for _, lens := range []string{"", "glide", "stress", "lost", "broad"} {
		pr := testParams()
		pr.Age, pr.NPaths = 50, 300
		if lens == "glide" {
			pr.Glidepath = true
		} else {
			pr.Central = lens
		}
		var got string
		for _, c := range Lifecycle(pr, nil).Cards {
			if c.Label == "Ruin (ignoring mortality)" {
				got = c.Value
			}
		}
		p := pr.plan()
		p.Monthly = false
		p.Source = pr.detailSource(nil, pr.Years)
		want := fmt.Sprintf("%.1f%%", p.Simulate(pr.NPaths, simWorkers(), 7).RuinProb()*100)
		if got != want {
			t.Errorf("lens %q: lifecycle twin ruin %s, plan-length ruin %s", lens, got, want)
		}
	}
}

// Past the plan's horizon the lifecycle run keeps the spending drift: the
// schedule it uses carries on compounding instead of snapping back to 1.
func TestSpendScheduleOverRunsPastTheHorizon(t *testing.T) {
	pr := Params{Years: 42, SpendDrift: 0.01}
	s := pr.spendScheduleOver(70)
	if len(s) != 70 || len(pr.spendSchedule()) != 42 {
		t.Fatalf("lengths %d and %d, want 70 and 42", len(s), len(pr.spendSchedule()))
	}
	if r := s[42] / s[41]; math.Abs(r-1.01) > 1e-12 {
		t.Errorf("drift across the horizon = %.6f, want 1.01", r)
	}
}

// The safe-rate table's tax book, which keys its cache, depends on the
// envelope mix and not on the plan's size: moving capital or spending on a
// single taxable sleeve must not miss the cache.
func TestUnitEnvelopesIgnorePlanSize(t *testing.T) {
	a := Params{Capital: 600_000, NeedAnnual: 24_000, BufferYears: 3, GainFrac: 0.5, TaxRate: 0.314}
	b := a
	b.Capital, b.NeedAnnual = 1_500_000, 50_000
	ka, kb := fmt.Sprintf("%+v", a.unitEnvelopes(riskUnit)), fmt.Sprintf("%+v", b.unitEnvelopes(riskUnit))
	if ka != kb {
		t.Errorf("tax book moved with the plan's size:\n%s\n%s", ka, kb)
	}
}
