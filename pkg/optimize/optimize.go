package optimize

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/bpineau/pofo/pkg/metrics"
)

// Objective is the quantity the optimizer targets.
type Objective string

// Supported objectives.
const (
	MaxSharpe     Objective = "max-sharpe"
	MinVolatility Objective = "min-volatility"
	RiskParity    Objective = "risk-parity"
	// MaxSortino maximizes the portfolio's own annualized Sortino ratio
	// (return over downside deviation), rewarding assets that cut the
	// downside, i.e. non-correlation and positive skew.
	MaxSortino Objective = "max-sortino"
	// ReturnToDrawdown maximizes the portfolio's own return-to-maximum-
	// drawdown (a Calmar-style ratio), rewarding shallow drawdowns.
	ReturnToDrawdown Objective = "return-to-drawdown"
	// MinUlcer minimizes the portfolio's Ulcer Index (root-mean-square
	// drawdown), which grows with both the depth and the duration of
	// underwater periods: the smooth way to shorten and shallow the stretches
	// that are hard to sit through.
	MinUlcer Objective = "min-ulcer"
	// MaxWorst5y maximizes the worst rolling five-year return, the robust
	// worst-case medium-term outcome (measured over five years of periods,
	// 5*252 on daily returns).
	MaxWorst5y Objective = "max-worst-5y"
	// CWARP maximizes the portfolio's Cole Wins Above Replacement Portfolio
	// score against a replacement/benchmark series; solved by SolveCWARP,
	// which needs that extra series, not Solve.
	CWARP Objective = "cwarp"
	// MaxReturn maximizes the portfolio's own CAGR (geometric, over the
	// blended return path). Alone it is degenerate, since the whole budget
	// goes to the single best-performing asset; it earns its keep under a
	// constraint (Spec.Limits), where it is the frontier point: the most
	// return reachable without exceeding a volatility or drawdown budget.
	MaxReturn Objective = "max-return"
)

// Limits are the feasibility constraints a solve must respect, on top of the
// weight bounds. A zero field means "no limit": a 0 % volatility cap, a 0 %
// return floor and a 0 % drawdown budget are all meaningless or infeasible,
// so nothing is lost by using zero as the sentinel. Every limit is measured
// on the blended return path, annualized at the returns' cadence, so
// MaxVolatility reads exactly like the report's "Volatility (annualized)" row
// and MinReturn like its CAGR row.
//
// Limits apply to every objective but RiskParity and CWARP, whose solvers do
// not go through the constrained search: ParseSpec refuses that combination
// rather than letting a constraint be dropped in silence.
type Limits struct {
	// MaxVolatility caps the annualized volatility, as a fraction
	// (0.095 = 9.5 %/yr).
	MaxVolatility float64
	// MinReturn floors the annualized GEOMETRIC return (CAGR), as a
	// fraction (0.105 = 10.5 %/yr).
	MinReturn float64
	// MaxDrawdown caps the deepest peak-to-trough loss, as a NEGATIVE
	// fraction in [-1, 0) (-0.20 tolerates a -20 % drawdown, not a deeper
	// one), matching the negative sign of metrics.Stats.MaxDrawdown and
	// Performance.MaxDrawdown. Zero means no limit.
	MaxDrawdown float64
}

// Any reports whether at least one limit applies.
func (l Limits) Any() bool {
	return l.MaxVolatility > 0 || l.MinReturn > 0 || l.MaxDrawdown < 0
}

// Window is the optional fitting period parsed from a "train:" constraint.
// A zero Start or End leaves that end open.
//
// This package is date-free: the caller selects the dates, then clears Train
// before calling Solve or SolveCWARP. Both reject a nonzero window so an
// unapplied fitting window cannot silently describe an in-sample fit as a
// held-out result. FitEvaluate accepts separate training and test panels.
type Window struct {
	Start, End time.Time // inclusive bounds; a zero bound is open
}

// IsZero reports whether the window constrains nothing.
func (w Window) IsZero() bool { return w.Start.IsZero() && w.End.IsZero() }

// Contains reports whether t falls in the window (bounds inclusive).
func (w Window) Contains(t time.Time) bool {
	if !w.Start.IsZero() && t.Before(w.Start) {
		return false
	}
	return w.End.IsZero() || !t.After(w.End)
}

// String renders the window as "start→end", with "…" for an open end.
func (w Window) String() string {
	f := func(t time.Time) string {
		if t.IsZero() {
			return "…"
		}
		return t.Format("2006-01-02")
	}
	return f(w.Start) + "→" + f(w.End)
}

