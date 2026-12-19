package firebook

import (
	"math"
	"strings"
	"testing"
)

// The taxe-puma plate draws nothing but the closed formula of article D. 380-1.
// This pins both the single-person formula and the married/PACS couple formula
// on every amount the article quotes in prose, so figure and article can never
// drift apart: change one and this test fails.
func TestCSMMatchesTheArticle(t *testing.T) {
	for _, tc := range []struct {
		name             string
		capital, activit float64
		want, tol        float64
	}{
		// "Une personne seule sans activité avec 60 000 € [...] paie une CSM ≈ 2 340 €/an"
		{"personne seule, 60 k€", 60000, 0, 2340, 5},
		// "Avec 120 000 €, [...] elle grimpe à ≈ 6 240 €"
		{"personne seule, 120 k€", 120000, 0, 6240, 5},
		// "pour une personne seule aux mêmes 70 000 €, la facture monterait à ~3 000 €/an"
		{"personne seule, 70 k€", 70000, 0, 3000, 15},
		// "Le maximum théorique par personne, assiette plafonnée, atteint ~23 400 €/an"
		{"assiette plafonnée", 10 * csmPASS, 0, 23400, 40},
		// "Environ 9 600 €/an de revenus d'activité annulent la CSM intégralement"
		{"au seuil exact", 120000, csmSwitch * csmPASS, 0, 0},
		// below the franchise, nothing is owed whatever the activity
		{"sous la franchise", 24000, 0, 0, 0},
	} {
		if got := csm(tc.capital, tc.activit); math.Abs(got-tc.want) > tc.tol {
			t.Errorf("%s: CSM %.0f €, l'article dit %.0f €", tc.name, got, tc.want)
		}
	}

	// Married/PACS couple rule (art. L. 380-2, D. 380-1 and D. 380-2 CSS):
	// Léa & Sam share joint capital 50/50, each with their own 0,5 PASS
	// franchise (48 060 € combined), and one spouse above 0,2 PASS exempts both.
	// - Version A (70 000 € joint, 0 activity): 2 * 713 = 1 426 €/an -> ~17 100 € over 12y
	// - Version B (32 000 € joint, 0 activity): 16 000 € each < 24 030 € -> 0 €/an
	// - Version C (70 000 € joint, Sam at 15 000 * 0.66 = 9 900 €): 0 €/an for both
	verA := csmCouple(70000, 0, 0)
	if math.Abs(verA-1426.10) > 1 {
		t.Errorf("couple version A (70 k€): CSM %.2f €/an, attendu 1 426 €/an", verA)
	}
	if bridgeA := 12 * verA; math.Abs(bridgeA-17100) > 50 {
		t.Errorf("couple version A sur 12 ans: %.0f €, l'article dit ~17 100 €", bridgeA)
	}
	if verB := csmCouple(32000, 0, 0); verB != 0 {
		t.Errorf("couple version B (32 k€): CSM %.2f €/an, attendu 0 €", verB)
	}
	if verC := csmCouple(70000, 0, 15000*(1-microAbattementBNC)); verC != 0 {
		t.Errorf("couple version C (Sam ~9 900 €): CSM %.2f €/an, attendu 0 €", verC)
	}
	// Single-person comparison mentioned in the same example (~36 000 € over 12y).
	if singleBridge := 12 * csm(70000, 0); math.Abs(singleBridge-36000) > 500 {
		t.Errorf("personne seule sur 12 ans (70 k€): %.0f €, l'article dit ~36 000 €", singleBridge)
	}

	// The thresholds the plate labels, and the rounded values the article gives
	// them ("~9 600 €/an", "~24 000 €/an", "~384 000 €").
	if got := csmSwitch * csmPASS; math.Abs(got-9612) > 0.5 {
		t.Errorf("seuil d'activité %.0f €, attendu 9 612 €", got)
	}
	if got := csmFranchise * csmPASS; math.Abs(got-24030) > 0.5 {
		t.Errorf("franchise %.0f €, attendu 24 030 €", got)
	}
	if got := csmBaseCap * csmPASS; math.Abs(got-384480) > 0.5 {
		t.Errorf("plafond d'assiette %.0f €, attendu 384 480 €", got)
	}

	// "trois années à 40 k€ de revenus du capital paient moins qu'une année à
	// 120 k€", the spreading argument of parade n° 2.
	if spread, once := 3*csm(40000, 0), csm(120000, 0); spread >= once {
		t.Errorf("étalement %.0f € contre %.0f € en une fois, l'article dit l'inverse", spread, once)
	}

	// The taper is linear and hits zero exactly at the threshold, never below.
	half := csm(120000, csmSwitch*csmPASS/2)
	if math.Abs(half-csm(120000, 0)/2) > 0.5 {
		t.Errorf("décote non linéaire: %.1f € à la moitié du seuil", half)
	}
	if got := csm(1e9, 2*csmSwitch*csmPASS); got != 0 {
		t.Errorf("CSM %.0f € au double du seuil d'activité, attendu 0", got)
	}

	// Pin the couple example against taxe-puma.md.
	art := bookArticle(t, "taxe-puma")
	for _, want := range []string{
		"1 426 €/an", "17 100 €", "0 €/an", "48 060 €",
	} {
		if !strings.Contains(art, want) {
			t.Errorf("taxe-puma.md ne dit plus %q", want)
		}
	}
}

