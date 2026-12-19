package firebook

import (
	"fmt"
	"strings"
)

// The volatility-drag plate. The article states the drag as a table, one row
// per asset, and a table cannot show that the cost is QUADRATIC: read down the
// column, 10 % of volatility costs half a point and 30 % costs four and a
// half, and the eye registers "more" where the truth is "nine times more".
// Drawn directly as drag = sigma^2 / 2 (percentage points of compounded return
// lost per year), the parabola isolates the volatility cost without inventing a
// hypothetical 7 % arithmetic mean for cash or 2,5 % for 2x daily leverage.
//
// The guard test recomputes every posed point, both arrows, and the article's
// full pedagogical table from dragDrag and dragGeometric.

// dragArith is the pedagogical arithmetic mean the article's table uses in its
// last column to isolate volatility, in percent. The plate itself plots the
// arithmetic-free drag = sigma^2 / 2 directly.
const dragArith = 7.0

// dragGeometric is the compounded return an asset delivers when its
// arithmetic mean is dragArith and its annualized volatility is sigma, both in
// percent: mu - sigma^2 / 2, the drag being the second term.
func dragGeometric(sigma float64) float64 { return dragArith - dragDrag(sigma) }

// dragDrag is the volatility drag itself, in percentage points lost per year.
func dragDrag(sigma float64) float64 { return sigma * sigma / 200 }

// dragAsset is one row of the article's table: a name, the volatility it
// quotes, and explicit label placement around the rising parabola.
type dragAsset struct {
	sigma  float64
	names  []string
	lx, ly float64
	anchor string
	leader bool
}

// The six assets of the article's table, in its order. Global equities and the
// stacked 90/60 share a volatility, which is the comparison the article draws
// its conclusion from, so they share a point and are named together on it.
var dragAssets = []dragAsset{
	{1, []string{"fonds monétaire"}, 94, 260, "start", false},
	{10, []string{"portefeuille 60/40"}, 212, 228, "end", true},
	{15, []string{"actions mondiales", "empilement 90/60"}, 296, 252, "start", false},
	{22, []string{"actions émergentes"}, 394, 205, "start", false},
	{30, []string{"levier ×2 quotidien"}, 506, 120, "start", false},
}

// The two moves the article's prose describes, both of them moves along the
// volatility axis: diversifying walks left and cuts drag, daily leverage walks
// right and pays the square.
const (
	dragDiversifyFrom = 22.0
	dragDiversifyTo   = 10.0
	dragLeverFrom     = 15.0
	dragLeverTo       = 30.0
)

// dragMove is what a move from one volatility to another does to the
// compounded return, in points: positive when the move pays (cuts drag).
func dragMove(from, to float64) float64 { return dragGeometric(to) - dragGeometric(from) }

// dragPtLabel formats a drag value in French points per year.
func dragPtLabel(d float64) string {
	unit := " pt/an"
	if d >= 1.95 {
		unit = " pts/an"
	}
	return frNum(d, 1) + unit
}

// figDragVolatilite draws drag = sigma^2 / 2 as a rising parabola, with the
// article's assets posed on it and the two volatility moves under the axis.
func figDragVolatilite() string {
	const (
		x0, x1     = 76.0, 496.0
		sigMax     = 30.0
		yTop, yBot = 104.0, 290.0
		vLo, vHi   = 0.0, 5.0
		arrowA     = 352.0 // the diversifying move
		arrowB     = 378.0 // the leverage move
	)
	x := func(s float64) float64 { return x0 + s/sigMax*(x1-x0) }
	dragScale := figScale{Min: vLo, Max: vHi, Px0: yBot, Px1: yTop}
	y := dragScale.Map

	var b strings.Builder
	b.WriteString(plateHead("arithmétique et géométrique",
		"Doubler la volatilité quadruple ce qu'elle coûte"))
	b.WriteString(plateDeck(
		"Frein de volatilité (drag = σ² / 2), en points de rendement composé perdus chaque année"))

	// Grid and axes.
	axisTicks(&b, dragScale, []float64{0, 1, 2, 3, 4, 5}, 0, "", x0, x1, false)
	b.WriteString(line(x0, yTop, x0, yBot, figRule, 1))
	b.WriteString(line(x0, yBot, x1, yBot, figRule, 1))
	b.WriteString(sTxt(x0, 92, 10, figMuted, "start", "400",
		"frein de volatilité σ² / 2 (points perdus par an)"))
	for s := 0.0; s <= 30; s += 5 {
		b.WriteString(mTxt(x(s), 308, 10, figMuted, "middle", "400", fmt.Sprintf("%.0f", s)))
	}
	b.WriteString(sTxt(x0, 330, 10.5, figMuted, "start", "400",
		"volatilité annualisée σ (%)  →"))

	// The rising parabola drag = sigma^2 / 2.
	var pts [][2]float64
	for s := 0.0; s <= sigMax+0.01; s += 0.25 {
		pts = append(pts, [2]float64{x(s), y(dragDrag(s))})
	}
	b.WriteString(poly(pts, figAccent, 2.8, ""))

	// The article's assets, each dropped onto the axis and labelled in the open
	// space around the rising parabola.
	for _, a := range dragAssets {
		d := dragDrag(a.sigma)
		cx, cy := x(a.sigma), y(d)
		b.WriteString(line(cx, cy, cx, yBot, figGrid, 1))
		if a.leader {
			b.WriteString(line(cx, cy, cx, a.ly+18, figGrid, 1))
		}
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="4.2" fill="%s"/>`, cx, cy, figDeep)
		ly := a.ly
		for _, n := range a.names {
			b.WriteString(sTxt(a.lx, ly, 10, figSoft, a.anchor, "600", n))
			ly += 13
		}
		b.WriteString(mTxt(a.lx, ly+1, 10.5, figDeep, a.anchor, "600", dragPtLabel(d)))
	}

	// The two moves, under the axis, expressed directly in change of drag.
	arrow := func(y, from, to float64, col string) {
		xa, xb := x(from), x(to)
		b.WriteString(line(xa, y, xb, y, col, 1.8))
		d := 7.0
		if xb < xa {
			d = -7
		}
		fmt.Fprintf(&b, `<path d="M %.1f,%.1f L %.1f,%.1f L %.1f,%.1f Z" fill="%s"/>`,
			xb, y, xb-d, y-4, xb-d, y+4, col)
	}
	arrow(arrowA, dragDiversifyFrom, dragDiversifyTo, figGreen)
	b.WriteString(sTxt(x(dragDiversifyFrom)+10, arrowA+4, 10, figGreen, "start", "600",
		fmt.Sprintf("diversifier : moins de σ, %s pt de drag",
			figMinus+frNum(dragMove(dragDiversifyFrom, dragDiversifyTo), 1))))
	arrow(arrowB, dragLeverFrom, dragLeverTo, figBad)
	b.WriteString(sTxt(x(dragLeverFrom)-10, arrowB+4, 10, figBad, "end", "600",
		fmt.Sprintf("levier ×2 : 2× le σ, +%s pts de drag",
			frNum(-dragMove(dragLeverFrom, dragLeverTo), 1))))

	b.WriteString(plateConclusion(404, fmt.Sprintf(
		"Le drag croît comme le carré de σ : %s point/an à 10 %%, %s points/an à 30 %%, indépendamment de la moyenne.",
		frNum(dragDrag(10), 1), frNum(dragDrag(30), 1))))
	b.WriteString(plateFoot(420, []string{
		"Formule : drag = σ² / 2 (points de croissance composée perdus par an), hors frais de financement et de gestion.",
	}))
	return svg(640, 436, b.String())
}
