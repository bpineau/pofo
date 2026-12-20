package simgen

import (
	"math"
	"testing"
	"time"

	"github.com/bpineau/pofo/pkg/marketdata"
)

func TestPatchShapeWindowSeamlessAndFallback(t *testing.T) {
	// Base series grows +0.1%/day before and after the patch window,
	// with a corrupted flat/noisy middle over [from, to].
	start := time.Date(1994, 5, 2, 0, 0, 0, 0, time.UTC)
	var basePts, patchPts []marketdata.Point
	bVal, pVal := 100.0, 50.0
	for d := start; !d.After(time.Date(1994, 8, 31, 0, 0, 0, 0, time.UTC)); d = d.AddDate(0, 0, 1) {
		if d.Weekday() == time.Saturday || d.Weekday() == time.Sunday {
			continue
		}
		if d.Month() == time.June || d.Month() == time.July {
			// Corrupt base inside patch window with alternating +-5% jumps.
			if len(basePts)%2 == 0 {
				bVal *= 1.05
			} else {
				bVal *= 0.95
			}
		} else {
			bVal *= 1.001
		}
		pVal *= 1.002
		basePts = append(basePts, marketdata.Point{Date: d, Close: bVal})
		patchPts = append(patchPts, marketdata.Point{Date: d, Close: pVal})
	}
	base := &marketdata.Series{Symbol: "^990100-USD-STRD", Points: basePts}
	patch := &marketdata.Series{Symbol: "VWORLD", Points: patchPts}

	from := time.Date(1994, 6, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(1994, 7, 31, 0, 0, 0, 0, time.UTC)
	out := patchShapeWindow(base, patch, from, to)

	if len(out.Points) != len(base.Points) {
		t.Fatalf("patched len %d, want %d", len(out.Points), len(base.Points))
	}
	// Every single day return must match: +0.1% outside [from, to], +0.2% inside [from, to],
	// with zero discontinuity at either boundary seam.
	for i := 1; i < len(out.Points); i++ {
		got := out.Points[i].Close/out.Points[i-1].Close - 1
		d := out.Points[i].Date
		want := 0.001
		if !d.Before(from) && !d.After(to) {
			want = 0.002
		}
		if math.Abs(got-want) > 1e-9 {
			t.Errorf("%s: return %.6f, want %.6f", d.Format("2006-01-02"), got, want)
		}
	}

	// Nil or empty patch falls back cleanly to base.
	if got := patchShapeWindow(base, nil, from, to); got != base {
		t.Errorf("nil patch should return base unchanged")
	}
}

func TestHedgeUSDToEUROvernightAndFallback(t *testing.T) {
	// Flat USD asset (0% return): EUR-hedged return over 1 year should equal
	// (EUR overnight - USD overnight) ACT/360.
	start := time.Date(2020, 1, 2, 0, 0, 0, 0, time.UTC)
	end := time.Date(2021, 1, 4, 0, 0, 0, 0, time.UTC)
	var usdPts, sofrPts, estrPts, irxPts []marketdata.Point
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		if d.Weekday() == time.Saturday || d.Weekday() == time.Sunday {
			continue
		}
		usdPts = append(usdPts, marketdata.Point{Date: d, Close: 100})
		sofrPts = append(sofrPts, marketdata.Point{Date: d, Close: 5.0}) // 5% USD overnight
		estrPts = append(estrPts, marketdata.Point{Date: d, Close: 3.0}) // 3% EUR overnight
		irxPts = append(irxPts, marketdata.Point{Date: d, Close: 2.0})   // 2% T-bill (distinct!)
	}
	// Monthly EURCASH-EUR growing at 4%/yr (distinct from 3% ESTR so we can tell which leg won).
	var eurCashPts []marketdata.Point
	val := 100.0
	for m := time.Date(2019, 12, 31, 0, 0, 0, 0, time.UTC); !m.After(time.Date(2021, 2, 28, 0, 0, 0, 0, time.UTC)); m = m.AddDate(0, 1, 0) {
		eurCashPts = append(eurCashPts, marketdata.Point{Date: m, Close: val})
		val *= math.Pow(1.04, 1.0/12.0)
	}
	usd := &marketdata.Series{Symbol: "USD-ASSET", Currency: "USD", Points: usdPts}

	// Case 1: overnight feeds available -> carries ~ -2.0%/yr (3% ESTR - 5% SOFR).
	fOvernight := fakeFetcher{
		"^SOFR":       &marketdata.Series{Symbol: "^SOFR", Points: sofrPts},
		"^ESTR":       &marketdata.Series{Symbol: "^ESTR", Points: estrPts},
		"^IRX":        &marketdata.Series{Symbol: "^IRX", Points: irxPts},
		"EURCASH-EUR": &marketdata.Series{Symbol: "EURCASH-EUR", Points: eurCashPts},
	}
	hedged, err := hedgeUSDToEUR(fOvernight, "test overnight", usd, start)
	if err != nil {
		t.Fatalf("hedgeUSDToEUR overnight: %v", err)
	}
	ret := hedged.Last().Close/hedged.First().Close - 1
	if ret < -0.025 || ret > -0.015 {
		t.Errorf("overnight hedge 1y return = %+.4f, want ~ -0.020 (3%% ESTR - 5%% SOFR)", ret)
	}

	// Case 2: overnight feeds absent -> falls back cleanly to ^IRX (2%) and EURCASH-EUR (4%) -> +2%/yr.
	fFallback := fakeFetcher{
		"^IRX":        &marketdata.Series{Symbol: "^IRX", Points: irxPts},
		"EURCASH-EUR": &marketdata.Series{Symbol: "EURCASH-EUR", Points: eurCashPts},
	}
	hedgedFB, err := hedgeUSDToEUR(fFallback, "test fallback", usd, start)
	if err != nil {
		t.Fatalf("hedgeUSDToEUR fallback: %v", err)
	}
	retFB := hedgedFB.Last().Close/hedgedFB.First().Close - 1
	if retFB < 0.015 || retFB > 0.025 {
		t.Errorf("fallback hedge 1y return = %+.4f, want ~ +0.020 (4%% EURCASH - 2%% IRX)", retFB)
	}
}

