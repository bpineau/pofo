package firebook

import (
	"fmt"
	"math"
	"strings"
)

// The plate generators of the book's second generation. The editorial system
// they are drawn in, its palette and its primitives live in figures_kit.go.

// frTickSigned formats a signed value in French style: U+2212 on negatives,
// an explicit "+" on positives, and plain "0" on zero (never "+0").
func frTickSigned(v float64, decimals int) string {
	if v == 0 {
		return frNum(0, decimals)
	}
	if v < 0 {
		return figMinus + frNum(-v, decimals)
	}
	return "+" + frNum(v, decimals)
}

// --- 17. The 4 % cascade: real return + amortization − sequence penalty ---
func figCascade4pct() string {
	m := mapper(0, 1, 0, 6.4, 0, 1, 336, 86)
	y := func(v float64) float64 { return m(0, v)[1] }
	var b strings.Builder
	b.WriteString(plateHead("les maths du 4 %", "Du rendement au taux de retrait : la cascade"))
	b.WriteString(plateDeck("60/40 américain historique, horizon 30 ans, retrait fixe indexé"))
	// horizontal grid + mono ticks
	for _, g := range []float64{0, 2, 4, 6} {
		gy := y(g)
		col := figGrid
		if g == 0 {
			col = figRule
		}
		b.WriteString(line(50, gy, 622, gy, col, 1))
		b.WriteString(mTxt(42, gy+3.5, 10, figMuted, "end", "400", fmt.Sprintf("%.0f %%", g)))
	}
	// bars
	type step struct {
		v0, v1 float64
		fill   string
		val    string
		l1, l2 string
	}
	steps := []step{
		{0, 4.0, figAccent, "4,0 %", "rendement réel", "géométrique du 60/40"},
		{4.0, 5.8, figBlue, "+1,8", "bonus d'amortissement", "(amortir le capital, 30 ans)"},
		{5.8, 4.0, figBad, figMinus + "1,8", "pénalité de séquence", "(pire départ : niveau et ordre)"},
		{0, 4.0, figDeep, "4,0 %", "taux de retrait sûr", "(la règle de Bengen)"},
	}
	bw, span := 84.0, 572.0/4
	for i, s := range steps {
		cx := 50 + span*(float64(i)+0.5)
		x := cx - bw/2
		b.WriteString(barV(x, bw, y(s.v0), y(s.v1), s.fill))
		top := math.Min(y(s.v0), y(s.v1))
		b.WriteString(mTxt(cx, top-8, 11.5, figInk, "middle", "600", s.val))
		b.WriteString(sTxt(cx, 358, 10.5, figSoft, "middle", "600", s.l1))
		b.WriteString(sTxt(cx, 372, 9.5, figMuted, "middle", "400", s.l2))
		// connector to the next bar
		if i < len(steps)-1 {
			yc := y(s.v1)
			nx := 50 + span*(float64(i)+1.5) - bw/2
			b.WriteString(dashLine(x+bw, yc, nx, yc, figMuted, 1, "3 3"))
		}
	}
	return svg(640, 390, b.String())
}

// --- 18. Concave utility and the certainty equivalent ---
func figUtiliteCE() string {
	// x: wealth 10..70 k€ ; y: utility ln(w), plotted on [ln 12, ln 74]
	u := math.Log
	m := mapper(10, 70, u(12), u(74), 64, 600, 316, 86)
	pt := func(w float64) [2]float64 { return m(w, u(w)) }
	var b strings.Builder
	b.WriteString(plateHead("décider sous incertitude", "L'équivalent certain : ce que vaut vraiment un plan risqué"))
	b.WriteString(plateDeck("courbe d'utilité logarithmique (aversion relative au risque γ = 1)"))
	// axes
	b.WriteString(line(64, 78, 64, 316, figRule, 1))
	b.WriteString(line(64, 316, 600, 316, figRule, 1))
	b.WriteString(sTxt(70, 88, 10.5, figMuted, "start", "400", "utilité (bien-être)"))
	b.WriteString(sTxt(598, 338, 11, figMuted, "end", "400", "revenu annuel (k€)"))
	// the utility curve
	var curve [][2]float64
	for w := 12.0; w <= 70.01; w += 2 {
		curve = append(curve, pt(w))
	}
	b.WriteString(smoothStroke(curve, figAccent, 2.2))
	b.WriteString(sTxt(96, 112, 10.5, figMuted, "start", "400", "l'utilité croît de"))
	b.WriteString(sTxt(96, 126, 10.5, figMuted, "start", "400", "moins en moins vite"))
	// the 50/50 lottery: 20 or 65
	w1, w2 := 20.0, 65.0
	p1, p2 := pt(w1), pt(w2)
	b.WriteString(dashLine(p1[0], p1[1], p2[0], p2[1], figBlue, 1.5, "5 4"))
	for _, p := range [][2]float64{p1, p2} {
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.4" fill="%s"/>`, p[0], p[1], figInk)
	}
	b.WriteString(sTxt(p1[0]+9, p1[1]+13, 11, figSoft, "start", "600", "mauvais monde (20 k€)"))
	b.WriteString(sTxt(p2[0]-9, p2[1]-10, 11, figSoft, "end", "600", "bon monde (65 k€)"))
	// expected value of the lottery, on the chord
	ew := (w1 + w2) / 2
	em := m(ew, (u(w1)+u(w2))/2)
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="4" fill="%s"/>`, em[0], em[1], figBlue)
	b.WriteString(sTxt(em[0]+11, em[1]+16, 11, figBlue, "start", "600", "la loterie 50/50"))
	// certainty equivalent: same utility, on the curve
	ce := math.Exp((u(w1) + u(w2)) / 2)
	cm := pt(ce)
	b.WriteString(dashLine(em[0], em[1], cm[0], cm[1], figMuted, 1.2, "3 3"))
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="4" fill="none" stroke="%s" stroke-width="1.8"/>`, cm[0], cm[1], figDeep)
	// drop lines to the x axis
	b.WriteString(dashLine(em[0], em[1], em[0], 316, figMuted, 1, "2 3"))
	b.WriteString(dashLine(cm[0], cm[1], cm[0], 316, figMuted, 1, "2 3"))
	b.WriteString(mTxt(em[0]+4, 330, 10, figBlue, "start", "600", "E = 42,5"))
	b.WriteString(mTxt(cm[0]-4, 330, 10, figDeep, "end", "600", fmt.Sprintf("ÉC ≈ %.0f", ce)))
	// the price of risk, bracketed under the axis
	b.WriteString(line(cm[0], 342, em[0], 342, figBad, 1.4))
	b.WriteString(line(cm[0], 339, cm[0], 345, figBad, 1.4))
	b.WriteString(line(em[0], 339, em[0], 345, figBad, 1.4))
	b.WriteString(sTxt((cm[0]+em[0])/2, 358, 10.5, figBad, "middle", "600", "le prix du risque"))
	b.WriteString(plateFoot(380, []string{
		"Utilité logarithmique (γ = 1) : ÉC ≈ 36 k€. Pour une aversion au risque typique (γ = 2 à 3), ÉC tombe à 27-31 k€.",
	}))
	return svg(640, 396, b.String())
}

// --- 19. Two-asset portfolio volatility as a function of correlation ---
func figCorrelationVol() string {
	sig := func(rho float64) float64 { return 20 * math.Sqrt((1+rho)/2) }
	m := mapper(-1, 1, 0, 22, 72, 600, 300, 74)
	var b strings.Builder
	b.WriteString(plateHead("pourquoi la diversification marche", "Le seul levier est la corrélation"))
	// grid
	for _, g := range []float64{0, 5, 10, 15, 20} {
		gy := m(0, g)[1]
		col := figGrid
		if g == 0 {
			col = figRule
		}
		b.WriteString(line(72, gy, 600, gy, col, 1))
		b.WriteString(mTxt(64, gy+3.5, 10, figMuted, "end", "400", fmt.Sprintf("%.0f", g)))
	}
	b.WriteString(sTxt(72, 64, 10.5, figMuted, "start", "400", "volatilité du panier 50/50 (%)"))
	// each asset's own volatility, as a reference
	ry := m(0, 20)[1]
	b.WriteString(dashLine(72, ry, 600, ry, figRule, 1, "4 4"))
	b.WriteString(sTxt(80, ry-8, 10.5, figMuted, "start", "400", "volatilité de chaque actif (20 %)"))
	// the curve
	var curve [][2]float64
	for r := -1.0; r <= 1.001; r += 0.05 {
		curve = append(curve, m(r, sig(r)))
	}
	b.WriteString(smoothStroke(curve, figAccent, 2.4))
	// markers with mono values
	type mk struct {
		rho    float64
		dx, dy float64
		anchor string
	}
	for _, k := range []mk{{1, -6, -10, "end"}, {0.5, 4, -12, "middle"}, {0, 4, -12, "middle"}, {-0.5, 6, -12, "middle"}, {-1, 12, -8, "start"}} {
		p := m(k.rho, sig(k.rho))
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.6" fill="%s" stroke="#fffdf9" stroke-width="1.6"/>`, p[0], p[1], figDeep)
		lbl := strings.Replace(fmt.Sprintf("%.1f", sig(k.rho)), ".", ",", 1)
		b.WriteString(mTxt(p[0]+k.dx, p[1]+k.dy, 10.5, figDeep, k.anchor, "600", lbl))
	}
	// x ticks
	for _, r := range []float64{-1, -0.5, 0, 0.5, 1} {
		p := m(r, 0)
		lbl := strings.Replace(fmt.Sprintf("%g", r), ".", ",", 1)
		b.WriteString(mTxt(p[0], 316, 10, figMuted, "middle", "400", lbl))
	}
	b.WriteString(sTxt(336, 336, 11, figMuted, "middle", "400", "corrélation ρ entre les deux actifs"))
	// the free-lunch annotation
	b.WriteString(sTxt(212, 250, 11, figGood, "middle", "600", "même rendement moyen,"))
	b.WriteString(sTxt(212, 264, 11, figGood, "middle", "600", "risque en moins : le free lunch"))
	return svg(640, 352, b.String())
}

