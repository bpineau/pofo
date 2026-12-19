package firebook

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Figures are inline SVG diagrams generated in Go and themed to the book's
// warm palette, so they need no assets, no network and no build step, and a
// guard test can check that every "::: figure <id>" in an article resolves.
// FigureSVG returns the <svg> for an id, or an empty string for an unknown
// id (the caption still renders). It is exported so alternative frontends
// (a print export, another host app) can reuse the book's plates.

// book palette (mirrors bookCSS)
const (
	figInk    = "#211c16"
	figSoft   = "#4c4438"
	figMuted  = "#877c6d"
	figAccent = "#b4783c"
	figDeep   = "#8a5526"
	figGood   = "#3f8f6f"
	figBad    = "#c0655b"
	figWash   = "#f2ebdd"
	// figRule and every band/area fill below are PRE-BLENDED solid hex, not
	// rgba: crengine (KOReader's EPUB SVG renderer) does not understand
	// rgba and paints any such fill solid black. Each value is the original
	// translucent color composited once onto the figure card background
	// #fffdf9 (bg*(1-a) + color*a per channel), which reads the same on the web
	// card and on near-white EPUB paper. figRule = ink 60,48,34 @ .22.
	figRule = "#D4D0CA"
)

// FigureSVG renders the book plate registered under id as an SVG document,
// or returns "" when no plate has that id.
func FigureSVG(id string) string {
	if f, ok := figures[id]; ok {
		return f()
	}
	return ""
}

// FigureIDs lists the diagrams available (for the guard test).
func FigureIDs() []string {
	ids := make([]string, 0, len(figures))
	for k := range figures {
		ids = append(ids, k)
	}
	sort.Strings(ids)
	return ids
}

var figures = map[string]func() string{
	"bootstrap-blocs":          figBootstrapBlocs,
	"sequence-risk":            figSequenceRisk,
	"scv-ecart-10ans":          figScvEcart10Ans,
	"cape-swr":                 figCapeSWR,
	"retirement-smile":         figSmile,
	"regime-grid":              figRegimeGrid,
	"allocation-plateau":       figAllocationPlateau,
	"withdrawal-frontier":      figWithdrawalFrontier,
	"fan-anatomy":              figFanAnatomy,
	"fan-two-plans":            figFanTwoPlans,
	"bond-tent":                figBondTent,
	"tente-transfert":          figTenteTransfert,
	"tente-matiere":            figTenteMatiere,
	"wr-signal":                figWrSignal,
	"fat-tails":                figFatTails,
	"horizon-flatten":          figHorizonFlatten,
	"vol-drag":                 figVolDrag,
	"franc-decay":              figFrancDecay,
	"flux-relatif-phases":      figFluxRelatifPhases,
	"correl-sign":              figCorrelSign,
	"risques-briques":          figRisquesBriques,
	"buffer-flat":              figBufferFlat,
	"traversees-matelas":       figTraverseesMatelas,
	"cascade-4pct":             figCascade4pct,
	"clavier-leviers":          figClavierLeviers,
	"utilite-ce":               figUtiliteCE,
	"correlation-vol":          figCorrelationVol,
	"primes-echelle":           figPrimesEchelle,
	"longvol-profil":           figLongvolProfil,
	"puts-domines":             figPutsDomines,
	"linkers-echelle":          figLinkersEchelle,
	"carry-courbes":            figCarryCourbes,
	"stacking-expo":            figStackingExpo,
	"duration-choc":            figDurationChoc,
	"duration-vehicules":       figDurationVehicules,
	"obligations-rendements":   figObligationsRendements,
	"obligations-regimes":      figObligationsRegimes,
	"trend-smile":              figTrendSmile,
	"trend-annees":             figTrendAnnees,
	"trend-correlation":        figTrendCorrelation,
	"guardrails-indicateur":    figGuardrailsIndicateur,
	"sinistres-calendrier":     figSinistresCalendrier,
	"echelle-du-cash":          figEchelleDuCash,
	"mc-entrees-vs-tirages":    figMcEntreesVsTirages,
	"or-decennies":             figOrDecennies,
	"millesimes-1966-1982":     figMillesimes1966Vs1982,
	"millesimes-soutenables":   figMillesimesSoutenables,
	"mourir-riche":             figMourirRiche,
	"corridor-1966":            figCorridor1966,
	"gk-cascade-1966":          figGkCascade1966,
	"abw-1966":                 figAbw1966,
	"vpw-table":                figVpwTable,
	"corridor-borne":           figCorridorBorne,
	"coupe-exigee-tenable":     figCoupeExigeeTenable,
	"cout-des-erreurs":         figCoutDesErreurs,
	"vpw-pont":                 figVpwPont,
	"weimar-reel":              figWeimarReel,
	"safemax-pays":             figSafemaxPays,
	"inflation-episode-derive": figInflationEpisodeDerive,
	"actions-rattrapent":       figActionsRattrapent,
	"bengen-falaise":           figBengenFalaise,
	"buckets-allocation":       figBucketsAllocation,
	"bengen-millesimes":        figBengenMillesimes,
	"familles-information":     figFamillesInformation,
	"pourcentage-lissages":     figPourcentageLissages,
	"puma-interrupteur":        figPumaInterrupteur,
	"frictions-enveloppes":     figFrictionsEnveloppes,
	"friction-derive-pmp":      figFrictionDerivePmp,
	"horloges-enveloppes":      figHorlogesEnveloppes,
	"immobilier-net-net":       figImmobilierNetNet,
	"panier-contributions":     figPanierContributions,
	"ecart-compose":            figEcartCompose,
	"borne-geometrique":        figBorneGeometrique,
	"cape-depuis-1881":         figCapeDepuis1881,
	"briques-esperance":        figBriquesEsperance,
	"richesse-totale":          figRichesseTotale,
	"etages-du-plancher":       figEtagesDuPlancher,
	"escalier-recharges":       figEscalierRecharges,
	"escalier-morningstar":     figEscalierMorningstar,
	"hierarchie-attention":     figHierarchieAttention,
	"vpw-test-de-perte":        figVpwTestDePerte,
	"victimes-regimes":         figVictimesRegimes,
	"cape-contracyclique":      figCapeContracyclique,
	"cape-dix-ans":             figCapeDixAns,
	"credits-mortalite":        figCreditsMortalite,
	"vivant-ruine-parti":       figVivantRuineParti,
	"cible-convexite":          figCibleConvexite,
	"cible-cascade":            figCibleCascade,
	"arbre-decision":           figArbreDecision,
	"deux-thermometres":        figDeuxThermometres,
	"tous-temps-echange":       figTousTempsEchange,
	"tous-temps-ecart":         figTousTempsEcart,
	"tous-temps-saisons":       figTousTempsSaisons,
	"replay-marche-1973":       figReplayMarche1973,
	"replay-revenus-1973":      figReplayRevenus1973,
	"replay-marche-1985":       figReplayMarche1985,
	"replay-revenus-1985":      figReplayRevenus1985,
	"replay-marche-2000":       figReplayMarche2000,
	"replay-revenus-2000":      figReplayRevenus2000,
	"triangle-correlations":    figTriangleCorrelations,
	"echelle-passif":           figEchellePassif,
	"linkers-plancher-adosse":  figLinkersPlancherAdosse,
	"or-ab-modeles":            figOrAbModeles,
	"ucits-implantation":       figUcitsImplantation,
	"amortissement-horizon":    figAmortissementHorizon,
	"drag-volatilite":          figDragVolatilite,
	"levier-reset":             figLevierReset,
	"mf-cash-prime-frais":      figMfCashPrimeFrais,
	"stacking-2022":            figStacking2022,
	"retrait-deux-lectures":    figRetraitDeuxLectures,
	"preavis-1966":             figPreavis1966,
	"defenses-bulletin":        figDefensesBulletin,
	"douleur-prime":            figDouleurPrime,
	"panier-mediane-plancher":  figMedianePlancher,
	"tenir-echeance":           figTenirEcheance,
	"tous-temps-curseur":       figTousTempsCurseur,
	"importance-annees":        figImportanceAnnees,
	"trinity-falaise":          figTrinityFalaise,
	"echantillon-croise":       figEchantillonCroise,
	"trois-bruits":             figTroisBruits,
	"voyants-1929-1966":        figVoyants19291966,
	"pipeline-pofo":            figPipelinePofo,
	"faux-defensifs-bulletin":  figFauxDefensifsBulletin,
	"buffer-cycle":             figBufferCycle,
	"omy-rendements":           figOmyRendements,
	"merton-cycle-de-vie":      figMertonCycleDeVie,
	"financement-empile":       figFinancementEmpile,
	"micro-bnc-marginal":       figMicroBncMarginal,
	"retraite-64-vs-67":        figRetraite64Vs67,
}

// --- 5. The equity-allocation plateau: safe rate vs % equities ---
// Real 30-year and 45-year historical SAFEMAX on bundled US equity + bond
// total returns (Jorda-Schularick-Taylor R6 panel, USA 1926-2020, annual
// rebalancing, constant real start-of-year withdrawals, gross of tax).
var (
	allocPlateau30 = [][2]float64{
		{0, 2.42}, {10, 2.92}, {20, 3.32}, {30, 3.47}, {40, 3.58},
		{50, 3.67}, {60, 3.75}, {70, 3.82}, {80, 3.87}, {90, 3.84}, {100, 3.80},
	}
	allocPlateau45 = [][2]float64{
		{0, 1.47}, {10, 1.89}, {20, 2.38}, {30, 2.86}, {40, 3.19},
		{50, 3.30}, {60, 3.40}, {70, 3.49}, {80, 3.56}, {90, 3.55}, {100, 3.52},
	}
)

func figAllocationPlateau() string {
	const (
		x0, x1     = 68.0, 566.0
		yTop, yBot = 96.0, 306.0
	)
	xs := figScale{Min: 0, Max: 100, Px0: x0, Px1: x1}
	ys := figScale{Min: 0, Max: 4.6, Px0: yBot, Px1: yTop}

	mapPts := func(pts [][2]float64) [][2]float64 {
		out := make([][2]float64, len(pts))
		for i, p := range pts {
			out[i] = [2]float64{xs.Map(p[0]), ys.Map(p[1])}
		}
		return out
	}

	var b strings.Builder
	b.WriteString(plateHead("allocation actions / obligations",
		"Un plateau large entre 50 et 80 % d'actions, qui plonge à gauche"))
	b.WriteString(plateDeck(
		"taux de retrait maximal soutenable (%) selon la part d'actions, historique américain réel (1926-2020)"))

	// Shaded 50-80 % equity plateau.
	pl0, pl1 := xs.Map(50), xs.Map(80)
	fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`,
		pl0, yTop, pl1-pl0, yBot-yTop, mixHex("#fffdf9", figGood, 0.09))

	// Gridlines and ticks.
	axisTicks(&b, ys, []float64{0, 1, 2, 3, 4}, 0, " %", x0, x1, false)
	axisTicks(&b, xs, []float64{0, 20, 40, 60, 80, 100}, 0, " %", yBot, yBot, true)
	b.WriteString(sTxt((x0+x1)/2, yBot+36, 10.5, figMuted, "middle", "400", "part d'actions dans le portefeuille"))

	// 4 % reference rule.
	yFour := ys.Map(4.0)
	b.WriteString(dashLine(x0, yFour, x1, yFour, figRule, 1.1, "4 3"))
	b.WriteString(sTxt(x0+6, yFour-5, 10, figMuted, "start", "400", "règle des 4 %"))

	// Plateau header inside the shaded zone, clear of the 3,87 % peak.
	b.WriteString(sTxt((pl0+pl1)/2, yTop+14, 10.5, figGood, "middle", "600", "plateau 50-80 %"))

	// The two historical curves: 45-year underneath, 30-year hero on top.
	px45 := mapPts(allocPlateau45)
	px30 := mapPts(allocPlateau30)
	b.WriteString(smoothStroke(px45, figBlue, 2.2))
	b.WriteString(smoothStroke(px30, figDeep, 2.6))
	for _, p := range px45 {
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="2.8" fill="%s"/>`, p[0], p[1], figBlue)
	}
	for _, p := range px30 {
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.1" fill="%s"/>`, p[0], p[1], figDeep)
	}

	// Direct labels in right gutter, cleanly separated.
	e30 := px30[len(px30)-1]
	e45 := px45[len(px45)-1]
	b.WriteString(sTxt(e30[0]+9, e30[1]-10, 10.5, figDeep, "start", "600", "30 ans"))
	b.WriteString(mTxt(e30[0]+9, e30[1]+3, 10, figDeep, "start", "600", "3,80 %"))
	b.WriteString(sTxt(e45[0]+9, e45[1]+10, 10.5, figBlue, "start", "600", "45 ans"))
	b.WriteString(mTxt(e45[0]+9, e45[1]+23, 10, figBlue, "start", "600", "3,52 %"))

	// Zone annotations placed in clear open space below the curves.
	b.WriteString(sTxt(xs.Map(17), ys.Map(0.95), 10.5, figBad, "middle", "600", "trop peu d'actions"))
	b.WriteString(sTxt(xs.Map(17), ys.Map(0.95)+14, 10, figBad, "middle", "400", "l'érosion l'emporte"))
	b.WriteString(sTxt(xs.Map(94), ys.Map(1.80), 10.5, figSoft, "end", "600", "100 % actions"))
	b.WriteString(sTxt(xs.Map(94), ys.Map(1.80)+14, 10, figMuted, "end", "400", "creux plus violents"))

	b.WriteString(plateConclusion(368,
		"L'erreur grave est d'être sous 50 % d'actions ; dans le plateau, le choix dépend surtout du creux vivable."))
	b.WriteString(plateFoot(388, []string{
		"SAFEMAX réel calculé sur le panel Jordà-Schularick-Taylor R6 (États-Unis, 1926-2020, rééquilibrage annuel, avant impôt).",
		"De 50 à 80 % d'actions, l'écart tient dans ~0,25 point ; à 0 %, le taux chute à 2,42 % (30 ans) et 1,47 % (45 ans).",
	}))
	return svg(680, 422, b.String())
}

