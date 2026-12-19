package firebook

import (
	"encoding/xml"
	"io"
	"math"
	"strings"
	"testing"
)

func checkValidSVGXML(t *testing.T, s string) {
	t.Helper()
	if !strings.HasPrefix(s, "<svg ") || !strings.HasSuffix(s, "</svg>") {
		t.Fatalf("SVG missing outer <svg> wrapper")
	}
	dec := xml.NewDecoder(strings.NewReader(s))
	for {
		_, err := dec.Token()
		if err == io.EOF {
			return
		}
		if err != nil {
			t.Fatalf("invalid SVG XML: %v", err)
		}
	}
}

func checkNoBannedSVGTokens(t *testing.T, s string) {
	t.Helper()
	for _, banned := range []string{
		"rgba", "opacity", "linearGradient", "rotate(",
		"\u2014", "\u2013", "\u2018", "\u2019", "\u201c", "\u201d",
	} {
		if strings.Contains(s, banned) {
			t.Errorf("SVG contains banned token %q", banned)
		}
	}
}

func TestMertonLifecycleIdentities(t *testing.T) {
	pts := mertonProfile()
	if got, want := len(pts), mertonAgeEnd-mertonAgeStart+1; got != want {
		t.Fatalf("profile has %d ages, want %d", got, want)
	}

	var (
		minEq     = 2.0
		minEqAge  = -1
		maxFin    = -1.0
		maxFinAge = -1
		maxPen    = -1.0
		maxPenAge = -1
		eqAt47    float64
		eqAt67    float64
		eqAt85    float64
	)

	for _, p := range pts {
		// Exact total-wealth accounting identity: W_tot = H + P + F.
		if diff := math.Abs(p.Total - (p.Human + p.Pension + p.Financial)); diff > 1e-9 {
			t.Errorf("age %d: W_tot=%.6f != H+P+F=%.6f", p.Age, p.Total, p.Human+p.Pension+p.Financial)
		}
		// Exact Merton financial equity share identity: w_fin = min(1, w_merton * W_tot / F).
		wantW := math.Min(1.0, mertonTarget*p.Total/p.Financial)
		if diff := math.Abs(p.EqShare - wantW); diff > 1e-9 {
			t.Errorf("age %d: w_fin=%.6f != min(1, w*W_tot/F)=%.6f", p.Age, p.EqShare, wantW)
		}
		if p.Age >= mertonRetireAge && p.Human != 0 {
			t.Errorf("age %d: human capital must be 0 after retirement, got %.2f", p.Age, p.Human)
		}
		if p.Age < mertonRetireAge && p.Human <= 0 {
			t.Errorf("age %d: human capital must be positive while working, got %.2f", p.Age, p.Human)
		}
		if p.EqShare < minEq {
			minEq = p.EqShare
			minEqAge = p.Age
		}
		if p.Financial > maxFin {
			maxFin = p.Financial
			maxFinAge = p.Age
		}
		if p.Pension > maxPen {
			maxPen = p.Pension
			maxPenAge = p.Age
		}
		switch p.Age {
		case mertonRetireAge:
			eqAt47 = p.EqShare
		case mertonPensionAge:
			eqAt67 = p.EqShare
		case mertonAgeEnd:
			eqAt85 = p.EqShare
		}
	}

	if minEqAge != mertonRetireAge {
		t.Errorf("minimum equity share occurs at age %d (%.1f %%), want retirement age %d",
			minEqAge, minEq*100, mertonRetireAge)
	}
	if maxFinAge != mertonRetireAge {
		t.Errorf("financial capital peaks at age %d, want retirement age %d", maxFinAge, mertonRetireAge)
	}
	if maxPenAge != mertonPensionAge {
		t.Errorf("implicit pension peaks at age %d, want pension age %d", maxPenAge, mertonPensionAge)
	}
	// Early career capped at 100 %, trough near ~65 % at 47, rising back in retirement.
	if pts[0].EqShare != 1.0 {
		t.Errorf("age 25 equity share %.3f, expected 1.0 (capped without leverage)", pts[0].EqShare)
	}
	if eqAt47 < 0.60 || eqAt47 > 0.70 {
		t.Errorf("age 47 trough %.1f %%, expected ~65 %%", eqAt47*100)
	}
	if eqAt67 <= eqAt47 || eqAt85 <= eqAt47 {
		t.Errorf("equity share did not rise back after retirement: 47=%.1f%%, 67=%.1f%%, 85=%.1f%%",
			eqAt47*100, eqAt67*100, eqAt85*100)
	}

	// Cross-check prose anchors in theorie-du-cycle-de-vie.md.
	art := bookArticle(t, "theorie-du-cycle-de-vie")
	for _, want := range []string{"19 000 €/an", "67 ans", "65 %", "part de Merton"} {
		if !strings.Contains(art, want) {
			t.Errorf("theorie-du-cycle-de-vie.md no longer contains %q", want)
		}
	}
}

func TestMertonPlateRenders(t *testing.T) {
	s := figMertonCycleDeVie()
	checkValidSVGXML(t, s)
	checkNoBannedSVGTokens(t, s)

	for _, want := range []string{
		"Capital humain",
		"Capital financier",
		"Pension implicite",
		"Part d'actions dans le portefeuille financier (%)",
		"cible de Merton : 50 % de la richesse totale",
		"creux à 47 ans : 65,8 %",
		"67 ans : 86,9 %",
		"retraite · 47 ans",
		"pension · 67 ans",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("merton plate missing %q", want)
		}
	}
}
