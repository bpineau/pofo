package decumul

import (
	"fmt"
	"math"
)

// Envelope is one tax wrapper (a French CTO, PEA or assurance-vie) holding a
// slice of the growth sleeve. Amounts are relative: the growth part of the
// capital (after the buffer is carved out) is split across envelopes pro-rata,
// so a capital sweep or solve scales every pocket together while the web layer
// can pass the actual absolute amounts. GainFrac is the embedded unrealised
// gain fraction at the start (0 = cost basis equals value, 1 = pure gain);
// it drives how much of every sale is taxable from day one.
//
// Withdrawals drain envelopes in slice order (the first is sold first), the
// classic French sequencing being CTO first, then PEA, then assurance-vie.
// A nil Plan.Envelopes keeps the historical single sleeve taxed by Plan.Tax.
type Envelope struct {
	Name     string  // label, such as "CTO" or "PEA"
	Amount   float64 // relative size of the pocket (pro-rata of the growth sleeve)
	GainFrac float64 // unrealised gain fraction at start, in [0, 1]
	Tax      Tax     // how a sale from this pocket is taxed; nil = untaxed
}

// YearlyTax is a Tax whose liability carries per-year, per-path state, such as
// the assurance-vie annual allowance. The kernel calls NewPath once per
// simulated path (isolating state across paths) and NewYear at each year
// boundary.
type YearlyTax interface {
	Tax
	// NewPath returns fresh state for one simulated path.
	NewPath() YearlyTax
	// NewYear resets the per-year state at a year boundary.
	NewYear()
}

// AVTax models the French assurance-vie taxation after 8 years. Two levies
// fall on the realised gain of a withdrawal, and the annual allowance
// (4 600 € per person, 9 200 € for a couple) relieves only ONE of them: the
// income tax (Rate, 7.5 % below the 150 k€ premium threshold) is due on the
// gain above what is left of the year's Allowance, while the social levies
// (Levies, 17.2 %: assurance-vie was carved out of the 2026 CSG rise) are due
// on EVERY euro of gain, the allowance not applying to them (BOI-RPPM-RCM-20-
// 10-20-50, § 230). That is the unit-linked case, whose levies are collected
// at withdrawal; a euro fund pays them each year as interest is credited, so
// its withdrawals owe the income tax alone (Levies 0). The gain share of a
// sale follows the same cost-basis pro-rata as CTOFlatTax.
//
// AVTax is a stateless template: the kernel derives per-path state through
// NewPath, so a Plan can be simulated concurrently.
type AVTax struct {
	Rate      float64 // income tax on the gain above the allowance, a FRACTION (0.075)
	Levies    float64 // social levies on the whole gain, a FRACTION (0.172); 0 = already paid (euro fund)
	Allowance float64 // realised gain per year free of income tax (not of Levies), in currency units
}

// GrossUp implements Tax on the template with a zero used-allowance; the
// kernel normally calls it on the per-path state from NewPath.
func (t AVTax) GrossUp(net, growth, cost float64) (gross, newCost, taxPaid float64) {
	s := t.NewPath()
	return s.GrossUp(net, growth, cost)
}

// NewPath returns fresh per-path state.
func (t AVTax) NewPath() YearlyTax { return &avTaxState{AVTax: t} }

// NewYear on the template is a no-op (no state).
func (t AVTax) NewYear() {}

// avTaxState is AVTax plus the realised gain already counted against the
// current year's allowance.
type avTaxState struct {
	AVTax
	used float64
}

// NewPath resets the state (a fresh path starts with a full allowance).
func (t *avTaxState) NewPath() YearlyTax { return &avTaxState{AVTax: t.AVTax} }

// NewYear restores the annual allowance.
func (t *avTaxState) NewYear() { t.used = 0 }

