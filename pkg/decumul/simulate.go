package decumul

import (
	"context"
	"fmt"
	"math"
	"math/rand/v2"
	"runtime"
	"sync"
	"sync/atomic"

	"github.com/bpineau/pofo/pkg/metrics"
	"github.com/bpineau/pofo/pkg/scenario"
)

// Ensemble is the result of many simulated paths sharing a horizon.
type Ensemble struct {
	Paths []PathResult // one per simulated path, in draw order
	Years int          // the plan's horizon, the length of every path
}

// Draws is the exogenous randomness of one ensemble: a return sequence per
// path and, when the plan carries a Lifetime, the household lifespans drawn
// alongside them. Both depend only on the Source and the Lifetime, never on
// Capital, BufferYears or the spending rule, so a caller sweeping those can
// draw once and reuse the Draws across many SimulateOn calls instead of
// re-sampling at every point (which is where the sampling cost, a third of a
// path's total, would otherwise be paid again and again). Solve, Sweep1D and
// CapitalForRuin do exactly this internally, which is also what keeps their
// bisections free of Monte-Carlo noise.
type Draws struct {
	Returns []scenario.Sequence // one real-return path per simulated path
	Lives   []Lives             // nil when the plan has no Lifetime
}

// lifeStream offsets the lifespan RNG's second word so lifespans and returns
// are drawn from independent streams of the same seed.
const lifeStream = 1 << 40

// fallbackLifeSeed draws the lifespans of a Draws assembled by hand, without
// them, on a plan that has a Lifetime. Fixed, so the result stays reproducible
// and the solvers still see common random numbers.
const fallbackLifeSeed = 0x5eed11fe

// Simulate runs nPaths Monte-Carlo paths across workers goroutines. Each path
// derives its RNG from (seed, path index), so the result is a function of the
// plan, the path count and the seed alone: the worker count only sets how
// many cores share the work.
func (p Plan) Simulate(nPaths, workers int, seed uint64) Ensemble {
	return p.SimulateOn(p.Draw(nPaths, workers, seed), workers)
}

// SimulateContext is Simulate with cancellation during draws and path steps.
// Cancellation returns an empty ensemble and ctx.Err(), never partial results.
func (p Plan) SimulateContext(ctx context.Context, nPaths, workers int, seed uint64) (Ensemble, error) {
	d, err := p.DrawContext(ctx, nPaths, workers, seed)
	if err != nil {
		return Ensemble{}, err
	}
	return p.SimulateOnContext(ctx, d, workers)
}

// Draw samples nPaths return sequences from the plan's Source, and nPaths
// household lifespans from its Lifetime when it has one, each path from its
// own RNG stream of the seed, so the draws are identical whatever the worker
// count and the same as Simulate's.
func (p Plan) Draw(nPaths, workers int, seed uint64) Draws {
	d, _ := p.DrawContext(context.Background(), nPaths, workers, seed)
	return d
}

// DrawContext is Draw with cancellation between paths. Context-aware sources
// also check cancellation inside a draw. It validates the plan via
// [Plan.Validate] (source presence and length, envelopes, non-conflicting
// spending rules) and returns no partial draws on error.
func (p Plan) DrawContext(ctx context.Context, nPaths, workers int, seed uint64) (Draws, error) {
	if err := ctx.Err(); err != nil {
		return Draws{}, err
	}
	if err := p.Validate(); err != nil {
		return Draws{}, err
	}
	d := Draws{Returns: make([]scenario.Sequence, nPaths)}
	if p.Lifetime != nil {
		d.Lives = make([]Lives, nPaths)
	}
	var sampler lifeSampler
	if p.Lifetime != nil {
		sampler = p.Lifetime.sampler(p.Years)
	}
	// The source's rng-independent setup (a data-driven source collapses its
	// panel into one weighted history) is hoisted out of the path loop; the
	// draws are byte-identical, the rng being consumed in the same order.
	src := scenario.Prepare(p.Source)
	var drawErr error
	var drawOnce sync.Once
	forEachPathContext(ctx, nPaths, workers, func(_ int, lo func(func(int))) {
		retPCG, lifePCG := new(rand.PCG), new(rand.PCG)
		rng, lives := rand.New(retPCG), rand.New(lifePCG)
		lo(func(i int) {
			seedPath(retPCG, seed, i, 0)
			seq, err := scenario.DrawContext(ctx, src, rng)
			if err != nil {
				drawOnce.Do(func() { drawErr = err })
				return
			}
			d.Returns[i] = seq
			if d.Lives != nil {
				seedPath(lifePCG, seed, i, lifeStream)
				d.Lives[i] = sampler.draw(lives)
			}
		})
	})
	if err := ctx.Err(); err != nil {
		return Draws{}, err
	}
	if drawErr != nil {
		return Draws{}, drawErr
	}
	return d, nil
}

