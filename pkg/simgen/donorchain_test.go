package simgen

import (
	"math"
	"testing"
	"time"

	"github.com/bpineau/pofo/pkg/marketdata"
)

// TestFeeAligned checks the three rules the uplift table rests on: a donor
// costlier than its target is lifted by the difference, a cheaper one is not
// pushed down, and the target's own performance fee is subtracted (which is
// what keeps the AQR chain, whose donor is cheaper on base fees than the
// target is all in, at zero).
func TestFeeAligned(t *testing.T) {
	got := feeAligned("DBMF", []string{"ASFYX", "RYMFX", ahlDiversified})
	want := []float64{0.0145 - 0.0085, 0.0199 - 0.0085, 0.0274 - 0.0085}
	for i, w := range want {
		if u := got[i].Uplift(1); math.Abs(u-w) > 1e-12 {
			t.Errorf("donor %d (%s) unlevered uplift = %v, want %v", i, got[i].ID, u, w)
		}
	}

	// The UCITS class is 0.10 points cheaper than the US ETF that donates to
	// it: same manager, same book, a different price list and nothing else.
	if u := feeAligned("LU2951555585", []string{"DBMF"})[0].Uplift(1); math.Abs(u-0.0010) > 1e-12 {
		t.Errorf("DBMF into the UCITS class = %v, want 0.0010", u)
	}

	// AQMIX is 0.50 points dearer than AQR UCITS class A on base fees, but
	// class A also pays a performance fee AQMIX does not, worth more than the
	// difference: the aligned uplift is zero, never negative.
	if u := feeAligned("LU1103257975", []string{"AQMIX"})[0].Uplift(1); u != 0 {
		t.Errorf("AQMIX into AQR UCITS class A = %v, want 0", u)
	}

	// Levered, the donor carries its load times the leverage: the pure-trend
	// index (2 %/yr of constituents' fees) levered 1.6 times to Simplify CTA's
	// risk carries 3.2 %/yr, of which the fund owes its own 0.86.
	if u := feeAligned("CTA", []string{pureTrendIndex})[0].Uplift(1.6); math.Abs(u-(1.6*0.0200-0.0086)) > 1e-12 {
		t.Errorf("pure-trend index into CTA at 1.6x = %v, want %v", u, 1.6*0.0200-0.0086)
	}
}

// TestFeeAlignedUnknownVehicle: a donor nobody looked up a price for must be
// loud, not silently aligned against a zero fee load.
func TestFeeAlignedUnknownVehicle(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("feeAligned accepted an undocumented donor")
		}
	}()
	feeAligned("DBMF", []string{"NOSUCHFUND"})
}

// TestVolMatchRefusesACoarserDonor: a donor that quotes weekly against a fund
// that quotes daily must be refused, not scaled. Both series here carry the
// same daily volatility, so the honest match is 1.0; read per observation, the
// weekly one looks about sqrt(5) times more volatile and the fit would divide
// it by that. The same donor read on a daily calendar is accepted.
func TestVolMatchRefusesACoarserDonor(t *testing.T) {
	const n = 900
	fund := mkWave("FUND", n, 3e-4, 0.010, 1.0, 0.2)
	daily := mkWave("DONOR", n, 3e-4, 0.010, 1.0, 0.7)
	if _, _, ok := volMatch(fund, daily, nil); !ok {
		t.Fatal("a daily donor of the same volatility was refused")
	}
	weekly := &marketdata.Series{Symbol: "WEEKLY"}
	for i := 0; i < n; i += 7 {
		weekly.Points = append(weekly.Points, daily.Points[i])
	}
	if _, _, ok := volMatch(fund, weekly, nil); ok {
		t.Error("a weekly donor was volatility-matched against a daily fund")
	}

	// Two series on the same coarse clock measure the same thing, and the
	// guard must leave them alone.
	fundWeekly := &marketdata.Series{Symbol: "FUNDW"}
	for i := 0; i < n; i += 7 {
		fundWeekly.Points = append(fundWeekly.Points, fund.Points[i])
	}
	if _, _, ok := volMatch(fundWeekly, weekly, nil); !ok {
		t.Error("two weekly series were refused, though they share a clock")
	}
}

// TestDonorChainSkipsACoarserDonor: the refusal reaches the chain, which drops
// that donor and keeps building on the ones it can calibrate.
func TestDonorChainSkipsACoarserDonor(t *testing.T) {
	const n = 900
	daily := mkWave("DEEP", n, 1e-4, 0.010, 1.0, 0.7)
	weekly := &marketdata.Series{Symbol: "WEEKLY"}
	for i := 0; i < n; i += 7 {
		weekly.Points = append(weekly.Points, daily.Points[i])
	}
	f := fakeFetcher{
		"FUND":   mkWave("FUND", n, 3e-4, 0.010, 1.0, 0.2),
		"WEEKLY": weekly,
		"DEEP":   daily,
		"^IRX":   mkLevels("^IRX", n, 2.0),
	}
	s, err := DonorChain(f, "^IRX", "FUND", []Donor{{ID: "WEEKLY"}, {ID: "DEEP"}}, time.Time{}, nil)
	if err != nil {
		t.Fatalf("DonorChain: %v", err)
	}
	if got := len(s.Points); got != n {
		t.Errorf("chain has %d points, want the daily donor's %d", got, n)
	}
}

