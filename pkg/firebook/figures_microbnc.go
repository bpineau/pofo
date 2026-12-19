package firebook

import (
	"fmt"
	"math"
	"strings"
)

// The micro-BNC marginal plate of taxe-puma.md (French-only): a closed-form
// 2026 arithmetic waterfall of the "interrupteur PUMa" showing how 14 600 EUR of
// micro-BNC turnover clears the 0,2 PASS switch (9 636 > 9 612 EUR), cancels
// the CSM to 0 EUR, leaves 13 850 EUR before IR (95 % of gross receipts) at
// 70 000 EUR of capital income, and climbs to 17 100 EUR (117 %) at 120 000 EUR.
//
// Reuses csm() and csmPASS from figures_puma.go so both plates stay locked to
// the exact same 2026 CSS formula.

const (
	microBncAbatt     = 0.34    // 34 % micro-BNC lump-sum allowance
	microBncUrssaf    = 0.256   // 25,6 % URSSAF BNC 2026 (decret n 2025-943)
	microBncCA        = 14600.0 // gross micro-BNC receipts clearing 0,2 PASS
	microBncCapBase   = 70000.0 // single rentier capital income (main waterfall)
	microBncCapHigh   = 120000.0
	microBncSmicH2026 = 12.02 // SMIC horaire 2026
	microBncTrimH     = 150.0 // 150 h SMIC = 1 803 EUR per retirement quarter
)

// microBncResult holds the closed-form 2026 arithmetic for one micro-BNC case.
type microBncResult struct {
	CA          float64
	Retained    float64 // CA * (1 - 0.34)
	URSSAF      float64 // CA * 0.256
	NetActivity float64 // CA - URSSAF
	CSMBefore   float64 // csm(capital, 0)
	CSMAfter    float64 // csm(capital, Retained)
	CSMSaved    float64 // CSMBefore - CSMAfter
	TotalKept   float64 // NetActivity + CSMSaved (before IR)
	KeptPct     float64 // TotalKept / CA * 100
	Quarters    int     // validated retirement quarters (capped at 4)
}

// microBncEval computes the exact 2026 micro-BNC + PUMa switch balance for a
// single person with gross micro-BNC receipts ca and taxable capital income cap.
func microBncEval(ca, cap float64) microBncResult {
	ret := ca * (1 - microBncAbatt)
	urssaf := ca * microBncUrssaf
	net := ca - urssaf
	before := csm(cap, 0)
	after := csm(cap, ret)
	saved := before - after
	kept := net + saved
	q := int(math.Min(4, math.Floor(ret/(microBncTrimH*microBncSmicH2026))))
	return microBncResult{
		CA:          ca,
		Retained:    ret,
		URSSAF:      urssaf,
		NetActivity: net,
		CSMBefore:   before,
		CSMAfter:    after,
		CSMSaved:    saved,
		TotalKept:   kept,
		KeptPct:     kept / ca * 100,
		Quarters:    q,
	}
}

