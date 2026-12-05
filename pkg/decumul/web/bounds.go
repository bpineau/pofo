package web

import (
	"context"
	"fmt"
	"net/http"

	"github.com/bpineau/pofo/pkg/fire"
	"github.com/bpineau/pofo/pkg/scenario"
)

// Request bounds. The simulation endpoints are driven by whatever JSON a
// client posts, and the public deployment shares a small machine with other
// services, so every dimension a request can inflate is capped here: a
// single "nPaths": 1e7 would otherwise allocate tens of gigabytes and pin
// every core for minutes, which is a denial of service of the whole host,
// not just of this page.
//
// The caps are generous for a real user: maxPaths is the top of the page's
// own slider, maxYears exceeds any retirement horizon (a plan runs to death
// at most, and the mortality tables stop at 110), and maxBodyBytes is a
// thousand times a real Params payload (a few hundred bytes).
const (
	maxPaths     = 10_000
	maxYears     = 100
	maxBodyBytes = 64 << 10
)

// bounded returns pr with every size-like field clamped into its bound.
// Negative counts fall back to zero, which the endpoints read as "default".
// The horizon is the exception: it is floored at one year rather than zero,
// because a zero-year plan is not a short retirement but an empty one, and
// several views index the last plan year unconditionally (a POST of "{}" used
// to take the whole process down on that index).
func (pr Params) bounded() Params {
	pr.NPaths = clamp(pr.NPaths, 0, maxPaths)
	pr.Years = clamp(pr.Years, 1, maxYears)
	pr.PensionYear = clamp(pr.PensionYear, 0, maxYears)
	pr.SideUntilYear = clamp(pr.SideUntilYear, 0, maxYears)
	pr.BufferStopYear = clamp(pr.BufferStopYear, 0, maxYears)
	// The opened future's path index can only name a path of the run; past
	// the path count, OpenFuture says so rather than draw a path nobody saw.
	pr.PathIndex = clamp(pr.PathIndex, -1, maxPaths)
	pr.Age = clamp(pr.Age, 0, 110)
	// The tax book: a fraction is a fraction, and each envelope is a pocket
	// carved out of the growth sleeve, so neither can exceed it. A GainFrac
	// above 1 would price a cost basis below zero, i.e. a tax on capital.
	pr.GainFrac = clamp(pr.GainFrac, 0, 1)
	// Inflation erodes every cost basis: bounded to a rate a plan can mean
	// (20 %/yr already halves a basis in four years), never negative.
	pr.Inflation = clamp(pr.Inflation, 0, 0.2)
	// The pension's real indexation drift: a pension that lost 5 % of its
	// purchasing power every year, or gained it, is no longer a pension but a
	// different instrument, and an unbounded drift would compound into an
	// overflow over a long horizon.
	pr.PensionDrift = clamp(pr.PensionDrift, -0.05, 0.05)
	pr.Flows = boundedFlows(pr.Flows)
	g := pr.growthSleeve()
	pr.PEACapital = clamp(pr.PEACapital, 0, g)
	pr.AVCapital = clamp(pr.AVCapital, 0, g)
	return pr
}

// validate rejects a request the page itself cannot express: an envelope book
// whose pockets add up to more than the sleeve they are carved from, or an
// allocation that does not fit the portfolio it would be read against.
// Clamping either one silently would simulate a different household (the
// pockets would be pro-rated and the taxable one would vanish; the missing
// holdings would be given a weight nobody chose), so the caller is told
// instead. Called on the bounded params, before any slot is taken.
func (pr Params) validate(panel *scenario.Panel) error {
	if err := pr.validateDomain(); err != nil {
		return err
	}
	if err := validateFlows(pr.Flows); err != nil {
		return err
	}
	if g := pr.growthSleeve(); pr.PEACapital+pr.AVCapital > g+0.5 {
		return fmt.Errorf("envelope amounts add up to more than the invested capital: "+
			"PEA %.0f + assurance-vie %.0f > %.0f (capital %.0f minus %.0f of cash buffer)",
			pr.PEACapital, pr.AVCapital, g, pr.Capital, pr.Capital-g)
	}
	return pr.checkWeights(panel)
}