// Spec describes an optimization: an objective and its constraints.
type Spec struct {
	// Objective is what the weights maximize or minimize.
	Objective Objective
	// MaxWeight caps each asset's weight, as a fraction in (0,1]; 0 means
	// no cap. Ignored for RiskParity.
	MaxWeight float64
	// MinWeight floors each asset's weight, as a fraction in [0,1). It
	// keeps every line in the book instead of letting the search drop the
	// ones that only pay off out of sample. Ignored for RiskParity.
	MinWeight float64
	// Bounds holds per-asset weight ranges as [low, high] fractions, keyed
	// by the identifier written in the portfolio file. It is what ParseSpec
	// can produce from text, and this package never reads it: the caller
	// resolves it against its own assets with Resolve, which fills the
	// Lower/Upper the solver uses. Identifier resolution belongs to
	// pkg/marketdata, not here.
	Bounds map[string][2]float64
	// Lower and Upper are the resolved per-asset bounds, in the same order
	// as the returns passed to Solve, as fractions. A nil slice (or a NaN
	// entry) falls back to MinWeight/MaxWeight for that asset.
	Lower, Upper []float64
	// Limits are the feasibility constraints (volatility cap, return floor,
	// drawdown budget). Any limit routes the solve through the penalized
	// path search, for every objective but RiskParity and CWARP, which are
	// solved elsewhere and reject limits at parse time.
	Limits Limits
	// Train is the fitting window parsed from "train:". Apply it in the
	// caller and clear it before solving: see Window.
	Train Window

	// Views are the BlackLitterman beliefs parsed from "view:" tokens. They
	// arrive keyed by identifier, like Bounds, and Resolve turns them into
	// the positions the model works on.
	Views []View
	// Prior is the BlackLitterman reference allocation, as fractions in
	// asset order: the weights written in the portfolio file, which is the
	// allocation the owner already defends. There is no market-capitalization
	// anchor in this toolkit (a managed-futures fund, a stacked 90/60 or an
	// inflation-linked sleeve have no capitalization weight), so the file is
	// the prior. The CALLER fills it, exactly as it fills Lower/Upper.
	Prior []float64
	// PriorReturn is the return the owner expects from the prior allocation
	// as a whole, as a fraction per year, parsed from "prior-return:". It
	// fixes the risk aversion at PriorReturn divided by the prior's
	// variance; zero falls back to an assumed Sharpe of 0.4.
	PriorReturn float64

	// RiskBudgets sets strictly positive target Euler risk shares for
	// RiskParity, in asset order. They must sum to 1 (tolerance 1e-6).
	// Nil means equal shares. Zero budgets are rejected: omit that asset
	// from the input instead. Other objectives reject this field.
	RiskBudgets []float64
	// RiskFree is the annual arithmetic risk-free return, as a fraction,
	// for MaxSharpe and MaxSortino. Zero preserves their historical default.
	// Other objectives reject a nonzero value. Negative finite rates are valid.
	RiskFree float64
	// Shrinkage applies linear diagonal shrinkage in [0,1] to the sample
	// covariance matrix via [metrics.ShrinkageCovariance] before solving
	// covariance-based objectives (MinVolatility, MaxSharpe, RiskParity,
	// BlackLitterman). Zero uses the unshrunk sample covariance. Cannot be
	// combined with LedoitWolf, and rejected by path-only objectives.
	Shrinkage float64
	// LedoitWolf replaces the sample covariance matrix with the analytical
	// Ledoit-Wolf (2004) shrunk estimator ([metrics.LedoitWolfCovariance]) for
	// covariance-based objectives (MinVolatility, MaxSharpe, RiskParity,
	// BlackLitterman). Cannot be combined with Shrinkage, and rejected by
	// path-only objectives.
	LedoitWolf bool

	boundsResolved bool
}

// Resolve turns Spec.Bounds (keyed by identifier) into the Lower/Upper slices
// the solver reads, for assets whose identifiers are ids[i] (several spellings
// per asset are accepted: pass the written id and the resolved symbol). An id
// in Bounds that matches no asset is an error, since a typo would otherwise
// read as "no bound at all".
func (s *Spec) Resolve(ids [][]string) error {
	s.boundsResolved = false
	n := len(ids)
	s.Lower, s.Upper = make([]float64, n), make([]float64, n)
	for i := range s.Lower {
		s.Lower[i], s.Upper[i] = math.NaN(), math.NaN()
	}
	for key, b := range s.Bounds {
		found := indexOf(ids, key)
		if found < 0 {
			return fmt.Errorf("bounds: %q matches no holding", key)
		}
		s.Lower[found], s.Upper[found] = b[0], b[1]
	}
	// Views are resolved into a COPY: a Spec travels by value and its Views
	// slice header with it, so filling the positions in place would write
	// through to whatever the caller still holds.
	if len(s.Views) > 0 {
		views := append([]View(nil), s.Views...)
		for i := range views {
			v := &views[i]
			v.resolved = false
			if v.asset = indexOf(ids, v.Asset); v.asset < 0 {
				return fmt.Errorf("view: %q matches no holding", v.Asset)
			}
			v.versus = -1
			if v.Versus != "" {
				if v.versus = indexOf(ids, v.Versus); v.versus < 0 {
					return fmt.Errorf("view: %q matches no holding", v.Versus)
				}
			}
			v.resolved = true
		}
		s.Views = views
	}
	s.boundsResolved = true
	return nil
}

// indexOf returns the position of the asset one of whose spellings is key,
// or -1. Several spellings per asset are accepted (the id written in the
// file and the resolved symbol), and the match is case-insensitive.
func indexOf(ids [][]string, key string) int {
	key = strings.TrimSpace(key)
	for i, names := range ids {
		for _, name := range names {
			if strings.EqualFold(strings.TrimSpace(name), key) {
				return i
			}
		}
	}
	return -1
}

// box returns the effective per-asset bounds for n assets: the resolved
// Lower/Upper where set, the scalar MinWeight/MaxWeight elsewhere.
func (s Spec) box(n int) (lo, hi []float64) {
	lo, hi = make([]float64, n), make([]float64, n)
	defLo, defHi := s.MinWeight, s.MaxWeight
	if defHi <= 0 || defHi > 1 {
		defHi = 1
	}
	for i := range lo {
		lo[i], hi[i] = defLo, defHi
		if i < len(s.Lower) && !math.IsNaN(s.Lower[i]) {
			lo[i] = s.Lower[i]
		}
		if i < len(s.Upper) && !math.IsNaN(s.Upper[i]) {
			hi[i] = s.Upper[i]
		}
	}
	return lo, hi
}

// Bounded reports whether the spec constrains weights per asset (a floor or
// a resolved per-asset bound), beyond the plain MaxWeight cap the closed-form
// solvers already handle.
func (s Spec) Bounded() bool {
	if s.MinWeight > 0 {
		return true
	}
	for _, v := range s.Lower {
		if !math.IsNaN(v) && v > 0 {
			return true
		}
	}
	for _, v := range s.Upper {
		if !math.IsNaN(v) {
			return true
		}
	}
	return false
}