// drawLives samples nPaths lifespans alone, for a Draws that arrived without
// them, from the same per-path streams Draw uses.
func (p Plan) drawLives(nPaths, workers int, seed uint64) []Lives {
	out := make([]Lives, nPaths)
	sampler := p.Lifetime.sampler(p.Years)
	forEachPath(nPaths, workers, func(_ int, lo func(func(int))) {
		pcg := new(rand.PCG)
		rng := rand.New(pcg)
		lo(func(i int) {
			seedPath(pcg, seed, i, lifeStream)
			out[i] = sampler.draw(rng)
		})
	})
	return out
}

// seedPath points pcg at path i's own stream: its two words are a splitmix64
// of the seed, the stream (returns or lifespans) and the path index, so
// neighbouring paths start from unrelated states. Seeding by PATH rather than
// by worker is what makes every result independent of the worker count: path
// i draws the same numbers whichever goroutine runs it, on any host. Reseeding
// is two word writes, nothing allocated.
func seedPath(pcg *rand.PCG, seed uint64, i int, stream uint64) {
	hi := splitmix64(seed ^ splitmix64(stream+1))
	pcg.Seed(hi, splitmix64(hi^uint64(i)))
}

// splitmix64 is the SplitMix64 finalizer (Steele, Lea and Flood 2014): a
// bijective mix of a 64-bit word whose outputs for consecutive inputs are
// statistically unrelated, the standard way to seed a generator's state.
func splitmix64(x uint64) uint64 {
	x += 0x9e3779b97f4a7c15
	x = (x ^ (x >> 30)) * 0xbf58476d1ce4e5b9
	x = (x ^ (x >> 27)) * 0x94d049bb133111eb
	return x ^ (x >> 31)
}

// SimulateOn runs the kernel on already-drawn paths (from Draw) across workers
// goroutines, without re-sampling. The kernel is deterministic, so the
// Ensemble is identical whatever the worker count. The plan may differ from
// the one that drew them in any field the draws do not depend on (capital,
// spending rule…).
//
// A Draws assembled by hand, with returns but no lifespans, on a plan that has
// a Lifetime, gets its lifespans drawn here from a fixed seed rather than
// being run as if the household were immortal: reproducible, and never a
// silent fixed horizon.
func (p Plan) SimulateOn(d Draws, workers int) Ensemble {
	e, _ := p.SimulateOnContext(context.Background(), d, workers)
	return e
}

// validateDraws checks the plan's non-source invariants (the same checks as
// Plan.Validate minus Source) and that every return sequence in d is long
// enough for p.
func (p Plan) validateDraws(d Draws) error {
	if err := p.validate(false); err != nil {
		return err
	}
	want := p.requiredPeriods()
	if want <= 0 {
		return nil
	}
	for i, seq := range d.Returns {
		if len(seq) < want {
			return fmt.Errorf("decumul: draw %d has %d return periods, need at least %d", i, len(seq), want)
		}
	}
	return nil
}

