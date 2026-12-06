package decumul

import (
	"encoding/json"
	"math"

	"github.com/bpineau/pofo/pkg/metrics"
)

// SpendCV is the coefficient of variation of delivered real spending across
// every path-year: the standard deviation of the lived standard of living
// divided by its mean. It is the spending-volatility axis of the decumulation
// frontier, the price an adaptive or percentage-of-portfolio rule pays for
// avoiding ruin. 0 for a perfectly steady income, rising as spending swings.
//
// "Lived" is literal: with a Plan.Lifetime, years after the household is gone
// are not zero-income years, they are no years at all, and counting them would
// report an income collapse that nobody experienced.
// An empty lived sample or a zero mean has undefined CV and returns NaN.
func (e Ensemble) SpendCV() float64 {
	_, cv := e.spendMoments()
	return cv
}

// spendMoments is the mean delivered real spending per lived path-year and its
// coefficient of variation.
func (e Ensemble) spendMoments() (mean, cv float64) {
	var sum float64
	var n int
	for _, p := range e.Paths {
		for _, s := range p.Spend[:p.spendYears()] {
			sum += s
			n++
		}
	}
	if n == 0 {
		return math.NaN(), math.NaN()
	}
	mean = sum / float64(n)
	if mean == 0 {
		return 0, math.NaN()
	}
	var v float64
	for _, p := range e.Paths {
		for _, s := range p.Spend[:p.spendYears()] {
			v += (s - mean) * (s - mean)
		}
	}
	return mean, math.Sqrt(v/float64(n)) / mean
}

// SpendStats summarises the lived cost of an adaptive spending policy across
// an ensemble: how often the household actually had to live below its uncut
// standard, when that first happened, and for how long. It quantifies the
// price of the flex/guardrails insurance in lifestyle terms rather than in
// ruin probability.
type SpendStats struct {
	EverCutShare   float64 // share of paths with at least one cut year
	FirstCutMedian float64 // median first cut year, among paths that cut
	CutYearsMedian float64 // median number of cut years, among paths that cut
	CutYearsP90    float64 // 90th percentile of cut years, among paths that cut
}

// SpendStats computes the bundle; the medians are conditional on cutting at
// least once (they answer "if I have to cut, when and for how long?").
// With no cutting paths the conditional figures are NaN, not zero years.
// An empty ensemble has NaN in every field. JSON encodes NaN as null.
func (e Ensemble) SpendStats() SpendStats {
	nan := math.NaN()
	s := SpendStats{nan, nan, nan, nan}
	if len(e.Paths) == 0 {
		return s
	}
	var firsts, lengths []float64
	for _, p := range e.Paths {
		if p.FirstCut >= 0 {
			firsts = append(firsts, float64(p.FirstCut))
			lengths = append(lengths, float64(p.CutYears))
		}
	}
	s.EverCutShare = float64(len(firsts)) / float64(len(e.Paths))
	if len(firsts) > 0 {
		s.FirstCutMedian = metrics.QuantilesInPlace(firsts, 0.50)[0]
		q := metrics.QuantilesInPlace(lengths, 0.50, 0.90)
		s.CutYearsMedian, s.CutYearsP90 = q[0], q[1]
	}
	return s
}

// MarshalJSON writes undefined conditional spending estimates as null.
func (s SpendStats) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct{ EverCutShare, FirstCutMedian, CutYearsMedian, CutYearsP90 jsonNumber }{jsonNumber(s.EverCutShare), jsonNumber(s.FirstCutMedian), jsonNumber(s.CutYearsMedian), jsonNumber(s.CutYearsP90)})
}

// SpendBands returns per-year quantiles of the delivered spending across
// paths: Bands[p][year] is the pcts[p] quantile of Spend that year. It is the
// spending counterpart of the wealth fan, showing how deep and how long the
// dips in living standard get.
//
// Each year's quantiles are taken over the households still ALIVE that year,
// which is the conditional a reader wants ("of those still here, how are they
// living?"); a year nobody reaches holds math.NaN.
func (e Ensemble) SpendBands(pcts []float64) [][]float64 {
	bands := make([][]float64, len(pcts))
	if len(e.Paths) == 0 || e.Years == 0 {
		return bands
	}
	for p := range bands {
		bands[p] = make([]float64, e.Years)
	}
	col := make([]float64, 0, len(e.Paths))
	for y := 0; y < e.Years; y++ {
		col = col[:0]
		for _, path := range e.Paths {
			if y < path.spendYears() {
				col = append(col, path.Spend[y])
			}
		}
		if len(col) == 0 {
			for p := range pcts {
				bands[p][y] = math.NaN()
			}
			continue
		}
		q := metrics.QuantilesInPlace(col, pcts...)
		for p := range pcts {
			bands[p][y] = q[p]
		}
	}
	return bands
}
