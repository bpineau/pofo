package simgen

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/bpineau/pofo/pkg/marketdata"
)

func pt(y int, m time.Month, d int, v float64) marketdata.Point {
	return marketdata.Point{Date: time.Date(y, m, d, 0, 0, 0, 0, time.UTC), Close: v}
}

func TestAnchorShapeHitsAnchorsAndFollowsShape(t *testing.T) {
	// Monthly total-return anchors: +10% in January, -10% in February.
	anchors := []marketdata.Point{
		pt(2020, 1, 1, 100),
		pt(2020, 2, 1, 110),
		pt(2020, 3, 1, 99),
	}
	// Daily price shape with its own arbitrary wiggle and a drift that does
	// NOT match the anchors (as a dividend-less price index would).
	shape := []marketdata.Point{
		pt(2020, 1, 2, 50), pt(2020, 1, 10, 52), pt(2020, 1, 20, 47), pt(2020, 1, 31, 51),
		pt(2020, 2, 3, 50), pt(2020, 2, 14, 46), pt(2020, 2, 28, 48),
		pt(2020, 3, 2, 49),
	}

	got := anchorShape(anchors, shape)

	// One point per shape date inside the anchor span, anchors hit exactly at
	// the first shape date on/after each anchor date.
	if len(got) != 8 {
		t.Fatalf("len = %d, want 8: %+v", len(got), got)
	}
	if got[0].Close != 100 || !got[0].Date.Equal(shape[0].Date) {
		t.Errorf("first = %+v, want the first anchor level 100 at the first shape date", got[0])
	}
	if got[4].Close != 110 || !got[4].Date.Equal(pt(2020, 2, 3, 0).Date) {
		t.Errorf("February anchor: got %+v, want 110 at 2020-02-03", got[4])
	}
	if got[7].Close != 99 || !got[7].Date.Equal(pt(2020, 3, 2, 0).Date) {
		t.Errorf("March anchor: got %+v, want 99 at 2020-03-02", got[7])
	}
	// Within a month, day-to-day moves follow the shape times one constant
	// residual factor (the dividend accrual spread evenly per step).
	resid := func(i int) float64 {
		return (got[i].Close / got[i-1].Close) / (shape[i].Close / shape[i-1].Close)
	}
	for i := 2; i <= 4; i++ { // January segment: steps 1..4 share one residual
		if math.Abs(resid(i)-resid(1)) > 1e-12 {
			t.Errorf("January residual not constant: step %d %.15f vs %.15f", i, resid(i), resid(1))
		}
	}
	for i := 6; i <= 7; i++ { // February segment
		if math.Abs(resid(i)-resid(5)) > 1e-12 {
			t.Errorf("February residual not constant: step %d %.15f vs %.15f", i, resid(i), resid(5))
		}
	}
}

