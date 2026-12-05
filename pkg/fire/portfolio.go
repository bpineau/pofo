package fire

import (
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/bpineau/pofo/pkg/marketdata"
	"github.com/bpineau/pofo/pkg/metrics"
	"github.com/bpineau/pofo/pkg/scenario"
)

// AssetSeries is one holding's weight and its (nominal) price points,
// already converted to the report currency.
type AssetSeries struct {
	Weight float64            // fraction of the portfolio
	Points []marketdata.Point // nominal closes in the report currency
	// Junctions are definition changes in either the prices or their deflator.
	// A monthly interval crossing one is excluded, never counted as a return.
	Junctions []time.Time
}

// Coverage is what BuildMonthlyPanel kept of the history it was given, and
// what it had to leave out. The page states every exclusion (Notes), so a
// panel shorter than its holdings' history is never shorter in silence.
type Coverage struct {
	First, Last time.Time // first and last month of the panel (first of the month, UTC)

	// DeflatorStart is the deflator's first date when nominal history began
	// before it, and those months were left out: a real return needs the
	// price level at both ends, and holding the first level flat backwards
	// would read every earlier nominal return as a real one. Zero when
	// nothing was cut.
	DeflatorStart time.Time

	// DeflatorEnd is the deflator's last date when nominal history ran past
	// it, and those trailing months were left out: holding the last level
	// flat forward would read later nominal returns as zero-inflation real
	// ones. Zero when nothing was cut.
	DeflatorEnd time.Time

	// GapMonths counts the months shared by every holding that lay outside
	// the panel's one contiguous run (the longest; the latest on a tie):
	// the scenario models chain consecutive months, so two runs joined
	// across a hole would read as adjacent. Zero when the history is whole.
	GapMonths int
	// JunctionMonths counts distinct months excluded for definition changes.
	JunctionMonths int

	// Partial is the first day of an unfinished trailing month left out (a
	// holding's last quote before that month's last weekday), zero when
	// every holding's last month was complete: a few sessions are not a
	// month's return. Routine with live quotes, so Notes leaves it out.
	Partial time.Time
}

// Notes renders the exclusions as sentences for the page, none when the
// panel is the holdings' whole shared history.
func (c Coverage) Notes() []string {
	var out []string
	if c.JunctionMonths > 0 {
		out = append(out, fmt.Sprintf("%d month(s) crossing a price or inflation definition change are left out; those level jumps are not investment returns.", c.JunctionMonths))
	}
	if !c.DeflatorStart.IsZero() {
		out = append(out, fmt.Sprintf("History before %s is left out: the inflation series starts there, and a real return needs the price level at both ends.",
			c.DeflatorStart.Format("2006-01")))
	}
	if !c.DeflatorEnd.IsZero() {
		out = append(out, fmt.Sprintf("History from %s on is left out: the inflation series ends with that month, and a month needs the price level at its end to be deflated.",
			c.DeflatorEnd.Format("2006-01")))
	}
	if c.GapMonths > 0 {
		out = append(out, fmt.Sprintf("%d month(s) of history outside the longest unbroken stretch are left out: the models chain consecutive months and must not join two stretches across a hole.",
			c.GapMonths))
	}
	// Partial is no note: a live quote is nearly always a few sessions into
	// its month, so the page would carry the same caveat forever.
	return out
}