// The plate's fill ramp must be a monotone set of distinct SOLID hex steps, and
// the SVG must be free of the two things crengine paints solid black.
func TestPumaPlateRamp(t *testing.T) {
	seen := map[string]bool{}
	last := -1.0
	for _, s := range csmSteps {
		if seen[s.fill] {
			t.Errorf("step %s appears twice in the ramp", s.fill)
		}
		seen[s.fill] = true
		if !strings.HasPrefix(s.fill, "#") || len(s.fill) != 7 {
			t.Errorf("step %q is not a solid hex", s.fill)
		}
		if s.upTo <= last {
			t.Errorf("step bounds are not increasing at %v", s.upTo)
		}
		last = s.upTo
	}

	svg := figPumaInterrupteur()
	for _, banned := range []string{"rgba", "opacity", "\u2014", "\u2013", "linearGradient", "rotate("} {
		if strings.Contains(svg, banned) {
			t.Errorf("the plate contains %q", banned)
		}
	}
	for _, want := range []string{"personne seule", "Couple marié ou pacsé", "2 × 0,5 PASS", "48 060 €"} {
		if !strings.Contains(svg, want) {
			t.Errorf("the plate does not carry %q", want)
		}
	}
	// Every cell above the franchise and left of the switch is painted, and no
	// cell beyond the switch is: 40 of the 120 cells are blank by law.
	painted := strings.Count(svg, "<rect")
	if want := 80 + len(csmSteps); painted != want {
		t.Errorf("%d rects in the plate, expected %d cells plus %d key steps", painted, 80, len(csmSteps))
	}
	if figures["puma-interrupteur"] == nil {
		t.Error("puma-interrupteur is not registered in figures.go")
	}

	// The grid is sized so both legal thresholds land on a cell boundary, which
	// is what lets the hairlines sit flush with the fill and the blank zones be
	// exactly the zones the law describes. Keep it that way.
	colW, rowH := pumaActMax/pumaCols, pumaCapMax/pumaRows
	if off := math.Mod(csmSwitch*csmPASS, colW); off > 20 && colW-off > 20 {
		t.Errorf("le seuil d'activité tombe à %.0f € d'un bord de colonne", math.Min(off, colW-off))
	}
	if off := math.Mod(csmFranchise*csmPASS, rowH); off > 50 && rowH-off > 50 {
		t.Errorf("la franchise tombe à %.0f € d'un bord de ligne", math.Min(off, rowH-off))
	}
}

func TestFrSpace(t *testing.T) {
	for _, tc := range []struct {
		in   float64
		want string
	}{{0, "0"}, {500, "500"}, {2400, "2 400"}, {9612, "9 612"}, {384480, "384 480"}} {
		if got := frSpace(tc.in); got != tc.want {
			t.Errorf("frSpace(%.0f) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
