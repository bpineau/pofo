package firebook

import (
	"math"
	"strings"
	"testing"
)

func TestRetraite64Vs67Math(t *testing.T) {
	// Composite haircut: 2/3 base (-15 % max decote at 64) + 1/3 AGIRC-ARRCO (-12 %) = 14 %.
	mix := (2.0/3.0)*ret64BaseCut + (1.0/3.0)*ret64CompCut
	if math.Abs(mix-ret64Haircut) > 1e-12 {
		t.Fatalf("composite haircut %.6f != %.6f", mix, ret64Haircut)
	}

	// Head start at age 67 for r = 0 %: exactly -3 * 0.86 = -2.58 P.
	if got := ret64Diff(67, 0); math.Abs(got-(-2.58)) > 1e-9 {
		t.Errorf("diff(67, 0%%) = %.6f, want -2.58", got)
	}

	// Exact closed-form breakeven ages at 0 %, 2 %, and 3 % real, matched against
	// both ret64Diff(T*, r) == 0 and the figures quoted in retraite-legale.md.
	for _, tc := range []struct {
		rate      float64
		wantAge   float64
		articleLo float64
		articleHi float64
		wantLabel string
	}{
		{0.00, 85.4286, 85.35, 85.45, "85,4 ans"}, // "vers 85,4 ans"
		{0.02, 90.8152, 90.5, 91.5, "90,8 ans"},   // "vers 91 ans"
		{0.03, 95.5210, 95.0, 96.0, "95,5 ans"},   // "vers 95-96 ans"
	} {
		be := ret64Breakeven(tc.rate)
		if math.Abs(be-tc.wantAge) > 0.01 {
			t.Errorf("rate %.0f%%: breakeven %.4f, want %.4f", tc.rate*100, be, tc.wantAge)
		}
		if be < tc.articleLo || be > tc.articleHi {
			t.Errorf("rate %.0f%%: breakeven %.2f outside article range [%.2f, %.2f]",
				tc.rate*100, be, tc.articleLo, tc.articleHi)
		}
		if d := ret64Diff(be, tc.rate); math.Abs(d) > 1e-9 {
			t.Errorf("rate %.0f%%: diff at breakeven %.4f = %.3e, want 0", tc.rate*100, be, d)
		}
		if got := frNum(be, 1) + " ans"; got != tc.wantLabel {
			t.Errorf("rate %.0f%%: formatted breakeven %q, want %q", tc.rate*100, got, tc.wantLabel)
		}
		// Strictly negative before breakeven (from age 65), strictly positive after.
		if ret64Diff(be-0.5, tc.rate) >= 0 || ret64Diff(be+0.5, tc.rate) <= 0 {
			t.Errorf("rate %.0f%%: diff does not cross zero cleanly at %.2f", tc.rate*100, be)
		}
	}

	// Verify discrete start-of-year annuity yields the exact same breakeven as
	// the continuous formula (the compounding denominator cancels identically).
	for _, r := range []float64{0.02, 0.03} {
		be := ret64Breakeven(r)
		u := be - ret64AgeFull
		head := (1 - ret64Haircut) * (1 - math.Pow(1+r, -3)) / (1 - math.Pow(1+r, -1))
		catchup := ret64Haircut * math.Pow(1+r, -3) * (1 - math.Pow(1+r, -u)) / (1 - math.Pow(1+r, -1))
		if math.Abs(head-catchup) > 1e-9 {
			t.Errorf("rate %.0f%%: discrete annuity identity failed: %.6f vs %.6f", r*100, head, catchup)
		}
	}

	// Higher real discount rate strictly pushes breakeven later.
	if !(ret64Breakeven(0) < ret64Breakeven(0.02) && ret64Breakeven(0.02) < ret64Breakeven(0.03)) {
		t.Error("breakeven ages are not strictly increasing with real discount rate")
	}

	// Cross-check prose anchors in retraite-legale.md.
	art := bookArticle(t, "retraite-legale")
	for _, want := range []string{"14 %", "85,4 ans", "2 % réel", "91 ans", "3 % réel", "95-96 ans", "CSM"} {
		if !strings.Contains(art, want) {
			t.Errorf("retraite-legale.md no longer contains %q", want)
		}
	}
}

func TestRetraite64Vs67PlateRenders(t *testing.T) {
	s := figRetraite64Vs67()
	checkValidSVGXML(t, s)
	checkNoBannedSVGTokens(t, s)

	for _, want := range []string{
		"85,4 ans",
		"90,8 ans",
		"95,5 ans",
		"0 % réel (somme simple)",
		"2 % réel",
		"3 % réel",
		"67 ans gagnant",
		"64 ans gagnant",
		"taxe PUMa (CSM)",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("retraite64 plate missing %q", want)
		}
	}
}
