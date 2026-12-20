package golden

import (
	"maps"
	"math"
	"testing"

	"github.com/bpineau/pofo/pkg/datasets"
	"github.com/bpineau/pofo/pkg/marketdata"
)

// TestGoldenFOLOWEmbeddedInvariants pins the bundled BNP Paribas Easy Managed
// Futures UCITS ETF (FOLOW, LU3307218399) reconstruction to its structural
// properties: inception splice date, pure-trend tracking against the published
// SG Trend composite (TREND-PURE-NET-USD) and EUR-hedged managed-futures peer
// MFEH, volatility band, and crisis-alpha years.
func TestGoldenFOLOWEmbeddedInvariants(t *testing.T) {
	folow := loadSimdata(t, "FOLOW")
	sgTrend := mustRef(t, "TREND-PURE-NET-USD")
	mfeh := loadSimdata(t, "MFEH")

	if got := day(folow.First().Date); got != "1996-03-26" {
		t.Errorf("FOLOW starts %s, want 1996-03-26", got)
	}
	if got := day(folow.SimulatedBefore); got != "2026-06-29" {
		t.Errorf("FOLOW SimulatedBefore = %s, want 2026-06-29 (EEAU.DE first quote)", got)
	}
	if len(folow.Points) < 7900 {
		t.Fatalf("FOLOW has %d points, expected full 1996-2026 daily series", len(folow.Points))
	}

	// Pre-inception composite era (2000-01-03..2026-06-26): FOLOW tracks
	// TREND-PURE-NET-USD (EUR-hedged, +1.40%/yr fee uplift, 100% notional).
	a := between(t, folow, "2000-01-03", "2026-06-26")
	b := between(t, sgTrend, "2000-01-03", "2026-06-26")
	c := between(t, mfeh, "2000-01-03", "2026-06-26")

	corrSG := monthlyCorrelation(a, b)
	corrMFEH := monthlyCorrelation(a, c)
	vol := annualized(logReturns(a), 252)
	cagrGap := 100 * (cagrOfPoints(a) - cagrOfPoints(b))
	t.Logf("FOLOW 2000-2026: vol %.2f%%, monthly corr vs SG-Trend %.3f, vs MFEH %.3f, CAGR vs USD SG-Trend %+.2f pts/yr",
		100*vol, corrSG, corrMFEH, cagrGap)

	if corrSG < 0.98 {
		t.Errorf("FOLOW monthly correlation vs TREND-PURE-NET-USD = %.3f, want >= 0.98", corrSG)
	}
	if corrMFEH < 0.85 {
		t.Errorf("FOLOW monthly correlation vs EUR-hedged peer MFEH = %.3f, want >= 0.85", corrMFEH)
	}
	if vol < 0.11 || vol > 0.16 {
		t.Errorf("FOLOW 2000-2026 annualized vol = %.2f%%, want 11..16%%", 100*vol)
	}
	// Over 2000-2026 overnight EUR-vs-USD hedge carry (ESTR/EONIA minus
	// SOFR/FedFunds) drags ~0.54%/yr while the fee uplift adds +1.40%/yr,
	// leaving FOLOW ~+0.86 pts/yr above USD SG Trend.
	if cagrGap < -1.5 || cagrGap > 2.0 {
		t.Errorf("FOLOW CAGR gap vs USD TREND-PURE-NET-USD = %+.2f pts/yr, want -1.5..+2.0", cagrGap)
	}

	// Canonical trend-following crisis-alpha years must stay strongly positive.
	for _, tc := range []struct {
		year int
		min  float64
	}{
		{1998, 25.0},
		{2002, 15.0},
		{2008, 15.0},
		{2022, 15.0},
	} {
		if got := calendarYear(t, folow, tc.year); got < tc.min {
			t.Errorf("FOLOW %d return = %+.2f%%, want >= %+.1f%%", tc.year, got, tc.min)
		}
	}
}

