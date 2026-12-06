package web

import (
	"context"
	"fmt"
	"math"
	"math/rand/v2"
	"runtime"
	"sync"

	"github.com/bpineau/pofo/pkg/chart"
	"github.com/bpineau/pofo/pkg/decumul"
	"github.com/bpineau/pofo/pkg/fire"
	"github.com/bpineau/pofo/pkg/scenario"
)

// simWorkers is the goroutine count each Monte-Carlo simulation fans out to.
// It tracks the number of usable CPUs rather than a fixed 8: the page fires a
// dozen analysis endpoints at once, so on a low-core machine (a small laptop
// in production) a hardcoded 8-per-request would oversubscribe the cores and
// add scheduling and cache-thrash overhead for no throughput gain.
var simWorkers = runtime.GOMAXPROCS(0)

// concurrently runs f(0), ..., f(n-1) at once and waits for all of them: for
// the independent simulations behind one answer (the strip's models, a
// curve's points). Each is deterministic whatever else runs, so the answer is
// the same; what changes is that a short simulation no longer leaves most
// cores idle at each of its barriers while the others queue behind it.
func concurrently(n int, f func(i int)) {
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() { f(i) })
	}
	wg.Wait()
}

// shapePaths caps the path count of the multi-simulation "shape" endpoints
// (frontier, policy frontier, sensitivity, solve curves). Those read the shape
// of a curve, a paired ruin delta or a moment, never a raw tail quantile, so a
// thousand paths is visually and statistically indistinguishable from the
// headline count while costing a fraction: each of them runs dozens of full
// simulations per render. Below the cap they match the headline (so lowering
// the slider for speed still speeds them up); above it they stay bounded.
const shapePaths = 1000