func TestMSCIWorldBlendsDailyShape(t *testing.T) {
	// 400 monthly net-TR anchors from 1969-12, steady +1%/month.
	net := &marketdata.Series{Symbol: "MSCIWORLD-USD", Name: "MSCI World net TR"}
	d := time.Date(1969, 12, 1, 0, 0, 0, 0, time.UTC)
	v := 100.0
	for range 400 { // through 2003-03
		net.Points = append(net.Points, marketdata.Point{Date: d, Close: v})
		d = d.AddDate(0, 1, 0)
		v *= 1.01
	}
	// Flat daily price shape (dividend-less) covering 1990 through the net end.
	shape := &marketdata.Series{Symbol: "^990100-USD-STRD"}
	sd := time.Date(1990, 1, 2, 0, 0, 0, 0, time.UTC)
	for i := range 4900 {
		shape.Points = append(shape.Points, marketdata.Point{Date: sd.AddDate(0, 0, i), Close: 50})
	}
	f := fakeFetcher{"MSCIWORLD-USD": net, "^990100-USD-STRD": shape}
	b := msciWorld(0, func(Fetcher, time.Time) (*marketdata.Series, error) {
		t.Fatal("fallback must not run")
		return nil, nil
	})

	got, err := b(f, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	// Denser than monthly: daily points in the shape era on top of the
	// monthly prefix.
	if len(got.Points) < 4000 {
		t.Fatalf("points = %d, want daily density in the shape era", len(got.Points))
	}
	if !got.FullySimulated || !got.SimulatedBefore.IsZero() {
		t.Errorf("daily texture mistaken for observed target quotes: fully=%v frontier=%v", got.FullySimulated, got.SimulatedBefore)
	}
	// The monthly prefix (1969-12 -> 1990) is preserved as-is in front.
	if p := got.Points[0]; !p.Date.Equal(net.Points[0].Date) || math.Abs(p.Close-100) > 1e-9 {
		t.Errorf("first = %+v, want the 1969-12 anchor at 100", p)
	}
	// A shape-era anchor keeps its exact net-TR level (fee 0 here): March
	// 1990 is 243 months after 1969-12. alignMonthEnd snaps the monthly anchor
	// onto the shape's last day of the month, so the level lands on 1990-03-31,
	// not the anchor's own first-of-month label.
	want := 100 * math.Pow(1.01, 243)
	at := time.Date(1990, 3, 31, 0, 0, 0, 0, time.UTC)
	rate, _, ok := got.At(at)
	if !ok || math.Abs(rate-want)/want > 1e-9 {
		t.Errorf("1990-03 level = %v, want %v (net anchor preserved)", rate, want)
	}
}

func TestShapedIndexWithoutShapeIsStillReconstructed(t *testing.T) {
	for _, n := range []int{2, 400} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			anchor := mkSeries("ANCHOR", n, 0.001)
			anchor.SimulatedBefore = day(1) // provenance of a component, not the target
			anchor.Junctions = []time.Time{day(1)}
			anchor.Warnings = []string{"reference coverage caveat"}
			fallback := func(Fetcher, time.Time) (*marketdata.Series, error) { return anchor, nil }
			build := shapedIndex("ANCHOR", "MISSING", 0, fallback)
			got, err := build(fakeFetcher{"ANCHOR": anchor}, time.Time{})
			if err != nil {
				t.Fatal(err)
			}
			if !got.FullySimulated || !got.SimulatedBefore.IsZero() {
				t.Errorf("fully=%v frontier=%v", got.FullySimulated, got.SimulatedBefore)
			}
			if anchor.FullySimulated || !anchor.SimulatedBefore.Equal(day(1)) {
				t.Error("builder changed the source's provenance")
			}
			if !slices.Equal(got.Points, anchor.Points) {
				t.Error("provenance correction changed prices")
			}
			if !slices.Equal(got.Junctions, anchor.Junctions) || !slices.Equal(got.Warnings, anchor.Warnings) {
				t.Error("provenance correction lost reference qualifications")
			}
			real := &marketdata.Series{Points: []marketdata.Point{{Date: day(n - 1), Close: 200}, {Date: day(n), Close: 201}}}
			grafted := Splice(real, got)
			if grafted.FullySimulated || !grafted.SimulatedBefore.Equal(real.First().Date) || len(grafted.Points) != n+1 {
				t.Errorf("real graft lost its frontier or proxy: %+v", grafted)
			}
		})
	}
}

func TestShapedSeriesTruncatedShapeKeepsAnchors(t *testing.T) {
	// A shape that stops short of the anchors' end must not silently drop
	// the recent anchors. With no second anchor boundary inside the shape
	// there is nothing to blend: the series stays monthly.
	anchors := &marketdata.Series{Points: []marketdata.Point{
		pt(2020, 1, 1, 100), pt(2020, 2, 1, 110), pt(2020, 3, 1, 99),
	}}
	shape := &marketdata.Series{Points: []marketdata.Point{
		pt(2020, 1, 2, 50), pt(2020, 1, 20, 51),
	}}
	got := shapedSeries(anchors, shape)
	if len(got.Points) != 3 || got.Points[2].Close != 99 {
		t.Errorf("truncated shape: got %+v, want the anchors unchanged", got.Points)
	}
}