// --- 6. The decumulation frontier: ruin vs lived-spending variability ---
// Coordinates grounded in 30-year decumul runs at comparable average real
// spending (~40-44 k EUR/yr on 1 M EUR, mu = 4.8 %, sigma = 12 %, df 5).
func figWithdrawalFrontier() string {
	const (
		x0, x1     = 72.0, 636.0
		yTop, yBot = 96.0, 306.0
	)
	xs := figScale{Min: 0, Max: 35, Px0: x0, Px1: x1}
	ys := figScale{Min: 0, Max: 24, Px0: yBot, Px1: yTop}

	var b strings.Builder
	b.WriteString(plateHead("stratégies de retrait",
		"On ne supprime pas le risque : on choisit sa forme"))
	b.WriteString(plateDeck(
		"frontière de décumulation, à revenu moyen comparable (probabilité de ruine contre variabilité du niveau de vie)"))

	// Subtle grid + axes.
	axisTicks(&b, ys, []float64{0, 5, 10, 15, 20}, 0, " %", x0, x1, false)
	axisTicks(&b, xs, []float64{0, 10, 20, 30}, 0, " %", yBot, yBot, true)
	b.WriteString(line(x0, yTop, x0, yBot, figRule, 1))
	b.WriteString(sTxt(x0+6, yTop-6, 10, figMuted, "start", "400", "probabilité de ruine (%)"))
	b.WriteString(sTxt((x0+x1)/2, yBot+36, 10.5, figMuted, "middle", "400",
		"variabilité du revenu servi (écart-type relatif hors ruine)"))

	// Comparable-spending callout in clear top-right space.
	b.WriteString(sTxt(x1-4, yTop+16, 10.5, figSoft, "end", "600", "À revenu moyen comparable"))
	b.WriteString(sTxt(x1-4, yTop+30, 10, figMuted, "end", "400",
		"une règle qui dépense moins semble meilleure sans l'être"))

	// Pareto frontier arc bowing smoothly toward bottom-left ideal corner.
	arc := [][2]float64{
		{0.5, 19.3}, {5.0, 11.4}, {9.5, 7.6}, {14.0, 5.2}, {19.0, 2.2}, {23.5, 0.7}, {32.0, 0.2},
	}
	apx := make([][2]float64, len(arc))
	for i, p := range arc {
		apx[i] = [2]float64{xs.Map(p[0]), ys.Map(p[1])}
	}
	b.WriteString(fmt.Sprintf(`<path d="%s" fill="none" stroke="%s" stroke-width="1.8" stroke-dasharray="5 4"/>`,
		catmull(apx), figMuted))

	// Ideal corner marker at bottom-left (0 % ruin, 0 % variability).
	ix, iy := xs.Map(0.6), ys.Map(0.8)
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="4.5" fill="#fffdf9" stroke="%s" stroke-width="1.8"/>`,
		ix, iy, figGood)
	b.WriteString(sTxt(ix+10, iy-14, 10.5, figGood, "start", "600", "coin idéal (inatteignable)"))
	b.WriteString(sTxt(ix+10, iy-1, 9.5, figMuted, "start", "400", "ruine nulle et revenu stable"))

	// Named strategies along the frontier, alternating sides so zero overlap.
	type rulePt struct {
		x, y   float64
		name   string
		sub    string
		col    string
		anchor string
		dx, dy float64
	}
	rules := []rulePt{
		{0.5, 19.3, "Bengen (fixe)", "stable, ruine élevée", figBad, "start", 14, -5},
		{9.5, 7.6, "Guardrails", "", figAccent, "start", 10, -8},
		{14.0, 5.2, "Vanguard (corridor)", "", figBlue, "start", 10, -6},
		{19.0, 2.2, "VPW", "", figDeep, "end", -9, 13},
		{23.5, 0.7, "ABW / TPAW", "", figGood, "middle", -14, -20},
		{32.0, 0.2, "Pourcentage fixe", "ruine nulle, revenu variable", figDeep, "end", -6, -24},
	}
	for _, r := range rules {
		px, py := xs.Map(r.x), ys.Map(r.y)
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="4.4" fill="%s" stroke="#fffdf9" stroke-width="1.5"/>`,
			px, py, r.col)
		b.WriteString(sTxt(px+r.dx, py+r.dy, 10.5, r.col, r.anchor, "600", r.name))
		if r.sub != "" {
			b.WriteString(sTxt(px+r.dx, py+r.dy+13, 9.5, figMuted, r.anchor, "400", r.sub))
		}
	}

	b.WriteString(plateConclusion(368,
		"Les règles adaptatives rapprochent le plan du coin idéal en écoutant le portefeuille et l'horizon."))
	b.WriteString(plateFoot(388, []string{
		"Allure calibrée sur 30 ans à revenu réel moyen comparable (simulation pofo, μ = 4,8 %, σ = 12 %, df 5).",
		"Bengen (haut-gauche) fixe le revenu jusqu'à l'épuisement ; le pourcentage fixe (bas-droite) évite la ruine en faisant fluctuer le train de vie.",
	}))
	return svg(680, 422, b.String())
}

// fanArea builds a filled percentile band between lo[] and hi[] (data coords).
func fanArea(m func(x, y float64) [2]float64, xs, lo, hi []float64, fill string) string {
	var sb strings.Builder
	for i := range xs {
		p := m(xs[i], hi[i])
		if i > 0 {
			sb.WriteByte(' ')
		}
		fmt.Fprintf(&sb, "%.1f,%.1f", p[0], p[1])
	}
	for i := len(xs) - 1; i >= 0; i-- {
		p := m(xs[i], lo[i])
		fmt.Fprintf(&sb, " %.1f,%.1f", p[0], p[1])
	}
	return fmt.Sprintf(`<polygon points="%s" fill="%s"/>`, sb.String(), fill)
}

// fanLine maps a per-x data series to a themed polyline.
func fanLine(m func(x, y float64) [2]float64, xs, ys []float64, stroke string, w float64, dash string) string {
	pts := make([][2]float64, len(xs))
	for i := range xs {
		pts[i] = m(xs[i], ys[i])
	}
	return poly(pts, stroke, w, dash)
}

// band fills: warm-accent tints, PRE-BLENDED onto #fffdf9 (see figRule note;
// rgba renders black in crengine). Outer = accent 180,120,60 @ .12, inner
// @ .24; the inner is blended against plain paper (a slight double-blend over
// the outer band, visually negligible) and is drawn AFTER the outer so it
// still reads as the darker core.
const (
	figBandOuter = "#F6EDE2"
	figBandInner = "#EDDDCC"
)

// --- 7. Anatomy of a wealth cone (fan chart) ---
// Frozen percentiles and two actual paths from a 40 000-path decumul run:
// 1 M EUR, 31 k EUR/yr real fixed withdrawal, 45 years, ParametricSource
// (mu = 5.0 %, sigma = 11 %, df 5), seed 42 (ruin 9.5 %). Upper edge capped at
// 6.0x to keep the lower half legible (true p95 reaches 12.6x at year 45).
func figFanAnatomy() string {
	const (
		x0, x1     = 64.0, 536.0
		yTop, yBot = 94.0, 308.0
		yCap       = 6.0
	)
	xs := []float64{0, 5, 10, 15, 20, 25, 30, 35, 40, 45}
	p05 := []float64{1.00, 0.69, 0.58, 0.48, 0.38, 0.28, 0.15, 0.01, 0.00, 0.00}
	p25 := []float64{1.00, 0.92, 0.89, 0.89, 0.89, 0.89, 0.90, 0.91, 0.92, 0.93}
	p50 := []float64{1.00, 1.08, 1.16, 1.26, 1.39, 1.54, 1.72, 1.93, 2.19, 2.51}
	p75 := []float64{1.00, 1.26, 1.48, 1.75, 2.06, 2.44, 2.93, 3.55, 4.28, 5.24}
	p95 := []float64{1.00, 1.57, 2.08, 2.69, 3.46, 4.46, 5.70, 6.00, 6.00, 6.00}
	// Real simulated paths from the same ensemble (idx 4 prosperous, idx 130 ruined).
	good := []float64{1.00, 1.43, 1.28, 1.42, 2.10, 1.55, 1.87, 2.33, 4.35, 4.86}
	bad := []float64{1.00, 1.20, 1.40, 0.97, 0.66, 0.35, 0.22, 0.12, 0.00, 0.00}

	xScale := figScale{Min: 0, Max: 45, Px0: x0, Px1: x1}
	yScale := figScale{Min: 0, Max: yCap, Px0: yBot, Px1: yTop}
	m := func(x, y float64) [2]float64 { return [2]float64{xScale.Map(x), yScale.Map(y)} }

	var b strings.Builder
	b.WriteString(plateHead("lire un fan chart",
		"Une pile de distributions par date, pas un faisceau de chemins"))
	b.WriteString(plateDeck(
		"richesse réelle (× capital de départ) sur 45 ans : 1 M€, 31 k€/an fixes, μ = 5 %, σ = 11 %, df 5"))

	// Gridlines drawn first, then bands, then zero/1x reference rules on top.
	axisTicks(&b, yScale, []float64{0, 1, 2, 3, 4, 5, 6}, 0, "×", x0, x1, false)
	axisTicks(&b, xScale, []float64{0, 10, 20, 30, 40, 45}, 0, "", yBot, yBot, true)
	b.WriteString(sTxt((x0+x1)/2, yBot+36, 10.5, figMuted, "middle", "400", "années de retraite"))

	b.WriteString(fanArea(m, xs, p05, p95, figBandOuter))
	b.WriteString(fanArea(m, xs, p25, p75, figBandInner))

	// Top cap indicator (p95 climbs past 6x to 12.6x).
	b.WriteString(dashLine(x0, yTop, x1, yTop, figMuted, 1, "3 3"))
	b.WriteString(sTxt(x1, yTop-6, 9.5, figMuted, "end", "400", "axe écrêté à 6× (le 95e perc. monte à 12,6×)"))

	// 1x starting capital and 0 ruin frontier.
	yOne := yScale.Map(1.0)
	b.WriteString(line(x0, yOne, x1, yOne, figRule, 1))
	b.WriteString(line(x0, yBot, x1, yBot, figBad, 1.3))
	b.WriteString(sTxt(x0+6, yBot-5, 10, figBad, "start", "600", "ruine (le zéro)"))

	// Percentile edges + median + two real example paths.
	b.WriteString(fanLine(m, xs, p05, figMuted, 1.1, "3 3"))
	b.WriteString(fanLine(m, xs, p75, figMuted, 1.1, ""))
	b.WriteString(fanLine(m, xs, p25, figMuted, 1.1, ""))
	b.WriteString(fanLine(m, xs, good, figGood, 2.0, ""))
	b.WriteString(fanLine(m, xs, bad, figBad, 2.0, ""))
	b.WriteString(fanLine(m, xs, p50, figDeep, 2.6, ""))

	// Highlight the red path starting above median at year 10, with leader into open space above.
	b10 := m(10, 1.40)
	b10Top := yScale.Map(2.45)
	b.WriteString(dashLine(b10[0], b10Top+5, b10[0], b10[1]-4, figBad, 1, "2 2"))
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.4" fill="%s"/>`, b10[0], b10[1], figBad)
	b.WriteString(sTxt(b10[0], b10Top, 9.5, figBad, "middle", "600", "parti au-dessus de la médiane"))
	// Red ruin dot at year 40.
	b40 := m(40, 0.0)
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.8" fill="%s"/>`, b40[0], b40[1], figBad)

	// Interior band labels in wide open space (completely clear of sample paths).
	b.WriteString(sTxt(xScale.Map(25), yScale.Map(3.60), 10, figMuted, "middle", "600", "bande 5-95 %"))
	b.WriteString(sTxt(xScale.Map(41), yScale.Map(3.15), 10, figSoft, "middle", "600", "25-75 %"))

	// Right-gutter direct labels (spaced vertically to guarantee zero overlap).
	lx := x1 + 9
	b.WriteString(sTxt(lx, yScale.Map(5.24)+2, 10, figMuted, "start", "600", "75e perc. (5,2×)"))
	b.WriteString(sTxt(lx, yScale.Map(4.86)+10, 10.5, figGood, "start", "600", "chemin prospère"))
	b.WriteString(sTxt(lx, yScale.Map(2.51)+4, 10.5, figDeep, "start", "600", "médiane (2,5×)"))
	b.WriteString(sTxt(lx, yScale.Map(0.93)+4, 10, figMuted, "start", "600", "25e perc. (0,9×)"))
	b.WriteString(sTxt(lx, yBot+4, 10.5, figBad, "start", "600", "finit ruiné"))

	b.WriteString(plateConclusion(368,
		"La composition étire le haut du cône bien plus vite que le bas : la médiane n'est ni la moyenne ni un chemin."))
	b.WriteString(plateFoot(388, []string{
		"Simulation pofo (40 000 tirages Student-t df 5, ruine 9,5 %). Bandes 25-75 % (foncé) et 5-95 % (clair).",
		"Les deux courbes colorées sont des trajectoires individuelles de l'ensemble : elles traversent les bandes en zigzag.",
	}))
	return svg(680, 422, b.String())
}

