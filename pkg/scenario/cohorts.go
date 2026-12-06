package scenario

import (
	"context"
	"math/rand/v2"
)

// HistoricalCohorts yields every actual historical window of Periods
// consecutive returns from the Panel, with no resampling: the deterministic
// "every retirement start date" backtest. Count is the number of windows;
// Draw picks one at random so it also satisfies Source.
type HistoricalCohorts struct {
	Panel   Panel     // the history the windows are cut from, real returns per period
	Weights []float64 // fractions per Panel asset; nil uses Panel.Weights
	Periods int       // length of every window

	hist Sequence // Panel combined at Weights, filled by prepare
}

// history is the weighted history to window: the one Prepare computed, or a
// fresh combination.
func (h HistoricalCohorts) history() Sequence {
	if h.hist != nil {
		return h.hist
	}
	return h.Panel.Combine(h.Weights)
}

// prepare implements preparer: it combines the panel once.
func (h HistoricalCohorts) prepare() Source {
	h.hist = h.history()
	return h
}

// Len reports the path length.
func (h HistoricalCohorts) Len() int { return h.Periods }

// Count is the number of distinct start windows, 0 when history is shorter
// than Periods.
func (h HistoricalCohorts) Count() int {
	if h.Periods <= 0 {
		return 0
	}
	if n := h.Panel.Periods() - h.Periods + 1; n > 0 {
		return n
	}
	return 0
}

// Cohort returns the i-th historical window (start index i), or nil when out
// of bounds.
func (h HistoricalCohorts) Cohort(i int) Sequence {
	if h.Periods <= 0 || i < 0 {
		return nil
	}
	hist := h.history()
	if i+h.Periods > len(hist) {
		return nil
	}
	return Sequence(append([]float64(nil), hist[i:i+h.Periods]...))
}

// Draw returns a uniformly random cohort.
func (h HistoricalCohorts) Draw(rng *rand.Rand) Sequence {
	if h.Periods <= 0 {
		return nil
	}
	if h.Count() == 0 {
		return make(Sequence, h.Periods)
	}
	return h.Cohort(rng.IntN(h.Count()))
}

// drawInto returns a read-only view of a uniformly random cohort (avoiding a
// copy when Compounded immediately reduces it), using *scratch only for the
// degenerate zero-window fallback.
func (h HistoricalCohorts) drawInto(ctx context.Context, rng *rand.Rand, scratch *Sequence) (Sequence, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if h.Periods <= 0 {
		return nil, nil
	}
	cnt := h.Count()
	if cnt == 0 {
		out := *scratch
		if cap(out) < h.Periods {
			out = make(Sequence, h.Periods)
		} else {
			out = out[:h.Periods]
			clear(out)
		}
		*scratch = out
		return out, nil
	}
	i := rng.IntN(cnt)
	hist := h.history()
	if i+h.Periods > len(hist) {
		return nil, nil
	}
	return hist[i : i+h.Periods], nil
}
