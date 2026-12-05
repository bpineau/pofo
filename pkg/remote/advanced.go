package remote

import (
	"context"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/bpineau/pofo/pkg/analyze"
	"github.com/bpineau/pofo/pkg/marketdata"
	"github.com/bpineau/pofo/pkg/optimize"
	"github.com/bpineau/pofo/pkg/portfolio"
	"github.com/bpineau/pofo/pkg/suggest"
)

// PairInput compares a candidate series A against a reference series B.
type PairInput struct {
	A          string  `json:"a"`                     // Candidate asset or bundled reference identifier.
	B          string  `json:"b"`                     // Reference asset or bundled reference identifier.
	Currency   *string `json:"currency,omitempty"`    // Evaluation currency; omitted defaults to EUR.
	From       string  `json:"from,omitempty"`        // Inclusive UTC start date, YYYY-MM-DD.
	To         string  `json:"to,omitempty"`          // Inclusive UTC end date, YYYY-MM-DD.
	History    *string `json:"history,omitempty"`     // observed (default) or extended.
	DataPolicy *string `json:"data_policy,omitempty"` // cached_or_fetch (default) or cache_only.
	LeadLag    bool    `json:"lead_lag,omitempty"`    // Forgive a one-session closing-time offset when ranking daily divergences.
}

// PairBlock summarizes paired return agreement at one cadence.
type PairBlock struct {
	Observations     int    `json:"observations"`       // Number of shared return periods.
	Correlation      Number `json:"correlation"`        // Pearson correlation of paired returns.
	TrackingErrorPct Number `json:"tracking_error_pct"` // Annualized tracking error in percent.
	TrackingDiffPct  Number `json:"tracking_diff_pct"`  // Annualized mean return difference (A - B) in percent.
	Beta             Number `json:"beta"`               // Regression slope of A on B.
	AlphaPct         Number `json:"alpha_pct"`          // Annualized intercept in percent.
}

// PairData is the compact result of compare_pair.
type PairData struct {
	A           Provenance `json:"a"`                 // Candidate provenance.
	B           Provenance `json:"b"`                 // Reference provenance.
	Window      Window     `json:"window"`            // Common overlap window.
	SpanYears   float64    `json:"span_years"`        // Overlap duration in 365.25-day years.
	Shared      int        `json:"shared_dates"`      // Dates both series quote in the window.
	OnlyA       int        `json:"only_a_dates"`      // Dates quoted only by A.
	OnlyB       int        `json:"only_b_dates"`      // Dates quoted only by B.
	CAGRGapPct  Number     `json:"cagr_gap_pct"`      // A CAGR minus B CAGR, percentage points per year.
	GapSEPct    Number     `json:"gap_se_pct"`        // Standard error of the annual gap, percentage points per year.
	LevelGapPct Number     `json:"level_gap_pct"`     // Cumulative relative level gap over the window, percent.
	Daily       *PairBlock `json:"daily,omitempty"`   // Daily agreement block when both series are finer than monthly.
	Monthly     *PairBlock `json:"monthly,omitempty"` // Monthly agreement block when at least 3 shared months exist.
}

// OptimizeInput optimizes weights over 2-20 holdings using pkg/optimize.
type OptimizeInput struct {
	Holdings           []Holding `json:"holdings"`                        // Two through twenty holdings (weights are baseline / BL prior, summing to 100).
	Objective          string    `json:"objective"`                       // max-sharpe, min-volatility, max-return, risk-parity, max-sortino, return-to-drawdown, min-ulcer, max-worst-5y, black-litterman.
	MaxWeightPct       *float64  `json:"max_weight_pct,omitempty"`        // Per-asset weight cap in percent (0-100].
	MinWeightPct       *float64  `json:"min_weight_pct,omitempty"`        // Per-asset weight floor in percent [0-100).
	MaxVolPct          *float64  `json:"max_vol_pct,omitempty"`           // Annualized volatility cap in percent.
	MinReturnPct       *float64  `json:"min_return_pct,omitempty"`        // Annualized CAGR floor in percent.
	MaxDrawdownPct     *float64  `json:"max_drawdown_pct,omitempty"`      // Deepest tolerable drawdown in percent (negative, e.g. -20 for -20%).
	RiskFreePct        *float64  `json:"risk_free_pct,omitempty"`         // Annual arithmetic risk-free rate in percent for max-sharpe / max-sortino.
	LedoitWolf         bool      `json:"ledoit_wolf,omitempty"`           // Use analytical Ledoit-Wolf shrinkage covariance.
	Frequency          *string   `json:"frequency,omitempty"`             // Panel return frequency: monthly (default) or daily.
	TrainEnd           string    `json:"train_end,omitempty"`             // Optional YYYY-MM-DD date splitting training (<=) and out-of-sample (>).
	FrontierVolCapsPct []float64 `json:"frontier_vol_caps_pct,omitempty"` // Optional annualized volatility caps (percent, max 12) for max-return frontier.
	Currency           *string   `json:"currency,omitempty"`              // Evaluation currency; omitted defaults to EUR.
	From               string    `json:"from,omitempty"`                  // Inclusive UTC start date, YYYY-MM-DD.
	To                 string    `json:"to,omitempty"`                    // Inclusive UTC end date, YYYY-MM-DD.
	History            *string   `json:"history,omitempty"`               // observed (default) or extended.
	DataPolicy         *string   `json:"data_policy,omitempty"`           // cached_or_fetch (default) or cache_only.
}