func TestShapedSeriesKeepsAnchorsAfterShapeEnd(t *testing.T) {
	// A shape covering only the early era (like the daily Treasury yields,
	// which only matter before the real fund starts) blends that era and
	// appends the remaining anchors at their own cadence, continuing the
	// same index level seamlessly.
	anchors := &marketdata.Series{Points: []marketdata.Point{
		pt(2020, 1, 1, 100), pt(2020, 2, 1, 110), pt(2020, 3, 1, 99), pt(2020, 4, 1, 105),
	}}
	shape := &marketdata.Series{Points: []marketdata.Point{
		pt(2020, 1, 2, 50), pt(2020, 1, 10, 52), pt(2020, 1, 20, 47), pt(2020, 2, 3, 50),
	}}
	got := shapedSeries(anchors, shape)
	// The January anchor spliced back in front + blended January (4 shape
	// dates) + the March and April anchors.
	if len(got.Points) != 7 {
		t.Fatalf("len = %d, want 7: %+v", len(got.Points), got.Points)
	}
	if p := got.Points[0]; p.Close != 100 || !p.Date.Equal(pt(2020, 1, 1, 0).Date) {
		t.Errorf("front = %+v, want the January anchor 100 at 2020-01-01", p)
	}
	if p := got.Points[4]; p.Close != 110 || !p.Date.Equal(pt(2020, 2, 3, 0).Date) {
		t.Errorf("blend end = %+v, want the February anchor level 110 at 2020-02-03", p)
	}
	if p := got.Points[5]; p.Close != 99 || !p.Date.Equal(pt(2020, 3, 1, 0).Date) {
		t.Errorf("first kept anchor = %+v, want 99 at 2020-03-01", p)
	}
	if p := got.Points[6]; p.Close != 105 {
		t.Errorf("last kept anchor = %+v, want 105", p)
	}
}

func TestAnchorShapeDegenerate(t *testing.T) {
	anchors := []marketdata.Point{pt(2020, 1, 1, 100), pt(2020, 2, 1, 110)}
	// No shape at all: the anchors come back unchanged.
	if got := anchorShape(anchors, nil); len(got) != 2 || got[0].Close != 100 {
		t.Errorf("empty shape: got %+v, want the anchors unchanged", got)
	}
	// Shape entirely outside the anchor span: same.
	outside := []marketdata.Point{pt(2021, 5, 3, 42), pt(2021, 5, 4, 43)}
	if got := anchorShape(anchors, outside); len(got) != 2 || got[1].Close != 110 {
		t.Errorf("disjoint shape: got %+v, want the anchors unchanged", got)
	}
}

func TestAnchorShapeSkipsAnchorsBeforeShape(t *testing.T) {
	// Anchors 1969->; shape only from mid-1970: the output starts at the
	// first anchor the shape covers, earlier anchors are the caller's
	// business (ExtendBack prepends them seamlessly).
	anchors := []marketdata.Point{
		pt(1969, 12, 1, 100), pt(1970, 1, 1, 101), pt(1970, 2, 1, 103), pt(1970, 3, 1, 99),
	}
	shape := []marketdata.Point{
		pt(1970, 2, 2, 10), pt(1970, 2, 16, 11), pt(1970, 3, 2, 10.5),
	}

	got := anchorShape(anchors, shape)

	if len(got) != 3 {
		t.Fatalf("len = %d, want 3 (shape span only): %+v", len(got), got)
	}
	if got[0].Close != 103 || !got[0].Date.Equal(shape[0].Date) {
		t.Errorf("first = %+v, want the 1970-02 anchor level 103 at 1970-02-02", got[0])
	}
	if got[2].Close != 99 {
		t.Errorf("last = %+v, want the 1970-03 anchor level 99", got[2])
	}
}

// spikeSeries builds a calm daily series (dailyVol per-step alternating
// moves) with an optional one-day spike of the given legs at position k.
func spikeSeries(n int, dailyVol float64, k int, up, down float64) []marketdata.Point {
	pts := make([]marketdata.Point, 0, n)
	v := 100.0
	day := time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC)
	for i := range n {
		if i > 0 {
			r := dailyVol
			if i%2 == 0 {
				r = -dailyVol
			}
			switch {
			case k > 0 && i == k:
				r = up
			case k > 0 && i == k+1:
				r = down
			}
			v *= 1 + r
		}
		pts = append(pts, marketdata.Point{Date: day.AddDate(0, 0, i), Close: v})
	}
	return pts
}