// --- 20. The risk-premia ladder: what each risk pays above cash ---
func figPrimesEchelle() string {
	x := func(v float64) float64 { return 226 + v*(600-226)/6.5 }
	var b strings.Builder
	b.WriteString(plateHead("primes de risque", "Ce que chaque risque paie au-dessus du cash"))
	type row struct {
		name   string
		lo, hi float64
		fill   string
		note   string
	}
	rows := []row{
		{"Actions mondiales", 4, 6, figAccent, ""},
		{"Suivi de tendance (brut)", 2, 4, figAccent, ""},
		{"Terme (obligations longues)", 1, 2, figAccent, ""},
		{"Crédit IG (sur souveraines)*", 0.5, 1, figAccent, ""},
		{"Or", 0, 0, "", "pas de prime : une monnaie, pas un risque rémunéré"},
		{"Cash (l'étalon)", 0, 0, "", "0 au-dessus du cash par construction"},
	}
	y0, dy, bh := 78.0, 36.0, 16.0
	// vertical grid
	for _, g := range []float64{0, 2, 4, 6} {
		gx := x(g)
		col := figGrid
		if g == 0 {
			col = figRule
		}
		b.WriteString(line(gx, y0-12, gx, y0+dy*float64(len(rows))-10, col, 1))
		b.WriteString(mTxt(gx, y0+dy*float64(len(rows))+8, 10, figMuted, "middle", "400", fmt.Sprintf("%.0f", g)))
	}
	b.WriteString(sTxt(413, y0+dy*float64(len(rows))+24, 10.5, figMuted, "middle", "400", "points de rendement réel par an (ordres de grandeur historiques)"))
	for i, r := range rows {
		y := y0 + dy*float64(i)
		b.WriteString(sTxt(216, y+bh-3.5, 11, figSoft, "end", "600", r.name))
		if r.fill != "" {
			mid := (r.lo + r.hi) / 2
			b.WriteString(barH(x(0), x(mid), y, bh, r.fill))
			// the plausible range, as a whisker
			wy := y + bh/2
			b.WriteString(line(x(r.lo), wy, x(r.hi), wy, figDeep, 1.6))
			b.WriteString(line(x(r.hi), wy-4, x(r.hi), wy+4, figDeep, 1.6))
			lbl := strings.ReplaceAll(fmt.Sprintf("%g à %g", r.lo, r.hi), ".", ",")
			b.WriteString(mTxt(x(r.hi)+8, y+bh-3.5, 10.5, figDeep, "start", "600", lbl))
		} else {
			fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.4" fill="none" stroke="%s" stroke-width="1.6"/>`, x(0), y+bh/2, figMuted)
			b.WriteString(sTxt(x(0)+12, y+bh-3.5, 10.5, figMuted, "start", "400", r.note))
		}
	}
	b.WriteString(plateFoot(344, []string{
		"*Crédit IG : écart net des défauts au-dessus des souveraines de même maturité (hors frais de gestion).",
		"Cash : taux réel sans risque (proche de zéro en moyenne séculaire, négatif en répression financière).",
	}))
	return svg(640, 374, b.String())
}

// --- 21. The long-vol P&L profile: bleed slowly, spike rarely ---
func figLongvolProfil() string {
	m := mapper(0, 20, 30, 128, 60, 610, 314, 92)
	var b strings.Builder
	b.WriteString(plateHead("long volatility", "La poche de puts : perdre souvent peu, gagner rarement beaucoup"))
	b.WriteString(plateDeck("profil stylisé d'une poche de puts pure (base 100, portage négatif en marché calme)"))
	// crisis bands (~12 years apart, stylised fast crashes)
	for _, c := range []struct {
		x0, x1 float64
		lbl    string
	}{{3.7, 4.7, "krach rapide (ex. 2008)"}, {15.5, 16.5, "krach rapide (ex. 2020)"}} {
		p0, p1 := m(c.x0, 128), m(c.x1, 30)
		fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`, p0[0], p0[1], p1[0]-p0[0], p1[1]-p0[1], figWash)
		b.WriteString(sTxt((p0[0]+p1[0])/2, 86, 9.5, figMuted, "middle", "600", c.lbl))
	}
	// horizontal gridlines + Y ticks
	for _, g := range []float64{40, 60, 80, 100, 120} {
		gy := m(0, g)[1]
		if g == 100 {
			b.WriteString(dashLine(60, gy, 610, gy, figRule, 1.2, "4 4"))
		} else {
			b.WriteString(line(60, gy, 610, gy, figGrid, 1))
		}
		b.WriteString(mTxt(52, gy+3.5, 10, figMuted, "end", "400", fmt.Sprintf("%.0f", g)))
	}
	// non-monetized branch on crash 2: spike evaporates immediately if puts are not sold
	unmon := [][2]float64{{16.0, 92}, {16.9, 55}, {18.5, 51}, {20.0, 47}}
	upx := make([][2]float64, len(unmon))
	for i, p := range unmon {
		upx[i] = m(p[0], p[1])
	}
	b.WriteString(poly(upx, figBad, 1.8, "5 4"))
	// monetized sleeve: steady carry bleed (~-5 %/yr), rare spikes, long-term path stays below 100
	pts := [][2]float64{
		{0, 100}, {1.5, 93}, {3.0, 86}, {3.8, 82},
		{4.2, 112}, {4.7, 101},
		{7.0, 90}, {10.0, 78}, {13.0, 67}, {15.6, 58},
		{16.0, 92}, {16.5, 83}, {18.5, 76}, {20.0, 71},
	}
	px := make([][2]float64, len(pts))
	for i, p := range pts {
		px[i] = m(p[0], p[1])
	}
	b.WriteString(poly(px, figAccent, 2.2, ""))
	// annotations (placed in clear white zones away from the curves and reference line)
	pBleed := m(5.3, 56)
	b.WriteString(sTxt(pBleed[0], pBleed[1], 10.5, figSoft, "start", "600", "le saignement (~12 ans calmes) :"))
	b.WriteString(sTxt(pBleed[0], pBleed[1]+14, 10, figMuted, "start", "400", "la prime versée érode la poche sous 100"))
	pPeak := m(16.0, 92)
	b.WriteString(sTxt(pPeak[0]-18, pPeak[1]-38, 10.5, figDeep, "end", "600", "pic de convexité :"))
	b.WriteString(sTxt(pPeak[0]-18, pPeak[1]-24, 10, figMuted, "end", "400", "monétisé au creux"))
	pDrop := m(16.9, 55)
	b.WriteString(sTxt(pDrop[0]-36, pDrop[1]+20, 10, figBad, "end", "600", "sans monétisation :"))
	b.WriteString(sTxt(pDrop[0]-36, pDrop[1]+33, 9.5, figBad, "end", "400", "le pic retombe aussitôt"))
	// x axis
	b.WriteString(line(60, 314, 610, 314, figRule, 1))
	for _, yv := range []float64{0, 5, 10, 15, 20} {
		p := m(yv, 30)
		b.WriteString(mTxt(p[0], 330, 10, figMuted, "middle", "400", fmt.Sprintf("%.0f", yv)))
	}
	b.WriteString(sTxt(335, 348, 10.5, figMuted, "middle", "400", "années (profil stylisé, base 100)"))
	b.WriteString(plateFoot(368, []string{
		"Même monétisée lors des krachs, l'espérance nette de long terme reste négative en raison de la prime de variance.",
	}))
	return svg(640, 384, b.String())
}

// --- 22. Futures curves: backwardation pays the roll, contango charges it ---
func figCarryCourbes() string {
	m := mapper(0, 24, 80, 120, 88, 594, 304, 86)
	var b strings.Builder
	b.WriteString(plateHead("commodity carry", "Deux pentes, deux destins : la courbe des contrats à terme"))
	b.WriteString(plateDeck("prix du contrat à terme selon l'échéance (base 100 au spot, à prix spot constant)"))
	// Y axis ticks + hairline gridlines
	for _, g := range []float64{80, 90, 100, 110, 120} {
		gy := m(0, g)[1]
		if g == 100 {
			b.WriteString(dashLine(88, gy, 594, gy, figRule, 1.1, "4 4"))
			b.WriteString(sTxt(80, gy+3.5, 10, figInk, "end", "600", "spot (100)"))
		} else {
			col := figGrid
			if g == 80 {
				col = figRule
			}
			b.WriteString(line(88, gy, 594, gy, col, 1))
			b.WriteString(mTxt(80, gy+3.5, 10, figMuted, "end", "400", fmt.Sprintf("%.0f", g)))
		}
	}
	// axes and the spot dot
	sp := m(0, 100)
	b.WriteString(line(88, 86, 88, 304, figRule, 1))
	b.WriteString(sTxt(590, sp[1]+14, 10, figMuted, "end", "400", "niveau du spot (constant)"))
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="4" fill="%s"/>`, sp[0], sp[1], figInk)
	// the two curves
	contango := func(t float64) float64 { return 100 + 14*(1-math.Exp(-t/10)) }
	backward := func(t float64) float64 { return 100 - 13*(1-math.Exp(-t/10)) }
	var up, down [][2]float64
	for t := 0.0; t <= 24.01; t += 1 {
		up = append(up, m(t, contango(t)))
		down = append(down, m(t, backward(t)))
	}
	b.WriteString(smoothStroke(up, figBlue, 2.2))
	b.WriteString(smoothStroke(down, figAccent, 2.2))
	// directional roll/convergence arrows (as maturity shrinks toward 0, price converges to spot)
	drawArrow := func(x0, y0, x1, y1 float64, col string) {
		b.WriteString(line(x0, y0, x1, y1, col, 1.5))
		ang := math.Atan2(y1-y0, x1-x0)
		sz := 7.0
		ax1 := x1 - sz*math.Cos(ang-0.45)
		ay1 := y1 - sz*math.Sin(ang-0.45)
		ax2 := x1 - sz*math.Cos(ang+0.45)
		ay2 := y1 - sz*math.Sin(ang+0.45)
		fmt.Fprintf(&b, `<polygon points="%.1f,%.1f %.1f,%.1f %.1f,%.1f" fill="%s"/>`, x1, y1, ax1, ay1, ax2, ay2, col)
	}
	// contango arrow: glides DOWN-LEFT toward spot
	cu0 := m(14, contango(14)-2.4)
	cu1 := m(6, contango(6)-2.4)
	drawArrow(cu0[0], cu0[1], cu1[0], cu1[1], figBlue)
	// backwardation arrow: glides UP-LEFT toward spot
	cd0 := m(14, backward(14)+2.4)
	cd1 := m(6, backward(6)+2.4)
	drawArrow(cd0[0], cd0[1], cd1[0], cd1[1], figDeep)
	// direct labels in clear zones
	b.WriteString(sTxt(412, 102, 11, figBlue, "start", "600", "contango :"))
	b.WriteString(sTxt(412, 116, 10.5, figBlue, "start", "400", "le prix glisse vers le bas"))
	b.WriteString(sTxt(412, 276, 11, figDeep, "start", "600", "backwardation :"))
	b.WriteString(sTxt(412, 290, 10.5, figDeep, "start", "400", "le prix remonte vers le spot"))
	// convergence note in the open centre-left wedge
	b.WriteString(sTxt(298, sp[1]-4, 10, figSoft, "middle", "600", "à l'échéance, chaque contrat converge vers le spot"))
	// x ticks
	for _, t := range []float64{0, 6, 12, 18, 24} {
		p := m(t, 80)
		b.WriteString(mTxt(p[0], 320, 10, figMuted, "middle", "400", fmt.Sprintf("%.0f", t)))
	}
	b.WriteString(sTxt(341, 338, 10.5, figMuted, "middle", "400", "échéance du contrat (mois)"))
	b.WriteString(plateFoot(358, []string{
		"À prix spot constant : le gain ou la perte de portage (roll yield) s'écoule au fil du temps, pas le jour du renouvellement.",
	}))
	return svg(640, 374, b.String())
}