// SimulateOnContext is SimulateOn with cancellation between paths and at
// annual or monthly steps. It returns an error when any draw has fewer periods
// than the plan requires (Years*12 when Monthly, Years otherwise) or
// Plan.Envelopes is invalid. Cancellation discards the partial ensemble.
func (p Plan) SimulateOnContext(ctx context.Context, d Draws, workers int) (Ensemble, error) {
	if err := ctx.Err(); err != nil {
		return Ensemble{}, err
	}
	if err := p.validateDraws(d); err != nil {
		return Ensemble{}, err
	}
	if ctx.Done() != nil {
		p.runContext = ctx
	}
	p, lives := p.forRun(d, workers)
	paths := make([]PathResult, len(d.Returns))
	// Every path's two series (Wealth and Spend) come out of ONE arena rather
	// than an allocation per path: a render simulates thousands of paths, and
	// the allocator and the collector, not the kernel, were where that time
	// went. The windows are disjoint, so the workers stay independent.
	stride := seriesLen(p.Years)
	arena := make([]float64, len(d.Returns)*stride)
	forEachPathContext(ctx, len(d.Returns), workers, func(_ int, lo func(func(int))) {
		lo(func(i int) {
			var lv Lives
			if lives != nil {
				lv = lives[i]
			}
			paths[i] = p.runPath(d.Returns[i], lv, arena[i*stride:(i+1)*stride:(i+1)*stride])
		})
	})
	if err := ctx.Err(); err != nil {
		return Ensemble{}, err
	}
	return Ensemble{Paths: paths, Years: p.Years}, nil
}

// forRun is what a driver runs d under: the plan with the per-year tables its
// paths share (withTables), and the lifespans, d's own or, for a Draws without
// them on a plan with a Lifetime, the fixed-seed fallback draw.
func (p Plan) forRun(d Draws, workers int) (Plan, []Lives) {
	lives := d.Lives
	if p.Lifetime != nil && len(lives) < len(d.Returns) {
		lives = p.drawLives(len(d.Returns), workers, fallbackLifeSeed)
	}
	return p.withTables(), lives
}

// RuinProb is Simulate(nPaths, workers, seed).RuinProb(), bit for bit, without
// building the Ensemble (see RuinProbOn).
func (p Plan) RuinProb(nPaths, workers int, seed uint64) float64 {
	return p.RuinProbOn(p.Draw(nPaths, workers, seed), workers)
}

// RuinProbOn is SimulateOn(d, workers).RuinProb(), bit for bit, without
// building the Ensemble. The bisections (Solve, CapitalForRuin) and the ruin
// grids (Sweep2D, a frontier, a sensitivity table) read nothing else from a
// run, yet each SimulateOn allocates every path's series, about a megabyte at
// two thousand thirty-year paths: at eighteen runs a solve, the heap churn,
// not the kernel, was the cost. Here each worker runs its paths through one
// reused scratch window and keeps only a count.
func (p Plan) RuinProbOn(d Draws, workers int) float64 {
	r, _ := p.RuinProbOnContext(context.Background(), d, workers)
	return r
}

// RuinProbOnContext is RuinProbOn with cancellation between paths and during
// path steps. On cancellation or insufficient draw length the returned
// estimate is NaN with the error. Like RuinProbOn, an empty draw set retains
// its historical zero estimate.
func (p Plan) RuinProbOnContext(ctx context.Context, d Draws, workers int) (float64, error) {
	if err := ctx.Err(); err != nil {
		return math.NaN(), err
	}
	if err := p.validateDraws(d); err != nil {
		return math.NaN(), err
	}
	if ctx.Done() != nil {
		p.runContext = ctx
	}
	n := len(d.Returns)
	if n == 0 {
		return 0, nil
	}
	p, lives := p.forRun(d, workers)
	counts := make([]int, max(workers, 1))
	forEachPathContext(ctx, n, workers, func(w int, lo func(func(int))) {
		// The monthly kernel accumulates into Spend, so the window is cleared
		// before every path, as a fresh arena window would be.
		buf := make([]float64, seriesLen(p.Years))
		ruined := 0
		lo(func(i int) {
			clear(buf)
			var lv Lives
			if lives != nil {
				lv = lives[i]
			}
			if p.runPath(d.Returns[i], lv, buf).Ruined {
				ruined++
			}
		})
		counts[w] = ruined
	})
	ruined := 0
	for _, c := range counts {
		ruined += c
	}
	if err := ctx.Err(); err != nil {
		return math.NaN(), err
	}
	return float64(ruined) / float64(n), nil
}

