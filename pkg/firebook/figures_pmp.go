package firebook

import (
	"fmt"
	"math"
	"strings"
)

// This file holds the plate of the flat-tax-et-imposition article. Its subject
// is TIME: the sibling plate of enveloppes-francaises reads the friction of a
// withdrawal against the gain fraction of that withdrawal, here the gain
// fraction is itself a function of the age of the line, so the reader watches a
// nominal rate turn slowly into a felt cost. The rates are the dated constants
// of figures_enveloppes.go (1 January 2026, LFSS 2026), never quoted from
// memory; everything else is closed form and recomputed at render time, so
// nothing is frozen in this file and the guard test recomputes the same
// formulas.

// pmpRealGrowth is the real price growth the plate assumes: 5 % a year, the
// order of magnitude of a diversified equity sleeve once inflation is out.
// pmpInflation is the 2 % inflation reference whose nominal compounding shows
// how French taxation of NOMINAL gains speeds up the drift.
const (
	pmpRealGrowth = 0.05
	pmpInflation  = 0.02
)

// pmpNominalGrowth compounds the real growth with 2 % inflation (7,1 %/yr),
// because French capital-gains tax hits nominal gains rather than real ones.
func pmpNominalGrowth() float64 { return (1+pmpRealGrowth)*(1+pmpInflation) - 1 }

// pmpMaxYears is the horizon the plate draws, one full retirement.
const pmpMaxYears = 35

// gainFractionLump returns the taxable share of a sale from a line bought in
// one go t years ago, that is 1 − PMP/cours when the price compounds at g a
// year. It starts at zero and creeps towards one, which is why the friction of
// a flow, rate × gain fraction, drifts upwards for decades.
func gainFractionLump(t, g float64) float64 {
	return 1 - math.Pow(1+g, -t)
}

// gainFractionRegular returns the same share for a line built by one constant
// contribution at the start of each year, read at the end of year t and before
// the contribution of year t+1. The t contributions cost t units and are worth
// ((1+g)^(t+1) − (1+g))/g, so every new payment pulls the PMP back towards the
// price: the drift slows down without ever stopping. It is defined on whole
// years only, the plate joining the anniversaries.
func gainFractionRegular(t int, g float64) float64 {
	if t < 1 {
		return 0
	}
	n := float64(t)
	value := (math.Pow(1+g, n+1) - (1 + g)) / g
	return 1 - n/value
}

// The calibration band the article gives for the mixed rate of an organised
// plan ("le taux mixte d'un plan bien organisé ressort typiquement à 15-25 %").
// Because it is a rate on GAINS while the plate's Y axis is tax on FLOW, the
// plate plots it in flow units as the rising wedge [mixedRateLow*g(t),
// mixedRateHigh*g(t)] instead of a flat horizontal rectangle, keeping both
// units strictly separate.
const (
	mixedRateLow  = 0.15
	mixedRateHigh = 0.25
)

