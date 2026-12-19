package firebook

import (
	"fmt"
	"math"
	"strings"
)

// The claiming-age plate of retraite-legale.md (French-only): closed-form
// actuarial comparison of claiming at age 64 (composite haircut of 14 %: base
// capped at -15 % over 12 missing quarters + AGIRC-ARRCO at -12 %) versus
// waiting for the automatic full rate at age 67 (100 %).
//
// Plots the discounted cumulative difference Cumul(67) - Cumul(64) from age 64
// to 100 in multiples of annual full-rate pension P, for three real discount
// rates matching retraite-legale.md: 0 % (breakeven 85,4 ans), 2 % (90,8 ans)
// and 3 % (95,5 ans).

const (
	ret64AgeEarly = 64.0
	ret64AgeFull  = 67.0
	ret64AgeEnd   = 100.0
	ret64BaseCut  = 0.15 // max decote at 64 on base pension (12 quarters * 1,25 %)
	ret64CompCut  = 0.12 // AGIRC-ARRCO permanent anticipation cut at 64
	ret64Haircut  = 0.14 // 2/3 base (-15 %) + 1/3 AGIRC-ARRCO (-12 %) = 14,0 %
)

// ret64PVFlow returns the present value at the start of a continuous constant
// unit flow lasting duration years, discounted at annual real rate r.
func ret64PVFlow(duration, rate float64) float64 {
	if duration <= 0 {
		return 0
	}
	if rate == 0 {
		return duration
	}
	return (1 - math.Pow(1+rate, -duration)) / math.Log(1+rate)
}

// ret64Diff returns Cumul(67) - Cumul(64) at the given age, discounted back to
// age 64 at annual real rate rate, expressed in multiples of annual full-rate
// pension P. Negative values favor claiming at 64; positive values favor 67.
func ret64Diff(age, rate float64) float64 {
	if age <= ret64AgeEarly {
		return 0
	}
	c64 := (1 - ret64Haircut) * ret64PVFlow(age-ret64AgeEarly, rate)
	c67 := 0.0
	if age > ret64AgeFull {
		gap := ret64AgeFull - ret64AgeEarly
		c67 = math.Pow(1+rate, -gap) * ret64PVFlow(age-ret64AgeFull, rate)
	}
	return c67 - c64
}

// ret64Breakeven returns the exact closed-form age at which Cumul(67) equals
// Cumul(64) under annual real discount rate rate. Identical for continuous,
// monthly or discrete start-of-year flows (the compounding denominator cancels).
func ret64Breakeven(rate float64) float64 {
	gap := ret64AgeFull - ret64AgeEarly
	if rate == 0 {
		return ret64AgeFull + gap*(1-ret64Haircut)/ret64Haircut
	}
	ratio := (1 - ret64Haircut) / ret64Haircut * (math.Pow(1+rate, gap) - 1)
	if ratio >= 1 {
		return math.Inf(1)
	}
	return ret64AgeFull - math.Log(1-ratio)/math.Log(1+rate)
}

type ret64Curve struct {
	rate  float64
	label string
	short string
	color string
	width float64
}

var ret64Curves = []ret64Curve{
	{0.00, "0 % réel (somme simple)", "0 %", figBlue, 2.3},
	{0.02, "2 % réel", "2 %", figDeep, 2.6},
	{0.03, "3 % réel", "3 %", figBad, 2.3},
}

