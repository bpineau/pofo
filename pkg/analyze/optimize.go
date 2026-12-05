package analyze

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"time"

	"github.com/bpineau/pofo/pkg/marketdata"
	"github.com/bpineau/pofo/pkg/optimize"
	"github.com/bpineau/pofo/pkg/portfolio"
)

// OptimizeOptions configures [OptimizePortfolio], which loads a portfolio's
// holdings into a shared return panel, resolves identifier-keyed bounds and
// Black-Litterman views, applies an optional train/test split, and solves.
type OptimizeOptions struct {
	// Optimize is the optimization specification (objective, bounds, limits,
	// views, shrinkage). When Objective is empty, spec.Optimize is used; if
	// both are unset, OptimizePortfolio returns an error instead of guessing.
	Optimize optimize.Spec
	// Frequency selects the shared panel cadence (Daily, Monthly, Quarterly,
	// Yearly). Monthly is recommended when holdings trade on different
	// exchanges.
	Frequency marketdata.Frequency
	// TrainEnd optionally partitions the panel via [marketdata.Panel.Split]
	// into disjoint training (Ends <= TrainEnd) and out-of-sample test
	// (Ends > TrainEnd) windows. Cannot be combined with Optimize.Train.
	TrainEnd time.Time
	// FrontierCaps, when non-empty, runs [optimize.Frontier] across these
	// annualized volatility caps (fractions). Requires MaxReturn objective and
	// unset Limits.MaxVolatility.
	FrontierCaps []float64
	// Currency is the evaluation currency (ISO code); "" keeps native quotes.
	Currency string
	// Sim splices bundled backcasts (the SIM convention).
	Sim bool
	// From and To bound the loaded histories; zero leaves that side open.
	From, To time.Time
	// Simdata overrides the embedded simulated histories; nil uses the bundle.
	Simdata fs.FS
	// ExactOnly forbids fuzzy name-matched instrument resolution.
	ExactOnly bool
}

// OptimizationStudy holds the fitted weights, in-sample and optional
// out-of-sample realized performance, baseline comparison against the written
// weights, optional efficient frontier candidates, and all data warnings.
type OptimizationStudy struct {
	Spec        *portfolio.Spec          // copy of the input spec with Sim applied
	Optimize    optimize.Spec            // resolved optimization spec (Train cleared)
	Panel       *marketdata.Panel        // shared return panel used for the study
	Written     []float64                // written baseline weights (fractions) in Spec order
	WrittenPerf optimize.Performance     // realized performance of Written on the full panel
	Fit         optimize.Result          // fitted allocation (on training window when split, else full panel)
	InSample    optimize.Performance     // realized performance of Fit.Weights on the training window
	OutOfSample *optimize.Performance    // realized performance of Fit.Weights on the held-out test window; nil if unsplit
	TrainStart  time.Time                // start date of the training window
	TrainEnd    time.Time                // end date of the training window
	TestStart   time.Time                // start date of the held-out test window (zero if unsplit)
	TestEnd     time.Time                // end date of the held-out test window (zero if unsplit)
	Frontier    []optimize.FrontierPoint // candidate frontier points when FrontierCaps is set
	Warnings    []string                 // data and optimization qualifications
}

