package scenario

import (
	"context"
	"math/rand/v2"
	"sort"
)

// PooledBootstrap resamples contiguous blocks from a POOL of separate history
// series, never crossing a series boundary within a block. Each block opens at
// an observation drawn uniformly over the whole pool, so a series is chosen in
// proportion to its length and every year of the pool is equally likely to
// start a block (a short war-split stub is not oversampled), then continues one
// period at a time with probability 1-1/MeanBlock (a stationary bootstrap,
// Politis-Romano), otherwise opens a fresh block the same way.
//
// Unlike a single-history bootstrap, it keeps each series' internal ordering
// intact while mixing across series between blocks: fed the per-country real
// equity records of a broad developed-market sample, it models a "random
// developed-market retiree" whose run can land inside any single market's
// disaster (France or Portugal early-century, Japan post-1990). Pre-averaging
// the series into a diversified world index would erase exactly that sequence
// risk, so the pooling happens here, at draw time, not in the data.
//
// A block that reaches its series' end starts a fresh block rather than
// wrapping to the series' start (StationaryBootstrap's circular wrap would
// join, say, 2020 to 1870 inside one block). The price is a known tilt of the
// sampling weights toward each series' LATER observations, which are reached
// both by a fresh start and by continuation: at continuation q = 1-1/MeanBlock
// the last observation weighs (1+q)/(2+q) against 1/(2+q) for the first on a
// two-point series. On the broad-sample 60/40 pool at MeanBlock 10 it lowers
// the sampled mean real return by 0.14 point a year against equal-year
// weighting (4.90 % vs 5.04 %, measured 2026-12), a conservative tilt, kept
// deliberately. MeanBlock 1 (or less) resamples every period afresh.
type PooledBootstrap struct {
	Series    [][]float64 // separate histories; a block stays within one series
	MeanBlock float64     // mean block length in periods (>=1)
	Periods   int         // path length to produce

	ends  []int // cumulative lengths of Series, filled by prepare
	total int   // sum of lengths of Series, filled by prepare
}

// index returns the cumulative series endpoints and total pool length: the ones
// Prepare computed, or freshly built from Series.
func (p PooledBootstrap) index() ([]int, int) {
	if p.ends != nil && len(p.ends) == len(p.Series) {
		return p.ends, p.total
	}
	ends := make([]int, len(p.Series))
	total := 0
	for i, s := range p.Series {
		total += len(s)
		ends[i] = total
	}
	return ends, total
}

// prepare implements preparer: it computes the cumulative series endpoints once.
func (p PooledBootstrap) prepare() Source {
	p.ends, p.total = p.index()
	return p
}

// Len reports the path length.
func (p PooledBootstrap) Len() int { return p.Periods }

// Draw returns one pooled resampled path. Empty series are never drawn; if the
// pool holds no observation at all it returns a zero path.
func (p PooledBootstrap) Draw(rng *rand.Rand) Sequence {
	return p.drawContext(context.Background(), rng)
}

func (p PooledBootstrap) drawContext(ctx context.Context, rng *rand.Rand) Sequence {
	if p.Periods <= 0 {
		return nil
	}
	out := make(Sequence, p.Periods)
	cont := 0.0 // MeanBlock 1 (or less): every period a fresh draw
	if p.MeanBlock > 1 {
		cont = 1 - 1/p.MeanBlock
	}
	// A fresh block starts at an observation drawn uniformly over the whole
	// pool, so every year of every series is equally likely to open one: a
	// series weighs in proportion to its length, and empty series never come
	// up. ends[i] is the pool index one past series i.
	ends, total := p.index()
	if total == 0 {
		return out
	}
	checkCtx := ctx.Done() != nil
	var cur []float64
	var idx int
	for t := 0; t < p.Periods; t++ {
		if checkCtx && ctx.Err() != nil {
			return nil
		}
		if cur == nil || idx >= len(cur) || (t > 0 && rng.Float64() >= cont) {
			k := rng.IntN(total)
			i := sort.SearchInts(ends, k+1)
			cur, idx = p.Series[i], k-(ends[i]-len(p.Series[i]))
		}
		out[t] = cur[idx]
		idx++
	}
	return out
}