// --- 23. Return stacking: exposure per 100 € invested ---
func figStackingExpo() string {
	m := mapper(0, 1, 0, 165, 0, 1, 330, 88)
	y := func(v float64) float64 { return m(0, v)[1] }
	var b strings.Builder
	b.WriteString(plateHead("return stacking", "Pour 100 € investis : l'exposition, pas la mise"))
	// legend (chips + labels), one quiet row under the title
	legendChips(&b, 56, [][2]string{
		{figAccent, "actions"},
		{figBlue, "obligations (futures dans le 90/60)"},
		{figGreen, "diversifiants (trend, or)"},
	})
	// grid
	for _, g := range []float64{0, 50, 100, 150} {
		gy := y(g)
		col := figGrid
		if g == 0 {
			col = figRule
		}
		b.WriteString(line(56, gy, 616, gy, col, 1))
		b.WriteString(mTxt(48, gy+3.5, 10, figMuted, "end", "400", fmt.Sprintf("%.0f", g)))
	}
	// the invested-capital line, with label cleanly in the open gap between bar 1 and bar 2
	cy := y(100)
	b.WriteString(dashLine(56, cy, 616, cy, figDeep, 1.4, "5 4"))
	type seg struct {
		v    float64
		fill string
		sub  string
	}
	type col struct {
		segs   []seg
		total  string
		l1, l2 string
	}
	cols := []col{
		{[]seg{{60, figAccent, ""}, {40, figBlue, ""}}, "100", "60/40", "classique"},
		{[]seg{{90, figAccent, ""}, {60, figBlue, "via futures"}}, "150", "100 € de fonds 90/60", "(un 60/40 à levier 1,5)"},
		{[]seg{{60, figAccent, ""}, {40, figBlue, "via futures"}, {33, figGreen, ""}}, "133", "67 € de 90/60", "+ 33 € de diversifiants"},
	}
	bw, span := 96.0, 560.0/3
	for i, c := range cols {
		cx := 56 + span*(float64(i)+0.5)
		x := cx - bw/2
		acc := 0.0
		for j, s := range c.segs {
			y0, y1 := y(acc), y(acc+s.v)
			if j < len(c.segs)-1 { // 2px surface gap between stacked segments
				fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`, x, y1+1, bw, y0-y1-1, s.fill)
			} else {
				b.WriteString(barV(x, bw, y0+0, y1, s.fill))
			}
			if y0-y1 > 34 && s.sub != "" {
				b.WriteString(mTxt(cx, (y0+y1)/2-2, 10.5, "#fffdf9", "middle", "600", fmt.Sprintf("%.0f", s.v)))
				b.WriteString(sTxt(cx, (y0+y1)/2+11, 9.5, "#fffdf9", "middle", "400", s.sub))
			} else if y0-y1 > 18 {
				b.WriteString(mTxt(cx, (y0+y1)/2+3.5, 10.5, "#fffdf9", "middle", "600", fmt.Sprintf("%.0f", s.v)))
			}
			acc += s.v
		}
		b.WriteString(mTxt(cx, y(acc)-8, 11.5, figInk, "middle", "600", c.total))
		b.WriteString(sTxt(cx, 352, 11, figSoft, "middle", "600", c.l1))
		b.WriteString(sTxt(cx, 366, 10.5, figMuted, "middle", "400", c.l2))
	}
	// place "100 € investis" cleanly in the 91 px gap between bar 1 and bar 2
	b.WriteString(sTxt(56+span, cy-7, 10, figDeep, "middle", "600", "100 € investis"))
	b.WriteString(sTxt(56, y(160)-4, 10, figMuted, "start", "400", "exposition totale (€)"))
	b.WriteString(plateFoot(388, []string{
		"Fonds 90/60 : 90 % actions au comptant + 60 % obligations entièrement portées via futures (10 % de cash en collatéral).",
	}))
	return svg(640, 404, b.String())
}

// --- 24. Bond primer: one rate point, five durations ---
func figDurationChoc() string {
	m := mapper(0, 1, -32, 32, 0, 1, 336, 88)
	y := func(v float64) float64 { return m(0, v)[1] }
	var b strings.Builder
	b.WriteString(plateHead("l'atlas des obligations", "Un point de taux, et le prix bouge de sa duration"))
	legendChips(&b, 56, [][2]string{{figBlue, "taux " + figMinus + "1 point : le prix monte"}, {figBad, "taux +1 point : le prix baisse"}})
	// horizontal grid + mono ticks
	for _, g := range []float64{-30, -15, 0, 15, 30} {
		gy := y(g)
		col := figGrid
		if g == 0 {
			col = figRule
		}
		b.WriteString(line(56, gy, 616, gy, col, 1))
		b.WriteString(mTxt(48, gy+3.5, 10, figMuted, "end", "400", frTickSigned(g, 0)+" %"))
	}
	type it struct {
		d      float64
		l1, l2 string
	}
	items := []it{
		{0.2, "monétaire", "duration 0,2"},
		{2, "État 2 ans", "duration 2"},
		{7, "aggregate euro", "duration 7"},
		{15, "État 30 ans", "duration 15"},
		{29, "zéro-coupon 30 ans", "duration 29"},
	}
	bw, span := 32.0, 560.0/5
	for i, it := range items {
		cx := 56 + span*(float64(i)+0.5)
		b.WriteString(barV(cx-bw-2, bw, y(0), y(it.d), figBlue))
		b.WriteString(barV(cx+2, bw, y(0), y(-it.d), figBad))
		lbl := strings.Replace(fmt.Sprintf("±%g", it.d), ".", ",", 1)
		b.WriteString(mTxt(cx, y(it.d)-7, 10.5, figInk, "middle", "600", lbl+" %"))
		b.WriteString(sTxt(cx, 358, 11, figSoft, "middle", "600", it.l1))
		b.WriteString(mTxt(cx, 372, 10, figMuted, "middle", "400", it.l2))
	}
	b.WriteString(plateFoot(394, []string{
		"Approximation linéaire (hors convexité, qui amortit légèrement la baisse et amplifie la hausse sur les très longues durées).",
	}))
	return svg(640, 410, b.String())
}

// --- 25. Bond primer: what each type pays, in real terms ---
func figObligationsRendements() string {
	x := func(v float64) float64 { return 218 + v*(600-218)/4.0 }
	var b strings.Builder
	b.WriteString(plateHead("l'atlas des obligations", "Ce que chaque espèce paie, en réel"))
	type row struct {
		name   string
		lo, hi float64
		fill   string
	}
	rows := []row{
		{"Monétaire", 0, 0.5, figAccent},
		{"État euro 2 ans", 0.5, 1, figAccent},
		{"État euro 10 ans", 1, 1.5, figAccent},
		{"État euro 30 ans", 1, 2, figAccent},
		{"Linkers euro (réel affiché)", 0.5, 1.5, figAccent},
		{"Crédit IG euro", 1.5, 2.5, figAccent},
		{"High yield (corrélé actions)", 2, 3.5, figBad},
	}
	y0, dy, bh := 76.0, 34.0, 15.0
	for _, g := range []float64{0, 1, 2, 3, 4} {
		gx := x(g)
		col := figGrid
		if g == 0 {
			col = figRule
		}
		b.WriteString(line(gx, y0-12, gx, y0+dy*float64(len(rows))-8, col, 1))
		b.WriteString(mTxt(gx, y0+dy*float64(len(rows))+10, 10, figMuted, "middle", "400", fmt.Sprintf("%.0f", g)))
	}
	b.WriteString(sTxt(409, y0+dy*float64(len(rows))+26, 11, figMuted, "middle", "400", "points de rendement réel par an (ordres de grandeur 2024-2026)"))
	for i, r := range rows {
		y := y0 + dy*float64(i)
		b.WriteString(sTxt(208, y+bh-3.5, 11.5, figSoft, "end", "600", r.name))
		mid := (r.lo + r.hi) / 2
		b.WriteString(barH(x(0), x(mid), y, bh, r.fill))
		wy := y + bh/2
		b.WriteString(line(x(r.lo), wy, x(r.hi), wy, figDeep, 1.6))
		b.WriteString(line(x(r.hi), wy-4, x(r.hi), wy+4, figDeep, 1.6))
		lbl := strings.ReplaceAll(fmt.Sprintf("%g à %g", r.lo, r.hi), ".", ",")
		b.WriteString(mTxt(x(r.hi)+8, y+bh-3.5, 10.5, figDeep, "start", "600", lbl))
	}
	return svg(640, 352, b.String())
}

// --- 26. Bond primer: two shocks, five answers ---
func figObligationsRegimes() string {
	// Real returns, homogeneous Eurozone framing: scale −42..+22 over 222..608
	m := mapper(-42, 22, 0, 1, 222, 608, 0, 1)
	x := func(v float64) float64 { return m(v, 0)[0] }
	xz := x(0)
	var b strings.Builder
	b.WriteString(plateHead("l'atlas des obligations", "Deux chocs, cinq réponses"))
	legendChips(&b, 56, [][2]string{{figBlue, "choc déflationniste (2008)"}, {figBad, "choc d'inflation (2022)"}})
	type row struct {
		name       string
		defl, infl float64
	}
	rows := []row{
		{"État court (1-3 ans)", 5, -12},
		{"État long (15 ans +)", 15, -35},
		{"Indexées courtes (1-5 ans)", 1, -7},
		{"Crédit IG", -5, -21},
		{"High yield", -27, -18},
	}
	y0, pitch, bh := 92.0, 44.0, 11.0
	yBot := y0 + pitch*float64(len(rows)) - 12
	// vertical grid + ticks
	for _, g := range []float64{-40, -30, -20, -10, 0, 10, 20} {
		gx := x(g)
		col := figGrid
		if g == 0 {
			col = figRule
		}
		b.WriteString(line(gx, y0-10, gx, yBot, col, 1))
		b.WriteString(mTxt(gx, yBot+16, 10, figMuted, "middle", "400", frTickSigned(g, 0)))
	}
	bar := func(v, y float64, fill string) {
		lbl := frTickSigned(v, 0) + " %"
		if v >= 0 {
			b.WriteString(barH(xz, x(v), y, bh, fill))
			b.WriteString(mTxt(x(v)+6, y+bh-2, 10, figDeep, "start", "600", lbl))
		} else {
			b.WriteString(barHL(x(v), xz, y, bh, fill))
			b.WriteString(mTxt(x(v)-6, y+bh-2, 10, figDeep, "end", "600", lbl))
		}
	}
	for i, r := range rows {
		y := y0 + pitch*float64(i)
		b.WriteString(sTxt(212, y+bh+3, 11, figSoft, "end", "600", r.name))
		bar(r.defl, y, figBlue)
		bar(r.infl, y+bh+3, figBad)
	}
	b.WriteString(sTxt(415, yBot+34, 10.5, figMuted, "middle", "400", "rendement réel sur l'année du choc (%, stylisé)"))
	b.WriteString(plateFoot(yBot+54, []string{
		"Zone euro, rendements réels stylisés (déflatés de l'inflation de l'année : 2008 déflation, 2022 pic d'inflation).",
	}))
	return svg(640, int(yBot+70), b.String())
}

// --- 27. Managed futures: the trend smile ---
func figTrendSmile() string {
	m := mapper(-50, 50, -14, 32, 64, 600, 296, 72)
	var b strings.Builder
	b.WriteString(plateHead("managed futures", "Le sourire du trend : payé aux deux extrêmes"))
	// axes: y ticks + grid
	for _, g := range []float64{-10, 0, 10, 20, 30} {
		gy := m(0, g)[1]
		col := figGrid
		if g == 0 {
			col = figRule
		}
		b.WriteString(line(64, gy, 600, gy, col, 1))
		b.WriteString(mTxt(58, gy+3.5, 10, figMuted, "end", "400", frTickSigned(g, 0)))
	}
	// x ticks
	for _, g := range []float64{-50, -25, 0, 25, 50} {
		p := m(g, -14)
		b.WriteString(mTxt(p[0], 312, 10, figMuted, "middle", "400", frTickSigned(g, 0)))
	}
	zx := m(0, 0)[0]
	b.WriteString(dashLine(zx, 72, zx, 296, figRule, 1, "3 4"))
	b.WriteString(sTxt(332, 330, 11, figMuted, "middle", "400", "rendement des actions mondiales sur 12 mois (%, profil stylisé)"))
	b.WriteString(sTxt(64, 62, 10.5, figMuted, "start", "400", "rendement du trend sur la même fenêtre (%)"))
	// the smile
	pts := [][2]float64{{-50, 25}, {-40, 19}, {-30, 13}, {-20, 6}, {-12, 1}, {-6, -2}, {0, -4}, {6, -3}, {12, -1}, {20, 3}, {30, 8}, {40, 13}, {50, 18}}
	px := make([][2]float64, len(pts))
	for i, p := range pts {
		px[i] = m(p[0], p[1])
	}
	b.WriteString(smoothStroke(px, figAccent, 2.4))
	// annotations: the two tails and the middle trough (kept clear of the 2022 vertical guide)
	l := m(-42, 20.2)
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.6" fill="%s" stroke="#fffdf9" stroke-width="1.6"/>`, l[0], l[1], figDeep)
	b.WriteString(sTxt(l[0]+10, l[1]-20, 10.5, figSoft, "start", "600", "krachs (2008) :"))
	b.WriteString(sTxt(l[0]+10, l[1]-6, 10, figMuted, "start", "400", "de vraies tendances"))
	r := m(40, 13)
	b.WriteString(sTxt(r[0]-10, r[1]-16, 10.5, figSoft, "end", "600", "les grands bulls aussi"))
	b.WriteString(sTxt(r[0]-10, r[1]-2, 10, figMuted, "end", "400", "(fin des années 1990)"))
	tr := m(3, -4)
	b.WriteString(sTxt(tr[0]+6, tr[1]+22, 10.5, figSoft, "start", "600", "le creux : marchés sans direction,"))
	b.WriteString(sTxt(tr[0]+6, tr[1]+36, 10, figMuted, "start", "400", "faux départs (2011-2019)"))
	// 2022, off the smile: gains came from rates & energy, not equities
	s := m(-18, 27)
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="4" fill="%s"/>`, s[0], s[1], figBlue)
	b.WriteString(dashLine(s[0], s[1]+6, m(-18, 4.8)[0], m(-18, 4.8)[1], figMuted, 1, "2 3"))
	b.WriteString(sTxt(s[0]+10, s[1]+3, 10.5, figBlue, "start", "600", "2022 : hors du sourire actions,"))
	b.WriteString(sTxt(s[0]+10, s[1]+17, 10, figMuted, "start", "400", "gagné sur les taux et l'énergie"))
	return svg(640, 344, b.String())
}

// --- 28. Managed futures: a quarter century of SG Trend, year by year ---
// Calendar-year returns computed directly from bundled
// pkg/datasets/refdata/TREND-PURE-NET-USD.csv (SG Trend Index, NEIXCTAT,
// base 1000 on 1999-12-31, net of fees, USD nominal), 2000-2025.
func figTrendAnnees() string {
	m := mapper(2000, 2026, -12, 32, 56, 616, 308, 82)
	y := func(v float64) float64 { return m(2000, v)[1] }
	type yr struct {
		year int
		v    float64
	}
	years := []yr{
		{2000, 11.67}, {2001, -0.06}, {2002, 26.12}, {2003, 11.91}, {2004, 2.68},
		{2005, 0.75}, {2006, 8.24}, {2007, 8.58}, {2008, 20.88}, {2009, -4.80},
		{2010, 13.13}, {2011, -7.93}, {2012, -3.52}, {2013, 2.67}, {2014, 19.70},
		{2015, 0.04}, {2016, -6.14}, {2017, 2.20}, {2018, -8.16}, {2019, 9.23},
		{2020, 6.28}, {2021, 9.19}, {2022, 27.35}, {2023, -4.11}, {2024, 2.64},
		{2025, 2.39},
	}
	var b strings.Builder
	b.WriteString(plateHead("managed futures", "Un quart de siècle de SG Trend, année par année"))
	b.WriteString(plateDeck("SG Trend Index (USD nominal, net de frais), rendements calendaires 2000-2025 (%)"))
	// the winter wash (2011-2019), behind everything
	w0, w1 := m(2011, 32)[0], m(2020, -12)[0]
	fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`, w0, 82.0, w1-w0, 226.0, figWash)
	// grid
	for _, g := range []float64{-10, 0, 10, 20, 30} {
		gy := y(g)
		col := figGrid
		if g == 0 {
			col = figRule
		}
		b.WriteString(line(56, gy, 616, gy, col, 1))
		b.WriteString(mTxt(48, gy+3.5, 10, figMuted, "end", "400", frTickSigned(g, 0)))
	}
	// winter label cleanly below the +30 gridline and above the 2014 (+19,7) bar
	b.WriteString(sTxt((w0+w1)/2, y(30)+16, 10, figMuted, "middle", "600", "l'hiver 2011-2019 : +5 % cumulé"))
	// bars
	bw := 14.0
	for _, e := range years {
		cx := m(float64(e.year)+0.5, 0)[0]
		if math.Abs(e.v) < 0.3 { // flat year: a quiet tick on the axis
			b.WriteString(line(cx-bw/2, y(0)-1, cx+bw/2, y(0)-1, figMuted, 2))
			continue
		}
		fill := figAccent
		if e.v < 0 {
			fill = figBad
		}
		b.WriteString(barV(cx-bw/2, bw, y(0), y(e.v), fill))
	}
	// direct labels on the memorable years
	for _, e := range []yr{{2002, 26.12}, {2008, 20.88}, {2014, 19.70}, {2022, 27.35}} {
		cx := m(float64(e.year)+0.5, 0)[0]
		b.WriteString(mTxt(cx, y(e.v)-6, 10, figDeep, "middle", "600", frTickSigned(e.v, 1)))
	}
	cx18 := m(2018.5, 0)[0]
	// opaque winter-wash backing so the -10 gridline does not strike through -8,2
	fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="34.0" height="13.0" fill="%s"/>`, cx18-17, y(-8.16)+4, figWash)
	b.WriteString(mTxt(cx18, y(-8.16)+14, 10, figBad, "middle", "600", frTickSigned(-8.16, 1)))
	// x ticks
	for _, t := range []int{2000, 2005, 2010, 2015, 2020, 2025} {
		cx := m(float64(t)+0.5, 0)[0]
		b.WriteString(mTxt(cx, 324, 10, figMuted, "middle", "400", fmt.Sprintf("%d", t)))
	}
	b.WriteString(plateFoot(346, []string{
		"Source : SG Trend Index (NEIXCTAT, USD nominal, net de frais). Cumul 2011-2019 : +5,1 % nominal (négatif en réel).",
	}))
	return svg(640, 364, b.String())
}

// --- 29. Risk-based guardrails: the indicator decides, the income follows ---
func figGuardrailsIndicateur() string {
	xr := func(rev float64) float64 { return 96 + (rev-1)*(596-96)/6.5 }
	// top panel: success probability, 70..104 % over py 220..92
	ys := func(v float64) float64 { return 220 - (v-70)/34*128 }
	// bottom panel: income, 42..57 k€ over py 402..262
	yi := func(v float64) float64 { return 402 - (v-42)/15*140 }
	var b strings.Builder
	b.WriteString(plateHead("guardrails par risque", "L'indicateur décide, le revenu suit"))
	// quiet mark legend: hollow circle vs filled dot
	fmt.Fprintf(&b, `<circle cx="29.0" cy="60.0" r="4.0" fill="#fffdf9" stroke="%s" stroke-width="1.8"/>`, figSoft)
	b.WriteString(sTxt(40, 63.5, 10, figSoft, "start", "400", "1re alerte (en attente)"))
	fmt.Fprintf(&b, `<circle cx="176.0" cy="60.0" r="4.2" fill="%s"/>`, figSoft)
	b.WriteString(sTxt(187, 63.5, 10, figSoft, "start", "400", "alerte confirmée (ajustement ±10 %)"))
	// -- top panel --
	b.WriteString(sTxt(96, 84, 10.5, figMuted, "start", "400", "l'indicateur : probabilité de succès recalculée (%)"))
	// corridor wash between the two guardrails
	fmt.Fprintf(&b, `<rect x="96" y="%.1f" width="500" height="%.1f" fill="%s"/>`, ys(99), ys(85)-ys(99), figWash)
	b.WriteString(sTxt(216, ys(92.5), 10, figMuted, "middle", "400", "le corridor : on ne touche à rien"))
	// guardrail thresholds
	b.WriteString(dashLine(96, ys(85), 596, ys(85), figBad, 1.2, "5 4"))
	b.WriteString(sTxt(592, ys(85)+14, 10, figBad, "end", "600", "coupe sous 85 %"))
	b.WriteString(dashLine(96, ys(99), 596, ys(99), figGood, 1.2, "5 4"))
	b.WriteString(sTxt(100, ys(99)-8, 10, figGood, "start", "600", "hausse au-dessus de 99 %"))
	for _, g := range []float64{70, 85, 99} {
		b.WriteString(mTxt(88, ys(g)+3.5, 10, figMuted, "end", "400", fmt.Sprintf("%.0f", g)))
	}
	// the indicator path (aligned with the engine-verified table in guardrails-morningstar.md)
	vals := []float64{93.7, 83.1, 73.9, 93.7, 97.7, 99.1, 99.4}
	pts := make([][2]float64, len(vals))
	for i, v := range vals {
		pts[i] = [2]float64{xr(float64(i + 1)), ys(v)}
	}
	// vertical guides from the two confirmed decisions down into the income panel
	b.WriteString(dashLine(xr(3), ys(73.9)+5, xr(3), 402, figMuted, 1, "2 4"))
	b.WriteString(dashLine(xr(7), ys(99.4)+5, xr(7), 402, figMuted, 1, "2 4"))
	b.WriteString(poly(pts, figAccent, 2, ""))
	for i, p := range pts {
		switch i {
		case 1: // first low alert: open circle, on hold
			fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="4" fill="#fffdf9" stroke="%s" stroke-width="1.8"/>`, p[0], p[1], figBad)
		case 2: // confirmed: cut
			fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="4.4" fill="%s"/>`, p[0], p[1], figBad)
		case 5: // first high alert: open circle
			fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="4" fill="#fffdf9" stroke="%s" stroke-width="1.8"/>`, p[0], p[1], figGood)
		case 6: // confirmed: raise
			fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="4.4" fill="%s"/>`, p[0], p[1], figGood)
		default:
			fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.4" fill="%s" stroke="#fffdf9" stroke-width="1.4"/>`, p[0], p[1], figDeep)
		}
	}
	b.WriteString(sTxt(xr(3)+10, ys(73.9)+4, 10, figBad, "start", "600", "confirmée : coupe "+figMinus+"10 %"))
	b.WriteString(sTxt(596, ys(99.4)-10, 10, figGood, "end", "600", "confirmée : hausse +10 %"))
	// -- bottom panel --
	b.WriteString(sTxt(96, 252, 10.5, figMuted, "start", "400", "le revenu : retrait réel servi (k€)"))
	for _, g := range []float64{44, 48, 52, 56} {
		gy := yi(g)
		b.WriteString(line(96, gy, 596, gy, figGrid, 1))
		b.WriteString(mTxt(88, gy+3.5, 10, figMuted, "end", "400", fmt.Sprintf("%.0f", g)))
	}
	// the floor, never approached
	b.WriteString(dashLine(96, yi(44), 596, yi(44), figRule, 1.4, "5 4"))
	b.WriteString(sTxt(592, yi(44)-6, 10, figMuted, "end", "400", "le plancher (44 k€), jamais approché"))
	// the income staircase
	steps := [][2]float64{{1, 54}, {3, 54}, {3, 48.6}, {7, 48.6}, {7, 53.46}, {7.5, 53.46}}
	spx := make([][2]float64, len(steps))
	for i, s := range steps {
		spx[i] = [2]float64{xr(s[0]), yi(s[1])}
	}
	b.WriteString(poly(spx, figDeep, 2.2, ""))
	b.WriteString(mTxt(xr(1)+4, yi(54)-7, 10.5, figDeep, "start", "600", "54,0"))
	b.WriteString(mTxt(xr(5), yi(48.6)+16, 10.5, figDeep, "middle", "600", "48,6 (quatre ans)"))
	b.WriteString(mTxt(xr(7.5), yi(53.46)-7, 10.5, figDeep, "end", "600", "53,5"))
	// shared x axis
	b.WriteString(line(96, 402, 596, 402, figRule, 1))
	for r := 1; r <= 7; r++ {
		b.WriteString(mTxt(xr(float64(r)), 416, 10, figMuted, "middle", "400", fmt.Sprintf("%d", r)))
	}
	b.WriteString(sTxt(346, 434, 10.5, figMuted, "middle", "400", "revues annuelles (valeurs de la table du chapitre)"))
	return svg(640, 448, b.String())
}