// Params is the slider state posted by the browser. Weights is nil in
// parametric mode and holds per-holding fractions in portfolio mode.
type Params struct {
	Capital       float64 `json:"capital"`       // starting wealth
	NeedAnnual    float64 `json:"needAnnual"`    // real net spending per year
	BufferYears   float64 `json:"bufferYears"`   // buffer size, in years of NeedAnnual
	Mu            float64 `json:"mu"`            // real mean return per year (fraction), parametric model
	Sigma         float64 `json:"sigma"`         // real volatility per year (fraction), parametric model
	Df            float64 `json:"df"`            // Student-t degrees of freedom, parametric model
	BufferReturn  float64 `json:"bufferReturn"`  // the buffer's real return per year (fraction)
	Years         int     `json:"years"`         // horizon in years
	PensionYear   int     `json:"pensionYear"`   // plan year the pension starts
	PensionAnnual float64 `json:"pensionAnnual"` // real pension per year, its first year
	// PensionDrift is the pension's real revaluation per year once it pays, a
	// FRACTION (decumul.Cashflow.Drift): 0, the default, is a pension indexed
	// exactly on prices, -0.005 one revalued at inflation minus half a point.
	PensionDrift float64   `json:"pensionDrift"`
	FlexCut      float64   `json:"flexCut"` // spending cut in a deep drawdown (fraction); 0 = off
	TaxRate      float64   `json:"taxRate"` // flat tax on realised gains (fraction)
	NPaths       int       `json:"nPaths"`  // Monte-Carlo paths
	Weights      []float64 `json:"weights"` // per-holding fractions in portfolio mode; nil = parametric

	// abwRate is abwReturn measured once on the request's central model,
	// stamped by withCentral when abwKnown; server-side context like the
	// fields below, never part of the posted state.
	abwRate  float64
	abwKnown bool

	// glideClimb, when positive, is the number of years the glidepath takes to
	// climb, for a source longer than the plan (the lifecycle run past the
	// horizon); 0 climbs over the source's own length. Server-side only.
	glideClimb int

	// tableMu/tableSigma/tableDf are the central assumptions the risk-based
	// guardrail's safe-rate table is solved on: the blended, CAPE-anchored
	// values centralParams derives once the portfolio panel is known, stamped
	// by the handler (withCentral). A zero tableSigma means no panel context,
	// and the table falls back to the raw sliders. panel is that same
	// server-side context, so the table can be solved under the return model
	// the reader selected in the strip. Unexported on purpose: they are
	// server-side context, never part of the posted state.
	tableMu, tableSigma, tableDf float64
	panel                        *scenario.Panel
	ctx                          context.Context
	tables                       *riskTables
	Model                        string  `json:"model"`          // "parametric" (default), "bootstrap", "cohorts"
	TargetRuin                   float64 `json:"targetRuin"`     // solve target (fraction), used by planning solves
	Monthly                      bool    `json:"monthly"`        // step the kernel monthly (salary-like withdrawals)
	Regime                       bool    `json:"regime"`         // stress: cluster bad years (Markov regime source, annual)
	BufferStopYear               int     `json:"bufferStopYear"` // glidepath: stop refilling the buffer from this year (0 = never)
	SideAnnual                   float64 `json:"sideAnnual"`     // temporary side income /yr (rental/activity)
	SideUntilYear                int     `json:"sideUntilYear"`  // side income runs until this year, exclusive
	Guardrails                   bool    `json:"guardrails"`     // Guyton-Klinger guardrails (replaces the flex cut)
	RiskGuard                    bool    `json:"riskGuard"`      // risk-based guardrails (Kitces/Morningstar): the band tracks the safe rate of the remaining horizon
	GKFloor                      float64 `json:"gkFloor"`        // guardrails cut floor, fraction of the initial spend (0 = none)
	GKRaiseCap                   float64 `json:"gkRaiseCap"`     // risk-guardrail raise ceiling, fraction of the planned spend (0 = default 1 = protective only)
	GKCap                        float64 `json:"gkCap"`          // Guyton-Klinger raise ceiling, fraction of the planned spend (0 = uncapped)
	GKNet                        bool    `json:"gkNet"`          // Guyton-Klinger rate read on the net withdrawal (spend minus income), band re-centred at each income step
	BufferRefill                 float64 `json:"bufferRefill"`   // refill the buffer only within this drawdown (fraction; 0 = whenever it is not drawn)
	MarketDrawdown               bool    `json:"marketDrawdown"` // drawdown read on the growth sleeve's returns (flow-neutral), not on wealth
	ABW                          bool    `json:"abw"`            // amortization-based withdrawal (ABW/TPAW family)
	Bounded                      bool    `json:"bounded"`        // bounded percent-of-portfolio (Vanguard dynamic spending)
	Central                      string  `json:"central"`        // strip column driving the detail sections: "" (central), "stress", "broad", "lost", "hist", "boot"
	Age                          int     `json:"age"`            // age at year 0, for the mortality view (0 = 52)
	PEACapital                   float64 `json:"peaCapital"`     // euros held in the PEA envelope (18.6% on gains)
	AVCapital                    float64 `json:"avCapital"`      // euros held in assurance-vie (9 200 €/yr allowance)
	GainFrac                     float64 `json:"gainFrac"`       // embedded unrealised gain fraction at start
	Inflation                    float64 `json:"inflation"`      // expected inflation /yr (fraction): taxes bite NOMINAL gains, so every cost basis erodes at this rate in the real kernel (0 = tax real gains)
	Ratchet                      bool    `json:"ratchet"`        // only-up spending rule (the written-rules cliquet)
	WRTrigger                    float64 `json:"wrTrigger"`      // flex also cuts above this current WR (0 = off)
	SpendDrift                   float64 `json:"spendDrift"`     // real spending drift per year (health costs)
	Smile                        bool    `json:"smile"`          // Blanchett retirement-smile spending shape
	CapeAdjust                   bool    `json:"capeAdjust"`     // anchor the central return to today's CAPE valuation
	Percent                      float64 `json:"percent"`        // percentage-of-portfolio rule; 0 = fixed real spending
	Glidepath                    bool    `json:"glidepath"`      // rising-equity glidepath (bond tent) on the central model
	// The annuity block (see annuity.go). Share is the fraction of the GROWTH
	// sleeve converted into a joint-life, inflation-linked income, 0 = none and
	// the default; Year is the plan year of the purchase (0 = at retirement);
	// Load is the insurer's margin as a share of the fair income, 0 meaning the
	// honest default rather than a fair annuity. It is read by the mortality
	// kernel alone, which is where an annuity has a price and a risk to insure.
	AnnuityShare float64 `json:"annuityShare"` // share of the growth sleeve annuitized
	AnnuityYear  int     `json:"annuityYear"`  // plan year of the purchase
	AnnuityLoad  float64 `json:"annuityLoad"`  // insurer's margin; 0 = the honest default

	// Flows is the dated-flows list (flows.go): yearly incomes or expenses
	// and one-off capital events beyond the two income sliders, which stay
	// the simple path. At most maxFlows rows.
	Flows []Flow `json:"flows"`

	// PathModel and PathIndex name the one future /api/path opens: a wealth
	// fan's model and the path index its Fan.Samples handed out. Every other
	// endpoint ignores them, and the page never puts them in its URL.
	PathModel string `json:"pathModel"`
	PathIndex int    `json:"pathIndex"`
}