// OptimizePerf summarizes realized path statistics for one allocation in percent.
type OptimizePerf struct {
	CAGRPct        Number `json:"cagr_pct"`         // Annualized geometric return in percent.
	VolatilityPct  Number `json:"volatility_pct"`   // Annualized volatility in percent.
	MaxDrawdownPct Number `json:"max_drawdown_pct"` // Deepest peak-to-trough loss in percent (negative).
	Sharpe         Number `json:"sharpe"`           // Annualized Sharpe ratio.
}

// FrontierItem is one candidate point along an efficient frontier grid.
type FrontierItem struct {
	MaxVolPct         float64      `json:"max_vol_pct"`                  // Requested annualized volatility cap in percent.
	Feasible          bool         `json:"feasible"`                     // Whether the solver satisfied every constraint.
	FeasibilityReason string       `json:"feasibility_reason,omitempty"` // Reason when infeasible.
	Weights           []Holding    `json:"weights"`                      // Fitted allocation in percent.
	Measured          OptimizePerf `json:"measured"`                     // Realized path performance on the fitted window.
}

// OptimizeData is the compact result of optimize_portfolio.
type OptimizeData struct {
	Objective         string         `json:"objective"`                    // Optimization objective solved.
	Frequency         string         `json:"frequency"`                    // Panel cadence used (monthly or daily).
	Feasible          bool           `json:"feasible"`                     // Whether the solver met every requested limit.
	FeasibilityReason string         `json:"feasibility_reason,omitempty"` // Explanation when feasible is false.
	Weights           []Holding      `json:"weights"`                      // Optimized weights in percent.
	Written           []Holding      `json:"written"`                      // Input baseline weights in percent.
	TrainWindow       Window         `json:"train_window"`                 // Training window actually fitted.
	TestWindow        *Window        `json:"test_window,omitempty"`        // Held-out evaluation window when train_end was set.
	WrittenPerf       OptimizePerf   `json:"written_performance"`          // Baseline performance on the full panel.
	InSample          OptimizePerf   `json:"in_sample"`                    // Fitted weights measured on the training window.
	OutOfSample       *OptimizePerf  `json:"out_of_sample,omitempty"`      // Fitted weights measured on the held-out test window.
	Frontier          []FrontierItem `json:"frontier,omitempty"`           // Candidate frontier points when frontier_vol_caps_pct was supplied.
	Provenance        []Provenance   `json:"provenance"`                   // Series provenance per holding.
}

// SuggestInput screens a portfolio for regime/factor gaps, redundancies, and
// advisable catalog additions.
type SuggestInput struct {
	Holdings       []Holding `json:"holdings"`                  // One through twenty holdings summing to 100%.
	Framework      *string   `json:"framework,omitempty"`       // regime (default) or factor.
	MaxSuggestions *int      `json:"max_suggestions,omitempty"` // Maximum ranked suggestions, 1 through 10 (default 5).
	Currency       *string   `json:"currency,omitempty"`        // Evaluation currency; omitted defaults to EUR.
	From           string    `json:"from,omitempty"`            // Inclusive UTC start date, YYYY-MM-DD.
	To             string    `json:"to,omitempty"`              // Inclusive UTC end date, YYYY-MM-DD.
	History        *string   `json:"history,omitempty"`         // observed (default) or extended.
	DataPolicy     *string   `json:"data_policy,omitempty"`     // cached_or_fetch (default) or cache_only.
}