// Result is an optimized allocation and its in-sample statistics.
type Result struct {
	Weights    []float64 // one per asset, in input order, summing to 1
	Return     float64   // expected annualized return
	Volatility float64   // expected annualized volatility
	Sharpe     float64   // expected annualized Sharpe ratio at Spec.RiskFree; NaN at zero volatility

	// Achieved values of the path-dependent objectives, set by the solver
	// that targets them (zero otherwise).
	Sortino       float64 // annualized Sortino ratio (MaxSortino)
	ReturnToMaxDD float64 // return-to-maximum-drawdown (ReturnToDrawdown)
	Ulcer         float64 // Ulcer Index in percent points (MinUlcer)
	Worst5y       float64 // worst rolling five-year return (MaxWorst5y)
	CWARP         float64 // CWARP vs the replacement (SolveCWARP)

	// CAGR is the annualized GEOMETRIC return of the weighted path, set by
	// the constrained solver (Return, above, is the arithmetic mean the
	// mean/covariance solvers work in, and runs higher by the volatility
	// drag). Zero when the solve did not go through that path.
	CAGR float64
	// Feasible reports whether the returned weights satisfy Spec.Limits and
	// weight bounds (including RiskParity's historically ignored bounds).
	// RiskParity also verifies its Euler risk shares within 1e-4 absolute.
	// Always true for a successful solve with no constraint. False means the
	// returned point misses a limit. The heuristic did not find a feasible
	// answer; it does not prove that none exists.
	Feasible bool
	// FeasibilityReason explains a false Feasible result. RiskParity retains
	// its risk-budget weights even when they violate requested weight bounds.
	FeasibilityReason string

	// Implied, Posterior and Lambda describe a BlackLitterman solve (zero
	// for every other objective): the annualized returns the prior
	// allocation implicitly expects, the same returns after the views are
	// blended in, and the risk aversion that scaled them.
	Implied, Posterior []float64
	Lambda             float64 // risk aversion
}

// ParseSpec reads a "#meta optimize:" value: an objective optionally
// followed by comma-separated constraints, e.g. "max-sharpe,max-weight:40"
// (the cap is a percentage). Whitespace is not allowed between tokens.
func ParseSpec(s string) (Spec, error) {
	tokens := strings.Split(s, ",")
	obj := Objective(strings.ToLower(strings.TrimSpace(tokens[0])))
	switch obj {
	case MaxSharpe, MinVolatility, RiskParity, MaxSortino, ReturnToDrawdown, MinUlcer, MaxWorst5y, CWARP, MaxReturn, BlackLitterman:
	default:
		return Spec{}, fmt.Errorf("unknown objective %q (max-sharpe, min-volatility, max-return, risk-parity, max-sortino, return-to-drawdown, min-ulcer, max-worst-5y, cwarp or black-litterman)", tokens[0])
	}
	spec := Spec{Objective: obj}
	// Two objectives are solved by code that never sees the feasibility
	// limits: RiskParity answers the equal-risk condition in closed form and
	// CWARP has its own multi-start solver (SolveCWARP), which honours the
	// scalar MaxWeight cap and nothing else. Silently dropping a constraint is
	// the worst outcome, since the report would then describe limits nobody
	// enforced, so the combination is refused here, where the objective and
	// the offending token are both in hand.
	noLimits := obj == RiskParity || obj == CWARP
	reject := func(name, why string) error {
		return fmt.Errorf("%s does not apply to %s: %s", name, obj, why)
	}
	const (
		whyLimits = "that solve cannot enforce a feasibility limit"
		whyBox    = "that solve only honours max-weight, not a floor or a per-line range"
		whyBL     = "only black-litterman blends beliefs into expected returns"
	)
	for _, tok := range tokens[1:] {
		key, val, ok := strings.Cut(strings.TrimSpace(tok), ":")
		if !ok {
			return Spec{}, fmt.Errorf("invalid constraint %q (expected key:value)", tok)
		}
		switch strings.ToLower(key) {
		case "max-weight":
			pct, err := percent(val, 0, 100, false)
			if err != nil {
				return Spec{}, fmt.Errorf("max-weight: %w", err)
			}
			spec.MaxWeight = pct / 100
		case "min-weight":
			if obj == CWARP {
				return Spec{}, reject("min-weight", whyBox)
			}
			pct, err := percent(val, 0, 100, true)
			if err != nil {
				return Spec{}, fmt.Errorf("min-weight: %w", err)
			}
			spec.MinWeight = pct / 100
		case "max-vol", "max-volatility":
			if noLimits {
				return Spec{}, reject("max-vol", whyLimits)
			}
			pct, err := percent(val, 0, 200, false)
			if err != nil {
				return Spec{}, fmt.Errorf("max-vol: %w", err)
			}
			spec.Limits.MaxVolatility = pct / 100
		case "min-return":
			if noLimits {
				return Spec{}, reject("min-return", whyLimits)
			}
			// The floor has to be strictly positive: Limits uses zero as its
			// "unset" sentinel, so a 0 %/yr (or negative) floor would parse
			// and then constrain nothing at all.
			pct, err := percent(val, 0, 200, false)
			if err != nil {
				return Spec{}, fmt.Errorf("min-return: %w", err)
			}
			spec.Limits.MinReturn = pct / 100
		case "max-drawdown", "max-dd":
			if noLimits {
				return Spec{}, reject("max-drawdown", whyLimits)
			}
			pct, err := percent(strings.TrimPrefix(strings.TrimSpace(val), "-"), 0, 100, false)
			if err != nil {
				return Spec{}, fmt.Errorf("max-drawdown: %w", err)
			}
			spec.Limits.MaxDrawdown = -pct / 100
		case "bounds":
			if obj == CWARP {
				return Spec{}, reject("bounds", whyBox)
			}
			id, rng, ok := strings.Cut(strings.TrimSpace(val), ":")
			if !ok {
				return Spec{}, fmt.Errorf("bounds: %q is not ID:LOW-HIGH", val)
			}
			lo, hi, err := parseRange(rng)
			if err != nil {
				return Spec{}, fmt.Errorf("bounds %s: %w", id, err)
			}
			if spec.Bounds == nil {
				spec.Bounds = map[string][2]float64{}
			}
			spec.Bounds[strings.TrimSpace(id)] = [2]float64{lo, hi}
		case "train":
			w, err := parseWindow(val)
			if err != nil {
				return Spec{}, fmt.Errorf("train: %w", err)
			}
			spec.Train = w
		case "view":
			if obj != BlackLitterman {
				return Spec{}, reject("view", whyBL)
			}
			v, err := parseView(val)
			if err != nil {
				return Spec{}, fmt.Errorf("view: %w", err)
			}
			spec.Views = append(spec.Views, v)
		case "prior-return":
			if obj != BlackLitterman {
				return Spec{}, reject("prior-return", whyBL)
			}
			pct, err := percent(val, 0, 100, false)
			if err != nil {
				return Spec{}, fmt.Errorf("prior-return: %w", err)
			}
			spec.PriorReturn = pct / 100
		default:
			return Spec{}, fmt.Errorf("unknown constraint %q", key)
		}
	}
	if spec.MinWeight > 0 && spec.MaxWeight > 0 && spec.MinWeight > spec.MaxWeight {
		return Spec{}, fmt.Errorf("min-weight (%.0f %%) above max-weight (%.0f %%)", spec.MinWeight*100, spec.MaxWeight*100)
	}
	return spec, nil
}

