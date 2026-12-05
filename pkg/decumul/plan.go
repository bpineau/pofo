package decumul

import (
	"context"
	"math"

	"github.com/bpineau/pofo/pkg/scenario"
)

// Cashflow is a real annual income (e.g. a pension or side income) received
// from FromYear (0-based) until ToYear (exclusive); it reduces the net amount
// sold from the portfolio. A zero ToYear runs to the horizon, so a lifelong
// pension leaves it unset while a temporary rental/activity income bounds it.
// Cashflows are modelled as income, not as an asset.
//
// Owner and Reversion only matter once the plan draws lifetimes (see
// Lifetime); their zero values are exactly the historical behaviour, an income
// the whole household receives for as long as it exists.
type Cashflow struct {
	FromYear int     // first year it pays, 0-based
	ToYear   int     // exclusive end; 0 = to the horizon
	Annual   float64 // real income of the FIRST year it pays, in the units of Plan.Capital
	// Owner names the life the flow depends on. The zero value, Household,
	// pays while anyone is alive.
	Owner Owner
	// Reversion is the share of Annual that keeps being paid to the SURVIVOR
	// after Owner's death: 0 stops the flow outright, 0.54 is the order of a
	// French pension reversion. Ignored for a Household flow, and moot when
	// there is nobody left to revert to.
	Reversion float64
	// Drift is the flow's REAL growth per year, a FRACTION, compounding from
	// FromYear: Annual is the first payment and each later one is (1+Drift)
	// times the one before (see AmountAt). The kernel runs in real money, so
	// the zero value is a flow indexed exactly on inflation, which is what
	// every flow silently was before the field existed. A pension revalued at
	// inflation minus half a point is -0.005, and it has lost 18 % of its
	// purchasing power after forty years (0.995^40 = 0.82); a positive drift
	// is a flow that outruns prices.
	Drift float64
}

// AmountAt is the flow's scheduled real amount in a plan year: zero outside
// [FromYear, ToYear), Annual in FromYear, then compounded at Drift once a
// year. It is the amount promised, before any death: the kernel applies Owner
// and Reversion on top of it, and the household's own forecasts (the present
// value the amortization rule and the risk-based guardrail fold into wealth)
// adjust it only for deaths already observed by the decision year.
func (c Cashflow) AmountAt(year int) float64 {
	if year < c.FromYear || (c.ToYear != 0 && year >= c.ToYear) {
		return 0
	}
	if c.Drift == 0 {
		return c.Annual // the historical flow, bit for bit
	}
	return c.Annual * math.Pow(1+c.Drift, float64(year-c.FromYear))
}

// forecastAt is the flow's amount for a future year as forecast by the
// household at decision year from: anyone alive at from is assumed to stay
// alive through the planning horizon, while a death already observed before
// from already applies its reversion.
func (c Cashflow) forecastAt(from, year int, l life) float64 {
	amount := c.AmountAt(year)
	if amount == 0 {
		return 0
	}
	switch c.Owner {
	case Self, Partner:
		switch {
		case l.alive(c.Owner, from):
			return amount
		case l.alive(c.Owner.other(), from):
			return amount * c.Reversion
		}
		return 0
	}
	return amount
}

// paidAt is the flow's amount in a given year, after its owner's death and
// the reversion. Without a drawn lifetime every member is alive throughout, so
// this is the scheduled amount.
func (c Cashflow) paidAt(year int, l life) float64 {
	amount := c.AmountAt(year)
	if amount == 0 {
		return 0
	}
	switch c.Owner {
	case Self, Partner:
		switch {
		case l.alive(c.Owner, year):
			return amount
		case l.alive(c.Owner.other(), year):
			return amount * c.Reversion
		}
		return 0
	}
	return amount
}

// BufferSleeve is a low-volatility cash or inflation-linked pocket sized at
// Years times annual spending (capped at the capital). It earns RealReturn
// and is drained first while the portfolio drawdown exceeds DrawThreshold;
// otherwise it is refilled from growth, by at most RefillCap of growth/year.
//
// RealReturn also distinguishes the sleeve's nature: an inflation-linked sleeve
// holds its value in real terms (RealReturn ≈ 0), while pure cash bleeds to
// inflation (a negative real return), so the same field models both.
//
// RefillStopYear implements a melting / glidepath buffer: once that year is
// reached the buffer is no longer refilled (0 = always refill), so the sleeve
// can cover the early sequence-risk window and then be left to run down.
//
// RefillThreshold, when set, refills the buffer only while the drawdown is at
// or below it, so a written rule such as "draw beyond 10 %, refill only once
// back within 5 % of the peak" leaves a dead band in between where the buffer
// is neither drawn nor refilled. nil refills whenever the buffer is not drawn.
//
// DrawThreshold, RefillCap and RefillThreshold are pointers so a nil leaves the
// default while an explicit zero is honoured (always draw the buffer, never
// refill, refill only at a new peak), which a plain zero field could not
// express.
type BufferSleeve struct {
	Years           float64  // size in years of NeedAnnual; 0 = no buffer
	RealReturn      float64  // real return per year, a FRACTION (-0.02 for cash under 2 % inflation)
	DrawThreshold   *float64 // nil = 0.10; 0 = always tap the buffer first
	RefillCap       *float64 // nil = 0.50; 0 = never refill
	RefillStopYear  int      // stop refilling from this year (0 = never stop)
	RefillThreshold *float64 // nil = refill whenever not drawing; else refill only while drawdown <= it
}

