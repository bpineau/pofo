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
	var out Sequence
	seq, err := blocksInto(ctx, rng, b.history(), max(b.BlockLen, 1), b.Periods, &out, func() bool { return false })
	if err != nil {
		return nil
	}
	return seq
}

func (b BlockBootstrap) drawInto(ctx context.Context, rng *rand.Rand, scratch *Sequence) (Sequence, error) {
	return blocksInto(ctx, rng, b.history(), max(b.BlockLen, 1), b.Periods, scratch, func() bool { return false })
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
	var out Sequence
	seq, err := s.drawInto(ctx, rng, &out)
	if err != nil {
		return nil
	}
	return seq
}

func (s StationaryBootstrap) drawInto(ctx context.Context, rng *rand.Rand, scratch *Sequence) (Sequence, error) {
	pNew := 1.0
	if s.MeanBlock > 1 {
		pNew = 1 / s.MeanBlock
	}
	return blocksInto(ctx, rng, s.history(), math.MaxInt, s.Periods, scratch, func() bool { return rng.Float64() < pNew })
}

// blocksInto builds a path of n periods into *dst by copying from hist starting
// at random indices. A new block starts when the running block reaches blockLen
// or restart() returns true. hist is treated circularly.
func blocksInto(ctx context.Context, rng *rand.Rand, hist Sequence, blockLen, n int, dst *Sequence, restart func() bool) (Sequence, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if n <= 0 {
		return nil, nil
	}
	out := *dst
	if cap(out) < n {
		out = make(Sequence, 0, n)
	} else {
		out = out[:0]
	}
	h := len(hist)
	if h == 0 {
		out = out[:n]
		clear(out)
		*dst = out
		return out, nil
	}
	checkCtx := ctx.Done() != nil
	pos, left := rng.IntN(h), blockLen
	for len(out) < n {
		if checkCtx && ctx.Err() != nil {
			return nil, ctx.Err()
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
	*dst = out
	return out, nil
}
