package decumul

import (
	"math"

	"github.com/bpineau/pofo/pkg/scenario"
)

// PathResult is the outcome of one simulated decumulation path. Wealth has
// Years+1 points: Wealth[0] is the starting capital and Wealth[k] is total
// real wealth (growth + buffer) at the end of year k. Ruined latches true
// the first year a withdrawal cannot be funded; RuinYear records that year
// (0-based) and stays -1 on a surviving path. Spend has one point per year:
// the net real spending actually delivered to the household that year, after
// any flex cut, guardrails move or under-delivery, so the series shows the
// lived standard of living (its dips and their duration), not the plan.
// FirstCut and CutYears account the spending cuts: FirstCut is the first year
// the household lived below its uncut standard (flex cut, guardrails cut or
// under-delivery), -1 when it never did, and CutYears counts such years.
// An empty portfolio alone is neither: a year whose budget the pensions and
// the annuity pay in full is funded, and every year they leave short, broke
// years included, counts as a cut and, the first, as the ruin.
//
// The last block is the household's lifetime. Without a Plan.Lifetime it still
// reads correctly: LifeYears is the full horizon, Outlived is true and Estate
// is the terminal wealth, since the fixed horizon is the case where the
// household is certain to reach the end. With one, the series are FROZEN after
// death (Wealth holds the estate, Spend holds 0) rather than zeroed, so an
// ordinary death is never mistaken for a ruin by a drawdown or a terminal
// statistic; the statistics that are genuinely per-lifetime are bounded by
// LifeYears instead.
type PathResult struct {
	Wealth    []float64 // Years+1 year-end real wealth levels, Wealth[0] = Capital
	Spend     []float64 // Years real spending levels actually delivered
	Ruined    bool      // a withdrawal could not be funded
	RuinYear  int       // the first unfunded year, 0-based; -1 when not Ruined
	FirstCut  int       // the first year below the uncut standard; -1 when never
	CutYears  int       // how many years were
	TaxPaid   float64   // cumulative real tax on sales
	Withdrawn float64   // cumulative real net amount delivered (the sum of Spend)
	Ret10     float64   // annualized real market return of the first decade (sequence risk)
	LifeYears int       // whole years the household lived, capped at the horizon
	Outlived  bool      // it was still alive at the horizon (censored, not dead)
	Estate    float64   // total real wealth at the household's end
	Annuity   float64   // cumulative real annuity income received over the path
	Premium   float64   // net premium actually converted into an annuity
	LumpsPaid float64   // cumulative real amount paid out to dated expense lumps (negative Plan.Lumps)
	// Received is the cumulative real income from OUTSIDE the portfolio over
	// the lived years: cashflows after any reversion, plus the annuity (so it
	// includes Annuity). Spend records only what the portfolio delivered, since
	// income is netted off the budget before anything is sold; the household's
	// standard of living is the two together. A year's income above the year's
	// budget is still counted as received, the model having nowhere to reinvest
	// it. Income does NOT stop at ruin: a household whose portfolio has run dry
	// still collects its pensions and its annuity until it dies.
	Received float64
}

// grossOutflow is everything the path took out of its wealth before tax: the
// spending delivered, the annuity premium, the dated expense lumps and the tax
// paid on the sales that funded them. A buffer draw counts at its delivered
// amount (it sells nothing), and a buffer refill is a transfer, not an outflow.
func (r *PathResult) grossOutflow() float64 {
	return r.Withdrawn + r.Premium + r.LumpsPaid + r.TaxPaid
}

// end is the index in Wealth of the household's last point. A PathResult built
// by hand (LifeYears unset) reads as the full series.
func (r PathResult) end() int {
	if r.LifeYears > 0 && r.LifeYears < len(r.Wealth) {
		return r.LifeYears
	}
	return len(r.Wealth) - 1
}

// spendYears is how many Spend entries the household actually lived through.
func (r PathResult) spendYears() int {
	if r.LifeYears > 0 && r.LifeYears < len(r.Spend) {
		return r.LifeYears
	}
	return len(r.Spend)
}

