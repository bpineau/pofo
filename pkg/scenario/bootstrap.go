package scenario

import (
	"context"
	"math"
	"math/rand/v2"
)

// BlockBootstrap resamples contiguous blocks of BlockLen periods from the
// Panel's history (sampling on the time axis, so cross-asset correlations
// and regimes survive), applies Weights (nil uses Panel.Weights) and
// concatenates until Periods returns are produced.
type BlockBootstrap struct {
	Panel    Panel     // the history resampled, real returns per period
	Weights  []float64 // fractions per Panel asset; nil uses Panel.Weights
	BlockLen int       // periods per block; below 1 resamples single periods (1)
	Periods  int       // length of every drawn path

	hist Sequence // Panel combined at Weights, filled by prepare
}

// history is the weighted history to resample: the one Prepare computed, or a
// fresh combination.
func (b BlockBootstrap) history() Sequence {
	if b.hist != nil {
		return b.hist
	}
	return b.Panel.Combine(b.Weights)
}

// prepare implements preparer: it combines the panel once.
func (b BlockBootstrap) prepare() Source {
	b.hist = b.history()
	return b
}

// Len reports the path length.
func (b BlockBootstrap) Len() int { return b.Periods }

// Draw returns one resampled path.
func (b BlockBootstrap) Draw(rng *rand.Rand) Sequence {
	return b.drawContext(context.Background(), rng)
}

func (b BlockBootstrap) drawContext(ctx context.Context, rng *rand.Rand) Sequence {
	return blocks(ctx, rng, b.history(), max(b.BlockLen, 1), b.Periods, func() bool { return false })
}

// StationaryBootstrap is a block bootstrap with random block lengths drawn
// from a geometric distribution of mean MeanBlock (Politis-Romano): each
// period continues the current block with probability 1-1/MeanBlock, else
// starts a new random block. It avoids the fixed-length artefacts of
// BlockBootstrap.
type StationaryBootstrap struct {
	Panel     Panel     // the history resampled, real returns per period
	Weights   []float64 // fractions per Panel asset; nil uses Panel.Weights
	MeanBlock float64   // mean block length, in periods
	Periods   int       // length of every drawn path

	hist Sequence // Panel combined at Weights, filled by prepare
}

// history is the weighted history to resample: the one Prepare computed, or a
// fresh combination.
func (s StationaryBootstrap) history() Sequence {
	if s.hist != nil {
		return s.hist
	}
	return s.Panel.Combine(s.Weights)
}

// prepare implements preparer: it combines the panel once.
func (s StationaryBootstrap) prepare() Source {
	s.hist = s.history()
	return s
}

// Len reports the path length.
func (s StationaryBootstrap) Len() int { return s.Periods }

// Draw returns one resampled path.
func (s StationaryBootstrap) Draw(rng *rand.Rand) Sequence {
	return s.drawContext(context.Background(), rng)
}

func (s StationaryBootstrap) drawContext(ctx context.Context, rng *rand.Rand) Sequence {
	pNew := 1.0
	if s.MeanBlock > 1 {
		pNew = 1 / s.MeanBlock
	}
	return blocks(ctx, rng, s.history(), math.MaxInt, s.Periods, func() bool { return rng.Float64() < pNew })
}

// blocks builds a path of n periods by copying from hist starting at random
// indices. A new block starts when the running block reaches blockLen or
// restart() returns true. hist is treated circularly.
func blocks(ctx context.Context, rng *rand.Rand, hist Sequence, blockLen, n int, restart func() bool) Sequence {
	if n <= 0 {
		return nil
	}
	out := make(Sequence, 0, n)
	h := len(hist)
	if h == 0 {
		return make(Sequence, n)
	}
	checkCtx := ctx.Done() != nil
	pos, left := rng.IntN(h), blockLen
	for len(out) < n {
		if checkCtx && ctx.Err() != nil {
			return nil
		}
		if left == 0 || restart() {
			pos, left = rng.IntN(h), blockLen
		}
		out = append(out, hist[pos%h])
		pos++
		if left != math.MaxInt {
			left--
		}
	}
	return out
}