// PathSummary holds the headline ruin probability and median terminal real
// wealth across a set of pre-drawn paths, computed without retaining every
// path's Wealth and Spend series. Both fields match [Ensemble.Outcome] bit for
// bit; an empty draw set yields NaN in both fields, matching Outcome.
type PathSummary struct {
	Paths       int     // number of paths simulated
	RuinProb    float64 // share of paths that ran out (fraction)
	TerminalP50 float64 // median terminal real wealth (Estate)
}

// SummaryOnContext computes [PathSummary] on pre-drawn paths without
// allocating the [Ensemble]'s per-path series arena, reusing one scratch
// buffer per worker like [Plan.RuinProbOnContext]. Every field matches
// [Ensemble.Outcome] bit for bit. It validates the plan and draw lengths via
// the same checks as [Plan.SimulateOnContext] and returns NaN fields with
// ctx.Err() on cancellation.
func (p Plan) SummaryOnContext(ctx context.Context, d Draws, workers int) (PathSummary, error) {
	nanSummary := PathSummary{RuinProb: math.NaN(), TerminalP50: math.NaN()}
	if err := ctx.Err(); err != nil {
		return nanSummary, err
	}
	if err := p.validateDraws(d); err != nil {
		return nanSummary, err
	}
	n := len(d.Returns)
	if n == 0 {
		return nanSummary, nil
	}
	if ctx.Done() != nil {
		p.runContext = ctx
	}
	p, lives := p.forRun(d, workers)
	terminals := make([]float64, n)
	counts := make([]int, max(workers, 1))
	forEachPathContext(ctx, n, workers, func(w int, lo func(func(int))) {
		buf := make([]float64, seriesLen(p.Years))
		ruined := 0
		lo(func(i int) {
			clear(buf)
			var lv Lives
			if lives != nil {
				lv = lives[i]
			}
			r := p.runPath(d.Returns[i], lv, buf)
			terminals[i] = r.Estate
			if r.Ruined {
				ruined++
			}
		})
		counts[w] = ruined
	})
	if err := ctx.Err(); err != nil {
		return nanSummary, err
	}
	ruined := 0
	for _, c := range counts {
		ruined += c
	}
	return PathSummary{
		Paths:       n,
		RuinProb:    float64(ruined) / float64(n),
		TerminalP50: metrics.QuantilesInPlace(terminals, 0.50)[0],
	}, nil
}

// ruinAbove reports RuinProbOn(d, workers) > target, the one bit a bisection
// step reads, and stops running paths as soon as the count settles it: once
// enough paths have failed to exceed the target whatever the rest do, or too
// few remain to reach it. The count does not depend on which paths ran first,
// so the answer is exactly RuinProbOn's, and a step far from the crossing
// (where half a bisection's steps land) costs a fraction of a full run.
func (p Plan) ruinAbove(d Draws, workers int, target float64) bool {
	above, _ := p.ruinAboveContext(context.Background(), d, workers, target)
	return above
}

// ruinAboveContext is ruinAbove with cancellation between paths and during
// path steps. It preserves the exact RuinProbOnContext(ctx, d, workers) > target
// decision bit for bit.
func (p Plan) ruinAboveContext(ctx context.Context, d Draws, workers int, target float64) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}
	if err := p.validateDraws(d); err != nil {
		return false, err
	}
	n := len(d.Returns)
	above := func(ruined int64) bool { return float64(ruined)/float64(n) > target }
	if n == 0 {
		return 0 > target, nil
	}
	if ctx.Done() != nil {
		p.runContext = ctx
	}
	p, lives := p.forRun(d, workers)
	// The shared tallies are published every few paths rather than at each
	// one, to keep the goroutines off one contended cache line. A batch's
	// failures are published before the batch itself, and the test reads
	// them the other way round, so the bounds it forms can only be wider than
	// the truth (lower <= failures of the whole run <= upper): never a
	// premature verdict.
	const batch = 8
	var ruined, done atomic.Int64
	var settled atomic.Bool
	publish := func(r, k int64) {
		ruined.Add(r)
		finished := done.Add(k)
		lower := ruined.Load()
		if above(lower) || !above(lower+int64(n)-finished) {
			settled.Store(true)
		}
	}
	forEachPathContext(ctx, n, workers, func(_ int, lo func(func(int))) {
		buf := make([]float64, seriesLen(p.Years))
		var r, k int64
		lo(func(i int) {
			if settled.Load() {
				return
			}
			clear(buf)
			var lv Lives
			if lives != nil {
				lv = lives[i]
			}
			if p.runPath(d.Returns[i], lv, buf).Ruined {
				r++
			}
			if k++; k == batch {
				publish(r, k)
				r, k = 0, 0
			}
		})
		if k > 0 && ctx.Err() == nil {
			publish(r, k)
		}
	})
	if err := ctx.Err(); err != nil {
		return false, err
	}
	return above(ruined.Load()), nil
}