// figMicroBncMarginal draws the 2026 micro-BNC / PUMa waterfall for 70 000 EUR
// of capital income plus the 120 000 EUR high-realization comparison bar.
func figMicroBncMarginal() string {
	const (
		x0, x1     = 76.0, 642.0
		yTop, yBot = 104.0, 278.0
	)
	base := microBncEval(microBncCA, microBncCapBase)
	high := microBncEval(microBncCA, microBncCapHigh)

	ys := figScale{Min: 0, Max: 16500, Px0: yBot, Px1: yTop}

	var b strings.Builder
	b.WriteString(plateHead("interrupteur puma en micro-bnc",
		"14 600 € de recettes, 95 % conservés avant IR (et jusqu'à 117 %)"))
	b.WriteString(plateDeck(
		"personne seule avec 70 000 € de revenus du capital imposables, barèmes URSSAF et PASS 2026 (48 060 €)"))

	// Gridlines in k EUR.
	for _, v := range []float64{0, 5000, 10000, 15000} {
		py := ys.Map(v)
		col := figGrid
		if v == 0 {
			col = figRule
		}
		b.WriteString(line(x0, py, x1, py, col, 1))
		lbl := "0 €"
		if v > 0 {
			lbl = frSpace(v) + " €"
		}
		b.WriteString(mTxt(x0-9, py+3.5, 9.5, figMuted, "end", "400", lbl))
	}

	// Four waterfall columns: centers evenly spaced across x0..x1.
	const colW = 94.0
	centers := [4]float64{150, 288, 426, 564}
	colL := func(i int) float64 { return centers[i] - colW/2 }
	colR := func(i int) float64 { return centers[i] + colW/2 }

	// Step 1: Gross micro-BNC receipts (0 -> 14 600).
	yCA := ys.Map(base.CA)
	b.WriteString(barV(colL(0), colW, yBot, yCA, figBlue))
	b.WriteString(mTxt(centers[0], yCA-8, 10.5, figBlue, "middle", "600",
		"+"+frSpace(math.Round(base.CA))+" €"))
	b.WriteString(sTxt(centers[0], ys.Map(8400), 9.5, "#fffdf9", "middle", "600", "abatt. 34 %"))
	b.WriteString(mTxt(centers[0], ys.Map(6800), 9.5, "#fffdf9", "middle", "600",
		frSpace(math.Round(base.Retained))+" €"))
	b.WriteString(sTxt(centers[0], ys.Map(5300), 9, "#fffdf9", "middle", "400",
		"&gt; 9 612 €"))

	// Connector 1 -> 2 at 14 600 EUR.
	b.WriteString(dashLine(colR(0), yCA, colL(1), yCA, figRule, 1.1, "3 3"))

	// Step 2: URSSAF 2026 contributions (14 600 down to 10 862).
	yNet := ys.Map(base.NetActivity)
	b.WriteString(barV(colL(1), colW, yCA, yNet, figBad))
	b.WriteString(mTxt(centers[1], yCA-8, 10.5, figBad, "middle", "600",
		figMinus+frSpace(math.Round(base.URSSAF))+" €"))
	b.WriteString(sTxt(centers[1], (yCA+yNet)/2+3.5, 9.5, "#fffdf9", "middle", "600", "25,6 %"))

	// Connector 2 -> 3 at 10 862 EUR (net activity floor before PUMa).
	b.WriteString(dashLine(colR(1), yNet, colL(2), yNet, figMuted, 1.2, "3 3"))
	b.WriteString(sTxt(centers[1], yNet+15, 9.5, figSoft, "middle", "600",
		"net d'activité : "+frSpace(math.Round(base.NetActivity))+" €"))

	// Step 3: PUMa CSM avoided (10 862 up to 13 850).
	yKept := ys.Map(base.TotalKept)
	b.WriteString(barV(colL(2), colW, yNet, yKept, figGreen))
	b.WriteString(mTxt(centers[2], yKept-8, 10.5, figGreen, "middle", "600",
		"+"+frSpace(math.Round(base.CSMSaved))+" €"))
	b.WriteString(sTxt(centers[2], (yNet+yKept)/2+3.5, 9.5, "#fffdf9", "middle", "600", "CSM = 0 €"))

	// Connector 3 -> 4 at 13 850 EUR.
	b.WriteString(dashLine(colR(2), yKept, colL(3), yKept, figRule, 1.1, "3 3"))

	// Step 4: Total retained before IR (0 -> 13 850 = 95 % of receipts).
	b.WriteString(barV(colL(3), colW, yBot, yKept, figDeep))
	b.WriteString(mTxt(centers[3], yKept-8, 11, figDeep, "middle", "600",
		frSpace(math.Round(base.TotalKept))+" €"))
	b.WriteString(mTxt(centers[3], ys.Map(8000), 13.5, "#fffdf9", "middle", "600",
		fmt.Sprintf("%.0f %%", math.Round(base.KeptPct))))
	b.WriteString(sTxt(centers[3], ys.Map(6300), 9.5, "#fffdf9", "middle", "400", "des recettes"))

	// X-axis column captions (two crisp horizontal lines under each bar).
	labels := [4][2]string{
		{"Recettes brutes", "micro-BNC"},
		{"Cotisations URSSAF", "25,6 % en 2026"},
		{"Taxe PUMa évitée", "sur 70 000 € de capital"},
		{"Total conservé", "avant IR"},
	}
	for i, l := range labels {
		b.WriteString(sTxt(centers[i], yBot+17, 10, figInk, "middle", "600", l[0]))
		b.WriteString(sTxt(centers[i], yBot+30, 9.5, figMuted, "middle", "400", l[1]))
	}

	// Callout badge: 4 retirement quarters + sequence shield.
	const badgeY, badgeH = 322.0, 28.0
	fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="4" fill="%s"/>`,
		x0, badgeY, x1-x0, badgeH, mixHex("#fffdf9", figGreen, 0.12))
	fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="3.5" height="%.1f" rx="1.5" fill="%s"/>`,
		x0, badgeY, badgeH, figGreen)
	b.WriteString(sTxt(x0+13, badgeY+17.5, 10, figGreen, "start", "600",
		fmt.Sprintf("+ %d trimestres retraite validés", base.Quarters)))
	b.WriteString(sTxt(x0+164, badgeY+17.5, 9.5, figSoft, "start", "400",
		"(9 636 € &gt; 7 212 €) et bouclier de séquence en début de pont"))

	// Secondary comparison bar: 120 000 EUR of capital income (117 % retained).
	const (
		secRuleY = 364.0
		secBarY  = 408.0
		secBarH  = 24.0
		secX0    = 76.0
		secX1    = 520.0
	)
	b.WriteString(line(24, secRuleY, 656, secRuleY, figGrid, 1))
	b.WriteString(sTxt(24, secRuleY+18, 10, figSoft, "start", "600",
		"Grosse année de plus-values (120 000 € de capital) : on conserve plus que les recettes facturées"))

	hs := figScale{Min: 0, Max: 18000, Px0: secX0, Px1: secX1}
	xNet := hs.Map(high.NetActivity)
	xHigh := hs.Map(high.TotalKept)
	xRef := hs.Map(high.CA)

	fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`,
		secX0, secBarY, xNet-secX0, secBarH, mixHex("#fffdf9", figDeep, 0.24))
	b.WriteString(barH(xNet, xHigh, secBarY, secBarH, figGreen))
	b.WriteString(mTxt((secX0+xNet)/2, secBarY+15.5, 9.5, figDeep, "middle", "600",
		"net d'activité : "+frSpace(math.Round(high.NetActivity))+" €"))
	// Label the green PUMa bonus cleanly above the segment so the 100 % CA
	// dashed line slices only the solid fill and never crosses text.
	b.WriteString(mTxt((xNet+xHigh)/2, secBarY-7, 9.5, figGreen, "middle", "600",
		"+"+frSpace(math.Round(high.CSMSaved))+" € PUMa"))

	// 100 % gross turnover marker on the comparison bar.
	b.WriteString(dashLine(xRef, secBarY-2, xRef, secBarY+secBarH+5, figInk, 1.3, "3 2"))
	b.WriteString(mTxt(xRef, secBarY+secBarH+16, 9, figMuted, "middle", "600",
		"14 600 € (100 % du CA)"))

	// Outcome readout at right of the comparison bar.
	b.WriteString(mTxt(xHigh+10, secBarY+11, 11, figGreen, "start", "600",
		frSpace(math.Round(high.TotalKept))+" €"))
	b.WriteString(sTxt(xHigh+10, secBarY+24, 9.5, figGreen, "start", "600",
		fmt.Sprintf("%.0f %% des recettes !", math.Round(high.KeptPct))))

	b.WriteString(plateConclusion(472,
		"Quand on souhaite cette activité, la PUMa évitée rembourse presque (ou dépasse) la cotisation URSSAF."))
	b.WriteString(plateFoot(492, []string{
		"Formule art. D. 380-1 CSS (PASS 2026 = 48 060 €, franchise 24 030 €, seuil 9 612 €) ; micro-BNC : abattement 34 %, URSSAF 25,6 %.",
		"Montants avant IR (la CSM payée aurait été déductible en case 6DD). Trimestres : 150 h de SMIC (1 803 €) par trimestre retenu.",
		"Prudence : ouvrir une activité subie uniquement pour esquiver moins de 3 738 € de CSM coûte plus cher en URSSAF qu'en taxe évitée.",
	}))
	return svg(680, 538, b.String())
}