// figFrictionDerivePmp draws the friction of a withdrawal as the line it comes
// from ages: CTO at PFU (both 0 % inflation and +2 % inflation), mature PEA
// (lump sum and regular contributions), and the true tax-on-flow wedge of an
// organised plan whose tax-on-gains slider sits in 15-25 %.
func figFrictionDerivePmp() string {
	const (
		x0, x1 = 76.0, 404.0
		yBase  = 300.0 // 0 %
		yTop   = 92.0  // 34 %
		vMax   = 0.34
	)
	px := func(t float64) float64 { return x0 + t/pmpMaxYears*(x1-x0) }
	py := func(f float64) float64 { return yBase - f/vMax*(yBase-yTop) }
	lump := func(t int) float64 { return gainFractionLump(float64(t), pmpRealGrowth) }
	lumpNom := func(t int) float64 { return gainFractionLump(float64(t), pmpNominalGrowth()) }
	regular := func(t int) float64 { return gainFractionRegular(t, pmpRealGrowth) }
	trace := func(rate float64, gain func(int) float64) [][2]float64 {
		pts := make([][2]float64, 0, pmpMaxYears+1)
		for t := 0; t <= pmpMaxYears; t++ {
			pts = append(pts, [2]float64{px(float64(t)), py(rate * gain(t))})
		}
		return pts
	}

	var b strings.Builder
	b.WriteString(plateHead("la dérive de la friction",
		"Un taux de 31,4 % ne prélève pas 31,4 % du retrait"))
	b.WriteString(sTxt(x0, 68, 10.5, figMuted, "start", "400",
		"impôt payé pour 100 € de flux extrait (en % du flux, jamais du gain)"))

	// The organised-plan calibration band (15 to 25 % TAX ON GAINS) converted
	// honestly into TAX ON FLOW: a rising wedge that starts at 0 % and widens
	// with the gain fraction.
	var wedge strings.Builder
	wedge.WriteString(`<path d="M `)
	for t := 0; t <= pmpMaxYears; t++ {
		if t > 0 {
			wedge.WriteString(" L ")
		}
		fmt.Fprintf(&wedge, "%.1f,%.1f", px(float64(t)), py(mixedRateHigh*lump(t)))
	}
	for t := pmpMaxYears; t >= 0; t-- {
		fmt.Fprintf(&wedge, " L %.1f,%.1f", px(float64(t)), py(mixedRateLow*lump(t)))
	}
	fmt.Fprintf(&wedge, ` Z" fill="%s"/>`, figWash)
	b.WriteString(wedge.String())

	// horizontal grid, the zero line doubling as the x axis
	for _, g := range []float64{0, 0.10, 0.20, 0.30} {
		gy := py(g)
		col := figGrid
		if g == 0 {
			col = figRule
		}
		b.WriteString(line(x0, gy, x1, gy, col, 1))
		b.WriteString(mTxt(x0-8, gy+3.5, 10, figMuted, "end", "400", fmt.Sprintf("%.0f %%", g*100)))
	}
	b.WriteString(line(x0, yTop, x0, yBase, figRule, 1))

	// the two asymptote hairlines (rates on gains, approached only at 100 % gain)
	for _, rate := range []float64{ctoSlope, peaSlope} {
		gy := py(rate)
		b.WriteString(dashLine(x0, gy, x1, gy, figRule, 1, "2 5"))
	}

	// the four traces: regular PEA, lump PEA, lump CTO (0 % infl), lump CTO (+2 % infl)
	b.WriteString(poly(trace(peaSlope, regular), figAccent, 2, "6 4"))
	b.WriteString(poly(trace(peaSlope, lump), figAccent, 2.2, ""))
	b.WriteString(poly(trace(ctoSlope, lump), figBad, 2.4, ""))
	b.WriteString(poly(trace(ctoSlope, lumpNom), figBad, 1.8, "4 3"))

	// asymptote labels drawn after the traces with an opaque card halo on PEA
	// so the rising +2 % inflation trace never strikes through "(sur gains)".
	b.WriteString(sTxt(x0+8, py(ctoSlope)-5, 10, figBad, "start", "600",
		"plafond du PFU : "+pctFR(ctoSlope)+" (sur gains)"))
	gyPea := py(peaSlope)
	fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="184" height="14" rx="2" fill="#fffdf9"/>`,
		x0+5, gyPea-15)
	b.WriteString(sTxt(x0+8, gyPea-5, 10, figAccent, "start", "600",
		"plafond du PEA : "+pctFR(peaSlope)+" (sur gains)"))

	// anchor dots at 10 and 30 years on both CTO curves (0 % and +2 % inflation)
	for _, r := range []struct {
		year   int
		dx, dy float64
	}{{10, 5, 15}, {30, 0, 17}} {
		f := ctoSlope * lump(r.year)
		cx, cy := px(float64(r.year)), py(f)
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.4" fill="%s" stroke="#fffdf9" stroke-width="1.5"/>`,
			cx, cy, figBad)
		anchor := "middle"
		if r.dx > 0 {
			anchor = "start"
		}
		b.WriteString(mTxt(cx+r.dx, cy+r.dy, 10, figBad, anchor, "600", pctFR(f)))
	}
	for _, r := range []struct {
		year   int
		dx, dy float64
	}{{10, -7, -7}, {30, -4, -9}} {
		f := ctoSlope * lumpNom(r.year)
		cx, cy := px(float64(r.year)), py(f)
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.2" fill="#fffdf9" stroke="%s" stroke-width="1.6"/>`,
			cx, cy, figBad)
		b.WriteString(mTxt(cx+r.dx, cy+r.dy, 10, figBad, "end", "600", pctFR(f)))
	}

	// direct end labels at 35 years, aligned vertically with clean breathing room
	type endLabel struct {
		f     float64
		col   string
		val   string
		name  string
		under string
	}
	for _, l := range []endLabel{
		{ctoSlope * lumpNom(pmpMaxYears), figBad, pctFR(ctoSlope * lumpNom(pmpMaxYears)),
			"CTO au PFU (+2 % d'inflation)", ""},
		{ctoSlope * lump(pmpMaxYears), figBad, pctFR(ctoSlope * lump(pmpMaxYears)),
			"CTO au PFU (0 % d'inflation)", ""},
		{mixedRateHigh * lump(pmpMaxYears), figDeep, pctFR(mixedRateLow*lump(pmpMaxYears)) + "-" + pctFR(mixedRateHigh*lump(pmpMaxYears)),
			"zone curseur 15-25 %", "sur gains (convertie en flux)"},
		{peaSlope * lump(pmpMaxYears), figAccent, pctFR(peaSlope * lump(pmpMaxYears)),
			"PEA mûr, ou barème creux", ""},
		{peaSlope * regular(pmpMaxYears), figAccent, pctFR(peaSlope * regular(pmpMaxYears)),
			"le même, alimenté chaque année", "le PMP se recharge"},
	} {
		y := py(l.f) + 3.5
		if l.col == figDeep {
			// Place the wedge label at the upper edge of the beige band, in the
			// open gap between CTO (25,7 %) and PEA (15,2 %), with a matching
			// swatch so the reader links it straight to the shaded wedge.
			yTopBand := py(mixedRateHigh * lump(pmpMaxYears))
			fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="8" height="8" rx="1.5" fill="%s" stroke="%s" stroke-width="0.9"/>`,
				x1+8, yTopBand-6, figWash, figRule)
			b.WriteString(sTxt(x1+20, yTopBand+1.5, 9.5, l.col, "start", "600", l.name))
			b.WriteString(sTxt(x1+20, yTopBand+13.5, 9.5, figMuted, "start", "400", l.under))
			continue
		}
		b.WriteString(mTxt(x1+8, y, 10, l.col, "start", "600", l.val))
		b.WriteString(sTxt(x1+56, y, 10, l.col, "start", "600", l.name))
		if l.under != "" {
			b.WriteString(sTxt(x1+56, y+12, 9.5, figMuted, "start", "400", l.under))
		}
	}

	// What the eye should take away: keep tax-on-gains and tax-on-flow distinct.
	b.WriteString(sTxt(x1, 260, 10, figSoft, "end", "600", "deux unités distinctes :"))
	b.WriteString(sTxt(x1, 274, 10, figSoft, "end", "400", "un curseur à 15-25 % sur les gains"))
	b.WriteString(sTxt(x1, 288, 10, figSoft, "end", "400", "prélève 6 à 10 % du flux à 10 ans, 12 à 19 % à 30 ans"))

	// x axis
	for _, t := range []float64{0, 5, 10, 15, 20, 25, 30, 35} {
		b.WriteString(mTxt(px(t), 317, 10, figMuted, "middle", "400", fmt.Sprintf("%.0f", t)))
	}
	b.WriteString(sTxt((x0+x1)/2, 337, 11, figMuted, "middle", "400",
		"années depuis l'achat de la ligne (ou depuis le premier versement)"))

	// the plate must age honestly: rates, growth, 2 % inflation effect, units
	b.WriteString(plateFoot(360, []string{
		"Taux au 1er janvier 2026 : PFU 31,4 % sur CTO ; 18,6 % pour un PEA mûr, ou un CTO au barème à TMI nulle.",
		"Cours en hausse de 5 %/an en réel (0 % d'inflation). La courbe pointillée rouge ajoute 2 % d'inflation (7,1 % nominal) :",
		"l'impôt frappant les gains nominaux, un CTO au PFU monte alors à 15,6 % du flux à 10 ans et 27,4 % à 30 ans.",
		"Zone beige : taux mixte 15-25 % sur les gains (calibrage du curseur) converti en % du flux extrait selon l'âge.",
	}))
	return svg(640, 422, b.String())
}