// percent parses a percentage, with an optional "%" suffix, inside
// (lo, hi] (or [lo, hi] when zeroOK, i.e. when 0 is a meaningful value).
func percent(val string, lo, hi float64, zeroOK bool) (float64, error) {
	pct, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(val), "%"), 64)
	switch {
	case err != nil, math.IsNaN(pct), math.IsInf(pct, 0):
		// NaN passes every comparison below, and a NaN limit then reads as
		// no limit at all: a constraint asked for and dropped in silence.
		return 0, fmt.Errorf("%q is not a number", val)
	case pct > hi, pct < lo, pct == lo && !zeroOK:
		return 0, fmt.Errorf("%q is not a percentage in %s%.0f,%.0f]", val, map[bool]string{true: "[", false: "("}[zeroOK], lo, hi)
	}
	return pct, nil
}

// parseRange reads a "LOW-HIGH" weight range in percent, either end
// omittable ("15-", "-30"), and returns the two fractions (NaN when open).
func parseRange(s string) (lo, hi float64, err error) {
	loStr, hiStr, ok := strings.Cut(strings.TrimSpace(s), "-")
	if !ok {
		return 0, 0, fmt.Errorf("%q is not LOW-HIGH", s)
	}
	lo, hi = math.NaN(), math.NaN()
	if strings.TrimSpace(loStr) != "" {
		v, err := percent(loStr, 0, 100, true)
		if err != nil {
			return 0, 0, err
		}
		lo = v / 100
	}
	if strings.TrimSpace(hiStr) != "" {
		v, err := percent(hiStr, 0, 100, false)
		if err != nil {
			return 0, 0, err
		}
		hi = v / 100
	}
	if !math.IsNaN(lo) && !math.IsNaN(hi) && lo > hi {
		return 0, 0, fmt.Errorf("%q has its low end above its high end", s)
	}
	return lo, hi, nil
}

// parseView reads a "view:" value: "ID:Q" or "ID>ID2:Q", each optionally
// followed by "@C". Q is a percentage per year (the expected return for an
// absolute view, the margin for a relative one) and may be negative or zero,
// both of which are statements; C is the confidence as a percentage strictly
// inside (0,100), 50 by default, which is He and Litterman's own choice.
func parseView(val string) (View, error) {
	who, rest, ok := strings.Cut(strings.TrimSpace(val), ":")
	if !ok {
		return View{}, fmt.Errorf("%q is neither ID:RETURN nor ID>ID2:RETURN", val)
	}
	v := View{Confidence: 0.5}
	if asset, versus, rel := strings.Cut(who, ">"); rel {
		v.Asset, v.Versus = strings.TrimSpace(asset), strings.TrimSpace(versus)
		if v.Asset == "" || v.Versus == "" {
			return View{}, fmt.Errorf("%q leaves one side of the comparison empty", who)
		}
	} else {
		v.Asset = strings.TrimSpace(who)
	}
	if v.Asset == "" {
		return View{}, fmt.Errorf("%q names no holding", val)
	}
	ret, conf, hasConf := strings.Cut(rest, "@")
	pct, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(ret), "%"), 64)
	if err != nil || math.IsNaN(pct) || math.IsInf(pct, 0) {
		return View{}, fmt.Errorf("%q is not a percentage per year", ret)
	}
	v.Return = pct / 100
	if hasConf {
		c, err := percent(conf, 0, 100, false)
		if err != nil {
			return View{}, fmt.Errorf("confidence: %w", err)
		}
		if c >= 100 {
			return View{}, fmt.Errorf("confidence %q: a view at 100 %% is a certainty, which leaves the equilibrium no weight at all", conf)
		}
		v.Confidence = c / 100
	}
	return v, nil
}

// parseWindow reads "START..END", each end a year (2015), a full date
// (2015-12-31) or empty, and returns the calendar window it denotes (a bare
// year means the whole year: 2015 as a start is 2015-01-01, as an end
// 2015-12-31).
func parseWindow(s string) (Window, error) {
	startStr, endStr, ok := strings.Cut(strings.TrimSpace(s), "..")
	if !ok {
		return Window{}, fmt.Errorf("%q is not START..END", s)
	}
	var w Window
	var err error
	if w.Start, err = parseBound(startStr, false); err != nil {
		return Window{}, err
	}
	if w.End, err = parseBound(endStr, true); err != nil {
		return Window{}, err
	}
	if w.IsZero() {
		return Window{}, fmt.Errorf("%q leaves both ends open", s)
	}
	if !w.Start.IsZero() && !w.End.IsZero() && !w.Start.Before(w.End) {
		return Window{}, fmt.Errorf("%q starts after it ends", s)
	}
	return w, nil
}