// DefaultBufferDrawThreshold is the wealth drawdown fraction that taps a
// buffer with no explicit DrawThreshold.
const DefaultBufferDrawThreshold = 0.10

// DefaultBufferRefillCap is the maximum fraction of growth wealth moved into
// the buffer each year when RefillCap is unset.
const DefaultBufferRefillCap = 0.50

// refillsAt reports whether the buffer is still refilled in the given year,
// implementing the glidepath cutoff.
func (b BufferSleeve) refillsAt(year int) bool {
	return b.RefillStopYear == 0 || year < b.RefillStopYear
}

// drawThreshold resolves DrawThreshold, applying the 0.10 default when unset.
func (b BufferSleeve) drawThreshold() float64 {
	if b.DrawThreshold == nil {
		return DefaultBufferDrawThreshold
	}
	return *b.DrawThreshold
}

// refillsBelow reports whether drawdown dd allows a refill (see
// RefillThreshold).
func (b BufferSleeve) refillsBelow(dd float64) bool {
	return b.RefillThreshold == nil || dd <= *b.RefillThreshold
}

// refillCap resolves RefillCap, applying the 0.50 default when unset.
func (b BufferSleeve) refillCap() float64 {
	if b.RefillCap == nil {
		return DefaultBufferRefillCap
	}
	return *b.RefillCap
}

// FlexRule cuts the year's withdrawal from the portfolio by Cut (e.g. 0.25)
// whenever the portfolio drawdown exceeds Threshold (e.g. 0.20) or, when
// WRThreshold is set, whenever the current withdrawal rate (this year's net
// need over the portfolio value) exceeds it. The two triggers OR together, matching the
// written-rules style "cut when drawdown > 20% or current rate > 3.6%"; a
// zero WRThreshold keeps the drawdown-only behaviour. A zero rule is inactive.
//
// The cut applies to the lifestyle part of the NET withdrawal: the spending
// the pensions and other incomes leave to the portfolio, not the household's
// whole budget. With 40 k of spending, 30 k of pension and a 0.25 cut, the
// year draws 7.5 k instead of 10 k: the household lives on 37.5 k, 6.25 % less.
// A dated expense (a negative Cashflow) is never cut: it is a fixed cost.
// Flex only acts on the fixed rule; Plan.OverridesFlex lists the rules that
// take precedence over it.
type FlexRule struct {
	Threshold, Cut float64 // drawdown trigger and cut of the net withdrawal, FRACTIONS (0.20, 0.25)
	WRThreshold    float64 // current withdrawal-rate trigger, a FRACTION; 0 = off
}

// triggered reports whether the cut applies given the current drawdown and
// the year's net need against the portfolio value.
func (f FlexRule) triggered(dd, need, total float64) bool {
	if dd > f.Threshold {
		return true
	}
	return f.WRThreshold > 0 && total > 0 && need/total > f.WRThreshold
}

// Ratchet is a Kitces-style only-up spending rule: once total real wealth
// exceeds Trigger times the initial capital, the spending level rises by Step
// (real euros per year), at most once per Cooldown years and never past Cap.
// MaxWR optionally vetoes a raise while the current withdrawal rate is above
// it, so the level only ratchets when the rate is comfortable. Raises are
// permanent (the level never steps back down; the flex cut still applies on
// top in downturns). A zero Trigger or Step leaves the rule inactive.
type Ratchet struct {
	Trigger  float64 // raise when wealth > Trigger × initial capital (e.g. 1.2)
	Step     float64 // real € added to the annual spending level per raise
	Cap      float64 // ceiling on the ratcheted level (0 = none)
	Cooldown int     // minimum years between raises (0 = none)
	MaxWR    float64 // veto raises while spending/wealth exceeds this (0 = none)
}

// active reports whether the ratchet is configured.
func (r Ratchet) active() bool { return r.Trigger > 0 && r.Step > 0 }