// TestGoldenManActiveTrendEmbeddedInvariants pins the three Man Active Trend
// Enhanced stacked ETFs (US MATE, UCITS USD IE000GZJ7UA4, UCITS EUR-hedged
// IE000BS31R00): splice boundaries, crisis-year drawdown mitigation against
// their unstacked equity benchmarks, USD-vs-EUR-hedged share-class coherence,
// and US-vs-UCITS coherence.
func TestGoldenManActiveTrendEmbeddedInvariants(t *testing.T) {
	mate := loadSimdata(t, "MATE")
	maetUSD := loadSimdata(t, "IE000GZJ7UA4")
	maetEUR := loadSimdata(t, "IE000BS31R00")
	sp500 := loadSimdata(t, "SP500")
	msciWorld := loadSimdata(t, "MSCIWORLD")

	for _, tc := range []struct {
		id              string
		s               *marketdata.Series
		simulatedBefore string
	}{
		{"MATE", mate, "2025-12-17"},
		{"IE000GZJ7UA4", maetUSD, "2026-11-04"},
		{"IE000BS31R00", maetEUR, "2026-11-04"},
	} {
		if got := day(tc.s.First().Date); got != "1996-03-26" {
			t.Errorf("%s starts %s, want 1996-03-26", tc.id, got)
		}
		if got := day(tc.s.SimulatedBefore); got != tc.simulatedBefore {
			t.Errorf("%s SimulatedBefore = %s, want %s", tc.id, got, tc.simulatedBefore)
		}
	}

	// Stacking 100% Man AHL trend excess on top of 100% equities must cushion
	// the two canonical equity bear markets (2008 and 2022).
	for _, year := range []int{2008, 2022} {
		mateY := calendarYear(t, mate, year)
		spY := calendarYear(t, sp500, year)
		if mateY <= spY+8.0 {
			t.Errorf("%d: MATE (%+.2f%%) should cushion SP500 (%+.2f%%) by > 8 pts", year, mateY, spY)
		}
		maetY := calendarYear(t, maetUSD, year)
		worldY := calendarYear(t, msciWorld, year)
		if maetY <= worldY+8.0 {
			t.Errorf("%d: IE000GZJ7UA4 (%+.2f%%) should cushion MSCIWORLD (%+.2f%%) by > 8 pts", year, maetY, worldY)
		}
	}

	// Share-class hedge coherence over the full simulated span: USD and
	// EUR-hedged UCITS classes carry the exact same underlying exposure, so
	// monthly returns must correlate >= 0.99 and EUR-hedged must trail USD by
	// the historical USD-EUR overnight carry (+0.69 pts/yr measured over
	// 1996-2026 with SOFR/FedFunds vs ESTR/EONIA, free of 2007-2012 3M
	// EURIBOR bank credit-spread distortion and pre-2009 month-end jumps).
	u := between(t, maetUSD, "1996-03-26", "2026-11-03")
	e := between(t, maetEUR, "1996-03-26", "2026-11-03")
	corrHedge := monthlyCorrelation(u, e)
	carryGap := 100 * (cagrOfPoints(u) - cagrOfPoints(e))
	t.Logf("MAET USD vs EUR-hedged 1996-2026: monthly corr %.4f, CAGR gap %+.2f pts/yr", corrHedge, carryGap)

	if corrHedge < 0.99 {
		t.Errorf("IE000GZJ7UA4 vs IE000BS31R00 monthly correlation = %.4f, want >= 0.99", corrHedge)
	}
	if carryGap < 0.3 || carryGap > 2.5 {
		t.Errorf("IE000GZJ7UA4 minus IE000BS31R00 CAGR = %+.2f pts/yr, want +0.3..+2.5 (USD-EUR overnight carry)", carryGap)
	}
	// Overnight hedge carry guard for 2007: US overnight rates (~5.0%) sat
	// well above EONIA (~3.9%), so EUR-hedged MUST trail USD in 2007
	// (3M EURIBOR vs 3M T-bill inverted this to +0.32% due to bank credit risk).
	carry2007 := calendarYear(t, maetEUR, 2007) - calendarYear(t, maetUSD, 2007)
	if carry2007 > -0.3 {
		t.Errorf("2007 MAET-EUR minus MAET-USD = %+.2f pts, want < -0.3 (overnight EONIA - FedFunds)", carry2007)
	}
	// Smooth daily hedge guard: no pre-2009 month-end stair-step jumps.
	u00 := between(t, maetUSD, "2000-01-03", "2026-11-03")
	e00 := between(t, maetEUR, "2000-01-03", "2026-11-03")
	ru00, re00 := logReturns(u00), logReturns(e00)
	if len(ru00) == len(re00) && len(ru00) > 100 {
		diffs := make([]float64, len(ru00))
		for i := range ru00 {
			diffs[i] = re00[i] - ru00[i]
		}
		if dTE := 100 * annualized(diffs, 252); dTE > 0.30 {
			t.Errorf("MAET-EUR vs MAET-USD daily carry TE = %.2f%%/yr, want <= 0.30%% (no month-end jumps)", dTE)
		}
	}

	// Equity/overlay clock synchronization guard: both UCITS classes must use
	// a NY-close MSCI World core (URTH/MSCIWORLD) on the same 16:00 NY clock
	// as AHLPX, never London-close IWDA.L (which carried dead 2009-2011 prints
	// and split US afternoon crisis moves across two days).
	for _, tc := range []struct {
		date   string
		lo, hi float64
	}{
		{"2010-08-06", -1.5, 1.5},   // IWDA.L had a stale +4.81% LSE jump
		{"2011-08-08", -15.0, -3.0}, // US downgrade: IWDA.L gave phantom +2.75%
		{"2020-03-16", -18.0, -7.0}, // COVID crash: IWDA.L gave phantom -0.88%
		{"2025-04-09", 5.0, 15.0},   // tariff pause: IWDA.L gave phantom -3.57%
	} {
		for _, sc := range []struct {
			id string
			s  *marketdata.Series
		}{{"IE000GZJ7UA4", maetUSD}, {"IE000BS31R00", maetEUR}} {
			got := 100 * dayReturnOn(t, sc.s, tc.date)
			if got < tc.lo || got > tc.hi {
				t.Errorf("%s on %s: return %+.2f%% outside [%.1f%%, %.1f%%] (clock desync or stale equity feed)",
					sc.id, tc.date, got, tc.lo, tc.hi)
			}
		}
	}

	// Cross-fund comparability over 2000-2026: using SG Trend pre-2014 and no
	// overlay donor fee add-back keeps MATE aligned with RSST and IE000GZJ7UA4
	// aligned with Winton (IE000O1VI174), preventing a multi-point survivorship
	// or fee-asymmetry bias in portfolio comparisons and optimizations.
	rsst := loadSimdata(t, "RSST")
	winton := loadSimdata(t, "IE000O1VI174")
	for _, pair := range []struct {
		name string
		a, b *marketdata.Series
	}{
		{"MATE vs RSST", mate, rsst},
		{"IE000GZJ7UA4 vs Winton", maetUSD, winton},
	} {
		pa := between(t, pair.a, "2000-01-03", "2026-11-30")
		pb := between(t, pair.b, "2000-01-03", "2026-11-30")
		mc := monthlyCorrelation(pa, pb)
		gap := 100 * (cagrOfPoints(pa) - cagrOfPoints(pb))
		t.Logf("%s 2000-2026: monthly corr %.3f, CAGR gap %+.2f pts/yr", pair.name, mc, gap)
		if mc < 0.95 {
			t.Errorf("%s monthly correlation = %.3f, want >= 0.95", pair.name, mc)
		}
		if math.Abs(gap) > 1.5 {
			t.Errorf("%s CAGR gap = %+.2f pts/yr, want within +-1.5", pair.name, gap)
		}
	}

	// US twin (S&P 500 + Man AHL) vs UCITS USD (MSCI World + Man AHL): same
	// overlay and closely correlated developed-equity base.
	m := between(t, mate, "2000-01-03", "2026-12-15")
	w := between(t, maetUSD, "2000-01-03", "2026-12-15")
	corrUSUCITS := monthlyCorrelation(m, w)
	volDiff := 100 * math.Abs(annualized(logReturns(m), 252)-annualized(logReturns(w), 252))
	t.Logf("MATE vs IE000GZJ7UA4 2000-2026: monthly corr %.3f, vol diff %.2f pts", corrUSUCITS, volDiff)

	if corrUSUCITS < 0.90 {
		t.Errorf("MATE vs IE000GZJ7UA4 monthly correlation = %.3f, want >= 0.90", corrUSUCITS)
	}
	if volDiff > 3.0 {
		t.Errorf("MATE vs IE000GZJ7UA4 annualized vol diff = %.2f pts, want <= 3.0", volDiff)
	}

	// Isolated trend-sleeve volatility ratio over the simulated era: US MATE
	// targets 12.5% trend vol vs 10% for UCITS MAET (ratio 1.25x, per Man
	// Group). Monthly returns remove the NY-close (URTH) vs London-close
	// (MSCIWORLD/IWDA) clock offset when subtracting each equity benchmark.
	mateTrend := isolatedMonthlyExcessReturns(t, between(t, mate, "2000-01-03", "2025-12-16"), between(t, sp500, "2000-01-03", "2025-12-16"))
	maetTrend := isolatedMonthlyExcessReturns(t, between(t, maetUSD, "2000-01-03", "2025-12-16"), between(t, msciWorld, "2000-01-03", "2025-12-16"))
	volMateTrend := annualized(mateTrend, 12)
	volMaetTrend := annualized(maetTrend, 12)
	trendRatio := volMateTrend / volMaetTrend
	t.Logf("Isolated monthly trend sleeve vol 2000-2025: MATE %.2f%%, MAET %.2f%%, ratio %.3fx (target 1.250x)",
		100*volMateTrend, 100*volMaetTrend, trendRatio)
	if trendRatio < 1.20 || trendRatio > 1.30 {
		t.Errorf("isolated monthly trend vol ratio MATE/MAET = %.3fx, want 1.20..1.30 (12.5%%/10%%)", trendRatio)
	}

	// Catalog FX metadata invariants (per Man Group): IE000GZJ7UA4 holds
	// unhedged MSCI World equity in USD (matching Winton IE000O1VI174's
	// look-through FX map), while IE000BS31R00 hedges the overall USD NAV
	// into EUR.
	byID := map[string]datasets.Asset{}
	for _, a := range datasets.Catalog() {
		byID[a.ID] = a
	}
	catUSD, ok := byID["IE000GZJ7UA4"]
	if !ok {
		t.Fatal("IE000GZJ7UA4 missing from catalog")
	}
	catEUR, ok := byID["IE000BS31R00"]
	if !ok {
		t.Fatal("IE000BS31R00 missing from catalog")
	}
	catWinton, ok := byID["IE000O1VI174"]
	if !ok {
		t.Fatal("IE000O1VI174 missing from catalog")
	}
	if catUSD.CurrencyHedged || catUSD.HedgedTo != "" {
		t.Errorf("IE000GZJ7UA4 currency_hedged=%v hedged_to=%q, want unhedged equity beta in USD", catUSD.CurrencyHedged, catUSD.HedgedTo)
	}
	if !maps.Equal(catUSD.CurrencyExposure, catWinton.CurrencyExposure) {
		t.Errorf("IE000GZJ7UA4 currency_exposure = %v, want match with Winton %v", catUSD.CurrencyExposure, catWinton.CurrencyExposure)
	}
	if !catEUR.CurrencyHedged || catEUR.HedgedTo != "EUR" {
		t.Errorf("IE000BS31R00 currency_hedged=%v hedged_to=%q, want true / EUR", catEUR.CurrencyHedged, catEUR.HedgedTo)
	}
}