// parseBound reads one end of a train window; end selects the last day of a
// bare year rather than its first.
func parseBound(s string, end bool) (time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}, nil
	}
	if t, err := time.Parse("2006-01-02", s); err == nil {
		return t, nil
	}
	if t, err := time.Parse("2006", s); err == nil {
		if end {
			return t.AddDate(1, 0, -1), nil
		}
		return t, nil
	}
	return time.Time{}, fmt.Errorf("%q is neither a year nor a YYYY-MM-DD date", s)
}

// Solve returns the weights optimizing spec.Objective over returns, the
// aligned simple returns of each asset (returns[i] is asset i's series; every
// slice must have the same length, at least 2), periodsPerYear of them a year:
// metrics.TradingDaysPerYear for daily returns, metrics.PeriodsPerYear of
// their dates in general. Every annualized figure, in the objective, the
// limits and the Result, is annualized at that cadence.
// Returns must be finite and greater than -1. Bounds and views keyed by
// identifier require Spec.Resolve first; an unapplied Train is an error.
// MaxSharpe returns an error if the search finds no defined ratio; zero
// volatility remains a valid result for objectives such as MinVolatility.
func Solve(returns [][]float64, periodsPerYear float64, spec Spec) (Result, error) {
	if err := validateSpec(spec, len(returns), false); err != nil {
		return Result{}, err
	}
	res, err := solvePanel(returns, periodsPerYear, spec)
	if err == nil {
		err = checkSolution(res, len(returns))
	}
	if err == nil && !spec.Limits.Any() {
		res.Feasible = true // no limit to violate
	}
	if err == nil {
		res.Sharpe = math.NaN()
		if res.Volatility > 0 {
			res.Sharpe = (res.Return - spec.RiskFree) / res.Volatility
		}
		if spec.Objective == MaxSharpe && !finite(res.Sharpe) {
			return Result{}, fmt.Errorf("max-sharpe: search found no allocation with a defined Sharpe ratio")
		}
		if spec.Objective == MaxSortino {
			buf := make([]float64, len(returns[0]))
			blend(returns, res.Weights, buf)
			res.Sortino = metrics.Sortino(buf, spec.RiskFree, periodsPerYear)
		}
		if spec.Objective == RiskParity {
			_, cov, covErr := meanCovSpec(returns, periodsPerYear, spec)
			if covErr != nil {
				return Result{}, covErr
			}
			marginal := matVec(cov, res.Weights)
			variance := dot(res.Weights, marginal)
			for i, w := range res.Weights {
				budget := 1 / float64(len(res.Weights))
				if len(spec.RiskBudgets) > 0 {
					budget = spec.RiskBudgets[i]
				}
				share := w * marginal[i] / variance
				if !(variance > 0) || !finite(share) || math.Abs(share-budget) > 1e-4 {
					res.Feasible = false
					res.FeasibilityReason = "risk-parity search did not achieve the requested Euler risk shares (absolute tolerance 1e-4)"
					break
				}
			}
			lo, hi := spec.box(len(returns))
			for i, w := range res.Weights {
				if w < lo[i]-1e-7 || w > hi[i]+1e-7 {
					res.Feasible = false
					res.FeasibilityReason = "risk-parity retains its risk-budget allocation, which violates requested weight bounds"
					break
				}
			}
		}
		if !res.Feasible && res.FeasibilityReason == "" {
			res.FeasibilityReason = "the heuristic did not find weights satisfying every portfolio limit"
		}
		err = checkSolution(res, len(returns))
	}
	return res, err
}

// solvePanel is Solve before the Feasible convention: every successful
// unconstrained solve is feasible, which only the constrained path measures.
func solvePanel(returns [][]float64, periodsPerYear float64, spec Spec) (Result, error) {
	if err := checkPanel(returns, periodsPerYear); err != nil {
		return Result{}, err
	}
	// The one-asset shortcuts answer weight 1 before any cap is read: a
	// max-weight below 1/n is infeasible however few the assets.
	if n := len(returns); spec.Objective != RiskParity && spec.MaxWeight > 0 && spec.MaxWeight < 1 && float64(n)*spec.MaxWeight < 1-1e-9 {
		return Result{}, fmt.Errorf("max-weight too low: %d assets cannot sum to 100%% under a %.0f%% cap", n, spec.MaxWeight*100)
	}
	// Black-Litterman derives its own expected returns before optimizing,
	// and chooses between the two paths below itself.
	if spec.Objective == BlackLitterman {
		return solveBlackLitterman(returns, periodsPerYear, spec)
	}
	// Bounds and limits route every objective through the one penalized
	// path search; without them the closed forms answer exactly as before.
	if spec.Objective != RiskParity && (spec.Bounded() || spec.Limits.Any() || spec.Objective == MaxReturn) {
		return solveConstrained(returns, periodsPerYear, spec, nil)
	}
	switch spec.Objective {
	case MaxSortino, ReturnToDrawdown, MinUlcer, MaxWorst5y:
		return solveSeries(returns, periodsPerYear, spec)
	}
	mu, cov, err := meanCovSpec(returns, periodsPerYear, spec)
	if err != nil {
		return Result{}, err
	}
	return solve(mu, cov, spec)
}

// checkPanel refuses returns the solvers cannot read: no asset, fewer than two
// observations, ragged series, or a cadence that is not a positive count.
func checkPanel(returns [][]float64, periodsPerYear float64) error {
	n := len(returns)
	if n == 0 {
		return fmt.Errorf("no assets to optimize")
	}
	t := len(returns[0])
	if t < 2 {
		return fmt.Errorf("need at least 2 observations, got %d", t)
	}
	for i, r := range returns {
		if len(r) != t {
			return fmt.Errorf("asset %d has %d observations, expected %d", i, len(r), t)
		}
		for j, x := range r {
			if !finite(x) || x <= -1 {
				return fmt.Errorf("asset %d observation %d: return must be finite and greater than -1, got %v", i, j, x)
			}
		}
	}
	if !(periodsPerYear > 0) || math.IsInf(periodsPerYear, 1) {
		return fmt.Errorf("periods per year must be a positive count, got %v", periodsPerYear)
	}
	// Guard arithmetic overflow before it reaches a projection or search.
	mu, cov := meanCov(returns, periodsPerYear)
	for i := range mu {
		if !finite(mu[i]) {
			return fmt.Errorf("asset %d: annualized mean overflows", i)
		}
		for _, v := range cov[i] {
			if !finite(v) {
				return fmt.Errorf("asset %d: annualized covariance overflows", i)
			}
		}
	}
	return nil
}