// raise applies the rule for one year: given the current level, wealth,
// initial capital, year and last raise year, it returns the (possibly raised)
// level and the updated last raise year.
func (r Ratchet) raise(level, total, capital0 float64, year, lastRaise int) (float64, int) {
	switch {
	case !r.active() || total <= 0 || total < r.Trigger*capital0:
		return level, lastRaise
	case year-lastRaise < r.Cooldown:
		return level, lastRaise
	case r.MaxWR > 0 && level/total > r.MaxWR:
		return level, lastRaise
	case r.Cap > 0 && level >= r.Cap:
		return level, lastRaise
	}
	level += r.Step
	if r.Cap > 0 && level > r.Cap {
		level = r.Cap
	}
	return level, year
}

// Guardrails is a Guyton-Klinger-style withdrawal rule: real spending starts at
// NeedAnnual and is re-checked against the current withdrawal rate
// (spending / portfolio). Above Upper it is cut by Cut, below Lower it is raised
// by Raise, keeping spending inside a band as the portfolio moves. It is a
// richer alternative to FlexRule (a single drawdown-triggered cut); when active
// it replaces FlexRule. A zero rule is inactive.
//
// Floor, when set, is the yearly real spending level cuts never go below (the
// household's incompressible standard, in euros). Without it, repeated cuts
// compound geometrically in a persistent bear: the rule then trades nearly all
// ruin risk for an unbounded lifestyle risk. A floor re-creates some ruin (the
// floor itself can prove unsustainable) but bounds the descent.
//
// Cap, when set, is the yearly real spending level raises never push past:
// without it a long bull market raises spending 10 % at a time with no end,
// which turns the rule's upside into a lifestyle the household never chose.
//
// NetOfIncome changes the sensor. The 2006 rule reads spending / portfolio,
// so a pension arriving in year 14 leaves the rate where it was although the
// portfolio now pays far less of the budget. With NetOfIncome the rate is what
// the portfolio actually pays, (spending - income) / portfolio, and the band
// is re-centred on that rate, at its relative width, every year an income
// starts or stops (a Cashflow's FromYear or ToYear): without the re-centring
// the pension's arrival would crush the measured rate and fire raise after
// raise for the wrong reason. Upper and Lower then frame the NET rate of
// year 0; a year where income covers the whole budget reads a zero rate and
// keeps its band.
//
// The annual kernel evaluates the rule yearly (Guyton-Klinger's own cadence);
// the monthly kernel evaluates it every month at the pace-preserving step
// (see stepped) so a persistent breach produces the same annual intensity
// without the anniversary-date lottery of a once-a-year check.
type Guardrails struct {
	Upper, Lower float64 // withdrawal-rate guardrails, e.g. 0.06 and 0.03
	Cut, Raise   float64 // proportional spending adjustments, e.g. 0.10 each
	Floor        float64 // spending level cuts stop at (euros/yr); 0 = none
	Cap          float64 // spending level raises stop at (euros/yr); 0 = none
	NetOfIncome  bool    // read the rate on the portfolio's net withdrawal, re-centred at each income step
}

// active reports whether the guardrails band is set.
func (g Guardrails) active() bool { return g.Upper > 0 && g.Lower > 0 }

// adjust moves spending toward the band given the current withdrawal rate,
// read as spending / portfolio.
func (g Guardrails) adjust(spending, portfolio float64) float64 {
	if portfolio <= 0 {
		return spending
	}
	return g.move(spending, spending/portfolio)
}

// move applies one guardrail decision for the withdrawal rate wr.
func (g Guardrails) move(spending, wr float64) float64 {
	switch {
	case wr > g.Upper:
		cut := spending * (1 - g.Cut)
		if g.Floor > 0 {
			cut = math.Max(cut, math.Min(spending, g.Floor))
		}
		spending = cut
	case wr < g.Lower:
		raised := spending * (1 + g.Raise)
		if g.Cap > 0 {
			raised = math.Min(raised, math.Max(spending, g.Cap))
		}
		spending = raised
	}
	return spending
}

// netMove is the NetOfIncome decision: the rate is the net withdrawal the
// budget leaves after income, over the portfolio.
func (g Guardrails) netMove(spending, budget, income, portfolio float64) float64 {
	if portfolio <= 0 {
		return spending
	}
	return g.move(spending, netAfter(budget, income)/portfolio)
}

// recentred returns the band re-centred on the net rate wr, at its relative
// width; a non-positive rate (income covers the budget) keeps the band.
func (g Guardrails) recentred(wr float64) Guardrails {
	centre := (g.Upper + g.Lower) / 2
	if wr <= 0 || centre <= 0 {
		return g
	}
	k := wr / centre
	g.Upper *= k
	g.Lower *= k
	return g
}