func isolatedMonthlyExcessReturns(t *testing.T, stacked, core []marketdata.Point) []float64 {
	t.Helper()
	monthEnds := func(pts []marketdata.Point) map[string]float64 {
		m := map[string]float64{}
		for _, p := range pts {
			m[p.Date.Format("2006-01")] = p.Close
		}
		return m
	}
	sm, cm := monthEnds(stacked), monthEnds(core)
	var months []string
	seen := map[string]bool{}
	for _, p := range stacked {
		k := p.Date.Format("2006-01")
		if _, ok := cm[k]; ok && !seen[k] {
			seen[k] = true
			months = append(months, k)
		}
	}
	if len(months) < 120 {
		t.Fatalf("isolatedMonthlyExcessReturns: only %d shared months", len(months))
	}
	out := make([]float64, 0, len(months)-1)
	for i := 1; i < len(months); i++ {
		rs := sm[months[i]]/sm[months[i-1]] - 1
		rc := cm[months[i]]/cm[months[i-1]] - 1
		out = append(out, rs-rc)
	}
	return out
}

func dayReturnOn(t *testing.T, s *marketdata.Series, dateStr string) float64 {
	t.Helper()
	d := mustDate(t, dateStr)
	for i := 1; i < len(s.Points); i++ {
		if s.Points[i].Date.Equal(d) {
			return s.Points[i].Close/s.Points[i-1].Close - 1
		}
	}
	t.Fatalf("%s: no point on %s", s.Symbol, dateStr)
	return 0
}
