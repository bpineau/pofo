package firebook

import (
	"fmt"
	"math"
	"strings"
)

// The crisis-and-rebound scorecard of "faux-actifs-defensifs", deliberately
// mirroring "defenses-bulletin" in geometry and tint scale so the two plates
// read as a pair. Where the real defenders split the crisis columns and hold
// up when equities fall, the false defensives turn the 2008 and March 2020
// crash columns solid red, and the income/low-vol styles that survive 2022
// surrender most of the 2023 recovery that repairs drawdowns.
//
// Figures are nominal USD total returns (dividends reinvested, except spot
// Bitcoin) from published benchmark series; the S&P 500 baseline row is also
// verified against the bundled SP500 dataset under frozenAgainstData.

type fauxDefEpisode struct {
	label, from, to string
	sub             [2]string
}

var fauxDefEpisodes = []fauxDefEpisode{
	{"Krach 2008", "2007-12-31", "2008-12-31", [2]string{"panique financière,", "crédit bloqué"}},
	{"Mars 2020", "2020-02-19", "2020-03-23", [2]string{"krach éclair,", "liquidité asséchée"}},
	{"Choc 2022", "2021-12-31", "2022-12-31", [2]string{"inflation et", "hausse des taux"}},
	{"Rebond 2023", "2022-12-31", "2023-12-31", [2]string{"reprise rapide", "qui répare"}},
}

type fauxDefRow struct {
	name string
	has  [4]bool
	vals [4]float64 // nominal USD total return, percent
}

// The seven rows: the equity reference on top, separated by a hairline from
// the six false-defensive candidates reviewed in faux-actifs-defensifs.md.
var fauxDefRows = []fauxDefRow{
	{"Actions S&amp;P 500 (réf.)", [4]bool{true, true, true, true}, [4]float64{-37.0, -33.8, -18.1, 26.3}},
	{"Actions Low Vol", [4]bool{true, true, true, true}, [4]float64{-21.4, -34.5, -4.6, 0.7}},
	{"Hauts dividendes", [4]bool{true, true, true, true}, [4]float64{-31.9, -35.0, -0.4, 6.6}},
	{"Covered calls (BXM)", [4]bool{true, true, true, true}, [4]float64{-28.7, -30.2, -11.4, 11.8}},
	{"High Yield", [4]bool{true, true, true, true}, [4]float64{-26.2, -20.5, -11.2, 13.5}},
	{"Immobilier coté (REITs)", [4]bool{true, true, true, true}, [4]float64{-37.7, -41.9, -24.9, 11.4}},
	{"Bitcoin", [4]bool{false, true, true, true}, [4]float64{0, -33.4, -64.8, 155.4}},
}

// fauxDefCell formats one cell: whole percents on the three crisis columns
// (matching defenses-bulletin and the prose's rounded crash figures) and one
// decimal on the 2023 rebound column so the BXM (+11,8 % vs +26,3 %) and Low
// Vol (+0,7 %) lag stay exact. Three-digit swings stay whole percent.
func fauxDefCell(col int, v float64) string {
	if col == 3 && math.Abs(v) < 100 {
		if v > 0 {
			return "+" + frNum(v, 1) + " %"
		}
		if v < 0 {
			return frMinus(v, 1) + " %"
		}
		return "0,0 %"
	}
	n := math.Round(v)
	switch {
	case n > 0:
		return fmt.Sprintf("+%.0f %%", n)
	case n < 0:
		return fmt.Sprintf("%s%.0f %%", figMinus, -n)
	}
	return "0 %"
}

// fauxDefFill mirrors defensesFill: opaque card ground tinted toward red or
// green, saturating at 40 points so extreme crypto moves do not wash out the
// rest of the scorecard.
func fauxDefFill(v float64) string {
	col := figGreen
	if v < 0 {
		col = figBad
	}
	t := math.Abs(v) / 40
	if t > 1 {
		t = 1
	}
	return mixHex("#fffdf9", col, 0.10+0.48*t)
}

const (
	fauxGridX    = 222.0
	fauxColW     = 100.0
	fauxCellW    = 96.0
	fauxColSplit = 14.0 // extra air before the 2023 rebound column
	fauxRowY     = 130.0
	fauxRowH     = 30.0
	fauxRowG     = 5.0
	fauxRowSplit = 12.0 // extra air below the equity reference band
)

func fauxDefColX(j int) float64 {
	x := fauxGridX + float64(j)*fauxColW
	if j == 3 {
		x += fauxColSplit
	}
	return x
}

func fauxDefRowY(i int) float64 {
	y := fauxRowY + float64(i)*(fauxRowH+fauxRowG)
	if i > 0 {
		y += fauxRowSplit
	}
	return y
}

