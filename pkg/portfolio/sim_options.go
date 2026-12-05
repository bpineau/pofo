package portfolio

import (
	"fmt"
	"math"
	"time"
)

// RebalanceState supplies the information available at a rebalance trigger
// without exposing any future observation. Every history slice ends at Date
// (inclusive) and is detached from the simulator's internal buffers.
// Callbacks MUST NOT consult external data dated after Date, as doing so
// introduces look-ahead bias.
type RebalanceState struct {
	// Date is the rebalance session date (00:00 UTC).
	Date time.Time
	// CurrentWeights holds each asset's pre-trade weight (position value
	// divided by portfolio net value) in Portfolio.Assets order.
	CurrentWeights []float64
	// Dates holds the aligned simulation dates from the start of the common
	// window through Date (inclusive).
	Dates []time.Time
	// Prices holds each asset's aligned, forward-filled prices through Date
	// (inclusive), indexed [asset][date] parallel to Portfolio.Assets and Dates.
	Prices [][]float64
	// Index holds the portfolio's time-weighted index (base 100) through Date
	// (inclusive, before today's external flows and trades), parallel to Dates.
	Index []float64
}

// SimOptions configures execution of a portfolio simulation. The zero value
// disables rebalancing and execution costs, matching Simulate(p,0).
type SimOptions struct {
	// RebalanceDays is a nonnegative calendar-day interval; zero means never.
	// It cannot be combined with a nonempty RebalancePeriod.
	RebalanceDays int
	// RebalancePeriod is Monthly, Quarterly or Yearly, triggering on the first
	// observed trading date of each new calendar period. Empty disables it.
	RebalancePeriod Period
	// DriftBand triggers a rebalance whenever any asset's actual portfolio
	// weight deviates from its active target weight by strictly more than
	// DriftBand (an absolute fraction in (0,1), e.g. 0.05 for +-5 percentage
	// points). Zero disables drift-band rebalancing. May be combined with a
	// calendar schedule or used alone.
	DriftBand float64
	// CashflowRebalance directs external contributions toward the most
	// underweight assets (and withdrawals from the most overweight assets) on
	// non-rebalance flow dates so cashflows pull the portfolio back toward
	// target weights without unnecessary selling. Requires a non-leveraged
	// portfolio.
	CashflowRebalance bool
	// TargetWeights optionally supplies time-varying target weights (fractions
	// in Portfolio.Assets order) on each rebalance trigger, enabling dynamic
	// schedules such as glidepaths or walk-forward allocations on the same
	// fee, leverage, cost and attribution engine. It receives a [RebalanceState]
	// truncated to the rebalance date so strategies never need to close over
	// full-history slices; callbacks must not use external data dated after
	// state.Date (look-ahead bias). Requires a trigger (RebalanceDays,
	// RebalancePeriod or DriftBand). Returned weights must be finite,
	// nonnegative, sum to 1 (tolerance 1e-6) without Leverage, or have a
	// positive sum <= 5 with Leverage.
	TargetWeights func(state RebalanceState) ([]float64, error)
	// TransactionCost is a finite fraction in [0,1) per side of traded asset
	// notional. Flows and a coincident rebalance execute as one net trade.
	// Initial allocation and final exit are excluded: the sampled run begins
	// already invested and does not assume a liquidation at its last quote.
	// Positive-cost trades require cost times target gross exposure below 1
	// and sufficient post-flow capital to cover liquidation costs; otherwise
	// the self-financing target is rejected with an execution error.
	TransactionCost float64
}

