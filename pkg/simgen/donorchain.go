package simgen

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/bpineau/pofo/pkg/marketdata"
)

// Donor is one real fund NAV offered to a chain, with the charges that decide
// what must be added back to it before it may stand in for the target.
//
// A donor is spliced for its returns, and those returns are net of ITS price
// list, not the target's. Where the two differ, the difference is a wrapper
// cost, not a strategy result, and the chain removes it: a constant fraction
// per year added to that donor's segment and to no other (Uplift). The charges
// belong to the caller, which is the only layer that knows what either vehicle
// charges; see feeAligned in the recipes for how this family reads them, and
// why from published fee schedules rather than from observed return gaps.
type Donor struct {
	ID   string  // the donor's identifier, as a Fetcher takes it
	Load float64 // the charge inside the donor's own NAV, fraction per year (0.0274 = 2.74 %/yr)
	Owed float64 // the target's own all-in charge (ongoing plus any performance fee), fraction per year
}

// Uplift is what the donor is lifted by once its excess return has been
// rescaled by k to the target's volatility: the donor's load as the rescaled
// segment carries it, k × Load, less what the target owes, floored at zero (a
// donor cheaper than its target is left as its manager published it, never
// pushed down). Zero for k = 0.
//
// The load is scaled because it is inside the returns the volatility match
// levers: a donor NAV net of 2.00 %/yr, levered 1.6 times to a fund's risk,
// carries 3.20 %/yr of the donor's fees, and the fund that runs that book at
// that risk pays its own charge once. Lifting by the unscaled difference, as
// the chain did until 2026-10, left (k - 1) × Load in every segment: about a
// point and a quarter a year COLD behind Simplify CTA (the pure-trend index
// levered 1.63 times) and half a point HOT behind the DBi chain's 1996 donor
// (levered 0.79 times).
func (d Donor) Uplift(k float64) float64 {
	return max(0, k*d.Load-d.Owed)
}

// DonorChain assembles a fund's history out of real quotes for as long as real
// quotes of something close enough exist: the fund itself, then the nearest
// sibling behind it, then the next one, each spliced in front of the last.
//
// It is the honest answer to a young fund. A reconstruction of a managed-
// futures programme from futures prices agrees with the fund it replicates at
// a monthly correlation near 0.6; the NAV of ANOTHER REAL FUND running the
// same trade agrees at 0.7 to 0.97. Where such a NAV exists, inventing one is
// the worse choice, and the cost of the graft is only that the donor's own
// manager skill and fee load come with it.
//
// Donors are given nearest first (same strategy and manager before same
// strategy and another manager). Each is rescaled to the volatility the chain
// realizes over their common window, on excess-over-cash returns so the cash
// leg is not stretched with it, lifted by its own Uplift so it carries the
// target's fee load rather than its own, and spliced with
// marketdata.ExtendBack, which pins its level at the junction. A donor that
// starts no earlier than the chain, or overlaps it too briefly to calibrate,
// is skipped.
//
// The fund's own quotes are deliberately NOT part of the chain: the recipe
// grafts them on top afterwards (Recipe.SpliceReal), which leaves the chain
// itself measurable against them (Validate). calibrate names the fund the
// donors are volatility-matched to, normally that same fund.
//
// A donor need not quote daily, and the oldest ones do not: a fund that dealt
// WEEKLY until 2016 would otherwise contribute a decade of week-sized steps to
// a daily file, and statistics that annualize per observation read that as
// roughly sqrt(5) times the fund's real volatility. texture, when given, fixes
// that without touching a single NAV: a sparse donor segment is projected onto
// the texture's daily calendar with anchorShape, the donor's own NAVs as the
// anchors and the texture as the shape. The result passes exactly through
// every real NAV and takes its day-to-day moves from the texture in between.
// Sparse donors therefore carry the level, and the engine carries the texture.
// A nil texture leaves every donor as it stands.
func DonorChain(f Fetcher, cashID, calibrate string, donors []Donor, from time.Time, texture *marketdata.Series) (*marketdata.Series, error) {
	return donorChain(f, cashID, calibrate, donors, from, texture, false)
}

