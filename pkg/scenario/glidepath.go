package scenario

import (
	"context"
	"math"
	"math/rand/v2"
)

// Glidepath draws a two-asset (equity, bond) real-return path whose equity
// weight moves linearly from StartEquity to EndEquity across the horizon. A
// rising-equity glidepath (a low equity weight at retirement climbing later, the
// Pfau-Kitces "bond tent") defends the sequence-of-returns danger zone: the
// first years, when a crash is most damaging, are the least equity-heavy.
//
// Equity and bond returns share a bivariate Student-t (same degrees of freedom,
// correlation Corr), so a joint crash is possible and the diversification is not
// overstated. Each marginal is standardised to its own Sigma. A drawn blended
// return is clamped so that 1+r >= 0.
type Glidepath struct {
	EquityMu, EquitySigma  float64 // equity real return per period: mean and standard deviation, FRACTIONS
	BondMu, BondSigma      float64 // the same for bonds
	Df                     float64 // shared tail; <=2 falls back to Normal
	Corr                   float64 // equity/bond correlation in [-1,1]
	StartEquity, EndEquity float64 // equity weight at year 0 and at the end of the climb
	Periods                int     // path length
	// Climb is the number of periods the weight takes to move from
	// StartEquity to EndEquity, holding EndEquity after it; 0 means Periods.
	// A path longer than the plan it serves (a lifetime run past the horizon)
	// keeps the plan's climb this way, and its first Climb periods are then
	// exactly the draws of a Climb-period path.
	Climb int
}

// Len reports the path length.
func (g Glidepath) Len() int { return g.Periods }

// Draw returns one blended real-return path.
func (g Glidepath) Draw(rng *rand.Rand) Sequence { return g.drawContext(context.Background(), rng) }

func (g Glidepath) drawContext(ctx context.Context, rng *rand.Rand) Sequence {
	if g.Periods <= 0 {
		return nil
	}
	finiteDf := g.Df > 2 && !math.IsInf(g.Df, 1)
	eScale, bScale := g.EquitySigma, g.BondSigma
	if finiteDf {
		f := math.Sqrt(g.Df / (g.Df - 2))
		eScale, bScale = g.EquitySigma/f, g.BondSigma/f
	}
	rho := 0.0
	if !math.IsNaN(g.Corr) {
		rho = math.Max(-1, math.Min(1, g.Corr))
	}
	comp := math.Sqrt(1 - rho*rho)
	seq := make(Sequence, g.Periods)
	for t := range seq {
		if ctx.Err() != nil {
			return nil
		}
		z1 := rng.NormFloat64()
		z2 := rho*z1 + comp*rng.NormFloat64()
		s := 1.0
		if finiteDf {
			s = math.Sqrt(g.Df / (2 * gamma(rng, g.Df/2))) // sqrt(df/chi2), the shared t mixing
		}
		e := math.Max(-1, g.EquityMu+eScale*z1*s)
		b := math.Max(-1, g.BondMu+bScale*z2*s)
		w := g.weightAt(t)
		r := w*e + (1-w)*b
		if 1+r < 0 {
			r = -1
		}
		seq[t] = r
	}
	return seq
}

// weightAt is the equity weight in a given year, linear from StartEquity to
// EndEquity over the climb, EndEquity after it; a single-period climb uses
// StartEquity.
func (g Glidepath) weightAt(t int) float64 {
	climb := g.Periods
	if g.Climb > 0 {
		climb = g.Climb
	}
	if climb <= 1 {
		return g.StartEquity
	}
	if t >= climb {
		return g.EndEquity
	}
	frac := float64(t) / float64(climb-1)
	return g.StartEquity + (g.EndEquity-g.StartEquity)*frac
}
