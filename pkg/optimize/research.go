package optimize

import (
	"fmt"
	"math"

	"github.com/bpineau/pofo/pkg/metrics"
)

// Performance measures a fixed allocation on one return panel. These are
// realized path statistics, including for a BlackLitterman fit whose Result
// contains modelled expected returns. All returns and risks are fractions;
// MaxDrawdown is negative. Sharpe uses the measurement's risk-free rate.
type Performance struct {
	// CAGR is annualized geometric return.
	CAGR float64
	// Volatility is annualized sample standard deviation.
	Volatility float64
	// MaxDrawdown is deepest peak-to-trough loss, a negative fraction.
	MaxDrawdown float64
	// Sharpe is annualized arithmetic excess return over Volatility.
	Sharpe float64
}

// Evaluate measures a long-only allocation on aligned [asset][period] simple
// returns at periodsPerYear. The weights must be finite nonnegative fractions
// summing to 1, in the panel's asset order. As with Solve, at least two
// observations are required. The allocation is rebalanced every period, with
// no fees or flows. Undefined Sharpe (zero variance) is NaN, or null in JSON.
func Evaluate(returns [][]float64, weights []float64, periodsPerYear float64) (Performance, error) {
	return EvaluateWithRiskFree(returns, weights, periodsPerYear, 0)
}

// EvaluateWithRiskFree measures a fixed allocation as Evaluate does, using
// riskFree (a finite annual arithmetic fraction) for its Sharpe ratio.
// Negative rates are valid. CAGR, volatility and drawdown remain nominal.
func EvaluateWithRiskFree(returns [][]float64, weights []float64, periodsPerYear, riskFree float64) (Performance, error) {
	if !finite(riskFree) {
		return Performance{}, fmt.Errorf("risk-free rate must be finite")
	}
	if err := checkPanel(returns, periodsPerYear); err != nil {
		return Performance{}, err
	}
	if err := checkWeights(weights, len(returns), false); err != nil {
		return Performance{}, err
	}
	buf := make([]float64, len(returns[0]))
	blend(returns, weights, buf)
	p := Performance{CAGR: compound(buf, periodsPerYear), Volatility: metrics.Volatility(buf, periodsPerYear), MaxDrawdown: pathMaxDrawdown(buf), Sharpe: metrics.Sharpe(buf, riskFree, periodsPerYear)}
	if !finite(p.CAGR) || !finite(p.Volatility) || !finite(p.MaxDrawdown) {
		return Performance{}, fmt.Errorf("allocation path statistics overflow")
	}
	return p, nil
}

// FitEvaluation keeps the training solve distinct from the measured training
// and held-out results. Fit.Feasible describes the training limits only;
// held-out performance is never a feasibility guarantee.
type FitEvaluation struct {
	// Fit contains weights and optimizer figures fitted on training only.
	Fit Result
	// InSample measures the fitted weights on the training panel.
	InSample Performance
	// OutOfSample measures those same weights on the separate test panel.
	OutOfSample Performance
}

// FitEvaluate fits spec on training only, then measures those fixed weights
// separately on training and test. Both panels must use the same asset order,
// currency and periodsPerYear; their observation counts may differ. The
// caller must select disjoint date windows (for example with marketdata's
// Panel.Between): this date-free package cannot detect overlap or reordered
// assets. Spec.Train must be cleared after that selection. CWARP requires a
// replacement panel and is not supported by this helper.
// Spec.RiskFree applies to the fit and both measured windows.
func FitEvaluate(training, test [][]float64, periodsPerYear float64, spec Spec) (FitEvaluation, error) {
	if err := checkPanel(test, periodsPerYear); err != nil {
		return FitEvaluation{}, fmt.Errorf("test: %w", err)
	}
	if len(training) != len(test) {
		return FitEvaluation{}, fmt.Errorf("training has %d assets, test has %d; same asset order required", len(training), len(test))
	}
	fit, err := Solve(training, periodsPerYear, spec)
	if err != nil {
		return FitEvaluation{}, fmt.Errorf("training: %w", err)
	}
	in, err := EvaluateWithRiskFree(training, fit.Weights, periodsPerYear, spec.RiskFree)
	if err != nil {
		return FitEvaluation{}, fmt.Errorf("training: %w", err)
	}
	out, err := EvaluateWithRiskFree(test, fit.Weights, periodsPerYear, spec.RiskFree)
	if err != nil {
		return FitEvaluation{}, fmt.Errorf("test: %w", err)
	}
	return FitEvaluation{Fit: fit, InSample: in, OutOfSample: out}, nil
}