// stepped returns the rule with its moves rescaled to n evaluations per year,
// so a breach persisting a full year compounds to the same annual adjustment:
// (1-cut_n)^n == 1-Cut and (1+raise_n)^n == 1+Raise. The band and the floor
// are levels, not rates, and stay unchanged.
func (g Guardrails) stepped(n int) Guardrails {
	if n <= 1 {
		return g
	}
	inv := 1 / float64(n)
	g.Cut = 1 - math.Pow(1-g.Cut, inv)
	g.Raise = math.Pow(1+g.Raise, inv) - 1
	return g
}

// Tax grosses up a net withdrawal taken by selling part of a growth sleeve
// whose market value is growth and whose cost basis is cost. It returns the
// gross amount to sell, the new cost basis after the sale, and the tax paid.
type Tax interface {
	// GrossUp returns the gross sale that nets net after tax, the cost
	// basis left after it and the tax paid; a sale is capped at growth.
	GrossUp(net, growth, cost float64) (gross, newCost, taxPaid float64)
}

// CTOFlatTax is the French taxable-account flat tax: only the realised gain
// fraction of a sale is taxed at Rate, so the effective rate starts low and
// drifts toward Rate as unrealised gains compound.
type CTOFlatTax struct {
	Rate float64 // on the realised gain, a FRACTION (0.314 for the 2026 PFU)
}

// GrossUp implements Tax.
func (t CTOFlatTax) GrossUp(net, growth, cost float64) (gross, newCost, taxPaid float64) {
	if growth <= 0 {
		return net, cost, 0
	}
	gainFrac := 1 - cost/growth
	if gainFrac < 0 {
		gainFrac = 0
	}
	eff := t.Rate * gainFrac
	gross = net
	if eff < 1 {
		gross = net / (1 - eff)
	}
	if gross > growth {
		gross = growth // sale capped at the available market value
	}
	newCost = cost * (1 - gross/growth)
	// Tax is the effective rate on the gross actually sold; deriving it from
	// the requested net (gross - net) would misstate it, even turning negative,
	// when the sale was capped and delivers less than net.
	return gross, newCost, gross * eff
}

