package firebook

import (
	"fmt"
	"strings"
)

// The diminishing-returns plate of "une-annee-de-plus": one more year of work
// (OMY) shrinks the retirement horizon by one year, saves an extra 30 k EUR
// and compounds the starting 1 M EUR portfolio at 4 % real. On a stretched
// plan (40 k EUR/yr = 4.0 % initial), the first extra years buy a steep drop
// in ruin; on an already sound plan (33 k EUR/yr = 3.3 % initial), the later
// years buy mere decimals of safety while inflating median terminal wealth
// into an involuntary bequest.
//
// Engine-backed via decumul.Plan (Student-t, mu = 5.5 %, sigma = 11 %, df = 5,
// 40 000 paths, seed 7). Frozen here so figures stay pure functions;
// figures_omy_test.go recomputes every entry under frozenAgainstData.

const (
	omyStartCapital = 1_000_000.0
	omyStartYears   = 45
	omySaveAnnual   = 30_000.0
	omyAccumReturn  = 0.04
	omyTightNeed    = 40_000.0
	omyHealthyNeed  = 33_000.0
	omyMu           = 0.055
	omySigma        = 0.11
	omyDf           = 5.0
	omyPaths        = 40_000
	omyWorkers      = 1
	omySeed         = 7
)

type omyPoint struct {
	extra int     // extra working years (+0..+5)
	ruin  float64 // ruin probability, percent
	p50   float64 // median terminal wealth, M EUR
}

// omyCapital returns the real capital at retirement after k extra working
// years, compounding existing wealth at 4 % real and adding 30 k EUR per year.
func omyCapital(k int) float64 {
	c := omyStartCapital
	for i := 0; i < k; i++ {
		c = c*(1+omyAccumReturn) + omySaveAnnual
	}
	return c
}

var omyTight = []omyPoint{
	{0, 20.09, 1.987},
	{1, 14.48, 2.520},
	{2, 10.47, 3.023},
	{3, 7.42, 3.502},
	{4, 5.15, 3.949},
	{5, 3.51, 4.379},
}

var omyHealthy = []omyPoint{
	{0, 8.80, 3.176},
	{1, 6.15, 3.646},
	{2, 4.13, 4.086},
	{3, 2.86, 4.515},
	{4, 2.03, 4.900},
	{5, 1.38, 5.285},
}