// donorChainMatched is DonorChain with consecutive shared-date volatility
// matching (volMatchMatched): both sides are read over the exact same
// calendar interval [prevDate, curDate], so a donor that switched cadence
// mid-history (Man AHL Diversified was weekly until 2017-05 and daily after)
// is not distorted when calibrated against a daily reference that predates
// the switch (AHLPX 2014->, TREND-PURE-NET-USD 2000->). Existing chains keep
// DonorChain so their published calibrations do not shift silently.
func donorChainMatched(f Fetcher, cashID, calibrate string, donors []Donor, from time.Time, texture *marketdata.Series) (*marketdata.Series, error) {
	return donorChain(f, cashID, calibrate, donors, from, texture, true)
}

func donorChain(f Fetcher, cashID, calibrate string, donors []Donor, from time.Time, texture *marketdata.Series, matchedClock bool) (*marketdata.Series, error) {
	ref, err := f.Fetch(calibrate, from)
	if err != nil {
		return nil, fmt.Errorf("donor chain %s: %w", calibrate, err)
	}
	if ref == nil || len(ref.Points) < 30 {
		return nil, fmt.Errorf("donor chain %s: no usable quotes to calibrate on", calibrate)
	}
	cash, err := f.Fetch(cashID, from)
	if err != nil {
		return nil, fmt.Errorf("donor chain cash %s: %w", cashID, err)
	}

	var out *marketdata.Series
	for _, donor := range donors {
		d, err := f.Fetch(donor.ID, from)
		if err != nil || d == nil || len(d.Points) < 30 {
			continue
		}
		var (
			scaled *marketdata.Series
			k      float64
			ok     bool
		)
		if matchedClock {
			scaled, k, ok = volMatchMatched(ref, d, cash)
		} else {
			scaled, k, ok = volMatch(ref, d, cash)
		}
		if !ok {
			continue
		}
		if up := donor.Uplift(k); up != 0 {
			scaled = afterAnnualFee(scaled.Name+" (fee-aligned)", scaled, -up)
		}
		if out == nil {
			out = densify(scaled, texture, time.Time{})
			continue
		}
		if !d.First().Date.Before(out.First().Date) {
			continue // adds no history
		}
		start := out.First().Date
		out.SimulatedBefore = time.Time{} // let ExtendBack splice one more segment
		marketdata.ExtendBack(out, densify(scaled, texture, start))
	}
	if out == nil {
		return nil, fmt.Errorf("donor chain %s: no usable donor", calibrate)
	}
	out.SimulatedBefore = time.Time{}
	return out, nil
}

// sparseSpacing is the median spacing, in calendar days, above which a donor
// segment is too coarse to be spliced into a daily file as it stands. It sits
// just above a daily calendar's own worst case (a long weekend) and well under
// a weekly dealing cycle, which is the cadence actually met in the wild.
const sparseSpacing = 3

// densify projects a sparse donor segment onto texture's calendar, leaving a
// daily one alone. before bounds the segment the chain will actually keep of
// this donor (its points strictly before that date); the zero time means all
// of them. See DonorChain for why, and shapedSeries/anchorShape for how.
//
// The texture's day-to-day amplitude is rescaled first (textureScale), because
// the two series are calibrated on nothing in common: the donor's NAVs decide
// the level and the week, the texture decides the days, and a reconstruction
// built to one fund's volatility target has no reason to carry the daily
// amplitude another fund's weekly record implies. The rescale is measured on
// the segment the chain actually keeps, so a donor that turns daily later in
// life (the deepest one does, in 2016) cannot calibrate its own weekly era.
func densify(donor, texture *marketdata.Series, before time.Time) *marketdata.Series {
	if texture == nil || !sparse(donor, before) {
		return donor
	}
	return shapedSeries(donor, retextured(texture, textureScale(kept(donor, before), texture.Points)))
}

// kept is the donor's points the chain will splice: those strictly before the
// junction, or all of them when there is no junction yet.
func kept(donor *marketdata.Series, before time.Time) []marketdata.Point {
	if before.IsZero() {
		return donor.Points
	}
	for i, p := range donor.Points {
		if !p.Date.Before(before) {
			return donor.Points[:i]
		}
	}
	return donor.Points
}

