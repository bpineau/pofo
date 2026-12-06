package scenario

import (
	"context"
	"math/rand/v2"
)

// Annualize compounds consecutive groups of `group` periodic returns into one
// coarser return each: out[k] = Π(1+s[k*group+j]) − 1 for j in [0,group). A
// trailing partial group (when len(s) is not a multiple of group) is dropped.
// With group 12 it turns a path of monthly returns into annual returns.
//
// Grouping is positional from the path's start, not aligned to calendar years:
// months [0..11] form the first "year", [12..23] the second, and so on. For a
// cohort whose history starts in, say, July, the resulting annual returns run
// July-June, not January-December. This is statistically sound (each output is
// still a genuine 12-month compounded return) but means the annual figures are
// not calendar years; do not read them as such.
func Annualize(s Sequence, group int) Sequence {
	if group < 1 {
		return s
	}
	n := len(s) / group
	out := make(Sequence, n)
	for k := 0; k < n; k++ {
		prod := 1.0
		for j := 0; j < group; j++ {
			prod *= 1 + s[k*group+j]
		}
		out[k] = prod - 1
	}
	return out
}

// Compounded wraps a higher-frequency Source and compounds each block of
// Group returns into one, so a monthly bootstrap or cohort source (Group 12)
// yields the annual paths the decumulation kernel expects. It reuses any
// inner Source verbatim; Inner is exported so callers can inspect it (e.g. to
// detect a cohorts source with too little history).
type Compounded struct {
	Inner Source // the higher-frequency source
	Group int    // inner periods per outer one (12: months to years)
}

// Len is the inner length divided by Group (or Inner.Len() when Group <= 1,
// matching Annualize).
func (c Compounded) Len() int {
	if c.Group <= 1 {
		return c.Inner.Len()
	}
	return c.Inner.Len() / c.Group
}

// prepare implements preparer by preparing the inner source.
func (c Compounded) prepare() Source {
	c.Inner = Prepare(c.Inner)
	return c
}

// Draw compounds one inner path into the coarser frequency.
func (c Compounded) Draw(rng *rand.Rand) Sequence {
	return Annualize(c.Inner.Draw(rng), c.Group)
}

func (c Compounded) drawContext(ctx context.Context, rng *rand.Rand) Sequence {
	seq, err := DrawContext(ctx, c.Inner, rng)
	if err != nil {
		return nil
	}
	if c.Group < 1 {
		return seq
	}
	checkCtx := ctx.Done() != nil
	out := make(Sequence, len(seq)/c.Group)
	for k := range out {
		if checkCtx && ctx.Err() != nil {
			return nil
		}
		prod := 1.0
		base := k * c.Group
		for j := range c.Group {
			prod *= 1 + seq[base+j]
		}
		out[k] = prod - 1
	}
	return out
}