// Plan is a full decumulation scenario.
type Plan struct {
	Capital    float64    // starting wealth, any currency unit (the buffer comes out of it)
	NeedAnnual float64    // real net spending per year, same unit, before Cashflows
	Cashflows  []Cashflow // real incomes (pensions, rents) that reduce what is sold
	// Lumps are one-off capital events (an inheritance in, a purchase out),
	// applied at the start of their year: see Lump. nil = none.
	Lumps  []Lump
	Years  int             // horizon in years; Source must draw at least as many periods
	Buffer BufferSleeve    // optional low-volatility pocket drawn in drawdowns
	Flex   FlexRule        // optional drawdown spending cut
	Tax    Tax             // taxes a sale from the growth sleeve; nil = untaxed
	Source scenario.Source // draws the growth sleeve's REAL yearly returns
	Guard  Guardrails      // optional Guyton-Klinger spending rule (replaces Flex when active)
	// RiskGuard is the risk-based guardrail (Kitces/Morningstar). It is the
	// same architecture as Guard with a horizon-aware sensor, and it takes
	// precedence over Guard, Flex and Ratchet when active.
	RiskGuard RiskGuardrails
	Ratchet   Ratchet // optional only-up spending rule (ignored while Guard is active)
	// Percent, when > 0, switches to a percentage-of-portfolio withdrawal (a
	// constant share, not the age-based VPW): each year the household spends Percent of current total real
	// wealth instead of a fixed real need. It cannot ruin (spending is always a
	// fraction of what remains) but the standard of living swings with the
	// market, so it trades ruin risk for spending volatility, the other end of
	// the decumulation frontier. It overrides Flex, Guard and Ratchet, and runs
	// annually (a rebalancing rule), never monthly.
	Percent float64
	// Amortize, when true, switches to an amortization-based withdrawal (the
	// ABW / TPAW family): each year the household spends the actuarial
	// payment that would exhaust CURRENT wealth exactly over the REMAINING
	// horizon at the expected real return AmortReturn, like a mortgage run in
	// reverse and re-quoted yearly. It cannot ruin before the horizon
	// (spending is always the sustainable share of what remains) and it
	// cannot die rich by accident (the payment rises as the horizon
	// shortens); the cost is that income tracks the market, though more
	// smoothly than the constant percentage because the shortening horizon lifts the payout rate
	// over time. Overrides every other spending rule; annual.
	Amortize    bool
	AmortReturn float64 // expected real return the amortization assumes, a FRACTION; GeoMean(Source) is the honest value
	// Bounded, when active, is the bounded percent-of-portfolio rule
	// (Vanguard's "dynamic spending"): each year target Pct of current
	// wealth, but never move more than Up above or Down below last year's
	// real spending. The bounds smooth the percentage's swings into small yearly steps;
	// unlike the plain percentage it CAN ruin (in a deep bear the floor-bounded spending can
	// outrun the portfolio). Overrides Flex, Guard and Ratchet; annual.
	Bounded BoundedPct
	// Envelopes optionally splits the growth sleeve across tax wrappers
	// (CTO/PEA/AV), drained in slice order; nil keeps the single sleeve
	// taxed by Tax. See Envelope.
	// Envelopes splits the growth sleeve into ordered tax pockets (CTO, PEA,
	// AV), drained in slice order. nil keeps the historical single pocket
	// taxed by Tax with zero initial embedded gain. When non-empty, each
	// Envelope.Amount must be non-negative and, with several pockets, their sum
	// positive: DrawContext, SimulateOnContext and RuinProbOnContext return an
	// error otherwise, and the plain drivers panic rather than duplicate the
	// starting capital.
	Envelopes []Envelope
	// Inflation is the expected inflation rate per year, a FRACTION (0.02 =
	// 2 %/yr); 0 taxes real gains, the historical behaviour. The kernel runs
	// in real euros, but France (like most countries) taxes NOMINAL gains:
	// the cost basis of a holding is fixed in the euros of its purchase, so
	// in real terms it shrinks by 1/(1+Inflation) every year, and the gap it
	// opens is taxed like any other gain. Every pocket's basis is eroded that
	// way each period (monthly at the twelfth root under Monthly), which
	// makes the effective burden climb even on a flat real path. The
	// assurance-vie allowance (a nominal statutory amount) is not eroded, a
	// slightly generous simplification.
	Inflation float64
	// SpendSchedule optionally scales the base spending year by year (real
	// multipliers): a slow health-cost drift ({1, 1.005, 1.010, …}) or a
	// retirement smile (falling then rising). Years beyond the slice keep a
	// factor of 1; nil means constant real spending.
	SpendSchedule []float64
	// Monthly steps the kernel monthly (RunPathMonthly) instead of annually;
	// the Source must then yield monthly returns (Years*12 per path). The
	// wealth-based rules (Percent, Amortize, Bounded) are yearly rebalancing
	// decisions: under Monthly, Simulate and RunLedger compound each 12-month
	// block into one annual return (scenario.Annualize) before running the
	// annual kernel.
	Monthly bool
	// MarketDrawdown measures the drawdown that taps the buffer and triggers
	// the flex cut on the growth sleeve's RETURNS (a flow-neutral index of its
	// real performance) instead of on total wealth. Wealth also falls because
	// the household spends it: a portfolio returning exactly zero while it
	// pays 4 % a year stands 12 % under its peak after three years, and a
	// wealth-based trigger reads that planned spending-down as a crash. false
	// keeps the wealth-based drawdown.
	MarketDrawdown bool
	// Lifetime, when set, draws the household's lifespan inside every path
	// instead of running Years for certain: ruin becomes broke-while-alive,
	// the wealth left at death becomes a first-class output, and an Annuity
	// realises real mortality credits. nil keeps the fixed horizon, which is
	// the special case where the household is certain to reach the end.
	Lifetime *Lifetime
	// Annuity optionally converts part of the portfolio into a lifelong real
	// income at a chosen date. It needs a Lifetime and is ignored without one.
	Annuity *Annuity
	// PlanHorizon is the horizon the amortization rule (ABW/TPAW) plans over;
	// 0 means Years. The two differ only under a Lifetime, where Years must
	// run past any plausible age so the longevity tail is not truncated, while
	// the household still amortizes over the horizon it actually plans for.
	// The drawn lifespan is never visible to a spending rule.
	PlanHorizon int

	// tables holds, per year, the figures that are the same on every path of
	// a run; nil = compute them in the kernel. Only an ensemble driver sets
	// it, on its own copy of the plan (see withTables), so a table can never
	// outlive the fields it was computed from.
	tables     *yearTables
	runContext context.Context // set only on a driver's private plan copy
}

func (p *Plan) canceled() bool { return p.runContext != nil && p.runContext.Err() != nil }

// yearTables are the per-year figures a plan without a Lifetime shares across
// all its paths: every member is alive to the horizon and no annuity is ever
// bought there, so the income and its present value depend on the year alone.
// The kernels read them from here rather than rescanning the cashflows every
// year of every path; each entry is the very call it replaces, so the numbers
// are the same bits.
type yearTables struct {
	income []float64 // Plan.income by year
	pvRate float64   // the discount rate pv was computed at
	pv     []float64 // Plan.cashflowPV by year at pvRate; nil = none
}