// age resolves the mortality age, defaulting to 52 (an early retiree).
func (pr Params) age() float64 {
	if pr.Age <= 0 {
		return 52
	}
	return float64(pr.Age)
}

// Card is one labelled summary figure shown above the charts. Help, when
// set, becomes the card's plain-language hover explanation.
type Card struct {
	Label string `json:"label"`          // what the figure is
	Value string `json:"value"`          // the formatted figure
	Help  string `json:"help,omitempty"` // hover explanation; may be empty
}

// Result is the JSON returned for one parameter set. Note carries a
// user-facing caveat (e.g. a horizon longer than the available history for
// the cohorts model), empty when the result is fully usable. Cards is an
// ordered list so the UI shows the figures in a stable, readable order.
type Result struct {
	Note          string `json:"note"`          // caveat; "" when fully usable
	Cards         []Card `json:"cards"`         // headline figures, in display order
	ArbitrageSVG  string `json:"arbitrageSvg"`  // ruin % vs buffer years
	Arbitrage2SVG string `json:"arbitrage2Svg"` // median terminal wealth vs buffer years
	RecoverySVG   string `json:"recoverySvg"`   // years-to-recover histogram
}

// sharedPlan builds and validates the common kernel subset. Both HTTP
// validation and the broader web-policy mapping use this exact constructor.
func (pr Params) sharedPlan() (decumul.Plan, error) {
	policy := fire.FixedReal
	if pr.Guardrails {
		policy = fire.GuytonKlinger
	}
	return fire.BuildPlan(fire.PlanSpec{Capital: pr.Capital, AnnualSpending: pr.NeedAnnual, Years: pr.Years, Policy: policy,
		BufferYears: pr.BufferYears, BufferRealReturn: pr.BufferReturn, TaxRate: pr.TaxRate, InitialGain: pr.GainFrac, Inflation: pr.Inflation,
		Pension: &fire.Pension{AnnualAmount: pr.PensionAnnual, StartYear: pr.PensionYear, RealDrift: pr.PensionDrift}})
}