// blend writes the weighted returns of the portfolio into out (len equal
// to each asset's return series).
func blend(returns [][]float64, w, out []float64) {
	for k := range out {
		s := 0.0
		for i := range w {
			s += w[i] * returns[i][k]
		}
		out[k] = s
	}
}

// maximizeSimplex maximizes score over the capped simplex by multi-start
// projected descent with a numerical gradient. score reports the value to
// maximize and whether it is defined; undefined points get a large penalty so
// the search steers away from them. It is the shared engine for the objectives
// that are non-convex and non-smooth (Sortino, return-to-drawdown, CWARP),
// mirroring maxSharpe's multi-start pattern.
func maximizeSimplex(n int, maxW float64, score func([]float64) (float64, bool)) []float64 {
	neg := func(w []float64) float64 {
		if v, ok := score(w); ok {
			return -v
		}
		return 1e6
	}
	if n == 1 {
		return []float64{1}
	}
	// Forward-difference gradient: projected descent only needs a descent
	// direction, and the projection restores the simplex after each step.
	grad := func(w []float64) []float64 {
		const h = 1e-5
		base := neg(w)
		g := make([]float64, n)
		for i := range w {
			wp := append([]float64(nil), w...)
			wp[i] += h
			g[i] = (neg(wp) - base) / h
		}
		return g
	}
	starts := [][]float64{equalStart(n, maxW)}
	for i := 0; i < n; i++ {
		s := make([]float64, n)
		s[i] = 1
		starts = append(starts, projectCappedSimplex(s, maxW))
	}
	var best []float64
	bestVal := math.Inf(1)
	for _, s := range starts {
		w := minimizeSimplex(neg, grad, maxW, s)
		if v := neg(w); v < bestVal {
			bestVal, best = v, w
		}
	}
	return best
}

// meanCovSpec returns meanCov when no shrinkage is requested (preserving the
// exact historical sample covariance), or applies metrics.ShrinkageCovariance /
// metrics.LedoitWolfCovariance and annualizes by periodsPerYear.
func meanCovSpec(returns [][]float64, periodsPerYear float64, spec Spec) ([]float64, [][]float64, error) {
	if spec.Shrinkage == 0 && !spec.LedoitWolf {
		mu, cov := meanCov(returns, periodsPerYear)
		return mu, cov, nil
	}
	mu := make([]float64, len(returns))
	for i, r := range returns {
		mu[i] = metrics.Mean(r) * periodsPerYear
	}
	var (
		cov [][]float64
		err error
	)
	if spec.LedoitWolf {
		cov, _, err = metrics.LedoitWolfCovariance(returns)
	} else {
		cov, err = metrics.ShrinkageCovariance(returns, spec.Shrinkage)
	}
	if err != nil {
		return nil, nil, err
	}
	for i := range cov {
		for j := range cov[i] {
			cov[i][j] *= periodsPerYear
		}
	}
	return mu, cov, nil
}

// meanCov returns the mean vector and covariance matrix of the per-asset
// returns, annualized at periodsPerYear. Covariance uses the sample
// estimator (T−1).
func meanCov(returns [][]float64, periodsPerYear float64) (mu []float64, cov [][]float64) {
	n := len(returns)
	t := len(returns[0])
	mean := make([]float64, n)
	for i, r := range returns {
		mean[i] = metrics.Mean(r)
	}
	cov = make([][]float64, n)
	for i := range cov {
		cov[i] = make([]float64, n)
	}
	denom := float64(t - 1)
	for i := 0; i < n; i++ {
		for j := i; j < n; j++ {
			s := 0.0
			for k := 0; k < t; k++ {
				s += (returns[i][k] - mean[i]) * (returns[j][k] - mean[j])
			}
			c := s / denom * periodsPerYear
			cov[i][j], cov[j][i] = c, c
		}
	}
	mu = make([]float64, n)
	for i := range mean {
		mu[i] = mean[i] * periodsPerYear
	}
	return mu, cov
}

// solve runs the chosen objective over an already-annualized mean vector
// and covariance matrix.
func solve(mu []float64, cov [][]float64, spec Spec) (Result, error) {
	n := len(mu)
	if spec.Objective == RiskParity {
		for i := range cov {
			if cov[i][i] <= 0 {
				return Result{}, fmt.Errorf("risk-parity: asset %d has no variance", i)
			}
		}
	}
	if n == 1 {
		return stats([]float64{1}, mu, cov), nil
	}
	maxW := spec.MaxWeight
	if maxW <= 0 || maxW > 1 {
		maxW = 1
	}

	var w []float64
	switch spec.Objective {
	case MinVolatility:
		if float64(n)*maxW < 1-1e-9 {
			return Result{}, fmt.Errorf("max-weight too low: %d assets cannot sum to 100%% under a %.0f%% cap", n, maxW*100)
		}
		// Normalize the objective, not the reported covariance. Absolute
		// descent tolerances must not make small returns look like convergence.
		varianceScale := 0.0
		for i := range cov {
			varianceScale = math.Max(varianceScale, cov[i][i])
		}
		if varianceScale == 0 {
			varianceScale = 1
		}
		w = minimizeSimplex(
			func(x []float64) float64 { return quad(cov, x) / varianceScale },
			func(x []float64) []float64 { return scale(matVec(cov, x), 2/varianceScale) },
			maxW, equalStart(n, maxW))
	case MaxSharpe:
		if float64(n)*maxW < 1-1e-9 {
			return Result{}, fmt.Errorf("max-weight too low: %d assets cannot sum to 100%% under a %.0f%% cap", n, maxW*100)
		}
		excess := append([]float64(nil), mu...)
		for i := range excess {
			excess[i] -= spec.RiskFree
		}
		w = maxSharpe(excess, cov, maxW)
		if len(w) == 0 {
			return Result{}, fmt.Errorf("max-sharpe: search found no allocation with a defined Sharpe ratio")
		}
	case RiskParity:
		w = riskParity(cov, spec.RiskBudgets)
	default:
		return Result{}, fmt.Errorf("unknown objective %q", spec.Objective)
	}
	return stats(w, mu, cov), nil
}