// FrontierPoint retains the requested risk cap, the solver's weights and
// feasibility verdict, and measured performance. An infeasible point is
// retained so callers can show which requested budgets could not be met.
type FrontierPoint struct {
	// MaxVolatility is the requested annualized cap as a fraction.
	MaxVolatility float64
	// Result retains fitted weights and the feasibility verdict.
	Result Result
	// Measured contains realized performance on the fitted return panel.
	Measured Performance
}

// Frontier solves MaxReturn once for each requested positive annualized
// volatility cap (fractions), retaining points in the caller's grid order.
// It reuses Solve, including its bounds, return/drawdown limits and heuristic
// search: these are candidate frontier points, not certified global optima.
// Always check each point's Result.Feasible.
//
// spec.Objective must be MaxReturn and spec.Limits.MaxVolatility must be zero:
// the explicit grid supplies that limit. Other spec fields retain their Solve
// meaning. An empty grid, invalid cap or incompatible spec is an error.
func Frontier(returns [][]float64, periodsPerYear float64, spec Spec, volatilityCaps []float64) ([]FrontierPoint, error) {
	if spec.Objective != MaxReturn {
		return nil, fmt.Errorf("frontier requires max-return objective")
	}
	if spec.Limits.MaxVolatility != 0 {
		return nil, fmt.Errorf("frontier volatility grid requires Spec.Limits.MaxVolatility to be unset")
	}
	if len(volatilityCaps) == 0 {
		return nil, fmt.Errorf("frontier needs at least one volatility cap")
	}
	if err := validateSpec(spec, len(returns), false); err != nil {
		return nil, err
	}
	if err := checkPanel(returns, periodsPerYear); err != nil {
		return nil, err
	}
	for i, cap := range volatilityCaps {
		if !finite(cap) || cap <= 0 {
			return nil, fmt.Errorf("frontier cap %d must be finite and positive", i)
		}
	}
	points := make([]FrontierPoint, len(volatilityCaps))
	for i, cap := range volatilityCaps {
		sp := spec
		sp.Limits.MaxVolatility = cap
		fit, err := Solve(returns, periodsPerYear, sp)
		if err != nil {
			return nil, fmt.Errorf("frontier cap %g: %w", cap, err)
		}
		measured, err := Evaluate(returns, fit.Weights, periodsPerYear)
		if err != nil {
			return nil, fmt.Errorf("frontier cap %g: %w", cap, err)
		}
		points[i] = FrontierPoint{MaxVolatility: cap, Result: fit, Measured: measured}
	}
	return points, nil
}

// WalkForwardStep records one rolling out-of-sample fold of [WalkForward]:
// weights fitted on [TrainStart, TrainEnd) and held fixed over
// [TestStart, TestEnd).
type WalkForwardStep struct {
	// TrainStart and TrainEnd are the half-open period indices fitted on.
	TrainStart, TrainEnd int
	// TestStart and TestEnd are the half-open period indices evaluated out of sample.
	TestStart, TestEnd int
	// Fit contains the weights and optimizer figures from the training window only.
	Fit Result
	// OutOfSample measures Fit.Weights on the held-out test window.
	OutOfSample Performance
}

// WalkForwardResult aggregates all rolling out-of-sample folds produced by
// [WalkForward] into one chained out-of-sample return stream.
type WalkForwardResult struct {
	// Steps lists every rolling train/test fold in chronological order.
	Steps []WalkForwardStep
	// Returns is the concatenated out-of-sample blended return stream across all steps.
	Returns []float64
	// OutOfSample measures the chained out-of-sample return stream as one track record.
	OutOfSample Performance
}

