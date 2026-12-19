package firebook

import (
	"encoding/xml"
	"math"
	"strings"
	"testing"
)

func TestBufferCycleStateMachineRules(t *testing.T) {
	pts := bufCycleRun()
	at := func(year float64) bufCyclePoint {
		i := int(math.Round(year * float64(bufCycleStepsPerYr)))
		if i < 0 || i >= len(pts) {
			t.Fatalf("year %.1f out of bounds", year)
		}
		return pts[i]
	}

	// Starts at 2.5 years and stays intact before crossing -15 %.
	if got := at(0).buf; math.Abs(got-2.5) > 1e-6 {
		t.Errorf("t=0 buffer = %.2f, want 2.5", got)
	}
	// At t=2.3, drawdown is between -10 % and -15 % on the way DOWN: must NOT draw yet.
	pDown := at(2.3)
	if pDown.dd >= -0.10 || pDown.dd <= -0.15 {
		t.Fatalf("t=2.3 dd = %.3f, expected in (-0.15, -0.10)", pDown.dd)
	}
	if pDown.state != bufStateHold {
		t.Errorf("t=2.3 (descending, dd=%.1f%%) state = %v, want Hold", pDown.dd*100, pDown.state)
	}

	// Enters buffer draw at -15 % (t=2.7) and stays in draw across -15 % on the way UP (hysteresis!).
	if got := at(2.7).state; got != bufStateDraw {
		t.Errorf("t=2.7 (-15%% trigger) state = %v, want Draw", got)
	}
	pUp := at(4.3)
	if pUp.dd >= -0.10 || pUp.dd <= -0.15 {
		t.Fatalf("t=4.3 dd = %.3f, expected in (-0.15, -0.10)", pUp.dd)
	}
	if pUp.state != bufStateDraw {
		t.Errorf("t=4.3 (ascending hysteresis band, dd=%.1f%%) state = %v, want Draw", pUp.dd*100, pUp.state)
	}

	// Exits draw at -10 % (t=4.5) and stays flat in dead band (-10 % to -5 %) without refilling.
	if got := at(4.5).state; got != bufStateHold {
		t.Errorf("t=4.5 (-10%% hysteresis exit) state = %v, want Hold", got)
	}
	if got := at(4.5).buf; math.Abs(got-0.7) > 0.05 {
		t.Errorf("t=4.5 depleted buffer = %.2f, want ~0.7", got)
	}
	if math.Abs(at(5.5).buf-at(4.5).buf) > 1e-6 {
		t.Errorf("buffer moved during dead band: %.3f -> %.3f", at(4.5).buf, at(5.5).buf)
	}

	// Never refills while drawdown is below -5 %, refills at +20 %/yr once above -5 %.
	for _, p := range pts {
		if p.state == bufStateRefill && p.dd < bufCycleRefillDD-1e-9 {
			t.Errorf("t=%.1f refilled at dd=%.1f%% (< -5%%)", p.t, p.dd*100)
		}
		if p.state == bufStateRefill && p.t >= bufCycleStopYear-1e-9 {
			t.Errorf("t=%.1f refilled at or after stop year %.0f", p.t, bufCycleStopYear)
		}
	}
	if got := at(7.0).state; got != bufStateRefill {
		t.Errorf("t=7.0 (calm expansion) state = %v, want Refill", got)
	}
	if got := at(10.0).buf; math.Abs(got-1.6) > 0.05 {
		t.Errorf("t=10.0 refilled buffer = %.2f, want ~1.6", got)
	}

	// Year 10 stops refilling and melts buffer smoothly to zero.
	if got := at(10.0).state; got != bufStateMelt {
		t.Errorf("t=10.0 state = %v, want Melt", got)
	}
	if got := at(14.0).buf; got != 0 {
		t.Errorf("t=14.0 buffer = %.3f, want 0 (extinguished)", got)
	}
}

func TestBufferCycleAgreesWithItsArticle(t *testing.T) {
	art := bookArticle(t, "recharger-ou-pas")
	for _, want := range []string{
		"Déclencher à 15 % et désarmer à 10 %",
		"valeur de part",
		"+20 % au-dessus du prélèvement",
		"après l'année 10",
		"buffer fondant",
	} {
		if !strings.Contains(art, want) {
			t.Errorf("recharger-ou-pas no longer says %q", want)
		}
	}
}

func TestBufferCyclePlateRenders(t *testing.T) {
	svg := figBufferCycle()
	if !strings.HasPrefix(svg, "<svg viewBox=") {
		t.Fatal("the buffer-cycle plate must render an SVG")
	}
	var doc any
	if err := xml.Unmarshal([]byte(svg), &doc); err != nil {
		t.Fatalf("buffer-cycle SVG is not valid XML: %v", err)
	}
	for _, banned := range []string{
		"\u2014", "\u2013", "\u2018", "\u2019", "\u201c", "\u201d",
		"rgba(", "opacity", "linearGradient", "rotate(",
	} {
		if strings.Contains(svg, banned) {
			t.Errorf("the buffer-cycle plate uses banned token %q", banned)
		}
	}
	for _, want := range []string{
		"Valeur de part réelle hors flux",
		"on vit sur le buffer",
		"retour sur le portefeuille",
		"recharge en terrain calme (+20 %)",
		"Niveau du buffer",
		"An 10 : arrêt des recharges",
		"(buffer fondant → 0)",
		"2,5 ans",
		"0,7 an",
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("the buffer-cycle plate is missing label %q", want)
		}
	}
}