// GrossUp implements Tax: the sale's realised gain pays Levies in full, and
// pays Rate on what exceeds the rest of the year's allowance. Like
// CTOFlatTax, the sale is capped at the available market value.
func (t *avTaxState) GrossUp(net, growth, cost float64) (gross, newCost, taxPaid float64) {
	if growth <= 0 {
		return net, cost, 0
	}
	gainFrac := 1 - cost/growth
	if gainFrac < 0 {
		gainFrac = 0
	}
	left := t.Allowance - t.used
	if left < 0 {
		left = 0
	}
	gross = net
	if gainFrac > 0 {
		// Inside the allowance: gross = net + Levies*gross*gainFrac.
		if d := 1 - t.Levies*gainFrac; d > 0 {
			gross = net / d
		}
		if gross*gainFrac > left {
			// Beyond it: gross = net + Levies*gross*gainFrac
			// + Rate*(gross*gainFrac - left).
			if d := 1 - (t.Rate+t.Levies)*gainFrac; d > 0 {
				gross = (net - t.Rate*left) / d
			}
		}
	}
	if gross > growth {
		gross = growth // sale capped at the available market value
	}
	gain := gross * gainFrac
	taxPaid = t.Levies * gain
	if taxable := gain - left; taxable > 0 {
		taxPaid += t.Rate * taxable
	}
	t.used += gain
	newCost = cost * (1 - gross/growth)
	return gross, newCost, taxPaid
}

// basisErosion is the per-period factor Plan.Inflation leaves of a nominal
// cost basis, in real euros, for a kernel stepping periodsPerYear times a
// year: 1/(1+Inflation) annually, its twelfth root monthly, and exactly 1
// when Inflation is zero or negative (deflation is not modelled: a basis
// never gains purchasing power against the tax law).
func (p *Plan) basisErosion(periodsPerYear float64) float64 {
	if p.Inflation <= 0 {
		return 1
	}
	return math.Pow(1+p.Inflation, -1/periodsPerYear)
}

// pocket is the per-path state of one envelope: its market value, cost basis
// and (possibly per-path stateful) tax.
type pocket struct {
	value, cost float64
	tax         Tax
}

// newPockets carves the growth sleeve into per-path tax pockets, appended to
// dst. Without envelopes it is the historical single sleeve on Plan.Tax with a
// cost basis equal to the invested amount; with envelopes each pocket takes
// its pro-rata share of growth, its GainFrac-implied cost basis, and a
// per-path clone of any stateful tax. The kernels pass a one-element stack
// array as dst, so the common single-sleeve path allocates nothing.
func (p *Plan) newPockets(dst []pocket, growth float64) []pocket {
	defaulted := func(t Tax) Tax {
		if t == nil {
			return CTOFlatTax{}
		}
		if yt, ok := t.(YearlyTax); ok {
			return yt.NewPath()
		}
		return t
	}
	if len(p.Envelopes) == 0 {
		return append(dst, pocket{value: growth, cost: growth, tax: defaulted(p.Tax)})
	}
	sum := 0.0
	for _, e := range p.Envelopes {
		if e.Amount < 0 {
			panic("decumul: Plan.Envelopes contains a negative Amount")
		}
		sum += e.Amount
	}
	if growth > 0 && sum <= 0 && len(p.Envelopes) > 1 {
		panic("decumul: Plan.Envelopes with multiple pockets requires positive total Amount")
	}
	for _, e := range p.Envelopes {
		v := 0.0
		if growth > 0 {
			if sum > 0 {
				v = growth * e.Amount / sum
			} else {
				v = growth // single envelope rescaled from a zero-growth template
			}
		}
		g := min(max(e.GainFrac, 0), 1)
		dst = append(dst, pocket{value: v, cost: v * (1 - g), tax: defaulted(e.Tax)})
	}
	return dst
}

// pocketOps bundles the operations both kernels need over a pocket set.
type pocketOps []pocket

// total is the growth sleeve's market value.
func (ps pocketOps) total() float64 {
	s := 0.0
	for _, pk := range ps {
		s += pk.value
	}
	return s
}

// sell delivers up to want net euros by draining pockets in order, updating
// values and cost bases and accruing tax into taxPaid. It returns the net
// actually delivered (below want when every pocket is exhausted).
func (ps pocketOps) sell(want float64, taxPaid *float64) float64 {
	delivered := 0.0
	for i := range ps {
		if want-delivered <= 1e-9 {
			break
		}
		pk := &ps[i]
		if pk.value <= 0 {
			continue
		}
		gross, nc, paid := pk.tax.GrossUp(want-delivered, pk.value, pk.cost)
		pk.value -= gross
		pk.cost = nc
		*taxPaid += paid
		delivered += gross - paid
	}
	return delivered
}