// plan requires validated parameters. HTTP validation calls the same shared
// builder and returns its error before computation. An invalid programmatic
// call must not turn a rejected plan into a successful zero-ruin simulation.
func (pr Params) plan() decumul.Plan {
	p, err := pr.sharedPlan()
	if err != nil {
		panic(err)
	}
	p.Buffer.RefillStopYear = pr.BufferStopYear
	p.Source = scenario.ParametricSource{Mu: pr.Mu, Sigma: pr.Sigma, Df: pr.Df, Periods: pr.Years}
	p.Monthly = pr.Monthly && pr.monthlyCapable()
	p.Cashflows = append(append(p.Cashflows, pr.side()...), pr.flowCashflows()...)
	p.Lumps = pr.lumps()
	if pr.BufferRefill > 0 {
		th := pr.BufferRefill
		p.Buffer.RefillThreshold = &th
	}
	p.MarketDrawdown = pr.MarketDrawdown
	// Resolve one spending rule in UI precedence order (ABW > bounded > percent
	// > risk guardrails > Guyton-Klinger > fixed + flex/ratchet) so the built
	// Plan never enables conflicting or silently overridden rules.
	p.Guard = decumul.Guardrails{}
	switch {
	case pr.ABW:
		// Amortization-based (ABW/TPAW): the assumed real return is the
		// GEOMETRIC mean the central model delivers (abwReturn).
		p.Amortize = true
		p.AmortReturn = pr.abwReturn()
	case pr.Bounded && pr.Capital > 0:
		// Bounded percent-of-portfolio (Vanguard dynamic spending): +5%/-2.5%.
		p.Bounded = decumul.BoundedPct{Pct: pr.NeedAnnual / pr.Capital, Up: 0.05, Down: 0.025}
	case pr.Percent > 0:
		// Percentage-of-portfolio: never-ruin variable-spending rule (annual).
		p.Percent = pr.Percent
	case pr.RiskGuard && pr.Capital > 0:
		// Risk-based guardrails (Kitces & Tharp, Morningstar).
		p.RiskGuard = decumul.RiskGuardrails{
			SafeWR: pr.safeRateTable(), Band: 0.20, Cut: 0.10, Raise: 0.10,
			Floor: pr.GKFloor * pr.NeedAnnual, Cap: pr.raiseCap(), PVRate: pr.pvRate(),
		}
	case pr.Guardrails && pr.Capital > 0:
		// Guardrails band centred on the initial withdrawal rate (±20%), with an
		// optional incompressible floor bounding the cut spiral.
		wr0 := pr.NeedAnnual / pr.Capital
		if net := pr.NeedAnnual - flowAt(p.Cashflows, 0); pr.GKNet && net > 0 {
			wr0 = net / pr.Capital // the band frames what the portfolio pays in year 0
		}
		p.Guard = decumul.Guardrails{
			Upper: wr0 * 1.2, Lower: wr0 * 0.8, Cut: 0.10, Raise: 0.10,
			Floor: pr.GKFloor * pr.NeedAnnual, Cap: pr.GKCap * pr.NeedAnnual, NetOfIncome: pr.GKNet,
		}
	default:
		p.Flex = decumul.FlexRule{Threshold: .20, Cut: pr.FlexCut, WRThreshold: pr.WRTrigger}
		// A written-rules cliquet (Kitces ratchet): +10% of the base spend per
		// raise, above 120% of initial real capital, every two years, capped at
		// 120% of base spend, while current WR < 2.2%.
		if pr.Ratchet && pr.NeedAnnual > 0 {
			p.Ratchet = decumul.Ratchet{
				Trigger: 1.2, Step: 0.10 * pr.NeedAnnual, Cap: 1.2 * pr.NeedAnnual,
				Cooldown: 2, MaxWR: 0.022,
			}
		}
	}
	// The annuity is deliberately NOT built here: it is a longevity instrument,
	// and the kernel ignores it without a Lifetime. Lifecycle attaches both
	// (see annuity.go for why the fixed-horizon views cannot carry it).
	p.SpendSchedule = pr.spendSchedule()
	if pr.PEACapital > 0 || pr.AVCapital > 0 {
		p.Envelopes = pr.envelopes()
	}
	return p
}

// pension is the pension slider as the kernel's cashflow, or nil when there is
// none: every view that charts or sums the pension reads its amounts from
// here (Cashflow.AmountAt), so the indexation drift reaches them all.
func (pr Params) pension() []decumul.Cashflow {
	if pr.PensionAnnual <= 0 {
		return nil
	}
	return []decumul.Cashflow{{FromYear: pr.PensionYear, Annual: pr.PensionAnnual, Drift: pr.PensionDrift}}
}

// side is the temporary side income as the kernel's cashflow, or nil.
func (pr Params) side() []decumul.Cashflow {
	if pr.SideAnnual <= 0 {
		return nil
	}
	return []decumul.Cashflow{{FromYear: 0, ToYear: pr.SideUntilYear, Annual: pr.SideAnnual}}
}

// flowAt sums the scheduled amounts of some cashflows in a plan year.
func flowAt(cfs []decumul.Cashflow, year int) float64 {
	total := 0.0
	for _, c := range cfs {
		total += c.AmountAt(year)
	}
	return total
}

// abwReturn is the expected real return the amortization rule assumes: the
// GEOMETRIC mean the selected central model actually delivers
// (decumul.GeoMean over a fixed, seeded draw of detailSource), so the rule
// plans on the return its own paths compound at, CAPE anchor included. The
// sliders' mu - sigma^2/2 is that number for an i.i.d. Student-t (within 0.05
// point, fat tails included) but not for the other models: at 5 % / 11 % /
// df 5 over 40 years it overstated the stress regime by 0.2 point, the broad
// sample by 0.6, the bond-tent glidepath by 1.3 and the lost decade by 3.3,
// which front-loaded the income (year-0 withdrawal 5.13 % of capital where
// the honest rate gives 5.00, 4.71, 4.27 and 3.09 %). Floored at 0 so a grim
// assumption degrades to straight-line spreading, never a negative annuity.
// withCentral stamps it once per request; an unstamped Params measures it
// here.
func (pr Params) abwReturn() float64 {
	if pr.abwKnown {
		return pr.abwRate
	}
	src := pr.detailSource(pr.panel, max(pr.Years, 1))
	g := decumul.GeoMean(src, abwGeoPaths, rand.New(rand.NewPCG(abwGeoSeed, 0)))
	return math.Max(0, g)
}

