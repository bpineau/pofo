package decumul

import (
	"math"

	"github.com/bpineau/pofo/pkg/scenario"
)

// RunPathMonthly simulates one path stepping monthly: it withdraws NeedAnnual/12
// each month, re-evaluates the drawdown, flex cut and bucket rule monthly, and
// applies one monthly real return per step. returns are monthly (Years*12
// values; missing months are treated as 0).
//
// Durations that are naturally in years stay in years: the buffer is sized at
// Buffer.Years × NeedAnnual, the horizon is Years, and cashflows switch on at
// their FromYear. The buffer's annual real return is applied as its 12th root
// each month. Wealth is reported at annual granularity (Years+1 points, one per
// year-end) so the Outcome statistics read the same as for the annual kernel.
//
// Mortality stays a yearly decision here too: the household's drawn lifespans
// are in whole years, so the kernel simply stops at the end of the last year
// it lives. A monthly death date would change one year's spending by at most
// half a year's need, far below the Monte-Carlo error of any statistic the
// package reports.
//
// This is a distinct kernel from RunPath (the validated annual reference); it
// has its own validation tests.
func (p Plan) RunPathMonthly(returns scenario.Sequence, lives Lives) PathResult {
	return p.runPathMonthly(returns, lives, nil)
}

// runPathMonthly is RunPathMonthly over an optional caller-owned arena window
// for the path's two series (nil = allocate them here).
func (p *Plan) runPathMonthly(returns scenario.Sequence, lives Lives, buf []float64) PathResult {
	target := p.Buffer.Years * p.NeedAnnual
	buffer := target
	if buffer > p.Capital {
		buffer = p.Capital
	}
	// As in the annual kernel: the single-sleeve case gets a stack array.
	var pocketBuf [1]pocket
	pks := pocketOps(p.newPockets(pocketBuf[:0], p.Capital-buffer))

	drawTh := p.Buffer.drawThreshold()
	refillCap := p.Buffer.refillCap()
	bufferStep := math.Pow(1+p.Buffer.RealReturn, 1.0/12) - 1
	erode := p.basisErosion(12)
	monthlyNeedCap := p.NeedAnnual / 12

	lf := p.life(lives)
	end := lf.end()

	res := newPathResult(p.Capital, p.Years, buf)
	res.Ret10 = firstDecadeReturn(returns, min(120, p.Years*12), 12)
	peak := p.Capital
	idx, idxPeak := 1.0, 1.0         // the growth sleeve's return index, for MarketDrawdown
	spending := p.NeedAnnual         // dynamic spending level for the guardrails rule
	level := p.NeedAnnual            // ratcheted spending level (fixed/flex policy)
	lastRaise := -p.Ratchet.Cooldown // so a first raise is never cooldown-blocked

	drawBuffer := func(want float64) float64 {
		if want <= 0 {
			return 0
		}
		take := want
		if take > buffer {
			take = buffer
		}
		buffer -= take
		return take
	}

	// Guardrails run at the monthly cadence in this kernel, with the moves
	// rescaled so a persistent breach compounds to the same annual intensity
	// (Guardrails.stepped): the rule reacts to the market as it moves instead
	// of gambling on the state of the world at one anniversary date.
	guardM := p.Guard.stepped(12)
	riskM := p.RiskGuard.stepped(12)
	adaptive := p.Guard.active() || p.RiskGuard.active()
	hasExpense := p.hasDatedExpense()

	// The annuity is bought in one year only (see the annual kernel).
	annuityYear := -1
	if p.Annuity != nil && p.Lifetime != nil {
		annuityYear = p.Annuity.Year
	}

	empty := false // the portfolio ran dry: the years left are accounted, not simulated
	for k := 0; k < end && !empty; k++ {
		if p.canceled() {
			return PathResult{}
		}
		// The ratchet, the annuity purchase and stateful taxes stay yearly
		// decisions, taken at the start of each year against current wealth.
		pks.newYear()
		if k == annuityYear {
			p.buyAnnuity(k, pks, &res, &lf)
		}
		if len(p.Lumps) > 0 {
			buffer = p.applyLumps(k, pks, buffer, &res)
		}
		res.Annuity += lf.annuityAt(k)
		// The year's outside income, read once for the year and netted off
		// every month's budget below (the monthly kernel would otherwise
		// rescan the cashflows twelve times a year for the same figure).
		inc := p.income(k, lf)
		res.Received += inc
		if !adaptive {
			level, lastRaise = p.Ratchet.raise(level, pks.total()+buffer, p.Capital, k, lastRaise)
		}
		// The year's uncut reference standard, for the cut accounting: the
		// initial level under guardrails, the ratcheted level otherwise.
		uncut := p.needAtWith(k, lf, inc)
		if !adaptive {
			uncut = netAfter(level*p.schedAt(k)*lf.spendFactor(k), inc)
		}
		// The risk guardrail's sensor discounts the income still to come. That
		// present value depends on the year and the household, never on the
		// month, so it is priced once a year rather than twelve times over the
		// same horizon scan.
		var futurePV float64
		if p.RiskGuard.active() {
			futurePV = p.cashflowPV(k, p.RiskGuard.PVRate, lf)
		}
		// A NetOfIncome band re-centres once, on the year's first month.
		recentre := guardM.NetOfIncome && k > 0 && p.incomeStep(k)
		for m := range 12 {
			if p.canceled() {
				return PathResult{}
			}
			total := pks.total() + buffer
			if total <= 0 {
				// The rest of this year is unfunded unless the income covers
				// its budget (the year's cut is read below, on Spend[k]); the
				// pensions and the annuity outlive the portfolio (see the
				// annual kernel), and the years nobody will simulate are
				// judged on what they leave unfunded.
				if uncut > 1e-6 {
					res.ruinAt(k)
				}
				empty = true
				break
			}
			if total > peak {
				peak = total
			}
			dd := 1 - total/peak
			if p.MarketDrawdown {
				dd = 1 - idx/idxPeak
			}

			var need float64
			if p.RiskGuard.active() {
				spending = riskM.adjust(spending, total+futurePV, k)
				need = netAfter(spending*p.schedAt(k)*lf.spendFactor(k), inc) / 12
			} else if p.Guard.active() {
				if guardM.NetOfIncome {
					budget := spending * p.schedAt(k) * lf.spendFactor(k)
					if recentre {
						guardM, recentre = guardM.recentred(netAfter(budget, inc)/total), false
					}
					spending = guardM.netMove(spending, budget, inc, total)
				} else {
					spending = guardM.adjust(spending, total)
				}
				need = netAfter(spending*p.schedAt(k)*lf.spendFactor(k), inc) / 12
			} else {
				baseSpend := level * p.schedAt(k) * lf.spendFactor(k)
				yearNeed := netAfter(baseSpend, inc)
				need = yearNeed / 12
				if p.Flex.Cut > 0 && p.Flex.triggered(dd, yearNeed, total) {
					var fixedExp float64
					if hasExpense {
						fixedExp = p.datedExpense(k, lf)
					}
					need = flexCutNeed(baseSpend, inc, fixedExp, yearNeed, p.Flex.Cut) / 12
				}
			}

			// Deliver the month's net need, each source falling back to the
			// other (buffer first while underwater, else growth + a refill).
			var delivered float64
			if dd > drawTh && buffer > 0 {
				delivered = drawBuffer(need)
				delivered += pks.sell(need-delivered, &res.TaxPaid, &res.GrossSold)
			} else {
				delivered = pks.sell(need, &res.TaxPaid, &res.GrossSold)
				delivered += drawBuffer(need - delivered)
				if refill := target - buffer; refill > 0 && pks.total() > 0 && p.Buffer.refillsAt(k) && p.Buffer.refillsBelow(dd) {
					if cap := pks.total() * refillCap / 12; refill > cap {
						refill = cap
					}
					if refill > monthlyNeedCap {
						refill = monthlyNeedCap
					}
					buffer += pks.sell(refill, &res.TaxPaid, &res.GrossSold)
				}
			}
			res.Withdrawn += delivered
			res.Spend[k] += delivered
			if delivered < need-1e-6 {
				res.ruinAt(k)
			}
			buffer = pks.settle(buffer)
			// Emptying the pot with the month's need delivered in full is not
			// a failed month; the next month's opening test records the
			// failure where it belongs (see the annual kernel).
			if pks.total()+buffer < 0 {
				res.ruinAt(k)
			}

			pks.grow(ret(returns, k*12+m))
			if erode != 1 {
				pks.erode(erode)
			}
			if idx *= 1 + ret(returns, k*12+m); idx > idxPeak {
				idxPeak = idx
			}
			buffer *= 1 + bufferStep
		}
		if res.Spend[k] < uncut-1e-6 {
			res.cutAt(k)
		}
		res.Wealth[k+1] = pks.total() + buffer
		if empty {
			res.emptyFrom(p, k+1, end, lf) // after this year's cut, so FirstCut stays the first
		}
	}
	res.close(lf)
	return res
}