// RedundancyGroup lists holdings with high pairwise return correlation.
type RedundancyGroup struct {
	IDs            []string `json:"ids"`             // Redundant holding identifiers.
	MinCorrelation Number   `json:"min_correlation"` // Weakest pairwise return correlation inside the group.
	CombinedPct    float64  `json:"combined_pct"`    // Combined weight in percent.
}

// SuggestionItem is one catalog candidate filling coverage gaps.
type SuggestionItem struct {
	ID             string   `json:"id"`                        // Canonical catalog ID.
	Name           string   `json:"name"`                      // Asset name.
	AssetClass     string   `json:"asset_class"`               // Catalog asset class.
	Fills          []string `json:"fills"`                     // Gap categories covered by this candidate.
	WeightPct      *float64 `json:"weight_pct,omitempty"`      // Walk-forward suggested weight in percent when return history was scored.
	Correlation    *Number  `json:"correlation,omitempty"`     // Correlation to the held portfolio when scored.
	MedSharpeGain  *Number  `json:"med_sharpe_gain,omitempty"` // Median out-of-sample Sharpe improvement when scored.
	SharpeWinRatio string   `json:"sharpe_wins,omitempty"`     // Walk-forward windows where Sharpe improved (e.g. "4/5").
}

// SuggestData is the compact result of suggest_portfolio.
type SuggestData struct {
	Framework       string             `json:"framework"`        // regime or factor.
	CoveragePct     map[string]float64 `json:"coverage_pct"`     // Effective coverage per category in percent.
	UnclassifiedPct float64            `json:"unclassified_pct"` // Weight of holdings missing from the catalog, percent.
	Gaps            []string           `json:"gaps"`             // Categories below coverage threshold.
	Redundancies    []RedundancyGroup  `json:"redundancies"`     // Highly correlated holding pairs.
	Suggestions     []SuggestionItem   `json:"suggestions"`      // Ranked advisable catalog candidates.
}

func (s *Service) comparePair(ctx context.Context, in PairInput, r *Result) (PairData, error) {
	var out PairData
	ai := AnalysisInput{Currency: in.Currency, From: in.From, To: in.To, History: in.History, DataPolicy: in.DataPolicy}
	opt, err := analysisOptions(ai, []string{"pair"}, []string{"pair"}, r)
	if err != nil {
		return out, err
	}
	if err := checkIDs([]string{in.A}, in.History, "a"); err != nil {
		return out, err
	}
	if err := checkIDs([]string{in.B}, in.History, "b"); err != nil {
		return out, err
	}
	if nonInvestment(in.A) || nonInvestment(in.B) {
		return out, invalid("a/b", "Rate and inflation levels cannot be compared as total-return price series.")
	}
	ctx = analysisContext(ctx, ai)
	g := s.source()
	src, err := loaded(ctx, g, []string{in.A, in.B}, opt, r)
	if err != nil {
		return out, err
	}
	sa, sb := src[in.A], src[in.B]
	st, err := analyze.Pair(sa, sb, analyze.PairOptions{LeadLag: in.LeadLag})
	if err != nil {
		return out, &Error{Code: "no_common_period", Message: err.Error()}
	}
	warnings(r, st.Warnings, "pair")
	r.Meta.EffectiveWindow = &Window{date(st.Start), date(st.End)}
	r.Meta.Assumptions = AnalysisAssumptions{ReturnBasis: "nominal"}
	block := func(b *analyze.PairReturns) *PairBlock {
		if b == nil {
			return nil
		}
		return &PairBlock{
			Observations:     b.Periods,
			Correlation:      Number(b.Corr),
			TrackingErrorPct: Number(100 * b.TrackingError),
			TrackingDiffPct:  Number(100 * b.Difference),
			Beta:             Number(b.Beta),
			AlphaPct:         Number(100 * b.Alpha),
		}
	}
	return PairData{
		A:           provenance(sa),
		B:           provenance(sb),
		Window:      Window{date(st.Start), date(st.End)},
		SpanYears:   st.SpanYears,
		Shared:      st.Shared,
		OnlyA:       st.OnlyA,
		OnlyB:       st.OnlyB,
		CAGRGapPct:  Number(100 * st.CAGRGap),
		GapSEPct:    Number(100 * st.GapSE),
		LevelGapPct: Number(100 * st.LevelGap),
		Daily:       block(st.Daily),
		Monthly:     block(st.Monthly),
	}, nil
}

var allowedObjectives = []string{
	string(optimize.MaxSharpe),
	string(optimize.MinVolatility),
	string(optimize.MaxReturn),
	string(optimize.RiskParity),
	string(optimize.MaxSortino),
	string(optimize.ReturnToDrawdown),
	string(optimize.MinUlcer),
	string(optimize.MaxWorst5y),
	string(optimize.BlackLitterman),
}

