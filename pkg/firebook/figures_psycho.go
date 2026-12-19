package firebook

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// The plate of the withdrawal-psychology article: the terminal-wealth
// distribution the article prescribes to chronic under-spenders, drawn for the
// two rates the article names, the one the plan authorises (4 %) and the one
// the under-spender actually takes (3 %).
//
// It is deliberately a DISTRIBUTION, not a history: the vintages are ranked
// from the worst outcome to the best, so the reader looks up where a world
// stands among the others. The article's neighbours draw the same record as a
// history (bengen-millesimes, a scatter over the start year, forty years) or as
// paths (millesimes-1966-1982), which is the opposite reading.
//
// EVERYTHING IS REAL: constant purchasing power, inflation removed, before tax.

// The estate the book's reference household left after thirty years, for every
// complete thirty-year window of the bundled record, in multiples of the
// starting stake. One million euros of capital, Bengen's fixed real withdrawal
// (indexed to inflation, never adjusted), on the bundled real US 60/40
// (S&P 500 total return + 5-year Treasuries, rebalanced every January, deflated
// by CPI-U). Zero means the money ran out.
//
// mourirRicheSpent is the plan's full permission, 40 000 EUR a year (4 %);
// mourirRicheThrift is the chronic under-spender of the article, 30 000 EUR a
// year (3 %). Vintage order, from mourirRicheFirst.
//
// Reproduce with pkg/replay, for spend = 40000 then 30000, and start running
// from 1954 to 1996 (the last complete thirty-year window of the record):
//
//	res, _ := replay.Run(replay.Setup{Start: start, Capital: 1e6, Spend: spend,
//	    Years: 30, Mu: 0.045, Sigma: 0.10, Df: 5, TargetRuin: 0.05, RaiseCap: 1.5})
//	multiple := res.Rules[0].Final / 1e6 // Rules[0] is the fixed rule
//
// figures_psycho_test.go recomputes every value, both medians and all four
// counts, and fails on any drift.
var (
	mourirRicheFirst = 1954
	mourirRicheSpent = []float64{
		1.538, 0.842, 0.619, 0.771, 1.099, 0.575, 0.587, 0.571, 0.268, 0.524, 0.257,
		0.040, 0.000, 0.348, 0.090, 0.099, 0.994, 0.928, 0.635, 0.353, 1.425, 3.454,
		2.556, 2.157, 3.171, 3.106, 3.746, 3.801, 4.639, 3.889, 3.995, 4.191, 3.051,
		2.559, 3.060, 2.750, 2.445, 3.177, 2.445, 1.957, 2.064, 2.682, 1.909,
	}
	mourirRicheThrift = []float64{
		1.988, 1.293, 1.153, 1.367, 1.672, 1.163, 1.262, 1.200, 1.005, 1.264, 1.021,
		0.755, 0.827, 1.298, 1.207, 1.389, 2.351, 2.178, 1.772, 1.328, 2.511, 4.534,
		3.562, 3.187, 4.178, 3.886, 4.559, 4.624, 5.410, 4.652, 4.811, 5.013, 3.807,
		3.298, 3.829, 3.442, 3.210, 3.985, 3.257, 2.572, 2.726, 3.384, 2.637,
	}
)

// mourirRicheMedian is the middle vintage of a series (the sample is odd-sized,
// so the median is a value the record actually produced, not an average of two).
func mourirRicheMedian(vs []float64) float64 {
	s := append([]float64(nil), vs...)
	sort.Float64s(s)
	return s[len(s)/2]
}

// mourirRicheAboveStake counts the vintages that left more than the capital
// they started with: the frontier the plate draws in bold.
func mourirRicheAboveStake(vs []float64) int {
	n := 0
	for _, v := range vs {
		if v > 1 {
			n++
		}
	}
	return n
}

// mourirRicheAtLeast counts the vintages that reached at least the given
// multiple of the starting stake.
func mourirRicheAtLeast(vs []float64, m float64) int {
	n := 0
	for _, v := range vs {
		if v >= m {
			n++
		}
	}
	return n
}