func TestDespikeDropsLoneBadPrint(t *testing.T) {
	// The 2001-04-03 shape of Yahoo's MSCI World price index: +11.9% then
	// -13.2% inside a ~1.4%-vol neighbourhood, netting to a normal day.
	pts := spikeSeries(60, 0.012, 30, +0.119, -0.132)
	got := despike(pts)
	if len(got) != len(pts)-1 {
		t.Fatalf("want the spike dropped (%d points), got %d", len(pts)-1, len(got))
	}
	for _, p := range got {
		if p.Date.Equal(pts[30].Date) {
			t.Fatalf("the fabricated print survived: %+v", p)
		}
	}
	// The two-day net move survives through the neighbours' direct ratio.
	wantNet := pts[31].Close / pts[29].Close
	gotNet := got[30].Close / got[29].Close
	if math.Abs(gotNet-wantNet) > 1e-12 {
		t.Fatalf("net move across the dropped day: want %f, got %f", wantNet, gotNet)
	}
}

func TestDespikeKeepsRealCrashes(t *testing.T) {
	// 1987-10-19: -23% then +5%, the legs do not cancel.
	if got := despike(spikeSeries(60, 0.012, 30, -0.23, +0.05)); len(got) != 60 {
		t.Fatalf("a real crash day was eaten (kept %d of 60)", len(got))
	}
	// 2020-03-12/13: -10% then +9%, but the local sigma is ~5%: neither
	// leg clears 6 sigma, the pair stays.
	if got := despike(spikeSeries(60, 0.05, 30, -0.10, +0.093)); len(got) != 60 {
		t.Fatalf("a volatile-regime swing was eaten (kept %d of 60)", len(got))
	}
}

// The other end of the cancellation bar, pinned because the godoc of despike
// and of marketdata's dropRoundTrips both name this case: the MSCI World
// shape's 2001-09-24 print, +13.11 % then -7.15 %, is fabricated and neither
// pass removes it, the round trip leaving 5.02 % standing against a bar of
// 2.38 %. If a future change makes this drop, that is a deliberate widening of
// the bar and the two godocs have to change with it.
func TestDespikeKeepsThePartlyReversingPrint(t *testing.T) {
	pts := spikeSeries(60, 0.014, 30, +0.1311, -0.0715)
	if got := despike(pts); len(got) != 60 {
		t.Fatalf("the 2001-09-24 shape print was dropped (kept %d of 60)", len(got))
	}
	net := (1+0.1311)*(1-0.0715) - 1
	if bar := 0.0715 / 3; math.Abs(net) <= bar {
		t.Fatalf("net %.4f no longer exceeds the bar %.4f: the godocs are stale", net, bar)
	}
}

// weekdays returns n consecutive weekday dates from the given day.
func weekdays(y int, m time.Month, d, n int) []time.Time {
	out := make([]time.Time, 0, n)
	t := time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
	for len(out) < n {
		if t.Weekday() != time.Saturday && t.Weekday() != time.Sunday {
			out = append(out, t)
		}
		t = t.AddDate(0, 0, 1)
	}
	return out
}

// walk builds a base-100 series whose log returns are sd * a deterministic
// pseudo-random sequence, one point per date.
func walk(dates []time.Time, sd float64, seed uint64) *marketdata.Series {
	s := &marketdata.Series{Symbol: "W", Name: "walk"}
	v, x := 100.0, seed
	for i, d := range dates {
		if i > 0 {
			x = x*6364136223846793005 + 1442695040888963407
			u := float64(x>>11)/float64(uint64(1)<<53) - 0.5 // uniform on [-0.5, 0.5]
			v *= math.Exp(sd * u * math.Sqrt(12))            // unit variance
		}
		s.Points = append(s.Points, marketdata.Point{Date: d, Close: v})
	}
	return s
}

// annVol is the annualized volatility of a series' log returns, at the given
// number of observations per year.
func annVol(s *marketdata.Series, perYear float64) float64 {
	var rets []float64
	for i := 1; i < len(s.Points); i++ {
		rets = append(rets, math.Log(s.Points[i].Close/s.Points[i-1].Close))
	}
	return math.Sqrt(popVar(rets)) * math.Sqrt(perYear)
}

