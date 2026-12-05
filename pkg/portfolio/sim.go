package portfolio

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/bpineau/pofo/pkg/marketdata"
)

// NoQuotesError is the error Simulate returns when one asset's series holds
// no point at all. Symbol is the series' symbol (Asset.Symbol). A caller that
// fetched the assets with a window (marketdata.FetchOptions.From/To) reads it
// as "the window excludes this asset entirely", which is the request's fault
// rather than the data's; without a window it is a data problem.
type NoQuotesError struct {
	// Symbol is the series' symbol (Asset.Symbol), what the identifier
	// resolved to.
	Symbol string
}

// Error implements error.
func (e *NoQuotesError) Error() string { return "no quotes for " + e.Symbol }

// ErrNoCommonPeriod is the error Simulate returns when the assets share no
// window: the last one to start quoting does so after the first one stops.
// Narrowing the fetch window (marketdata.FetchOptions.From/To) is the usual
// way to produce it.
var ErrNoCommonPeriod = errors.New("no common period between the portfolio's assets")

// daysPerYear is the year length the per-annum quantities Simulate accrues
// (envelope fees, the financing rate and its spread) are spread over, the
// same 365.25-day year pkg/metrics annualizes with.
const daysPerYear = 365.25

// Asset is a resolved portfolio constituent, ready for simulation.
type Asset struct {
	ID     string             // identifier as written in the portfolio file
	Symbol string             // the series' Symbol, what the identifier resolved to
	Name   string             // display name; may be empty
	Weight float64            // fraction of the portfolio; weights sum to 1
	Fees   float64            // TER as a fraction per year (0.002 = 0.20 %/yr); negative when unknown
	Series *marketdata.Series // the fetched history, in the portfolio's currency
}

// Portfolio is a fully resolved portfolio.
type Portfolio struct {
	Name     string   // the spec's name
	Assets   []Asset  // the holdings, in file order
	Warnings []string // what Build noticed (currencies, short histories...), for display

	// EnvelopeFees is the yearly fee of the hosting envelope as a fraction
	// per year (0.005 = 0.5 %/yr; 0 or negative: none). Asset TERs are already
	// net in prices; envelope fees are not, so Simulate deducts them daily.
	EnvelopeFees float64

	// Leverage keeps the weights as written: the residual (1 − Σ weights)
	// is a cash position, negative when the portfolio is levered.
	Leverage bool

	// BorrowSpread is the yearly spread as a fraction (0.01 = 1 %/yr) added
	// to the cash rate on borrowed money (negative cash). Ignored without Leverage.
	BorrowSpread float64

	// Cash is the financing/deposit rate series, in annualized percent
	// levels (e.g. ^IRX). Nil means a flat 0 % rate.
	Cash *marketdata.Series

	// Capital is the starting amount (0 or negative: the simulation runs
	// on a relative base of 100). Required for external flows in currency
	// units: Simulate refuses a contribution or an absolute withdrawal
	// without it, as Parse refuses the file (a percentage withdrawal is
	// scale-free and runs either way).
	Capital float64

	// Contribute and Withdraw are periodic external flows, applied on the
	// first trading day of each new calendar period at that day's prices.
	// A percentage withdrawal takes that share of the current value.
	Contribute, Withdraw Flow
}