func fauxDefHatch(x, y float64) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="4" fill="#fffdf9"/>`,
		x, y, fauxCellW, fauxRowH)
	for d := -fauxRowH; d < fauxCellW; d += 9 {
		x0, y0 := x+d, y+fauxRowH
		x1, y1 := x+d+fauxRowH, y
		if x0 < x {
			y0, x0 = y+fauxRowH-(x-x0), x
		}
		if x1 > x+fauxCellW {
			y1, x1 = y+(x1-x-fauxCellW), x+fauxCellW
		}
		b.WriteString(line(x0, y0, x1, y1, figGrid, 1))
	}
	fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="34" height="14" rx="3" fill="#fffdf9"/>`,
		x+fauxCellW/2-17, y+fauxRowH/2-7)
	b.WriteString(sTxt(x+fauxCellW/2, y+fauxRowH/2+3.5, 9, figMuted, "middle", "400", "n.d."))
	return b.String()
}

func figFauxDefensifsBulletin() string {
	var b strings.Builder
	b.WriteString(plateHead("les faux actifs défensifs", "Rouges dans les krachs, bridés dans le rebond"))
	b.WriteString(plateDeck(
		"Rendements totaux nominaux en dollars pendant trois crises et la reprise qui répare les pertes"))

	// Column headers: 3 crises on the left, rebound column separated on the right.
	for j, ep := range fauxDefEpisodes {
		cx := fauxDefColX(j) + fauxCellW/2
		b.WriteString(sTxt(cx, 92, 11.5, figInk, "middle", "600", ep.label))
		b.WriteString(sTxt(cx, 106, 9, figMuted, "middle", "400", ep.sub[0]))
		b.WriteString(sTxt(cx, 117, 9, figMuted, "middle", "400", ep.sub[1]))
	}

	bottom := fauxDefRowY(len(fauxDefRows)-1) + fauxRowH
	// Subtle vertical rule separating the 3 crisis columns from the 2023 rebound.
	vsep := fauxDefColX(2) + fauxCellW + (fauxColSplit+fauxColW-fauxCellW)/2
	b.WriteString(dashLine(vsep, 84, vsep, bottom+2, figRule, 1, "3 3"))

	// Scorecard rows.
	for i, row := range fauxDefRows {
		y := fauxDefRowY(i)
		mid := y + fauxRowH/2
		if i == 0 {
			b.WriteString(sTxt(fauxGridX-14, mid-1, 10.5, figMuted, "end", "400", row.name))
			b.WriteString(sTxt(fauxGridX-14, mid+11, 8.5, figMuted, "end", "400", "référence (MSCI World proche)"))
		} else {
			b.WriteString(sTxt(fauxGridX-14, mid+3.5, 10.5, figSoft, "end", "600", row.name))
		}
		for j := range fauxDefEpisodes {
			x := fauxDefColX(j)
			if !row.has[j] {
				b.WriteString(fauxDefHatch(x, y))
				continue
			}
			fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="4" fill="%s"/>`,
				x, y, fauxCellW, fauxRowH, fauxDefFill(row.vals[j]))
			b.WriteString(mTxt(x+fauxCellW/2, mid+4.5, 12, figInk, "middle", "600",
				fauxDefCell(j, row.vals[j])))
		}
	}

	// Horizontal rule separating the equity reference from the false-defensive candidates.
	hsep := fauxDefRowY(0) + fauxRowH + fauxRowSplit/2
	b.WriteString(line(24, hsep, fauxDefColX(3)+fauxCellW, hsep, figRule, 1))

	// Frame BXM's 2023 rebound cell (+11,8 % vs +26,3 %) to spotlight the upside cap.
	fmt.Fprintf(&b, `<rect class="cap" x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="4" `+
		`fill="none" stroke="%s" stroke-width="2"/>`,
		fauxDefColX(3)-1, fauxDefRowY(3)-1, fauxCellW+2, fauxRowH+2, figDeep)

	b.WriteString(plateConclusion(bottom+26,
		"Aucun ne protège en 2008 ni en mars 2020 ; ceux qui résistent en 2022 cèdent le rebond de 2023."))
	b.WriteString(plateFoot(bottom+48, []string{
		"Rendements totaux nominaux en dollars (dividendes réinvestis, hors bitcoin). " +
			"Cadre : plafond des covered calls (+11,8 % vs +26,3 %).",
		"Fenêtres : 2008, 2022 et 2023 = années civiles ; mars 2020 = 19/02 au 23/03/2020 (pic-creux du S&amp;P 500).",
		"Indices : S&amp;P 500 (MSCI World proche : " + figMinus + "41 %, " + figMinus + "34 %, " + figMinus + "18 %, +24 %), " +
			"S&amp;P 500 Low Volatility, FTSE High Dividend Yield (VYM),",
		"CBOE BuyWrite (BXM), ICE BofA US High Yield, FTSE NAREIT All Equity REITs et Bitcoin (BTC-USD comptant).",
		"Bitcoin né en 2009 (n.d. en 2008) ; " + figMinus + "48 % au creux du 12 mars 2020 ; " +
			figMinus + "65 % puis +155 % le laisse encore sous son sommet de fin 2021.",
	}))
	return svg(660, int(bottom+48+15*5+8), b.String())
}