func TestRetexturedScalesAmplitudeNotDrift(t *testing.T) {
	dates := weekdays(2000, 1, 3, 500)
	shape := walk(dates, 0.006, 42)
	got := retextured(shape, 2)

	if a, b := annVol(got, 252), annVol(shape, 252); math.Abs(a/b-2) > 1e-9 {
		t.Errorf("volatility ratio = %.6f, want 2 (%.4f vs %.4f)", a/b, a, b)
	}
	want := shape.Last().Close / shape.First().Close
	if r := got.Last().Close / got.First().Close; math.Abs(r/want-1) > 1e-12 {
		t.Errorf("total return = %.10f, want %.10f: rescaling must leave the drift alone", r, want)
	}
	if retextured(shape, 1) != shape {
		t.Error("a unit factor must return the shape itself")
	}
}

// A weekly donor and a daily texture are calibrated on nothing in common, so
// the blend has to be told how much daily amplitude the donor's own weeks
// imply. Without the rescale the output carries the texture's amplitude,
// whatever that happens to be.
func TestDensifyGivesTheTextureTheAnchorsVolatility(t *testing.T) {
	dates := weekdays(2000, 1, 3, 780) // ~3 years
	texture := walk(dates, 0.006, 7)   // ~9.5 %/yr: too calm for the donor

	var mondays []time.Time
	for _, d := range dates {
		if d.Weekday() == time.Monday {
			mondays = append(mondays, d)
		}
	}
	donor := walk(mondays, 0.02, 99) // ~14.4 %/yr at the weekly frequency

	want := annVol(donor, 52)
	if got := densify(donor, texture, time.Time{}); math.Abs(annVol(got, 252)/want-1) > 0.05 {
		t.Errorf("densified daily volatility = %.4f, want the donor's own %.4f within 5%%",
			annVol(got, 252), want)
	}
	// The unscaled blend is the behaviour this replaced: it ships the
	// texture's amplitude, which here is less than half the donor's.
	if got := shapedSeries(donor, texture); annVol(got, 252) > 0.85*want {
		t.Errorf("unscaled blend = %.4f, expected it to fall far short of %.4f",
			annVol(got, 252), want)
	}
}

func TestTextureScaleDegenerate(t *testing.T) {
	dates := weekdays(2000, 1, 3, 60)
	shape := walk(dates, 0.006, 3)
	if k := textureScale(shape.Points[:2], shape.Points); k != 1 {
		t.Errorf("two anchors: %v, want 1", k)
	}
	// One shape step per anchor leaves no room for a texture at all.
	if k := textureScale(shape.Points, shape.Points); k != 1 {
		t.Errorf("daily anchors: %v, want 1", k)
	}
	// A texture far hotter than the anchors is clamped rather than crushed.
	var mondays []marketdata.Point
	for _, p := range shape.Points {
		if p.Date.Weekday() == time.Monday {
			mondays = append(mondays, p)
		}
	}
	hot := walk(dates, 0.20, 5)
	if k := textureScale(mondays, hot.Points); k != textureScaleMin {
		t.Errorf("hot texture: %v, want the floor %v", k, textureScaleMin)
	}
}

// recordingFetcher is a fakeFetcher that remembers the window each id was
// asked for, which is what a "the shape must span the anchors" test observes.
type recordingFetcher struct {
	fakeFetcher
	asked map[string]time.Time
}

func (r recordingFetcher) Fetch(id string, from time.Time) (*marketdata.Series, error) {
	r.asked[id] = from
	return r.fakeFetcher.Fetch(id, from)
}