func (s *Service) optimizePortfolio(ctx context.Context, in OptimizeInput, r *Result) (OptimizeData, error) {
	var out OptimizeData
	ai := AnalysisInput{Currency: in.Currency, From: in.From, To: in.To, History: in.History, DataPolicy: in.DataPolicy, RiskFreePct: in.RiskFreePct}
	opt, err := analysisOptions(ai, []string{"optimize"}, []string{"optimize"}, r)
	if err != nil {
		return out, err
	}
	if len(in.Holdings) < 2 || len(in.Holdings) > 20 {
		return out, invalid("holdings", "Supply two through twenty holdings to optimize.")
	}
	if err := validateHoldings(in.Holdings, "holdings", in.History); err != nil {
		return out, err
	}
	if !slices.Contains(allowedObjectives, in.Objective) {
		return out, invalid("objective", "Unsupported objective; valid values: "+strings.Join(allowedObjectives, ", ")+".")
	}
	freqName := def(in.Frequency, "monthly", "frequency", r)
	var freq marketdata.Frequency
	switch freqName {
	case "monthly":
		freq = marketdata.Monthly
	case "daily":
		freq = marketdata.Daily
	default:
		return out, invalid("frequency", "Frequency must be monthly or daily.")
	}
	sp := optimize.Spec{
		Objective:  optimize.Objective(in.Objective),
		LedoitWolf: in.LedoitWolf,
		RiskFree:   opt.RiskFree,
	}
	if in.MaxWeightPct != nil {
		sp.MaxWeight = *in.MaxWeightPct / 100
	}
	if in.MinWeightPct != nil {
		sp.MinWeight = *in.MinWeightPct / 100
	}
	if in.MaxVolPct != nil {
		sp.Limits.MaxVolatility = *in.MaxVolPct / 100
	}
	if in.MinReturnPct != nil {
		sp.Limits.MinReturn = *in.MinReturnPct / 100
	}
	if in.MaxDrawdownPct != nil {
		if math.IsNaN(*in.MaxDrawdownPct) || math.IsInf(*in.MaxDrawdownPct, 0) || *in.MaxDrawdownPct < -100 || *in.MaxDrawdownPct >= 0 {
			return out, invalid("max_drawdown_pct", "max_drawdown_pct must be negative in [-100, 0), e.g. -20 for -20%.")
		}
		sp.Limits.MaxDrawdown = *in.MaxDrawdownPct / 100
	}
	var trainEnd time.Time
	if in.TrainEnd != "" {
		t, e := time.Parse(time.DateOnly, in.TrainEnd)
		if e != nil {
			return out, invalid("train_end", "Use YYYY-MM-DD for train_end.")
		}
		trainEnd = t
	}
	var frontierCaps []float64
	if len(in.FrontierVolCapsPct) > 12 {
		return out, invalid("frontier_vol_caps_pct", "At most 12 volatility caps are allowed.")
	}
	for _, c := range in.FrontierVolCapsPct {
		if math.IsNaN(c) || math.IsInf(c, 0) || c <= 0 || c > 200 {
			return out, invalid("frontier_vol_caps_pct", "Volatility caps must be in (0, 200] percent.")
		}
		frontierCaps = append(frontierCaps, c/100)
	}

	ids := make([]string, len(in.Holdings))
	lines := make([]portfolio.Line, len(in.Holdings))
	for i, h := range in.Holdings {
		ids[i] = h.ID
		lines[i] = portfolio.Line{ID: h.ID, Weight: *h.WeightPct / 100}
	}
	spec, err := portfolio.NewSpec("optimize", lines...)
	if err != nil {
		return out, invalid("holdings", err.Error())
	}
	ctx = analysisContext(ctx, ai)
	g := s.source()
	src, err := loaded(ctx, g, ids, opt, r)
	if err != nil {
		return out, err
	}
	st, err := analyze.OptimizePortfolio(ctx, src, spec, analyze.OptimizeOptions{
		Optimize:     sp,
		Frequency:    freq,
		TrainEnd:     trainEnd,
		FrontierCaps: frontierCaps,
		Currency:     opt.Currency,
		Sim:          opt.Sim,
		From:         opt.From,
		To:           opt.To,
		ExactOnly:    true,
	})
	if err != nil {
		return out, invalid("optimize", err.Error())
	}
	warnings(r, st.Warnings, "optimize")
	r.Meta.EffectiveWindow = &Window{date(st.Panel.Starts[0]), date(st.Panel.Ends[st.Panel.Len()-1])}
	rfPct := 0.0
	if in.RiskFreePct != nil {
		rfPct = *in.RiskFreePct
	}
	r.Meta.Assumptions = AnalysisAssumptions{ReturnBasis: "nominal", RiskFreePct: rfPct, CorrelationFrequency: freqName}

	perf := func(p optimize.Performance) OptimizePerf {
		return OptimizePerf{
			CAGRPct:        Number(100 * p.CAGR),
			VolatilityPct:  Number(100 * p.Volatility),
			MaxDrawdownPct: Number(100 * p.MaxDrawdown),
			Sharpe:         Number(p.Sharpe),
		}
	}
	toHoldings := func(ws []float64) []Holding {
		res := make([]Holding, len(in.Holdings))
		for i, h := range in.Holdings {
			res[i] = Holding{ID: canonical(h.ID), WeightPct: ptr(ws[i] * 100)}
		}
		return res
	}
	provs := make([]Provenance, len(in.Holdings))
	for i, h := range in.Holdings {
		provs[i] = provenance(src[h.ID])
	}
	out = OptimizeData{
		Objective:         in.Objective,
		Frequency:         freqName,
		Feasible:          st.Fit.Feasible,
		FeasibilityReason: st.Fit.FeasibilityReason,
		Weights:           toHoldings(st.Fit.Weights),
		Written:           toHoldings(st.Written),
		TrainWindow:       Window{date(st.TrainStart), date(st.TrainEnd)},
		WrittenPerf:       perf(st.WrittenPerf),
		InSample:          perf(st.InSample),
		Provenance:        provs,
	}
	if st.OutOfSample != nil {
		p := perf(*st.OutOfSample)
		out.OutOfSample = &p
		out.TestWindow = &Window{date(st.TestStart), date(st.TestEnd)}
	}
	for _, fp := range st.Frontier {
		out.Frontier = append(out.Frontier, FrontierItem{
			MaxVolPct:         fp.MaxVolatility * 100,
			Feasible:          fp.Result.Feasible,
			FeasibilityReason: fp.Result.FeasibilityReason,
			Weights:           toHoldings(fp.Result.Weights),
			Measured:          perf(fp.Measured),
		})
	}
	return out, nil
}

