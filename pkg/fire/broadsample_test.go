package fire

import (
	"math"
	"testing"
)

// The bundled JST broad-sample CSV must parse strictly with calendar-year
// alignment: missing years (Japan 1946-1947) are padded with NaN in both
// equity and bond slices, and BroadSampleMixed splits Japan into two runs
// across that gap instead of splicing 1945 into 1948.
func TestBroadSampleJapanGapAndYearIndex(t *testing.T) {
	countries := BroadSampleCountries()
	var jpn *CountrySeries
	for i := range countries {
		if countries[i].ISO == "JPN" {
			jpn = &countries[i]
			break
		}
	}
	if jpn == nil {
		t.Fatal("JPN missing from BroadSampleCountries")
	}
	if jpn.FirstYear != 1886 {
		t.Fatalf("JPN FirstYear = %d, want 1886", jpn.FirstYear)
	}
	for _, y := range []int{1946, 1947} {
		idx := y - jpn.FirstYear
		if !math.IsNaN(jpn.Returns[idx]) || !math.IsNaN(jpn.Bonds[idx]) {
			t.Errorf("JPN %d: got equity=%v bond=%v, want NaN/NaN", y, jpn.Returns[idx], jpn.Bonds[idx])
		}
	}
	// Index 1990-FirstYear must land on 1990 (-0.157798), not 1992 (-0.273162).
	if got := jpn.Returns[1990-jpn.FirstYear]; math.Abs(got-(-0.157798)) > 1e-6 {
		t.Errorf("JPN 1990 return = %v, want -0.157798", got)
	}
	if got := len(jpn.Returns); got != 2020-1886+1 {
		t.Errorf("JPN length = %d, want %d (1886..2020 inclusive)", got, 2020-1886+1)
	}

	// Mixed 60/40 pool must have 22 runs (Japan split into 1886-1945 and
	// 1948-2020) and contain no NaNs.
	pool := BroadSampleMixed()
	if len(pool) != 22 {
		t.Fatalf("BroadSampleMixed has %d runs, want 22 (with JPN split at 1946-1947)", len(pool))
	}
	for i, run := range pool {
		for j, r := range run {
			if math.IsNaN(r) || math.IsInf(r, 0) {
				t.Fatalf("BroadSampleMixed run %d[%d] = %v, want finite", i, j, r)
			}
		}
	}
}