// ruinAt latches ruin at year k, keeping the first occurrence.
func (r *PathResult) ruinAt(k int) {
	if !r.Ruined {
		r.Ruined, r.RuinYear = true, k
	}
}

// emptyFrom accounts the years from..end-1 of a household whose portfolio has
// run dry. Both kernels stop stepping the sleeves there, since empty sleeves
// neither sell nor grow, but the household lives on:
//
//   - its pension and annuity keep being paid (Received, Annuity): leaving
//     them out let a plan whose pension covered its whole need from year 10
//     report a mean income of 5 k€ on a 50 k€ pension;
//   - each year is judged on its own budget, as a funded year would be: one
//     the income covers in full is no failure (an empty portfolio is not an
//     unfunded withdrawal when a pension pays the whole need), and one it
//     does not is a year lived below the standard (cutAt) and, the first
//     time, the ruin (ruinAt). Counting none of them hid every broke year
//     from FirstCut and CutYears.
//
// A lump due after the portfolio emptied is not simulated: the path stays
// broke from here.
func (r *PathResult) emptyFrom(p *Plan, from, end int, l life) {
	for k := from; k < end; k++ {
		inc := p.income(k, l) // income() already carries the annuity
		r.Annuity += l.annuityAt(k)
		r.Received += inc
		r.brokeYear(k, p.needAtWith(k, l, inc))
	}
}

// brokeYear accounts year k of a household with no portfolio left, whose
// budget net of its income is need: unfunded (and lived below the standard)
// unless the income covered it all.
func (r *PathResult) brokeYear(k int, need float64) {
	if need > 1e-6 {
		r.ruinAt(k)
		r.cutAt(k)
	}
}

// cutAt accounts one year lived below the uncut spending standard.
func (r *PathResult) cutAt(k int) {
	if r.FirstCut < 0 {
		r.FirstCut = k
	}
	r.CutYears++
}

// newPathResult prepares a result with the wealth and spend series allocated
// and RuinYear at its -1 sentinel. buf, when it holds seriesLen(years) zeroed
// floats, backs the two series instead of a fresh allocation: the ensemble
// drivers hand out windows of one arena, so a thousand-path run allocates the
// series once rather than once per path (see SimulateOn).
func newPathResult(capital float64, years int, buf []float64) PathResult {
	// Wealth (years+1) and Spend (years) are the two per-path series, built
	// millions of times per page render; they share one backing slice, handed
	// out as two non-overlapping, capacity-capped windows, so a path costs at
	// most one allocation (none at all off an arena) without changing the
	// public fields.
	if len(buf) < seriesLen(years) {
		buf = make([]float64, seriesLen(years))
	}
	res := PathResult{
		Wealth:   buf[: years+1 : years+1],
		Spend:    buf[years+1 : seriesLen(years) : seriesLen(years)],
		RuinYear: -1,
		FirstCut: -1,
	}
	res.Wealth[0] = capital
	return res
}

// seriesLen is the number of floats one path's two series need.
func seriesLen(years int) int { return 2*years + 1 }

// RunPath simulates one path under the returns sequence (one return per
// year; missing years are treated as 0) and the household's drawn lifespans.
// The order each year is: buy the annuity if this is its year, compute the
// net need after income, apply the flex cut on deep drawdowns, withdraw via
// the bucket rule (buffer first while underwater, else growth + refill), then
// grow the sleeves. A year is ruin when it cannot deliver the full net need,
// i.e. when the gross required exceeds the available liquidity; only the net
// actually delivered is accounted, never the requested amount. A year that
// delivers its whole need and leaves nothing behind is NOT that year's ruin:
// the failure belongs to the first year that goes unfunded, which is the next
// one, or to no year at all when the horizon ends there.
//
// The zero Lives means no draw: the path runs the plan's fixed horizon. That
// is what a plan without a Lifetime always does, and it is how a caller asks
// for the horizon kernel explicitly. Simulate draws the lifespans for you.
func (p Plan) RunPath(returns scenario.Sequence, lives Lives) PathResult {
	return p.runPathAnnual(returns, lives, nil, nil)
}