func (s *Service) suggestPortfolio(ctx context.Context, in SuggestInput, r *Result) (SuggestData, error) {
	var out SuggestData
	ai := AnalysisInput{Currency: in.Currency, From: in.From, To: in.To, History: in.History, DataPolicy: in.DataPolicy}
	opt, err := analysisOptions(ai, []string{"suggest"}, []string{"suggest"}, r)
	if err != nil {
		return out, err
	}
	if err := validateHoldings(in.Holdings, "holdings", in.History); err != nil {
		return out, err
	}
	fwName := def(in.Framework, "regime", "framework", r)
	var fw suggest.Framework
	switch fwName {
	case "regime":
		fw = suggest.RegimeFramework()
	case "factor":
		fw = suggest.FactorFramework()
	default:
		return out, invalid("framework", "Framework must be regime or factor.")
	}
	maxSug := def(in.MaxSuggestions, 5, "max_suggestions", r)
	if maxSug < 1 || maxSug > 10 {
		return out, invalid("max_suggestions", "max_suggestions must be 1 through 10.")
	}

	ids := make([]string, len(in.Holdings))
	held := make([]suggest.Holding, len(in.Holdings))
	heldWeights := make([]float64, len(in.Holdings))
	heldCanonical := map[string]bool{}
	heldEquiv := map[string]bool{}
	for i, h := range in.Holdings {
		ids[i] = h.ID
		base := baseID(h.ID)
		heldCanonical[base] = true
		meta, ok := marketdata.Lookup(base)
		if ok && meta.Benchmark != "" {
			heldEquiv[meta.AssetClass+"|"+meta.Benchmark] = true
		}
		heldWeights[i] = *h.WeightPct / 100
		held[i] = suggest.Holding{
			ID:      h.ID,
			Weight:  heldWeights[i],
			Meta:    meta,
			HasMeta: ok,
		}
	}

	sopt := suggest.DefaultOptions()
	sopt.MaxSuggest = maxSug
	cov, unclassified := suggest.Coverage(held, fw)
	gapCats := suggest.Gaps(cov, fw, sopt.GapThreshold)
	gapSet := map[suggest.Category]bool{}
	for _, gcat := range gapCats {
		gapSet[gcat] = true
	}

	ctx = analysisContext(ctx, ai)
	g := s.source()
	var heldReturns [][]float64
	var heldSeries []*marketdata.Series
	if s.Source != nil {
		if src, lerr := loaded(ctx, g, ids, opt, r); lerr == nil {
			heldSeries = make([]*marketdata.Series, len(ids))
			for i, id := range ids {
				heldSeries[i] = src[id].WithSymbol(id)
			}
			if panel, perr := marketdata.NewPanel(marketdata.Monthly, heldSeries...); perr == nil && panel.Len() >= 2 {
				heldReturns = panel.R
				r.Meta.EffectiveWindow = &Window{date(panel.Starts[0]), date(panel.Ends[panel.Len()-1])}
			}
		}
	}

	// Score advisable gap-filling catalog assets that have bundled histories
	// (no network storm) against the portfolio's monthly returns; fall back to
	// structural coverage matches when no return history is available.
	var candidates []suggest.Candidate
	var structural []SuggestionItem
	for _, a := range catalog() {
		if heldCanonical[a.ID] || !suggest.Advisable(a) {
			continue
		}
		if a.Benchmark != "" && heldEquiv[a.AssetClass+"|"+a.Benchmark] {
			continue
		}
		var fills []string
		for _, c := range fw.Classify(a) {
			if gapSet[c] {
				fills = append(fills, string(c))
			}
		}
		if len(fills) == 0 {
			continue
		}
		structural = append(structural, SuggestionItem{
			ID:         a.ID,
			Name:       a.Name,
			AssetClass: a.AssetClass,
			Fills:      fills,
		})
		if len(heldSeries) == 0 {
			continue
		}
		candID := a.ID + "SIM"
		if a.Source == "index" {
			candID = a.ID
		}
		cs, berr := marketdata.Bundled(candID)
		if berr != nil {
			continue
		}
		all := append(slices.Clone(heldSeries), cs.WithSymbol(a.ID))
		panel, perr := marketdata.NewPanel(marketdata.Monthly, all...)
		if perr != nil || panel.Len() < 24 {
			continue
		}
		portRet := suggest.PortfolioReturns(heldWeights, panel.R[:len(heldSeries)])
		candRet := panel.R[len(heldSeries)]
		candidates = append(candidates, suggest.Candidate{
			Meta:           a,
			PortReturns:    portRet,
			Returns:        candRet,
			PeriodsPerYear: panel.PeriodsPerYear(),
			Years:          float64(panel.Len()) / panel.PeriodsPerYear(),
			Simulated:      true,
		})
	}

	res := suggest.Analyze(held, heldReturns, candidates, sopt, fw)

	covPct := map[string]float64{}
	for k, v := range cov {
		covPct[string(k)] = v * 100
	}
	gaps := make([]string, len(gapCats))
	for i, gap := range gapCats {
		gaps[i] = string(gap)
	}
	reds := make([]RedundancyGroup, len(res.Redundancies))
	for i, rg := range res.Redundancies {
		reds[i] = RedundancyGroup{
			IDs:            rg.IDs,
			MinCorrelation: Number(rg.MinCorr),
			CombinedPct:    rg.Weight * 100,
		}
	}
	sugs := make([]SuggestionItem, 0, maxSug)
	for _, sg := range res.Suggestions {
		wPct := sg.Weight * 100
		corr := Number(sg.Corr)
		gain := Number(sg.MedSharpeGain)
		sugs = append(sugs, SuggestionItem{
			ID:             sg.Meta.ID,
			Name:           sg.Meta.Name,
			AssetClass:     sg.Meta.AssetClass,
			Fills:          []string{string(sg.Fills)},
			WeightPct:      &wPct,
			Correlation:    &corr,
			MedSharpeGain:  &gain,
			SharpeWinRatio: fmt.Sprintf("%d/%d", sg.SharpeWins, sg.Windows),
		})
	}
	if len(sugs) == 0 && len(structural) > 0 {
		sugs = append(sugs, structural[:min(maxSug, len(structural))]...)
	}
	r.Meta.Assumptions = AnalysisAssumptions{ReturnBasis: "nominal", CorrelationFrequency: "monthly"}
	return SuggestData{
		Framework:       fwName,
		CoveragePct:     covPct,
		UnclassifiedPct: unclassified * 100,
		Gaps:            gaps,
		Redundancies:    reds,
		Suggestions:     sugs,
	}, nil
}