// sparse reports whether the donor's points before the given date (all of them
// when it is zero) are spaced by more than sparseSpacing calendar days at the
// median. A handful of points cannot tell a cadence from a gap, so a segment
// shorter than half a year of weekly dealing is left alone.
func sparse(donor *marketdata.Series, before time.Time) bool {
	var dates []time.Time
	for _, p := range donor.Points {
		if !before.IsZero() && !p.Date.Before(before) {
			break
		}
		dates = append(dates, p.Date)
	}
	if len(dates) < 27 {
		return false
	}
	return medianSpacing(dates) > sparseSpacing
}

// medianSpacing is the median gap, in calendar days, between consecutive
// dates. It is zero for fewer than two dates.
func medianSpacing(dates []time.Time) float64 {
	if len(dates) < 2 {
		return 0
	}
	gaps := make([]float64, 0, len(dates)-1)
	for i := 1; i < len(dates); i++ {
		gaps = append(gaps, dates[i].Sub(dates[i-1]).Hours()/24)
	}
	slices.Sort(gaps)
	return gaps[len(gaps)/2]
}

// pointDates is the dates of a series' points.
func pointDates(points []marketdata.Point) []time.Time {
	dates := make([]time.Time, len(points))
	for i, p := range points {
		dates[i] = p.Date
	}
	return dates
}

// volMatch rebuilds donor with its excess-over-cash returns scaled so that,
// over the window it shares with ref, it realizes the same volatility. The
// level is left alone: ExtendBack pins it at the junction.
//
// The two sides must be READ ON THE SAME CLOCK. Both returns are taken from
// consecutive quotes of their own series on the dates the two share, so a
// donor that deals weekly against a daily reference contributes week-sized
// moves where the reference contributes day-sized ones, and the ratio measures
// the cadence rather than the volatility (about sqrt(5) too small, measured).
// Such a pair is refused rather than scaled: see cadenceMismatch.
//
// It also returns the scale k, which the chain needs to size the donor's fee
// uplift (Donor.Uplift).
func volMatch(ref, donor, cash *marketdata.Series) (*marketdata.Series, float64, bool) {
	byDate := make(map[time.Time]float64, len(ref.Points))
	for i := 1; i < len(ref.Points); i++ {
		if ref.Points[i-1].Close > 0 {
			byDate[ref.Points[i].Date] = ref.Points[i].Close/ref.Points[i-1].Close - 1
		}
	}
	var a, b []float64
	var fitted []time.Time
	for i := 1; i < len(donor.Points); i++ {
		if donor.Points[i-1].Close <= 0 {
			continue
		}
		r, ok := byDate[donor.Points[i].Date]
		if !ok {
			continue
		}
		a = append(a, r)
		b = append(b, donor.Points[i].Close/donor.Points[i-1].Close-1)
		fitted = append(fitted, donor.Points[i].Date)
	}
	if len(a) < 120 { // under six months of common days, the ratio is noise
		return nil, 0, false
	}
	if cadenceMismatch(fitted, ref) {
		return nil, 0, false
	}
	sa, sb := stdev(a), stdev(b)
	if sa <= 0 || sb <= 0 {
		return nil, 0, false
	}
	k := sa / sb
	if k < 0.5 || k > 2 { // too far apart to be the same trade
		return nil, 0, false
	}
	return rescaleExcess(donor, cash, k)
}

// maxMatchedGapDays is the largest calendar interval between two consecutive
// shared dates that volMatchMatched admits into its volatility ratio: weekly
// dealing across a holiday runs up to 14 days, while a multi-month share-class
// hole would otherwise dump one outsized return into stdev(a)/stdev(b).
const maxMatchedGapDays = 21