// maxSharpe maximizes the Sharpe ratio (risk-free 0) over the capped
// simplex. The ratio is not concave in the weights, so several deterministic
// starting points are tried and the best feasible Sharpe is kept. One of them
// solves the convex uncapped tangency problem (tangencyQP) numerically.
// It supplies a useful seed, not a certificate of numerical optimality.
func maxSharpe(mu []float64, cov [][]float64, maxW float64) []float64 {
	n := len(mu)
	neg := func(x []float64) float64 {
		v := quad(cov, x)
		if v <= 0 {
			return math.Inf(1)
		}
		return -dot(mu, x) / math.Sqrt(v)
	}
	grad := func(x []float64) []float64 {
		q := quad(cov, x)
		if q <= 0 {
			return make([]float64, n)
		}
		sx := matVec(cov, x)
		num := dot(mu, x)
		g := make([]float64, n)
		inv := 1 / math.Sqrt(q)
		for i := range g {
			g[i] = -(inv * (mu[i] - num/q*sx[i]))
		}
		return g
	}

	starts := [][]float64{equalStart(n, maxW)}
	// Each single asset (clamped to the cap, remainder spread evenly).
	for i := 0; i < n; i++ {
		s := make([]float64, n)
		s[i] = 1
		starts = append(starts, projectCappedSimplex(s, maxW))
	}
	// Inverse-variance start, a decent guess for the tangency portfolio.
	iv := make([]float64, n)
	for i := range iv {
		if cov[i][i] > 0 {
			iv[i] = 1 / cov[i][i]
		}
	}
	if sum := dot(iv, equalStart(n, 1)); finite(sum) && sum > 0 {
		iv = normalize(iv)
		starts = append(starts, projectCappedSimplex(iv, maxW))
	}
	// A numerical solution of the uncapped tangency problem.
	if qp, ok := tangencyQP(mu, cov); ok {
		starts = append(starts, projectCappedSimplex(qp, maxW))
	}

	var best []float64
	bestVal := math.Inf(1)
	for _, s := range starts {
		w := minimizeSimplex(neg, grad, maxW, s)
		if v := neg(w); v < bestVal {
			bestVal, best = v, w
		}
	}
	return best
}

// tangencyQP approximates the long-only tangency portfolio (risk-free 0),
// reporting ok=false when no asset has a positive mean, which leaves the
// transformation below without a feasible point.
//
// Maximizing muᵀw/√(wᵀΣw) over the simplex is not a concave program, but
// Schaible's transformation makes it one: substituting y = w/(muᵀw) turns it
// into
//
//	minimize yᵀΣy   subject to   muᵀy = 1, y ≥ 0
//
// which is convex (Σ is positive semi-definite over a polyhedron).
// w = y/Σyᵢ maps the numerical solution back. The finite iteration budget and
// stopping tolerances do not certify convergence. See Cornuejols & Tutuncu, "Optimization Methods in
// Finance", chapter 8.
func tangencyQP(mu []float64, cov [][]float64) ([]float64, bool) {
	best := math.Inf(-1)
	for _, m := range mu {
		best = math.Max(best, m)
	}
	if best <= 0 {
		return nil, false // muᵀy = 1 unreachable with y ≥ 0
	}
	y := projectedGradient(
		func(y []float64) float64 { return quad(cov, y) },
		func(y []float64) []float64 { return scale(matVec(cov, y), 2) },
		func(y []float64) []float64 { return projectMuPlane(y, mu) },
		projectMuPlane(equalStart(len(mu), 1), mu))
	sum := 0.0
	for _, v := range y {
		sum += v
	}
	if sum <= 0 || math.IsNaN(sum) || math.IsInf(sum, 0) {
		return nil, false
	}
	w := make([]float64, len(y))
	for i, v := range y {
		w[i] = v / sum
	}
	return w, true
}

// projectMuPlane returns the Euclidean projection of v onto
// {y : muᵀy = 1, y ≥ 0}, which is yᵢ = max(vᵢ + λ·muᵢ, 0) for the λ solving
// muᵀy = 1. That sum is non-decreasing in λ (its slope is the sum of the
// muᵢ² still off the floor), so a bisection finds λ. The caller must have
// checked that some muᵢ is positive, otherwise no feasible point exists.
func projectMuPlane(v, mu []float64) []float64 {
	at := func(lam float64) []float64 {
		y := make([]float64, len(v))
		for i := range v {
			y[i] = math.Max(v[i]+lam*mu[i], 0)
		}
		return y
	}
	sum := func(lam float64) float64 { return dot(mu, at(lam)) }
	lo, hi := -1.0, 1.0
	for sum(lo) > 1 {
		lo *= 2
	}
	for sum(hi) < 1 {
		hi *= 2
	}
	for i := 0; i < 200; i++ {
		mid := (lo + hi) / 2
		if sum(mid) < 1 {
			lo = mid
		} else {
			hi = mid
		}
	}
	return at((lo + hi) / 2)
}