// abwGeoPaths and abwGeoSeed fix the draw abwReturn measures the geometric
// mean on: 4000 paths of a 30-year plan are 120 000 yearly returns, a
// standard error of about 0.04 point on an i.i.d. model, and the fixed seed
// makes the rate a pure function of the parameters, like every other figure
// on the page.
const (
	abwGeoPaths = 4000
	abwGeoSeed  = 17
)

// spendSchedule builds the per-year real spending multipliers from the drift
// and smile options; nil when spending is constant.
func (pr Params) spendSchedule() []float64 { return pr.spendScheduleOver(pr.Years) }

// spendScheduleOver is spendSchedule over the given number of years: the
// lifecycle run goes past the plan's horizon, and its households keep the
// drift and the smile there rather than snapping back to a factor of 1.
func (pr Params) spendScheduleOver(years int) []float64 {
	if pr.SpendDrift == 0 && !pr.Smile {
		return nil
	}
	s := make([]float64, years)
	for k := range s {
		m := math.Pow(1+pr.SpendDrift, float64(k))
		if pr.Smile {
			m *= smileAt(k)
		}
		s[k] = m
	}
	return s
}

// smileAt approximates the Blanchett retirement-spending smile: real spending
// drifts down through the go-go and slow-go years (about -1%/yr to year 15),
// plateaus, then climbs back with late-life health costs.
func smileAt(k int) float64 {
	switch {
	case k <= 15:
		return 1 - 0.010*float64(k)
	case k <= 25:
		return 0.85
	default:
		return math.Min(0.85+0.012*float64(k-25), 1.05)
	}
}

// growthSleeve is the invested part of the capital, the cash buffer carved
// out: what the envelopes divide and what the tax is levied on (the buffer is
// untaxed). Zero when the buffer swallows the whole capital.
func (pr Params) growthSleeve() float64 {
	return math.Max(0, pr.Capital-math.Min(pr.BufferYears*pr.NeedAnnual, pr.Capital))
}

// envelopes translates the PEA/AV sliders into the ordered tax pockets, CTO
// first (the classic French drain order), with the shared embedded-gain
// fraction. It returns nil when the plan is the legacy single CTO sleeve: no
// wrapper named and no embedded gain, where one pocket at Plan.Tax whose cost
// basis equals its value is the identical, cheaper plan.
func (pr Params) envelopes() []decumul.Envelope {
	if pr.PEACapital <= 0 && pr.AVCapital <= 0 && pr.GainFrac <= 0 {
		return nil
	}
	growth := pr.growthSleeve()
	out := []decumul.Envelope{{
		Name:     "CTO",
		Amount:   math.Max(0, growth-pr.PEACapital-pr.AVCapital),
		GainFrac: pr.GainFrac,
		Tax:      decumul.CTOFlatTax{Rate: pr.TaxRate},
	}}
	if pr.PEACapital > 0 {
		out = append(out, decumul.Envelope{
			Name: "PEA", Amount: pr.PEACapital, GainFrac: pr.GainFrac,
			// Past 5 years, PEA withdrawals only pay social levies on gains.
			// 18.6% since the 2026 CSG rise (was 17.2%).
			Tax: decumul.CTOFlatTax{Rate: 0.186},
		})
	}
	if pr.AVCapital > 0 {
		out = append(out, decumul.Envelope{
			Name: "AV", Amount: pr.AVCapital, GainFrac: pr.GainFrac,
			// Past 8 years: 17.2% social levies on every euro of gain
			// (assurance-vie was carved out of the 2026 CSG rise, unlike the
			// PEA and the CTO), plus 7.5% income tax on the gain above the
			// couple's 9 200 €/yr allowance, which relieves the income tax
			// only. Unit-linked: the levies fall at withdrawal.
			Tax: decumul.AVTax{Rate: 0.075, Levies: 0.172, Allowance: 9200},
		})
	}
	return out
}

// computationContext falls back to an uncanceled run for library calls.
func (pr Params) computationContext() context.Context {
	if pr.ctx != nil {
		return pr.ctx
	}
	return context.Background()
}

// central resolves the selected strip column, mapping the legacy params
// (the old regime checkbox and the bootstrap/cohorts model selector) onto
// the unified selection so old shared URLs keep meaning the same thing.
func (pr Params) central() string {
	if pr.Central != "" {
		return pr.Central
	}
	if pr.Regime {
		return "stress"
	}
	switch pr.Model {
	case "bootstrap":
		return "boot"
	case "cohorts":
		return "hist"
	}
	return ""
}