// volMatchMatched is volMatch read on consecutive SHARED observation dates of
// ref and donor: every pair of returns (a[i], b[i]) spans the exact same
// calendar interval [D_{i-1}, D_i] (at most maxMatchedGapDays calendar days).
// Under a random walk, expected squared return scales linearly with interval
// length, so weekly and daily eras each contribute equal variance weight per
// calendar year instead of letting weekly donor steps collide with single-day
// reference returns.
func volMatchMatched(ref, donor, cash *marketdata.Series) (*marketdata.Series, float64, bool) {
	refAt := make(map[time.Time]float64, len(ref.Points))
	for _, p := range ref.Points {
		if p.Close > 0 {
			refAt[p.Date] = p.Close
		}
	}
	var a, b []float64
	var prevA, prevB float64
	var prevDate time.Time
	for _, p := range donor.Points {
		if p.Close <= 0 {
			continue
		}
		va, ok := refAt[p.Date]
		if !ok {
			continue
		}
		if prevA > 0 && prevB > 0 && p.Date.Sub(prevDate).Hours()/24 <= maxMatchedGapDays {
			a = append(a, va/prevA-1)
			b = append(b, p.Close/prevB-1)
		}
		prevA, prevB, prevDate = va, p.Close, p.Date
	}
	if len(a) < 120 { // under six months of shared steps, the ratio is noise
		return nil, 0, false
	}
	sa, sb := stdev(a), stdev(b)
	if sa <= 0 || sb <= 0 {
		return nil, 0, false
	}
	k := sa / sb
	if k < 0.5 || k > 2 {
		return nil, 0, false
	}
	return rescaleExcess(donor, cash, k)
}

// rescaleExcess rebuilds donor with its excess-over-cash returns scaled by k.
func rescaleExcess(donor, cash *marketdata.Series, k float64) (*marketdata.Series, float64, bool) {
	out := &marketdata.Series{Symbol: donor.Symbol, Name: donor.Name, Source: donor.Source}
	v := 100.0
	out.Points = append(out.Points, marketdata.Point{Date: donor.First().Date, Close: v})
	for i := 1; i < len(donor.Points); i++ {
		if donor.Points[i-1].Close <= 0 {
			continue
		}
		r := donor.Points[i].Close/donor.Points[i-1].Close - 1
		c := cashAccrual(cash, donor.Points[i-1].Date, donor.Points[i].Date)
		v *= 1 + k*(r-c) + c
		out.Points = append(out.Points, marketdata.Point{Date: donor.Points[i].Date, Close: v})
	}
	return out, k, len(out.Points) > 30
}

// cadenceMismatch reports whether the observations volMatch fitted on are
// materially coarser than the reference's own quotes: the donor's returns then
// span several of the reference's periods each, and their standard deviations
// are not comparable quantities.
//
// The failure it guards is SILENT, which is why it is a refusal rather than a
// warning. A weekly-dealing donor read against a daily fund yields a ratio near
// sqrt(1/5): three of the four chains of this family would reject such a donor
// through the [0.5, 2] clamp for the wrong reason, and the fourth would accept
// it at less than half the scale its own record implies and splice two decades
// of history at that scale (0.52 measured, against 1.09 for the same pair read
// on a common clock).
//
// Both sides sparse is not a mismatch: two monthly series compared month by
// month measure the same thing, which is what monthlyVolMatch does for the
// insurance-linked family. The repair that would ADMIT a sparse donor here,
// rather than refuse it, is the same one: read both sides on the donor's own
// clock. It moves every existing calibration of this family by 2 to 12 % and
// is therefore a deliberate change of its own, not a guard.
func cadenceMismatch(fitted []time.Time, ref *marketdata.Series) bool {
	return medianSpacing(fitted) > sparseSpacing &&
		medianSpacing(pointDates(ref.Points)) <= sparseSpacing
}

// cashAccrual is the cash return between two dates, from an annualized
// percent level series (^IRX and friends).
func cashAccrual(cash *marketdata.Series, from, to time.Time) float64 {
	if cash == nil {
		return 0
	}
	lvl, _, ok := cash.At(from)
	if !ok {
		return 0
	}
	return lvl / 100 * to.Sub(from).Hours() / 24 / 365.25
}

// eurCashReturn is the return of a money-market INDEX between two dates (the
// euro cash leg is an index level, not a rate: cashAccrual would misread it).
func eurCashReturn(idx *marketdata.Series, from, to time.Time) float64 {
	if idx == nil {
		return 0
	}
	a, _, okA := idx.At(from)
	b, _, okB := idx.At(to)
	if !okA || !okB || a <= 0 {
		return 0
	}
	return b/a - 1
}

func stdev(xs []float64) float64 {
	if len(xs) < 2 {
		return 0
	}
	var m float64
	for _, x := range xs {
		m += x
	}
	m /= float64(len(xs))
	var s float64
	for _, x := range xs {
		s += (x - m) * (x - m)
	}
	return math.Sqrt(s / float64(len(xs)-1))
}