// --- 8. Two cones: the first decade decides (defended vs tight plan) ---
// Frozen percentiles from two 40 000-path decumul runs over 45 years on the
// same return source (mu = 4.8 %, sigma = 11 %, df 5, seed 7).
func figFanTwoPlans() string {
	const (
		yTop, yBot = 104.0, 306.0
		yCap       = 5.5
	)
	xs := []float64{0, 5, 10, 15, 20, 25, 30, 35, 40, 45}
	// Defended plan: 33 k/yr, flex -10 %, 2y buffer, early income + pension (ruin 3.6 %).
	dp05 := []float64{1.00, 0.72, 0.62, 0.52, 0.45, 0.39, 0.34, 0.28, 0.21, 0.13}
	dp25 := []float64{1.00, 0.92, 0.91, 0.90, 0.91, 0.95, 1.01, 1.08, 1.16, 1.25}
	dp50 := []float64{1.00, 1.07, 1.15, 1.22, 1.33, 1.50, 1.69, 1.93, 2.23, 2.60}
	dp75 := []float64{1.00, 1.24, 1.44, 1.64, 1.92, 2.26, 2.72, 3.28, 3.99, 4.83}
	dp95 := []float64{1.00, 1.53, 1.98, 2.50, 3.18, 4.07, 5.22, 5.50, 5.50, 5.50}
	// Tight plan: 42 k/yr rigid, no margins (ruin 35.3 %).
	tp05 := []float64{1.00, 0.63, 0.46, 0.29, 0.10, 0.00, 0.00, 0.00, 0.00, 0.00}
	tp25 := []float64{1.00, 0.84, 0.75, 0.65, 0.53, 0.40, 0.24, 0.05, 0.00, 0.00}
	tp50 := []float64{1.00, 1.00, 1.00, 0.98, 0.95, 0.93, 0.88, 0.83, 0.77, 0.69}
	tp75 := []float64{1.00, 1.17, 1.29, 1.40, 1.52, 1.66, 1.83, 2.04, 2.29, 2.57}
	tp95 := []float64{1.00, 1.48, 1.83, 2.25, 2.76, 3.39, 4.20, 5.15, 5.50, 5.50}

	yScale := figScale{Min: 0, Max: yCap, Px0: yBot, Px1: yTop}

	drawPanel := func(px0, px1 float64, showYTicks bool,
		p05, p25, p50, p75, p95 []float64,
		edgeCol, title, ruinLabel, medNote, bottomNote string, ruinAt float64) string {
		xScale := figScale{Min: 0, Max: 45, Px0: px0, Px1: px1}
		m := func(x, y float64) [2]float64 { return [2]float64{xScale.Map(x), yScale.Map(y)} }
		var b strings.Builder

		// Panel heading.
		b.WriteString(sTxt(px0, 90, 11.5, edgeCol, "start", "600", title))
		b.WriteString(mTxt(px1, 90, 10, figMuted, "end", "600", ruinLabel))

		// Subtle first-decade highlight band (the fragile window).
		fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`,
			px0, yTop, xScale.Map(10)-px0, yBot-yTop, mixHex("#fffdf9", figAccent, 0.07))

		// Gridlines.
		for _, g := range []float64{0, 1, 2, 3, 4, 5} {
			gy := yScale.Map(g)
			col := figGrid
			if g == 0 || g == 1 {
				col = figRule
			}
			b.WriteString(line(px0, gy, px1, gy, col, 1))
			if showYTicks {
				b.WriteString(mTxt(px0-8, gy+3.5, 10, figMuted, "end", "400", fmt.Sprintf("%.0f×", g)))
			}
		}

		// Bands and curves.
		b.WriteString(fanArea(m, xs, p05, p95, figBandOuter))
		b.WriteString(fanArea(m, xs, p25, p75, figBandInner))
		b.WriteString(dashLine(px0, yTop, px1, yTop, figMuted, 1, "3 3"))
		b.WriteString(line(px0, yScale.Map(1), px1, yScale.Map(1), figRule, 1))
		b.WriteString(line(px0, yBot, px1, yBot, figRule, 1))
		b.WriteString(fanLine(m, xs, p50, figDeep, 2.1, ""))
		b.WriteString(fanLine(m, xs, p05, edgeCol, 2.5, ""))

		// Direct labels inside clear zones.
		b.WriteString(sTxt(px0+4, yTop+13, 9.5, figMuted, "start", "400", "1re décennie"))
		b.WriteString(sTxt(px1-4, yScale.Map(p50[len(p50)-1])-7, 10, figDeep, "end", "600", medNote))
		if ruinAt > 0 {
			rx := xScale.Map(ruinAt)
			fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.8" fill="%s"/>`, rx, yBot, edgeCol)
			b.WriteString(sTxt(px1-4, yBot-8, 10, edgeCol, "end", "600", bottomNote))
		} else {
			b.WriteString(sTxt(px1-4, yScale.Map(0.65), 10, edgeCol, "end", "600", bottomNote))
		}

		// X ticks.
		axisTicks(&b, xScale, []float64{0, 15, 30, 45}, 0, "", yBot, yBot, true)
		return b.String()
	}

	var b strings.Builder
	b.WriteString(plateHead("lire un fan chart",
		"Le bas du cône, dans les dix premières années, décide"))
	b.WriteString(plateDeck(
		"richesse réelle (× capital de départ) sur 45 ans, même marché (μ = 4,8 %, σ = 11 %, df 5, axe écrêté à 5,5×)"))

	b.WriteString(drawPanel(58, 326, true, dp05, dp25, dp50, dp75, dp95,
		figGood, "Plan défendu", "ruine 3,6 %", "médiane 2,6×", "5e perc. &gt; 0", 0))
	b.WriteString(drawPanel(374, 642, false, tp05, tp25, tp50, tp75, tp95,
		figBad, "Plan tendu (sans marges)", "ruine 35,3 %", "médiane 0,7×", "5e perc. à zéro (an 25)", 25))

	b.WriteString(sTxt(350, yBot+36, 10.5, figMuted, "middle", "400", "années de retraite"))
	b.WriteString(plateConclusion(368,
		"Sur la première décennie, la pente du 5e percentile mesure directement votre exposition au risque de séquence."))
	b.WriteString(plateFoot(388, []string{
		"Simulation pofo (40 000 tirages, 1 M€). Plan défendu : 33 k€/an, coupe −10 %, matelas 2 ans, revenus d'appoint puis pension.",
		"Plan tendu : 42 k€/an rigides, sans marges. Bandes 25-75 % (foncé) et 5-95 % (clair) ; la ligne colorée trace le 5e percentile.",
	}))
	return svg(680, 422, b.String())
}

// figSerif mirrors the book's display font (handler.go --serif), so a figure
// title reads as part of the editorial object rather than a system chart.
const figSerif = `Georgia,'Iowan Old Style',Palatino,'Times New Roman',serif`

func titleTxt(x, y float64, s string) string {
	return fmt.Sprintf(`<text x="%.1f" y="%.1f" font-size="14" fill="%s" text-anchor="middle" font-weight="600" font-family="%s">%s</text>`, x, y, figInk, figSerif, s)
}

// catmull turns a point list into a smooth SVG path (Catmull-Rom -> Bézier):
// curves, not straight segments, are what separate a real chart from a sketch.
func catmull(pts [][2]float64) string {
	if len(pts) < 2 {
		return ""
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "M %.1f,%.1f", pts[0][0], pts[0][1])
	n := len(pts)
	for i := 0; i < n-1; i++ {
		p0, p1, p2, p3 := pts[max(0, i-1)], pts[i], pts[i+1], pts[min(n-1, i+2)]
		c1x, c1y := p1[0]+(p2[0]-p0[0])/6, p1[1]+(p2[1]-p0[1])/6
		c2x, c2y := p2[0]-(p3[0]-p1[0])/6, p2[1]-(p3[1]-p1[1])/6
		fmt.Fprintf(&sb, " C %.1f,%.1f %.1f,%.1f %.1f,%.1f", c1x, c1y, c2x, c2y, p2[0], p2[1])
	}
	return sb.String()
}

func smoothStroke(pts [][2]float64, stroke string, w float64) string {
	return fmt.Sprintf(`<path d="%s" fill="none" stroke="%s" stroke-width="%.1f" stroke-linecap="round" stroke-linejoin="round"/>`, catmull(pts), stroke, w)
}

func smoothAreaBelow(pts [][2]float64, baseY float64, fill string) string {
	d := catmull(pts) + fmt.Sprintf(" L %.1f,%.1f L %.1f,%.1f Z", pts[len(pts)-1][0], baseY, pts[0][0], baseY)
	return fmt.Sprintf(`<path d="%s" fill="%s"/>`, d, fill)
}

func dashLine(x1, y1, x2, y2 float64, stroke string, w float64, dash string) string {
	return fmt.Sprintf(`<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="%s" stroke-width="%.1f" stroke-dasharray="%s"/>`, x1, y1, x2, y2, stroke, w, dash)
}

// --- 12. Safe rate vs horizon: the curve that flattens ---
// Historical real SAFEMAX of the bundled US 60/40 (pkg/replay.Reference,
// 1954-2025, 72 complete years, start-of-year fixed real withdrawal).
var horizonFlattenPts = [][2]float64{
	{10, 7.89}, {15, 5.83}, {20, 4.85}, {25, 4.27}, {30, 3.94},
	{35, 3.78}, {40, 3.65}, {45, 3.55}, {50, 3.46}, {55, 3.41}, {60, 3.36},
}

func figHorizonFlatten() string {
	const (
		x0, x1     = 66.0, 628.0
		yTop, yBot = 94.0, 306.0
	)
	xs := figScale{Min: 10, Max: 60, Px0: x0, Px1: x1}
	ys := figScale{Min: 0, Max: 8.5, Px0: yBot, Px1: yTop}

	px := make([][2]float64, len(horizonFlattenPts))
	for i, p := range horizonFlattenPts {
		px[i] = [2]float64{xs.Map(p[0]), ys.Map(p[1])}
	}

	var b strings.Builder
	b.WriteString(plateHead("horizon et longévité",
		"Le taux soutenable s'aplatit au-delà de quarante ans"))
	b.WriteString(plateDeck(
		"taux de retrait maximal soutenable (%) selon l'horizon (10 à 60 ans, 60/40 américain réel)"))

	// Shaded flat-tail zone (40 to 60 years).
	z40, z60 := xs.Map(40), xs.Map(60)
	fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`,
		z40, yTop, z60-z40, yBot-yTop, mixHex("#fffdf9", figGood, 0.08))

	// Sequence-penalty gap between cruising geometric return (~4.4 %) and
	// stochastic asymptote (~3.25 %).
	yGeo, yAsy := ys.Map(4.4), ys.Map(3.25)
	fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`,
		x0, yGeo, x1-x0, yAsy-yGeo, mixHex("#fffdf9", figAccent, 0.10))

	// Gridlines and ticks (honest zero-based Y axis).
	axisTicks(&b, ys, []float64{0, 2, 4, 6, 8}, 0, " %", x0, x1, false)
	axisTicks(&b, xs, []float64{10, 20, 30, 40, 50, 60}, 0, " ans", yBot, yBot, true)

	// Reference dashed lines.
	b.WriteString(dashLine(x0, yGeo, x1, yGeo, figBlue, 1.3, "5 4"))
	b.WriteString(sTxt(x1-6, yGeo-6, 10, figBlue, "end", "600", "rendement géométrique de croisière (~4,4 %)"))
	b.WriteString(dashLine(x0, yAsy, x1, yAsy, figBad, 1.3, "5 4"))
	b.WriteString(sTxt(x1-6, yAsy+14, 10, figBad, "end", "600", "asymptote stochastique (~3,25 %)"))

	// Bracket naming the sequence-penalty gap in open space on the left (x = 14 ans).
	bx := xs.Map(14)
	b.WriteString(line(bx, yGeo, bx, yAsy, figSoft, 1.3))
	b.WriteString(line(bx-3, yGeo, bx+3, yGeo, figSoft, 1.3))
	b.WriteString(line(bx-3, yAsy, bx+3, yAsy, figSoft, 1.3))
	b.WriteString(sTxt(bx+8, (yGeo+yAsy)/2+3.5, 10, figSoft, "start", "600", "pénalité de séquence"))

	// Flat-tail callout in open space above 40-60 years.
	b.WriteString(sTxt((z40+z60)/2, yTop+20, 10.5, figGood, "middle", "600", "au-delà de 40 ans : quasi plat"))
	b.WriteString(sTxt((z40+z60)/2, yTop+34, 10, figMuted, "middle", "400", "seulement "+figMinus+"0,29 pt en 20 ans"))

	// Curve and dots.
	b.WriteString(smoothStroke(px, figDeep, 2.6))
	for _, p := range px {
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.1" fill="%s"/>`, p[0], p[1], figDeep)
	}

	// Highlighted mono value labels on key horizons (zero overlap with dashed rules).
	b.WriteString(mTxt(xs.Map(10)+9, ys.Map(7.89)+3, 10, figDeep, "start", "600", "7,9 %"))
	b.WriteString(mTxt(xs.Map(20)+6, ys.Map(4.85)-10, 10, figDeep, "start", "600", "4,9 %"))
	b.WriteString(mTxt(xs.Map(30), ys.Map(3.94)+13, 9.5, figDeep, "middle", "600", "3,9 %"))
	b.WriteString(mTxt(xs.Map(40), ys.Map(3.65)-7, 9.5, figDeep, "middle", "600", "3,7 %"))
	b.WriteString(mTxt(xs.Map(60)-2, ys.Map(3.36)-9, 9.5, figDeep, "end", "600", "3,4 %"))

	b.WriteString(plateConclusion(368,
		"Un plan qui tient 40 ans est presque perpétuel : l'asymptote reste sous le rendement géométrique à cause de la séquence."))
	b.WriteString(plateFoot(388, []string{
		"SAFEMAX réel calculé sur le 60/40 américain reconstruit (pkg/replay, 1954-2025 ; pire départ : 1973 à 10-15 ans, 1966 de 20 à 60 ans).",
		"Repère 4,4 % : rendement réel géométrique typique d'un portefeuille diversifié (5,5 % réalisés sur l'échantillon US 1954-2025).",
	}))
	return svg(680, 422, b.String())
}