// monthlyCapable reports whether the selected model can feed the monthly
// kernel (only the parametric central without a glidepath and the panel models
// have a monthly form; the glidepath, regime and pooled sources are annual).
func (pr Params) monthlyCapable() bool {
	if pr.Glidepath {
		return false
	}
	switch pr.central() {
	case "", "hist", "boot":
		return true
	}
	return false
}

// source picks the return model for the /api/sim views: the selected strip
// column (detailSource), except that a monthly plan gets a monthly-frequency
// source when the selection has one (the panel models resampled monthly, or
// monthly i.i.d. parametric draws compounding to the calibrated annual
// mu/sigma).
func (pr Params) source(panel *scenario.Panel) scenario.Source {
	if panel != nil && panel.Periods() < minPanelMonths {
		panel = nil
	}
	months := pr.Years * 12
	if pr.Monthly && pr.monthlyCapable() {
		w := pr.Weights
		if panel != nil && w == nil {
			w = panel.Weights
		}
		if panel != nil {
			switch pr.central() {
			case "boot":
				return scenario.StationaryBootstrap{Panel: *panel, Weights: w, MeanBlock: 24, Periods: months}
			case "hist":
				c := scenario.HistoricalCohorts{Panel: *panel, Weights: w, Periods: months}
				if c.Count() > 0 {
					return c
				}
			}
		}
		cMu, cSigma, cDf := centralParams(pr, panel)
		// Monthly i.i.d. parametric draws that compound to the calibrated annual mu/sigma.
		return scenario.ParametricSource{
			Mu: math.Pow(1+cMu, 1.0/12) - 1, Sigma: cSigma / math.Sqrt(12), Df: cDf, Periods: months}
	}
	return pr.detailSource(panel, pr.Years)
}

// Compute runs the parametric model (no panel).
func Compute(pr Params) Result { return ComputeWithPanel(pr, nil) }

// ComputeWithPanel is Compute with an optional historical panel for the
// bootstrap/cohort models and live re-weighting.
func ComputeWithPanel(pr Params, panel *scenario.Panel) Result {
	if note := cohortsNote(pr, panel); note != "" {
		return Result{Note: note}
	}
	p := pr.plan()
	p.Source = pr.source(panel)
	res := computeFrom(pr, p)
	if res.Note == "" {
		res.Note = reliabilityCaveat(pr, panel)
	}
	return res
}

// reliabilityCaveat warns when the historical sample is too short to speak to a
// retirement-length horizon. A 27-year window (e.g. MSCI World since 1999) holds
// no independent 40-year retirement, so any precise ruin figure from it
// understates the long-horizon, sequence-of-returns risk that broad, century-long
// samples reveal (Anarkulova, Cederburg & O'Doherty 2023 find materially higher
// failure rates for a fixed 4% rule). Returns an empty string when the sample is
// adequate or the model is purely parametric.
func reliabilityCaveat(pr Params, panel *scenario.Panel) string {
	lens := pr.central()
	if panel == nil || (lens != "boot" && lens != "hist") {
		return ""
	}
	histYears := panel.Periods() / 12
	if histYears >= pr.Years {
		return ""
	}
	return fmt.Sprintf(
		"Caution: the historical sample is %d years but the horizon is %d, so it contains no independent full-length retirement. The ruin figure is optimistic about long-horizon sequence risk; broad, century-long studies find a fixed 4%% rule fails far more often.",
		histYears, pr.Years)
}

// cohortsNote returns a user-facing caveat when the selected model is the
// historical-windows one but the panel holds too little history for the
// horizon, otherwise an empty string. The check runs on the parameters, not
// the built source: detailSource quietly falls back to the central case in
// that situation, and silently answering with a different model than the one
// the user selected is exactly what this note exists to prevent.
func cohortsNote(pr Params, panel *scenario.Panel) string {
	if pr.central() != "hist" || panel == nil {
		return ""
	}
	w := pr.Weights
	if w == nil {
		w = panel.Weights
	}
	hc := scenario.HistoricalCohorts{Panel: *panel, Weights: w, Periods: pr.Years * 12}
	if hc.Count() == 0 {
		return fmt.Sprintf(
			"Not enough history for a %d-year horizon under the cohorts model (only %d years of aligned data). Use the bootstrap or parametric model, or shorten the horizon.",
			pr.Years, panel.Periods()/12)
	}
	return ""
}

