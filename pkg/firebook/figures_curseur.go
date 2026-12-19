package firebook

import (
	"fmt"
	"strings"
)

// The slider plate of the all-weather article. The article recommends a growth
// core plus 30 to 40 % total defensive sleeve against equities, and warns that
// when starting from a 70/30 (already 30 % bonds), adding 20 to 30 % of a
// regime pocket suffices before equities slip below the 50 % allocation plateau
// and the worst-path gain flattens out.
//
// Drawn as two aligned stacked panels sharing one dose axis (with the residual
// equity share shown under each dose), never a dual Y axis: drawdown (points)
// and annualized return (%/yr) have different units and should never pretend to
// cross on one frame.
//
// Both curves are measured on the bundled series over the article's own window
// and frozen here; the guard test rebuilds them, and rebuilds the family's
// control table alongside, so a convention drifting anywhere shows up as the
// four known portfolios missing their published values.

// curseurCore is the growth portfolio the slider starts from: the article's own
// variant A, "un 70/30 classique en obligations intermédiaires".
const (
	curseurCoreEquities = 0.70
	curseurCoreBonds    = 0.30
)

// curseurPocket splits the regime pocket. The article's worked example builds
// it from long duration, gold and linkers (10 / 10 / 5 points out of a hundred);
// no real-dollar linker series is bundled, so the pocket is renormalized over
// the two that are, half and half, and the legend says so. It leaves the
// pocket's inflation cover resting on gold alone, which is thinner than the
// article's three imperfect hedges and is the plate's main caveat.
const (
	curseurPocketGold = 0.50
	curseurPocketLong = 0.50
)

// curseurStep is one dose of the slider: the share of the portfolio moved from
// the growth core into the regime pocket, and what that does to the annualized
// real return and to the deepest real drawdown, both in percent.
type curseurStep struct {
	dose, cagr, drawdown float64
	worst                float64 // the worst calendar year, in percent
	worstYear            int     // and the year it is
}

// The sweep, measured over December 1971 to December 2024 in real terms with a
// December rebalancing, on the same legs and the same engine as the family
// plate of this article (SP500, IEF, TLT, XAUUSD, deflator ^CPI-US).
var curseurSweep = []curseurStep{
	{0, 5.94, -41.7, -26.3, 1974},
	{10, 5.92, -35.6, -22.1, 2022},
	{20, 5.86, -29.3, -22.0, 2022},
	{30, 5.76, -25.7, -21.8, 2022},
	{40, 5.63, -25.4, -21.7, 2022},
}

// The useful dose band on a 70/30 base (56 to 49 % residual equities) and the
// flattening band above it (where equities drop below 50 % and drawdown barely
// improves).
const (
	curseurUsefulLo  = 20.0
	curseurUsefulHi  = 30.0
	curseurPlateauLo = 30.0
	curseurPlateauHi = 40.0
)

// curseurAt reads one step of the sweep.
func curseurAt(dose float64) curseurStep {
	for _, s := range curseurSweep {
		if s.dose == dose {
			return s
		}
	}
	return curseurStep{}
}

// curseurCost is what a dose costs in annualized real return against the naked
// core, in points; curseurBought is the depth of worst path it removes, also in
// points.
func curseurCost(dose float64) float64 {
	return curseurSweep[0].cagr - curseurAt(dose).cagr
}

func curseurBought(dose float64) float64 {
	return curseurAt(dose).drawdown - curseurSweep[0].drawdown
}

// curseurResidualEquities returns the portfolio's remaining equity share at a
// given dose on the 70/30 base, in percent.
func curseurResidualEquities(dose float64) float64 {
	return (1 - dose/100) * curseurCoreEquities * 100
}

// The plate's geometry: two stacked panels sharing one horizontal dose axis,
// each with its own left-hand Y axis in its own unit.
const (
	curX0, curX1     = 84.0, 596.0
	curTop1, curBot1 = 116.0, 216.0 // top panel: worst real drawdown (%)
	curTop2, curBot2 = 256.0, 344.0 // bottom panel: annualized real return (%/yr)
	curDrawLo        = -45.0
	curDrawHi        = -20.0
	curCagrLo        = 5.4
	curCagrHi        = 6.1
	curDoseLo        = 0.0
	curDoseHi        = 40.0
)

func curseurScales() (dose, cagr, draw figScale) {
	return figScale{Min: curDoseLo, Max: curDoseHi, Px0: curX0, Px1: curX1},
		figScale{Min: curCagrLo, Max: curCagrHi, Px0: curBot2, Px1: curTop2},
		figScale{Min: curDrawLo, Max: curDrawHi, Px0: curBot1, Px1: curTop1}
}