// aggregateWorkers is how many goroutines a statistic over n independent
// units of work (paths, or path-years) spreads across: one per core, but none
// beyond one per few hundred units, below which starting them costs more than
// they save.
func aggregateWorkers(n int) int {
	return max(1, min(runtime.GOMAXPROCS(0), n/256))
}

// CapitalForRuin returns the smallest starting capital in [lo, hi] whose
// ruin probability is at most target, by ~18 bisection steps. The same seed
// is reused at every capital so Monte-Carlo noise does not break
// monotonicity. Buffer.Years scales with NeedAnnual, not with capital, so
// only Capital varies between evaluations.
// It retains historical midpoint semantics without checking bounds or
// feasibility. Use SolveWithContext with CapitalAxis for a verified result.
func (p Plan) CapitalForRuin(target, lo, hi float64, nPaths, workers int, seed uint64) float64 {
	q0 := p
	q0.Capital = hi
	shared := q0.Draw(nPaths, workers, seed) // Capital affects neither the returns nor the lifespans
	for i := 0; i < 18; i++ {
		mid := (lo + hi) / 2
		q := p
		q.Capital = mid
		if q.ruinAbove(shared, workers, target) {
			lo = mid
		} else {
			hi = mid
		}
	}
	return (lo + hi) / 2
}

// RuinProb is the fraction of paths that ran out of money. With a
// Plan.Lifetime it is the fraction that ran out WHILE ALIVE, since the kernel
// stops at the household's end: everything built on it (Solve, Sweep1D,
// CapitalForRuin) therefore targets the alive-ruin without any further change,
// and a target that was demanding over a fixed horizon becomes far more
// demanding once the horizon can run to a hundred.
func (e Ensemble) RuinProb() float64 {
	if len(e.Paths) == 0 {
		return 0
	}
	n := 0
	for _, r := range e.Paths {
		if r.Ruined {
			n++
		}
	}
	return float64(n) / float64(len(e.Paths))
}

// forEachPath runs body on workers goroutines, each handed its worker index
// and a loop over the paths it claims: the next chunk of consecutive indices
// from a shared counter, until none is left. It is for the loops whose result
// does not depend on which goroutine ran a path, which is every loop here: the
// kernel is a pure function of its draw, and Draw seeds each path's own RNG
// stream (seedPath). A fixed stride (the old dealing) made every run wait for its
// slowest goroutine, and on a machine that mixes fast and slow cores (or
// shares them with other requests) that goroutine finished far behind the
// others; claimed chunks keep every core busy to the end, and consecutive
// indices keep two goroutines off the same cache lines of the results.
func forEachPath(n, workers int, body func(w int, loop func(func(int)))) {
	forEachPathContext(context.Background(), n, workers, body)
}

func forEachPathContext(ctx context.Context, n, workers int, body func(w int, loop func(func(int)))) {
	checkCtx := ctx.Done() != nil
	if workers <= 1 {
		body(0, func(f func(int)) {
			for i := range n {
				if checkCtx && ctx.Err() != nil {
					return
				}
				f(i)
			}
		})
		return
	}
	// A chunk small enough to balance the tail, large enough that the
	// counter is touched a few hundred times a run rather than once a path.
	chunk := int64(max(1, min(64, n/(workers*16))))
	var next atomic.Int64
	var wg sync.WaitGroup
	for w := range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			body(w, func(f func(int)) {
				for {
					hi := next.Add(chunk)
					lo := hi - chunk
					if lo >= int64(n) {
						return
					}
					for i := lo; i < min(hi, int64(n)); i++ {
						if checkCtx && ctx.Err() != nil {
							return
						}
						f(int(i))
					}
				}
			})
		}()
	}
	wg.Wait()
}
