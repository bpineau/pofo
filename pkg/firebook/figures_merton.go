package firebook

import (
	"fmt"
	"math"
	"strings"
)

// The lifecycle plate of theorie-du-cycle-de-vie.md: a closed-form
// Bodie-Merton-Samuelson model from age 25 to 85 (FIRE at 47, pension at 67).
// Top panel stacks the three components of total wealth (financial capital,
// discounted implicit pension, discounted human capital). Bottom panel shows
// the equity share of the financial portfolio required to hold a constant 50 %
// Merton risky share of total wealth without leverage (capped at 100 %).
//
// Everything is recomputed from the closed equations below; figures_merton_test.go
// checks every accounting identity and verifies that the equity trough falls
// exactly at retirement age 47.

const (
	mertonAgeStart   = 25
	mertonRetireAge  = 47
	mertonPensionAge = 67
	mertonAgeEnd     = 85
	mertonHorizonAge = 95 // actuarial horizon for the lifetime pension (28 payments, 67..94)

	mertonSafeRate = 0.01  // 1 % real discount rate for human capital and implicit pension
	mertonAccRate  = 0.04  // 4 % real portfolio return during accumulation
	mertonDecRate  = 0.026 // 2,6 % real portfolio return during decumulation

	mertonSalary  = 88.0 // k EUR/yr net labor earnings during ages 25..46
	mertonSpend   = 54.0 // k EUR/yr constant real consumption (Modigliani smoothing)
	mertonPension = 19.0 // k EUR/yr real net pension from age 67 onward
	mertonInitFin = 20.0 // k EUR initial financial capital at age 25
	mertonTarget  = 0.50 // target Merton risky share of total wealth (w*)
)

// mertonPoint holds the lifecycle balance sheet and implied financial equity
// share at one age, all wealth amounts in real k EUR.
type mertonPoint struct {
	Age       int
	Human     float64 // discounted remaining labor earnings (0 from age 47)
	Pension   float64 // discounted accrued implicit pension (peaks at age 67)
	Financial float64 // financial portfolio (peaks at age 47, then decumulates)
	Total     float64 // W_tot = Human + Pension + Financial
	EqShare   float64 // min(1, mertonTarget * Total / Financial)
}

// mertonPVAnnuity returns the present value of n annual payments of annual
// starting immediately (t = 0..n-1) discounted at rate r.
func mertonPVAnnuity(annual float64, n int, r float64) float64 {
	if n <= 0 {
		return 0
	}
	if r == 0 {
		return annual * float64(n)
	}
	return annual * (1 - math.Pow(1+r, float64(-n))) / (1 - math.Pow(1+r, -1))
}

// mertonHumanCapital returns the discounted present value of remaining net
// labor earnings at age (zero once retired at mertonRetireAge).
func mertonHumanCapital(age int) float64 {
	if age >= mertonRetireAge {
		return 0
	}
	return mertonPVAnnuity(mertonSalary, mertonRetireAge-age, mertonSafeRate)
}

// mertonImplicitPension returns the discounted present value of the accrued
// lifetime pension at age: linearly accrued across the working career (25..47),
// compounding toward its peak at liquidation (67), then amortizing over the
// remaining payout years.
func mertonImplicitPension(age int) float64 {
	if age >= mertonHorizonAge {
		return 0
	}
	if age >= mertonPensionAge {
		return mertonPVAnnuity(mertonPension, mertonHorizonAge-age, mertonSafeRate)
	}
	pvAt67 := mertonPVAnnuity(mertonPension, mertonHorizonAge-mertonPensionAge, mertonSafeRate)
	pv := pvAt67 / math.Pow(1+mertonSafeRate, float64(mertonPensionAge-age))
	if age < mertonRetireAge {
		accrued := float64(age-mertonAgeStart) / float64(mertonRetireAge-mertonAgeStart)
		if accrued < 0 {
			accrued = 0
		}
		return accrued * pv
	}
	return pv
}

// mertonProfile computes the full closed-form lifecycle series for ages 25..85.
func mertonProfile() []mertonPoint {
	n := mertonAgeEnd - mertonAgeStart + 1
	pts := make([]mertonPoint, n)
	fin := mertonInitFin
	for i := 0; i < n; i++ {
		age := mertonAgeStart + i
		h := mertonHumanCapital(age)
		p := mertonImplicitPension(age)
		tot := h + p + fin
		w := 1.0
		if fin > 0 {
			w = math.Min(1.0, mertonTarget*tot/fin)
		}
		pts[i] = mertonPoint{
			Age:       age,
			Human:     h,
			Pension:   p,
			Financial: fin,
			Total:     tot,
			EqShare:   w,
		}
		if age < mertonRetireAge {
			fin = fin*(1+mertonAccRate) + (mertonSalary - mertonSpend)
		} else {
			draw := mertonSpend
			if age >= mertonPensionAge {
				draw -= mertonPension
			}
			fin = math.Max(0, fin*(1+mertonDecRate)-draw)
		}
	}
	return pts
}