// WalkForward evaluates spec on rolling out-of-sample windows of returns
// ([asset][period] at periodsPerYear). Each fold fits [Solve] on the trailing
// trainPeriods observations [t-trainPeriods : t] and holds those weights fixed
// over the next stepPeriods observations [t : min(t+stepPeriods, T)], chaining
// the realized out-of-sample returns into one continuous track record with no
// lookahead bias.
//
// trainPeriods must be at least 2, stepPeriods at least 1, and T must exceed
// trainPeriods so at least one out-of-sample period exists. Spec.Train must be
// unset and CWARP is not supported here.
func WalkForward(returns [][]float64, periodsPerYear float64, spec Spec, trainPeriods, stepPeriods int) (WalkForwardResult, error) {
	if err := validateSpec(spec, len(returns), false); err != nil {
		return WalkForwardResult{}, err
	}
	if err := checkPanel(returns, periodsPerYear); err != nil {
		return WalkForwardResult{}, err
	}
	total := len(returns[0])
	if trainPeriods < 2 {
		return WalkForwardResult{}, fmt.Errorf("walk-forward trainPeriods must be at least 2, got %d", trainPeriods)
	}
	if stepPeriods < 1 {
		return WalkForwardResult{}, fmt.Errorf("walk-forward stepPeriods must be at least 1, got %d", stepPeriods)
	}
	if total <= trainPeriods {
		return WalkForwardResult{}, fmt.Errorf("walk-forward needs more than %d observations, got %d", trainPeriods, total)
	}

	var steps []WalkForwardStep
	chained := make([]float64, 0, total-trainPeriods)
	slicePanel := func(lo, hi int) [][]float64 {
		sub := make([][]float64, len(returns))
		for i, row := range returns {
			sub[i] = row[lo:hi]
		}
		return sub
	}
	for t := trainPeriods; t < total; t += stepPeriods {
		trainLo, trainHi := t-trainPeriods, t
		testLo, testHi := t, min(t+stepPeriods, total)
		trainSub := slicePanel(trainLo, trainHi)
		testSub := slicePanel(testLo, testHi)

		fit, err := Solve(trainSub, periodsPerYear, spec)
		if err != nil {
			return WalkForwardResult{}, fmt.Errorf("walk-forward fold [%d:%d]: %w", trainLo, trainHi, err)
		}
		buf := make([]float64, testHi-testLo)
		blend(testSub, fit.Weights, buf)
		chained = append(chained, buf...)

		var oos Performance
		if len(buf) >= 2 {
			oos, err = EvaluateWithRiskFree(testSub, fit.Weights, periodsPerYear, spec.RiskFree)
			if err != nil {
				return WalkForwardResult{}, fmt.Errorf("walk-forward test [%d:%d]: %w", testLo, testHi, err)
			}
		} else {
			// A 1-period final tail has a realized return (CAGR) and drawdown,
			// while sample volatility and Sharpe are undefined (NaN).
			oos = Performance{
				CAGR:        compound(buf, periodsPerYear),
				Volatility:  math.NaN(),
				MaxDrawdown: pathMaxDrawdown(buf),
				Sharpe:      math.NaN(),
			}
		}
		steps = append(steps, WalkForwardStep{
			TrainStart:  trainLo,
			TrainEnd:    trainHi,
			TestStart:   testLo,
			TestEnd:     testHi,
			Fit:         fit,
			OutOfSample: oos,
		})
	}
	var overall Performance
	if len(chained) >= 2 {
		overall = Performance{
			CAGR:        compound(chained, periodsPerYear),
			Volatility:  metrics.Volatility(chained, periodsPerYear),
			MaxDrawdown: pathMaxDrawdown(chained),
			Sharpe:      metrics.Sharpe(chained, spec.RiskFree, periodsPerYear),
		}
	} else {
		overall = Performance{
			CAGR:        compound(chained, periodsPerYear),
			Volatility:  math.NaN(),
			MaxDrawdown: pathMaxDrawdown(chained),
			Sharpe:      math.NaN(),
		}
	}
	return WalkForwardResult{Steps: steps, Returns: chained, OutOfSample: overall}, nil
}
