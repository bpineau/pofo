package firebook

import (
	"encoding/xml"
	"strings"
	"testing"
)

func TestPipelinePlateRendersAndMatchesArchitecture(t *testing.T) {
	svg := figPipelinePofo()
	if !strings.HasPrefix(svg, "<svg viewBox=") {
		t.Fatal("the pipeline plate must render an SVG")
	}
	var doc any
	if err := xml.Unmarshal([]byte(svg), &doc); err != nil {
		t.Fatalf("pipeline SVG is not valid XML: %v", err)
	}
	for _, banned := range []string{
		"\u2014", "\u2013", "\u2018", "\u2019", "\u201c", "\u201d",
		"rgba(", "opacity", "linearGradient", "rotate(",
	} {
		if strings.Contains(svg, banned) {
			t.Errorf("the pipeline plate uses banned token %q", banned)
		}
	}
	for _, want := range []string{
		"Panel mensuel",
		"Ajustement",
		"Blending prior",
		"max 50 %",
		"Ancre CAPE",
		"remplace μ seul",
		"après blending",
		"Fenêtres historiques",
		"Bootstrap par blocs",
		"Student-t",
		"Stress de séquence",
		"Décennie perdue",
		"Échantillon mondial",
		"Panel JST 16 pays (1870-2020)",
		"60/40 domestique réel",
		"4 modèles de votre portefeuille",
		"2 crash-tests externes",
		"ignore portefeuille et curseurs",
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("the pipeline plate is missing label %q", want)
		}
	}
}

func TestPipelineAgreesWithItsArticle(t *testing.T) {
	art := bookArticle(t, "la-machine-pofo")
	for _, want := range []string{
		"Jorda-Schularick-Taylor",
		"60/40 domestique",
		"sans dépasser 50/50",
		"L'ancre CAPE s'applique **après** le mélange",
		"μ − 0,8 σ",
	} {
		if !strings.Contains(art, want) {
			t.Errorf("la-machine-pofo no longer says %q", want)
		}
	}
}