// figMertonCycleDeVie draws the two-panel lifecycle plate: stacked total wealth
// above and the implied financial equity allocation below.
func figMertonCycleDeVie() string {
	const (
		x0, x1       = 74.0, 642.0
		yTop1, yBot1 = 128.0, 282.0
		yTop2, yBot2 = 336.0, 462.0
	)
	pts := mertonProfile()
	xs := figScale{Min: mertonAgeStart, Max: mertonAgeEnd, Px0: x0, Px1: x1}
	y1 := figScale{Min: 0, Max: 2000, Px0: yBot1, Px1: yTop1}
	y2 := figScale{Min: 0, Max: 100, Px0: yBot2, Px1: yTop2}

	ages := make([]float64, len(pts))
	zero := make([]float64, len(pts))
	finTop := make([]float64, len(pts))
	penTop := make([]float64, len(pts))
	totTop := make([]float64, len(pts))
	eqPts := make([][2]float64, len(pts))
	var pt47, pt67 mertonPoint
	for i, p := range pts {
		ages[i] = float64(p.Age)
		finTop[i] = p.Financial
		penTop[i] = p.Financial + p.Pension
		totTop[i] = p.Total
		eqPts[i] = [2]float64{xs.Map(float64(p.Age)), y2.Map(p.EqShare * 100)}
		if p.Age == mertonRetireAge {
			pt47 = p
		}
		if p.Age == mertonPensionAge {
			pt67 = p
		}
	}
	m1 := func(x, y float64) [2]float64 { return [2]float64{xs.Map(x), y1.Map(y)} }

	// Pre-blended opaque fills for the three wealth layers (no rgba, no opacity).
	fillFin := mixHex("#fffdf9", figAccent, 0.34)
	fillPen := mixHex("#fffdf9", figGreen, 0.34)
	fillHum := mixHex("#fffdf9", figBlue, 0.26)

	var b strings.Builder
	b.WriteString(plateHead("théorie du cycle de vie",
		"Un risque constant sur la richesse totale dessine le glidepath"))
	b.WriteString(plateDeck(
		"modèle fermé de 25 à 85 ans : départ à 47 ans, pension à 67 ans, cible de Merton à 50 % sans levier"))
	legendChips(&b, 74, [][2]string{
		{fillFin, "Capital financier"},
		{fillPen, "Pension implicite actualisée"},
		{fillHum, "Capital humain actualisé"},
	})

	// --- Top panel: stacked total wealth ---
	b.WriteString(sTxt(x0, yTop1-24, 10.5, figInk, "start", "600", "Richesse totale actualisée (k€ réels)"))
	axisTicks(&b, y1, []float64{0, 500, 1000, 1500, 2000}, 0, "", x0, x1, false)

	b.WriteString(fanArea(m1, ages, zero, finTop, fillFin))
	b.WriteString(fanArea(m1, ages, finTop, penTop, fillPen))
	b.WriteString(fanArea(m1, ages, penTop, totTop, fillHum))
	b.WriteString(fanLine(m1, ages, finTop, figDeep, 1.5, ""))
	b.WriteString(fanLine(m1, ages, penTop, figGreen, 1.5, ""))
	// Human-capital upper envelope stops at retirement age 47 so the pension
	// top edge stays green from 47 onward.
	workN := mertonRetireAge - mertonAgeStart + 1
	b.WriteString(fanLine(m1, ages[:workN], totTop[:workN], figBlue, 1.5, ""))

	// Milestone guides on top panel (labels seated cleanly below the panel title).
	x47, x67 := xs.Map(mertonRetireAge), xs.Map(mertonPensionAge)
	b.WriteString(dashLine(x47, yTop1-2, x47, yBot1, figDeep, 1.2, "4 3"))
	b.WriteString(dashLine(x67, yTop1-2, x67, yBot1, figGreen, 1.2, "4 3"))
	b.WriteString(sTxt(x47, yTop1-8, 9.5, figDeep, "middle", "600", "retraite · 47 ans"))
	b.WriteString(sTxt(x67, yTop1-8, 9.5, figGreen, "middle", "600", "pension · 67 ans"))

	// Direct labels inside the three wide regions (clear of both vertical guides).
	b.WriteString(sTxt(xs.Map(31.5), y1.Map(1080), 10, figBlue, "middle", "600", "Capital humain"))
	b.WriteString(sTxt(xs.Map(31.5), y1.Map(910), 9.5, figSoft, "middle", "400", "s'éteint à 47 ans"))
	b.WriteString(sTxt(xs.Map(56.5), y1.Map(500), 10, figDeep, "middle", "600", "Capital financier"))
	b.WriteString(mTxt(xs.Map(56.5), y1.Map(325), 9.5, figDeep, "middle", "600",
		"pic 47 ans : "+frSpace(math.Round(pt47.Financial))+" k€"))
	b.WriteString(sTxt(xs.Map(56.5), y1.Map(1110), 10, figGreen, "middle", "600", "Pension implicite"))
	b.WriteString(mTxt(x67+10, y1.Map(1310), 9.5, figGreen, "start", "600",
		"pic 67 ans : "+frSpace(math.Round(pt67.Pension))+" k€"))
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.4" fill="%s" stroke="#fffdf9" stroke-width="1.2"/>`,
		x67, y1.Map(pt67.Financial+pt67.Pension), figGreen)

	// --- Bottom panel: implied financial equity share (%) ---
	b.WriteString(sTxt(x0, yTop2-14, 10.5, figInk, "start", "600",
		"Part d'actions dans le portefeuille financier (%)"))
	b.WriteString(sTxt(x1, yTop2-14, 9.5, figMuted, "end", "400",
		"pour tenir 50 % d'actions sur la richesse totale"))

	axisTicks(&b, y2, []float64{0, 25, 50, 75, 100}, 0, " %", x0, x1, false)
	axisTicks(&b, xs, []float64{25, 35, 45, 55, 65, 75, 85}, 0, "", yBot2, yBot2, true)
	b.WriteString(sTxt((x0+x1)/2, yBot2+34, 10, figMuted, "middle", "400", "âge (années)"))

	// Constant Merton target reference line (50 %).
	y50 := y2.Map(mertonTarget * 100)
	b.WriteString(dashLine(x0, y50, x1, y50, figMuted, 1.2, "4 3"))
	b.WriteString(sTxt(x0+8, y50+14, 9.5, figMuted, "start", "600",
		"cible de Merton : 50 % de la richesse totale"))

	// Vertical milestone guides continued across bottom panel.
	b.WriteString(dashLine(x47, yTop2, x47, yBot2, figDeep, 1.2, "4 3"))
	b.WriteString(dashLine(x67, yTop2, x67, yBot2, figGreen, 1.2, "4 3"))

	// Equity share curve and key points.
	b.WriteString(poly(eqPts, figDeep, 2.6, ""))
	y47 := y2.Map(pt47.EqShare * 100)
	y67 := y2.Map(pt67.EqShare * 100)
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="4.3" fill="%s" stroke="#fffdf9" stroke-width="1.5"/>`,
		x47, y47, figDeep)
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="4.0" fill="%s" stroke="#fffdf9" stroke-width="1.5"/>`,
		x67, y67, figGreen)

	// Annotations in open space on bottom panel.
	b.WriteString(sTxt(xs.Map(32.5), y2.Map(84), 9.5, figBlue, "middle", "600", "plafond 100 % sans levier"))
	b.WriteString(sTxt(xs.Map(32.5), y2.Map(72), 9.5, figMuted, "middle", "400", "le capital humain sert d'obligation"))

	b.WriteString(sTxt(x47+8, y47-36, 10, figDeep, "start", "600",
		"creux à 47 ans : "+frNum(pt47.EqShare*100, 1)+" %"))
	b.WriteString(sTxt(x47+8, y47-23, 9.5, figMuted, "start", "400", "exposition financière maximale"))

	b.WriteString(mTxt(x67+8, y67+16, 10, figGreen, "start", "600",
		"67 ans : "+frNum(pt67.EqShare*100, 1)+" %"))
	b.WriteString(sTxt(x67+8, y67+29, 9.5, figGreen, "start", "600", "la pension reprend le relais"))

	b.WriteString(plateConclusion(518,
		"Le glidepath ne vient pas de l'âge : il reflète la part changeante du portefeuille dans la richesse totale."))
	b.WriteString(plateFoot(538, []string{
		"Modèle fermé (Bodie-Merton-Samuelson) : épargne 34 k€/an jusqu'à 47 ans, dépenses 54 k€/an, pension 19 k€/an dès 67 ans.",
		"Actualisation prudente à 1 % réel pour le capital humain et la pension (horizon 95 ans) ; portefeuille à 4 % puis 2,6 % réels.",
		"Part d'actions financière = min(100 %, 50 % × W_tot / F) : elle touche son minimum au départ, quand le capital humain tombe à zéro.",
	}))
	return svg(680, 582, b.String())
}