func figTousTempsCurseur() string {
	dose, cagr, draw := curseurScales()
	var b strings.Builder
	b.WriteString(plateHead("le curseur tous-temps", "Le plancher s'achète vite, puis le gain plafonne"))
	b.WriteString(plateDeck(
		"Poche de régimes ajoutée sur un 70/30 : pire recul réel (en haut) et rendement réel (en bas)"))

	// Shaded vertical bands across both panels: green for the useful 20-30 %
	// range on a 70/30 base, warm wash for the 30-40 % flattening zone where
	// residual equities slip under 50 %.
	ux0, ux1 := dose.Map(curseurUsefulLo), dose.Map(curseurUsefulHi)
	px0, px1 := dose.Map(curseurPlateauLo), dose.Map(curseurPlateauHi)
	usefulFill := mixHex("#fffdf9", figGreen, 0.10)
	for _, band := range [][2]float64{{curTop1, curBot1}, {curTop2, curBot2}} {
		fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`,
			ux0, band[0], ux1-ux0, band[1]-band[0], usefulFill)
		fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`,
			px0, band[0], px1-px0, band[1]-band[0], figWash)
	}
	b.WriteString(sTxt((ux0+ux1)/2, curTop1-8, 9.5, figGreen, "middle", "600", "zone utile sur un 70/30"))
	b.WriteString(sTxt((px0+px1)/2, curTop1-8, 9.5, figMuted, "middle", "600", "plafonnement (&lt; 50 % act.)"))

	// --- Top panel: worst real drawdown (%)
	b.WriteString(sTxt(24, curTop1-24, 10.5, figBlue, "start", "600", "Pire recul réel (%)"))
	for _, v := range []float64{-45, -40, -35, -30, -25, -20} {
		gy := draw.Map(v)
		col := figGrid
		if v == curDrawLo {
			col = figRule
		}
		b.WriteString(line(curX0, gy, curX1, gy, col, 1))
		b.WriteString(mTxt(curX0-10, gy+3.5, 9.5, figMuted, "end", "400", frMinus(v, 0)+" %"))
	}
	var drawPts [][2]float64
	for _, s := range curseurSweep {
		drawPts = append(drawPts, [2]float64{dose.Map(s.dose), draw.Map(s.drawdown)})
	}
	b.WriteString(poly(drawPts, figBlue, 2.5, ""))
	for i, s := range curseurSweep {
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="4.0" fill="%s"/>`,
			drawPts[i][0], drawPts[i][1], figBlue)
		anchor, dx := "middle", 0.0
		switch i {
		case 0:
			anchor, dx = "start", 7
		case len(curseurSweep) - 1:
			anchor, dx = "end", -7
		}
		b.WriteString(mTxt(drawPts[i][0]+dx, drawPts[i][1]-10, 10, figBlue, anchor, "600",
			frMinus(s.drawdown, 0)+" %"))
	}

	// --- Bottom panel: annualized real return (%/yr)
	b.WriteString(sTxt(24, curTop2-12, 10.5, figDeep, "start", "600", "Rendement réel annualisé (% par an)"))
	axisTicks(&b, cagr, []float64{5.4, 5.6, 5.8, 6.0}, 1, "", curX0, curX1, false)
	b.WriteString(line(curX0, curBot2, curX1, curBot2, figRule, 1))
	var cagrPts [][2]float64
	for _, s := range curseurSweep {
		cagrPts = append(cagrPts, [2]float64{dose.Map(s.dose), cagr.Map(s.cagr)})
	}
	b.WriteString(poly(cagrPts, figDeep, 2.5, ""))
	for i, s := range curseurSweep {
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="4.0" fill="%s"/>`,
			cagrPts[i][0], cagrPts[i][1], figDeep)
		anchor, dx := "middle", 0.0
		switch i {
		case 0:
			anchor, dx = "start", 7
		case len(curseurSweep) - 1:
			anchor, dx = "end", -7
		}
		b.WriteString(mTxt(cagrPts[i][0]+dx, cagrPts[i][1]-10, 10, figDeep, anchor, "600",
			frNum(s.cagr, 2)))
	}

	// Shared horizontal axis: regime sleeve dose, plus residual equity share.
	for _, s := range curseurSweep {
		sx := dose.Map(s.dose)
		b.WriteString(line(sx, curBot2, sx, curBot2+4, figRule, 1))
		b.WriteString(mTxt(sx, curBot2+17, 10, figInk, "middle", "600", fmt.Sprintf("%.0f %%", s.dose)))
		b.WriteString(mTxt(sx, curBot2+30, 9, figMuted, "middle", "400",
			fmt.Sprintf("%.0f %% act.", curseurResidualEquities(s.dose))))
	}
	b.WriteString(sTxt((curX0+curX1)/2, curBot2+46, 9.5, figMuted, "middle", "400",
		"dose de poche de régimes ajoutée au 70/30 (et part d'actions résiduelle)  →"))

	b.WriteString(plateConclusion(414, fmt.Sprintf(
		"Sur un 70/30, 20 à 30 %% de poche retirent %s à %s points de recul pour %s à %s point de rendement.",
		frNum(curseurBought(curseurUsefulLo), 0), frNum(curseurBought(curseurUsefulHi), 0),
		frNum(curseurCost(curseurUsefulLo), 1), frNum(curseurCost(curseurUsefulHi), 1))))
	b.WriteString(plateFoot(436, []string{
		"Cœur : 70 % actions US, 30 % Treasuries 7-10 ans (le 70/30 de l'article). Poche de régimes : 50 % or, 50 % Treasuries 20 ans et +.",
		"Aucune série de linkers réels disponible ici : la poche est renormalisée sur les deux autres (inflation portée par l'or seul).",
		"US, déc. 1971 à déc. 2024, en réel (IPC américain), rééquilibrage chaque décembre, recul maximal de l'indice mensuel réel.",
		"Les 30-40 % de l'article mesurent la défense totale ; sur un 70/30 déjà doté de 30 % d'obligations, 20-30 % de poche suffisent.",
		"De 30 à 40 %, le recul ne gagne que " + frNum(curseurAt(40).drawdown-curseurAt(30).drawdown, 1) +
			" point pour " + frNum(curseurCost(40)-curseurCost(30), 2) +
			" point de rendement perdu, et la part d'actions passe sous 50 %.",
		fmt.Sprintf(
			"Pire année civile : %s %% en %d sans poche ; dès 10 %%, %d prend la place (%s %%) : la poche efface %d, pas %d.",
			frMinus(curseurAt(0).worst, 1), curseurAt(0).worstYear,
			curseurAt(10).worstYear, frMinus(curseurAt(10).worst, 1),
			curseurAt(0).worstYear, curseurAt(40).worstYear),
	}))
	return svg(640, 534, b.String())
}