// SimResult is the simulated value of a portfolio over time.
//
// Values is the portfolio's worth (starting at Capital, or at 100 when no
// capital is set) and moves with external flows. Index is the
// time-weighted return rebased to 100: it strips contributions and
// withdrawals out, so it is the series to use for metrics and for
// comparing portfolios. Without flows the two only differ by scale.
type SimResult struct {
	Dates  []time.Time // the simulation's calendar, 00:00 UTC
	Values []float64   // worth on each date, flows included (money outcomes, IRR)
	Index  []float64   // time-weighted index from 100, flows stripped (statistics)

	// Costs is execution cost paid on each date, in the same money units as
	// Values. Entry and terminal exit are excluded; Costs[0] is zero.
	Costs []float64
	// Turnover is gross absolute asset purchases plus sales divided by net
	// value immediately before trading, after market moves and annual fees,
	// before external flows and execution cost. Cash/debt transfers are not
	// separate traded assets. Turnover[0] is zero; this is not one-way turnover.
	Turnover []float64

	// FlowDates and FlowAmounts record the external flows (positive:
	// contribution, negative: withdrawal), e.g. for metrics.IRR.
	FlowDates   []time.Time
	FlowAmounts []float64 // parallel to FlowDates, in currency units

	// Contributions[i][k] is asset i's contribution to day k's
	// time-weighted (Index) return, as a fraction of the previous day's
	// portfolio value (held shares × price move / value). Summed over
	// assets it reproduces each day's Index return, up to envelope fees
	// and the leverage cash leg, which are deliberately not attributed to
	// any asset. Contributions[i][0] is always 0. Asset order follows
	// Portfolio.Assets.
	Contributions [][]float64

	// Contributed and Withdrawn are the totals of external flows that
	// actually moved. A withdrawal the portfolio could not fund is recorded,
	// here and in FlowAmounts, for what was left to pay it and no more: the
	// household cannot spend money that is not there, and the money-weighted
	// return is computed from these very flows.
	Contributed, Withdrawn float64

	// Ruined is true when the value hit zero (levered losses, or
	// withdrawals from a depleted portfolio): the series stops on the
	// observation where it did, so its last date is the wipeout's. Values
	// ends at 0 in both cases; Index ends at 0 on a levered wipeout (the
	// market took the capital) and stays positive on a withdrawal ruin (the
	// market return of that day was not a loss, the household spent it).
	Ruined bool

	// Warnings records what the simulation had to assume, e.g. a financing
	// rate held flat before its history starts. Callers surface them next to
	// Portfolio.Warnings; they are per-run, so they belong here rather than
	// on the portfolio, which a sweep re-simulates hundreds of times.
	Warnings []string
}

// MonthlyContributions folds Contributions into calendar months: it returns
// the simulation's months (normalized to the first of the month, UTC,
// ascending) and, per asset then per month, the summed contribution (same
// asset-first orientation as Contributions). It is the input for
// contribution timelines and per-regime aggregations; a trailing window is
// then one more rolling sum away.
func (r *SimResult) MonthlyContributions() (months []time.Time, contribs [][]float64) {
	contribs = make([][]float64, len(r.Contributions))
	for k := 1; k < len(r.Dates); k++ {
		first := time.Date(r.Dates[k].Year(), r.Dates[k].Month(), 1, 0, 0, 0, 0, time.UTC)
		if len(months) == 0 || !months[len(months)-1].Equal(first) {
			months = append(months, first)
			for i := range contribs {
				contribs[i] = append(contribs[i], 0)
			}
		}
		for i := range contribs {
			contribs[i][len(months)-1] += r.Contributions[i][k]
		}
	}
	return months, contribs
}

// periodKey maps a date to its calendar period, so a flow fires on the
// first trading day of each new period.
func periodKey(t time.Time, p Period) int {
	switch p {
	case Weekly:
		y, w := t.ISOWeek()
		return y*100 + w
	case Monthly:
		return t.Year()*12 + int(t.Month())
	case Quarterly:
		return t.Year()*4 + (int(t.Month())-1)/3
	default: // Yearly
		return t.Year()
	}
}

// Simulate replays the portfolio from the first date where every asset has a
// quote until the last date where every asset still has one. The portfolio
// starts at an index value of 100 and is rebalanced back to its target
// weights every rebalanceDays calendar days (0 disables rebalancing).
// Prices are forward-filled across each asset's non-trading days.
func Simulate(p *Portfolio, rebalanceDays int) (*SimResult, error) {
	return SimulateWith(p, SimOptions{RebalanceDays: max(rebalanceDays, 0)})
}