// runPathAnnual is RunPath over an optional caller-owned arena window for the
// path's two series (nil = allocate them here). led, when not nil, receives
// one LedgerYear per lived year (RunLedger); the ensemble drivers pass nil,
// and the kernel then records nothing.
func (p *Plan) runPathAnnual(returns scenario.Sequence, lives Lives, buf []float64, led *[]LedgerYear) PathResult {
	target := p.Buffer.Years * p.NeedAnnual
	buffer := target
	if buffer > p.Capital {
		buffer = p.Capital
	}
	// The single-sleeve case (no Envelopes) is by far the common one: give it a
	// stack array so a path's pockets cost no allocation at all.
	var pocketBuf [1]pocket
	pks := pocketOps(p.newPockets(pocketBuf[:0], p.Capital-buffer))
	singleCTO := false
	ctoRate := 0.0
	if len(pks) == 1 {
		if t, ok := pks[0].tax.(CTOFlatTax); ok {
			singleCTO = true
			ctoRate = t.Rate
		}
	}

	drawTh := p.Buffer.drawThreshold()
	refillCap := p.Buffer.refillCap()
	erode := p.basisErosion(1)

	lf := p.life(lives)
	end := lf.end()

	res := newPathResult(p.Capital, p.Years, buf)
	res.Ret10 = firstDecadeReturn(returns, min(10, p.Years), 1)
	peak := p.Capital
	idx, idxPeak := 1.0, 1.0         // the growth sleeve's return index, for MarketDrawdown
	guard := p.Guard                 // a NetOfIncome band moves with the income steps
	spending := p.NeedAnnual         // dynamic spending level for the guardrails rule
	level := p.NeedAnnual            // ratcheted spending level (fixed/flex policy)
	bounded := p.NeedAnnual          // last delivered level for the bounded-percent rule
	lastRaise := -p.Ratchet.Cooldown // so a first raise is never cooldown-blocked
	ratchetActive := p.Ratchet.active()
	hasExpense := p.hasDatedExpense()
	hasLumps := len(p.Lumps) > 0
	hasPrimaryRule := p.Amortize || p.Bounded.active() || p.Percent > 0 || p.RiskGuard.active() || p.Guard.active()
	hasSchedule := len(p.SpendSchedule) > 0
	hasLifetime := p.Lifetime != nil
	alwaysNeedDD := p.Flex.Cut > 0 || p.Buffer.RefillThreshold != nil
	marketDD := p.MarketDrawdown
	bufferGrowth := 1 + p.Buffer.RealReturn
	// The annuity is bought in one year and one year only: testing the year
	// here keeps a no-op call, on a Plan-sized receiver, out of every other.
	annuityYear := -1
	if p.Annuity != nil && p.Lifetime != nil {
		annuityYear = p.Annuity.Year
	}
	hasAnnuity := annuityYear >= 0
	var incTable []float64
	if p.tables != nil {
		incTable = p.tables.income
	}
	noCashflows := len(p.Cashflows) == 0 && !hasAnnuity
	// newYear() only matters when a pocket carries per-year tax state (AVTax);
	// the common CTOFlatTax carries none, so decide once per path whether the
	// per-year call is needed rather than type-asserting every pocket every year.
	yearlyTax := false
	if !singleCTO {
		for i := range pks {
			if _, ok := pks[i].tax.(YearlyTax); ok {
				yearlyTax = true
				break
			}
		}
	}
	// Built-in annual paths take ~1-2 us, so checking cancellation between
	// paths in forEachPathContext already responds in microseconds without
	// paying ctx.Err() every year. Keep per-year checks for custom Tax
	// implementations or unusually long horizons (>200 years).
	checkCancel := false
	if p.runContext != nil {
		checkCancel = end > 200
		if !checkCancel && !singleCTO {
			for i := range pks {
				switch pks[i].tax.(type) {
				case CTOFlatTax, *avTaxState, AVTax:
				default:
					checkCancel = true
				}
			}
		}
	}

	// drawBuffer takes up to want euros from the buffer (no tax), returning the
	// amount actually taken. A negative want, the rounding excess a sale can
	// deliver above its target, is handed back to the buffer: money is moved,
	// never created, so the year still delivers exactly its need.
	drawBuffer := func(want float64) float64 {
		take := want
		if take > buffer {
			take = buffer
		}
		buffer -= take
		return take
	}

	// row is the ledger's current year, declared once, outside the loop, so
	// the ledger-free kernel never zeroes it.
	var row LedgerYear
	for k := 0; k < end; k++ {
		if checkCancel && p.canceled() {
			return PathResult{}
		}
		if yearlyTax {
			pks.newYear()
		}
		// The ledger's opening reading, before anything is sold this year.
		if led != nil {
			row = LedgerYear{Year: k, Return: ret(returns, k), Open: res.Wealth[k]}
			row.Sold, row.Tax = pks.total(), res.TaxPaid // turned into the year's flows below
			for _, l := range p.Lumps {
				if l.Year == k {
					row.Lump += l.Amount
					// A lump coming in is money the sleeve gained without a
					// sale: it must not read as a negative sale.
					row.Sold += max(l.Amount, 0)
				}
			}
		}
		if k == annuityYear {
			p.buyAnnuity(k, pks, &res, &lf)
		}
		if hasLumps {
			buffer = p.applyLumps(k, pks, buffer, &res)
		}
		if hasAnnuity {
			res.Annuity += lf.annuityAt(k)
		}
		// The year's income from outside the portfolio, read ONCE: every
		// spending rule below nets the same figure off its budget (netAfter,
		// needAtWith), rather than rescanning the cashflows two or three times
		// per year for the same answer.
		var inc float64
		if k < len(incTable) {
			inc = incTable[k]
		} else if !noCashflows {
			inc = p.income(k, lf)
		}
		res.Received += inc
		var growth float64
		if singleCTO {
			growth = pks[0].value
		} else {
			growth = pks.total()
		}
		total := growth + buffer
		if total <= 0 {
			// The portfolio is gone; the household is not. Its pensions and
			// its annuity keep paying for the rest of its life, so this year
			// and every one after it are judged on what that income leaves
			// unfunded (emptyFrom) before the sleeves, which have nothing
			// left to do, stop being simulated. The spending series stays at
			// 0: what the portfolio delivers from here is nothing.
			needK := p.needAtWith(k, lf, inc)
			res.brokeYear(k, needK)
			res.emptyFrom(p, k+1, end, lf)
			if led != nil {
				row.Income = inc
				row.Need = needK
				row.Sold = row.Sold - growth
				row.Tax = res.TaxPaid - row.Tax
				row.Cut = needK > 1e-6
				row.Broke = needK > 1e-6
				*led = append(*led, row)
				for j := k + 1; j < end; j++ {
					jInc := p.income(j, lf)
					jNeed := p.needAtWith(j, lf, jInc)
					unfunded := jNeed > 1e-6
					*led = append(*led, LedgerYear{Year: j, Return: ret(returns, j),
						Income: jInc, Need: jNeed, Cut: unfunded, Broke: unfunded})
				}
			}
			break
		}
		var dd float64
		if total > peak {
			peak = total
		} else if !marketDD && total < peak && (alwaysNeedDD || buffer > 0) {
			dd = 1 - total/peak
		}
		if marketDD {
			dd = 1 - idx/idxPeak
		}

		// uncut is the year's reference standard of living: what would be
		// spent with no flex cut and no guardrails move. Delivering less
		// counts the year as "cut" (cutAt), whatever the cause.
		var need, uncut float64
		// Every rule below sets the HOUSEHOLD budget for the year; pensions
		// and side income fund it first (netAfter) and the portfolio delivers
		// the remainder, exactly like the fixed rule. Without the netting,
		// the wealth-based rules would silently withdraw the pension's share
		// on top of it, making them incomparable in the model strip.
		if !hasPrimaryRule {
			if ratchetActive {
				level, lastRaise = p.Ratchet.raise(level, total, p.Capital, k, lastRaise)
			}
			var baseSpend float64
			if hasSchedule || hasLifetime {
				baseSpend = level * p.schedAt(k) * lf.spendFactor(k)
				need = netAfter(baseSpend, inc)
			} else {
				baseSpend = level
				need = netAfter(level, inc)
			}
			uncut = need
			if p.Flex.Cut > 0 && p.Flex.triggered(dd, need, total) {
				var fixedExp float64
				if hasExpense {
					fixedExp = p.datedExpense(k, lf)
				}
				need = flexCutNeed(baseSpend, inc, fixedExp, need, p.Flex.Cut)
			}
		} else if p.Amortize {
			// Amortization-based (ABW/TPAW): the actuarial payment exhausting
			// the AFTER-TAX liquidation value plus the present value of the
			// future cashflows over the remaining horizon (the gross wealth
			// is not net-deliverable, so amortizing it would manufacture a
			// fake final-years shortfall; ignoring a future pension would
			// understate today's sustainable budget). uncut stays the fixed
			// reference standard, so lean years count as lived cuts.
			wNet := pks.liquidationNet() + buffer
			budget := pmt(wNet+p.cashflowPV(k, p.AmortReturn, lf), p.AmortReturn, p.planYears()-k)
			need = math.Min(netAfter(budget, inc), wNet*(1-1e-9))
			uncut = p.needAtWith(k, lf, inc)
		} else if p.Bounded.active() {
			// Bounded percent-of-portfolio (Vanguard dynamic spending): target
			// a share of wealth, move at most Up/Down from last year's level.
			bounded = p.Bounded.clampStep(p.Bounded.Pct*total, bounded)
			need = netAfter(bounded, inc)
			uncut = p.needAtWith(k, lf, inc)
		} else if p.Percent > 0 {
			// Percentage-of-portfolio: spend a fixed share of current
			// wealth. uncut stays the fixed reference standard, so years where the
			// rule delivers less than that count as a lived cut.
			need = netAfter(p.Percent*total, inc)
			uncut = p.needAtWith(k, lf, inc)
		} else if p.RiskGuard.active() {
			// Risk-based guardrail: the same ±10 % moves as Guyton-Klinger,
			// but the band is the safe rate of the REMAINING horizon and the
			// rate is read on total wealth, pensions to come included.
			wealth := total + p.cashflowPV(k, p.RiskGuard.PVRate, lf)
			spending = p.RiskGuard.adjust(spending, wealth, k)
			need = netAfter(spending*p.schedAt(k)*lf.spendFactor(k), inc)
			uncut = p.needAtWith(k, lf, inc)
		} else {
			if guard.NetOfIncome {
				budget := spending * p.schedAt(k) * lf.spendFactor(k)
				if k > 0 && p.incomeStep(k) {
					guard = guard.recentred(netAfter(budget, inc) / total)
				}
				spending = guard.netMove(spending, budget, inc, total)
			} else {
				spending = guard.adjust(spending, total)
			}
			need = netAfter(spending*p.schedAt(k)*lf.spendFactor(k), inc)
			uncut = p.needAtWith(k, lf, inc)
		}

		// Deliver the net need, each source falling back to the other: the
		// buffer first while underwater (it sells nothing, hence no tax),
		// otherwise growth first with a refill of the buffer from any surplus.
		var delivered, fromBuffer float64
		if dd > drawTh && buffer > 0 {
			fromBuffer = drawBuffer(need)
			if singleCTO {
				delivered = fromBuffer + sellSingleCTO(need-fromBuffer, ctoRate, &pks[0], &res.TaxPaid)
			} else {
				delivered = fromBuffer + pks.sell(need-fromBuffer, &res.TaxPaid)
			}
		} else {
			if singleCTO {
				delivered = sellSingleCTO(need, ctoRate, &pks[0], &res.TaxPaid)
			} else {
				delivered = pks.sell(need, &res.TaxPaid)
			}
			fromBuffer = drawBuffer(need - delivered)
			delivered += fromBuffer
			if refill := target - buffer; refill > 0 && p.Buffer.refillsAt(k) && p.Buffer.refillsBelow(dd) {
				var avail float64
				if singleCTO {
					avail = pks[0].value
				} else {
					avail = pks.total() // one total() for both the test and the cap
				}
				if avail > 0 {
					if cap := avail * refillCap; refill > cap {
						refill = cap
					}
					if refill > p.NeedAnnual {
						refill = p.NeedAnnual
					}
					if singleCTO {
						buffer += sellSingleCTO(refill, ctoRate, &pks[0], &res.TaxPaid)
					} else {
						buffer += pks.sell(refill, &res.TaxPaid)
					}
				}
			}
		}
		res.Withdrawn += delivered
		res.Spend[k] = delivered
		if delivered < uncut-1e-6 {
			res.cutAt(k)
		}
		if delivered < need-1e-6 {
			res.ruinAt(k)
		}
		if !singleCTO {
			buffer = pks.settle(buffer) // a stub without a cap may oversell
			// A year that delivered its whole need and left NOTHING is not a
			// failed year: it is a funded year followed by an empty one, and the
			// next year's opening test is what records the failure (at the right
			// year). Only a NEGATIVE balance, which a stub tax overselling can
			// produce, is a shortfall this year. Latching on zero here made the
			// last funded year read as the ruin year, and made a plan whose final
			// withdrawal empties the pot exactly read as ruined although it paid
			// every year in full.
			if pks.total()+buffer < 0 {
				res.ruinAt(k)
			}
		} else if pks[0].value+buffer < 0 {
			res.ruinAt(k)
		}

		if led != nil {
			// Everything that left the growth sleeve this year (the spending,
			// the buffer refill, an annuity premium) was sold, and the tax is
			// what those sales paid on top of the net they delivered.
			row.Sold, row.Tax = row.Sold-pks.total(), res.TaxPaid-row.Tax
			row.Income, row.Need, row.Spent, row.FromBuffer = inc, need, delivered, fromBuffer
			row.Cut, row.Broke = delivered < uncut-1e-6, res.Ruined
		}

		r := ret(returns, k)
		if singleCTO {
			pks[0].value *= 1 + r
			if erode != 1 {
				pks[0].cost *= erode
			}
			if marketDD {
				if idx *= 1 + r; idx > idxPeak {
					idxPeak = idx
				}
			}
			buffer *= bufferGrowth
			res.Wealth[k+1] = pks[0].value + buffer
		} else {
			pks.grow(r)
			if erode != 1 {
				pks.erode(erode)
			}
			if marketDD {
				if idx *= 1 + r; idx > idxPeak {
					idxPeak = idx
				}
			}
			buffer *= bufferGrowth
			res.Wealth[k+1] = pks.total() + buffer
		}
		if led != nil {
			row.Buffer, row.Close = buffer, res.Wealth[k+1]
			*led = append(*led, row)
		}
	}
	res.close(lf)
	return res
}