// computeFrom runs the simulation and renders the charts for a built plan.
func computeFrom(pr Params, p decumul.Plan) Result {
	if pr.NPaths == 0 {
		pr.NPaths = 5000
	}
	seed := uint64(7)

	// buffer arbitrage curve (ruin and terminal vs buffer years). BufferYears
	// applies to every Source, so this sweep cannot fail; surface any error
	// rather than hide it.
	bufVals := []float64{0, 1, 2, 3, 4, 5, 6, 8, 10}
	// The sweep and the headline ensemble below are independent: run them at
	// once.
	var sweep []decumul.SweepPoint
	var e decumul.Ensemble
	var sweepErr, simErr error
	ctx := pr.computationContext()
	concurrently(2, func(i int) {
		if i == 0 {
			sweep, sweepErr = p.Sweep1DContext(ctx, decumul.BufferYears, bufVals, pr.NPaths, simWorkers, seed)
			return
		}
		// headline outcome and recovery distribution at the selected buffer.
		e, simErr = p.SimulateContext(ctx, pr.NPaths, simWorkers, seed)
	})
	if sweepErr != nil {
		return Result{Note: sweepErr.Error()}
	}
	if simErr != nil {
		return Result{Note: simErr.Error()}
	}
	o := e.Outcome()
	// The drawdown-shape detail stats are computed on the SURVIVING paths:
	// with any ruin at all, the all-paths minima saturate at -100%/yr and a
	// 100% drawdown, which restates "some paths ruin" (already the headline)
	// and hides the useful figure, how rough the ride gets even when the plan
	// works. Ruin itself stays computed on every path.
	so := survivors(e).Outcome()
	// Recovery-time distribution: keep the first years legible and fold the long
	// tail into a single "12y+" bucket, rather than 45 unreadable slivers.
	const recoveryCap = 12
	var bars []chart.Bar
	var tail float64
	for _, b := range e.RecoveryTimeDistribution() {
		if b.Years <= recoveryCap {
			bars = append(bars, chart.Bar{
				Label: fmt.Sprintf("%dy", b.Years),
				Value: b.Share * 100,
				Text:  fmt.Sprintf("%.0f%%", b.Share*100),
			})
		} else {
			tail += b.Share
		}
	}
	if tail > 0 {
		bars = append(bars, chart.Bar{
			Label: fmt.Sprintf("%dy+", recoveryCap),
			Value: tail * 100,
			Text:  fmt.Sprintf("%.0f%%", tail*100),
		})
	}

	wr := math.NaN()
	if pr.Capital > 0 {
		wr = pr.NeedAnnual / pr.Capital * 100
	}
	underwaterCard := Card{Label: "Median years below peak wealth", Value: fmt.Sprintf("%.0f y", o.MedianYearsUnderwater)}
	worstCAGRCard := Card{Label: "Worst 10y real wealth CAGR (surviving p5)", Value: fmtMetric("%.1f%%/yr", so.Worst10yP5*100)}
	if pr.ABW {
		underwaterCard.Value = "n/a (draws down by design)"
		underwaterCard.Help = "ABW intentionally amortizes wealth to zero over the horizon, so years below peak wealth are not meaningful."
		worstCAGRCard.Value = "n/a (draws down by design)"
		worstCAGRCard.Help = "ABW intentionally amortizes wealth to zero over the horizon, so wealth CAGR net of withdrawals is not meaningful."
	}
	return Result{
		// The hero strip (/api/models) carries the multi-model ruin and safe
		// withdrawal shown in the UI; these detail metrics are computed for the
		// API response and the tests, not rendered on the page.
		Cards: []Card{
			{Label: "Ruin", Value: fmt.Sprintf("%.1f%%", o.RuinProb*100)},
			{Label: "Withdrawal rate", Value: fmtMetric("%.2f%%", wr)},
			{Label: "Terminal wealth (p50)", Value: fmtWealth(o.TerminalP50)},
			{Label: "Terminal wealth (p5)", Value: fmtWealth(o.TerminalP5)},
			underwaterCard,
			worstCAGRCard,
			{Label: "Worst drawdown (surviving 5%)", Value: fmtMetric("%.1f%%", so.CDaR*100)},
			{Label: "Median cumulative tax", Value: fmtWealth(o.MedianCumTax)},
			{Label: "Effective tax rate", Value: fmtMetric("%.1f%%", o.EffectiveTaxRate*100)},
		},
		// Two single-axis panels sharing the x axis instead of a dual-axis
		// chart: each curve gets its own honest scale, so the interior
		// optimum in ruin and the growth drag on terminal wealth both show.
		ArbitrageSVG: darkMultiLine(chart.Options{Title: "Ruin % vs buffer years", Width: 720, Height: 300},
			"Buffer years", "Ruin %", []chart.XYSeries{ruinSeries(sweep)},
			chart.Marker{Axis: 'x', Value: pr.BufferYears, Label: "your buffer"}),
		Arbitrage2SVG: darkMultiLine(chart.Options{Title: "Median terminal wealth vs buffer years", Width: 720, Height: 300},
			"Buffer years", "Terminal p50 M€", []chart.XYSeries{terminalSeries(sweep)},
			chart.Marker{Axis: 'x', Value: pr.BufferYears, Label: "your buffer"}),
		RecoverySVG: darkBars(chart.Options{Title: "Recovery time", XLabel: "years to climb back, share of every underwater spell",
			Width: 600, Height: 340}, bars),
	}
}

