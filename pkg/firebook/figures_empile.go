package firebook

import (
	"fmt"
	"strings"
)

// The stacked-funding plate of revenus-complementaires.md: a 50-year annual
// budget of 50 k EUR/yr net real (ages 45 to 95) decomposed into its four
// layers, showing how early transition/side flows cushion sequence risk, why
// the uncovered bridge carries the peak portfolio load, and how legal pensions
// cut portfolio withdrawals by 44 % at age 67.

const (
	empileAgeStart   = 45
	empileAgeEnd     = 95
	empileBudget     = 50.0 // k EUR/yr net real budget
	empilePension    = 22.0 // k EUR/yr from age 67 onward (44 % of budget)
	empilePensionAge = 67
	empileSide       = 8.0 // k EUR/yr during ages 45..54 (10-year window)
	empileSideEnd    = 55  // exclusive end age
	empileARE        = 15.0
	empileAREEnd     = 47 // exclusive end age (2 years: ages 45 and 46)
)

// empileSlice is the funding split for one year of age, in real net k EUR.
type empileSlice struct {
	Age       int
	Pension   float64 // Layer 1 (bottom): legal pensions
	Side      float64 // Layer 2: discounted side / rental income
	ARE       float64 // Layer 3: short transition / unemployment benefit
	Portfolio float64 // Layer 4 (top): residual portfolio withdrawal
}

// empileYear returns the exact closed-form funding split at one age (45..95).
func empileYear(age int) empileSlice {
	var pen, side, are float64
	if age >= empilePensionAge {
		pen = empilePension
	}
	if age >= empileAgeStart && age < empileSideEnd {
		side = empileSide
	}
	if age >= empileAgeStart && age < empileAREEnd {
		are = empileARE
	}
	port := empileBudget - pen - side - are
	return empileSlice{
		Age:       age,
		Pension:   pen,
		Side:      side,
		ARE:       are,
		Portfolio: port,
	}
}