// BuildMonthlyPanel deflates each asset by hicp and aligns the resulting
// monthly real returns into a scenario.Panel (indexed [asset][month]). Rows are
// aligned on shared calendar months (intersection of month keys), not by
// trailing position, so holdings with different start/end months stay
// column-aligned: every column is the same month across all assets. Monthly
// sampling gives the historical models ~12x more data points than annual, so
// the bootstrap captures intra-year regimes and the cohorts model has many
// more windows.
//
// Six rules keep a month from being wrong, each reported in the Coverage:
// only genuine one-month returns count (a return spanning a hole is dropped);
// intervals crossing AssetSeries.Junctions are excluded;
// a holding's unfinished last month is dropped; a return starting before the
// deflator's first date or ending after its last date is dropped (it would be
// nominal, read as real); and
// the panel is ONE contiguous run of months, the longest the holdings share,
// since every scenario model treats consecutive columns as consecutive months.
func BuildMonthlyPanel(assets []AssetSeries, hicp []marketdata.Point) (scenario.Panel, Coverage, error) {
	var cov Coverage
	if len(assets) == 0 {
		return scenario.Panel{}, cov, fmt.Errorf("no assets")
	}
	if len(hicp) == 0 {
		return scenario.Panel{}, cov, fmt.Errorf("no inflation series to deflate by")
	}
	// Per asset, the real return of each calendar month keyed by month index,
	// keeping only months whose previous month is also present (true one-month
	// returns). counts tracks how many assets cover each month.
	perAsset := make([]map[int]float64, len(assets))
	weights := make([]float64, len(assets))
	counts := make(map[int]int)
	junctionMonths := make(map[int]bool)
	floor := hicp[0].Date
	ceiling := hicp[len(hicp)-1].Date
	minKey, maxKey := 0, 0
	for i, a := range assets {
		pts := lastPerMonth(a.Points)
		if n := len(pts); n > 0 && !monthComplete(pts[n-1].Date) {
			m := time.Date(pts[n-1].Date.Year(), pts[n-1].Date.Month(), 1, 0, 0, 0, 0, time.UTC)
			if m.After(cov.Partial) {
				cov.Partial = m
			}
			pts = pts[:n-1]
		}
		if len(pts) > 0 {
			lo, hi := monthKey(pts[0].Date), monthKey(pts[len(pts)-1].Date)
			if i == 0 || lo > minKey {
				minKey = lo
			}
			if i == 0 || hi < maxKey {
				maxKey = hi
			}
		}
		rets := scenario.Deflate(pts, hicp)
		m := make(map[int]float64, len(rets))
	months:
		for j, r := range rets {
			key := monthKey(pts[j+1].Date)
			if key != monthKey(pts[j].Date)+1 {
				continue // not calendar-consecutive: a spanning return, drop it
			}
			if pts[j].Date.Before(floor) {
				cov.DeflatorStart = floor // no price level at the start
				continue
			}
			if pts[j+1].Date.After(ceiling) {
				cov.DeflatorEnd = ceiling // no price level at the end
				continue
			}
			for _, junction := range a.Junctions {
				if junction.After(pts[j].Date) && !junction.After(pts[j+1].Date) {
					junctionMonths[key] = true
					continue months
				}
			}
			m[key] = r
			counts[key]++
		}
		perAsset[i] = m
		weights[i] = a.Weight
	}
	for key := range junctionMonths {
		if key >= minKey && key <= maxKey {
			cov.JunctionMonths++
		}
	}
	// Months covered by every asset, in ascending order.
	var common []int
	for key, c := range counts {
		if c == len(assets) {
			common = append(common, key)
		}
	}
	sort.Ints(common)
	if len(common) == 0 {
		return scenario.Panel{}, cov, fmt.Errorf("not enough overlapping monthly history")
	}
	run := longestRun(common)
	cov.GapMonths = len(common) - len(run)
	cov.First, cov.Last = monthStart(run[0]), monthStart(run[len(run)-1])
	if !cov.DeflatorStart.IsZero() && cov.First.After(cov.DeflatorStart.AddDate(0, 1, 0)) {
		cov.DeflatorStart = time.Time{} // the holdings start after it anyway
	}
	if !cov.DeflatorEnd.IsZero() {
		endMonth := time.Date(cov.DeflatorEnd.Year(), cov.DeflatorEnd.Month(), 1, 0, 0, 0, 0, time.UTC)
		if cov.Last.Before(endMonth.AddDate(0, -1, 0)) {
			cov.DeflatorEnd = time.Time{} // another holding ended earlier anyway
		}
	}
	rows := make([][]float64, len(assets))
	for i := range assets {
		row := make([]float64, len(run))
		for k, key := range run {
			row[k] = perAsset[i][key]
		}
		rows[i] = row
	}
	return scenario.Panel{Returns: rows, Weights: normalize(weights)}, cov, nil
}

// longestRun is the longest stretch of consecutive month keys in keys
// (ascending), the latest one on a tie.
func longestRun(keys []int) []int {
	best, start := keys[:1], 0
	for i := 1; i <= len(keys); i++ {
		if i < len(keys) && keys[i] == keys[i-1]+1 {
			continue
		}
		if i-start >= len(best) {
			best = keys[start:i]
		}
		start = i
	}
	return best
}

