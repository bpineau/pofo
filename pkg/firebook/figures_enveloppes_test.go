package firebook

import (
	"math"
	"strings"
	"testing"
)

// The enveloppes-francaises plate draws nothing but the arithmetic of the rates
// in force on 1 January 2026. This pins those rates and that arithmetic on every
// friction the article quotes in prose, so plate and article can never drift
// apart: change one and this test fails.

// The rates themselves, as the tax reference set gives them (LFSS 2026 art. 12
// for the social levies, art. 125-0 A CGI for the assurance-vie). A rate is
// never quoted from memory, and the plate's footnote states the same six.
func TestEnvelopeRates2026(t *testing.T) {
	for _, tc := range []struct {
		name      string
		got, want float64
	}{
		{"prélèvements sociaux PEA et CTO", socialLevies2026, 0.186},
		{"prélèvements sociaux assurance-vie", socialLeviesAV2026, 0.172},
		{"IR du PFU", pfuIncomeTax, 0.128},
		{"IR assurance-vie après 8 ans", avIncomeTax8Y, 0.075},
		{"abattement couple", avAllowanceCouple, 9200},
		{"abattement célibataire", avAllowanceSingle, 4600},
		// The three slopes the article names: 18,6 %, 31,4 % and 24,7 %.
		{"pente PEA", peaSlope, 0.186},
		{"pente CTO", ctoSlope, 0.314},
		{"pente assurance-vie", avSlope, 0.247},
	} {
		if math.Abs(tc.got-tc.want) > 1e-9 {
			t.Errorf("%s: %.4f, attendu %.4f", tc.name, tc.got, tc.want)
		}
	}
	// The assurance-vie was excluded from the LFSS 2026 rise, which is the whole
	// reason its slope is not built on 18,6 %.
	if socialLeviesAV2026 >= socialLevies2026 {
		t.Error("l'assurance-vie doit rester sous le taux relevé par la LFSS 2026")
	}
}

// Every friction the article states, recomputed from the rates.
func TestEnvelopeFrictionsMatchTheArticle(t *testing.T) {
	// "Le taux effectif d'un retrait vaut 18,6 % de la fraction de plus-value.
	// Pour un PEA qui a doublé, cela fait environ 9,3 % de friction sur le flux."
	if got := 0.5 * peaSlope; math.Abs(got-0.093) > 1e-4 {
		t.Errorf("PEA doublé: %.3f, l'article dit 9,3 %%", got)
	}
	// "La friction démarre alors à 3-8 % du flux" for a CTO whose PMP is still
	// close to the price, that is 10 to 25 % of gain inside each sale.
	if lo, hi := 0.10*ctoSlope, 0.25*ctoSlope; lo < 0.03 || hi > 0.08 {
		t.Errorf("CTO jeune: %.3f à %.3f, l'article dit 3 à 8 %%", lo, hi)
	}
	// The two readings the plate spells out under the traces.
	if got := 0.20 * ctoSlope; math.Abs(got-0.0628) > 1e-4 {
		t.Errorf("CTO à 20 %% de gain: %.4f, la planche dit 6,3 %%", got)
	}
	if got := 0.80 * avSlope; math.Abs(got-0.1976) > 1e-4 {
		t.Errorf("assurance-vie à 80 %% de gain: %.4f, la planche dit 19,8 %%", got)
	}

	// The couple of the assurance-vie section: 30 000 € redeemed from a contract
	// with 40 % of gain. The allowance covers the income tax and nothing else,
	// so 210 € of IR and 2 064 € of social levies are due, a 7,6 % friction.
	const redeem, gainShare = 30000.0, 0.40
	gain := gainShare * redeem
	if math.Abs(gain-12000) > 1 {
		t.Errorf("quote-part de gains %.0f €, l'article dit 12 000 €", gain)
	}
	ir := avIncomeTax8Y * (gain - avAllowanceCouple)
	ps := socialLeviesAV2026 * gain
	if math.Abs(ir-210) > 1 || math.Abs(ps-2064) > 1 {
		t.Errorf("IR %.0f € et PS %.0f €, l'article dit 210 € et 2 064 €", ir, ps)
	}
	if got := avFriction(gainShare, redeem, avAllowanceCouple); math.Abs(got-0.0758) > 5e-4 {
		t.Errorf("friction du couple: %.4f, l'article dit 7,6 %%", got)
	}
	// "contre 9,9 % sans abattement", and the allowance is worth 690 € a year.
	if got := gain * avSlope / redeem; math.Abs(got-0.0988) > 5e-4 {
		t.Errorf("friction sans abattement: %.4f, l'article dit 9,9 %%", got)
	}
	if worth := avIncomeTax8Y * avAllowanceCouple; math.Abs(worth-690) > 1 {
		t.Errorf("l'abattement vaut %.0f €, l'article dit 690 €", worth)
	}
}

