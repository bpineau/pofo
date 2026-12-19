package firebook

import (
	"fmt"
	"strings"
)

// The architecture plate of "la-machine-pofo": how the six models of
// pkg/fire/models.go are fed from the user's monthly portfolio panel and from
// the external 16-country JST record. Three planar tracks separate what reads
// raw portfolio sequences, what calibrates parametric inputs (fit -> blend ->
// optional CAPE anchor), and what ignores both portfolio and sliders.

// pipeBox draws one rounded node of the pipeline diagram with centred text lines.
func pipeBox(x, y, w, h float64, fill, stroke, dash string) string {
	d := ""
	if dash != "" {
		d = fmt.Sprintf(` stroke-dasharray="%s"`, dash)
	}
	return fmt.Sprintf(`<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="6" fill="%s" stroke="%s" stroke-width="1.3"%s/>`,
		x, y, w, h, fill, stroke, d)
}

// pipeModelCard draws one output model card inside its right-hand group box.
func pipeModelCard(x, y, w, h float64, stroke, title, sub string) string {
	var b strings.Builder
	fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="4" fill="#fffdf9" stroke="%s" stroke-width="1.2"/>`,
		x, y, w, h, stroke)
	b.WriteString(sTxt(x+10, y+14, 10, figInk, "start", "600", title))
	b.WriteString(sTxt(x+10, y+27, 8.5, figMuted, "start", "400", sub))
	return b.String()
}

func figPipelinePofo() string {
	var b strings.Builder
	b.WriteString(plateHead("la machine pofo", "Du portefeuille aux six colonnes : qui lit quoi"))
	b.WriteString(plateDeck(
		"Trois circuits sans boîte noire : données brutes, calibration paramétrique et étalon externe"))

	// Right-hand group containers separating the 4 portfolio models from the 2 external crash-tests.
	const (
		grpX, grpW   = 468.0, 188.0
		cardX, cardW = 478.0, 168.0
		cardH        = 34.0
	)
	fmt.Fprintf(&b, `<rect x="%.1f" y="84.0" width="%.1f" height="190.0" rx="7" fill="%s" stroke="%s" stroke-width="1.2"/>`,
		grpX, grpW, mixHex("#fffdf9", figBlue, 0.06), mixHex("#fffdf9", figBlue, 0.35))
	b.WriteString(sTxt(grpX+grpW/2, 100, 9.5, figBlue, "middle", "600", "4 modèles de votre portefeuille"))

	fmt.Fprintf(&b, `<rect x="%.1f" y="282.0" width="%.1f" height="106.0" rx="7" fill="%s" stroke="%s" stroke-width="1.2"/>`,
		grpX, grpW, mixHex("#fffdf9", figBad, 0.07), mixHex("#fffdf9", figBad, 0.40))
	b.WriteString(sTxt(grpX+grpW/2, 298, 9.5, figBad, "middle", "600", "2 crash-tests externes"))

	// Output model cards (exact pkg/fire/models.go taxonomy).
	b.WriteString(pipeModelCard(cardX, 109, cardW, cardH, figBlue, "Fenêtres historiques", "cohortes réelles (hist. ≥ horizon)"))
	b.WriteString(pipeModelCard(cardX, 149, cardW, cardH, figBlue, "Bootstrap par blocs", "blocs aléatoires (moy. 24 mois)"))
	b.WriteString(pipeModelCard(cardX, 191, cardW, cardH, figAccent, "Student-t", "central i.i.d. (μ, σ, df effectifs)"))
	b.WriteString(pipeModelCard(cardX, 231, cardW, cardH, figAccent, "Stress de séquence", "Markov : même μ, baisses ×1,5"))
	b.WriteString(pipeModelCard(cardX, 305, cardW, cardH, figBad, "Décennie perdue", "baisses 10 ans, μ abaissé ("+figMinus+"0,8 σ)"))
	b.WriteString(pipeModelCard(cardX, 345, cardW, cardH, figBad, "Échantillon mondial", "broad-sample · blocs 10 ans JST"))

	// Source A: monthly real portfolio panel.
	b.WriteString(pipeBox(24, 128, 110, 140, figWash, figDeep, ""))
	b.WriteString(sTxt(79, 166, 10.5, figInk, "middle", "600", "Panel mensuel"))
	b.WriteString(sTxt(79, 182, 9.5, figSoft, "middle", "600", "votre portefeuille"))
	b.WriteString(sTxt(79, 200, 8.5, figMuted, "middle", "400", "réel en €, IPCH"))
	b.WriteString(sTxt(79, 214, 8.5, figMuted, "middle", "400", "poids courants"))

	// Track 1 (top): direct empirical bypass into Historical windows & Block bootstrap.
	b.WriteString(sTxt(294, 124, 9.5, figBlue, "middle", "600", "Circuit empirique (données propres)"))
	b.WriteString(sTxt(294, 138, 8.5, figMuted, "middle", "400", "court-circuite curseurs, blending et ancre CAPE"))
	b.WriteString(line(134, 146, 454, 146, figBlue, 1.6))
	b.WriteString(line(454, 126, 454, 166, figBlue, 1.6))
	b.WriteString(arrow(454, 126, cardX-1, 126, figBlue, 1.6, ""))
	b.WriteString(arrow(454, 166, cardX-1, 166, figBlue, 1.6, ""))

	// Track 2 (middle): parametric calibration chain (Fit -> Blend -> Optional CAPE).
	b.WriteString(sTxt(298, 190, 9.5, figDeep, "middle", "600", "Circuit paramétrique (statistiques ajustées)"))
	b.WriteString(arrow(134, 234, 151, 234, figDeep, 1.6, ""))

	b.WriteString(pipeBox(152, 200, 78, 68, figDeepWash, figAccent, ""))
	b.WriteString(sTxt(191, 221, 9.5, figInk, "middle", "600", "Ajustement"))
	b.WriteString(mTxt(191, 237, 9.5, figDeep, "middle", "600", "μ, σ, df"))
	b.WriteString(sTxt(191, 253, 8.5, figMuted, "middle", "400", "+ curseurs"))

	b.WriteString(arrow(230, 234, 243, 234, figDeep, 1.6, ""))

	b.WriteString(pipeBox(244, 200, 98, 68, figDeepWash, figAccent, ""))
	b.WriteString(sTxt(293, 217, 9.5, figInk, "middle", "600", "Blending prior"))
	b.WriteString(sTxt(293, 231, 8.5, figSoft, "middle", "400", "si hist. &lt; horizon"))
	b.WriteString(sTxt(293, 245, 8.5, figDeep, "middle", "600", "max 50 %"))
	b.WriteString(sTxt(293, 258, 8.0, figMuted, "middle", "400", "(4,5 % · 13 % · df 4)"))

	b.WriteString(arrow(342, 234, 355, 234, figDeep, 1.6, ""))

	b.WriteString(pipeBox(356, 200, 88, 68, figDeepWash, figAccent, "4 3"))
	b.WriteString(sTxt(400, 217, 9.5, figInk, "middle", "600", "Ancre CAPE"))
	b.WriteString(sTxt(400, 230, 8.0, figDeep, "middle", "600", "(optionnelle)"))
	b.WriteString(sTxt(400, 244, 8.5, figSoft, "middle", "400", "remplace μ seul"))
	b.WriteString(sTxt(400, 257, 8.0, figMuted, "middle", "400", "après blending"))

	// Parametric output bus feeding Student-t, Sequence stress and Lost decade.
	b.WriteString(line(444, 234, 456, 234, figDeep, 1.6))
	b.WriteString(line(456, 208, 456, 248, figDeep, 1.6))
	b.WriteString(arrow(456, 208, cardX-1, 208, figDeep, 1.6, ""))
	b.WriteString(arrow(456, 248, cardX-1, 248, figDeep, 1.6, ""))
	b.WriteString(dashLine(456, 248, 456, 322, figBad, 1.5, "4 3"))
	b.WriteString(arrow(456, 322, cardX-1, 322, figBad, 1.5, ""))

	// Track 3 (bottom): external JST 16-country 60/40 record feeding Broad-sample.
	b.WriteString(pipeBox(24, 338, 238, 48, figBadWash, figBad, ""))
	b.WriteString(sTxt(143, 357, 10, figInk, "middle", "600", "Panel JST 16 pays (1870-2020)"))
	b.WriteString(sTxt(143, 373, 9, figSoft, "middle", "400", "portefeuille 60/40 domestique réel"))
	b.WriteString(arrow(262, 362, cardX-1, 362, figBad, 1.6, ""))
	b.WriteString(sTxt(364, 353, 8.5, figBad, "middle", "600", "ignore portefeuille et curseurs"))

	b.WriteString(plateConclusion(414,
		"Quatre colonnes jugent votre portefeuille ; deux crash-tests externes résistent à vos curseurs."))
	b.WriteString(plateFoot(434, []string{
		"Sans portefeuille (mode paramétrique pur), les curseurs entrent sans blending ; les deux colonnes empiriques exigent un panel.",
		"Ancre CAPE : remplace uniquement μ par 1/CAPE + σ²/2 au σ déjà mélangé, sans toucher aux colonnes empiriques ni à broad-sample.",
	}))
	return svg(680, 464, b.String())
}