// --- 13. Volatility drag: same arithmetic mean, opposite wealth ---
func figVolDrag() string {
	m := mapper(0, 30, 0, 8.6, 72, 548, 292, 58)
	var A, B [][2]float64
	for t := 0; t <= 30; t++ {
		A = append(A, m(float64(t), math.Pow(1.07, float64(t))))
	}
	v := 1.0
	B = append(B, m(0, 1))
	for t := 1; t <= 30; t++ {
		if t%2 == 1 {
			v *= 1.27
		} else {
			v *= 0.87
		}
		B = append(B, m(float64(t), v))
	}
	var b strings.Builder
	b.WriteString(line(72, m(0, 0)[1], 548, m(0, 0)[1], figRule, 1))
	b.WriteString(poly(B, figBad, 1.8, ""))
	b.WriteString(smoothStroke(A, figDeep, 2.6))
	// endpoints
	ea, eb := m(30, math.Pow(1.07, 30)), m(30, v)
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.4" fill="%s"/>`, ea[0], ea[1], figDeep)
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.4" fill="%s"/>`, eb[0], eb[1], figBad)
	b.WriteString(txt(ea[0]+6, ea[1]+4, 11, figDeep, "start", "600", "7,6×"))
	b.WriteString(txt(eb[0]+6, eb[1]+4, 11, figBad, "start", "600", "4,5×"))
	// legend, top-left in the open area (no labels riding the curves)
	lgx := 96.0
	b.WriteString(line(lgx, 70, lgx+22, 70, figDeep, 2.6))
	b.WriteString(txt(lgx+30, 74, 11, figSoft, "start", "600", "régulier : +7 % chaque année"))
	b.WriteString(line(lgx, 90, lgx+22, 90, figBad, 2.0))
	b.WriteString(txt(lgx+30, 94, 11, figSoft, "start", "600", "volatil : +27 % / −13 % (même moyenne)"))
	// y ticks
	for _, v := range []float64{2, 4, 6, 8} {
		p := m(0, v)
		b.WriteString(txt(68, p[1]+4, 10, figMuted, "end", "400", fmt.Sprintf("%.0f×", v)))
	}
	for _, c := range []float64{0, 10, 20, 30} {
		p := m(c, 0)
		b.WriteString(txt(p[0], 308, 10, figMuted, "middle", "400", fmt.Sprintf("%.0f", c)))
	}
	b.WriteString(txt(310, 330, 11, figMuted, "middle", "400", "années  →"))
	b.WriteString(txt(52, 52, 10, figMuted, "start", "400", "richesse (× capital de départ)"))
	b.WriteString(titleTxt(310, 30, "Le volatility drag : même moyenne, richesses opposées"))
	return svg(620, 344, b.String())
}

// --- 14. Purchasing power of the franc and euro, 1914-2025 ---
// Purchasing power of 100 francs of 1914 in constant 1914 francs: historical
// INSEE consumer price index (1914-1955) spliced at 1955 (0.64) onto bundled
// ^HICP-FR annual averages (1955-2025).
var francDecayPts = [][2]float64{
	{1914, 100.0}, {1917, 55.0}, {1920, 27.0}, {1923, 29.0}, {1926, 18.0},
	{1930, 17.0}, {1935, 23.0}, {1938, 16.0}, {1941, 10.0}, {1945, 4.30},
	{1948, 1.25}, {1950, 0.94}, {1955, 0.6400}, {1958, 0.5288}, {1960, 0.4798},
	{1963, 0.4237}, {1966, 0.3896}, {1970, 0.3246}, {1973, 0.2704}, {1975, 0.2131},
	{1978, 0.1625}, {1980, 0.1293}, {1982, 0.1019}, {1985, 0.0817}, {1990, 0.0703},
	{1995, 0.0630}, {2000, 0.0591}, {2002, 0.0570}, {2008, 0.0501}, {2015, 0.0463},
	{2020, 0.0439}, {2022, 0.0406}, {2023, 0.0384}, {2025, 0.0372},
}

func figFrancDecay() string {
	const (
		x0, x1     = 72.0, 636.0
		yTop, yBot = 94.0, 306.0
		vMin, vMax = 0.02, 140.0
	)
	xs := figScale{Min: 1914, Max: 2026, Px0: x0, Px1: x1}
	logLo, logHi := math.Log10(vMin), math.Log10(vMax)
	yLog := func(v float64) float64 {
		return yBot - (math.Log10(v)-logLo)/(logHi-logLo)*(yBot-yTop)
	}

	px := make([][2]float64, len(francDecayPts))
	for i, p := range francDecayPts {
		px[i] = [2]float64{xs.Map(p[0]), yLog(p[1])}
	}

	var b strings.Builder
	b.WriteString(plateHead("l'inflation en france",
		"Le franc puis l'euro (1914-2025) : 99,96 % du pouvoir d'achat détruit"))
	b.WriteString(plateDeck(
		"pouvoir d'achat réel de 100 francs de 1914 en francs constants (échelle logarithmique)"))

	// Log decade gridlines.
	for _, g := range []struct {
		v float64
		s string
	}{{100, "100"}, {10, "10"}, {1, "1"}, {0.1, "0,1"}} {
		gy := yLog(g.v)
		col := figGrid
		if g.v == 100 {
			col = figRule
		}
		b.WriteString(line(x0, gy, x1, gy, col, 1))
		b.WriteString(mTxt(x0-8, gy+3.5, 10, figMuted, "end", "400", g.s))
	}
	b.WriteString(line(x0, yBot, x1, yBot, figRule, 1))

	// Shaded area below curve + curve stroke.
	var areaPts strings.Builder
	for i, p := range px {
		if i > 0 {
			areaPts.WriteByte(' ')
		}
		fmt.Fprintf(&areaPts, "%.1f,%.1f", p[0], p[1])
	}
	fmt.Fprintf(&b, `<polygon points="%s %.1f,%.1f %.1f,%.1f" fill="%s"/>`,
		areaPts.String(), px[len(px)-1][0], yBot, px[0][0], yBot, mixHex("#fffdf9", figAccent, 0.16))
	b.WriteString(poly(px, figDeep, 2.5, ""))

	// -99 % threshold line (1 franc left).
	yOne := yLog(1.0)
	b.WriteString(dashLine(x0, yOne, x1, yOne, figBad, 1.1, "4 3"))
	b.WriteString(sTxt(x1-4, yOne-6, 10, figBad, "end", "600", "seuil des "+figMinus+"99 % (1 franc restant)"))

	// X axis ticks in clean historical steps.
	for _, yr := range []float64{1914, 1930, 1950, 1970, 1990, 2010, 2025} {
		b.WriteString(mTxt(xs.Map(yr), yBot+18, 10, figMuted, "middle", "400", fmt.Sprintf("%.0f", yr)))
	}

	// Well-spaced milestone dots and direct callouts: 1914, 1945, 1958, 1973, 1985, 2002, 2025.
	type mile struct {
		yr, val float64
		lab     string
		col     string
		anchor  string
		dx, dy  float64
	}
	miles := []mile{
		{1914, 100.0, "1914 : 100", figDeep, "start", 9, -6},
		{1945, 4.30, "1945 : 4,3", figSoft, "end", -9, 13},
		{1958, 0.5288, "1958 : 0,53 (nouveau franc)", figDeep, "end", -6, 17},
		{1973, 0.2704, "1973 : 0,27", figSoft, "end", -8, 16},
		{1985, 0.0817, "1985 : 0,08", figSoft, "end", -8, 16},
		{2002, 0.0570, "2002 (euro) : 0,06", figSoft, "middle", 0, -14},
		{2025, 0.0372, "2025 : 0,037", figBad, "end", 0, -14},
	}
	for _, ml := range miles {
		mx, my := xs.Map(ml.yr), yLog(ml.val)
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.6" fill="%s" stroke="#fffdf9" stroke-width="1.4"/>`,
			mx, my, ml.col)
		b.WriteString(sTxt(mx+ml.dx, my+ml.dy, 10, ml.col, ml.anchor, "600", ml.lab))
	}

	b.WriteString(plateConclusion(368,
		"Deux guerres et l'inflation ont détruit 99 % du franc dès 1958 ; l'érosion silencieuse a continué depuis."))
	b.WriteString(plateFoot(388, []string{
		"Pouvoir d'achat de 100 francs de 1914 non rémunérés (IPC historique INSEE 1914-1955 raccordé à ^HICP-FR embarqué 1955-2025).",
		"Un rentier en obligations d'État nominales a perdu l'essentiel de son capital réel sans que l'État ne fasse jamais défaut.",
	}))
	return svg(680, 422, b.String())
}

// --- 15. Stock-bond correlation flipping sign with the inflation regime ---
// Rolling 36-month Pearson correlation of monthly total returns between
// bundled SP500-USD and TREASURY-LONG-USD, read at every December month-end
// from 1956 to 2025 (70 complete calendar years). Verified against
// pkg/datasets under POFO_FIGURE_DRIFT=1 in figures_correlsign_test.go.
const (
	correlSignWindow    = 36
	correlSignStartYear = 1956
)

var correlSignPoints = []float64{
	0.018, -0.262, -0.239, -0.245, 0.021, 0.218, 0.197,
	0.078, -0.010, -0.218, 0.159, 0.206, 0.166, 0.173,
	0.325, 0.391, 0.423, 0.087, 0.194, 0.256, 0.406,
	0.413, 0.483, 0.583, 0.179, 0.300, 0.335, 0.595,
	0.510, 0.486, 0.575, 0.149, 0.142, -0.054, 0.626,
	0.587, 0.690, 0.460, 0.555, 0.561, 0.584, 0.483,
	0.110, 0.045, -0.102, -0.117, -0.302, -0.363, -0.280,
	-0.052, -0.082, -0.329, -0.270, -0.103, -0.213, -0.310,
	-0.783, -0.673, -0.414, -0.242, -0.249, -0.290, -0.205,
	-0.311, -0.359, -0.319, 0.133, 0.596, 0.670, 0.636,
}

type correlSeg struct {
	pos bool
	pts [][2]float64
}

// correlSignSplitZero splits a signed series into contiguous positive and
// negative ribbons, interpolating the exact zero crossings so each lobe meets
// the baseline cleanly.
func correlSignSplitZero(vals []float64, x, y func(float64) float64) []correlSeg {
	var segs []correlSeg
	if len(vals) == 0 {
		return segs
	}
	cur := correlSeg{pos: vals[0] >= 0, pts: [][2]float64{{x(0), y(vals[0])}}}
	for i := 1; i < len(vals); i++ {
		v0, v1 := vals[i-1], vals[i]
		p1 := [2]float64{x(float64(i)), y(v1)}
		if (v0 >= 0) == (v1 >= 0) {
			cur.pts = append(cur.pts, p1)
			continue
		}
		t := v0 / (v0 - v1)
		zx := x(float64(i-1) + t)
		zy := y(0)
		cur.pts = append(cur.pts, [2]float64{zx, zy})
		segs = append(segs, cur)
		cur = correlSeg{pos: v1 >= 0, pts: [][2]float64{{zx, zy}, p1}}
	}
	segs = append(segs, cur)
	return segs
}