// monthComplete reports whether a last quote on d closes its month: it falls
// on or after the month's last weekday (the marketdata.NewPanel rule).
func monthComplete(d time.Time) bool {
	last := time.Date(d.Year(), d.Month()+1, 0, 0, 0, 0, 0, time.UTC)
	for last.Weekday() == time.Saturday || last.Weekday() == time.Sunday {
		last = last.AddDate(0, 0, -1)
	}
	return !d.Before(last)
}

// monthKey maps a date to a dense month index (year*12 + month), so consecutive
// calendar months differ by exactly one.
func monthKey(t time.Time) int { return t.Year()*12 + int(t.Month()) - 1 }

// monthStart is the first day of the month monthKey numbered key.
func monthStart(key int) time.Time {
	return time.Date(key/12, time.Month(key%12+1), 1, 0, 0, 0, 0, time.UTC)
}

// lastPerMonth keeps the last point of each calendar month, ascending.
func lastPerMonth(points []marketdata.Point) []marketdata.Point {
	var out []marketdata.Point
	sameMonth := func(a, b time.Time) bool {
		return a.Year() == b.Year() && a.Month() == b.Month()
	}
	for _, p := range points {
		if n := len(out); n > 0 && sameMonth(out[n-1].Date, p.Date) {
			out[n-1] = p
		} else {
			out = append(out, p)
		}
	}
	return out
}

// Fit seeds the parametric sliders from a portfolio's history: the i.i.d.
// annual Student-t the kernel draws from.
type Fit struct {
	Mu    float64 // mean realised annual real return
	Sigma float64 // annualised volatility, from the monthly dispersion (σ_m·√12)
	Df    float64 // Student-t dof seeded from the monthly excess kurtosis
}

// Valid reports whether the fit carries usable estimates (positive volatility
// from at least 12 consecutive monthly returns, so at least one annual
// compounded return exists). Seeding the UI sliders with mu=0/sigma=0 turns
// the central case into a certain-doom model, so callers must keep their
// defaults when a fit is not Valid.
func (f Fit) Valid() bool { return f.Sigma > 0 }

// FitParametric estimates the parametric annual model from a monthly panel.
//
//   - Mu is the arithmetic mean of the realised annual real returns.
//   - Sigma is the monthly real-return standard deviation scaled by √12, far
//     more stable than the std of the ~20 annual points and the right i.i.d.
//     annual sigma for the model. It is typically BELOW the volatility shown on
//     the main report (daily returns ×√252): daily-annualised vol overstates
//     the dispersion realised at an annual horizon when returns mean-revert or
//     trend (vol drag). The slider lets the user raise it for a more
//     conservative test.
//   - Df is seeded from the monthly excess kurtosis (Student-t excess kurtosis
//     6/(df−4)). It is a rough hint: monthly returns are fatter-tailed than the
//     annual aggregates the model actually draws (returns sum toward normal), so
//     this errs toward heavier tails. A user-adjustable seed, not a precise fit.
func FitParametric(panel scenario.Panel, weights []float64) Fit {
	monthly := panel.Combine(weights)
	annual := scenario.Annualize(monthly, 12)
	if len(annual) == 0 || len(monthly) < 2 {
		return Fit{}
	}
	return Fit{
		Mu:    metrics.Mean(annual),
		Sigma: stdev(monthly) * math.Sqrt(12),
		Df:    dofFromKurtosis(metrics.ExcessKurtosis(monthly)),
	}
}

// stdev is the sample (n−1) standard deviation; 0 for fewer than two points.
func stdev(xs []float64) float64 {
	if len(xs) < 2 {
		return 0
	}
	m := metrics.Mean(xs)
	var s float64
	for _, x := range xs {
		s += (x - m) * (x - m)
	}
	return math.Sqrt(s / float64(len(xs)-1))
}

// dofFromKurtosis maps a sample excess kurtosis to a Student-t dof seed,
// inverting the t excess kurtosis 6/(df-4). Thin-tailed or undefined samples
// map to the near-normal end (30); for any positive excess kurtosis,
// 4+6/excess is strictly above 4 and capped at 30.
func dofFromKurtosis(excess float64) float64 {
	if math.IsNaN(excess) || excess <= 0 {
		return 30
	}
	return math.Min(4+6/excess, 30)
}

// normalize scales weights to sum to 1 (returned unchanged if they sum to 0).
func normalize(w []float64) []float64 {
	sum := 0.0
	for _, x := range w {
		sum += x
	}
	if sum == 0 {
		return w
	}
	out := make([]float64, len(w))
	for i, x := range w {
		out[i] = x / sum
	}
	return out
}