// The ::: exemple block of the article, line by line: the same 55 000 € of
// spending, drawn from one envelope (A) or from organised envelopes (B), both
// during a bridge year (CTO before PEA at barème TMI 0 %) and once pensions
// close the low brackets (PFU fallback with PEA taking the relay).
func TestEnvelopeHouseholdExample(t *testing.T) {
	const need, gainShare = 55000.0, 0.45

	// Organisation A, everything in a CTO at PFU: "une friction de 14 % environ
	// (14,1 %). Il faut vendre 64 000 € environ, pour 9 000 € d'impôts par an."
	friction := gainShare * ctoSlope
	if math.Abs(friction-0.1413) > 5e-4 {
		t.Errorf("friction CTO: %.4f, l'article dit 14,1 %%", friction)
	}
	soldA := need / (1 - friction)
	taxA := soldA - need
	if math.Abs(soldA-64000) > 500 || math.Abs(taxA-9000) > 500 {
		t.Errorf("organisation A: %.0f € vendus pour %.0f € d'impôt, l'article dit 64 000 € et 9 000 €", soldA, taxA)
	}

	// Shared AV redemption of Organisation B: 20 000 € -> 9 000 € of gains
	// under the 9 200 € couple allowance -> 0 € IR and 1 548 € (~1 550 €) of PS.
	avGross := 20000.0
	avTax := avFriction(gainShare, avGross, avAllowanceCouple) * avGross
	if math.Abs(avTax-1550) > 5 {
		t.Errorf("rachat d'assurance-vie: %.0f € d'impôt, l'article dit 1 550 €", avTax)
	}
	if ir := math.Max(0, gainShare*avGross-avAllowanceCouple); ir != 0 {
		t.Errorf("la quote-part imposable à l'IR vaut %.0f €, l'article la dit nulle", ir)
	}
	avNet := avGross - avTax
	if math.Abs(avNet-18450) > 10 {
		t.Errorf("net d'assurance-vie: %.0f €, l'article dit 18 450 €", avNet)
	}

	// Organisation B (bridge year): CTO before PEA, PEA kept intact in its
	// fiscal greenhouse. Remaining net 36 550 € sold from CTO at barème (TMI 0 %,
	// PS 18,6 % only): ~39 900 € gross (~18 000 € gain), ~3 340 € PS -> ~4 900 €
	// total tax (~8,2 % of 59 900 € sold).
	remNet := need - avNet
	ctoBridgeFriction := gainShare * socialLevies2026
	ctoBridgeGross := remNet / (1 - ctoBridgeFriction)
	ctoBridgeTax := ctoBridgeGross - remNet
	if math.Abs(ctoBridgeGross-39900) > 100 || math.Abs(ctoBridgeTax-3340) > 20 {
		t.Errorf("pont CTO au barème: %.0f € vendus pour %.0f € de PS, l'article dit 39 900 € et 3 340 €",
			ctoBridgeGross, ctoBridgeTax)
	}
	taxBridge := avTax + ctoBridgeTax
	soldBridge := avGross + ctoBridgeGross
	if math.Abs(taxBridge-4900) > 50 || math.Abs(soldBridge-59900) > 100 {
		t.Errorf("pont B: %.0f € d'impôt sur %.0f € vendus, l'article dit 4 900 € et 59 900 €", taxBridge, soldBridge)
	}
	if got := taxBridge / soldBridge; math.Abs(got-0.082) > 2e-3 {
		t.Errorf("friction totale du pont B: %.4f, l'article dit 8,2 %%", got)
	}

	// Organisation B (PFU fallback when low brackets are closed or PUMa bites):
	// 20 000 € AV (1 550 €) + 28 000 € PEA (2 340 €) + CTO at PFU.
	peaGross := 28000.0
	peaTax := peaGross * gainShare * peaSlope
	if math.Abs(peaTax-2340) > 10 {
		t.Errorf("PEA: %.0f € d'impôt, l'article dit 2 340 €", peaTax)
	}
	remPFUNet := need - avNet - (peaGross - peaTax)

	// Mature CTO (45 % gain): 12 700 € gross, 1 800 € tax -> 5 700 € total
	// (9,4 % of 60 700 €), ~3 400 €/yr saved -> ~140 000 € capitalized over 30y at 2 % real.
	ctoMatureGross := remPFUNet / (1 - gainShare*ctoSlope)
	ctoMatureTax := ctoMatureGross - remPFUNet
	taxMature := avTax + peaTax + ctoMatureTax
	soldMature := avGross + peaGross + ctoMatureGross
	if math.Abs(ctoMatureGross-12700) > 50 || math.Abs(ctoMatureTax-1800) > 20 {
		t.Errorf("CTO mûr: %.0f € vendus pour %.0f € d'impôt, l'article dit 12 700 € et 1 800 €",
			ctoMatureGross, ctoMatureTax)
	}
	if math.Abs(taxMature-5700) > 50 || math.Abs(soldMature-60700) > 50 {
		t.Errorf("repli B mûr: %.0f € d'impôt sur %.0f € vendus, l'article dit 5 700 € et 60 700 €",
			taxMature, soldMature)
	}
	if got := taxMature / soldMature; math.Abs(got-0.094) > 2e-3 {
		t.Errorf("friction totale repli B mûr: %.4f, l'article dit 9,4 %%", got)
	}
	fvFactor := (math.Pow(1.02, 30) - 1) / 0.02
	if gap := taxA - taxMature; math.Abs(gap-3400) > 100 {
		t.Errorf("écart annuel mûr: %.0f €, l'article dit 3 400 €", gap)
	}
	if fv := (taxA - taxMature) * fvFactor; math.Abs(fv-140000) > 5000 {
		t.Errorf("écart capitalisé 30 ans (mûr): %.0f €, l'article dit 140 000 €", fv)
	}

	// Young CTO (20 % gain): 11 600 € gross, 730 € tax -> 4 600 € total
	// (7,8 % of 59 600 €), ~4 400 €/yr saved -> ~180 000 € over 30y at 2 % real.
	ctoYoungGross := remPFUNet / (1 - 0.20*ctoSlope)
	ctoYoungTax := ctoYoungGross - remPFUNet
	taxYoung := avTax + peaTax + ctoYoungTax
	soldYoung := avGross + peaGross + ctoYoungGross
	if math.Abs(ctoYoungGross-11600) > 50 || math.Abs(ctoYoungTax-730) > 20 {
		t.Errorf("CTO jeune: %.0f € vendus pour %.0f € d'impôt, l'article dit 11 600 € et 730 €",
			ctoYoungGross, ctoYoungTax)
	}
	if math.Abs(taxYoung-4600) > 50 || math.Abs(taxYoung/soldYoung-0.078) > 2e-3 {
		t.Errorf("repli B jeune: %.0f € (%.3f), l'article dit 4 600 € et 7,8 %%", taxYoung, taxYoung/soldYoung)
	}
	if fv := (taxA - taxYoung) * fvFactor; math.Abs(fv-180000) > 5000 {
		t.Errorf("écart capitalisé 30 ans (jeune): %.0f €, l'article dit 180 000 €", fv)
	}

	// Pin against the article prose so test and markdown can never drift apart.
	art := bookArticle(t, "enveloppes-francaises")
	for _, want := range []string{
		"4 900 € environ (8,2 % des 59 900 € vendus)",
		"5 700 € (9,4 % des 60 700 € vendus, ou 4 600 € et 7,8 % sur CTO jeune)",
		"140 000 à 180 000 €",
	} {
		if !strings.Contains(art, want) {
			t.Errorf("enveloppes-francaises.md ne dit plus %q", want)
		}
	}
}

