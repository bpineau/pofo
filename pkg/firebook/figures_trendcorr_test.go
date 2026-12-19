package firebook

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/bpineau/pofo/pkg/datasets"
	"github.com/bpineau/pofo/pkg/marketdata"
	"github.com/bpineau/pofo/pkg/metrics"
)

// trendCorrWindow is the rolling window the plate uses: 252 common trading days,
// i.e. the twelve months its title claims.
const trendCorrWindow = 252

// trendCorrRecord recomputes, from pkg/datasets alone, the whole series the
// conditional-correlation plate freezes: the Pearson correlation of the daily
// returns of the bundled SG Trend Index (TREND-PURE-NET-USD, refdata) and of
// the S&P 500 total return (SP500, simdata) over the trailing 252 days both
// series quote, read at every completed month end from January 2001. It
// returns the month key of each reading (year*12 + month - 1) and the
// correlation itself.
func trendCorrRecord(t *testing.T) (months []int, corr []float64) {
	t.Helper()
	frozenAgainstData(t)
	tr, ok, err := marketdata.ReadSimdataFS(datasets.Refdata(), "TREND-PURE-NET-USD")
	if err != nil || !ok {
		t.Fatalf("bundled TREND-PURE-NET-USD refdata: ok=%v err=%v", ok, err)
	}
	sp, ok, err := marketdata.ReadSimdataFS(datasets.Simdata(), "SP500")
	if err != nil || !ok {
		t.Fatalf("bundled SP500 simdata: ok=%v err=%v", ok, err)
	}
	p, err := marketdata.NewPanel(marketdata.Daily, tr, sp)
	if err != nil {
		t.Fatal(err)
	}
	for i := trendCorrWindow - 1; i < p.Len(); i++ {
		end := p.Ends[i]
		if i+1 < p.Len() {
			if p.Ends[i+1].Month() == end.Month() {
				continue // wait for the next month to confirm the final common close
			}
		} else if end.AddDate(0, 0, 1).Month() == end.Month() {
			continue // exclude a trailing incomplete month
		}
		k := end.Year()*12 + int(end.Month()) - 1
		if k < trendCorrStart {
			continue
		}
		months = append(months, k)
		from := i - trendCorrWindow + 1
		corr = append(corr, metrics.Corr(p.R[0][from:i+1], p.R[1][from:i+1]))
	}
	return months, corr
}

// The plate's monthly readings are frozen literals; recompute every one of
// them from pkg/datasets and fail on any drift.
func TestTrendCorrMatchesTheRecord(t *testing.T) {
	months, corr := trendCorrRecord(t)
	if got, want := len(corr), len(trendCorrPoints); got != want {
		t.Fatalf("the record closes %d twelve-month windows, the plate freezes %d", got, want)
	}
	if last := months[len(months)-1]; last != 2026*12+int(time.November)-1 {
		t.Errorf("the last recorded window (month key %d) must be November 2026, the last complete month the plate freezes", last)
	}
	if months[0] != trendCorrStart {
		t.Fatalf("the first plotted window closes at month key %d, the plate assumes %d (January 2001)", months[0], trendCorrStart)
	}
	for i := 1; i < len(months); i++ {
		if months[i] != months[i-1]+1 {
			t.Fatalf("the record skips a month at index %d (key %d after %d)", i, months[i], months[i-1])
		}
	}
	for i, want := range trendCorrPoints {
		if math.Round(corr[i]*100)/100 != want {
			t.Errorf("window %d (month key %d): the record reads %.4f, the plate freezes %.2f", i, months[i], corr[i], want)
		}
	}
}

// The two annotated records must really be the period's extremes, and their
// dates must be the ones the plate writes out.
func TestTrendCorrExtremesAreTheRealOnes(t *testing.T) {
	months, corr := trendCorrRecord(t)
	lo, hi := 0, 0
	for i, v := range corr {
		if v < corr[lo] {
			lo = i
		}
		if v > corr[hi] {
			hi = i
		}
	}
	if lo != trendCorrMinIdx {
		t.Errorf("the record bottoms at index %d (month key %d, %.4f), the plate annotates index %d",
			lo, months[lo], corr[lo], trendCorrMinIdx)
	}
	if hi != trendCorrMaxIdx {
		t.Errorf("the record peaks at index %d (month key %d, %.4f), the plate annotates index %d",
			hi, months[hi], corr[hi], trendCorrMaxIdx)
	}
	// The labels name April 2003 and May 2010.
	for _, c := range []struct {
		idx        int
		year       int
		month      time.Month
		label, why string
	}{
		{trendCorrMinIdx, 2003, time.April, "avril 2003", "trough"},
		{trendCorrMaxIdx, 2010, time.May, "mai 2010", "peak"},
	} {
		k := months[c.idx]
		if got, want := k, c.year*12+int(c.month)-1; got != want {
			t.Errorf("the %s sits at month key %d, the plate labels it %s", c.why, got, c.label)
		}
		if !strings.Contains(figTrendCorrelation(), c.label) {
			t.Errorf("the plate no longer names %s", c.label)
		}
	}
}

// The plate's two headline numbers, the period mean and the share of months
// outside the flat band, must match the unrounded record.
func TestTrendCorrHeadlineNumbers(t *testing.T) {
	_, corr := trendCorrRecord(t)
	outside := 0
	for _, v := range corr {
		if math.Abs(v) > trendCorrBand {
			outside++
		}
	}
	mean := metrics.Mean(corr)
	if got, want := math.Round(mean*100), math.Round(trendCorrMean()*100); got != want {
		t.Errorf("the record's mean rounds to %+.2f, the plate prints %+.2f", got/100, want/100)
	}
	// Use the full-precision readings to determine which side of the band each
	// month is on, including those that round to its boundary on the curve.
	if outside != trendCorrOutsideMonths {
		t.Errorf("the record has %d months outside ±%.1f, the plate prints %d", outside, trendCorrBand, trendCorrOutsideMonths)
	}
	// Both dated examples in the article should match the plotted readings.
	if v := trendCorrPoints[(2008-2001)*12+11]; v != -0.42 {
		t.Errorf("end of 2008 reads %+.2f: the article claims −0.42", v)
	}
	if v := trendCorrPoints[(2021-2001)*12+11]; v != 0.50 {
		t.Errorf("end of 2021 reads %+.2f: the article claims +0.50", v)
	}
}

// House rules on the rendered plate: no rgba, no opacity, no em-dash, no rotated
// label, and nothing running past the frozen viewBox.
func TestTrendCorrPlateRespectsTheHouseRules(t *testing.T) {
	svg := figTrendCorrelation()
	if !strings.Contains(svg, `viewBox="0 0 640 422"`) {
		t.Error("the plate's viewBox moved: recheck the rendered PNG before freezing it")
	}
	for _, banned := range []string{"rgba(", "opacity", "\u2014", "\u2013", "rotate(", "mars 2022"} {
		if strings.Contains(svg, banned) {
			t.Errorf("the plate uses %q, banned in this figure", banned)
		}
	}
	for _, want := range []string{"MANAGED FUTURES", "SG Trend Index", "moyenne", "acheteur d'actions", "vendeur d'actions", "programmes réels"} {
		if !strings.Contains(svg, want) {
			t.Errorf("the plate no longer carries %q", want)
		}
	}
}
