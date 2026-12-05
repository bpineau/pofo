package decumul

import (
	"encoding/json"
	"math"
	"testing"
)

func TestSpendUndefined(t *testing.T) {
	empty := Ensemble{}
	s := empty.SpendStats()
	for _, v := range []float64{s.EverCutShare, s.FirstCutMedian, s.CutYearsMedian, s.CutYearsP90, empty.SpendCV()} {
		if !math.IsNaN(v) {
			t.Errorf("empty estimate %v, want NaN", v)
		}
	}
	e := Ensemble{Years: 1, Paths: []PathResult{{Wealth: []float64{100, 100}, Spend: []float64{0}, FirstCut: -1}}}
	s = e.SpendStats()
	if s.EverCutShare != 0 || !math.IsNaN(s.FirstCutMedian) || !math.IsNaN(s.CutYearsMedian) || !math.IsNaN(s.CutYearsP90) || !math.IsNaN(e.SpendCV()) {
		t.Fatalf("no-cut/zero-spend estimates %+v CV %v", s, e.SpendCV())
	}
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	if err = json.Unmarshal(b, &fields); err != nil {
		t.Fatal(err)
	}
	if fields["FirstCutMedian"] != nil {
		t.Fatalf("no-cut JSON %s", b)
	}

	// SpendBands returns NaN (never 0) for years no household reaches.
	deadEarly := Ensemble{
		Years: 5,
		Paths: []PathResult{{Wealth: make([]float64, 6), Spend: []float64{100, 100, 0, 0, 0}, LifeYears: 2}},
	}
	bands := deadEarly.SpendBands([]float64{0.50})
	if bands[0][1] != 100 || !math.IsNaN(bands[0][2]) || !math.IsNaN(bands[0][4]) {
		t.Errorf("SpendBands = %v, want 100 at year 1 and NaN from year 2 on", bands[0])
	}
}