// sellSingleCTO is pocketOps.sell specialized for a single CTOFlatTax pocket,
// avoiding slice looping and Tax interface dispatch in the common single-sleeve
// path while preserving the exact IEEE-754 evaluation order of CTOFlatTax.GrossUp.
func sellSingleCTO(want, rate float64, pk *pocket, taxPaid *float64) float64 {
	if want <= 1e-9 || pk.value <= 0 {
		return 0
	}
	growth, cost := pk.value, pk.cost
	gainFrac := 1 - cost/growth
	if gainFrac < 0 {
		gainFrac = 0
	}
	eff := rate * gainFrac
	gross := want
	if eff < 1 {
		gross = want / (1 - eff)
	}
	if gross > growth {
		gross = growth
	}
	newCost := cost * (1 - gross/growth)
	// Explicit float64(...) prevents Go's FMA contraction from fusing
	// gross - gross*eff or *taxPaid + gross*eff across the old Tax.GrossUp
	// interface boundary, keeping bit-for-bit parity on arm64/amd64.
	paid := float64(gross * eff)
	pk.value = growth - gross
	pk.cost = newCost
	*taxPaid += paid
	return gross - paid
}

// grow applies one periodic return to every pocket.
func (ps pocketOps) grow(r float64) {
	for i := range ps {
		ps[i].value *= 1 + r
	}
}

// erode multiplies every pocket's cost basis by f, the real value one period
// of inflation leaves of a nominal basis (1/(1+Inflation) per year): the
// kernel runs in real euros while the tax law reads nominal ones, so the
// basis loses purchasing power against the holding it prices, and the gap is
// a taxable gain. Called once per period after grow; a factor of 1 is a
// no-op the kernels skip.
func (ps pocketOps) erode(f float64) {
	for i := range ps {
		ps[i].cost *= f
	}
}

// settle folds any negative pocket (a stub tax without a cap may oversell)
// into the buffer, returning the adjusted buffer.
func (ps pocketOps) settle(buffer float64) float64 {
	for i := range ps {
		if ps[i].value < 0 {
			buffer += ps[i].value
			ps[i].value = 0
		}
	}
	return buffer
}

// liquidationNet previews the net proceeds of selling every pocket today,
// without touching the real state: the amortization rule amortizes THIS
// value, not the gross market value, because the gross is not deliverable
// (the final actuarial payment would need a tax gross-up beyond what
// exists). Stateful taxes are previewed on a fresh per-path clone; the
// annual kernel prices needs before any sale of the year, so the fresh
// allowance matches the real state.
func (ps pocketOps) liquidationNet() float64 {
	cp := make(pocketOps, len(ps))
	for i, pk := range ps {
		t := pk.tax
		if yt, ok := t.(YearlyTax); ok {
			t = yt.NewPath()
		}
		cp[i] = pocket{value: pk.value, cost: pk.cost, tax: t}
	}
	var tax float64
	return cp.sell(math.MaxFloat64/4, &tax)
}

// newYear signals a year boundary to every stateful tax.
func (ps pocketOps) newYear() {
	for _, pk := range ps {
		if yt, ok := pk.tax.(YearlyTax); ok {
			yt.NewYear()
		}
	}
}

// deposit invests a real amount into the first pocket at a cost basis equal
// to itself: new money carries no gain on arrival.
func (ps pocketOps) deposit(amount float64) {
	if len(ps) == 0 {
		return
	}
	ps[0].value += amount
	ps[0].cost += amount
}

// validateEnvelopes reports the envelope book newPockets refuses: a negative
// Amount, or several pockets with no positive total to split the sleeve by.
// The context-aware drivers return it as an error; the plain ones still
// panic in newPockets, which is a programming error there.
func (p *Plan) validateEnvelopes() error {
	sum := 0.0
	for _, e := range p.Envelopes {
		if e.Amount < 0 || math.IsNaN(e.Amount) {
			return fmt.Errorf("decumul: envelope %q has a negative or NaN Amount", e.Name)
		}
		sum += e.Amount
	}
	if len(p.Envelopes) > 1 && sum <= 0 {
		return fmt.Errorf("decumul: %d envelopes need a positive total Amount to split the sleeve", len(p.Envelopes))
	}
	return nil
}
