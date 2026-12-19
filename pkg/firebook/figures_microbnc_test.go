package firebook

import (
	"math"
	"strings"
	"testing"
)

func TestMicroBncMarginalMath(t *testing.T) {
	// Verify exact agreement with the shared constants of tables_fiscalite_test.go
	// and figures_puma.go.
	if microBncAbatt != microAbattementBNC {
		t.Errorf("abattement %.2f != %.2f", microBncAbatt, microAbattementBNC)
	}
	if microBncUrssaf != microCotisBNC2026 {
		t.Errorf("URSSAF rate %.3f != %.3f", microBncUrssaf, microCotisBNC2026)
	}
	if microBncSmicH2026 != smicHoraire2026 {
		t.Errorf("SMIC %.2f != %.2f", microBncSmicH2026, smicHoraire2026)
	}

	// Main case: single rentier, 70 000 EUR taxable capital income, 14 600 EUR micro-BNC.
	base := microBncEval(microBncCA, microBncCapBase)
	if math.Abs(base.Retained-9636) > 1e-6 {
		t.Errorf("retained income %.2f €, want exact 9 636 €", base.Retained)
	}
	if base.Retained <= csmSwitch*csmPASS {
		t.Errorf("retained income %.0f € does not clear 0,2 PASS = %.0f €",
			base.Retained, csmSwitch*csmPASS)
	}
	if got := math.Round(base.URSSAF); got != 3738 {
		t.Errorf("URSSAF %.2f € (rounded %.0f €), want 3 738 €", base.URSSAF, got)
	}
	if got := math.Round(base.NetActivity); got != 10862 {
		t.Errorf("net activity %.2f € (rounded %.0f €), want 10 862 €", base.NetActivity, got)
	}
	if got := math.Round(csm(microBncCapBase, 0)); got != 2988 {
		t.Errorf("csm(70000, 0) = %.2f € (rounded %.0f €), want 2 988 €", csm(microBncCapBase, 0), got)
	}
	if got := csm(microBncCapBase, base.Retained); got != 0 {
		t.Errorf("csm(70000, 9636) = %.2f €, want exact 0 €", got)
	}
	if got := math.Round(base.CSMSaved); got != 2988 {
		t.Errorf("CSM saved %.2f €, want 2 988 €", base.CSMSaved)
	}
	if got := math.Round(base.TotalKept); got != 13850 {
		t.Errorf("total kept %.2f € (rounded %.0f €), want 13 850 €", base.TotalKept, got)
	}
	if got := math.Round(base.KeptPct); got != 95 {
		t.Errorf("kept pct %.2f %% (rounded %.0f %%), want 95 %%", base.KeptPct, got)
	}
	if base.Quarters != 4 {
		t.Errorf("validated quarters = %d, want 4", base.Quarters)
	}

	// Secondary case: 120 000 EUR capital income (high PV year -> 117 % retained!).
	high := microBncEval(microBncCA, microBncCapHigh)
	if got := math.Round(high.CSMSaved); got != 6238 {
		t.Errorf("CSM saved at 120k = %.2f € (rounded %.0f €), want 6 238 €", high.CSMSaved, got)
	}
	if got := math.Round(high.TotalKept); got != 17100 {
		t.Errorf("total kept at 120k = %.2f € (rounded %.0f €), want 17 100 €", high.TotalKept, got)
	}
	if got := math.Round(high.KeptPct); got != 117 {
		t.Errorf("kept pct at 120k = %.2f %% (rounded %.0f %%), want 117 %%", high.KeptPct, got)
	}

	// Cross-check prose anchors in taxe-puma.md.
	art := bookArticle(t, "taxe-puma")
	for _, want := range []string{"48 060 €", "9 612 €", "14 600 €", "25,6 %", "3 740 €", "10 860 €"} {
		if !strings.Contains(art, want) {
			t.Errorf("taxe-puma.md no longer contains %q", want)
		}
	}
}

func TestMicroBncMarginalPlateRenders(t *testing.T) {
	s := figMicroBncMarginal()
	checkValidSVGXML(t, s)
	checkNoBannedSVGTokens(t, s)

	for _, want := range []string{
		"+14 600 €",
		figMinus + "3 738 €",
		"+2 988 €",
		"13 850 €",
		"95 %",
		"net d'activité : 10 862 €",
		"+ 4 trimestres retraite validés",
		"17 100 €",
		"117 % des recettes !",
		"+6 238 € PUMa",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("micro-bnc plate missing %q", want)
		}
	}
}
