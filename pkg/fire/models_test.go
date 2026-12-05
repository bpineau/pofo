package fire

import (
	"math"
	"math/rand/v2"
	"reflect"
	"testing"
	"time"

	"github.com/bpineau/pofo/pkg/scenario"
)

func monthlyFixture(n int) *scenario.Panel {
	r := make([]float64, n)
	for i := range r {
		r[i] = .005 + .02*math.Sin(float64(i))
	}
	return &scenario.Panel{Returns: [][]float64{r}, Weights: []float64{1}}
}

func TestPrepareModelSources(t *testing.T) {
	m := MarketSpec{Mu: .04, Sigma: .15, Nu: 5, Panel: monthlyFixture(360)}
	for _, id := range []string{Central, Bootstrap, Historical, Stress, BroadSample, LostDecade} {
		r, err := PrepareModel(id, m, 20)
		if err != nil {
			t.Fatal(err)
		}
		if r.Source.Len() != 20 || r.Name == "" || r.Description == "" || r.Basis == "" || r.PeriodsPerYear != 1 {
			t.Fatalf("incomplete %s: %+v", id, r)
		}
		if id == Historical && r.HistoricalCohorts != 121 {
			t.Fatalf("cohorts %d", r.HistoricalCohorts)
		}
	}
	for _, id := range []string{Bootstrap, Historical} {
		if _, err := PrepareModel(id, MarketSpec{}, 20); err == nil {
			t.Fatalf("%s silently lacks history", id)
		}
	}
	if _, err := PrepareModel(Historical, m, 31); err == nil {
		t.Fatal("unavailable historical horizon accepted")
	}
	if _, err := PrepareModel(Central, MarketSpec{Panel: monthlyFixture(23)}, 20); err == nil {
		t.Fatal("short history accepted")
	}
	if _, err := PrepareModel("unknown", m, 20); err == nil {
		t.Fatal("unknown model accepted")
	}
}

// Under CAPE a short panel still blends sigma and nu toward the prior (here
// 20 years of history for 40: half way, sigma 10% -> 11.5%, df 8 -> 6); the
// anchor then sets the mean at the blended sigma.
func TestCAPEAnchorsMeanAfterBlendAndLeavesEmpiricalDraws(t *testing.T) {
	m := MarketSpec{Mu: .08, Sigma: .10, Nu: 8, Panel: monthlyFixture(240), CAPE: true}
	r, err := PrepareModel(Central, m, 40)
	if err != nil {
		t.Fatal(err)
	}
	wantSigma, wantNu := .5*.10+.5*.13, .5*8+.5*4.
	want, err := CurrentCAPE().ArithmeticMean(wantSigma)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(r.EffectiveMu-want) > 1e-15 || math.Abs(r.EffectiveSigma-wantSigma) > 1e-15 || r.EffectiveNu != wantNu || !r.CAPEApplied {
		t.Fatalf("CAPE branch: mu %v sigma %v nu %v, want %v %v %v", r.EffectiveMu, r.EffectiveSigma, r.EffectiveNu, want, wantSigma, wantNu)
	}
	// Ample history: no blend, the anchor reads the fitted sigma as is.
	if _, s, nu, err := CentralParameters(MarketSpec{Mu: .08, Sigma: .10, Nu: 8, Panel: monthlyFixture(600), CAPE: true}, 40); err != nil || s != .10 || nu != 8 {
		t.Fatalf("ample history blended under CAPE: sigma %v nu %v err %v", s, nu, err)
	}
	if r.Caveat == "" {
		t.Fatal("missing short-window caution")
	}
	m.Panel = monthlyFixture(600)
	for _, id := range []string{Bootstrap, Historical, BroadSample} {
		on, err := PrepareModel(id, m, 20)
		if err != nil {
			t.Fatal(err)
		}
		offm := m
		offm.CAPE = false
		off, err := PrepareModel(id, offm, 20)
		if err != nil {
			t.Fatal(err)
		}
		if on.CAPEApplied || !reflect.DeepEqual(on.Source.Draw(rand.New(rand.NewPCG(2, 3))), off.Source.Draw(rand.New(rand.NewPCG(2, 3)))) {
			t.Fatalf("CAPE altered %s", id)
		}
	}
	if _, err := (CAPESnapshot{}).ArithmeticMean(.1); err == nil {
		t.Fatal("missing CAPE substituted")
	}
	now := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	if !CAPEIsStale("malformed", now) || !CAPEIsStale("2020-01-01", now) || CAPEIsStale("2029-12-01", now) {
		t.Fatal("CAPE staleness")
	}
}

func TestCAPEParsingRejectsNonfinite(t *testing.T) {
	got := parseCape([]byte("date,cape\n2020-01-01,NaN\n2020-02-01,+Inf\n2020-03-01,20\n"))
	if len(got) != 1 || got[0].Value != 20 {
		t.Fatalf("malformed CAPE observations retained: %+v", got)
	}
}

func TestBroadSampleIgnoresShortPanelAndNormalNuBlend(t *testing.T) {
	// BroadSample must ignore a panel shorter than MinPanelMonths and attach no caveat.
	r, err := PrepareModel(BroadSample, MarketSpec{Panel: monthlyFixture(10)}, 30)
	if err != nil {
		t.Fatalf("BroadSample failed on short panel: %v", err)
	}
	if r.Caveat != "" {
		t.Errorf("BroadSample attached portfolio caveat: %q", r.Caveat)
	}

	// Normal (Nu <= 2) blended on a short panel (s = 0.5) must move smoothly
	// in 1/nu space toward 4 (giving 8), never dropping below 4 into t_3.
	_, _, nu, err := CentralParameters(MarketSpec{Mu: 0.05, Sigma: 0.12, Nu: 2, Panel: monthlyFixture(120)}, 40)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(nu-8) > 1e-9 {
		t.Errorf("Normal Nu blended at s=0.5 = %v, want 8", nu)
	}
}