// figFinancementEmpile draws the 50-year stacked annual funding profile.
func figFinancementEmpile() string {
	const (
		x0, x1     = 64.0, 644.0
		yTop, yBot = 136.0, 316.0
		years      = empileAgeEnd - empileAgeStart // 50 annual columns covering [45, 95]
	)
	xs := figScale{Min: empileAgeStart, Max: empileAgeEnd, Px0: x0, Px1: x1}
	ys := figScale{Min: 0, Max: empileBudget, Px0: yBot, Px1: yTop}

	// Opaque solid palette: distinct in hue and value, zero rgba/opacity.
	portFill := mixHex(figBad, figInk, 0.25) // deep terracotta/ink (#98534a)

	var b strings.Builder
	b.WriteString(plateHead("pensions et revenus complémentaires",
		"Un plan réel empile des couches : le portefeuille porte surtout le pont"))
	b.WriteString(plateDeck(
		"budget net réel de 50 k€/an de 45 à 95 ans, décomposé par source de financement"))
	legendChips(&b, 74, [][2]string{
		{figGreen, "Pensions légales"},
		{figAccent, "Appoint / locatif"},
		{figBlue, "Transition / ARE"},
		{portFill, "Portefeuille"},
	})

	// Horizontal gridlines and ticks (drawn behind the columns).
	axisTicks(&b, ys, []float64{0, 10, 20, 30, 40, 50}, 0, " k€", x0, x1, false)

	// 50 annual stacked columns (ages 45..94 covering [45, 95]), flush so solid
	// blocks read cleanly, with subtle pre-blended 1-year hairlines on top.
	pitch := (x1 - x0) / float64(years)
	drawSeg := func(x, lo, hi float64, fill string) {
		if hi <= lo {
			return
		}
		yLo, yHi := ys.Map(lo), ys.Map(hi)
		fmt.Fprintf(&b, `<rect x="%.2f" y="%.1f" width="%.2f" height="%.1f" fill="%s"/>`,
			x, yHi, pitch+0.2, yLo-yHi, fill)
	}
	for i := 0; i < years; i++ {
		s := empileYear(empileAgeStart + i)
		bx := x0 + float64(i)*pitch
		cur := 0.0
		if s.Pension > 0 {
			drawSeg(bx, cur, cur+s.Pension, figGreen)
			cur += s.Pension
		}
		if s.Side > 0 {
			drawSeg(bx, cur, cur+s.Side, figAccent)
			cur += s.Side
		}
		if s.ARE > 0 {
			drawSeg(bx, cur, cur+s.ARE, figBlue)
			cur += s.ARE
		}
		if s.Portfolio > 0 {
			drawSeg(bx, cur, cur+s.Portfolio, portFill)
		}
	}
	// Subtle pre-blended annual hairlines (tinted per layer so white labels stay sharp).
	for i := 1; i < years; i++ {
		age := empileAgeStart + i
		if age == empilePensionAge {
			continue // major transition drawn explicitly below
		}
		lx := x0 + float64(i)*pitch
		s := empileYear(age)
		cur := 0.0
		if s.Pension > 0 {
			b.WriteString(line(lx, ys.Map(cur+s.Pension), lx, ys.Map(cur), mixHex(figGreen, "#fffdf9", 0.22), 0.7))
			cur += s.Pension
		}
		if s.Side > 0 {
			b.WriteString(line(lx, ys.Map(cur+s.Side), lx, ys.Map(cur), mixHex(figAccent, "#fffdf9", 0.22), 0.7))
			cur += s.Side
		}
		if s.ARE > 0 {
			b.WriteString(line(lx, ys.Map(cur+s.ARE), lx, ys.Map(cur), mixHex(figBlue, "#fffdf9", 0.22), 0.7))
			cur += s.ARE
		}
		if s.Portfolio > 0 {
			b.WriteString(line(lx, ys.Map(cur+s.Portfolio), lx, ys.Map(cur), mixHex(portFill, "#fffdf9", 0.20), 0.7))
		}
	}
	// Crisp horizontal seam between stacked layers (pre-blended paper hairline).
	b.WriteString(line(x0, ys.Map(empileSide), xs.Map(empileSideEnd), ys.Map(empileSide), "#fffdf9", 1.1))
	b.WriteString(line(x0, ys.Map(empileSide+empileARE), xs.Map(empileAREEnd), ys.Map(empileSide+empileARE), "#fffdf9", 1.1))
	b.WriteString(line(xs.Map(empilePensionAge), ys.Map(empilePension), x1, ys.Map(empilePension), "#fffdf9", 1.2))
	b.WriteString(line(xs.Map(empileAREEnd), ys.Map(empileSide), xs.Map(empileAREEnd), ys.Map(empileSide+empileARE), "#fffdf9", 1.0))
	b.WriteString(line(xs.Map(empileSideEnd), yBot, xs.Map(empileSideEnd), ys.Map(empileSide), "#fffdf9", 1.0))

	// Clean baseline and x-axis age ticks.
	b.WriteString(line(x0, yBot, x1, yBot, figRule, 1))
	axisTicks(&b, xs, []float64{45, 55, 67, 75, 85, 95}, 0, "", yBot, yBot, true)
	b.WriteString(sTxt((x0+x1)/2, yBot+36, 10, figMuted, "middle", "400", "âge (années)"))

	// Phase brackets above the 50 k EUR budget roof + age-67 transition rule.
	x67 := xs.Map(empilePensionAge)
	b.WriteString(dashLine(x67, yTop-28, x67, yBot, figInk, 1.4, "4 3"))

	// Left bracket: uncovered bridge [45, 67).
	b.WriteString(line(x0, yTop-10, x67-3, yTop-10, portFill, 1.4))
	b.WriteString(line(x0, yTop-10, x0, yTop-5, portFill, 1.4))
	b.WriteString(line(x67-3, yTop-10, x67-3, yTop-5, portFill, 1.4))
	b.WriteString(sTxt((x0+x67)/2, yTop-16, 10, portFill, "middle", "600",
		"Phase à découvert (pont · 22 ans)"))

	// Right bracket: pension-backed phase [67, 95].
	b.WriteString(line(x67+3, yTop-10, x1, yTop-10, figGreen, 1.4))
	b.WriteString(line(x67+3, yTop-10, x67+3, yTop-5, figGreen, 1.4))
	b.WriteString(line(x1, yTop-10, x1, yTop-5, figGreen, 1.4))
	b.WriteString(sTxt((x67+x1)/2, yTop-16, 10, figGreen, "middle", "600",
		"Phase adossée (pensions · 28 ans)"))

	// Direct labels inside the solid blocks (crisp paper-white ink on subtle
	// solid backing pills so annual hairlines never slice across letters).
	pill := func(cx, cy, w, h float64, fill string) {
		fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="2" fill="%s"/>`,
			cx-w/2, cy-h/2, w, h, fill)
	}

	// 1. Years 45-46 (narrow 2-year strip): compact numbers inside each layer.
	x4546 := (xs.Map(45) + xs.Map(47)) / 2
	pill(x4546, ys.Map(36.5), 18, 14, portFill)
	b.WriteString(mTxt(x4546, ys.Map(36.5)+3.5, 9.5, "#fffdf9", "middle", "600", "27"))
	pill(x4546, ys.Map(15.5), 18, 14, figBlue)
	b.WriteString(mTxt(x4546, ys.Map(15.5)+3.5, 9.5, "#fffdf9", "middle", "600", "15"))

	// 2. Years 45-54 amber side/rental strip (8 k EUR/yr across 10 years).
	xSide := (xs.Map(45) + xs.Map(55)) / 2
	pill(xSide, ys.Map(4.0), 54, 15, figAccent)
	b.WriteString(mTxt(xSide, ys.Map(4.0)+3.5, 9.5, "#fffdf9", "middle", "600", "8 k€/an"))

	// 3. Years 47-54 portfolio block (42 k EUR/yr).
	xMid := (xs.Map(47) + xs.Map(55)) / 2
	pill(xMid, ys.Map(29.0), 46, 16, portFill)
	b.WriteString(mTxt(xMid, ys.Map(29.0)+4, 10.5, "#fffdf9", "middle", "600", "42 k€"))

	// 4. Years 55-66 peak bridge portfolio block (50 k EUR/yr).
	xPeak := (xs.Map(55) + xs.Map(67)) / 2
	pill(xPeak, ys.Map(25.5), 98, 34, portFill)
	b.WriteString(mTxt(xPeak, ys.Map(27.5), 11, "#fffdf9", "middle", "600", "50 k€/an"))
	b.WriteString(sTxt(xPeak, ys.Map(27.5)+15, 9.5, "#fffdf9", "middle", "400", "pic du pont (100 %)"))

	// 5. Years 67-95 portfolio block (28 k EUR/yr, -44 %) and pension block (22 k EUR/yr, 44 %).
	xPost := (x67 + x1) / 2
	pill(xPost, ys.Map(36.0), 184, 18, portFill)
	b.WriteString(sTxt(xPost, ys.Map(36.0)+4, 10.5, "#fffdf9", "middle", "600",
		"Portefeuille : 28 k€/an ("+figMinus+"44 %)"))
	pill(xPost, ys.Map(11.0), 232, 18, figGreen)
	b.WriteString(sTxt(xPost, ys.Map(11.0)+4, 10.5, "#fffdf9", "middle", "600",
		"Pensions légales : 22 k€/an (44 % du budget)"))

	b.WriteString(plateConclusion(374,
		"L'appoint précoce amortit le début de séquence ; à 67 ans, la pension réduit la charge du portefeuille de 44 %."))
	b.WriteString(plateFoot(394, []string{
		"Profil type sur 50 ans (45-95 ans, 50 k€/an nets réels) : 15 k€ d'ARE (45-46 ans), 8 k€ d'appoint ou locatif décoté (45-54 ans),",
		"puis 22 k€/an de pensions légales décotées à vie dès 67 ans. Le portefeuille finance le solde exact chaque année :",
		"27 k€ les 2 premières années, 42 puis 50 k€ pendant le pont à découvert (47-66 ans), et 28 k€/an en phase adossée.",
	}))
	return svg(680, 444, b.String())
}