func figOmyRendements() string {
	const (
		yTop, yBot = 128.0, 296.0
		lx0, lx1   = 62.0, 296.0
		rx0, rx1   = 398.0, 620.0
	)
	xl := figScale{Min: 0, Max: 5, Px0: lx0, Px1: lx1}
	yl := figScale{Min: 0, Max: 22, Px0: yBot, Px1: yTop}
	xr := figScale{Min: 0, Max: 5, Px0: rx0, Px1: rx1}
	yr := figScale{Min: 0, Max: 6, Px0: yBot, Px1: yTop}

	var b strings.Builder
	b.WriteString(plateHead("l'année de plus (omy)", "Sécurité à rendements décroissants, legs qui enfle"))
	b.WriteString(plateDeck(
		"1 M€ au départ, horizon 45 ans, +30 k€/an épargnés et capital composé à 4 % réel par année en plus"))
	legendChips(&b, 72, [][2]string{
		{figBad, "Plan tendu (40 k€/an · 4,0 % initial)"},
		{figBlue, "Plan déjà sain (33 k€/an · 3,3 % initial)"},
	})

	// --- Left panel: Ruin probability (%) ---
	b.WriteString(sTxt(lx0, 106, 11, figInk, "start", "600", "Probabilité de ruine (%)"))
	b.WriteString(sTxt(lx0, 119, 9.2, figMuted, "start", "400", "ce que chaque année achète en sécurité"))

	// Soft green plateau band below 3 % ruin ("décimales").
	fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`,
		lx0, yl.Map(3), lx1-lx0, yl.Map(0)-yl.Map(3), mixHex("#fffdf9", figGreen, 0.10))
	b.WriteString(sTxt(lx0+6, yl.Map(1.3)+3, 8.5, figGreen, "start", "600", "zone plate (&lt; 3 %)"))

	axisTicks(&b, yl, []float64{0, 5, 10, 15, 20}, 0, " %", lx0, lx1, false)
	b.WriteString(line(lx0, yBot, lx1, yBot, figRule, 1))
	for k := 0; k <= 5; k++ {
		b.WriteString(mTxt(xl.Map(float64(k)), yBot+17, 10, figMuted, "middle", "400", fmt.Sprintf("+%d", k)))
	}
	b.WriteString(sTxt((lx0+lx1)/2, yBot+34, 10, figMuted, "middle", "400", "années de travail en plus"))

	var lTight, lHealthy [][2]float64
	for i := range omyTight {
		lTight = append(lTight, [2]float64{xl.Map(float64(omyTight[i].extra)), yl.Map(omyTight[i].ruin)})
		lHealthy = append(lHealthy, [2]float64{xl.Map(float64(omyHealthy[i].extra)), yl.Map(omyHealthy[i].ruin)})
	}
	b.WriteString(poly(lTight, figBad, 2.5, ""))
	b.WriteString(poly(lHealthy, figBlue, 2.5, ""))
	for i := range omyTight {
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.6" fill="%s"/>`, lTight[i][0], lTight[i][1], figBad)
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.6" fill="%s"/>`, lHealthy[i][0], lHealthy[i][1], figBlue)
	}

	// Direct labels on the left panel.
	firstGain := omyTight[0].ruin - omyTight[1].ruin
	fifthGain := omyHealthy[4].ruin - omyHealthy[5].ruin
	b.WriteString(mTxt(lTight[0][0]+8, lTight[0][1]+3.5, 10, figBad, "start", "600", frNum(omyTight[0].ruin, 1)+" %"))
	b.WriteString(sTxt(lTight[1][0]+9, lTight[1][1]-5, 9, figBad, "start", "600",
		figMinus+frNum(firstGain, 1)+" pts la 1re année"))
	b.WriteString(mTxt(lx1+8, lTight[5][1]+3.5, 10, figBad, "start", "600", frNum(omyTight[5].ruin, 1)+" %"))

	b.WriteString(mTxt(lHealthy[0][0]+6, lHealthy[0][1]-10, 10, figBlue, "start", "600", frNum(omyHealthy[0].ruin, 1)+" %"))
	b.WriteString(mTxt(lx1+8, lHealthy[5][1]+3.5, 10, figBlue, "start", "600", frNum(omyHealthy[5].ruin, 1)+" %"))
	b.WriteString(sTxt(xl.Map(3.55), yl.Map(4.5), 8.5, figBlue, "end", "600",
		figMinus+frNum(fifthGain, 1)+" pt la 5e"))
	b.WriteString(line(xl.Map(3.62), yl.Map(4.3), xl.Map(4.5), yl.Map(1.85), figBlue, 0.9))

	// --- Right panel: Median terminal wealth (M EUR) ---
	b.WriteString(sTxt(rx0, 106, 11, figInk, "start", "600", "Patrimoine médian final (M€)"))
	b.WriteString(sTxt(rx0, 119, 9.2, figMuted, "start", "400", "ce qui finit en legs involontaire"))

	// Shaded excess bequest triangle above the healthy plan's +0 baseline.
	var tri strings.Builder
	yBaseH := yr.Map(omyHealthy[0].p50)
	fmt.Fprintf(&tri, "M %.1f,%.1f", xr.Map(0), yBaseH)
	for _, pt := range omyHealthy {
		fmt.Fprintf(&tri, " L %.1f,%.1f", xr.Map(float64(pt.extra)), yr.Map(pt.p50))
	}
	fmt.Fprintf(&tri, " L %.1f,%.1f Z", xr.Map(5), yBaseH)
	fmt.Fprintf(&b, `<path d="%s" fill="%s"/>`, tri.String(), mixHex("#fffdf9", figBlue, 0.11))

	axisTicks(&b, yr, []float64{0, 1, 2, 3, 4, 5, 6}, 0, " M€", rx0, rx1, false)
	b.WriteString(line(rx0, yBot, rx1, yBot, figRule, 1))
	for k := 0; k <= 5; k++ {
		b.WriteString(mTxt(xr.Map(float64(k)), yBot+17, 10, figMuted, "middle", "400", fmt.Sprintf("+%d", k)))
	}
	b.WriteString(sTxt((rx0+rx1)/2, yBot+34, 10, figMuted, "middle", "400", "années de travail en plus"))

	var rTight, rHealthy [][2]float64
	for i := range omyTight {
		rTight = append(rTight, [2]float64{xr.Map(float64(omyTight[i].extra)), yr.Map(omyTight[i].p50)})
		rHealthy = append(rHealthy, [2]float64{xr.Map(float64(omyHealthy[i].extra)), yr.Map(omyHealthy[i].p50)})
	}
	b.WriteString(poly(rTight, figBad, 2.5, ""))
	b.WriteString(poly(rHealthy, figBlue, 2.5, ""))
	for i := range omyTight {
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.6" fill="%s"/>`, rTight[i][0], rTight[i][1], figBad)
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.6" fill="%s"/>`, rHealthy[i][0], rHealthy[i][1], figBlue)
	}

	// Direct labels on the right panel.
	bequestGain := omyHealthy[5].p50 - omyHealthy[0].p50
	b.WriteString(mTxt(rHealthy[0][0]-2, rHealthy[0][1]-13, 10, figBlue, "start", "600", frNum(omyHealthy[0].p50, 1)+" M€"))
	b.WriteString(mTxt(rx1+8, rHealthy[5][1]+3.5, 10, figBlue, "start", "600", frNum(omyHealthy[5].p50, 1)+" M€"))
	b.WriteString(sTxt(xr.Map(2.4), yr.Map(5.35), 9, figBlue, "middle", "600",
		"+"+frNum(bequestGain, 1)+" M€ de legs sur 5 ans"))
	b.WriteString(line(xr.Map(2.7), yr.Map(5.15), xr.Map(3.0), yr.Map(4.65), figBlue, 0.9))

	b.WriteString(mTxt(rTight[0][0]+8, rTight[0][1]+15, 10, figBad, "start", "600", frNum(omyTight[0].p50, 1)+" M€"))
	b.WriteString(mTxt(rx1+8, rTight[5][1]+3.5, 10, figBad, "start", "600", frNum(omyTight[5].p50, 1)+" M€"))

	b.WriteString(plateConclusion(358,
		fmt.Sprintf("Première année sur plan tendu : %s%s pts de ruine ; cinquième sur plan sain : %s%s pt, pour +%s M€ de legs médian en 5 ans.",
			figMinus, frNum(firstGain, 1), figMinus, frNum(fifthGain, 1), frNum(bequestGain, 1))))
	b.WriteString(plateFoot(378, []string{
		"Moteur pofo (Student-t : μ = 5,5 %, σ = 11 %, df = 5, 40 000 trajectoires, retraits fixes réels, avant impôts).",
		"Chaque année travaillée en plus raccourcit l'horizon d'un an (45 à 40 ans), ajoute 30 k€ d'épargne et compose le capital à +4 % réel.",
	}))
	return svg(680, 410, b.String())
}
