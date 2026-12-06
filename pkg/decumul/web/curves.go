package web

import (
	"fmt"
	"math"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/bpineau/pofo/pkg/chart"
	"github.com/bpineau/pofo/pkg/decumul"
	"github.com/bpineau/pofo/pkg/scenario"
)

// CurvesResult carries the two planning curves: the safe withdrawal rate as
// the horizon stretches (how much a longer retirement costs), and the capital
// required at the target ruin as the planned spending moves (what one more
// k€/yr of lifestyle costs in capital).
type CurvesResult struct {
	HorizonSVG string `json:"horizonSvg"` // safe withdrawal rate against the horizon
	CapitalSVG string `json:"capitalSvg"` // required capital against the planned spend
	Note       string `json:"note"`       // caveat; "" when none
}

// curveHorizons are the retirement lengths sampled on the safe-WR curve.
var curveHorizons = []int{25, 30, 35, 40, 45, 50, 55, 60}

// Curves computes both planning curves on the fixed rule (the conventional
// definition of a safe withdrawal), for the central and the broad-sample
// models so the epistemic spread stays visible.
func Curves(pr Params, panel *scenario.Panel) CurvesResult {
	if pr.NPaths == 0 {
		pr.NPaths = 2000
	}
	target := pr.TargetRuin
	if target <= 0 {
		target = 0.05
	}
	const seed = uint64(7)
	paths := min(pr.NPaths, shapePaths)
	ctx := pr.computationContext()

	// Safe WR vs horizon, central Student-t and broad-sample regime curves.
	// slot pins each model to its hero-strip palette slot (Student-t 0,
	// Broad-sample 2) so a model keeps its color across every chart.
	type curveModel struct {
		name string
		slot int
	}
	models := []curveModel{
		{"Central (Student-t)", 0},
		{"Broad-sample", 2},
	}
	spends := curveSpends(pr.NeedAnnual)
	nh := len(curveHorizons)
	notes := make([]string, len(models)*nh+len(spends))
	series := make([]chart.XYSeries, len(models))
	for i, m := range models {
		series[i] = chart.XYSeries{Name: m.name, Xs: make([]float64, nh), Ys: make([]float64, nh), Color: chart.PaletteColor(m.slot)}
	}
	xs := make([]float64, len(spends))
	ys := make([]float64, len(spends))

	// Deduplicate return draws across solves that share the same prefix-stable
	// source (ParametricSource with matching (mu, sigma, df) and PooledBootstrap):
	// drawing once at the longest horizon produces the bit-identical prefix for
	// every shorter horizon and for all nine spending-level solves.
	type drawJob struct {
		years  int
		source scenario.Source
		draws  decumul.Draws
		err    error
	}
	type paramKey struct {
		mu, sigma, df float64
	}
	var drawJobs []drawJob
	centralIdx := make(map[paramKey]int, nh+1)
	addCentralDraw := func(q Params, mu, sigma, df float64, years int) int {
		if !q.Glidepath {
			key := paramKey{mu, sigma, df}
			if idx, ok := centralIdx[key]; ok {
				if years > drawJobs[idx].years {
					drawJobs[idx].years = years
					drawJobs[idx].source = centralSource(q, mu, sigma, df, years)
				}
				return idx
			}
			idx := len(drawJobs)
			drawJobs = append(drawJobs, drawJob{years: years, source: centralSource(q, mu, sigma, df, years)})
			centralIdx[key] = idx
			return idx
		}
		idx := len(drawJobs)
		drawJobs = append(drawJobs, drawJob{years: years, source: centralSource(q, mu, sigma, df, years)})
		return idx
	}

	type solveTask struct {
		isCapital bool
		modelIdx  int
		idx       int
		years     int
		drawIdx   int
		source    scenario.Source
	}
	tasks := make([]solveTask, 0, len(models)*nh+len(spends))

	if pr.Capital <= 0 {
		for i := range models {
			for j, years := range curveHorizons {
				series[i].Xs[j], series[i].Ys[j] = float64(years), math.NaN()
			}
		}
	} else {
		broadDrawIdx := len(drawJobs)
		maxHorizon := curveHorizons[nh-1]
		drawJobs = append(drawJobs, drawJob{years: maxHorizon, source: broadSampleSource(maxHorizon)})
		for j, years := range curveHorizons {
			q := pr
			q.Years = years
			hMu, hSigma, hDf := centralParams(q, panel)
			cDrawIdx := addCentralDraw(q, hMu, hSigma, hDf, years)
			tasks = append(tasks,
				solveTask{modelIdx: 0, idx: j, years: years, drawIdx: cDrawIdx, source: centralSource(q, hMu, hSigma, hDf, years)},
				solveTask{modelIdx: 1, idx: j, years: years, drawIdx: broadDrawIdx, source: broadSampleSource(years)},
			)
		}
	}

	cMu, cSigma, cDf := centralParams(pr, panel)
	capSrc := centralSource(pr, cMu, cSigma, cDf, pr.Years)
	capDrawIdx := addCentralDraw(pr, cMu, cSigma, cDf, pr.Years)
	for j := range spends {
		tasks = append(tasks, solveTask{
			isCapital: true, idx: j, years: pr.Years, drawIdx: capDrawIdx, source: capSrc,
		})
	}

	// Longest horizons first so the shortest solves fill the tail of the worker pool.
	slices.SortStableFunc(tasks, func(a, b solveTask) int {
		return b.years - a.years
	})

	procs := max(1, runtime.GOMAXPROCS(0))

	// Phase 1: draw the deduplicated return ensembles across bounded workers.
	if len(drawJobs) > 0 {
		drawPool := min(len(drawJobs), procs)
		drawWorkers := max(1, procs/drawPool)
		var next atomic.Int64
		var wg sync.WaitGroup
		for range drawPool {
			wg.Go(func() {
				for {
					k := int(next.Add(1) - 1)
					if k >= len(drawJobs) {
						return
					}
					job := &drawJobs[k]
					dq := pr
					dq.Years = job.years
					dp := fixedRule(dq.plan())
					dp.Monthly = false
					dp.Source = job.source
					job.draws, job.err = dp.DrawContext(ctx, paths, drawWorkers, seed)
				}
			})
		}
		wg.Wait()
	}

	// Phase 2: run all 25 solves in one bounded worker pool with no barrier
	// between the horizon curve and the capital curve.
	if len(tasks) > 0 {
		solvePool := min(len(tasks), procs)
		innerWorkers := max(1, procs/solvePool)
		var next atomic.Int64
		var wg sync.WaitGroup
		for range solvePool {
			wg.Go(func() {
				for {
					k := int(next.Add(1) - 1)
					if k >= len(tasks) {
						return
					}
					t := tasks[k]
					job := &drawJobs[t.drawIdx]
					if job.err != nil {
						continue
					}
					if !t.isCapital {
						q := pr
						q.Years = t.years
						p := fixedRule(q.plan())
						p.Monthly = false
						p.Source = t.source
						safe, note := solveOnWorkers(ctx, p, target, decumul.WithdrawalAxis(0, pr.Capital*0.15), job.draws, innerWorkers)
						if note != "" {
							notes[t.modelIdx*nh+t.idx] = fmt.Sprintf("%s, %dy: %s", models[t.modelIdx].name, t.years, note)
						}
						series[t.modelIdx].Xs[t.idx], series[t.modelIdx].Ys[t.idx] = float64(t.years), safe.Solution/pr.Capital*100
						continue
					}
					q := pr
					q.NeedAnnual = spends[t.idx]
					p := fixedRule(q.plan())
					p.Monthly = false
					p.Source = t.source
					// Ruin falls as capital rises: the smallest capital meeting the target.
					axis := decumul.CapitalAxis(solveLo, solveHi)
					if q.PEACapital > 0 || q.AVCapital > 0 {
						// Keep fixed PEA/AV euro amounts instead of scaling them pro-rata.
						axis.Apply = func(base decumul.Plan, v float64) decumul.Plan {
							cq := q
							cq.Capital = v
							base.Capital = v
							base.Envelopes = cq.envelopes()
							return base
						}
					}
					cap, note := solveOnWorkers(ctx, p, target, axis, job.draws, innerWorkers)
					if note != "" {
						notes[len(models)*nh+t.idx] = fmt.Sprintf("Spending %.0f: %s", spends[t.idx], note)
					}
					xs[t.idx], ys[t.idx] = spends[t.idx]/1000, cap.Solution/1e6
				}
			})
		}
		wg.Wait()
	}

	for i := range series {
		series[i].Xs, series[i].Ys = definedPairs(series[i].Xs, series[i].Ys)
	}
	horizonSVG := darkMultiLine(
		chart.Options{Title: "Safe withdrawal rate vs horizon (at your target ruin)", Width: 720, Height: 360},
		"Horizon (years)", "Safe WR %", series,
		chart.Marker{Axis: 'x', Value: float64(pr.Years), Label: "your horizon"},
	)

	xs, ys = definedPairs(xs, ys)
	capitalSVG := darkMultiLine(
		chart.Options{Title: "Capital required vs spending (central model, target ruin)", Width: 720, Height: 360},
		"Net spending k€/yr", "Required capital M€",
		[]chart.XYSeries{{Name: "", Xs: xs, Ys: ys, Color: chart.PaletteColor(0)}},
		chart.Marker{Axis: 'x', Value: pr.NeedAnnual / 1000, Label: "your plan"},
	)
	var limitations []string
	for _, note := range notes {
		if note != "" {
			limitations = append(limitations, note)
		}
	}
	return CurvesResult{HorizonSVG: horizonSVG, CapitalSVG: capitalSVG, Note: strings.Join(limitations, " ")}
}

// curveSpends builds nine evenly spaced spending levels centred on the user's
// planned NeedAnnual so plans below 36 k€/yr (such as the default 24 k€/yr)
// or above 84 k€/yr stay inside the required-capital curve.
func curveSpends(need float64) []float64 {
	if need <= 0 {
		return []float64{36000, 42000, 48000, 54000, 60000, 66000, 72000, 78000, 84000}
	}
	step := math.Round(need*0.125/1000) * 1000
	if step < 1000 {
		step = 1000
	}
	center := math.Round(need/1000) * 1000
	if center < 5*step {
		center = 5 * step
	}
	out := make([]float64, 9)
	for i := range out {
		out[i] = center + float64(i-4)*step
	}
	return out
}

func definedPairs(xs, ys []float64) ([]float64, []float64) {
	x, y := make([]float64, 0, len(xs)), make([]float64, 0, len(ys))
	for i, v := range ys {
		if !math.IsNaN(v) && !math.IsInf(v, 0) {
			x = append(x, xs[i])
			y = append(y, v)
		}
	}
	return x, y
}