// figMcEntreesVsTirages contrasts the two things one can change in a
// Monte-Carlo: the assumptions and the number of draws. Both blocks share one
// ruin axis, so the eye reads the asymmetry directly, half a point of mu
// scatters the dots across the axis while a tenfold N only shortens a whisker.
//
// The three ruin figures are computed with this repository's own engine
// (decumul.Plan over a scenario.ParametricSource, 400 000 paths): 1 M EUR,
// 32 k EUR/yr real (3.2 %), 35 years, no tax, Student-t sigma 11 % df 5, mu
// 4.5/5.0/5.5 % arithmetic real. The whiskers are the 95 % sampling interval
// 1.96*sqrt(p(1-p)/N), the very formula the article's callout gives.
func figMcEntreesVsTirages() string {
	x := func(pct float64) float64 { return 150 + pct/10*(596-150) }
	ci95 := func(pct float64, n float64) float64 {
		p := pct / 100
		return 1.96 * math.Sqrt(p*(1-p)/n) * 100
	}
	var b strings.Builder
	b.WriteString(plateHead("monte-carlo", "Ce qui déplace la ruine : les hypothèses, pas le nombre de tirages"))

	// shared grid split across blocks A and B so no gridline crosses either block header
	for _, g := range []float64{0, 2, 4, 6, 8, 10} {
		gx := x(g)
		b.WriteString(line(gx, 86, gx, 196, figGrid, 1))
		b.WriteString(line(gx, 228, gx, 310, figGrid, 1))
		b.WriteString(mTxt(gx, 326, 10, figMuted, "middle", "400", fmt.Sprintf("%.0f", g)))
	}
	b.WriteString(line(150, 310, 596, 310, figRule, 1))
	b.WriteString(sTxt(373, 346, 11, figMuted, "middle", "400", "probabilité de ruine (%)"))
	// the central estimate spine, split cleanly around block headers
	b.WriteString(dashLine(x(5.93), 86, x(5.93), 196, figMuted, 1, "2 4"))
	b.WriteString(dashLine(x(5.93), 228, x(5.93), 310, figMuted, 1, "2 4"))

	// -- block A: the assumption moves -------------------------------------
	b.WriteString(sTxt(24, 72, 10.5, figSoft, "start", "600", "On bouge μ de ±0,5 point (un écart indétectable dans les données), à N = 10 000"))
	muRows := []struct {
		label string
		ruin  float64
		value string
	}{
		{"μ 4,5 %", 8.66, "8,7 %"},
		{"μ 5,0 %", 5.93, "5,9 %"},
		{"μ 5,5 %", 4.05, "4,1 %"},
	}
	for i, r := range muRows {
		y := 102 + float64(i)*24
		w := ci95(r.ruin, 10000)
		b.WriteString(mTxt(138, y+3.5, 10.5, figSoft, "end", "400", r.label))
		// the 95 % sampling whisker at N = 10 000, drawn to the same scale as block B
		b.WriteString(line(x(r.ruin-w), y, x(r.ruin+w), y, figAccent, 1.4))
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="4.4" fill="%s"/>`, x(r.ruin), y, figDeep)
		b.WriteString(mTxt(x(r.ruin+w)+9, y+3.5, 10.5, figDeep, "start", "600", r.value))
	}
	// the span bracket: how far the assumption alone carries the answer
	b.WriteString(line(x(4.05), 170, x(8.66), 170, figDeep, 1.2))
	b.WriteString(line(x(4.05), 166, x(4.05), 174, figDeep, 1.2))
	b.WriteString(line(x(8.66), 166, x(8.66), 174, figDeep, 1.2))
	b.WriteString(sTxt(x(7.4), 188, 10.5, figDeep, "middle", "600", "×2,1 sur la ruine"))

	// -- block B: the number of draws moves --------------------------------
	b.WriteString(sTxt(24, 216, 10.5, figSoft, "start", "600", "On multiplie N par dix, à hypothèses figées (μ = 5,0 %)"))
	nRows := []struct {
		label string
		n     float64
		value string
	}{
		{"N 1 000", 1000, "±1,5 pt"},
		{"N 4 000", 4000, "±0,7 pt"},
		{"N 10 000", 10000, "±0,5 pt"},
	}
	for i, r := range nRows {
		y := 244 + float64(i)*24
		ci := ci95(5.93, r.n)
		b.WriteString(mTxt(138, y+3.5, 10.5, figSoft, "end", "400", r.label))
		b.WriteString(line(x(5.93-ci), y, x(5.93+ci), y, figBlue, 1.4))
		b.WriteString(line(x(5.93-ci), y-4, x(5.93-ci), y+4, figBlue, 1.4))
		b.WriteString(line(x(5.93+ci), y-4, x(5.93+ci), y+4, figBlue, 1.4))
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="4.4" fill="%s"/>`, x(5.93), y, figBlue)
		b.WriteString(mTxt(x(5.93+ci)+9, y+3.5, 10.5, figBlue, "start", "600", r.value))
	}

	b.WriteString(plateFoot(368, []string{
		"1 M€, 32 k€/an réels (3,2 %), 35 ans, Student-t σ 11 %, df 5. Barres : demi-largeur d'intervalle de confiance à 95 %.",
	}))
	return svg(640, 384, b.String())
}