func TestShapeStart(t *testing.T) {
	from := time.Date(1962, 1, 1, 0, 0, 0, 0, time.UTC)
	deep := &marketdata.Series{Points: []marketdata.Point{{Date: time.Date(1871, 1, 31, 0, 0, 0, 0, time.UTC), Close: 100}}}
	if got := shapeStart(deep, from); !got.Equal(deep.Points[0].Date) {
		t.Errorf("deep anchors: %v, want the anchors' own first date", got)
	}
	young := &marketdata.Series{Points: []marketdata.Point{{Date: time.Date(1987, 1, 2, 0, 0, 0, 0, time.UTC), Close: 100}}}
	if got := shapeStart(young, from); !got.Equal(from) {
		t.Errorf("young anchors: %v, want the caller's window %v", got, from)
	}
	if got := shapeStart(nil, from); !got.Equal(from) {
		t.Errorf("no anchors: %v, want the caller's window %v", got, from)
	}
}

// A shape requested only from the caller's window leaves the anchors' deeper
// years at the anchors' own cadence, which is how the S&P 500 index file stayed
// monthly before 1962 while its shape symbol quotes daily from 1927.
func TestShapedIndexAsksTheShapeForTheAnchorsSpan(t *testing.T) {
	anchor := &marketdata.Series{Symbol: "ANCHOR", Name: "monthly anchor"}
	v := 100.0
	for i := 0; i < 420; i++ {
		d := time.Date(1930, time.January, 1, 0, 0, 0, 0, time.UTC).AddDate(0, i+1, -1)
		anchor.Points = append(anchor.Points, marketdata.Point{Date: d, Close: v})
		v *= 1.005
	}
	shape := walk(weekdays(1930, time.January, 2, 9200), 0.01, 7)
	shape.Symbol = "SHAPE"
	f := recordingFetcher{
		fakeFetcher: fakeFetcher{"ANCHOR": anchor, "SHAPE": shape},
		asked:       map[string]time.Time{},
	}
	from := time.Date(1962, 1, 1, 0, 0, 0, 0, time.UTC)
	build := shapedIndex("ANCHOR", "SHAPE", 0, func(Fetcher, time.Time) (*marketdata.Series, error) {
		return nil, errors.New("fallback: the anchor was rejected")
	})
	out, err := build(f, from)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if got := f.asked["ANCHOR"]; !got.Equal(from) {
		t.Errorf("anchor asked from %v, want the caller's window %v", got, from)
	}
	if got := f.asked["SHAPE"]; !got.Equal(anchor.Points[0].Date) {
		t.Errorf("shape asked from %v, want the anchors' first date %v", got, anchor.Points[0].Date)
	}
	// Anchors that a deep shape covers are blended, so the output carries the
	// shape's cadence over the whole span, not just after the caller's window.
	if len(out.Points) < 4*len(anchor.Points) {
		t.Errorf("output has %d points for %d anchors: the deep years kept the anchors' cadence", len(out.Points), len(anchor.Points))
	}
	deep := 0
	cut := time.Date(1940, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, p := range out.Points {
		if p.Date.Before(cut) {
			deep++
		}
	}
	if deep < 2000 {
		t.Errorf("%d points before %s, want a daily cadence there", deep, cut.Format("2006"))
	}
}

func TestBTOP50StopsAtLastFullyShapedMonth(t *testing.T) {
	start := time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)
	anchor := &marketdata.Series{Currency: "USD"}
	shape := &marketdata.Series{Currency: "USD"}
	for i := range 320 {
		anchor.Points = append(anchor.Points, marketdata.Point{Date: start.AddDate(0, i+1, -1), Close: 100 + float64(i)})
	}
	lastComplete := anchor.Points[317].Date
	for d := anchor.Points[313].Date.AddDate(0, -12, 0); d.Before(lastComplete.AddDate(0, 0, 10)); d = d.AddDate(0, 0, 1) {
		shape.Points = append(shape.Points, marketdata.Point{Date: d, Close: 10})
	}
	f := fakeFetcher{NetTrendAnchor.ID: anchor, PureTrendAnchor.ID: shape}
	got, err := btop50Local(f, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if got.Last() != anchor.Points[317] || !got.FullySimulated || got.First() != anchor.First() {
		t.Errorf("span %v ... %v, want last %v", got.First(), got.Last(), anchor.Points[317])
	}
	if _, err := btop50Local(fakeFetcher{NetTrendAnchor.ID: anchor}, time.Time{}); err == nil {
		t.Error("missing daily donor accepted")
	}
}