// OptimizePortfolio is the one-call pipeline for optimizing a [portfolio.Spec]:
// it loads every holding on the requested window and currency, builds a shared
// [marketdata.Panel], resolves identifier-keyed bounds and Black-Litterman
// views, populates Spec.Prior from the written weights when needed, splits
// training/test periods cleanly when TrainEnd or Spec.Train is set, and runs
// [optimize.Solve] / [optimize.FitEvaluate] (plus [optimize.Frontier] when
// FrontierCaps is provided).
func OptimizePortfolio(ctx context.Context, src Source, spec *portfolio.Spec, opt OptimizeOptions) (*OptimizationStudy, error) {
	if spec == nil {
		return nil, errors.New("analyze: nil spec")
	}
	if src == nil {
		return nil, errors.New("analyze: nil source")
	}
	if opt.Frequency < 0 {
		return nil, errors.New("analyze: negative panel frequency")
	}
	if !opt.From.IsZero() && !opt.To.IsZero() && opt.To.Before(opt.From) {
		return nil, fmt.Errorf("analyze: window ends %s, before it starts %s",
			opt.To.Format(time.DateOnly), opt.From.Format(time.DateOnly))
	}
	sp := opt.Optimize
	if sp.Objective == "" {
		if spec.Optimize == nil {
			return nil, errors.New("analyze: OptimizeOptions.Optimize.Objective (or spec.Optimize) is required")
		}
		sp = *spec.Optimize
	}
	if !opt.TrainEnd.IsZero() && !sp.Train.IsZero() {
		return nil, errors.New("analyze: specify TrainEnd or Optimize.Train, not both")
	}

	eff := *spec
	eff.Sim = spec.Sim || opt.Sim
	fo := marketdata.FetchOptions{
		From:      opt.From,
		To:        opt.To,
		Simdata:   opt.Simdata,
		Currency:  opt.Currency,
		ExactOnly: opt.ExactOnly,
	}

	list := make([]*marketdata.Series, len(eff.Holdings))
	written := make([]float64, len(eff.Holdings))
	ids := make([][]string, len(eff.Holdings))
	var warnings []string
	for i, h := range eff.Holdings {
		fetchID := portfolio.SimFetchID(h.ID, eff.Sim)
		s, err := fetch(ctx, src, fetchID, fo)
		if err != nil && fetchID != h.ID {
			if real, rerr := fetch(ctx, src, h.ID, fo); rerr == nil {
				s, err = real, nil
				warnings = append(warnings, fmt.Sprintf("%s: no simulated history, using real quotes only", h.ID))
			}
		}
		if err != nil {
			return nil, fmt.Errorf("analyze: %s: %w", h.ID, err)
		}
		s = s.Trim(opt.From, opt.To)
		if s.Currency == "" && opt.Currency != "" {
			warnings = append(warnings, fmt.Sprintf("%s: unknown currency, left unconverted", h.ID))
		}
		for _, w := range seriesWarnings(s) {
			warnings = append(warnings, fmt.Sprintf("%s: %s", h.ID, w))
		}
		ids[i] = []string{h.ID, s.Symbol}
		list[i] = s.WithSymbol(h.ID)
		written[i] = h.Weight
	}

	panel, err := marketdata.NewPanel(opt.Frequency, list...)
	if err != nil {
		return nil, fmt.Errorf("analyze: %w", err)
	}
	if len(sp.Bounds) > 0 || len(sp.Views) > 0 {
		if err := sp.Resolve(ids); err != nil {
			return nil, fmt.Errorf("analyze: %w", err)
		}
	}
	if sp.Objective == optimize.BlackLitterman && len(sp.Prior) == 0 {
		sp.Prior = written
	}

	ppy := panel.PeriodsPerYear()
	writtenPerf, err := optimize.EvaluateWithRiskFree(panel.R, written, ppy, sp.RiskFree)
	if err != nil {
		return nil, fmt.Errorf("analyze: written baseline: %w", err)
	}

	trainPanel := panel
	var testPanel *marketdata.Panel
	switch {
	case !opt.TrainEnd.IsZero():
		trainPanel, testPanel = panel.Split(opt.TrainEnd)
	case !sp.Train.IsZero():
		trainPanel = panel.Between(sp.Train.Start, sp.Train.End)
		if !sp.Train.End.IsZero() {
			_, testPanel = panel.Split(sp.Train.End)
		}
		sp.Train = optimize.Window{}
	}
	if trainPanel.Len() < 2 {
		return nil, fmt.Errorf("analyze: training window holds %d period(s), need at least 2", trainPanel.Len())
	}

	out := &OptimizationStudy{
		Spec:        &eff,
		Optimize:    sp,
		Panel:       panel,
		Written:     written,
		WrittenPerf: writtenPerf,
		TrainStart:  trainPanel.Starts[0],
		TrainEnd:    trainPanel.Ends[trainPanel.Len()-1],
		Warnings:    warnings,
	}

	if testPanel != nil && testPanel.Len() >= 2 {
		fe, err := optimize.FitEvaluate(trainPanel.R, testPanel.R, ppy, sp)
		if err != nil {
			return nil, fmt.Errorf("analyze: %w", err)
		}
		out.Fit = fe.Fit
		out.InSample = fe.InSample
		oos := fe.OutOfSample
		out.OutOfSample = &oos
		out.TestStart = testPanel.Starts[0]
		out.TestEnd = testPanel.Ends[testPanel.Len()-1]
	} else {
		if !opt.TrainEnd.IsZero() {
			return nil, fmt.Errorf("analyze: held-out window after %s holds %d period(s), need at least 2",
				opt.TrainEnd.Format(time.DateOnly), testPanel.Len())
		}
		fit, err := optimize.Solve(trainPanel.R, ppy, sp)
		if err != nil {
			return nil, fmt.Errorf("analyze: %w", err)
		}
		inPerf, err := optimize.EvaluateWithRiskFree(trainPanel.R, fit.Weights, ppy, sp.RiskFree)
		if err != nil {
			return nil, fmt.Errorf("analyze: %w", err)
		}
		out.Fit = fit
		out.InSample = inPerf
	}

	if !out.Fit.Feasible {
		out.Warnings = append(out.Warnings, "optimizer did not meet all requested constraints: "+out.Fit.FeasibilityReason)
	}
	if len(opt.FrontierCaps) > 0 {
		pts, err := optimize.Frontier(trainPanel.R, ppy, sp, opt.FrontierCaps)
		if err != nil {
			return nil, fmt.Errorf("analyze: %w", err)
		}
		out.Frontier = pts
	}
	return out, nil
}
