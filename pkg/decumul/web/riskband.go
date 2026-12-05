package web

import (
	"context"
	"fmt"
	"math"
	"sync"

	"github.com/bpineau/pofo/pkg/decumul"
	"github.com/bpineau/pofo/pkg/scenario"
)

// The risk-based guardrail (Kitces & Tharp, industrialised by Morningstar)
// needs one thing the 2006 rule does not: a table of what is still safe as the
// horizon shortens. This file builds that table.
//
// Two decisions make it cheap and honest.
//
// It is SCALE-INVARIANT. The table is solved on a pension-free plan of unit
// capital, so one rate per remaining horizon applies at any wealth level; the
// pensions the household is owed enter on the other side of the comparison, as
// discounted wealth (decumul.RiskGuardrails reads the rate on portfolio + PV of
// the cashflows still to come, the same total-wealth view ABW takes). Without
// that split the safe rate would depend on the pension-to-capital ratio, which
// moves along every path, and no table could exist.
//
// It is solved under the model the reader SELECTED in the strip, the same lens
// every detail section runs on, and not per column of that strip: a guardrail
// table is written down once and lived with, so what a table costs when the
// world turns out harsher than the model it was written on is exactly the
// reading the strip then offers. Planning on the broad-sample century
// therefore buys a conservative table; planning on a rosy fitted history buys
// a table that will let spending ratchet up and then be caught out, which is
// the honest depiction of that choice rather than a flaw of the rule. That is deliberate: a guardrail table is
// written down once and lived with, so seeing how a table written under your
// central case behaves inside the broad-sample century or a lost decade is the
// useful reading, not a table that quietly rewrites itself per world.

// riskAnchors is how many horizons are actually solved; the table interpolates
// between them. The safe rate is a smooth, monotone function of the horizon
// left, so five anchors reproduce it to a few basis points at a twentieth of
// the cost of solving all forty.
const riskAnchors = 5

// riskSolvePaths is the path count of the table's solves. The table is a
// planning input, not a headline: a few basis points of Monte-Carlo noise on
// the band's centre is invisible next to the +-20 % band itself.
const riskSolvePaths = 600

// Each mounted panel has its own cache. Keep hot tables across simultaneous
// sections and keep the retained working set small even across many mounts.
const maxRiskTables = 32

type riskTables struct {
	mu        sync.Mutex
	completed map[string][]float64
	building  map[string]chan struct{}
}

// rawRiskTables serves library calls without a mounted panel.
var rawRiskTables riskTables

func (c *riskTables) get(ctx context.Context, key string, build func() []float64) []float64 {
	for ctx.Err() == nil {
		c.mu.Lock()
		if table, ok := c.completed[key]; ok {
			c.mu.Unlock()
			return table
		}
		if done, ok := c.building[key]; ok {
			c.mu.Unlock()
			select {
			case <-ctx.Done():
				return nil
			case <-done:
				continue
			}
		}
		if c.building == nil {
			c.building = make(map[string]chan struct{})
		}
		done := make(chan struct{})
		c.building[key] = done
		c.mu.Unlock()
		// Always wake waiters. A canceled builder leaves the next live caller
		// free to retry using its own deadline.
		defer func() {
			c.mu.Lock()
			delete(c.building, key)
			close(done)
			c.mu.Unlock()
		}()
		table := build()
		if ctx.Err() != nil {
			return nil
		}
		c.mu.Lock()
		if c.completed == nil {
			c.completed = make(map[string][]float64)
		}
		if len(c.completed) >= maxRiskTables {
			for old := range c.completed {
				delete(c.completed, old)
				break
			}
		}
		c.completed[key] = table
		c.mu.Unlock()
		return table
	}
	return nil
}

// safeRateTable returns the risk-based guardrail's band centre for each year of
// the horizon: the withdrawal rate (share of total wealth) that still meets the
// ruin target over the years remaining. Cached per assumption set, since every
// section of the page rebuilds the same plan.
func (pr Params) safeRateTable() []float64 {
	if pr.Years <= 0 {
		return nil
	}
	target := pr.TargetRuin
	if target <= 0 {
		target = 0.05
	}
	// An unknown explicit lens uses detailSource's default. Keep that
	// equivalence local to the table: other UI paths also use the legacy
	// model selector and the monthly-capable flag.
	lens := pr.central()
	switch lens {
	case "stress", "broad", "lost", "hist", "boot":
	default:
		lens = ""
	}
	// Use exact input values. The former rounded key could return another
	// plan's rate, as could omitting the glidepath, tax book or buffer rules
	// from the source identity.
	cache := pr.tables
	if cache == nil {
		cache = &rawRiskTables
	}
	peaW, avW, avAllow := pr.unitEnvelopeKey(1e6)
	key := fmt.Sprintf("%d|%g|%g|%g|%g|%g|%g|%g|%g|%g|%g|%d|%g|%t|%g|%g|%g|%s|%t|%t|%t|%v",
		pr.Years, pr.Mu, pr.Sigma, pr.Df, target, pr.TaxRate, pr.GainFrac, pr.Inflation,
		pr.BufferYears, pr.BufferReturn, pr.BufferRefill, pr.BufferStopYear,
		peaW, pr.MarketDrawdown, avW, avAllow, pr.tableMu,
		lens, pr.Glidepath, pr.CapeAdjust, pr.tableSigma > 0, pr.Weights)
	return cache.get(pr.computationContext(), key, func() []float64 { return pr.buildRateTable(target) })
}