func validateSimulation(p *Portfolio, opt SimOptions) error {
	if p == nil || len(p.Assets) == 0 {
		return fmt.Errorf("empty portfolio")
	}
	if opt.RebalanceDays < 0 {
		return fmt.Errorf("rebalance days must be nonnegative")
	}
	switch opt.RebalancePeriod {
	case "", Monthly, Quarterly, Yearly:
	default:
		return fmt.Errorf("rebalance period must be month, quarter or year")
	}
	if opt.RebalanceDays > 0 && opt.RebalancePeriod != "" {
		return fmt.Errorf("rebalance days and calendar period are mutually exclusive")
	}
	if math.IsNaN(opt.DriftBand) || math.IsInf(opt.DriftBand, 0) || opt.DriftBand < 0 || opt.DriftBand >= 1 {
		return fmt.Errorf("drift band must be a finite fraction in [0,1)")
	}
	if opt.CashflowRebalance && p.Leverage {
		return fmt.Errorf("cashflow rebalancing requires a non-leveraged portfolio")
	}
	if opt.TargetWeights != nil && opt.RebalanceDays == 0 && opt.RebalancePeriod == "" && opt.DriftBand == 0 {
		return fmt.Errorf("target weights callback requires RebalanceDays, RebalancePeriod or DriftBand")
	}
	if math.IsNaN(opt.TransactionCost) || math.IsInf(opt.TransactionCost, 0) || opt.TransactionCost < 0 || opt.TransactionCost >= 1 {
		return fmt.Errorf("transaction cost must be a finite fraction in [0,1)")
	}
	for _, v := range []float64{p.Capital, p.EnvelopeFees, p.BorrowSpread} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return fmt.Errorf("capital, envelope fees and borrow spread must be finite")
		}
	}
	if p.EnvelopeFees > 1 {
		return fmt.Errorf("envelope fees cannot exceed 1 (100 percent per year)")
	}
	for _, f := range []Flow{p.Contribute, p.Withdraw} {
		if math.IsNaN(f.Amount) || math.IsInf(f.Amount, 0) || f.Amount < 0 {
			return fmt.Errorf("flow amount must be finite and nonnegative")
		}
		if f.Active() {
			switch f.Period {
			case Weekly, Monthly, Quarterly, Yearly:
			default:
				return fmt.Errorf("active flow must name week, month, quarter or year")
			}
			if f.Percent && f.Amount >= 100 {
				return fmt.Errorf("percentage flow must be less than 100 percent")
			}
		}
	}
	if p.Contribute.Percent {
		return fmt.Errorf("percentage contributions are unsupported")
	}
	sum := 0.0
	for i, a := range p.Assets {
		if math.IsNaN(a.Weight) || math.IsInf(a.Weight, 0) || a.Weight < 0 {
			return fmt.Errorf("asset %d weight must be finite and nonnegative", i)
		}
		if a.Series == nil {
			return &NoQuotesError{Symbol: a.Symbol}
		}
		if math.IsNaN(a.Fees) || math.IsInf(a.Fees, 0) {
			return fmt.Errorf("asset %d fees must be finite", i)
		}
		for j, point := range a.Series.Points {
			if !(point.Close > 0) || math.IsInf(point.Close, 0) {
				return fmt.Errorf("asset %d quote %d price must be finite and positive", i, j)
			}
			if j > 0 && !point.Date.After(a.Series.Points[j-1].Date) {
				return fmt.Errorf("asset %d quote dates must be strictly increasing", i)
			}
		}
		sum += a.Weight
	}
	if !(sum > 0) || math.IsInf(sum, 0) {
		return fmt.Errorf("weights must have a finite positive sum")
	}
	if p.Cash != nil {
		if len(p.Cash.Points) == 0 {
			return fmt.Errorf("financing rate series has no quotes")
		}
		for i, point := range p.Cash.Points {
			if math.IsNaN(point.Close) || math.IsInf(point.Close, 0) {
				return fmt.Errorf("financing rate must be finite")
			}
			if i > 0 && !point.Date.After(p.Cash.Points[i-1].Date) {
				return fmt.Errorf("financing dates must be strictly increasing")
			}
		}
	}
	return nil
}

