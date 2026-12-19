package firebook

import (
	"fmt"
	"sort"
	"strings"
	"testing"
)

// The month indices the plate annotates, and that the article's prose names.
const (
	idxIrmaMaria = 46  // 2017-09
	idxCovid     = 76  // 2020-03
	idxIan       = 106 // 2022-09
)

// The two rows must describe the same months, otherwise the plate compares
// dates that are not aligned and its whole argument collapses.
func TestSinistresRowsShareTheSameMonths(t *testing.T) {
	if len(ilsMonthlyBp) != len(eqMonthlyBp) {
		t.Fatalf("rows of different lengths: %d cat bond months against %d equity months",
			len(ilsMonthlyBp), len(eqMonthlyBp))
	}
	// 2013-11 to 2025-12 inclusive.
	if want := 146; len(ilsMonthlyBp) != want {
		t.Errorf("%d months, expected %d (2013-11 to 2025-12)", len(ilsMonthlyBp), want)
	}
}

// The plate annotates the two catastrophe months as the sleeve's worst, and
// the article says so in prose. If the data ever moves, the labels lie.
func TestSinistresWorstMonthsAreTheAnnotatedOnes(t *testing.T) {
	order := rankAscending(ilsMonthlyBp)
	if order[0] != idxIan || order[1] != idxIrmaMaria {
		t.Errorf("worst cat bond months are %v, expected Ian (%d) then Irma/Maria (%d)",
			order[:2], idxIan, idxIrmaMaria)
	}
	// Irma and Maria cost the sleeve nearly 6 %, in a month equities gained.
	if ilsMonthlyBp[idxIrmaMaria] > -500 || eqMonthlyBp[idxIrmaMaria] <= 0 {
		t.Errorf("2017-09: cat bonds %d bp, equities %d bp; the plate claims a hurricane loss in a good market month",
			ilsMonthlyBp[idxIrmaMaria], eqMonthlyBp[idxIrmaMaria])
	}
}

// The caption claims 16 months out of 146 see both rows negative at all, and
// exactly two months see both lose heavily (more than 2 % each): March 2020
// (forced sellers) and September 2022 (Ian on one side, the rate shock on the
// other). Both counts are guarded here.
func TestSinistresSharedAccidentsAreTheTwoNamedMonths(t *testing.T) {
	var bothNeg, sharedHeavy []int
	for i := range ilsMonthlyBp {
		if ilsMonthlyBp[i] < 0 && eqMonthlyBp[i] < 0 {
			bothNeg = append(bothNeg, i)
		}
		if ilsMonthlyBp[i] <= -200 && eqMonthlyBp[i] <= -200 {
			sharedHeavy = append(sharedHeavy, i)
		}
	}
	if len(bothNeg) != 16 {
		t.Errorf("%d months where both rows are negative, the plate and article say 16", len(bothNeg))
	}
	if len(sharedHeavy) != 2 || sharedHeavy[0] != idxCovid || sharedHeavy[1] != idxIan {
		t.Errorf("months where both rows lose > 2 %%: %v, expected March 2020 (%d) and September 2022 (%d)",
			sharedHeavy, idxCovid, idxIan)
	}
	svg := figSinistresCalendrier()
	for _, banned := range []string{"rgba(", "opacity", "\u2014", "\u2013", "rotate("} {
		if strings.Contains(svg, banned) {
			t.Errorf("sinistres-calendrier uses %q, banned in the book's figures", banned)
		}
	}
	for _, want := range []string{
		"+10 %", figMinus + "10 %", "plus de 2 %", "16 voient", "sept. 2022", "mars 2020",
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("sinistres-calendrier does not carry %q", want)
		}
	}
}

// The cash ladder plate is an ordering claim: every extra basis point of
// yield is paid for with a deeper worst drawdown. Both series must therefore
// rise together, the printed numbers must reach the SVG on a unified scale,
// and the short-window crisis caveats must appear on the plate.
func TestEchelleDuCashIsAMonotonicLadder(t *testing.T) {
	for i := 1; i < len(cashLadderRungs); i++ {
		if cashLadderRungs[i].gainBp <= cashLadderRungs[i-1].gainBp {
			t.Errorf("rung %q does not pay more than %q", cashLadderRungs[i].name, cashLadderRungs[i-1].name)
		}
		if cashLadderRungs[i].lossBp >= cashLadderRungs[i-1].lossBp {
			t.Errorf("rung %q does not risk more than %q", cashLadderRungs[i].name, cashLadderRungs[i-1].name)
		}
	}
	svg := figEchelleDuCash()
	for _, banned := range []string{"rgba(", "opacity", "\u2014", "\u2013", "rotate("} {
		if strings.Contains(svg, banned) {
			t.Errorf("echelle-du-cash uses %q, banned in the book's figures", banned)
		}
	}
	if strings.Contains(svg, ">-") {
		t.Error("echelle-du-cash uses an ASCII hyphen for a negative number")
	}
	for _, r := range cashLadderRungs {
		if !strings.Contains(svg, r.name) {
			t.Errorf("the plate does not name the %q rung", r.name)
		}
		if r.gainBp > 0 && !strings.Contains(svg, fmt.Sprintf("+%d bp", r.gainBp)) {
			t.Errorf("the plate does not print +%d bp", r.gainBp)
		}
		if want := frMinus(float64(r.lossBp), 0) + " bp"; !strings.Contains(svg, want) {
			t.Errorf("the plate does not print %s", want)
		}
	}
	for _, want := range []string{"ERNE", "−4,5 %", "1:1"} {
		if !strings.Contains(svg, want) {
			t.Errorf("echelle-du-cash does not carry %q", want)
		}
	}
}

// rankAscending returns the month indices ordered from the worst return up.
func rankAscending(v []int) []int {
	idx := make([]int, len(v))
	for i := range idx {
		idx[i] = i
	}
	sort.Slice(idx, func(a, b int) bool { return v[idx[a]] < v[idx[b]] })
	return idx
}