func (pr Params) buildRateTable(target float64) []float64 {
	// Solve the anchors, longest horizon first.
	horizons := make([]int, 0, riskAnchors)
	rates := make([]float64, 0, riskAnchors)
	for i := range riskAnchors {
		if pr.computationContext().Err() != nil {
			return nil
		}
		n := pr.Years - pr.Years*i/riskAnchors
		if i == riskAnchors-1 {
			n = max(1, pr.Years/(2*riskAnchors)) // the short end, where the rate runs away
		}
		if n < 1 {
			n = 1
		}
		if len(horizons) > 0 && n == horizons[len(horizons)-1] {
			continue
		}
		horizons = append(horizons, n)
		rates = append(rates, pr.safeRateAt(n, target))
	}

	out := make([]float64, pr.Years)
	for k := range out {
		out[k] = interpRate(horizons, rates, pr.Years-k)
	}

	return out
}

// tableAssumptions is the return model the table is solved on: the blended,
// CAPE-anchored central case when the handler stamped it (the same one the
// page's central column uses, so the household's table cannot be more
// optimistic than the plan it guards), the raw sliders otherwise.
func (pr Params) tableAssumptions() (mu, sigma, df float64) {
	if pr.tableSigma > 0 {
		return pr.tableMu, pr.tableSigma, pr.tableDf
	}
	return pr.Mu, pr.Sigma, pr.Df
}

// withCentral stamps the blended central assumptions onto the params, so every
// endpoint solves the guardrail table on the same model the page plans with.
// It also rescales the posted allocation to sum to 1: a weight vector is
// defined up to scale, and every reader of it (scenario.Panel.Combine) takes
// the weights literally, so a book sent as percents would otherwise multiply
// every return by a hundred. The length has already been checked against the
// panel (Params.validate).
func (pr Params) withCentral(panel *scenario.Panel) Params {
	pr.Weights = normalize(pr.Weights)
	pr.tableMu, pr.tableSigma, pr.tableDf = centralParams(pr, panel)
	pr.panel = panel
	if panel != nil && pr.tables == nil {
		pr.tables = &riskTables{}
	}
	if pr.ABW || (pr.RiskGuard && (pr.central() != "" || pr.Glidepath)) { // 5 to 10 ms of draws: measured only when needed
		pr.abwRate, pr.abwKnown = pr.abwReturn(), true
	}
	return pr
}

// unitEnvelopeKey summarises the scale-invariant envelope shares and scaled AV
// allowance for unit capital, used both to key the safe-rate cache and to build
// the unit-capital tax book. All three are zero for a single CTO sleeve.
func (pr Params) unitEnvelopeKey(unit float64) (peaShare, avShare, avAllow float64) {
	if pr.PEACapital <= 0 && pr.AVCapital <= 0 {
		return 0, 0, 0
	}
	growth := pr.growthSleeve()
	cto := math.Max(0, growth-pr.PEACapital-pr.AVCapital)
	total := cto + pr.PEACapital + pr.AVCapital
	if total <= 0 {
		return 0, 0, 0
	}
	peaShare = pr.PEACapital / total
	avShare = pr.AVCapital / total
	if pr.AVCapital > 0 {
		avAllow = 9200
		if pr.Capital > 0 {
			avAllow *= unit / pr.Capital
		}
	}
	return peaShare, avShare, avAllow
}

// unitEnvelopes mirrors Params.envelopes on a unit-capital plan, keeping the
// same drain order, GainFrac and envelope shares (and scaling the statutory AV
// allowance to unit capital). Approximation: the table applies the initial
// GainFrac and envelope mix to every remaining horizon rather than evolving
// them per path.
func (pr Params) unitEnvelopes(unit float64) []decumul.Envelope {
	if pr.PEACapital <= 0 && pr.AVCapital <= 0 && pr.GainFrac <= 0 {
		return nil
	}
	peaShare, avShare, avAllow := pr.unitEnvelopeKey(unit)
	if peaShare == 0 && avShare == 0 {
		return []decumul.Envelope{{
			Name:     "CTO",
			Amount:   unit,
			GainFrac: pr.GainFrac,
			Tax:      decumul.CTOFlatTax{Rate: pr.TaxRate},
		}}
	}
	out := []decumul.Envelope{{
		Name:     "CTO",
		Amount:   math.Max(0, 1-peaShare-avShare) * unit,
		GainFrac: pr.GainFrac,
		Tax:      decumul.CTOFlatTax{Rate: pr.TaxRate},
	}}
	if peaShare > 0 {
		out = append(out, decumul.Envelope{
			Name:     "PEA",
			Amount:   peaShare * unit,
			GainFrac: pr.GainFrac,
			Tax:      decumul.CTOFlatTax{Rate: 0.186},
		})
	}
	if avShare > 0 {
		out = append(out, decumul.Envelope{
			Name:     "AV",
			Amount:   avShare * unit,
			GainFrac: pr.GainFrac,
			Tax:      decumul.AVTax{Rate: 0.075, Levies: 0.172, Allowance: avAllow},
		})
	}
	return out
}

