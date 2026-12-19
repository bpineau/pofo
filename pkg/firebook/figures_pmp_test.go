package firebook

import (
	"math"
	"strings"
	"testing"
)

// The flat-tax-et-imposition plate draws one closed formula, rate × (1 − PMP /
// cours), against time. This recomputes every number it shows and every year it
// names, so plate, formula and article can never drift apart.

// The readings quoted by the article and the plate: at 5 % real (0 % inflation)
// a CTO at PFU takes ~12,1 % of the flow after 10 years and ~24,1 % after 30;
// adding 2 % inflation (7,1 % nominal) raises those to ~15,6 % and ~27,4 %.
func TestPmpDriftMatchesTheQuotedReadings(t *testing.T) {
	svg := figFrictionDerivePmp()
	for _, tc := range []struct {
		name   string
		growth float64
		years  int
		want   float64
	}{
		{"0 % infl, 10 ans", pmpRealGrowth, 10, 0.1212},
		{"0 % infl, 30 ans", pmpRealGrowth, 30, 0.2413},
		{"+2 % infl, 10 ans", pmpNominalGrowth(), 10, 0.1559},
		{"+2 % infl, 30 ans", pmpNominalGrowth(), 30, 0.2739},
	} {
		got := ctoSlope * gainFractionLump(float64(tc.years), tc.growth)
		if math.Abs(got-tc.want) > 5e-4 {
			t.Errorf("%s: %.4f, la planche dit %.4f", tc.name, got, tc.want)
		}
		if lbl := pctFR(got); !strings.Contains(svg, lbl) {
			t.Errorf("la planche ne porte pas %q (%s)", lbl, tc.name)
		}
	}
	// The gain fraction is the whole mechanism: a line bought yesterday carries
	// no gain, so it is extracted almost free.
	if got := gainFractionLump(0, pmpRealGrowth); got != 0 {
		t.Errorf("part de gain à l'achat: %.4f, attendu 0", got)
	}
	if got := ctoSlope * gainFractionLump(3, pmpRealGrowth); got > 0.05 {
		t.Errorf("friction à trois ans: %.4f, la planche la dit sous 5 %%", got)
	}
	// Pin the inflation-adjusted readings against the article caption.
	art := bookArticle(t, "flat-tax-et-imposition")
	for _, want := range []string{"15,6 % à 10 ans", "27,4 % à 30 ans"} {
		if !strings.Contains(art, want) {
			t.Errorf("flat-tax-et-imposition.md ne dit plus %q", want)
		}
	}
}

// Every curve climbs, never falls, and converges to the rate it is drawn for:
// the plateau is the nominal rate, reached only when the PMP has become
// negligible against the price.
func TestPmpDriftPlateaux(t *testing.T) {
	for _, rate := range []float64{ctoSlope, peaSlope} {
		if got := rate * gainFractionLump(500, pmpRealGrowth); math.Abs(got-rate) > 1e-6 {
			t.Errorf("plateau de l'achat unique: %.6f, attendu %.6f", got, rate)
		}
		if got := rate * gainFractionRegular(500, pmpRealGrowth); math.Abs(got-rate) > 1e-3 {
			t.Errorf("plateau des versements: %.6f, attendu %.6f", got, rate)
		}
		prev := -1.0
		for y := 0; y <= pmpMaxYears; y++ {
			for _, f := range []float64{rate * gainFractionLump(float64(y), pmpRealGrowth), rate * gainFractionRegular(y, pmpRealGrowth)} {
				if f > rate+1e-12 {
					t.Errorf("à %d ans, la friction %.4f dépasse son plafond %.4f", y, f, rate)
				}
			}
			if cur := rate * gainFractionLump(float64(y), pmpRealGrowth); cur < prev {
				t.Errorf("la courbe redescend à %d ans", y)
			} else {
				prev = cur
			}
		}
	}
	// The plate names both asymptotes explicitly as rates on gains.
	svg := figFrictionDerivePmp()
	for _, want := range []string{"plafond du PFU : 31,4 % (sur gains)", "plafond du PEA : 18,6 % (sur gains)"} {
		if !strings.Contains(svg, want) {
			t.Errorf("la planche ne porte pas %q", want)
		}
	}
}