// withTables returns the plan with its yearTables filled when its paths share
// them (no Lifetime, some Cashflows or Lumps), unchanged otherwise.
func (p Plan) withTables() Plan {
	p.tables = nil // recomputed from the fields as they are now
	if p.Lifetime != nil || (len(p.Cashflows) == 0 && len(p.Lumps) == 0) {
		return p
	}
	lf := p.life(Lives{})
	t := &yearTables{income: make([]float64, p.Years)}
	for k := range t.income {
		t.income[k] = p.income(k, lf)
	}
	// At most one rule discounts future income, at its own rate.
	rate, discounts := 0.0, false
	switch {
	case p.Amortize:
		rate, discounts = p.AmortReturn, true
	case p.RiskGuard.active():
		rate, discounts = p.RiskGuard.PVRate, true
	}
	if discounts {
		t.pvRate, t.pv = rate, make([]float64, p.Years)
		for k := range t.pv {
			t.pv[k] = p.cashflowPV(k, rate, lf)
		}
	}
	p.tables = t
	return p
}

// planYears is the horizon the spending rules plan over.
func (p *Plan) planYears() int {
	if p.PlanHorizon > 0 {
		return p.PlanHorizon
	}
	return p.Years
}

// monthlyKernel reports whether this plan steps through the monthly kernel.
func (p *Plan) monthlyKernel() bool {
	return p.Monthly && p.Percent <= 0 && !p.Amortize && !p.Bounded.active()
}

// OverridesFlex reports whether a spending rule that takes precedence over
// Flex and Ratchet is active: amortization (ABW), bounded or plain percent of
// portfolio, or either guardrails flavour. Under one, the kernel never reads
// Flex or Ratchet, so a lever built on them changes nothing.
func (p Plan) OverridesFlex() bool {
	return p.Amortize || p.Bounded.active() || p.Percent > 0 || p.Guard.active() || p.RiskGuard.active()
}

// requiredPeriods is the minimum number of return periods a source or draw
// must supply for this plan (Years*12 when Monthly, Years otherwise).
func (p *Plan) requiredPeriods() int {
	if p.Monthly {
		return p.Years * 12
	}
	return p.Years
}

// runPath dispatches to the monthly or the annual kernel; Simulate and the
// sweeps go through it so a monthly plan is simulated end to end, while the
// annual RunPath stays the validated reference (and its golden tests). The
// wealth-based rules (percent of portfolio, ABW, bounded %) are yearly rebalancing decisions
// and always run on the annual kernel, compounding monthly sequences by 12
// first when Monthly is set.
// buf, when long enough, backs the path's two series (see newPathResult); nil
// lets the kernel allocate them itself.
func (p *Plan) runPath(seq scenario.Sequence, lives Lives, buf []float64) PathResult {
	if p.monthlyKernel() {
		return p.runPathMonthly(seq, lives, buf)
	}
	if p.Monthly {
		seq = scenario.Annualize(seq, 12)
	}
	return p.runPathAnnual(seq, lives, buf, nil)
}

// RiskGuardrails is the risk-based guardrail (Kitces & Tharp, industrialised
// by Morningstar): the Guyton-Klinger architecture with a better sensor.
//
// The 2006 rule compares the current withdrawal rate to a band around the
// INITIAL rate, a sensor blind to everything that has happened since: it does
// not know that the horizon has shortened, nor that a pension is about to
// start. It therefore cuts a 78-year-old whose remaining horizon makes 6 %
// perfectly sustainable, and stays silent on a 52-year-old drifting toward
// trouble. Here the band tracks the rate that is still SAFE for the remaining
// horizon (SafeWR, one entry per year, solved by the caller under a return
// model), and the rate is measured on total wealth: the portfolio plus the
// discounted value of the cashflows still to come, the same total-wealth view
// the amortization rule takes.
//
// Everything else is Guyton-Klinger: leaving the band by the top cuts spending
// by Cut, leaving it by the bottom raises it by Raise, and Floor bounds the
// descent (without it, repeated cuts compound into an unbounded lifestyle
// risk, which is the pathology the 2006 rule is known for).
type RiskGuardrails struct {
	// SafeWR is the band's moving centre: the sustainable withdrawal rate for
	// the horizon remaining at each year index, as a fraction of total wealth.
	// It is a planning table, computed once by the caller (a solve per horizon
	// under its return model), never re-derived inside the path.
	SafeWR []float64
	Band   float64 // relative half-width around SafeWR (0.20 = the classic ±20 %)
	Cut    float64 // proportional cut when the rate leaves the band by the top
	Raise  float64 // proportional raise when it leaves by the bottom
	Floor  float64 // spending level cuts stop at (euros/yr); 0 = none
	// Cap is the spending level raises never exceed (euros/yr; 0 = none), and
	// it is not optional in practice. The band's centre runs away as the
	// horizon shortens (a five-year horizon is "safe" at 20 % a year), so an
	// uncapped rule keeps raising every year until the household is spending a
	// liquidation rate it cannot fund, which the kernel then counts as ruin.
	// Capping the ratchet keeps the raise a lifestyle decision rather than a
	// terminal countdown, exactly as the practitioners' implementations do.
	Cap float64
	// PVRate discounts the future cashflows into the sensor's wealth. Use the
	// plan's expected real return, as the amortization rule does.
	PVRate float64
}