// The fourth curve is the only bent one, and it bends exactly where the
// allowance runs out: flat social-levy slope before, full assurance-vie slope
// after, the two halves meeting without a jump.
func TestEnvelopeAllowanceKink(t *testing.T) {
	gStar := avAllowanceExhausted(avRedemption, avAllowanceCouple)
	if math.Abs(gStar-0.368) > 1e-9 {
		t.Errorf("le coude tombe à %.4f de part de gain, attendu 0,368", gStar)
	}
	f := func(g float64) float64 { return avFriction(g, avRedemption, avAllowanceCouple) }

	// Below the kink, the friction is the bare social levies: the allowance
	// never spares them, whatever the article used to claim.
	for _, g := range []float64{0, 0.1, 0.2, gStar} {
		if got := f(g); math.Abs(got-socialLeviesAV2026*g) > 1e-12 {
			t.Errorf("à %.3f de gain: %.5f, attendu %.5f (prélèvements sociaux seuls)", g, got, socialLeviesAV2026*g)
		}
	}
	// Above it, the curve runs parallel to the plain 24,7 % slope, offset by
	// what the allowance saved, and it joins that slope continuously at gStar.
	saved := avIncomeTax8Y * avAllowanceCouple / avRedemption
	for _, g := range []float64{gStar, 0.5, 0.75, 1} {
		if got := f(g); math.Abs(got-(avSlope*g-saved)) > 1e-12 {
			t.Errorf("à %.3f de gain: %.5f, attendu %.5f (pente pleine décalée)", g, got, avSlope*g-saved)
		}
	}
	if left, right := socialLeviesAV2026*gStar, avSlope*gStar-saved; math.Abs(left-right) > 1e-12 {
		t.Errorf("le raccord au coude saute: %.6f contre %.6f", left, right)
	}
	// The slope really does change there, from 17,2 % to 24,7 %.
	const h = 1e-6
	if before, after := (f(gStar)-f(gStar-h))/h, (f(gStar+h)-f(gStar))/h; math.Abs(before-socialLeviesAV2026) > 1e-6 || math.Abs(after-avSlope) > 1e-6 {
		t.Errorf("pentes autour du coude: %.4f puis %.4f, attendu 0,172 puis 0,247", before, after)
	}
	// The couple's curve ends at 21,9 %, the value the plate labels, and stays
	// under the plain assurance-vie everywhere.
	if got := f(1); math.Abs(got-0.2194) > 1e-4 {
		t.Errorf("bout de courbe: %.4f, la planche dit 21,9 %%", got)
	}
	for g := 0.0; g <= 1.0001; g += 0.05 {
		if f(g) > avSlope*g+1e-12 {
			t.Errorf("à %.2f de gain, l'abattement coûte plus cher que son absence", g)
		}
	}
}

// The plate itself: the id is registered, and it says what it must say.
func TestFrictionsEnveloppesPlate(t *testing.T) {
	svg := figFrictionsEnveloppes()
	for _, want := range []string{
		"31,4 %", "24,7 %", "21,9 %", "18,6 %", // the four end labels
		"1er janvier 2026",                // the reference year
		"impôt payé, en % du flux retiré", // the unambiguous y axis
		"jamais les prélèvements sociaux", // what the allowance does not buy
		"part de gain dans le retrait",    // the x axis
		"hors abattement",                 // clarifies the 19,8 % comparison
		"par assuré",                      // clarifies the 150 000 € threshold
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
	if figures["frictions-enveloppes"] == nil {
		t.Error("la planche n'est pas enregistrée sous frictions-enveloppes")
	}
}