// Numerical domain of the model inputs. JSON carries any finite number, and a
// "mu": 1e308 compounds into an overflow that a 200 then reports as NaN k€.
// The bounds are far wider than the page's sliders (a portfolio fit can
// seed a mu above the slider's top, a shared URL can carry any value the
// page once produced), and only refuse what no household can mean: a real
// return beyond ±100 %/yr, a volatility beyond 200 %/yr, an amount beyond
// ten billion.
const (
	maxRate   = 1.0
	maxVol    = 2.0
	maxMoney  = 1e10
	maxTailDf = 1e6
)

// validateDomain rejects a model input outside the domain the kernels compute
// in, before any slot is taken.
func (pr Params) validateDomain() error {
	type field struct {
		name   string
		v      float64
		lo, hi float64
	}
	for _, f := range []field{
		{"mu", pr.Mu, -maxRate, maxRate},
		{"sigma", pr.Sigma, 0, maxVol},
		{"df", pr.Df, 0, maxTailDf},
		{"bufferReturn", pr.BufferReturn, -maxRate, maxRate},
		{"taxRate", pr.TaxRate, 0, 1},
		{"gainFrac", pr.GainFrac, 0, 1},
		{"inflation", pr.Inflation, 0, .2},
		{"spendDrift", pr.SpendDrift, -maxRate, maxRate},
		{"capital", pr.Capital, 0, maxMoney},
		{"needAnnual", pr.NeedAnnual, 0, maxMoney},
		{"pensionAnnual", pr.PensionAnnual, 0, maxMoney},
		{"sideAnnual", pr.SideAnnual, 0, maxMoney},
		{"bufferYears", pr.BufferYears, 0, maxYears},
		{"flexCut", pr.FlexCut, 0, 1},
		{"wrTrigger", pr.WRTrigger, 0, 1},
		{"gkFloor", pr.GKFloor, 0, 1},
		{"gkCap", pr.GKCap, 0, 10},
		{"gkRaiseCap", pr.GKRaiseCap, 0, 10},
		{"bufferRefill", pr.BufferRefill, 0, 1},
		{"percent", pr.Percent, 0, 1},
		{"targetRuin", pr.TargetRuin, 0, 1},
		{"annuityShare", pr.AnnuityShare, 0, 1},
		{"annuityLoad", pr.AnnuityLoad, 0, 1},
	} {
		if !(f.v >= f.lo && f.v <= f.hi) {
			return fmt.Errorf("%s = %g is outside the model's domain [%g, %g]", f.name, f.v, f.lo, f.hi)
		}
	}
	if pr.TaxRate == 1 {
		return fmt.Errorf("taxRate must be below 1")
	}
	if pr.AnnuityLoad == 1 {
		return fmt.Errorf("annuityLoad must be below 1")
	}
	if pr.BufferReturn == -1 {
		return fmt.Errorf("bufferReturn must be above -1")
	}
	_, err := pr.sharedPlan()
	return err
}

func clamp[T int | float64](v, lo, hi T) T {
	return min(max(v, lo), hi)
}

// simGate substitutes a private capacity in tests. A nil gate delegates to
// fire.Acquire, the process-wide queue shared with numerical transports.
type simGate chan struct{}

func (g simGate) wait(ctx context.Context) (func(), error) {
	if g == nil {
		return fire.Acquire(ctx)
	}
	select {
	case g <- struct{}{}:
		return g.release, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func newSimGate(n int) simGate { return make(simGate, n) }

// acquire takes a slot, or reports false when the request was abandoned
// while waiting. The caller must release on success.
func (g simGate) acquire(r *http.Request) bool {
	select {
	case g <- struct{}{}:
		return true
	case <-r.Context().Done():
		return false
	}
}

func (g simGate) release() { <-g }