// figRetraite64Vs67 draws the actuarial breakeven plate for claiming at 64 vs 67.
func figRetraite64Vs67() string {
	const (
		x0, x1     = 70.0, 560.0
		yTop, yBot = 104.0, 316.0
	)
	xs := figScale{Min: ret64AgeEarly, Max: ret64AgeEnd, Px0: x0, Px1: x1}
	ys := figScale{Min: -3.0, Max: 2.4, Px0: yBot, Px1: yTop}

	var b strings.Builder
	b.WriteString(plateHead("arbitrage 64 contre 67 ans",
		"Sur un portefeuille investi, attendre 67 ans paie bien plus tard"))
	b.WriteString(plateDeck(
		"écart actualisé Cumul(67) " + figMinus + " Cumul(64) en années de pension pleine P (décote mixte de 14 % à 64 ans)"))
	legendChips(&b, 74, [][2]string{
		{figBlue, "0 % réel (somme simple)"},
		{figDeep, "2 % réel"},
		{figBad, "3 % réel"},
	})

	// Shaded decision zones split cleanly at zero (opaque pre-blended hex).
	yZero := ys.Map(0)
	fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`,
		x0, yTop, x1-x0, yZero-yTop, mixHex("#fffdf9", figBlue, 0.06))
	fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`,
		x0, yZero, x1-x0, yBot-yZero, mixHex("#fffdf9", figGreen, 0.06))

	// Gridlines and axes.
	axisTicks(&b, ys, []float64{-3, -2, -1, 0, 1, 2}, 0, " P", x0, x1, false)
	axisTicks(&b, xs, []float64{64, 67, 75, 80, 85, 90, 95, 100}, 0, "", yBot, yBot, true)
	b.WriteString(sTxt((x0+x1)/2, yBot+35, 10, figMuted, "middle", "400", "âge atteint (années)"))

	// Bold zero rule and age-67 full-rate start marker.
	b.WriteString(line(x0, yZero, x1, yZero, figInk, 1.3))
	x67 := xs.Map(ret64AgeFull)
	b.WriteString(dashLine(x67, yTop, x67, yBot, figRule, 1.1, "3 3"))
	b.WriteString(sTxt(x67+6, yBot-10, 9.5, figSoft, "start", "600",
		"67 ans : avance maximale ("+figMinus+"2,58 P à 0 %)"))

	// Decision zone captions in wide open corners (clear of the age-67 guide).
	b.WriteString(sTxt(x67+8, yTop+18, 10, figBlue, "start", "600", "67 ans gagnant (taux plein amorti)"))
	b.WriteString(sTxt(x1-8, yBot-10, 10, figGreen, "end", "600", "64 ans gagnant (avance encore en tête)"))

	// Draw the three actuarial curves (0,5-year step keeps the kink at 67 crisp).
	for _, c := range ret64Curves {
		var pts [][2]float64
		for a := ret64AgeEarly; a <= ret64AgeEnd+1e-9; a += 0.5 {
			pts = append(pts, [2]float64{xs.Map(a), ys.Map(ret64Diff(a, c.rate))})
		}
		b.WriteString(poly(pts, c.color, c.width, ""))
	}

	// Mark and label the three exact breakeven ages on the zero line.
	be0 := ret64Breakeven(0.00)
	be2 := ret64Breakeven(0.02)
	be3 := ret64Breakeven(0.03)
	for _, m := range []struct {
		age float64
		col string
	}{
		{be0, figBlue},
		{be2, figDeep},
		{be3, figBad},
	} {
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="4.4" fill="%s" stroke="#fffdf9" stroke-width="1.5"/>`,
			xs.Map(m.age), yZero, m.col)
	}

	// 85,4 ans (0 %): wide open space above-left of the crossing.
	b.WriteString(mTxt(xs.Map(be0)-8, yZero-14, 10.5, figBlue, "end", "600",
		frNum(be0, 1)+" ans"))
	b.WriteString(sTxt(xs.Map(be0)-8, yZero-27, 9.5, figBlue, "end", "400", "point mort (0 %)"))

	// 90,8 ans (2 %): clean vertical drop-leader into open lower-right area.
	xBe2 := xs.Map(be2)
	b.WriteString(dashLine(xBe2, yZero+5, xBe2, yBot-62, figDeep, 1.1, "2 2"))
	b.WriteString(mTxt(xBe2, yBot-48, 10.5, figDeep, "middle", "600",
		frNum(be2, 1)+" ans"))
	b.WriteString(sTxt(xBe2, yBot-36, 9.5, figDeep, "middle", "400", "à 2 % réel"))

	// 95,5 ans (3 %): clean vertical drop-leader staggered cleanly to the right.
	xBe3 := xs.Map(be3)
	b.WriteString(dashLine(xBe3, yZero+5, xBe3, yBot-88, figBad, 1.1, "2 2"))
	b.WriteString(mTxt(xBe3, yBot-74, 10.5, figBad, "middle", "600",
		frNum(be3, 1)+" ans"))
	b.WriteString(sTxt(xBe3, yBot-62, 9.5, figBad, "middle", "400", "à 3 % réel"))

	// Right-gutter end values at age 100 (cleanly spaced).
	lx := x1 + 9
	end0 := ret64Diff(ret64AgeEnd, 0.00)
	end2 := ret64Diff(ret64AgeEnd, 0.02)
	end3 := ret64Diff(ret64AgeEnd, 0.03)
	b.WriteString(mTxt(lx, ys.Map(end0)+3.5, 10, figBlue, "start", "600",
		"+"+frNum(end0, 2)+" P (0 %)"))
	b.WriteString(mTxt(lx, ys.Map(end2)+1, 10, figDeep, "start", "600",
		"+"+frNum(end2, 2)+" P (2 %)"))
	b.WriteString(mTxt(lx, ys.Map(end3)+9, 10, figBad, "start", "600",
		"+"+frNum(end3, 2)+" P (3 %)"))

	b.WriteString(plateConclusion(374,
		"À 2-3 % réels, le point mort recule à 91-96 ans : attendre 67 ans achète surtout une assurance grand âge."))
	b.WriteString(plateFoot(394, []string{
		"Décote mixte de 14 % à 64 ans : régime de base plafonné à " + figMinus + "15 % (12 trimestres jusqu'à 67 ans) et AGIRC-ARRCO à " + figMinus + "12 %.",
		"Trois ans de pension à 64-66 ans évitent autant de retraits sur un capital investi, et éteignent la taxe PUMa (CSM) dès 64 ans",
		"(non comptée ici, ce qui repousse encore le point mort). Attendre 67 ans reste une assurance longévité et réversion (mariés).",
	}))
	return svg(680, 446, b.String())
}