// The dashed variant: one constant contribution a year keeps pulling the PMP
// back towards the price, so the drift is slower at every anniversary but the
// first, where the two histories are still the same single purchase.
func TestPmpRegularContributionsSlowTheDrift(t *testing.T) {
	if lump, reg := gainFractionLump(1, pmpRealGrowth), gainFractionRegular(1, pmpRealGrowth); math.Abs(lump-reg) > 1e-12 {
		t.Errorf("à un an: %.6f contre %.6f, les deux histoires sont identiques", lump, reg)
	}
	for y := 2; y <= 120; y++ {
		lump := gainFractionLump(float64(y), pmpRealGrowth)
		reg := gainFractionRegular(y, pmpRealGrowth)
		if reg >= lump {
			t.Errorf("à %d ans: versements %.6f, achat unique %.6f, l'apport doit freiner la dérive", y, reg, lump)
		}
		if reg <= 0 || reg >= 1 {
			t.Errorf("à %d ans, part de gain hors bornes: %.6f", y, reg)
		}
	}
	// The two end labels the plate carries, at thirty-five years.
	if got := peaSlope * gainFractionLump(pmpMaxYears, pmpRealGrowth); math.Abs(got-0.1523) > 5e-4 {
		t.Errorf("PEA à %d ans: %.4f, la planche dit 15,2 %%", pmpMaxYears, got)
	}
	if got := peaSlope * gainFractionRegular(pmpMaxYears, pmpRealGrowth); math.Abs(got-0.1174) > 5e-4 {
		t.Errorf("PEA alimenté à %d ans: %.4f, la planche dit 11,7 %%", pmpMaxYears, got)
	}
}

// The 15-25 % calibration band is a TAX-ON-GAINS slider, NOT a tax-on-flow
// band. Converted honestly into flow units (rate * gainFraction), it forms a
// rising wedge that brackets the mature PEA at every year and stays strictly
// below 15-25 % of the flow: ~6 to 10 % of flow at 10 years, ~12 to 19 % at 30.
func TestPmpDriftCrossesTheCalibrationBand(t *testing.T) {
	g10 := gainFractionLump(10, pmpRealGrowth)
	g30 := gainFractionLump(30, pmpRealGrowth)
	if lo, hi := mixedRateLow*g10, mixedRateHigh*g10; math.Abs(lo-0.058) > 2e-3 || math.Abs(hi-0.097) > 2e-3 {
		t.Errorf("à 10 ans la zone 15-25 %% sur gains prélève %.3f-%.3f du flux, la planche dit 6 à 10 %%", lo, hi)
	}
	if lo, hi := mixedRateLow*g30, mixedRateHigh*g30; math.Abs(lo-0.115) > 2e-3 || math.Abs(hi-0.192) > 2e-3 {
		t.Errorf("à 30 ans la zone 15-25 %% sur gains prélève %.3f-%.3f du flux, la planche dit 12 à 19 %%", lo, hi)
	}
	// For every finite horizon, the wedge brackets the mature PEA curve and sits
	// strictly below the CTO curve (both 0 % and +2 % inflation).
	for y := 1; y <= pmpMaxYears; y++ {
		g := gainFractionLump(float64(y), pmpRealGrowth)
		lo, hi := mixedRateLow*g, mixedRateHigh*g
		pea := peaSlope * g
		cto := ctoSlope * g
		if pea < lo || pea > hi {
			t.Errorf("à %d ans le PEA (%.4f) sort de la zone flux [%.4f, %.4f]", y, pea, lo, hi)
		}
		if cto <= hi {
			t.Errorf("à %d ans le CTO (%.4f) devrait rester au-dessus du haut de zone (%.4f)", y, cto, hi)
		}
		if hi >= mixedRateHigh {
			t.Errorf("à %d ans la friction flux (%.4f) ne peut pas atteindre le taux sur gains (%.2f)", y, hi, mixedRateHigh)
		}
	}
	// The slider rates themselves still bracket the mature PEA rate under PFU.
	if mixedRateLow > peaSlope || peaSlope > mixedRateHigh {
		t.Errorf("la fourchette %.2f-%.2f n'encadre plus le taux du PEA (%.3f)", mixedRateLow, mixedRateHigh, peaSlope)
	}
	if ctoSlope <= mixedRateHigh {
		t.Errorf("le PFU (%.3f) devrait rester au-dessus de la fourchette", ctoSlope)
	}
}

// The plate itself: registered, honest about its hypotheses, and free of what
// crengine cannot render.
func TestFrictionDerivePmpPlate(t *testing.T) {
	svg := figFrictionDerivePmp()
	for _, want := range []string{
		"28,6 %", "25,7 %", "15,2 %", "11,7 %", // the four end labels
		"15,6 %", "27,4 %", // +2 % inflation readings at 10 and 30 years
		"impôt payé pour 100 € de flux extrait", // the y axis, in flow terms
		"années depuis l'achat de la ligne",     // the x axis, in years
		"1er janvier 2026",                      // the reference year of the rates
		"2 % d'inflation",                       // explicit inflation note
		"deux unités distinctes",                // separates tax-on-gains vs tax-on-flow
		"6 à 10 % du flux à 10 ans, 12 à 19 % à 30 ans",
		"zone curseur 15-25 %",
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("la planche ne contient pas %q", want)
		}
	}
	if strings.Contains(svg, "rgba(") || strings.Contains(svg, "opacity") {
		t.Error("la planche utilise rgba ou opacity, que crengine peint en noir")
	}
	if strings.ContainsRune(svg, '\u2014') || strings.ContainsRune(svg, '\u2013') {
		t.Error("tiret cadratin ou demi-cadratin dans la planche")
	}
	if figures["friction-derive-pmp"] == nil {
		t.Error("la planche n'est pas enregistrée sous friction-derive-pmp")
	}
}