// active reports whether the risk-based rule is set.
func (g RiskGuardrails) active() bool {
	return len(g.SafeWR) > 0 && g.Band > 0 && (g.Cut > 0 || g.Raise > 0)
}

// safeAt is the band's centre for year k, holding the last tabulated rate for
// any year past the table (a horizon extended beyond what the caller solved).
func (g RiskGuardrails) safeAt(k int) float64 {
	switch {
	case k < 0:
		k = 0
	case k >= len(g.SafeWR):
		k = len(g.SafeWR) - 1
	}
	return g.SafeWR[k]
}

// adjust moves spending toward the band, given total wealth (portfolio plus
// the discounted cashflows to come) and the year index.
func (g RiskGuardrails) adjust(spending, wealth float64, k int) float64 {
	safe := g.safeAt(k)
	if wealth <= 0 || safe <= 0 {
		return spending
	}
	switch wr := spending / wealth; {
	case wr > safe*(1+g.Band):
		cut := spending * (1 - g.Cut)
		if g.Floor > 0 {
			cut = math.Max(cut, math.Min(spending, g.Floor))
		}
		spending = cut
	case wr < safe*(1-g.Band):
		raised := spending * (1 + g.Raise)
		if g.Cap > 0 {
			raised = math.Min(raised, math.Max(spending, g.Cap))
		}
		spending = raised
	}
	return spending
}

// stepped rescales the moves to n evaluations per year, exactly like
// Guardrails.stepped: a breach persisting a full year compounds to the same
// annual adjustment. The band, the table and the floor are levels, not rates.
func (g RiskGuardrails) stepped(n int) RiskGuardrails {
	if n <= 1 {
		return g
	}
	inv := 1 / float64(n)
	g.Cut = 1 - math.Pow(1-g.Cut, inv)
	g.Raise = math.Pow(1+g.Raise, inv) - 1
	return g
}

// BoundedPct parametrises the bounded percent-of-portfolio rule: target Pct
// of current wealth, with the yearly change in real spending clamped to
// [+Up, -Down] (Vanguard's classic bounds are +5% / -2.5%).
type BoundedPct struct {
	Pct, Up, Down float64 // FRACTIONS: 0.04, 0.05, 0.025; a zero Pct is inactive
}

// active reports whether the bounded rule is set.
func (b BoundedPct) active() bool { return b.Pct > 0 }

// clampStep bounds this year's target spending by last year's level.
func (b BoundedPct) clampStep(target, prev float64) float64 {
	if hi := prev * (1 + b.Up); target > hi {
		return hi
	}
	if lo := prev * (1 - b.Down); target < lo {
		return lo
	}
	return target
}

// pmt is the begin-of-year payment that exhausts wealth exactly over n
// periods at rate r (the kernel withdraws first, then applies the return, so
// the annuity is due, not ordinary). n <= 0 or r <= -1 spends everything;
// near-zero rates (|r| < 1e-9) spread wealth linearly.
func pmt(wealth, r float64, n int) float64 {
	if n <= 0 || r <= -1 {
		return wealth
	}
	if math.Abs(r) < 1e-9 {
		return wealth / float64(n)
	}
	f := math.Pow(1+r, float64(n))
	return wealth * r * f / (f - 1) / (1 + r)
}

// needAt is the scheduled net spending in a given year: the base need scaled
// by the spend schedule and by any survivor adjustment, minus the income
// active that year, floored at 0.
func (p *Plan) needAt(year int, l life) float64 {
	return p.needAtWith(year, l, p.income(year, l))
}