// close records the household's lifetime on a finished path and freezes the
// wealth series at the estate past its end, so a death is never read as a
// crash to zero. A path that ruined early already sits at zero, so the fill is
// a no-op there.
func (r *PathResult) close(l life) {
	end := l.end()
	r.LifeYears, r.Outlived = end, l.outlived()
	for k := end + 1; k < len(r.Wealth); k++ {
		r.Wealth[k] = r.Wealth[end]
	}
	r.Estate = r.Wealth[end]
}

// ret returns the k-th return, or 0 when the sequence is shorter.
func ret(s scenario.Sequence, k int) float64 {
	if k < len(s) {
		return s[k]
	}
	return 0
}

// firstDecadeReturn annualizes the compounded market return of the first n
// periods of a sequence, with perYear periods per year (1 for the annual
// kernel, 12 for the monthly one). It measures the sequence-of-returns luck a
// retirement is dealt in its decisive first decade, independent of the
// withdrawal policy. Returns 0 for an empty window.
func firstDecadeReturn(s scenario.Sequence, n, perYear int) float64 {
	if n > len(s) {
		n = len(s)
	}
	if n <= 0 {
		return 0
	}
	growth := 1.0
	for k := 0; k < n; k++ {
		growth *= 1 + s[k]
	}
	if growth <= 0 {
		return -1
	}
	return math.Pow(growth, float64(perYear)/float64(n)) - 1
}
