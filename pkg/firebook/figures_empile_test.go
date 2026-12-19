package firebook

import (
	"math"
	"strings"
	"testing"
)

func TestFinancementEmpileMath(t *testing.T) {
	var (
		peakPort    = -1.0
		peakPortAge = -1
		port66      float64
		port67      float64
	)

	for age := empileAgeStart; age <= empileAgeEnd; age++ {
		s := empileYear(age)
		sum := s.Pension + s.Side + s.ARE + s.Portfolio
		if math.Abs(sum-empileBudget) > 1e-9 {
			t.Errorf("age %d: stacked layers sum to %.4f k€, want exact %.0f k€", age, sum, empileBudget)
		}
		if s.Portfolio < 0 || s.Pension < 0 || s.Side < 0 || s.ARE < 0 {
			t.Errorf("age %d: negative layer in %+v", age, s)
		}
		// Layer 1: legal pensions = 22 k EUR from age 67 to 95 (44 % of budget).
		wantPen := 0.0
		if age >= empilePensionAge {
			wantPen = empilePension
		}
		if s.Pension != wantPen {
			t.Errorf("age %d: pension %.1f k€, want %.1f k€", age, s.Pension, wantPen)
		}
		// Layer 2: side/rental = 8 k EUR for 10 years (45..54).
		wantSide := 0.0
		if age < empileSideEnd {
			wantSide = empileSide
		}
		if s.Side != wantSide {
			t.Errorf("age %d: side %.1f k€, want %.1f k€", age, s.Side, wantSide)
		}
		// Layer 3: ARE = 15 k EUR for 2 years (45..46).
		wantARE := 0.0
		if age < empileAREEnd {
			wantARE = empileARE
		}
		if s.ARE != wantARE {
			t.Errorf("age %d: ARE %.1f k€, want %.1f k€", age, s.ARE, wantARE)
		}
		if s.Portfolio > peakPort {
			peakPort = s.Portfolio
			peakPortAge = age
		}
		if age == empilePensionAge-1 {
			port66 = s.Portfolio
		}
		if age == empilePensionAge {
			port67 = s.Portfolio
		}
	}

	// Peak portfolio load must sit inside the uncovered bridge (47..66) at 50 k EUR.
	if peakPort != empileBudget || peakPortAge < 47 || peakPortAge >= empilePensionAge {
		t.Errorf("peak portfolio load %.1f k€ at age %d, expected 50 k€ inside bridge 47..66",
			peakPort, peakPortAge)
	}
	// Early years 45-46 cushioned to 27 k EUR; ages 47-54 at 42 k EUR; ages 67+ at 28 k EUR.
	if got := empileYear(45).Portfolio; got != 27 {
		t.Errorf("age 45 portfolio load %.1f k€, want 27 k€", got)
	}
	if got := empileYear(47).Portfolio; got != 42 {
		t.Errorf("age 47 portfolio load %.1f k€, want 42 k€", got)
	}
	if port67 != 28 {
		t.Errorf("age 67 portfolio load %.1f k€, want 28 k€", port67)
	}
	// Exact 44 % drop at age 67 (50 -> 28 k EUR).
	dropPct := (port66 - port67) / port66 * 100
	if math.Abs(dropPct-44.0) > 1e-9 {
		t.Errorf("portfolio load drop at age 67 = %.2f %%, want exact 44 %%", dropPct)
	}

	// Cross-check prose anchors in revenus-complementaires.md.
	art := bookArticle(t, "revenus-complementaires")
	for _, want := range []string{"50 k€", "67 ans", "phase à découvert", "phase adossée"} {
		if !strings.Contains(art, want) {
			t.Errorf("revenus-complementaires.md no longer contains %q", want)
		}
	}
}

func TestFinancementEmpilePlateRenders(t *testing.T) {
	s := figFinancementEmpile()
	checkValidSVGXML(t, s)
	checkNoBannedSVGTokens(t, s)

	for _, want := range []string{
		"Pensions légales",
		"Appoint / locatif",
		"Transition / ARE",
		"Portefeuille",
		"Phase à découvert (pont · 22 ans)",
		"Phase adossée (pensions · 28 ans)",
		"50 k€/an",
		"Portefeuille : 28 k€/an (" + figMinus + "44 %)",
		"Pensions légales : 22 k€/an (44 % du budget)",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("empile plate missing %q", want)
		}
	}
}