// safeRateAt solves the safe withdrawal rate for one remaining horizon, on the
// unit-capital, pension-free, fixed-rule plan the table is defined on, using
// the same tax book (envelopes, initial GainFrac, Inflation) and buffer/drawdown
// settings as the plan itself. Applying the initial GainFrac to every remaining
// horizon is a deliberate planning approximation so the table stays state-free.
func (pr Params) safeRateAt(years int, target float64) float64 {
	const unit = 1e6
	mu, sigma, df := pr.tableAssumptions()
	src := scenario.Source(scenario.ParametricSource{Mu: mu, Sigma: sigma, Df: df, Periods: years})
	if pr.tableSigma > 0 { // server-side context available: use the selected lens
		src = pr.detailSource(pr.panel, years)
	}
	buf := decumul.BufferSleeve{Years: pr.BufferYears, RealReturn: pr.BufferReturn, RefillStopYear: pr.BufferStopYear}
	if pr.BufferRefill > 0 {
		th := pr.BufferRefill
		buf.RefillThreshold = &th
	}
	p := decumul.Plan{
		Capital:        unit,
		NeedAnnual:     unit * 0.04,
		Years:          years,
		Buffer:         buf,
		Tax:            decumul.CTOFlatTax{Rate: pr.TaxRate},
		Envelopes:      pr.unitEnvelopes(unit),
		Inflation:      pr.Inflation,
		MarketDrawdown: pr.MarketDrawdown,
		Source:         src,
	}
	ctx := pr.computationContext()
	draws, err := p.DrawContext(ctx, riskSolvePaths, simWorkers, 11)
	if err != nil {
		return math.NaN()
	}
	solved, _ := solveOn(ctx, p, target, decumul.WithdrawalAxis(0, unit*0.60), draws)
	if solved.Status == decumul.SolveBoundarySatisfies {
		// With no income and begin-of-year withdrawals, spending more than
		// the entire initial pot fails on every path before any return. Thus
		// 101% is a finite failing bracket for every target below 100%.
		solved, _ = solveOn(ctx, p, target, decumul.WithdrawalAxis(0, unit*1.01), draws)
	}
	return solved.Solution / unit
}

// interpRate reads the table's anchors (horizons descending) at one remaining
// horizon, linearly between the two surrounding anchors and flat outside them.
func interpRate(horizons []int, rates []float64, n int) float64 {
	if len(horizons) == 0 {
		return 0
	}
	if n >= horizons[0] {
		return rates[0]
	}
	for i := 1; i < len(horizons); i++ {
		if n >= horizons[i] {
			lo, hi := horizons[i], horizons[i-1]
			t := float64(n-lo) / float64(hi-lo)
			return rates[i] + t*(rates[i-1]-rates[i])
		}
	}
	return rates[len(rates)-1]
}

// raiseCap is the spending level the risk guardrail's raises stop at, as a
// multiple of the planned spend. It defaults to 1, i.e. protective only: the
// rule cuts when the plan drifts into trouble and recovers afterwards, but
// never ratchets the household above the spending it asked for. That default is
// deliberate. A raise side is doctrine (the prosperity rule), but a rule that
// answers "you can afford more" by spending more produces a ruin figure that
// measures a RICHER life, which readers then compare to the fixed rule's as if
// the two delivered the same thing. Above 1 the rule spends the good news too,
// and section 04 is where that trade becomes visible.
func (pr Params) raiseCap() float64 {
	m := pr.GKRaiseCap
	if m <= 0 {
		m = 1
	}
	return m * pr.NeedAnnual
}

// pvRate is the real rate the risk-based sensor discounts future cashflows
// with: the selected lens's geometric return (matching abwReturn when a
// non-parametric lens or glidepath is active, and mu - sigma^2/2 for the plain
// parametric model), kept inside sane bounds so an extreme slider cannot turn
// a pension into a fortune or a rounding error.
func (pr Params) pvRate() float64 {
	var g float64
	if pr.tableSigma > 0 && (pr.central() != "" || pr.Glidepath) {
		g = pr.abwReturn()
	} else {
		mu, sigma, _ := pr.tableAssumptions()
		g = mu - sigma*sigma/2
	}
	return math.Min(0.06, math.Max(0.005, g))
}