// tradeWithCost solves the self-financing equation
// net = before + flow - rate*sum(abs(target_i*net-current_i)).
// Cost is paid from capital, so targets never spend the pre-cost value.
// At rate*gross(target)<1 the equation is strictly increasing, hence has
// one root. A withdrawal that liquidates the book is capped at net proceeds.
func tradeWithCost(current, target []float64, before, flow, rate float64) (net, actualFlow, cost, notional float64, ruined bool, err error) {
	grossCurrent, grossTarget := 0.0, 0.0
	for i, v := range current {
		grossCurrent += math.Abs(v)
		grossTarget += math.Abs(target[i])
	}
	if rate*grossTarget >= 1 {
		return 0, 0, 0, 0, false, fmt.Errorf("transaction cost times gross exposure must be below 1 to fund the trade")
	}
	liquidationCost := rate * grossCurrent
	if liquidationCost >= before+math.Max(flow, 0) {
		return 0, 0, 0, 0, false, fmt.Errorf("liquidation costs exhaust available net capital")
	}
	available := before - liquidationCost
	if flow <= -available {
		return 0, -available, liquidationCost, grossCurrent, true, nil
	}
	actualFlow = flow
	base := before + flow
	traded := func(total float64) float64 {
		v := 0.0
		for i, a := range current {
			v += math.Abs(target[i]*total - a)
		}
		return v
	}
	lo, hi := 0.0, base
	for i := 0; i < 100; i++ {
		mid := lo + (hi-lo)/2
		if mid+rate*traded(mid) > base {
			hi = mid
		} else {
			lo = mid
		}
	}
	net = lo + (hi-lo)/2
	notional = traded(net)
	cost = rate * notional
	if math.IsNaN(net) || math.IsInf(net, 0) || math.IsNaN(cost) || math.IsInf(cost, 0) {
		return 0, 0, 0, 0, false, fmt.Errorf("execution value overflows")
	}
	return net, actualFlow, cost, notional, false, nil
}

// validateDynamicWeights checks the target allocation returned by
// SimOptions.TargetWeights.
func validateDynamicWeights(w []float64, n int, leverage bool) error {
	if len(w) != n {
		return fmt.Errorf("target weights returned %d entries for %d assets", len(w), n)
	}
	sum := 0.0
	for i, x := range w {
		if math.IsNaN(x) || math.IsInf(x, 0) || x < 0 {
			return fmt.Errorf("target weight %d must be finite and nonnegative", i)
		}
		sum += x
	}
	if !leverage {
		if math.Abs(sum-1) > 1e-6 {
			return fmt.Errorf("target weights sum to %g, want 1", sum)
		}
		return nil
	}
	if !(sum > 0) || sum > maxWeightPct/100.0 {
		return fmt.Errorf("leveraged target weights sum to %g, want (0,%g]", sum, maxWeightPct/100.0)
	}
	return nil
}

// cashflowTargetPositions distributes an external flow (contribution > 0 or
// withdrawal < 0, with v+flow > 0) across assets to move positions toward
// target weights without trading against the flow's direction (no sales on
// contributions, no purchases on withdrawals).
func cashflowTargetPositions(current, target []float64, v, flow float64) []float64 {
	postTotal := v + flow
	after := make([]float64, len(current))
	copy(after, current)
	if flow > 0 {
		deficits := make([]float64, len(current))
		sumDef := 0.0
		for i, cur := range current {
			if d := target[i]*postTotal - cur; d > 0 {
				deficits[i] = d
				sumDef += d
			}
		}
		if sumDef > 0 {
			for i, d := range deficits {
				after[i] += flow * d / sumDef
			}
		} else {
			for i, w := range target {
				after[i] += flow * w
			}
		}
		return after
	}

	// Withdrawal (flow < 0): draw from overweight assets first, never taking
	// any position below zero.
	rem := -flow
	excess := make([]float64, len(current))
	sumExc := 0.0
	for i, cur := range current {
		if e := cur - target[i]*postTotal; e > 0 {
			excess[i] = e
			sumExc += e
		}
	}
	if sumExc > 0 {
		take := math.Min(rem, sumExc)
		for i, e := range excess {
			if e == 0 {
				continue
			}
			d := take * e / sumExc
			if d > after[i] {
				d = after[i]
			}
			after[i] -= d
			rem -= d
		}
	}
	// If any withdrawal remains (e.g. rounding or sumExc < -flow), draw pro
	// rata from the remaining positive positions.
	if rem > 1e-12 {
		avail := 0.0
		for _, a := range after {
			avail += a
		}
		if avail > 0 {
			for i := range after {
				after[i] -= rem * after[i] / avail
				if after[i] < 0 {
					after[i] = 0
				}
			}
		}
	}
	return after
}