func figCorrelSign() string {
	const (
		x0, x1     = 68.0, 646.0
		yTop, yBot = 104.0, 314.0
	)
	xs := figScale{Min: float64(correlSignStartYear), Max: 2026, Px0: x0, Px1: x1}
	ys := figScale{Min: -0.90, Max: 0.90, Px0: yBot, Px1: yTop}
	xIdx := func(i float64) float64 { return xs.Map(float64(correlSignStartYear) + i) }
	yz := ys.Map(0)

	var b strings.Builder
	b.WriteString(plateHead("les obligations en retrait",
		"La corrélation actions / obligations change de signe"))
	b.WriteString(plateDeck(
		"corrélation glissante sur 36 mois (S&amp;P 500 et obligations d'État américaines longues, 1956-2025)"))

	// Era vertical washes: inflation era (1970-1999), golden age (2000-2021), return (2022-2025).
	fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`,
		xs.Map(1970), yTop, xs.Map(2000)-xs.Map(1970), yBot-yTop, mixHex("#fffdf9", figBad, 0.06))
	fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`,
		xs.Map(2000), yTop, xs.Map(2022)-xs.Map(2000), yBot-yTop, mixHex("#fffdf9", figGood, 0.08))
	fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`,
		xs.Map(2022), yTop, xs.Map(2025.5)-xs.Map(2022), yBot-yTop, mixHex("#fffdf9", figBad, 0.13))

	// Horizontal gridlines with explicit signed ticks (+0,5 and -0,5 with figMinus).
	for _, g := range []float64{0.5, 0, -0.5} {
		gy := ys.Map(g)
		col := figGrid
		lab := "0"
		if g > 0 {
			lab = "+" + frNum(g, 1)
		} else if g < 0 {
			lab = figMinus + frNum(-g, 1)
		} else {
			col = figRule
		}
		b.WriteString(line(x0, gy, x1, gy, col, 1))
		b.WriteString(mTxt(x0-8, gy+3.5, 10, figMuted, "end", "400", lab))
	}

	// Diverging ribbon around zero: opaque pre-blended fills, then zero rule, then strokes.
	fillPos := mixHex("#fffdf9", figBad, 0.25)
	fillNeg := mixHex("#fffdf9", figGood, 0.25)
	segs := correlSignSplitZero(correlSignPoints, xIdx, ys.Map)
	for _, s := range segs {
		fill := fillNeg
		if s.pos {
			fill = fillPos
		}
		var sb strings.Builder
		for i, p := range s.pts {
			if i > 0 {
				sb.WriteByte(' ')
			}
			fmt.Fprintf(&sb, "%.1f,%.1f", p[0], p[1])
		}
		fmt.Fprintf(&b, `<polygon points="%s %.1f,%.1f %.1f,%.1f" fill="%s"/>`,
			sb.String(), s.pts[len(s.pts)-1][0], yz, s.pts[0][0], yz, fill)
	}
	b.WriteString(line(x0, yz, x1, yz, figRule, 1.3))
	b.WriteString(sTxt(xs.Map(1971), yz+13, 9.5, figMuted, "start", "400", "corrélation 0"))
	for _, s := range segs {
		col := figGood
		if s.pos {
			col = figBad
		}
		b.WriteString(poly(s.pts, col, 1.9, ""))
	}

	// Era headers placed in the empty half-plane opposite the curve (zero collisions).
	b.WriteString(sTxt(xs.Map(1985), yTop-8, 10.5, figBad, "middle", "600", "ère inflationniste (1970-1999)"))
	b.WriteString(sTxt(xs.Map(2011), yTop+18, 10.5, figGood, "middle", "600", "âge d'or du 60/40 (2000-2021)"))
	b.WriteString(sTxt(xs.Map(2011), yTop+32, 9.5, figGood, "middle", "400", "négative : les obligations amortissent"))
	b.WriteString(sTxt(xs.Map(1985), yBot-28, 10, figBad, "middle", "600", "positive : tombent ensemble"))
	b.WriteString(sTxt(xs.Map(1985), yBot-14, 9.5, figMuted, "middle", "400", "moyenne +0,38 sur 1970-1999"))
	b.WriteString(sTxt(x1-2, yTop-8, 10.5, figBad, "end", "600", "2022+"))

	// Highlight latest 2025 point.
	lastIdx := len(correlSignPoints) - 1
	lx, ly := xIdx(float64(lastIdx)), ys.Map(correlSignPoints[lastIdx])
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.6" fill="%s" stroke="#fffdf9" stroke-width="1.4"/>`,
		lx, ly, figBad)

	// X axis ticks in years (1960..2025).
	for _, yr := range []float64{1960, 1970, 1980, 1990, 2000, 2010, 2020, 2025} {
		b.WriteString(mTxt(xs.Map(yr), yBot+18, 10, figMuted, "middle", "400", fmt.Sprintf("%.0f", yr)))
	}

	b.WriteString(plateConclusion(370,
		"L'âge d'or du 60/40 (2000-2021) était un régime désinflationniste, pas une propriété permanente des obligations."))
	b.WriteString(plateFoot(390, []string{
		"Corrélation glissante sur 36 rendements mensuels (fin décembre), séries embarquées SP500-USD et TREASURY-LONG-USD.",
		"Moyenne par période : +0,38 (1970-1999), " + figMinus + "0,29 (2000-2021), retour à +0,64 fin 2025 après le choc de 2022.",
	}))
	return svg(680, 426, b.String())
}

// --- 16. The cash-buffer arbitrage: flat ruin vs falling terminal wealth ---
// Frozen 60 000-path decumul sweep (1.5 M EUR, 52 k EUR/yr, 45 years, pension
// 18 k EUR from year 17, ParametricSource mu = 4.8 %, sigma = 12 %, df 5,
// buffer carved from starting capital at -1.5 % real, draw > 15 % drawdown,
// refill at peak).
var (
	bufferFlatYrs  = []float64{0, 1, 2, 3, 4, 5}
	bufferFlatRuin = []float64{10.86, 10.82, 10.76, 10.76, 10.80, 10.89}
	bufferFlatMed  = []float64{3.18, 3.07, 2.93, 2.79, 2.64, 2.49}
)

func figBufferFlat() string {
	const (
		l0, l1     = 64.0, 316.0
		r0, r1     = 396.0, 648.0
		yTop, yBot = 104.0, 306.0
	)
	xL := figScale{Min: 0, Max: 5, Px0: l0, Px1: l1}
	yL := figScale{Min: 0, Max: 15, Px0: yBot, Px1: yTop}
	xR := figScale{Min: -0.5, Max: 5.5, Px0: r0, Px1: r1}
	yR := figScale{Min: 0, Max: 3.6, Px0: yBot, Px1: yTop}

	var b strings.Builder
	b.WriteString(plateHead("le matelas de liquidités",
		"La ruine bouge à peine, le patrimoine terminal paie la note"))
	b.WriteString(plateDeck(
		"taille du matelas (0 à 5 ans de prélèvements, prélevé sur le capital) : simulation pofo sur 45 ans"))

	// Left panel: Ruin probability (honest 0..15 % axis).
	b.WriteString(sTxt(l0, 90, 11, figInk, "start", "600", "Probabilité de ruine (%)"))
	// Quiet +/-0.5 pt band around 10.8 % showing how flat the curve is.
	fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`,
		l0, yL.Map(11.3), l1-l0, yL.Map(10.3)-yL.Map(11.3), mixHex("#fffdf9", figAccent, 0.14))
	axisTicks(&b, yL, []float64{0, 5, 10, 15}, 0, " %", l0, l1, false)
	axisTicks(&b, xL, bufferFlatYrs, 0, "", yBot, yBot, true)

	ptsL := make([][2]float64, len(bufferFlatYrs))
	for i := range bufferFlatYrs {
		ptsL[i] = [2]float64{xL.Map(bufferFlatYrs[i]), yL.Map(bufferFlatRuin[i])}
	}
	b.WriteString(poly(ptsL, figDeep, 2.5, ""))
	for i, p := range ptsL {
		col := figDeep
		if i == 2 || i == 3 {
			col = figGood
		}
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.6" fill="%s" stroke="#fffdf9" stroke-width="1.3"/>`,
			p[0], p[1], col)
	}
	b.WriteString(mTxt(ptsL[0][0]+2, ptsL[0][1]-11, 10, figDeep, "start", "600", "10,9 %"))
	b.WriteString(mTxt(ptsL[5][0]-2, ptsL[5][1]-11, 10, figDeep, "end", "600", "10,9 %"))
	b.WriteString(sTxt((l0+l1)/2, yL.Map(13.2), 10, figSoft, "middle", "600", "écart total : 0,13 point"))
	b.WriteString(sTxt((l0+l1)/2, yL.Map(8.4), 10, figGood, "middle", "600", "optimum mou (2-3 ans : 10,8 %)"))
	b.WriteString(sTxt((l0+l1)/2, yBot+36, 10, figMuted, "middle", "400", "taille du matelas (années)"))

	// Right panel: Median terminal wealth (honest 0..3.6 M EUR axis).
	b.WriteString(sTxt(r0, 90, 11, figInk, "start", "600", "Richesse finale médiane (M€)"))
	axisTicks(&b, yR, []float64{0, 1, 2, 3}, 0, " M€", r0, r1, false)
	bw := 26.0
	for i, yr := range bufferFlatYrs {
		cx := xR.Map(yr)
		top := yR.Map(bufferFlatMed[i])
		fill := mixHex(figBlue, figBad, float64(i)/5.0*0.65)
		b.WriteString(barV(cx-bw/2, bw, yBot, top, fill))
		b.WriteString(mTxt(cx, top-7, 9.5, figSoft, "middle", "600", frNum(bufferFlatMed[i], 2)))
		b.WriteString(mTxt(cx, yBot+18, 10, figMuted, "middle", "400", fmt.Sprintf("%.0f", yr)))
	}
	// Highlight the opportunity cost between 0 and 5 years.
	b.WriteString(sTxt(r1-2, yR.Map(3.38), 10, figBad, "end", "600",
		figMinus+"694 k€ ("+figMinus+"22 %) à 5 ans"))
	b.WriteString(sTxt((r0+r1)/2, yBot+36, 10, figMuted, "middle", "400", "taille du matelas (années)"))

	b.WriteString(plateConclusion(368,
		"Le matelas est quasi neutre en ruine : son coût d'opportunité se paie directement en patrimoine terminal."))
	b.WriteString(plateFoot(388, []string{
		"Simulation pofo (60 000 tirages, 1,5 M€, 52 k€/an, 45 ans, pension 18 k€ à l'an 17, μ = 4,8 %, σ = 12 %, df 5).",
		"Matelas prélevé sur le capital (rendement " + figMinus + "1,5 % réel), tiré sous " + figMinus + "15 % de drawdown et rechargé aux sommets.",
	}))
	return svg(680, 422, b.String())
}