// SimulateWith replays p with explicit rebalancing and execution conventions.
// Calendar rebalancing trades on the first observation in a new month,
// quarter or year, never its previous close. Costs are per-side fractions of
// actual asset notional; cash/debt transfers are not charged separately.
// The sampled run starts already invested, so initial entry and a final exit
// are excluded. Zero cost preserves Simulate's value/index calculation.
//
// Flows and a coincident rebalance are netted into one trade at that date's
// prices. Post-cost holdings fund the fee, including the additional trades
// needed to pay it. Costs reduce the time-weighted Index after the market
// move: contributions join the capital bearing that cost, and withdrawals
// leave afterward. Costs remain unattributed to individual assets.
func SimulateWith(p *Portfolio, opt SimOptions) (*SimResult, error) {
	if err := validateSimulation(p, opt); err != nil {
		return nil, err
	}
	rebalanceDays := opt.RebalanceDays
	// An amount is money, and money needs a capital to be measured against:
	// without one the simulation runs on a relative base of 100, where a
	// 500-a-month contribution would quintuple the "portfolio" every month.
	// Parse refuses such a file; a Portfolio built by hand is held to the
	// same rule. A percentage withdrawal is scale-free and needs none.
	if p.Capital <= 0 && (p.Contribute.Active() || (p.Withdraw.Active() && !p.Withdraw.Percent)) {
		return nil, fmt.Errorf("portfolio %s: an external flow in currency units needs a starting Capital", p.Name)
	}
	for _, a := range p.Assets {
		if len(a.Series.Points) == 0 {
			return nil, &NoQuotesError{Symbol: a.Symbol}
		}
	}

	// Common window: every asset must already trade, and still trade.
	start := p.Assets[0].Series.First().Date
	end := p.Assets[0].Series.Last().Date
	for _, a := range p.Assets[1:] {
		if f := a.Series.First().Date; f.After(start) {
			start = f
		}
		if l := a.Series.Last().Date; l.Before(end) {
			end = l
		}
	}
	if !start.Before(end) {
		return nil, ErrNoCommonPeriod
	}

	// Union of trading dates inside the window, prices forward-filled. The
	// ASSETS alone decide that calendar: the cash-rate series is read onto it
	// afterwards (marketdata.SampleAt), never aligned with it. A rate is not a
	// holding, and letting it into the union would both add sessions the
	// portfolio does not trade (a policy rate published every calendar day
	// would hand a per-session accrual 365 steps a year) and, for a window
	// opening before the rate feed, forward-fill zeros, i.e. finance the
	// leverage for free. SampleAt holds the oldest rate on record flat
	// instead, and says how far back it had to.
	seriesList := make([]*marketdata.Series, len(p.Assets))
	for i, a := range p.Assets {
		seriesList[i] = a.Series
	}
	aligned, err := marketdata.AlignSeries(seriesList, start, end)
	if err != nil {
		return nil, err
	}
	dates, prices := aligned.Dates, aligned.Levels
	res := &SimResult{}
	var rates []float64
	if p.Leverage && p.Cash != nil {
		var before time.Time
		rates, before = marketdata.SampleAt(p.Cash, dates)
		if !before.IsZero() {
			res.Warnings = append(res.Warnings, fmt.Sprintf(
				"financing rate %s starts on %s; the leverage before that is financed at its oldest known level",
				p.Cash.Symbol, before.Format("2006-01-02")))
		}
	}

	// Without explicit leverage, weights are normalized defensively (the
	// parser already does); with it, they are exposures of the capital
	// and the residual lives in a cash position.
	sumW := 0.0
	for _, a := range p.Assets {
		sumW += a.Weight
	}
	if sumW <= 0 {
		return nil, fmt.Errorf("weights sum to zero")
	}
	norm := sumW
	if p.Leverage {
		norm = 1
	}

	activeWeights := make([]float64, len(p.Assets))
	for i, a := range p.Assets {
		activeWeights[i] = a.Weight / norm
	}

	shares := make([]float64, len(p.Assets))
	cash := 0.0
	setShares := func(k int, total float64) {
		invested := 0.0
		for i := range p.Assets {
			shares[i] = total * activeWeights[i] / prices[i][k]
			invested += shares[i] * prices[i][k]
		}
		if p.Leverage {
			cash = total - invested
		}
	}
	// Fees and financing are quoted PER YEAR, so they accrue over the
	// calendar time each step covers, not once per quote. Counting steps
	// instead only agrees with the quote when the calendar happens to hold
	// 252 of them a year: a weekly-quoting book (an insurance-linked or
	// employee-savings line) would pay a fifth of its envelope fee, a monthly
	// one a twentieth, and a donor chain's gap would skip its years entirely.
	// The span is capped at a year so a decade-long hole in a series cannot
	// compound a decade of fees into one step.
	yearFrac := func(k int) float64 {
		y := dates[k].Sub(dates[k-1]).Hours() / 24 / daysPerYear
		return min(max(y, 0), 1)
	}
	// stepCashRate accrues the cash position over that same span: deposits
	// earn the cash rate, borrowed money pays it plus the spread.
	stepCashRate := func(k int) float64 {
		if !p.Leverage || cash == 0 {
			return 0
		}
		r := 0.0
		if rates != nil {
			r = rates[k-1] / 100
		}
		if cash < 0 && p.BorrowSpread > 0 {
			r += p.BorrowSpread
		}
		return r * yearFrac(k)
	}

	startValue := 100.0
	if p.Capital > 0 {
		startValue = p.Capital
	}
	values := make([]float64, len(dates))
	index := make([]float64, len(dates))
	costs, turnover := make([]float64, len(dates)), make([]float64, len(dates))
	values[0], index[0] = startValue, 100
	setShares(0, startValue)
	for _, s := range shares {
		if math.IsNaN(s) || math.IsInf(s, 0) {
			return nil, fmt.Errorf("initial holding quantity overflows")
		}
	}
	yearlyFee := 0.0
	if p.EnvelopeFees > 0 {
		yearlyFee = p.EnvelopeFees
	}
	contrib := make([][]float64, len(p.Assets))
	for i := range contrib {
		contrib[i] = make([]float64, len(dates))
	}
	contribKey := periodKey(dates[0], p.Contribute.Period)
	withdrawKey := periodKey(dates[0], p.Withdraw.Period)
	nextRebalance := dates[0].AddDate(0, 0, rebalanceDays)
	beforePositions := make([]float64, len(shares))
	for k := 1; k < len(dates); k++ {
		for i := range shares {
			contrib[i][k] = shares[i] * (prices[i][k] - prices[i][k-1]) / values[k-1]
		}
		stepFee := yearlyFee * yearFrac(k)
		cash *= (1 - stepFee) * (1 + stepCashRate(k))
		v := cash
		for i := range shares {
			shares[i] *= 1 - stepFee
			beforePositions[i] = shares[i] * prices[i][k]
			v += beforePositions[i]
		}
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, fmt.Errorf("portfolio value overflows on %s", dates[k].Format(time.DateOnly))
		}
		if v <= 0 {
			// Capital wiped out (levered losses): the series stops HERE, on
			// the observation that took it to zero, never on the one before,
			// which would report the surviving stretch's positive return as
			// the investment's. Limited liability: the holder loses the
			// capital (a -100 % step) and no more, so the step's
			// contributions are scaled to sum to that loss.
			total := 0.0
			for i := range contrib {
				total += contrib[i][k]
			}
			if total < -1 {
				for i := range contrib {
					contrib[i][k] /= -total
				}
			}
			dates, values, index, res.Ruined = dates[:k+1], values[:k+1], index[:k+1], true
			values[k], index[k] = 0, 0
			break
		}
		// Index accrues the market return only, before today's flows.
		index[k] = index[k-1] * v / values[k-1]
		rebalance := rebalanceDays > 0 && !dates[k].Before(nextRebalance)
		if opt.RebalancePeriod != "" {
			rebalance = periodKey(dates[k], opt.RebalancePeriod) != periodKey(dates[k-1], opt.RebalancePeriod)
		}
		if opt.DriftBand > 0 && !rebalance {
			for i, pos := range beforePositions {
				if math.Abs(pos/v-activeWeights[i]) > opt.DriftBand {
					rebalance = true
					break
				}
			}
		}
		if rebalance && opt.TargetWeights != nil {
			curWeights := make([]float64, len(shares))
			for i, pos := range beforePositions {
				curWeights[i] = pos / v
			}
			histPrices := make([][]float64, len(prices))
			for i, ps := range prices {
				histPrices[i] = slices.Clone(ps[:k+1])
			}
			state := RebalanceState{
				Date:           dates[k],
				CurrentWeights: curWeights,
				Dates:          slices.Clone(dates[:k+1]),
				Prices:         histPrices,
				Index:          slices.Clone(index[:k+1]),
			}
			nw, err := opt.TargetWeights(state)
			if err != nil {
				return nil, fmt.Errorf("target weights on %s: %w", dates[k].Format(time.DateOnly), err)
			}
			if err := validateDynamicWeights(nw, len(shares), p.Leverage); err != nil {
				return nil, fmt.Errorf("target weights on %s: %w", dates[k].Format(time.DateOnly), err)
			}
			copy(activeWeights, nw)
		}

		// External flows fire on the first trading day of a new period,
		// at today's prices, and buy or sell every position pro rata.
		flow := 0.0
		if p.Contribute.Active() {
			if nk := periodKey(dates[k], p.Contribute.Period); nk != contribKey {
				contribKey = nk
				flow += p.Contribute.Amount
				res.Contributed += p.Contribute.Amount
			}
		}
		if p.Withdraw.Active() {
			if nk := periodKey(dates[k], p.Withdraw.Period); nk != withdrawKey {
				withdrawKey = nk
				w := p.Withdraw.Amount
				if p.Withdraw.Percent {
					w = p.Withdraw.Amount / 100 * v
				}
				flow -= w
				res.Withdrawn += w
			}
		}
		if opt.TransactionCost > 0 && (flow != 0 || rebalance) {
			target := make([]float64, len(shares))
			switch {
			case rebalance:
				copy(target, activeWeights)
			case opt.CashflowRebalance && v+flow > 0:
				after := cashflowTargetPositions(beforePositions, activeWeights, v, flow)
				for i, a := range after {
					target[i] = a / (v + flow)
				}
			default:
				for i := range shares {
					target[i] = beforePositions[i] / v
				}
			}
			net, actualFlow, cost, traded, ruined, err := tradeWithCost(beforePositions, target, v, flow, opt.TransactionCost)
			if err != nil {
				return nil, fmt.Errorf("execution on %s: %w", dates[k].Format(time.DateOnly), err)
			}
			if actualFlow != flow {
				res.Withdrawn -= actualFlow - flow
			}
			if actualFlow != 0 {
				res.FlowDates = append(res.FlowDates, dates[k])
				res.FlowAmounts = append(res.FlowAmounts, actualFlow)
			}
			costs[k], turnover[k] = cost, traded/v
			index[k] *= 1 - cost/(v+math.Max(actualFlow, 0))
			if ruined {
				dates, values, index, res.Ruined = dates[:k+1], values[:k+1], index[:k+1], true
				values[k] = 0
				break
			}
			invested := 0.0
			for i := range shares {
				shares[i] = target[i] * net / prices[i][k]
				invested += shares[i] * prices[i][k]
			}
			cash = net - invested
			values[k] = net
			if rebalance {
				nextRebalance = dates[k].AddDate(0, 0, rebalanceDays)
			}
			continue
		}
		beforeValue := v
		if flow != 0 {
			ruin := v+flow <= 0
			if ruin {
				for _, a := range beforePositions {
					turnover[k] += math.Abs(a) / beforeValue
				}
				// The withdrawal asks for more than is left. Only what was
				// there can leave: the unfunded remainder is money nobody
				// received, and recording it would overstate the reported
				// total AND the money-weighted return, whose flows these are.
				res.Withdrawn += v + flow // negative here: drops the shortfall
				flow = -v
			}
			res.FlowDates = append(res.FlowDates, dates[k])
			res.FlowAmounts = append(res.FlowAmounts, flow)
			if ruin {
				dates, values, index, res.Ruined = dates[:k+1], values[:k+1], index[:k+1], true
				values[k] = 0
				break
			}
			if opt.CashflowRebalance && !rebalance {
				after := cashflowTargetPositions(beforePositions, activeWeights, v, flow)
				for i := range shares {
					shares[i] = after[i] / prices[i][k]
				}
			} else {
				scale := (v + flow) / v
				for i := range shares {
					shares[i] *= scale
				}
				cash *= scale
			}
			v += flow
		}
		values[k] = v
		if rebalance {
			setShares(k, v)
			nextRebalance = dates[k].AddDate(0, 0, rebalanceDays)
		}
		for i := range shares {
			turnover[k] += math.Abs(shares[i]*prices[i][k]-beforePositions[i]) / beforeValue
		}
	}
	for i := range contrib {
		contrib[i] = contrib[i][:len(dates)]
	}
	res.Dates, res.Values, res.Index, res.Contributions = dates, values, index, contrib
	res.Costs, res.Turnover = costs[:len(dates)], turnover[:len(dates)]
	return res, nil
}