// mc1966 is the calendar-year real return sequence of a US 60/40 (S&P 500 total
// return, 5-year Treasuries, deflated by CPI-U) starting in 1966, the canonical
// hostile vintage of the withdrawal literature. It is the common ground of the
// withdrawal-rule plates: the same thirty years, one rule at a time, so the
// reader compares lives and not model assumptions. Built from the repository's
// own bundled reference series (pkg/datasets/refdata + the CPI-U snapshot).
//
// The spending series each plate plots come from running decumul.Plan.RunPath
// over exactly this sequence, 1 M EUR of capital, no tax and no cash buffer.

// figCorridor1966 puts three spending rules through that vintage: the fixed
// real withdrawal (flat, then the cliff), the pure percentage (the served
// income copies the market) and Vanguard's bounded corridor (the same
// correction, delivered in glides no steeper than 2.5 % a year).
func figCorridor1966() string {
	fixe := []float64{40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 39.6, 0}
	pct := []float64{40.0, 35.7, 38.0, 37.7, 32.2, 32.1, 33.3, 34.7, 28.3, 21.0, 23.7, 25.6, 22.2, 20.5, 19.4, 20.1, 17.9, 20.9, 22.3, 22.6, 26.5, 29.6, 28.3, 29.1, 32.9, 30.6, 35.5, 35.6, 36.4, 33.7}
	bnd := []float64{40.0, 39.0, 38.0, 37.5, 36.6, 35.7, 34.8, 34.1, 33.3, 32.4, 31.6, 30.8, 30.1, 29.3, 28.6, 27.9, 27.2, 26.5, 25.8, 25.2, 24.6, 23.9, 23.3, 22.8, 23.9, 23.3, 24.5, 25.7, 27.0, 26.3}
	x := func(i int) float64 { return 74 + float64(i)/29*(576-74) }
	y := func(v float64) float64 { return 320 - v/45*(320-74) }
	toPx := func(vs []float64) [][2]float64 {
		out := make([][2]float64, len(vs))
		for i, v := range vs {
			out[i] = [2]float64{x(i), y(v)}
		}
		return out
	}
	var b strings.Builder
	b.WriteString(plateHead("plancher-plafond", "Trois façons de traverser le millésime 1966"))
	for _, g := range []float64{0, 10, 20, 30, 40} {
		b.WriteString(line(74, y(g), 576, y(g), figGrid, 1))
		b.WriteString(mTxt(66, y(g)+3.5, 10, figMuted, "end", "400", fmt.Sprintf("%.0f", g)))
	}
	b.WriteString(sTxt(74, 62, 10.5, figMuted, "start", "400", "revenu réel servi (k€/an), capital de départ 1 M€"))
	b.WriteString(line(74, y(0), 576, y(0), figRule, 1))
	for i, yr := range []int{1966, 1975, 1985, 1995} {
		idx := []int{0, 9, 19, 29}[i]
		b.WriteString(mTxt(x(idx), 338, 10, figMuted, "middle", "400", fmt.Sprintf("%d", yr)))
	}

	b.WriteString(poly(toPx(pct), figBlue, 1.8, ""))
	b.WriteString(poly(toPx(bnd), figAccent, 2.6, ""))
	b.WriteString(poly(toPx(fixe), figMuted, 1.8, "5 4"))
	// the fixed rule's cliff: the portfolio is gone in year 29
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="4.4" fill="%s"/>`, x(29), y(0), figBad)
	b.WriteString(sTxt(x(29)-6, y(0)-9, 10.5, figBad, "end", "600", "ruine"))

	b.WriteString(sTxt(x(4)+6, y(40)-9, 10.5, figMuted, "start", "600", "fixe indexé : 40 k€ jusqu'au mur"))
	b.WriteString(sTxt(x(16), y(17.9)+17, 10.5, figBlue, "middle", "600", "% pur : −55 % au creux"))
	b.WriteString(sTxt(x(11), y(30.8)-10, 10.5, figDeep, "middle", "600", "corridor +5 / −2,5"))
	b.WriteString(mTxt(x(29)+8, y(33.7)+3.5, 10, figBlue, "start", "600", "33,7"))
	b.WriteString(mTxt(x(29)+8, y(26.3)+3.5, 10, figDeep, "start", "600", "26,3"))
	b.WriteString(sTxt(74, 358, 10.5, figMuted, "start", "400",
		"60/40 américain réel (S&amp;P 500, Treasuries 5 ans, déflatés CPI-U), retrait de 4 %, sans fiscalité."))
	return svg(640, 374, b.String())
}

// figGkCascade1966 shows the Guyton-Klinger pathology and its one cure: run
// over the same 1966 vintage, the unfloored rule cuts eight times (0.9^8 =
// -57 %) and parks the household 57 % below its starting income, while the
// portfolio preserves 886 kEUR of its 1 MEUR starting capital. The floored
// variant stops the descent at 78 % and pays for it in capital (313 kEUR),
// which is the honest trade.
func figGkCascade1966() string {
	gk := []float64{43.0, 43.0, 43.0, 43.0, 38.7, 38.7, 38.7, 38.7, 34.8, 31.3, 28.2, 28.2, 25.4, 22.9, 20.6, 20.6, 18.5, 18.5, 18.5, 18.5, 20.4, 22.4, 22.4, 22.4, 24.6, 24.6, 27.1, 27.1, 29.8, 29.8}
	fl := []float64{43.0, 43.0, 43.0, 43.0, 38.7, 38.7, 38.7, 38.7, 34.8, 33.5, 33.5, 33.5, 33.5, 33.5, 33.5, 33.5, 33.5, 33.5, 33.5, 33.5, 33.5, 33.5, 33.5, 33.5, 33.5, 33.5, 33.5, 33.5, 33.5, 33.5}
	x := func(i int) float64 { return 74 + float64(i)/29*(576-74) }
	y := func(v float64) float64 { return 300 - v/48*(300-78) }
	step := func(vs []float64) [][2]float64 { // a spending rule holds its level all year
		var out [][2]float64
		for i, v := range vs {
			out = append(out, [2]float64{x(i), y(v)})
			if i < len(vs)-1 {
				out = append(out, [2]float64{x(i + 1), y(v)})
			}
		}
		return out
	}
	var b strings.Builder
	b.WriteString(plateHead("guyton-klinger", "La cascade de coupes, et ce qu'un plancher change"))
	for _, g := range []float64{0, 10, 20, 30, 40} {
		b.WriteString(line(74, y(g), 576, y(g), figGrid, 1))
		b.WriteString(mTxt(66, y(g)+3.5, 10, figMuted, "end", "400", fmt.Sprintf("%.0f", g)))
	}
	b.WriteString(sTxt(74, 62, 10.5, figMuted, "start", "400", "revenu réel servi (k€/an), taux initial 4,3 % sur 1 M€"))
	b.WriteString(line(74, y(0), 576, y(0), figRule, 1))
	for i, yr := range []int{1966, 1975, 1985, 1995} {
		idx := []int{0, 9, 19, 29}[i]
		b.WriteString(mTxt(x(idx), 318, 10, figMuted, "middle", "400", fmt.Sprintf("%d", yr)))
	}
	// the floor, and the two lives
	b.WriteString(dashLine(74, y(33.5), 576, y(33.5), figGood, 1.2, "5 4"))
	b.WriteString(poly(step(fl), figGood, 2.4, ""))
	b.WriteString(poly(step(gk), figBad, 2.2, ""))
	// mark each cut of the unfloored rule (8 cuts)
	for i := 1; i < len(gk); i++ {
		if gk[i] < gk[i-1]-0.01 {
			fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.2" fill="%s"/>`, x(i), y(gk[i]), figBad)
		}
	}
	b.WriteString(sTxt(x(9)+6, y(33.5)-10, 10.5, figGood, "start", "600", "avec plancher à 78 % : la descente s'arrête à "+figMinus+"22 %"))
	b.WriteString(sTxt(x(17), y(18.5)+18, 10.5, figBad, "middle", "600", "sans plancher : huit coupes, "+figMinus+"57 %"))
	b.WriteString(sTxt(x(0)+2, y(43)-10, 10.5, figMuted, "start", "400", "43 k€ pendant quatre ans"))
	b.WriteString(plateConclusion(344,
		"Le portefeuille, lui, s'en sort : 886 k€ sans plancher, 313 k€ avec. La diète a payé la survie du capital."))
	b.WriteString(plateFoot(362, []string{
		"Millésime 1966, 60/40 américain réel, horizon 30 ans, sans fiscalité ; règles 3 et 4 (corridor ±20 %, ajustements ±10 %).",
		"Règle 3 appliquée sans la clause de suspension des 15 dernières années.",
	}))
	return svg(640, 392, b.String())
}