// --- 11. Fat tails: Normal vs Student-t (df 5) at mu = 4 %, sigma = 12 % ---
func figFatTails() string {
	const (
		mu, sigma, nu = 4.0, 12.0, 5.0
		l0, l1        = 54.0, 350.0
		r0, r1        = 422.0, 650.0
		yTop, yBot    = 106.0, 306.0
	)
	s := sigma * math.Sqrt((nu-2)/nu)
	tc := math.Gamma((nu+1)/2) / (math.Sqrt(nu*math.Pi) * math.Gamma(nu/2)) / s
	normPdf := func(x float64) float64 {
		z := (x - mu) / sigma
		return math.Exp(-z*z/2) / (sigma * math.Sqrt(2*math.Pi))
	}
	tPdf := func(x float64) float64 {
		z := (x - mu) / s
		return tc * math.Pow(1+z*z/nu, -(nu+1)/2)
	}
	normCdf := func(x float64) float64 {
		return 0.5 * math.Erfc(-(x-mu)/(sigma*math.Sqrt2))
	}
	// Exact numerical CDF of Student-t (df = 5) via Simpson integration.
	tCdf := func(x float64) float64 {
		a, bEnd := -300.0, x
		const n = 4000
		h := (bEnd - a) / n
		sum := tPdf(a) + tPdf(bEnd)
		for i := 1; i < n; i++ {
			w := 2.0
			if i%2 == 1 {
				w = 4.0
			}
			sum += w * tPdf(a+float64(i)*h)
		}
		return sum * h / 3.0
	}

	xL := figScale{Min: -46, Max: 54, Px0: l0, Px1: l1}
	yL := figScale{Min: 0, Max: 0.045, Px0: yBot, Px1: yTop}

	var b strings.Builder
	b.WriteString(plateHead("queues épaisses",
		"À volatilité égale, deux mondes : la cloche et ses queues"))
	b.WriteString(plateDeck(
		"rendement réel annuel : même moyenne (μ = 4 %), même volatilité (σ = 12 %), Student-t (df 5) contre loi normale"))

	// --- Left panel: full density ---
	b.WriteString(sTxt(l0, 90, 10.5, figInk, "start", "600", "Densité complète : le centre se ressemble"))

	// Highlight left-tail zoom window [-46, -18].
	fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`,
		xL.Map(-46), yTop, xL.Map(-18)-xL.Map(-46), yBot-yTop, mixHex("#fffdf9", figBad, 0.06))

	// Shaded fat-tail area beyond -30 % under Student-t.
	var tailSb strings.Builder
	firstTail := true
	for x := -46.0; x <= -30.0001; x += 1.0 {
		if !firstTail {
			tailSb.WriteByte(' ')
		}
		firstTail = false
		fmt.Fprintf(&tailSb, "%.1f,%.1f", xL.Map(x), yL.Map(tPdf(x)))
	}
	fmt.Fprintf(&b, `<polygon points="%s %.1f,%.1f %.1f,%.1f" fill="%s"/>`,
		tailSb.String(), xL.Map(-30), yBot, xL.Map(-46), yBot, mixHex("#fffdf9", figBad, 0.24))

	// Horizontal guide lines + baseline.
	for _, g := range []float64{0.02, 0.04} {
		b.WriteString(line(l0, yL.Map(g), l1, yL.Map(g), figGrid, 1))
	}
	b.WriteString(line(l0, yBot, l1, yBot, figRule, 1))

	var nPts, tPts [][2]float64
	for x := -46.0; x <= 54.001; x += 2.0 {
		nPts = append(nPts, [2]float64{xL.Map(x), yL.Map(normPdf(x))})
		tPts = append(tPts, [2]float64{xL.Map(x), yL.Map(tPdf(x))})
	}
	b.WriteString(poly(nPts, figMuted, 1.8, "5 4"))
	b.WriteString(smoothStroke(tPts, figDeep, 2.4))

	// -30 % marker on left panel.
	x30L := xL.Map(-30)
	b.WriteString(dashLine(x30L, yTop+22, x30L, yBot, figBad, 1.1, "3 3"))
	b.WriteString(mTxt(x30L, yTop+16, 9.5, figBad, "middle", "600", figMinus+"30 %"))

	// Direct labels in clear open space on the right slope of the bell.
	b.WriteString(sTxt(xL.Map(16), yL.Map(0.036), 10, figDeep, "start", "600", "Student-t (df 5)"))
	b.WriteString(sTxt(xL.Map(23), yL.Map(0.020), 10, figMuted, "start", "400", "loi normale"))
	axisTicks(&b, xL, []float64{-40, -20, 0, 20, 40}, 0, " %", yBot, yBot, true)
	b.WriteString(sTxt((l0+l1)/2, yBot+36, 10, figMuted, "middle", "400", "rendement réel annuel"))

	// --- Right panel: zoomed left-tail probability P(r <= x) on log scale ---
	b.WriteString(sTxt(r0, 90, 10.5, figInk, "start", "600", "Zoom queue gauche : P(r ≤ x), échelle log"))
	xR := figScale{Min: -44, Max: -18, Px0: r0, Px1: r1}
	logMin, logMax := math.Log10(0.0001), math.Log10(0.05)
	yLog := func(p float64) float64 {
		if p < 0.0001 {
			p = 0.0001
		}
		return yBot - (math.Log10(p)-logMin)/(logMax-logMin)*(yBot-yTop)
	}

	// Log Y gridlines: 0,01 %, 0,1 %, 1 %.
	for _, g := range []struct {
		p float64
		s string
	}{{0.01, "1 %"}, {0.001, "0,1 %"}, {0.0001, "0,01 %"}} {
		gy := yLog(g.p)
		col := figGrid
		if g.p == 0.0001 {
			col = figRule
		}
		b.WriteString(line(r0, gy, r1, gy, col, 1))
		b.WriteString(mTxt(r0-8, gy+3.5, 9.5, figMuted, "end", "400", g.s))
	}

	var nTail, tTail [][2]float64
	for x := -44.0; x <= -18.001; x += 1.0 {
		nTail = append(nTail, [2]float64{xR.Map(x), yLog(normCdf(x))})
		tTail = append(tTail, [2]float64{xR.Map(x), yLog(tCdf(x))})
	}
	b.WriteString(poly(nTail, figMuted, 1.8, "5 4"))
	b.WriteString(poly(tTail, figDeep, 2.4, ""))

	// Highlight -30 % comparison: ~1/140 vs ~1/430 (ratio ~3.2x).
	x30R := xR.Map(-30)
	ptT := yLog(tCdf(-30))
	ptN := yLog(normCdf(-30))
	b.WriteString(dashLine(x30R, yTop, x30R, yBot, figBad, 1, "3 3"))
	b.WriteString(line(x30R, ptT, x30R, ptN, figBad, 2.2))
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.8" fill="%s" stroke="#fffdf9" stroke-width="1.3"/>`, x30R, ptT, figDeep)
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.6" fill="%s" stroke="#fffdf9" stroke-width="1.3"/>`, x30R, ptN, figMuted)

	// Clean callouts placed in the open wedges on each side of -30 % (zero overlaps).
	b.WriteString(mTxt(x30R-9, ptT-7, 10, figDeep, "end", "600", "~1/140"))
	b.WriteString(mTxt(x30R+9, ptN+6, 10, figMuted, "start", "600", "~1/430"))
	b.WriteString(mTxt(x30R-9, (ptT+ptN)/2+3, 10.5, figBad, "end", "600", "×3,2"))
	b.WriteString(sTxt(x30R-9, (ptT+ptN)/2+16, 9.5, figBad, "end", "400", "à "+figMinus+"30 %"))

	axisTicks(&b, xR, []float64{-40, -30, -20}, 0, " %", yBot, yBot, true)
	b.WriteString(sTxt((r0+r1)/2, yBot+36, 10, figMuted, "middle", "400", "seuil de chute annuelle"))

	b.WriteString(plateConclusion(368,
		"Même moyenne et même σ, mais environ trois fois plus d'années à "+figMinus+"30 % réel sous Student-t (df 5)."))
	b.WriteString(plateFoot(388, []string{
		"À μ = 4 % et σ = 12 %, P(r ≤ " + figMinus + "30 %) vaut ~1/140 (df 5) contre ~1/430 (normale), soit ×3,2 (et ~×2,8 à " + figMinus + "3 σ contre df 30).",
		"Sur une retraite de 45 ans, le risque d'encaisser au moins une année sous " + figMinus + "30 % passe d'environ 10 % à 28 %.",
	}))
	return svg(680, 422, b.String())
}

// --- 10. Current withdrawal rate as a green/amber/red traffic light ---
func figWrSignal() string {
	const (
		x0, x1     = 66.0, 540.0
		yTop, yBot = 94.0, 306.0
	)
	xs := figScale{Min: 0, Max: 30, Px0: x0, Px1: x1}
	ys := figScale{Min: 2.0, Max: 6.0, Px0: yBot, Px1: yTop}

	var b strings.Builder
	b.WriteString(plateHead("piloter dans l'année",
		"Le taux de retrait courant : le voyant et la marche de coupe"))
	b.WriteString(plateDeck(
		"retrait annuel brut / portefeuille (%), départ à 3,6 %, seuils calibrés à 4,3 % et 5,2 %"))

	// Pre-blended opaque zone bands, drawn first.
	band := func(lo, hi float64, fill string) {
		fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`,
			x0, ys.Map(hi), x1-x0, ys.Map(lo)-ys.Map(hi), fill)
	}
	band(2.0, 4.3, mixHex("#fffdf9", figGood, 0.10))
	band(4.3, 5.2, mixHex("#fffdf9", figAccent, 0.13))
	band(5.2, 6.0, mixHex("#fffdf9", figBad, 0.13))

	// Gridlines + threshold rules.
	axisTicks(&b, ys, []float64{2, 3, 4, 5, 6}, 0, " %", x0, x1, false)
	axisTicks(&b, xs, []float64{0, 5, 10, 15, 20, 25, 30}, 0, "", yBot, yBot, true)
	b.WriteString(sTxt((x0+x1)/2, yBot+36, 10.5, figMuted, "middle", "400", "années de retraite"))

	yOrange, yRed := ys.Map(4.3), ys.Map(5.2)
	b.WriteString(dashLine(x0, yOrange, x1, yOrange, figDeep, 1.1, "4 3"))
	b.WriteString(dashLine(x0, yRed, x1, yRed, figBad, 1.1, "4 3"))

	// Right-gutter zone legend with exact thresholds.
	rx := x1 + 10
	b.WriteString(sTxt(rx, ys.Map(5.68), 10, figBad, "start", "600", "rouge · &gt; 5,2 %"))
	b.WriteString(sTxt(rx, ys.Map(5.68)+13, 9.5, figMuted, "start", "400", "coupe écrite"))
	b.WriteString(sTxt(rx, ys.Map(4.84), 10, figDeep, "start", "600", "orange · 4,3-5,2 %"))
	b.WriteString(sTxt(rx, ys.Map(4.84)+13, 9.5, figMuted, "start", "400", "vigilance"))
	b.WriteString(sTxt(rx, ys.Map(3.25), 10, figGood, "start", "600", "vert · &lt; 4,3 %"))
	b.WriteString(sTxt(rx, ys.Map(3.25)+13, 9.5, figMuted, "start", "400", "ne rien faire"))

	// Trajectory pieces:
	// 1) Pre-cut rise (0..8) crossing 5.2 % at year 7 and confirming at year 8.
	// 2) Crisp -10 % step down at year 8 (5.50 % -> 4.95 %).
	// 3) Dashed upper comfort-budget rate (8..13) falling back below 4.3 % at
	//    year 13 (4.25 %), while solid post-cut rate stays 10 % lower.
	// 4) Step back up at year 13 where the cut is lifted, with green dot ON the curve.
	mapSeq := func(pts [][2]float64) [][2]float64 {
		out := make([][2]float64, len(pts))
		for i, p := range pts {
			out[i] = [2]float64{xs.Map(p[0]), ys.Map(p[1])}
		}
		return out
	}
	preCut := [][2]float64{{0, 3.60}, {2, 3.75}, {4, 4.15}, {5, 4.50}, {6, 4.95}, {7, 5.35}, {8, 5.50}}
	ghostPreCut := [][2]float64{{8, 5.50}, {9, 5.25}, {10, 4.95}, {11, 4.70}, {12, 4.48}, {13, 4.25}}
	duringCut := [][2]float64{{8, 5.50}, {8, 4.95}, {9, 4.73}, {10, 4.46}, {11, 4.23}, {12, 4.03}, {13, 3.83}, {13, 4.25}}
	postLift := [][2]float64{{13, 4.25}, {15, 3.90}, {18, 3.45}, {22, 3.05}, {26, 2.75}, {30, 2.55}}

	b.WriteString(poly(mapSeq(ghostPreCut), figMuted, 1.5, "4 3"))
	b.WriteString(poly(mapSeq(preCut), figInk, 2.4, ""))
	b.WriteString(poly(mapSeq(duringCut), figInk, 2.4, ""))
	b.WriteString(poly(mapSeq(postLift), figInk, 2.4, ""))

	// Two highlighted red readings (hysteresis), both strictly ON the curve.
	p1x, p1y := xs.Map(7), ys.Map(5.35)
	p2x, p2y := xs.Map(8), ys.Map(5.50)
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="4.0" fill="#fffdf9" stroke="%s" stroke-width="2"/>`, p1x, p1y, figBad)
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="4.2" fill="%s" stroke="#fffdf9" stroke-width="1.4"/>`, p2x, p2y, figBad)
	b.WriteString(sTxt(p1x-9, p1y-7, 9.5, figBad, "end", "600", "1er point"))
	b.WriteString(sTxt(p2x+9, p2y-7, 10, figBad, "start", "600", "2e point confirmé → coupe "+figMinus+"10 %"))

	// Quiet label on the dashed pre-cut reference line, cleanly in the empty orange zone.
	b.WriteString(sTxt(xs.Map(10.6), ys.Map(4.98), 9.5, figMuted, "start", "400", "taux avant coupe"))

	// Green dot mathematically ON the curve at (13, 4.25), when pre-cut rate drops under 4.3 %.
	lx, ly := xs.Map(13), ys.Map(4.25)
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="4.4" fill="%s" stroke="#fffdf9" stroke-width="1.5"/>`, lx, ly, figGood)
	b.WriteString(sTxt(lx+10, yOrange-9, 10, figGood, "start", "600", "coupe levée (avant coupe &lt; 4,3 %)"))

	b.WriteString(plateConclusion(368,
		"On n'agit qu'après deux points confirmés en rouge, et on lève la coupe quand le taux avant coupe repasse au vert."))
	b.WriteString(plateFoot(388, []string{
		"Scénario illustratif d'un début difficile (taux initial 3,6 %, seuils 4,3 % et 5,2 %) : le trait plein montre le taux effectivement servi.",
		"Le trait pointillé suit le taux sur le budget de confort avant coupe, pour éviter une levée prématurée en yo-yo.",
	}))
	return svg(680, 422, b.String())
}