// TestDonorChainUplift: the uplift is a constant annual addition to that
// donor's segment and to nothing else. The chain here is one donor as
// volatile as the fund it stands in for, so the volatility match is a no-op
// and the two chains differ by exactly one compounding of the uplift.
func TestDonorChainUplift(t *testing.T) {
	const n = 800
	f := fakeFetcher{
		"FUND":  mkWave("FUND", n, 3e-4, 0.010, 1.0, 0.2),
		"DONOR": mkWave("DONOR", n, 1e-4, 0.010, 1.0, 0.2),
		"^IRX":  mkLevels("^IRX", n, 2.0),
	}
	cagr := func(load float64) float64 {
		s, err := DonorChain(f, "^IRX", "FUND", []Donor{{ID: "DONOR", Load: load}}, time.Time{}, nil)
		if err != nil {
			t.Fatalf("DonorChain: %v", err)
		}
		years := s.Last().Date.Sub(s.First().Date).Hours() / 24 / 365.25
		return math.Pow(s.Last().Close/s.First().Close, 1/years) - 1
	}
	near(t, "uplift", (1+cagr(0.01))/(1+cagr(0))-1, 0.01, 1e-6)
}

// TestDonorChainUpliftFollowsTheLeverage: a donor levered to the fund's risk
// carries its own load levered with it, so the uplift is the levered load less
// what the target owes. Here the donor moves at two thirds of the fund's
// amplitude, so the match levers it 1.5 times: a 1 %/yr donor load becomes
// 1.5 %/yr inside the segment and, against a target owing 0.5 %/yr, the uplift
// is 1.0 %/yr, where the unlevered difference would give back only 0.5.
func TestDonorChainUpliftFollowsTheLeverage(t *testing.T) {
	const n = 800
	fund := mkWave("FUND", n, 3e-4, 0.0150, 1.0, 0.2)
	donor := mkWave("DONOR", n, 1e-4, 0.0100, 1.0, 0.2)
	f := fakeFetcher{"FUND": fund, "DONOR": donor, "^IRX": mkLevels("^IRX", n, 2.0)}
	_, k, ok := volMatch(fund, donor, f["^IRX"])
	if !ok || math.Abs(k-1.5) > 0.01 {
		t.Fatalf("setup: volatility match k = %v (ok %v), want about 1.5", k, ok)
	}
	cagr := func(d Donor) float64 {
		s, err := DonorChain(f, "^IRX", "FUND", []Donor{d}, time.Time{}, nil)
		if err != nil {
			t.Fatalf("DonorChain: %v", err)
		}
		years := s.Last().Date.Sub(s.First().Date).Hours() / 24 / 365.25
		return math.Pow(s.Last().Close/s.First().Close, 1/years) - 1
	}
	got := (1+cagr(Donor{ID: "DONOR", Load: 0.01, Owed: 0.005}))/(1+cagr(Donor{ID: "DONOR"})) - 1
	near(t, "levered uplift", got, k*0.01-0.005, 1e-6)
}

// TestVolMatchMatchedHandlesMixedCadence: a donor that switches from weekly
// to daily dealing mid-history (like Man AHL Diversified in 2017) must still
// match the true volatility ratio against a daily reference, instead of letting
// weekly donor steps collide with single-day reference returns.
func TestVolMatchMatchedHandlesMixedCadence(t *testing.T) {
	const n = 1200
	ref := mkWave("REF", n, 2e-4, 0.010, 0.25, 0.1)
	dailyDonor := mkWave("DONOR_FULL", n, 2e-4, 0.015, 0.25, 0.4)
	mixed := &marketdata.Series{Symbol: "MIXED"}
	for i := 0; i < n; i++ {
		if i < n/2 && i%7 != 0 {
			continue // weekly for the first half, daily for the second
		}
		mixed.Points = append(mixed.Points, dailyDonor.Points[i])
	}
	_, kDaily, ok1 := volMatchMatched(ref, dailyDonor, nil)
	_, kMixed, ok2 := volMatchMatched(ref, mixed, nil)
	if !ok1 || !ok2 {
		t.Fatalf("volMatchMatched ok: daily=%v mixed=%v", ok1, ok2)
	}
	if math.Abs(kMixed-kDaily) > 0.08 {
		t.Errorf("mixed-cadence k = %.4f, daily k = %.4f (drift > 0.08)", kMixed, kDaily)
	}
}

// TestVolMatchMatchedSkipsLongHoles: a multi-month gap in a donor (such as an
// emptied share class later re-seeded) must not contribute a single oversized
// return that distorts stdev(a)/stdev(b).
func TestVolMatchMatchedSkipsLongHoles(t *testing.T) {
	const n = 800
	ref := mkWave("REF", n, 2e-4, 0.010, 0.25, 0.1)
	donor := mkWave("DONOR", n, 2e-4, 0.015, 0.25, 0.4)
	_, kClean, ok1 := volMatchMatched(ref, donor, nil)

	// Carve a 90-day hole in the middle and shift the resumption level by +80%
	// so the single step across the hole would explode variance if kept.
	holed := &marketdata.Series{Symbol: "HOLED"}
	for i, p := range donor.Points {
		if i >= 300 && i < 390 {
			continue
		}
		if i >= 390 {
			p.Close *= 1.8
		}
		holed.Points = append(holed.Points, p)
	}
	_, kHoled, ok2 := volMatchMatched(ref, holed, nil)
	if !ok1 || !ok2 {
		t.Fatalf("volMatchMatched ok: clean=%v holed=%v", ok1, ok2)
	}
	if math.Abs(kHoled-kClean) > 0.05 {
		t.Errorf("holed k = %.4f, clean k = %.4f (hole distorted volatility match)", kHoled, kClean)
	}
}