// figAbw1966 is the ABW parcours over the same 1966 vintage, against the fixed
// real withdrawal: two panels sharing one timeline, wealth above and served
// income below. The point is the pair of properties no other family has at
// once. The capital lands on zero the year the horizon ends, by construction,
// where the fixed rule empties it a year early; and the income never falls off
// a cliff, though it does breathe hard in a bad decade, which is why the
// doctrine adds discounted pensions and a display smoothing on top.
func figAbw1966() string {
	abwW := []float64{1000, 883, 929, 907, 764, 751, 765, 781, 623, 452, 497, 523, 440, 392, 358, 357, 302, 336, 339, 323, 353, 363, 317, 291, 290, 230, 219, 169, 118, 56, 0}
	fixW := []float64{1000, 893, 946, 934, 797, 787, 807, 832, 672, 489, 528, 550, 460, 403, 358, 344, 281, 293, 282, 256, 264, 260, 219, 191, 179, 134, 114, 77, 40, 0, 0}
	abwS := []float64{50.7, 45.7, 49.1, 49.1, 42.4, 42.7, 44.7, 47.0, 38.7, 29.0, 33.0, 36.0, 31.5, 29.3, 28.0, 29.4, 26.3, 31.0, 33.4, 34.2, 40.6, 45.6, 44.1, 45.7, 52.3, 49.0, 57.4, 58.0, 60.0, 56.0}
	fixS := []float64{40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 40, 39.6, 0}
	x := func(i float64) float64 { return 84 + i/30*(574-84) }
	yw := func(v float64) float64 { return 208 - v/1050*(208-72) } // wealth panel, k€
	ys := func(v float64) float64 { return 372 - v/66*(372-256) }  // income panel, k€
	px := func(vs []float64, y func(float64) float64) [][2]float64 {
		out := make([][2]float64, len(vs))
		for i, v := range vs {
			out[i] = [2]float64{x(float64(i)), y(v)}
		}
		return out
	}
	var b strings.Builder
	b.WriteString(plateHead("amortissement (abw)", "Atterrir à zéro le jour prévu, plutôt que s'écraser avant"))

	// -- wealth panel --
	b.WriteString(sTxt(84, 62, 10.5, figMuted, "start", "400", "le capital réel restant (k€)"))
	for _, g := range []float64{0, 500, 1000} {
		b.WriteString(line(84, yw(g), 574, yw(g), figGrid, 1))
		b.WriteString(mTxt(76, yw(g)+3.5, 10, figMuted, "end", "400", fmt.Sprintf("%.0f", g)))
	}
	b.WriteString(poly(px(fixW, yw), figMuted, 1.8, "5 4"))
	b.WriteString(poly(px(abwW, yw), figAccent, 2.4, ""))
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="4.4" fill="%s"/>`, x(29), yw(0), figBad)
	b.WriteString(sTxt(x(28.6), 226, 10.5, figBad, "end", "600", "le fixe s'épuise un an trop tôt"))
	b.WriteString(sTxt(x(12), yw(700), 10.5, figDeep, "start", "600", "ABW : le capital fond exprès, jamais par accident"))

	// -- income panel --
	b.WriteString(sTxt(84, 240, 10.5, figMuted, "start", "400", "le revenu réel servi (k€/an)"))
	for _, g := range []float64{0, 30, 60} {
		b.WriteString(line(84, ys(g), 574, ys(g), figGrid, 1))
		b.WriteString(mTxt(76, ys(g)+3.5, 10, figMuted, "end", "400", fmt.Sprintf("%.0f", g)))
	}
	b.WriteString(poly(px(fixS, ys), figMuted, 1.8, "5 4"))
	b.WriteString(poly(px(abwS, ys), figAccent, 2.4, ""))
	b.WriteString(mTxt(x(0)+7, ys(50.7)-8, 10.5, figDeep, "start", "600", "50,7"))
	b.WriteString(mTxt(x(16), ys(26.3)-9, 10.5, figDeep, "middle", "600", "26,3"))
	b.WriteString(mTxt(x(28)-4, ys(60)-8, 10.5, figDeep, "end", "600", "60,0"))
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.4" fill="%s"/>`, x(29), ys(56.0), figDeep)
	b.WriteString(mTxt(x(29)+7, ys(56.0)+3.5, 10.5, figDeep, "start", "600", "56,0"))
	b.WriteString(sTxt(x(9)+8, ys(9), 10.5, figBad, "start", "600", "1974 : marché à "+figMinus+"22,7 %, rente à "+figMinus+"25 %"))

	// shared timeline
	b.WriteString(line(84, ys(0), 574, ys(0), figRule, 1))
	for i, yr := range []int{1966, 1975, 1985, 1995} {
		idx := []float64{0, 9, 19, 29}[i]
		b.WriteString(mTxt(x(idx), 390, 10, figMuted, "middle", "400", fmt.Sprintf("%d", yr)))
	}
	b.WriteString(plateConclusion(414,
		"Total consommé : 1 260 k€ sous ABW, 1 160 k€ sous fixe. Plus de vie servie, et pas de mur."))
	b.WriteString(plateFoot(432, []string{
		"Millésime 1966, 60/40 américain réel, 1 M€, horizon 30 ans, sans fiscalité.",
		"ABW simplifié : sans pension et à rendement attendu g fixe (3,2 % réel).",
	}))
	return svg(640, 462, b.String())
}