// --- 9. The bond tent: prudence concentrated on the fragile window ---
func figBondTent() string {
	const (
		x0, x1     = 66.0, 624.0
		yTop, yBot = 96.0, 294.0
	)
	xs := figScale{Min: -8, Max: 15, Px0: x0, Px1: x1}
	ys := figScale{Min: 0, Max: 100, Px0: yBot, Px1: yTop}

	// Defensive tent RIGHT-SIDE UP: rises from 15 % at t = -5 to 42 % peak at
	// t = 0, then tapers back to 15 % at t = +10. Equity mirrors it above
	// (85 % -> 58 % -> 85 %), matching the 58 -> 85 % glidepath of the chapter.
	def := [][2]float64{{-8, 15}, {-5, 15}, {-3, 25}, {0, 42}, {2, 36.6}, {5, 28.5}, {8, 20.4}, {10, 15}, {15, 15}}
	eq := [][2]float64{{-8, 85}, {-5, 85}, {-3, 75}, {0, 58}, {2, 63.4}, {5, 71.5}, {8, 79.6}, {10, 85}, {15, 85}}

	mapPts := func(pts [][2]float64) [][2]float64 {
		out := make([][2]float64, len(pts))
		for i, p := range pts {
			out[i] = [2]float64{xs.Map(p[0]), ys.Map(p[1])}
		}
		return out
	}
	defPx := mapPts(def)
	eqPx := mapPts(eq)

	var b strings.Builder
	b.WriteString(plateHead("les glidepaths",
		"La tente obligataire : la prudence culmine au jour du départ"))
	b.WriteString(plateDeck(
		"part du portefeuille (%) autour de la retraite : poche défensive en tente et trajectoire actions"))

	// Gridlines and ticks.
	axisTicks(&b, ys, []float64{0, 25, 50, 75, 100}, 0, " %", x0, x1, false)
	for _, yr := range []float64{-8, -5, 0, 5, 10, 15} {
		lab := "0"
		if yr < 0 {
			lab = figMinus + fmt.Sprintf("%.0f", -yr)
		} else if yr > 0 {
			lab = fmt.Sprintf("+%.0f", yr)
		}
		b.WriteString(mTxt(xs.Map(yr), yBot+17, 10, figMuted, "middle", "400", lab))
	}

	// Filled defensive tent resting on baseline 0 % (right-side up!).
	var tentSb strings.Builder
	for i, p := range defPx {
		if i > 0 {
			tentSb.WriteByte(' ')
		}
		fmt.Fprintf(&tentSb, "%.1f,%.1f", p[0], p[1])
	}
	fmt.Fprintf(&b, `<polygon points="%s %.1f,%.1f %.1f,%.1f" fill="%s"/>`,
		tentSb.String(), x1, yBot, x0, yBot, mixHex("#fffdf9", figBlue, 0.22))
	b.WriteString(line(x0, yBot, x1, yBot, figRule, 1))

	// Departure vertical dashed marker, label cleanly ABOVE the plot box.
	xDep := xs.Map(0)
	b.WriteString(dashLine(xDep, yTop, xDep, yBot, figSoft, 1.2, "4 3"))
	b.WriteString(sTxt(xDep, yTop-9, 10.5, figInk, "middle", "600", "départ (t = 0)"))

	// The two trajectories: defensive tent peak (blue) + rising equity (deep amber).
	b.WriteString(poly(defPx, figBlue, 2.5, ""))
	b.WriteString(poly(eqPx, figDeep, 2.6, ""))
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="4.0" fill="%s" stroke="#fffdf9" stroke-width="1.4"/>`,
		xDep, ys.Map(42), figBlue)
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="4.0" fill="%s" stroke="#fffdf9" stroke-width="1.4"/>`,
		xDep, ys.Map(58), figDeep)

	// Direct labels placed in completely open zones (zero overlaps).
	b.WriteString(sTxt(xs.Map(-6.5), ys.Map(91), 10, figDeep, "middle", "600", "85 % actions"))
	b.WriteString(sTxt(xs.Map(12.5), ys.Map(91), 10, figDeep, "middle", "600", "retour à 85 %"))
	b.WriteString(mTxt(xDep-10, ys.Map(56), 10, figDeep, "end", "600", "58 % actions"))
	b.WriteString(mTxt(xDep+11, ys.Map(45.5), 10, figBlue, "start", "600", "sommet : 42 % défensif"))
	b.WriteString(sTxt(xs.Map(6.2), ys.Map(7.0), 10, figBlue, "middle", "600", "poche défensive (obligations + buffer)"))
	b.WriteString(sTxt(xs.Map(6.2), ys.Map(56), 9.5, figMuted, "start", "400", "versant montant (actions)"))

	// Fragile-window horizontal bracket (-5 to +10 years) cleanly under the ticks.
	b.WriteString(braceH(xs.Map(-5), xs.Map(10), yBot+30,
		"fenêtre fragile : "+figMinus+"5 à +10 ans (risque de séquence)"))

	b.WriteString(plateConclusion(370,
		"La prudence maximale ne dure que le temps de traverser la fenêtre fragile, au lieu d'éroder toute la retraite."))
	b.WriteString(plateFoot(390, []string{
		"Profil type (tente de Kitces / Pfau-Kitces) : dé-risquage par les flux de " + figMinus + "5 à 0 an, remontée en actions sur +10 ans.",
		"La poche défensive (duration courte à intermédiaire, linkers, matelas) forme une tente dont le sommet couvre le jour du départ.",
	}))
	return svg(680, 426, b.String())
}

// svg wraps content in a responsive, theme-aware <svg>.
func svg(vbW, vbH int, body string) string {
	return fmt.Sprintf(`<svg viewBox="0 0 %d %d" role="img" xmlns="http://www.w3.org/2000/svg" `+
		`font-family="Georgia,serif" style="width:100%%;height:auto;display:block">%s</svg>`, vbW, vbH, body)
}

// poly builds an SVG polyline from (x,y) pixel points.
func poly(pts [][2]float64, stroke string, w float64, dash string) string {
	var sb strings.Builder
	for i, p := range pts {
		if i > 0 {
			sb.WriteByte(' ')
		}
		fmt.Fprintf(&sb, "%.1f,%.1f", p[0], p[1])
	}
	d := ""
	if dash != "" {
		d = ` stroke-dasharray="` + dash + `"`
	}
	return fmt.Sprintf(`<polyline points="%s" fill="none" stroke="%s" stroke-width="%.1f" stroke-linejoin="round" stroke-linecap="round"%s/>`,
		sb.String(), stroke, w, d)
}

func txt(x, y float64, size int, color, anchor, weight, s string) string {
	return fmt.Sprintf(`<text x="%.1f" y="%.1f" font-size="%d" fill="%s" text-anchor="%s" font-weight="%s" font-family="ui-sans-serif,system-ui,sans-serif">%s</text>`,
		x, y, size, color, anchor, weight, s)
}

func line(x1, y1, x2, y2 float64, stroke string, w float64) string {
	return fmt.Sprintf(`<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="%s" stroke-width="%.1f"/>`, x1, y1, x2, y2, stroke, w)
}

// mapper returns a function from data coords to pixel coords in a plot box.
func mapper(x0, x1, y0, y1, px0, px1, py0, py1 float64) func(x, y float64) [2]float64 {
	return func(x, y float64) [2]float64 {
		return [2]float64{
			px0 + (x-x0)/(x1-x0)*(px1-px0),
			py0 + (y-y0)/(y1-y0)*(py1-py0),
		}
	}
}

// --- 1. Sequence-of-returns risk: exact reversed permutation of 30 real years ---
// Real annual US 60/40 returns from 1966 to 1995 (pkg/replay.Reference):
// identical arithmetic mean (+4.91 %/yr), identical geometric CAGR (+4.23 %/yr),
// identical volatility (11.97 %/yr). Retiring at 1 M EUR with 40 k EUR/yr fixed
// real start-of-year withdrawal: chronological order (early crash) ruins at
// year 29, while the exact reversed order (late crash) ends at 1.70 M EUR.
var (
	seqRiskFwd = []float64{
		1.000, 0.892, 0.943, 0.933, 0.796, 0.786, 0.807, 0.833, 0.673, 0.489,
		0.527, 0.553, 0.461, 0.402, 0.360, 0.345, 0.283, 0.293, 0.281, 0.255,
		0.265, 0.259, 0.219, 0.191, 0.179, 0.134, 0.114, 0.077, 0.040, 0.000, 0.000,
	}
	seqRiskRev = []float64{
		1.000, 1.211, 1.129, 1.164, 1.164, 1.363, 1.276, 1.465, 1.527, 1.483,
		1.665, 1.997, 2.072, 2.255, 2.670, 2.445, 2.593, 2.536, 2.384, 2.105,
		2.347, 2.708, 2.060, 1.716, 1.818, 1.926, 1.960, 1.710, 1.727, 1.867, 1.697,
	}
)

func figSequenceRisk() string {
	const (
		x0, x1     = 66.0, 536.0
		yTop, yBot = 94.0, 306.0
	)
	xs := figScale{Min: 0, Max: 30, Px0: x0, Px1: x1}
	ys := figScale{Min: 0, Max: 3.0, Px0: yBot, Px1: yTop}

	toPx := func(vals []float64) [][2]float64 {
		out := make([][2]float64, len(vals))
		for i, v := range vals {
			out[i] = [2]float64{xs.Map(float64(i)), ys.Map(v)}
		}
		return out
	}

	var b strings.Builder
	b.WriteString(plateHead("risque de séquence",
		"Mêmes 30 années, même rendement composé : l'ordre seul décide"))
	b.WriteString(plateDeck(
		"capital réel restant (M€) : 1 M€ au départ, 40 k€/an retirés, 30 rendements réels dans l'ordre ou inversés"))

	// Tinted zone below starting capital (1 M EUR).
	yOne := ys.Map(1.0)
	fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`,
		x0, yOne, x1-x0, yBot-yOne, figWash)

	// Gridlines and ticks.
	axisTicks(&b, ys, []float64{0, 1, 2, 3}, 0, " M€", x0, x1, false)
	axisTicks(&b, xs, []float64{0, 5, 10, 15, 20, 25, 30}, 0, "", yBot, yBot, true)
	b.WriteString(line(x0, yOne, x1, yOne, figRule, 1.1))
	b.WriteString(sTxt(x1-6, yOne+14, 9.5, figMuted, "end", "400", "capital de départ (1 M€)"))
	b.WriteString(sTxt((x0+x1)/2, yBot+36, 10.5, figMuted, "middle", "400", "années de retraite"))

	// Identical statistical summary badge in open top-left corner (clear of year 14 peak).
	b.WriteString(sTxt(x0+6, yTop+14, 10, figSoft, "start", "600", "Mêmes 30 rendements :"))
	b.WriteString(mTxt(x0+6, yTop+28, 9.5, figMuted, "start", "400", "+4,2 %/an composés"))
	b.WriteString(mTxt(x0+6, yTop+41, 9.5, figMuted, "start", "400", "volatilité 12,0 %"))

	// The two paths.
	revPx := toPx(seqRiskRev)
	fwdPx := toPx(seqRiskFwd[:30]) // stops cleanly at ruin in year 29
	b.WriteString(poly(revPx, figGood, 2.4, ""))
	b.WriteString(poly(fwdPx, figBad, 2.4, ""))

	// Mark the same 1973-74 crash hitting late (years 22-23) on the green curve.
	dipX, dipY := xs.Map(23), ys.Map(seqRiskRev[23])
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.4" fill="%s" stroke="#fffdf9" stroke-width="1.3"/>`,
		dipX, dipY, figGood)
	b.WriteString(sTxt(dipX, dipY+16, 9.5, figGood, "middle", "600", "même krach, tardif"))

	// Endpoint dots + clean right-gutter labels.
	gx, gy := xs.Map(30), ys.Map(seqRiskRev[30])
	rx, ry := xs.Map(29), ys.Map(0)
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="4.0" fill="%s" stroke="#fffdf9" stroke-width="1.4"/>`, gx, gy, figGood)
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="4.2" fill="%s" stroke="#fffdf9" stroke-width="1.4"/>`, rx, ry, figBad)

	lx := x1 + 10
	b.WriteString(sTxt(lx, gy-3, 10.5, figGood, "start", "600", "ordre inversé"))
	b.WriteString(mTxt(lx, gy+11, 10.5, figGood, "start", "600", "1,70 M€"))
	b.WriteString(sTxt(lx, ry-10, 10.5, figBad, "start", "600", "krach précoce"))
	b.WriteString(mTxt(lx, ry+4, 10, figBad, "start", "600", "zéro (an 29)"))

	b.WriteString(plateConclusion(368,
		"Sans retraits, les deux ordres donnent le même capital final ; avec 40 k€/an de retraits, 1,70 M€ les séparent."))
	b.WriteString(plateFoot(388, []string{
		"Vraie permutation inversée des 30 rendements réels 1966-1995 du 60/40 américain (pkg/replay : S&amp;P 500, Treasuries 5 ans, CPI-U).",
		"Même moyenne arithmétique (+4,9 %), même CAGR (+4,2 %) et même volatilité (12,0 %) : seul l'ordre change entre les deux courbes.",
	}))
	return svg(680, 422, b.String())
}