// riskParity minimizes the convex risk-budgeting objective
// 0.5*x'Cov*x - sum(b_i*log(x_i)) over positive x, then normalizes to 1.
// At the optimum x_i*(Cov*x)_i = b_i; normalization preserves risk shares.
// Nil budgets retain equal risk contributions.
func riskParity(cov [][]float64, budgets []float64) []float64 {
	n := len(cov)
	if len(budgets) == 0 {
		budgets = make([]float64, n)
		for i := range budgets {
			budgets[i] = 1 / float64(n)
		}
	}
	f := func(x []float64) float64 {
		v := 0.5 * quad(cov, x)
		for i, xi := range x {
			v -= budgets[i] * math.Log(xi)
		}
		return v
	}
	grad := func(x []float64) []float64 {
		sx := matVec(cov, x)
		g := make([]float64, n)
		for i := range g {
			g[i] = sx[i] - budgets[i]/x[i]
		}
		return g
	}
	// Inverse-volatility start, projected onto the positive orthant.
	x := make([]float64, n)
	for i := range x {
		if cov[i][i] > 0 {
			x[i] = 1 / math.Sqrt(cov[i][i])
		} else {
			x[i] = 1
		}
	}
	x = minimizeOrthant(f, grad, x)
	return normalize(x)
}

// minimizeSimplex minimizes f (gradient grad) over the capped simplex by
// projected gradient descent with backtracking line search.
func minimizeSimplex(f func([]float64) float64, grad func([]float64) []float64, maxW float64, x0 []float64) []float64 {
	project := func(x []float64) []float64 { return projectCappedSimplex(x, maxW) }
	return projectedGradient(f, grad, project, project(x0))
}

// minimizeOrthant minimizes f (gradient grad) over the positive orthant.
func minimizeOrthant(f func([]float64) float64, grad func([]float64) []float64, x0 []float64) []float64 {
	const eps = 1e-12
	project := func(x []float64) []float64 {
		y := make([]float64, len(x))
		for i, v := range x {
			y[i] = math.Max(v, eps)
		}
		return y
	}
	return projectedGradient(f, grad, project, project(x0))
}

// projectedGradient runs projected gradient descent: at each step it moves
// against the gradient, projects back onto the feasible set, and shrinks
// the step until the objective decreases. It stops when the iterate barely
// moves or the step vanishes.
func projectedGradient(f func([]float64) float64, grad func([]float64) []float64, project func([]float64) []float64, x []float64) []float64 {
	const (
		maxIters = 5000
		tol      = 1e-12
	)
	fx := f(x)
	step := 1.0
	for iter := 0; iter < maxIters; iter++ {
		g := grad(x)
		moved := false
		for bt := 0; bt < 60; bt++ {
			y := project(axpy(x, -step, g))
			if fy := f(y); fy < fx-1e-15 {
				d := dist2(x, y)
				x, fx = y, fy
				step *= 1.3
				moved = true
				if d < tol {
					return x
				}
				break
			}
			step *= 0.5
		}
		if !moved {
			return x // no feasible decrease: converged
		}
	}
	return x
}

// projectCappedSimplex returns the Euclidean projection of v onto
// {w : Σwᵢ = 1, 0 ≤ wᵢ ≤ cap}. It solves Σ clamp(vᵢ−λ, 0, cap) = 1 for the
// threshold λ by bisection (the sum is monotonically non-increasing in λ).
func projectCappedSimplex(v []float64, maxW float64) []float64 {
	for _, x := range v {
		if !finite(x) {
			return make([]float64, len(v))
		}
	}
	sumClamp := func(lam float64) float64 {
		s := 0.0
		for _, x := range v {
			s += clamp(x-lam, 0, maxW)
		}
		return s
	}
	lo, hi := -1.0, 1.0
	for sumClamp(lo) < 1 {
		lo *= 2
		if !finite(lo) {
			return make([]float64, len(v))
		}
	}
	for sumClamp(hi) > 1 {
		hi *= 2
		if !finite(hi) {
			return make([]float64, len(v))
		}
	}
	for i := 0; i < 100; i++ {
		mid := (lo + hi) / 2
		if sumClamp(mid) > 1 {
			lo = mid
		} else {
			hi = mid
		}
	}
	lam := (lo + hi) / 2
	w := make([]float64, len(v))
	for i, x := range v {
		w[i] = clamp(x-lam, 0, maxW)
	}
	return w
}

// stats packages weights with their return, volatility and Sharpe under the
// mean vector mu. For most objectives that is the SAMPLE mean, so the figures
// are in-sample descriptions of the optimization window; for BlackLitterman
// it is the posterior mean, so they are the EXPECTED figures the views imply,
// which is the point of that objective.
func stats(w, mu []float64, cov [][]float64) Result {
	r := Result{Weights: w, Return: dot(mu, w), Sharpe: math.NaN()}
	if v := quad(cov, w); v > 0 {
		r.Volatility = math.Sqrt(v)
		r.Sharpe = r.Return / r.Volatility
	}
	return r
}

func equalStart(n int, maxW float64) []float64 {
	x := make([]float64, n)
	for i := range x {
		x[i] = 1.0 / float64(n)
	}
	return projectCappedSimplex(x, maxW)
}

func normalize(x []float64) []float64 {
	s := 0.0
	for _, v := range x {
		s += v
	}
	out := make([]float64, len(x))
	for i, v := range x {
		out[i] = v / s
	}
	return out
}

func matVec(m [][]float64, x []float64) []float64 {
	y := make([]float64, len(m))
	for i := range m {
		s := 0.0
		for j, v := range x {
			s += m[i][j] * v
		}
		y[i] = s
	}
	return y
}

func quad(m [][]float64, x []float64) float64 { return dot(x, matVec(m, x)) }

func dot(a, b []float64) float64 {
	s := 0.0
	for i := range a {
		s += a[i] * b[i]
	}
	return s
}

func scale(x []float64, c float64) []float64 {
	y := make([]float64, len(x))
	for i, v := range x {
		y[i] = c * v
	}
	return y
}

// axpy returns x + a·g.
func axpy(x []float64, a float64, g []float64) []float64 {
	y := make([]float64, len(x))
	for i := range x {
		y[i] = x[i] + a*g[i]
	}
	return y
}

func dist2(a, b []float64) float64 {
	s := 0.0
	for i := range a {
		d := a[i] - b[i]
		s += d * d
	}
	return s
}

func clamp(x, lo, hi float64) float64 {
	if x < lo {
		return lo
	}
	if x > hi {
		return hi
	}
	return x
}