// survivors filters an ensemble down to its non-ruined paths, for the detail
// statistics that saturate meaninglessly once any path hits zero.
func survivors(e decumul.Ensemble) decumul.Ensemble {
	out := decumul.Ensemble{Years: e.Years, Paths: make([]decumul.PathResult, 0, len(e.Paths))}
	for _, p := range e.Paths {
		if !p.Ruined {
			out.Paths = append(out.Paths, p)
		}
	}
	return out
}

// survivingSpendCV computes SpendCV across the non-ruined paths of e without
// copying PathResult structs, matching survivors(e).SpendCV() bit for bit.
func survivingSpendCV(e decumul.Ensemble) float64 {
	var sum float64
	var n int
	for i := range e.Paths {
		p := &e.Paths[i]
		if p.Ruined {
			continue
		}
		yrs := len(p.Spend)
		if p.LifeYears > 0 && p.LifeYears < yrs {
			yrs = p.LifeYears
		}
		for _, s := range p.Spend[:yrs] {
			sum += s
			n++
		}
	}
	if n == 0 {
		return math.NaN()
	}
	mean := sum / float64(n)
	if mean == 0 {
		return math.NaN()
	}
	var v float64
	for i := range e.Paths {
		p := &e.Paths[i]
		if p.Ruined {
			continue
		}
		yrs := len(p.Spend)
		if p.LifeYears > 0 && p.LifeYears < yrs {
			yrs = p.LifeYears
		}
		for _, s := range p.Spend[:yrs] {
			v += (s - mean) * (s - mean)
		}
	}
	return math.Sqrt(v/float64(n)) / mean
}

// fmtWealth renders a real-euro amount with a readable unit: M€ with two
// decimals from a million up, k€ below.
func fmtWealth(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "n/a"
	}
	if v >= 1e6 || v <= -1e6 {
		return fmt.Sprintf("%.2f M€", v/1e6)
	}
	return fmt.Sprintf("%.0f k€", v/1000)
}

func fmtMetric(format string, v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "n/a"
	}
	return fmt.Sprintf(format, v)
}

// Capital search bounds shared by the planning curves.
const solveLo, solveHi = 200000.0, 6000000.0

// ruinSeries is the ruin-probability curve (%) against buffer years. The name
// stays empty: the panel title carries it, so no one-entry legend is drawn.
func ruinSeries(s []decumul.SweepPoint) chart.XYSeries {
	xs, ys := make([]float64, len(s)), make([]float64, len(s))
	for i, p := range s {
		xs[i], ys[i] = p.Value, p.RuinProb*100
	}
	return chart.XYSeries{Xs: xs, Ys: ys, Color: chart.PaletteColor(3)}
}

// terminalSeries is the median terminal-wealth curve (M€) against buffer
// years; unnamed for the same one-series-no-legend reason as ruinSeries.
func terminalSeries(s []decumul.SweepPoint) chart.XYSeries {
	xs, ys := make([]float64, len(s)), make([]float64, len(s))
	for i, p := range s {
		xs[i], ys[i] = p.Value, p.TerminalP50/1e6
	}
	return chart.XYSeries{Xs: xs, Ys: ys, Color: chart.PaletteColor(2)}
}