// needAtWith is needAt with the year's income already in hand. The kernels
// read that income once a year (Plan.income) and hand it to every spending
// rule, through this and netAfter, instead of rescanning the cashflows for
// each of them: the arithmetic is identical, but a year costs one scan rather
// than three (thirteen in the monthly kernel), which the profile showed was
// the kernel's single largest cost.
func (p *Plan) needAtWith(year int, l life, income float64) float64 {
	return netAfter(p.NeedAnnual*p.schedAt(year)*l.spendFactor(year), income)
}

// schedAt is the spending multiplier for a year: SpendSchedule[year] when
// present, 1 otherwise.
func (p *Plan) schedAt(year int) float64 {
	if year < len(p.SpendSchedule) {
		return p.SpendSchedule[year]
	}
	return 1
}

// cashflowPV is the present value, discounted at r to year from, of every
// income between from (inclusive) and the planning horizon. The amortization
// rule adds it to the portfolio's liquidation value so a future pension raises
// today's sustainable budget, the TPAW treatment of retirement income.
//
// This is the HOUSEHOLD's forecast at year from: it adjusts for deaths already
// observed by year from (reverted pensions, stopped single-life annuities),
// never for future deaths it cannot know about.
func (p *Plan) cashflowPV(from int, r float64, l life) float64 {
	if t := p.tables; t != nil && t.pv != nil && r == t.pvRate && from < len(t.pv) && from < l.firstDeath() {
		return t.pv[from]
	}
	if len(p.Cashflows) == 0 && len(p.Lumps) == 0 && l.annuity == 0 {
		return 0 // no income to discount; skip the whole horizon scan
	}
	if r <= -1 {
		return 0
	}
	// The discount factor is (1+r)^-(j-from): it starts at 1 for j==from and is
	// one extra division of (1+r) per year, so accumulate it multiplicatively
	// instead of calling math.Pow every year. The amortization rule calls this
	// once per simulated year, making the naive form quadratic in the horizon
	// and math.Pow its dominant cost.
	pv, disc, inv := 0.0, 1.0, 1/(1+r)
	for j := from; j < p.planYears(); j++ {
		cf := l.annuityPlannedAt(from, j)
		for _, c := range p.Cashflows {
			cf += c.forecastAt(from, j, l)
		}
		// A lump of year from is already in the portfolio when that year's
		// budget is set (the kernels apply it first): only later ones are
		// still to come.
		if j > from && len(p.Lumps) > 0 {
			cf += p.lumpAt(j)
		}
		// A dated expense (a negative flow or lump) lowers the forecast as
		// surely as a pension raises it.
		if cf != 0 {
			pv += cf * disc
		}
		disc *= inv
	}
	return pv
}

// incomeStep reports whether an income starts or stops in year k: the years a
// NetOfIncome guardrail re-centres its band.
func (p *Plan) incomeStep(k int) bool {
	for _, c := range p.Cashflows {
		if c.FromYear == k || (c.ToYear > 0 && c.ToYear == k) {
			return true
		}
	}
	return false
}

// netAfter reduces a gross annual spend by the income of the year (the
// cashflows each member still receives, plus any annuity), floored at 0. It
// lets every spending rule feed a dynamic level through the same netting as
// the fixed NeedAnnual.
func netAfter(spend, income float64) float64 {
	if spend -= income; spend < 0 {
		return 0
	}
	return spend
}

// income is the year's income from outside the portfolio: the cashflows each
// member still receives, after any reversion, plus the annuity.
func (p *Plan) income(year int, l life) float64 {
	if t := p.tables; t != nil && year < len(t.income) {
		return t.income[year]
	}
	sum := l.annuityAt(year)
	for _, c := range p.Cashflows {
		sum += c.paidAt(year, l)
	}
	return sum
}

// hasDatedExpense reports whether any cashflow carries a negative annual amount
// (a fixed dated expense rather than an income).
func (p *Plan) hasDatedExpense() bool {
	for _, c := range p.Cashflows {
		if c.Annual < 0 {
			return true
		}
	}
	return false
}

// datedExpense returns the positive magnitude of fixed dated expenses active in
// year (the negated sum of negative Cashflow.paidAt values).
func (p *Plan) datedExpense(year int, l life) float64 {
	sum := 0.0
	for _, c := range p.Cashflows {
		if c.Annual < 0 {
			if v := c.paidAt(year, l); v < 0 {
				sum -= v
			}
		}
	}
	return sum
}

// flexCutNeed applies Flex.Cut to the portfolio-funded lifestyle share of need
// while leaving any fixed dated expense (negative cashflow) uncut.
func flexCutNeed(base, inc, fixedExp, need, cut float64) float64 {
	if fixedExp <= 0 {
		return need * (1 - cut)
	}
	lifestyle := netAfter(base, inc+fixedExp)
	return need - lifestyle*cut
}