// --- 2. CAPE at start vs 30-year historical safe withdrawal rate ---
// Real bundled Shiller January CAPE (datasets.CAPE) paired with 30-year
// historical real SAFEMAX of a 75/25 US portfolio (datasets.BroadSample JST
// R6, 111 annual vintages 1881-1991), plus simulated range for CAPE > 30.
func figCapeSWR() string {
	const (
		x0, x1     = 66.0, 636.0
		yTop, yBot = 104.0, 304.0
	)
	ys := figScale{Min: 2.0, Max: 12.2, Px0: yBot, Px1: yTop}

	type bucket struct {
		label string
		count string
		min   float64
		p25   float64
		med   float64
		p75   float64
		max   float64
		sim   bool
	}
	buckets := []bucket{
		{"&lt; 12", "n = 37", 4.84, 7.58, 8.43, 9.12, 11.56, false},
		{"12-18", "n = 48", 4.17, 5.46, 6.38, 7.17, 9.08, false},
		{"18-24", "n = 24", 3.88, 4.39, 4.89, 5.80, 6.71, false},
		{"24-30", "n = 2*", 3.85, 3.85, 4.30, 4.75, 4.75, false},
		{"&gt; 30", "simulé", 3.20, 3.20, 3.50, 3.80, 3.80, true},
	}

	var b strings.Builder
	b.WriteString(plateHead("valorisations et cape",
		"Plus le marché est cher au départ, plus le taux soutenable baisse"))
	b.WriteString(plateDeck(
		"taux de retrait soutenable sur 30 ans (%) par tranche de CAPE de Shiller au départ (75/25 américain, 1881-1991)"))

	// Quiet legend row under deck.
	legendChips(&b, 74, [][2]string{
		{mixHex("#fffdf9", figAccent, 0.34), "intervalle central (25-75 %)"},
		{figDeep, "médiane"},
		{figBad, "pire millésime (SAFEMAX)"},
	})

	// Horizontal gridlines.
	axisTicks(&b, ys, []float64{2, 4, 6, 8, 10, 12}, 0, " %", x0, x1, false)

	// 4 % reference rule across all buckets.
	yFour := ys.Map(4.0)
	b.WriteString(dashLine(x0, yFour, x1, yFour, figBad, 1.2, "4 3"))
	b.WriteString(sTxt(x1-4, yFour-6, 10, figBad, "end", "600", "règle des 4 %"))

	span := (x1 - x0) / float64(len(buckets))
	bw := 34.0
	iqrFill := mixHex("#fffdf9", figAccent, 0.32)
	simFill := mixHex("#fffdf9", figBad, 0.16)

	for i, bk := range buckets {
		cx := x0 + span*(float64(i)+0.5)
		if !bk.sim {
			// Min-max whisker.
			b.WriteString(line(cx, ys.Map(bk.max), cx, ys.Map(bk.min), figMuted, 1.6))
			b.WriteString(line(cx-6, ys.Map(bk.max), cx+6, ys.Map(bk.max), figMuted, 1.4))
			// IQR box (25th to 75th percentile).
			boxTop, boxBot := ys.Map(bk.p75), ys.Map(bk.p25)
			if boxBot-boxTop > 2 {
				fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="3" fill="%s" stroke="%s" stroke-width="1"/>`,
					cx-bw/2, boxTop, bw, boxBot-boxTop, iqrFill, figAccent)
			}
			// Median bar + dot + mono label on the right of the box.
			ym := ys.Map(bk.med)
			b.WriteString(line(cx-bw/2, ym, cx+bw/2, ym, figDeep, 2.4))
			fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.4" fill="%s"/>`, cx, ym, figDeep)
			b.WriteString(mTxt(cx+bw/2+6, ym+3.5, 10, figDeep, "start", "600", frNum(bk.med, 1)+" %"))

			// Worst-case (SAFEMAX) dot + mono label below it.
			ymin := ys.Map(bk.min)
			minCol := figGood
			if bk.min < 4.0 {
				minCol = figBad
			}
			fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.8" fill="%s" stroke="#fffdf9" stroke-width="1.3"/>`,
				cx, ymin, minCol)
			if i == 0 {
				b.WriteString(mTxt(cx+9, ymin+3.5, 9.5, minCol, "start", "600", frNum(bk.min, 1)+" %"))
			} else {
				b.WriteString(mTxt(cx, ymin+15, 9.5, minCol, "middle", "600", frNum(bk.min, 1)+" %"))
			}
		} else {
			// Simulated zone for CAPE > 30 (no completed 30-year January vintage).
			boxTop, boxBot := ys.Map(bk.max), ys.Map(bk.min)
			fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="3" fill="%s" stroke="%s" stroke-width="1.4" stroke-dasharray="3 3"/>`,
				cx-bw/2, boxTop, bw, boxBot-boxTop, simFill, figBad)
			b.WriteString(mTxt(cx, boxBot+15, 9.5, figBad, "middle", "600", "3,2-3,8 %"))
		}

		// Column X labels: CAPE bucket and sample count.
		b.WriteString(mTxt(cx, yBot+18, 10.5, figInk, "middle", "600", bk.label))
		b.WriteString(sTxt(cx, yBot+32, 9.5, figMuted, "middle", "400", bk.count))
	}
	b.WriteString(sTxt(x0-4, yBot+18, 9.5, figMuted, "end", "400", "CAPE"))

	b.WriteString(plateConclusion(366,
		"Sous CAPE 18, aucun millésime n'a cassé la règle des 4 % ; au-dessus de 30, le 4 % rigide entre en zone d'échec."))
	b.WriteString(plateFoot(386, []string{
		"CAPE de janvier (Shiller) et SAFEMAX 30 ans d'un 75/25 américain réel (panel JST R6, 111 départs annuels 1881-1991).",
		"* Tranche 24-30 : 1929 (4,75 %) et 1966 (3,85 %). Aucun départ de janvier achevé à CAPE &gt; 30 : fourchette simulée (ERN / pofo).",
	}))
	return svg(680, 422, b.String())
}

// --- 3. The retirement spending smile (Blanchett 2014 + care branch) ---
func figSmile() string {
	const (
		x0, x1     = 66.0, 624.0
		yTop, yBot = 94.0, 306.0
	)
	xs := figScale{Min: 65, Max: 95, Px0: x0, Px1: x1}
	ys := figScale{Min: 70, Max: 130, Px0: yBot, Px1: yTop}

	// Mean real spending level (Blanchett 2014): starts at 100 at age 65,
	// declines smoothly to a trough ~82 around 82-85, then rises gently while
	// remaining strictly below 100 on average.
	meanPts := [][2]float64{
		{65, 100.0}, {68, 96.4}, {71, 92.6}, {74, 88.8}, {77, 85.6},
		{80, 83.2}, {83, 82.0}, {85, 82.2}, {88, 84.0}, {91, 87.2}, {95, 91.5},
	}
	// Upper dashed branch: long-term care / EHPAD shock (~15-20 % of cases),
	// climbing past 115-120 in late life.
	carePts := [][2]float64{
		{80, 83.2}, {83, 88.5}, {86, 98.0}, {89, 109.0}, {92, 118.5}, {95, 124.0},
	}

	mapPts := func(pts [][2]float64) [][2]float64 {
		out := make([][2]float64, len(pts))
		for i, p := range pts {
			out[i] = [2]float64{xs.Map(p[0]), ys.Map(p[1])}
		}
		return out
	}
	meanPx := mapPts(meanPts)
	carePx := mapPts(carePts)

	var b strings.Builder
	b.WriteString(plateHead("dépenses réelles en retraite",
		"Le sourire des dépenses : creux vers 82-85 ans, hors dépendance"))
	b.WriteString(plateDeck(
		"niveau des dépenses réelles (indice 100 à 65 ans, profil de Blanchett 2014)"))

	// Shaded area between constant-100 baseline and the mean smile curve
	// ("sur-provisionnement d'un plan plat").
	y100 := ys.Map(100)
	dArea := catmull(meanPx) + fmt.Sprintf(" L %.1f,%.1f L %.1f,%.1f Z",
		meanPx[len(meanPx)-1][0], y100, meanPx[0][0], y100)
	fmt.Fprintf(&b, `<path d="%s" fill="%s"/>`, dArea, mixHex("#fffdf9", figAccent, 0.14))

	// Gridlines and ticks.
	axisTicks(&b, ys, []float64{70, 80, 90, 100, 110, 120, 130}, 0, "", x0, x1, false)
	axisTicks(&b, xs, []float64{65, 70, 75, 80, 85, 90, 95}, 0, " ans", yBot, yBot, true)
	b.WriteString(line(x0, y100, x1, y100, figRule, 1.3))
	b.WriteString(sTxt(x0+6, y100-6, 10, figMuted, "start", "400", "besoin constant indexé (100)"))

	// Dashed upper branch for long-term care / EHPAD.
	b.WriteString(fmt.Sprintf(`<path d="%s" fill="none" stroke="%s" stroke-width="2.2" stroke-dasharray="5 4" stroke-linecap="round"/>`,
		catmull(carePx), figBad))
	// Main smooth mean curve.
	b.WriteString(smoothStroke(meanPx, figDeep, 2.7))

	// Key dots: start (65, 100), trough (83, 82), end mean (95, 91.5), end care (95, 124).
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.6" fill="%s"/>`, xs.Map(65), y100, figDeep)
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="4.0" fill="%s" stroke="#fffdf9" stroke-width="1.4"/>`,
		xs.Map(83), ys.Map(82.0), figDeep)
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.6" fill="%s"/>`, xs.Map(95), ys.Map(91.5), figDeep)
	fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="3.8" fill="%s"/>`, xs.Map(95), ys.Map(124.0), figBad)

	// Direct labels in clear open spaces (zero overlaps).
	b.WriteString(sTxt(xs.Map(75), ys.Map(94.5), 10, figSoft, "middle", "600",
		"ralentissement ("+figMinus+"1 à "+figMinus+"2 %/an)"))
	b.WriteString(sTxt(xs.Map(83), ys.Map(82.0)+17, 10, figDeep, "middle", "600", "creux ~82 (82-85 ans)"))
	b.WriteString(sTxt(xs.Map(94.8), ys.Map(82.5), 10, figDeep, "end", "600", "moyenne (&lt; 100)"))
	b.WriteString(sTxt(xs.Map(89.5), ys.Map(122.0), 10, figBad, "end", "600", "avec dépendance / EHPAD"))
	b.WriteString(sTxt(xs.Map(89.5), ys.Map(122.0)+13, 9.5, figBad, "end", "400", "(15-20 % des cas)"))

	b.WriteString(plateConclusion(368,
		"Un besoin constant sur-provisionne le milieu ; la vraie remontée est un choc de dépendance à provisionner à part."))
	b.WriteString(plateFoot(388, []string{
		"Niveau moyen inspiré de Blanchett (2014) : baisse réelle cumulée de ~18 % entre 65 et 84 ans, puis légère remontée sous 100.",
		"En France, l'ALD à 100 % couvre l'essentiel des soins aigus : la branche haute reflète surtout l'aide à domicile ou l'EHPAD.",
	}))
	return svg(680, 422, b.String())
}

// --- 4. Growth x inflation regime grid (surprises + 60/40 stagflation hole) ---
func figRegimeGrid() string {
	const (
		x0, x1 = 148.0, 652.0
		y0, y1 = 104.0, 312.0
	)
	xm, ym := (x0+x1)/2, (y0+y1)/2
	cw, ch := xm-x0, ym-y0

	var b strings.Builder
	b.WriteString(plateHead("régimes de marché",
		"Les quatre saisons : le 60/40 laisse la stagflation à découvert"))
	b.WriteString(plateDeck(
		"grille croissance × inflation (en surprises par rapport aux attentes) et défenses par quadrant"))

	// Four distinct opaque quadrant backgrounds.
	fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`,
		x0, y0, cw, ch, mixHex("#fffdf9", figGood, 0.10))
	fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`,
		xm, y0, cw, ch, mixHex("#fffdf9", figAccent, 0.13))
	fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`,
		x0, ym, cw, ch, mixHex("#fffdf9", figBlue, 0.10))
	fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`,
		xm, ym, cw, ch, mixHex("#fffdf9", figBad, 0.20))

	// Outer frame and cross dividers, plus red accent frame on the stagflation hole.
	fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="none" stroke="%s" stroke-width="1"/>`,
		x0, y0, x1-x0, y1-y0, figRule)
	b.WriteString(line(xm, y0, xm, y1, figRule, 1.2))
	b.WriteString(line(x0, ym, x1, ym, figRule, 1.2))
	fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="none" stroke="%s" stroke-width="2"/>`,
		xm+1, ym+1, cw-2, ch-2, figBad)

	// Quadrant contents: title top-left, 60/40 verdict top-right, winners middle, episodes bottom.
	quad := func(qx, qy float64, title, titleCol, badge, badgeCol, assets, assetsWeight, episodes string) {
		b.WriteString(sTxt(qx+14, qy+26, 13, titleCol, "start", "600", title))
		b.WriteString(sTxt(qx+cw-14, qy+25, 9.5, badgeCol, "end", "600", badge))
		b.WriteString(sTxt(qx+14, qy+56, 10.5, figInk, "start", assetsWeight, assets))
		b.WriteString(sTxt(qx+14, qy+84, 9.5, figMuted, "start", "400", episodes))
	}
	quad(x0, y0, "Prospérité", figInk, "60/40 : fonctionne", figGood,
		"Actions, obligations nominales", "400", "1982-1999 · 2009-2021")
	quad(xm, y0, "Surchauffe", figInk, "60/40 : sous pression", figDeep,
		"Matières 1res, or, linkers courts", "400", "1965-1969 · 2021-2022")
	quad(x0, ym, "Déflation", figInk, "60/40 : amorti", figBlue,
		"Obligations d'État longues, cash", "400", "1929-1938 · 2008")
	quad(xm, ym, "Stagflation", figBad, "trou du 60/40", figBad,
		"Défenses : or, linkers courts, trend", "600", "1973-1981 · 2022 (tout baisse ensemble)")

	// Explicit horizontal-only axes: Croissance (surprise) on left, Inflation (surprise) below.
	b.WriteString(sTxt(24, y0-12, 9.5, figMuted, "start", "600", "CROISSANCE (SURPRISE)"))
	b.WriteString(sTxt(x0-12, y0+ch/2-4, 10.5, figGood, "end", "600", "+ forte"))
	b.WriteString(sTxt(x0-12, y0+ch/2+10, 9.5, figMuted, "end", "400", "au-dessus des attentes"))
	b.WriteString(sTxt(x0-12, ym+ch/2-4, 10.5, figBad, "end", "600", figMinus+" faible"))
	b.WriteString(sTxt(x0-12, ym+ch/2+10, 9.5, figMuted, "end", "400", "sous les attentes"))

	b.WriteString(sTxt(x0+cw/2, y1+19, 10, figGood, "middle", "600", figMinus+" inflation inférieure aux attentes"))
	b.WriteString(sTxt(xm+cw/2, y1+19, 10, figBad, "middle", "600", "+ inflation supérieure aux attentes"))
	b.WriteString(sTxt(xm, y1+37, 9.5, figMuted, "middle", "600", "INFLATION (SURPRISE)"))

	b.WriteString(plateConclusion(374,
		"Le 60/40 couvre la colonne désinflationniste ; la stagflation (bas-droite) exige des défenses dédiées."))
	b.WriteString(plateFoot(394, []string{
		"Cadre croissance × inflation (Harry Browne, Ray Dalio) : ce sont les surprises par rapport aux attentes qui déplacent les prix.",
		"En 2022, actions et obligations ont baissé ensemble : seuls l'or, les linkers courts et le suivi de tendance (trend) ont amorti.",
	}))
	return svg(680, 428, b.String())
}