// vpwRate is the inverted-annuity withdrawal rate: the share of capital that,
// paid every year, exhausts it exactly over n remaining years at a real return
// g. It is the whole of VPW (and of ABW, with a g that is re-estimated instead
// of engraved).
func vpwRate(g float64, n int) float64 {
	return g / (1 - math.Pow(1+g, -float64(n)))
}

// vpwRateCont evaluates the smooth inverted-annuity curve for any positive real
// remaining horizon n, avoiding the integer-truncation staircase when sampling
// sub-year ages.
func vpwRateCont(g, n float64) float64 {
	return g / (1 - math.Pow(1+g, -n))
}

// figVpwTable draws the rule from both ends: the rate that climbs with age
// (top), and the life that rate produces at the assumed returns (bottom, a
// flat income and a capital melting on purpose), with a crash showing what
// "the income follows the portfolio" costs, once and for good.
func figVpwTable() string {
	const g = 0.033 // real, the 60/40 the book's table describes
	x := func(age float64) float64 { return 88 + (age-40)/(99-40)*(546-88) }
	yr := func(v float64) float64 { return 216 - v/14*(216-78) }    // rate panel, %
	yk := func(v float64) float64 { return 404 - v/1050*(404-276) } // money panel, k€ (income x10)
	var b strings.Builder
	b.WriteString(plateHead("vpw", "Le pourcentage monte avec l'âge, le capital fond exprès"))

	// -- rate panel --
	b.WriteString(sTxt(88, 64, 10.5, figMuted, "start", "400", "le taux de retrait de la table (% du portefeuille)"))
	for _, gr := range []float64{0, 4, 8, 12} {
		b.WriteString(line(88, yr(gr), 546, yr(gr), figGrid, 1))
		b.WriteString(mTxt(80, yr(gr)+3.5, 10, figMuted, "end", "400", fmt.Sprintf("%.0f", gr)))
	}
	b.WriteString(dashLine(88, yr(g*100), 546, yr(g*100), figMuted, 1, "3 4"))
	b.WriteString(sTxt(x(54), yr(g*100)+15, 10, figMuted, "start", "400", "le rendement supposé, 3,3 % réel : le plancher de la table"))
	// smooth continuous sampling through age 91 (r = 13.0 %); last years run to 100 %
	var curve [][2]float64
	last := 40.0
	for age := 40.0; age <= 91.01; age += 0.5 {
		r := vpwRateCont(g, 100-age) * 100
		curve = append(curve, [2]float64{x(age), yr(r)})
		last = age
	}
	b.WriteString(poly(curve, figAccent, 2.4, ""))
	b.WriteString(sTxt(x(91)-12, yr(13.0)+1, 10, figDeep, "end", "600",
		fmt.Sprintf("à %.0f ans : %.0f %%, puis jusqu'à 100 %%", last, vpwRate(g, int(math.Round(100-last)))*100)))
	// exact table milestones matching vpw.md (40, 65, 75, 85 ans)
	type milestone struct {
		age    int
		dec    int
		dx, dy float64
		anchor string
	}
	for _, ms := range []milestone{
		{40, 2, 7, -9, "start"},
		{65, 1, 0, -10, "middle"},
		{75, 1, -6, -10, "end"},
		{85, 1, -9, -7, "end"},
	} {
		r := vpwRate(g, 100-ms.age) * 100
		px := x(float64(ms.age))
		py := yr(r)
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="4" fill="%s"/>`, px, py, figDeep)
		b.WriteString(mTxt(px+ms.dx, py+ms.dy, 10, figDeep, ms.anchor, "600", frNum(r, ms.dec)+" %"))
	}
	b.WriteString(sTxt(x(42), yr(8.6), 10, figSoft, "start", "400", "vingt-cinq ans de quasi-pourcentage fixe"))

	// -- money panel: the plan the table produces, returns exactly as assumed.
	// Two scales, capital on the left and yearly income on the right (a tenth
	// of it), so the flat income and the melting capital share one picture.
	b.WriteString(sTxt(88, 248, 10.5, figMuted, "start", "400", "la vie que cette table produit, à partir de 40 ans avec 1 M€, si le marché sert les rendements supposés"))
	for _, gr := range []float64{0, 500, 1000} {
		b.WriteString(line(88, yk(gr), 546, yk(gr), figGrid, 1))
		b.WriteString(mTxt(80, yk(gr)+3.5, 10, figMuted, "end", "400", fmt.Sprintf("%.0f", gr)))
		b.WriteString(mTxt(554, yk(gr)+3.5, 10, figMuted, "start", "400", fmt.Sprintf("%.0f", gr/10)))
	}
	b.WriteString(sTxt(80, 265, 9.5, figMuted, "end", "400", "capital (k€)"))
	b.WriteString(sTxt(554, 265, 9.5, figMuted, "start", "400", "revenu (k€/an)"))
	var capital, income [][2]float64
	c := 1000.0
	for age := 40; age <= 99; age++ {
		// The payment is the annuity's, taken at year end (the convention the
		// formula is written in), so the income comes out exactly level and the
		// capital lands exactly on zero.
		w := c * vpwRate(g, 100-age)
		capital = append(capital, [2]float64{x(float64(age)), yk(c)})
		income = append(income, [2]float64{x(float64(age)), yk(w * 10)})
		c = c*(1+g) - w
	}
	capital = append(capital, [2]float64{x(99), yk(0)})
	b.WriteString(poly(capital, figAccent, 2.4, ""))
	b.WriteString(poly(income, figGreen, 2.2, ""))
	flat := vpwRate(g, 60) * 1000 * 10
	lvl := yk(flat * 0.7)
	b.WriteString(line(x(70), yk(flat), x(70), lvl, figGreen, 1.6))
	b.WriteString(dashLine(x(70), lvl, x(99), lvl, figGreen, 1.6, "5 4"))
	b.WriteString(sTxt(x(78), yk(820), 10.5, figDeep, "start", "600", "le capital, consommé jusqu'à zéro"))
	b.WriteString(mTxt(x(41), yk(flat)-9, 10.5, figGreen, "start", "600", "38,5 k€/an, plat"))
	// place crash annotation in the open left space below the flat income line, clear of the capital curve
	b.WriteString(sTxt(x(70)-8, lvl+4, 10, figGreen, "end", "600", "krach de "+figMinus+"30 % à 70 ans :"))
	b.WriteString(mTxt(x(70)-8, lvl+17, 10, figGreen, "end", "600", "27,0 k€/an, sans retour"))
	b.WriteString(line(88, yk(0), 546, yk(0), figRule, 1))
	for _, age := range []float64{40, 50, 65, 75, 85, 99} {
		b.WriteString(mTxt(x(age), 422, 10, figMuted, "middle", "400", fmt.Sprintf("%.0f ans", age)))
	}
	b.WriteString(plateFoot(444, []string{
		"Annuité inversée à g = 3,3 % réel constant (fin d'année), horizon jusqu'à 100 ans.",
	}))
	return svg(640, 460, b.String())
}

// figCorridorBorne is the admissibility test the bounded-corridor rule asks
// for and readers skip: composed year after year, the lower bound is not a
// small number. It draws the three usual bounds against a household floor, and
// puts the 1966 corridor run of figCorridor1966 on the same picture, because
// the textbook "six bad years" is not what a real hostile vintage delivers.
func figCorridorBorne() string {
	x := func(n float64) float64 { return 76 + n/24*(544-76) }
	// Y spans 30..100 % so the -4 % curve (37.5 % at n=24) stays well inside the plot
	y := func(pct float64) float64 { return 316 - (pct-30)/70*(316-80) }
	curve := func(d float64) [][2]float64 {
		var out [][2]float64
		for n := 0.0; n <= 24; n++ {
			out = append(out, [2]float64{x(n), y(100 * math.Pow(1-d, n))})
		}
		return out
	}
	var b strings.Builder
	b.WriteString(plateHead("plancher-plafond", "Le test que personne ne fait : la borne basse, composée"))
	for _, g := range []float64{30, 40, 50, 60, 70, 80, 90, 100} {
		col := figGrid
		if g == 30 {
			col = figRule
		}
		b.WriteString(line(76, y(g), 544, y(g), col, 1))
		b.WriteString(mTxt(68, y(g)+3.5, 10, figMuted, "end", "400", fmt.Sprintf("%.0f", g)))
	}
	b.WriteString(sTxt(76, 64, 10.5, figMuted, "start", "400", "revenu réel, en % du niveau de départ, après n années de baisse consécutive"))
	for _, n := range []float64{0, 6, 12, 18, 24} {
		b.WriteString(mTxt(x(n), 334, 10, figMuted, "middle", "400", fmt.Sprintf("%.0f", n)))
	}
	b.WriteString(sTxt(310, 354, 10.5, figMuted, "middle", "400", "années de baisse consécutive"))

	// the household floor of the article's worked example (41 k€ sur 50 k€)
	b.WriteString(dashLine(76, y(82), 544, y(82), figBad, 1.4, "5 4"))
	b.WriteString(sTxt(544, y(82)-9, 10, figBad, "end", "600", "le plancher : 41 k€ sur 50 k€ (82 %)"))

	bounds := []struct {
		d     float64
		color string
		end   string
	}{
		{0.02, figGreen, figMinus + "2 % / an"},
		{0.025, figAccent, figMinus + "2,5 % / an"},
		{0.04, figBlue, figMinus + "4 % / an"},
	}
	for _, bd := range bounds {
		b.WriteString(poly(curve(bd.d), bd.color, 2.2, ""))
		n := math.Log(0.82) / math.Log(1-bd.d)
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="4" fill="%s"/>`, x(n), y(82), bd.color)
		endPct := 100 * math.Pow(1-bd.d, 24)
		col := bd.color
		if bd.color == figAccent {
			col = figDeep
		}
		b.WriteString(sTxt(552, y(endPct)+3.5, 10, col, "start", "600", bd.end))
	}
	// crossing labels placed cleanly with zero curve collisions
	n4 := math.Log(0.82) / math.Log(0.96)
	n25 := math.Log(0.82) / math.Log(0.975)
	n2 := math.Log(0.82) / math.Log(0.98)
	// blue 4,9 ans: below-left of blue curve
	b.WriteString(mTxt(x(n4)-8, y(82)+16, 10, figBlue, "end", "600", frNum(n4, 1)+" ans"))
	// amber 7,8 ans: cleanly above the green curve with a fine leader down to the amber dot
	b.WriteString(dashLine(x(n25), y(82)-5, x(n25), y(93.5)+4, figAccent, 1, "2 2"))
	b.WriteString(mTxt(x(n25), y(93.5), 10, figDeep, "middle", "600", frNum(n25, 1)+" ans"))
	// green 9,8 ans: cleanly above-right of the green dot
	b.WriteString(mTxt(x(n2)+7, y(82)-9, 10, figGreen, "start", "600", frNum(n2, 1)+" ans"))

	// what the 1966 vintage actually asked of the standard bound
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="4.6" fill="none" stroke="%s" stroke-width="2"/>`, x(23), y(57), figDeep)
	b.WriteString(mTxt(x(23)-8, y(57)+19, 10, figDeep, "end", "600", "1966 (57 %)"))
	b.WriteString(plateConclusion(378,
		"Le millésime 1966 (cercle) a demandé vingt-trois ans de glisse d'affilée, jusqu'à 57 % du revenu de départ."))
	return svg(640, 394, b.String())
}

// figVpwPont draws the VPW worksheet's pension bridge, the piece that makes
// the rule usable before the pensions start. The household sets aside the
// present value of the missing pension years in bonds and spends it as annual
// slices; the percentage applies only to the rest. The payoff is the flat top
// edge: income does not step at 67, it simply changes hands, and the crash
// test bites less because the bridge sleeve holds no equities.
//
// Worked on the article's household (47 years old, 1.6 M EUR, 60/40, pensions
// of 21.6 k EUR/yr at 67, floor 38 k, comfort 52 k) at the table's own
// assumptions: g = 3.3 % real for the percentage, 1.9 % real to discount the
// bridge. PV of twenty years of pension = 356.6 k, so the percentage applies
// to 1 243.4 k at 4.02 % = 50.0 k, and the household lives on 71.6 k.
func figVpwPont() string {
	const (
		bridge = 21.6 // k€/yr, the pension being bridged then paid
		vpwInc = 50.0 // k€/yr, the percentage sleeve at the assumed returns
		gap    = 0.9  // k€, the gap between stacked bands
		washB  = "#DCE3ED"
		washG  = "#DAE9DF"
		washA  = "#F2E5D7"
	)
	x := func(age float64) float64 { return 96 + (age-47)/(95-47)*(556-96) }
	y := func(v float64) float64 { return 300 - v/80*(300-80) }
	band := func(a0, a1, lo, hi float64, fill string) string {
		return fmt.Sprintf(`<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`,
			x(a0), y(hi), x(a1)-x(a0), y(lo)-y(hi), fill)
	}
	var b strings.Builder
	b.WriteString(plateHead("vpw", "Le pont de pension : vingt ans de revenu qui n'existe pas encore"))
	for _, g := range []float64{0, 20, 40, 60} {
		b.WriteString(line(96, y(g), 556, y(g), figGrid, 1))
		b.WriteString(mTxt(88, y(g)+3.5, 10, figMuted, "end", "400", fmt.Sprintf("%.0f", g)))
	}
	b.WriteString(sTxt(96, 62, 10.5, figMuted, "start", "400", "revenu réel servi (k€/an), ménage de 47 ans, 1,6 M€, pensions de 21,6 k€ à 67 ans"))

	// the two lower bands: the bridge, then the pension it was standing in for
	b.WriteString(band(47, 67, 0, bridge, washB))
	b.WriteString(band(67, 95, 0, bridge, washG))
	b.WriteString(line(x(47), y(bridge), x(67), y(bridge), figBlue, 2))
	b.WriteString(line(x(67), y(bridge), x(95), y(bridge), figGreen, 2))
	// the percentage sleeve on top, level at the assumed returns
	b.WriteString(band(47, 95, bridge+gap, bridge+vpwInc, washA))
	b.WriteString(line(x(47), y(bridge+vpwInc), x(95), y(bridge+vpwInc), figAccent, 2.4))

	// the handover guide (drawn behind right-side labels, clear of all text)
	b.WriteString(dashLine(x(67), y(0), x(67), y(74), figMuted, 1, "3 4"))
	b.WriteString(sTxt(x(67), y(76), 10.5, figSoft, "middle", "600", "67 ans : la pension prend le relais"))

	// the loss-tolerance test the doctrine imposes, kept inside the left bridge zone
	b.WriteString(line(x(50), y(56.6), x(60), y(56.6), figBad, 1.8))
	b.WriteString(dashLine(x(55), y(71.6), x(55), y(56.6), figBad, 1.4, "3 3"))
	b.WriteString(sTxt(x(48.5), y(51.0), 10, figBad, "start", "600", "test actions "+figMinus+"50 % : 56,6 k€"))
	b.WriteString(sTxt(x(48.5), y(45.5), 9.5, figBad, "start", "400", "(le pont ne bouge pas)"))

	// band labels positioned cleanly on their respective sides of the 67-yr guide
	b.WriteString(sTxt(x(48.5), y(13), 10.5, figBlue, "start", "600", "le pont : 21,6 k€/an,"))
	b.WriteString(sTxt(x(48.5), y(7.5), 10, figBlue, "start", "400", "prélevés sur 356 k€ d'obligations"))
	b.WriteString(sTxt(x(69.5), y(13), 10.5, figGreen, "start", "600", "la pension, enfin liquidée"))
	b.WriteString(sTxt(x(69.5), y(62), 10, figDeep, "start", "600", "le VPW sur les 1 243 k€ restants :"))
	b.WriteString(mTxt(x(69.5), y(56.5), 10, figDeep, "start", "600", "50,0 k€/an"))
	b.WriteString(mTxt(552, y(bridge+vpwInc)-9, 10.5, figDeep, "end", "600", "71,6 k€/an"))

	// the household's own floor
	b.WriteString(dashLine(96, y(38), 556, y(38), figRule, 1.4, "5 4"))
	b.WriteString(sTxt(x(69.5), y(38)-7, 10, figMuted, "start", "400", "le plancher du ménage, 38 k€"))
	b.WriteString(line(96, y(0), 556, y(0), figRule, 1))
	for _, age := range []float64{47, 57, 67, 77, 87, 95} {
		b.WriteString(mTxt(x(age), 318, 10, figMuted, "middle", "400", fmt.Sprintf("%.0f ans", age)))
	}
	b.WriteString(plateFoot(344, []string{
		"Aux rendements supposés de la table (3,3 % réel pour la part VPW, 1,9 % pour actualiser le pont), sans fiscalité.",
	}))
	return svg(640, 360, b.String())
}