// figMourirRiche ranks every vintage's estate on a log scale, twice: once for
// the household that spends everything the plan allows, once for the one that
// quietly takes a quarter less. The bold line at one times the stake is the
// frontier between leaving something and leaving nothing, and the whole point
// of the plate is that both clouds sit mostly above it.
func figMourirRiche() string {
	const (
		x0, x1     = 76.0, 596.0
		yTop, yBot = 118.0, 392.0
		lo, hi     = 0.03, 6.0 // the log axis, in multiples of the stake
	)
	n := len(mourirRicheSpent)
	x := func(i int) float64 { return x0 + float64(i)/float64(n-1)*(x1-x0) }
	y := func(v float64) float64 {
		f := math.Log10(v/lo) / math.Log10(hi/lo)
		return yBot - f*(yBot-yTop)
	}

	var b strings.Builder
	b.WriteString(plateHead("la distribution du patrimoine terminal",
		"Ce qu'il restait au bout de trente ans, millésime par millésime"))
	b.WriteString(plateDeck(
		"1 M€ de capital, retrait fixe indexé sur l'inflation et jamais ajusté : ce qui restait à l'arrivée, en multiple de la mise"))
	b.WriteString(sTxt(24, 78, 10.5, figMuted, "start", "400",
		fmt.Sprintf("%d départs (%d-%d), 60/40 américain réel, classés du pire au meilleur (échelle logarithmique)", n, mourirRicheFirst, mourirRicheFirst+n-1)))
	legendChips(&b, 92, [][2]string{
		{figAccent, "40 000 € par an (4 %) : tout ce que le plan autorise"},
		{figBlue, "30 000 € par an (3 %) : le sous-dépensier"},
	})
	b.WriteString(sTxt(24, 114, 9.5, figMuted, "start", "400", "échelle logarithmique"))

	// Everything under the starting stake, tinted once.
	fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`,
		x0, y(1), x1-x0, yBot-y(1), figWash)
	for _, g := range []struct {
		v     float64
		label string
	}{{0.05, "0,05x"}, {0.1, "0,1x"}, {0.5, "0,5x"}, {2, "2x"}, {3, "3x"}, {5, "5x"}} {
		gy := y(g.v)
		b.WriteString(line(x0, gy, x1, gy, figGrid, 1))
		b.WriteString(mTxt(x0-8, gy+3.5, 10, figMuted, "end", "400", g.label))
	}

	b.WriteString(line(x0, yBot, x1, yBot, figRule, 1))

	// The frontier: leaving the stake intact, or not.
	b.WriteString(line(x0, y(1), x1, y(1), figDeep, 1.8))
	b.WriteString(mTxt(x0-8, y(1)+3.5, 10.5, figDeep, "end", "600", "1x"))
	b.WriteString(sTxt(x1-4, y(1)+17, 10, figDeep, "end", "400", "sous la mise de départ"))

	// The two ranked clouds. Each series is ranked on its own, so a rank is a
	// place in a distribution, not a vintage shared by both.
	spent := append([]float64(nil), mourirRicheSpent...)
	thrift := append([]float64(nil), mourirRicheThrift...)
	sort.Float64s(spent)
	sort.Float64s(thrift)
	for i, v := range thrift {
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.2" fill="%s"/>`, x(i), y(v), figBlue)
	}
	for i, v := range spent {
		px := x(i)
		if v <= 0 { // the ruined vintage has no place on a log axis
			b.WriteString(line(px-4, yBot-4, px+4, yBot+4, figBad, 1.8))
			b.WriteString(line(px-4, yBot+4, px+4, yBot-4, figBad, 1.8))
			continue
		}
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.2" fill="%s"/>`, px, y(v), figAccent)
	}
	b.WriteString(sTxt(x0+16, yBot+18, 10, figBad, "start", "400",
		"un seul millésime a fini à zéro, celui de 1966"))

	// The median rank, and the two medians it reads off, annotated down in the
	// empty quarter of the panel rather than next to the crowded marks.
	med := n / 2
	mSpent, mThrift := spent[med], thrift[med]
	b.WriteString(dashLine(x(med), y(mSpent)+10, x(med), yBot-54, figMuted, 1, "2 3"))
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="5.4" fill="none" stroke="%s" stroke-width="1.6"/>`,
		x(med), y(mThrift), figBlue)
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="5.4" fill="none" stroke="%s" stroke-width="1.6"/>`,
		x(med), y(mSpent), figAccent)
	b.WriteString(sTxt(x(med)+8, yBot-46, 10, figMuted, "start", "400",
		fmt.Sprintf("la médiane, le %dᵉ rang sur %d", med+1, n)))
	b.WriteString(sTxt(x(med)+8, yBot-28, 10.5, figBlue, "start", "600",
		"sous-dépensier : "+frNum(mThrift, 1)+" fois la mise"))
	b.WriteString(sTxt(x(med)+8, yBot-10, 10.5, figAccent, "start", "600",
		"plan dépensé en entier : "+frNum(mSpent, 1)+" fois la mise"))

	// The counts, which are the sentence the article needs.
	b.WriteString(line(24, 434, 616, 434, figGrid, 1))
	b.WriteString(sTxt(400, 450, 9.5, figMuted, "middle", "400", "finissent au-dessus de la mise"))
	b.WriteString(sTxt(552, 450, 9.5, figMuted, "middle", "400", "à 3 fois la mise ou plus"))
	for _, r := range []struct {
		y         float64
		col, name string
		vs        []float64
	}{
		{472, figAccent, "40 000 € par an", mourirRicheSpent},
		{492, figBlue, "30 000 € par an", mourirRicheThrift},
	} {
		above := mourirRicheAboveStake(r.vs)
		top := mourirRicheAtLeast(r.vs, 3)
		b.WriteString(line(24, r.y-4, 40, r.y-4, r.col, 2.6))
		b.WriteString(sTxt(48, r.y, 10.5, r.col, "start", "600", r.name))
		b.WriteString(mTxt(400, r.y, 10.5, figSoft, "middle", "600", fmt.Sprintf("%d sur %d", above, n)))
		b.WriteString(mTxt(552, r.y, 10.5, figSoft, "middle", "600", fmt.Sprintf("%d sur %d", top, n)))
	}

	// Count the near-zero vintages at 4 % (0 < v <= 0.10x, i.e. 1 to 2.5 years
	// of spending left at year 30): the closing line nuances the binary claim.
	nearZero := 0
	for _, v := range mourirRicheSpent {
		if v > 0 && v <= 0.10 {
			nearZero++
		}
	}
	b.WriteString(plateConclusion(522,
		fmt.Sprintf("À 30 ans, se rationner d'un quart n'évite la ruine qu'une fois sur %d (%d autres rasent zéro sous 0,1x) :", n, nearZero)))
	b.WriteString(plateConclusion(537,
		"dans la grande majorité des autres mondes, cela n'a fait que grossir le legs."))
	b.WriteString(sTxt(24, 556, 10, figMuted, "start", "400",
		"60/40 américain réel (S&amp;P 500, Treasuries 5 ans, déflatés CPI-U), reconstruction du livre ; sans fiscalité."))
	b.WriteString(sTxt(24, 570, 10, figMuted, "start", "400",
		fmt.Sprintf("%d fenêtres de trente ans, largement chevauchantes ; chaque série est classée pour elle-même, rang par rang.", n)))
	return svg(640, 584, b.String())
}