func TestAHLOverlayBuildSplicesAHLTAndScalesTargets(t *testing.T) {
	// Synthetic 6-year daily calendar: AHLPX runs 2019..2025, AHLT starts 2023-09.
	// With zero cash rate, AHLT has +0.3%/day returns (distinct from AHLPX's +0.1%/day)
	// so we can verify both the splice date and the exact target-vol scaling ratios
	// (0.833x AHLT / 1.25x AHLPX for MATE 12.5%; 0.67x AHLT / 1.00x AHLPX for MAET 10%).
	start := time.Date(2019, 1, 2, 0, 0, 0, 0, time.UTC)
	ahltStart := time.Date(2023, 9, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2025, 1, 31, 0, 0, 0, 0, time.UTC)

	var ahlpxPts, ahltPts, cashPts, assetPts []marketdata.Point
	vPX, vLT, vAs := 100.0, 100.0, 100.0
	i := 0
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		if d.Weekday() == time.Saturday || d.Weekday() == time.Sunday {
			continue
		}
		// Alternate sign slightly so stdev > 0 for volMatchMatched, while keeping deterministic steps.
		rPX := 0.001
		if i%5 == 0 {
			rPX = -0.0005
		}
		vPX *= 1 + rPX
		vAs *= 1 + 0.0004*math.Sin(float64(i)/10.0)
		ahlpxPts = append(ahlpxPts, marketdata.Point{Date: d, Close: vPX})
		cashPts = append(cashPts, marketdata.Point{Date: d, Close: 0})
		assetPts = append(assetPts, marketdata.Point{Date: d, Close: vAs})
		if !d.Before(ahltStart) {
			rLT := 0.003
			if i%5 == 0 {
				rLT = -0.0015
			}
			vLT *= 1 + rLT
			ahltPts = append(ahltPts, marketdata.Point{Date: d, Close: vLT})
		}
		i++
	}
	f := fakeFetcher{
		"AHLPX": &marketdata.Series{Symbol: "AHLPX", Points: ahlpxPts},
		"AHLT":  &marketdata.Series{Symbol: "AHLT", Points: ahltPts},
		"^IRX":  &marketdata.Series{Symbol: "^IRX", Points: cashPts},
	}
	// Supply minimal TSMOM universe so tsmom() succeeds.
	for _, id := range mfMarkets {
		f[id] = &marketdata.Series{Symbol: id, Points: assetPts}
	}
	f[NetTrendAnchor.ID] = &marketdata.Series{Symbol: NetTrendAnchor.ID, Points: assetPts}

	mateOverlay, err := ahlOverlayBuild(f, start, mateTrendVol)
	if err != nil {
		t.Fatalf("ahlOverlayBuild(MATE 12.5%%): %v", err)
	}
	maetOverlay, err := ahlOverlayBuild(f, start, maetTrendVol)
	if err != nil {
		t.Fatalf("ahlOverlayBuild(MAET 10%%): %v", err)
	}

	// Check a day inside the AHLPX-only era (2022) and a day inside the AHLT era (2024).
	checkDay := func(s *marketdata.Series, label string, target time.Time, want float64) {
		t.Helper()
		for k := 1; k < len(s.Points); k++ {
			if !s.Points[k].Date.Before(target) {
				got := s.Points[k].Close/s.Points[k-1].Close - 1
				if math.Abs(got-want) > 1e-6 {
					t.Errorf("%s on %s: return %.6f, want %.6f", label, s.Points[k].Date.Format("2006-01-02"), got, want)
				}
				return
			}
		}
		t.Fatalf("%s: no point on/after %s", label, target.Format("2006-01-02"))
	}
	// Pick a non-i%5 day in 2022 (AHLPX raw = +0.001) and 2024 (AHLT raw = +0.003).
	d2022 := time.Date(2022, 6, 8, 0, 0, 0, 0, time.UTC)
	d2024 := time.Date(2024, 6, 6, 0, 0, 0, 0, time.UTC)
	// Read raw returns on those exact dates so test doesn't depend on index modulo.
	rawRet := func(pts []marketdata.Point, target time.Time) float64 {
		for k := 1; k < len(pts); k++ {
			if !pts[k].Date.Before(target) {
				return pts[k].Close/pts[k-1].Close - 1
			}
		}
		return 0
	}
	r22 := rawRet(ahlpxPts, d2022)
	r24 := rawRet(ahltPts, d2024)
	checkDay(mateOverlay, "MATE pre-AHLT (1.25x AHLPX)", d2022, 1.25*r22)
	checkDay(maetOverlay, "MAET pre-AHLT (1.00x AHLPX)", d2022, 1.00*r22)
	checkDay(mateOverlay, "MATE AHLT era (0.833x AHLT)", d2024, (0.125/0.15)*r24)
	checkDay(maetOverlay, "MAET AHLT era (0.67x AHLT)", d2024, (0.10/0.15)*r24)
}
