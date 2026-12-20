package simgen

import (
	"errors"
	"fmt"
	"io"
	"math"
	"sort"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/bpineau/pofo/pkg/marketdata"
	"github.com/bpineau/pofo/pkg/metrics"
)

// Verdict grades one aspect of a reconstruction.
type Verdict string

// The three grades, plus the one given when nothing could be measured.
const (
	VerdictOK      Verdict = "ok"
	VerdictWarn    Verdict = "warn"
	VerdictBad     Verdict = "bad"
	VerdictUnknown Verdict = "n/a"
)

// Junction grades one link of a donor chain on the overlap the two sides
// share, which is the only window where that link can be judged at all.
type Junction struct {
	Span     string  // the years this link fills in the shipped file
	Pair     string  // "deeper vs nearer", the way the splice reads
	Months   int     // common calendar months
	Corr     float64 // monthly correlation over them
	GapYear  float64 // CAGR of the deeper minus the nearer, per year
	Measured bool    // false when the two cannot be compared (see Note)
	Note     string  `json:",omitempty"` // why a link is unmeasured, or what to read into it
}

// AuditResult is one recipe's engine graded against reality: the raw
// reconstruction (no real quotes spliced in) measured over the window where
// the asset's own quotes exist.
//
// Two verdicts are kept apart because the two failures are different beasts.
// Level asks whether the engine earns the asset's return, since a hot engine
// flatters every backtest downstream. Path asks whether it moves with the
// asset, judged on the monthly correlation and on the tracking error relative
// to the asset's own volatility, so a cash-like proxy is not condemned for a
// meaningless daily correlation.
//
// It marshals to JSON under its Go field names with undefined ratios as null.
// An unmeasured block is zero (MonthlyCorr with Months under twelve, every
// statistic when Err is set), a date never set is omitted, and the curves
// kept for charting (Engine, Real, Others) stay out.
type AuditResult struct {
	ID     string // the recipe's identifier
	Name   string // the recipe's display name
	Method string // the recipe's one-line construction summary
	Group  string // the family this recipe belongs to, for ordering

	Err      string   `json:",omitempty"` // non-empty when nothing could be measured
	Rejected []string `json:",omitempty"` // reference candidates refused, and why

	Reference  string    `json:",omitempty"` // the identifier that served as the truth
	Start, End time.Time `json:",omitzero"`  // the measured window
	Years      float64   // its length, 365.25-day years
	Short      bool      // under two years: read the return gap as noise
	RealFrom   time.Time `json:",omitzero"` // date from which a SIM consumer gets real quotes

	// The texture, read on the dates both quote (Validate): the correlation
	// of their returns there and of five-session returns, beta, the tracking
	// error and the two volatilities, all at that calendar's cadence, so
	// TrackingErr / VolReal compares like with like.
	DailyCorr, WeeklyCorr float64
	Beta, TrackingErr     float64 // engine on real; annualized tracking error
	VolSim, VolReal       float64 // annualized volatilities
	// MonthlyCorr is the correlation of whole calendar months both quote
	// inside the window (a marketdata.Panel), zero when Months is under
	// twelve; Notes says why when none could be cut.
	MonthlyCorr float64
	Months      int     // whole calendar months behind MonthlyCorr
	CAGRSim     float64 // over the window, 365.25-day years
	CAGRReal    float64 // the reference's, on the same window
	Delta       float64 // engine - real, per year
	// GapSE is the standard error of Delta: the monthly tracking error over
	// the square root of the years the months span (the daily one over the
	// window's when fewer than twelve months carry it). A Delta inside two
	// of it is not a measurement, whatever its verdict says.
	GapSE               float64
	TotalDrift          float64 // engine/real over the window, as a fraction
	WorstSim, WorstReal float64 // worst single-period return, each on its own calendar

	Level, Path Verdict  // the grades of the return gap and of the texture
	Score       float64  // severity, worst first; presentation only
	Notes       []string `json:",omitempty"` // what a figure could not be measured on, and why

	Engine, Real *marketdata.Series   `json:"-"`          // clipped to the window, for charting
	Others       []*marketdata.Series `json:"-"`          // curated comparison curves, same window
	Chain        []Junction           `json:",omitempty"` // a donor chain's junctions, the asset's own first, the deepest last
	Caveat       string               `json:",omitempty"` // a hand-written note the numbers alone would misread
}

// Measured reports whether the audit found an independent reference and
// produced statistics.
func (a AuditResult) Measured() bool { return a.Err == "" }

// AuditGroup is a family of recipes, in the order the report shows them.
type AuditGroup struct {
	Title   string        // the family's heading
	Note    string        // what to read the family's grades against
	Results []AuditResult // its recipes, worst Score first
}

// auditGroups is the reading order of the report: the engines that need the
// most scrutiny first. A recipe absent from every list still shows up, under
// otherGroup, so a new one is never silently dropped.
var auditGroups = []struct {
	Title string
	Note  string
	IDs   []string
}{
	{
		Title: "Trend / managed futures",
		Note: "Donor chains behind a published trend index, the TSMOM engine supplying only the daily texture. " +
			"The engine is a proxy for the strategy, never the fund: read the drift panel for an overlay that runs systematically hot or cold.",
		IDs: []string{"DBMF", "LU2951555585", "DBMFE", "MFEH", "FOLOW", "KMLM", "CTA",
			"LU1103257975", "LU1662501532", "LU1662498721", "LU2622190622", "IE00BKYBHJ61",
			"IE000O1VI174", "MATE", "IE000GZJ7UA4", "IE000BS31R00", "RSST", "RSBT"},
	},
	{
		Title: "Capital-efficient / stacked",
		Note: "Leg-by-leg replications of a levered sleeve (90/60, 100/100, a gold overlay). " +
			"The level verdicts of this family read on windows too short to carry them: measured on whole months, " +
			"no fund's CAGR gap reaches one and a half standard errors from zero, and the two longest windows " +
			"(ZROZ's sixteen years, NTSX's eight) are the two smallest gaps. Measured 2026-08; see the design doc.",
		IDs: []string{"IE000KF370H3", "IE00077IIPQ8", "IE000OV4XWA3", "GDE", "RSSB", "ZROZ"},
	},
	{
		Title: "Equity",
		IDs: []string{"URTH", "IE00B4L5Y983", "WPEA", "MSCIWORLD", "SP500", "IE00BFMXXD54",
			"VTI", "VT", "IE00BK5BQT80", "IE00BKM4GZ66", "IE00BSPLC413", "IE000S67ID55",
			"IE0003R87OG3", "LU1832174962", "ERESMONDEM", "ERES_DATADOG"},
	},
	{
		Title: "Bonds and cash",
		IDs: []string{"TLT", "IEF", "SHY", "IE00BSKRJZ44", "DTLA", "DTLETR", "DBXG", "MTH",
			"MTI", "LU1645380442", "LU1459801780", "IE00BGCSB447", "IE000RHYOR04", "LU0290358497"},
	},
	{
		Title: "Commodities",
		IDs:   []string{"XAUUSD", "IE00B4ND3602", "IE00BDFL4P12"},
	},
}

// otherGroup collects the recipes no list names, so adding a recipe never
// means losing it from the report.
const otherGroup = "Other"

// auditExtras adds hand-picked comparison series per recipe: donor share
// classes, US twins, the sibling whose history the recipe leans on. They are
// candidate references (in order, after the recipe's own identifiers) and
// they are drawn on the chart.
var auditExtras = map[string][]string{
	"LU1662501532": {"LU1103258197"}, // the B EUR sister class the recipe grafts
	"LU2951555585": {"DBMF"},         // US twin of the UCITS share class
	"DBMFE":        {"DBMF"},
	"IE000OV4XWA3": {"NTSX"},
	"IE00077IIPQ8": {"NTSX"},
	"WPEA":         {"IWDA.L"},
	"DTLETR":       {"DTLA"},
	"MSCIWORLD":    {"URTH", "IWDA.L"},
	"SP500":        {"VOO", "IE00BFMXXD54"},
	"ERESMONDEM":   {"WPEA", "XDWD.DE"},
	"XAUUSD":       {"GLD"},
	"IE000GZJ7UA4": {"MATE"},
}

// auditCaveats carry what the statistics alone would misread.
var auditCaveats = map[string]string{
	"MTH": "The observed DBXG donor follows a different index and country mix, with its own costs retained. " +
		"Its sparse 2007-2009 closes limit daily statistics. The deep curve was calibrated to DBXG, so their " +
		"junction is descriptive, not an independent validation; assess the donor against MTH and stress subperiods.",
	"MTI": "Same-index, same-TER donor (IBCI, IE00B0M62X26) from 2005-11: -0.03 pt/yr level gap over 9.2 years " +
		"and 0.982 weekly / 0.993 monthly correlation; the daily warn reflects Amsterdam vs Paris closing-quote noise " +
		"on stressed sessions (e.g. March 2020) rather than tracking drift.",
	"DTLETR": "The positive gap is expected: DTLE is a distributing share class whose NAV is a price return, " +
		"missing its coupon (~3.1 %/yr measured), while the engine is a total return.",
	"LU1662501532": "The engine already contains the sister class and the real quotes, so the live window holds " +
		"nothing independent to validate; only the pre-2015 segment is a reconstruction.",
	"XAUUSD": "The engine is the real quote extended by the LBMA fixing: over the real period it is the real series.",
	"GDE": "The warn level is 0.45 standard errors from zero on whole months (+0.85 pt/yr over 51 of them, " +
		"3.86 % monthly tracking error), so it measures nothing yet. One named mechanism points the same way and " +
		"is deliberately not applied: the gold leg's price series carries no roll (Yahoo's GC=F compounds within " +
		"a hundredth of the LBMA fix), while the fund holds futures whose embedded financing ran ~1.4 %/yr above " +
		"the bill rate over 2009-2023, measured on the only public futures-based gold vehicle. That figure is a " +
		"vehicle's shortfall rather than a price list, and applying it would overshoot the gap. Measured 2026-08.",
	"RSSB": "The warn level is 1.4 standard errors from zero on whole months (+1.43 pt/yr over 30 of them), " +
		"which is the largest of this family and still not a measurement. Measured 2026-08.",
	"FOLOW": "The pure-trend reference runs through the last complete month (2026-11-30) while FOLOW (EEAU.DE) " +
		"starts 2026-06-29, so the audit window covers five months: strong daily/weekly path agreement (0.76 daily, " +
		"0.91 weekly, 7.7% tracking error), while the annualized level gap (-18.7 pt/yr, 1.6 standard errors) is " +
		"dominated by one strong launch month (July 2026, +4.1% vs -1.1% for the composite) annualized over 0.42 " +
		"years. Real EEAU.DE quotes are grafted from 2026-06-29, leaving no gap before live history.",
	"IE000GZJ7UA4": "Launched 2026-10-22 (33 live FT closes from 2026-11-04 at last refresh, under the 60-day audit threshold), " +
		"so the audit temporarily compares this MSCI World + Man AHL UCITS class against its USD S&P 500 US twin " +
		"MATE; the equity benchmark difference explains the wider tracking error against MATE. On its own 31-day " +
		"live FT LSE-close overlap (2026-11-04..2026-12-18), the NY-close engine (URTH + 0.67x AHLT) tracks " +
		"IE000GZJ7UA4 at 0.85 daily / 0.96 weekly correlation (-2.5% vs -2.8%), and real FT closes are spliced " +
		"from 2026-11-04.",
	"IE000BS31R00": "EUR-hedged UCITS share class launched 2026-10-22 (33 live FT closes from 2026-11-04 at last refresh, under " +
		"the 60-day audit threshold). Deliberately not graded against USD MATE because of the USD-EUR carry and " +
		"S&P 500 vs MSCI World differences; once 60 EUR closes accumulate, it will grade against itself. The raw " +
		"NY-close engine shares the exact USD build hedged to EUR (0.999 monthly correlation with IE000GZJ7UA4), " +
		"and real FT closes are spliced from 2026-11-04.",
	"IE00BGCSB447": "The bad path is two months out of 96, and they are real. The engine is a compounded bill " +
		"rate, which has no credit spread and almost no daily variance; the fund is an investment-grade " +
		"ultrashort book. Monthly correlation is 0.29 over the whole window and 0.81 once March 2020 (-3.46 %) " +
		"and its April reversal (+3.54 %) are dropped, after which dropping further months changes nothing. " +
		"Both siblings moved the same day (ICSH -1.5 %, NEAR -6.2 % on 2020-03-19 against this fund's -3.2 %), " +
		"so nothing here is a bad print and no hygiene rule should remove it. The two months net out, the level " +
		"gap is -0.47 %/yr (the fund's 0.09 %/yr TER charged, its credit spread not modelled), and real quotes are grafted from 2018, so this governs only the pre-inception tail. " +
		"Measured 2026-08; read the level verdict, not the path.",
	"ERESMONDEM": "The path warning is a clock, not a defect: the fund strikes its NAV on the two ETFs' " +
		"official NAVs, i.e. after New York closes, while the engine's donor years are Xetra closes struck at " +
		"17:30 CET, so every US afternoon lands a day apart (daily correlation 0.62, weekly 0.95, monthly 0.98). " +
		"The level is the a-priori wrapper charge (0.35 % management + 0.06 % transactions, the FY2025 report) and " +
		"the +0.3 pt/yr residual on two and a half years is inside the timing noise; real NAVs are grafted from " +
		"2024-03, so all of this governs only the pre-inception tail. Measured 2026-08; do not retune.",
	"ERES_DATADOG": "Valued at the NASDAQ OPENING price (09:30 New York fits best on the 5-minute history, the close worst): " +
		"the engine (closes) and the fund disagree by a session on every valuation day; and the NAV was weekly until " +
		"2026-07-13 (daily since), so per-observation statistics read ~sqrt(5) off over most of the window. " +
		"Judge the monthly correlation and the level. The fund was only ~70 % exposed over its first eight months " +
		"(beta 0.71 on the share to 2022-03, then 1.00), and after the launch its level matched the share's within " +
		"0.3 pt over four years, so the a-priori 0.61 %/yr charge is not visible in the record; kept, and said. Real NAVs are grafted from 2021-07, so this governs " +
		"only the 2019-2021 tail. Measured 2026-08; do not retune.",
	"DBMF": "The warn verdicts are the known ceiling of a replication fund, not a defect: the fund against " +
		"its own target index reads 0.85 monthly, so no public donor can beat what the fund itself leaves " +
		"observable, and the small negative gap left (-0.24 pt/yr since the donor's fee load is levered with " +
		"it, 2026-10) is the manager's replication alpha over the index (net of the constituents' performance " +
		"fees, which the fee uplift deliberately does not claim back). Real quotes are grafted from 2019, so " +
		"all of this governs only the pre-inception tail. Measured 2026-08; do not retune.",
}

// Audit measures one recipe's engine against reality. f must serve the
// components the recipe needs (wrap it with WithRefData for the bundled
// reference series); a reference candidate that f answers with a pofo
// reconstruction rather than a quote is rejected rather than believed, since
// a series the engine already contains cannot arbitrate it. A recipe that
// declares itself Ungraded is returned unmeasured, with its reason in Err.
func Audit(f Fetcher, r Recipe) AuditResult {
	a := AuditResult{ID: r.ID, Name: r.Name, Method: r.Method, Group: groupOf(r.ID), Caveat: auditCaveats[r.ID]}
	if r.Ungraded != "" {
		a.Err = "not graded: " + r.Ungraded
		a.Level, a.Path, a.Score = VerdictUnknown, VerdictUnknown, -1
		return a
	}

	engine, err := r.Build(f, ComponentsFrom)
	if err != nil {
		a.Err = "engine failed: " + err.Error()
		a.Level, a.Path, a.Score = VerdictBad, VerdictBad, math.MaxFloat64
		return a
	}

	real, v, ok := reference(f, r, engine, &a)
	if !ok {
		a.Level, a.Path, a.Score = VerdictUnknown, VerdictUnknown, -1
		return a
	}

	a.Start, a.End = v.Start, v.End
	a.Years = v.End.Sub(v.Start).Hours() / 24 / 365.25
	a.Short = a.Years < 2
	a.DailyCorr, a.WeeklyCorr, a.Beta, a.TrackingErr = v.Corr, v.WeeklyCorr, v.Beta, v.TrackingErr
	a.CAGRSim, a.CAGRReal = v.CAGRSim, v.CAGRReal
	a.Delta = v.CAGRSim - v.CAGRReal
	a.TotalDrift = math.Pow(1+a.Delta, a.Years) - 1
	a.VolSim, a.VolReal = v.VolSim, v.VolReal
	a.WorstSim, a.WorstReal = worstPeriod(engine, v.Start, v.End), worstPeriod(real, v.Start, v.End)
	a.GapSE = v.TrackingErr / math.Sqrt(a.Years)
	m, note, err := monthly(engine, real, v.Start, v.End)
	if note != "" {
		a.Notes = append(a.Notes, "monthly figures: "+note)
	}
	if err != nil {
		a.Notes = append(a.Notes, "no monthly figures: "+err.Error())
	} else if a.Months = m.Periods; m.Periods >= minMonths {
		a.MonthlyCorr, a.GapSE = m.Corr, m.DifferenceSE()
	}
	a.Level, a.Path, a.Score = grade(a)

	// What a SIM consumer actually gets: real quotes wherever they exist, the
	// reconstruction only in front of them, whether or not the recipe also
	// splices them into the shipped file.
	if own, err := f.Fetch(r.ID, ComponentsFrom); err == nil && isQuote(own) {
		a.RealFrom = own.First().Date
	}

	a.Engine = clip(engine, v.Start, v.End)
	a.Real = clip(real, v.Start, v.End)
	seen := map[string]bool{upper(a.Reference): true}
	for _, id := range append(comparisonIDs(r), auditExtras[r.ID]...) {
		if seen[upper(id)] {
			continue
		}
		seen[upper(id)] = true
		s, err := f.Fetch(id, ComponentsFrom)
		if err != nil || s == nil || len(s.Points) < 30 {
			continue
		}
		// A curve in another currency would read as a divergence it is not.
		if real.Currency != "" && s.Currency != "" && s.Currency != real.Currency {
			continue
		}
		if c := clip(s, v.Start, v.End); len(c.Points) >= 30 {
			a.Others = append(a.Others, c)
		}
	}
	a.Chain = chainOf(f, r)
	return a
}

// AuditAll audits every recipe in rs and lays them out in reading order,
// worst first inside each family. progress, when non-nil, is called with each
// identifier before it is measured: the whole pass fetches a lot and is slow.
// The Ungraded recipes (strategies, which no real series can arbitrate) are
// left out.
func AuditAll(f Fetcher, rs []Recipe, progress func(id string)) []AuditGroup {
	byGroup := map[string][]AuditResult{}
	for _, r := range rs {
		if r.Ungraded != "" {
			continue
		}
		if progress != nil {
			progress(r.ID)
		}
		a := Audit(f, r)
		byGroup[a.Group] = append(byGroup[a.Group], a)
	}
	var out []AuditGroup
	for _, g := range append(auditGroups, struct {
		Title string
		Note  string
		IDs   []string
	}{Title: otherGroup}) {
		rs := byGroup[g.Title]
		if len(rs) == 0 {
			continue
		}
		sort.SliceStable(rs, func(i, j int) bool { return rs[i].Score > rs[j].Score })
		out = append(out, AuditGroup{Title: g.Title, Note: g.Note, Results: rs})
	}
	return out
}

// groupOf places a recipe in its family.
func groupOf(id string) string {
	for _, g := range auditGroups {
		for _, want := range g.IDs {
			if strings.EqualFold(id, want) {
				return g.Title
			}
		}
	}
	return otherGroup
}

// reference picks the series the engine is judged against: the asset's own
// quotes first, then whatever the recipe validates or splices, then the
// curated siblings. A candidate the engine already contains would read as a
// perfect fit and prove nothing, so it is recorded as rejected instead.
func reference(f Fetcher, r Recipe, engine *marketdata.Series, a *AuditResult) (*marketdata.Series, Validation, bool) {
	seen := map[string]bool{}
	for _, id := range append(append([]string{r.ID}, comparisonIDs(r)...), auditExtras[r.ID]...) {
		if seen[upper(id)] {
			continue
		}
		seen[upper(id)] = true
		s, err := f.Fetch(id, ComponentsFrom)
		if err != nil || s == nil || len(s.Points) < 60 {
			continue
		}
		if !isQuote(s) {
			a.Rejected = append(a.Rejected, id+" (a pofo reconstruction)")
			continue
		}
		v, err := Validate(engine, s)
		if err != nil {
			continue
		}
		if v.TrackingErr < 0.005 && v.Corr > 0.99 {
			a.Rejected = append(a.Rejected, id+" (already inside the engine)")
			continue
		}
		a.Reference = id
		return s, v, true
	}
	a.Err = "no independent reference"
	if len(a.Rejected) > 0 {
		a.Err += ": " + strings.Join(a.Rejected, ", ")
	} else {
		a.Err += ": no real quote could be fetched"
	}
	return nil, Validation{}, false
}

// comparisonIDs returns the identifiers the recipe itself declares.
func comparisonIDs(r Recipe) []string {
	var ids []string
	if r.ValidateAgainst != "" {
		ids = append(ids, r.ValidateAgainst)
	}
	if r.SpliceReal != "" {
		ids = append(ids, r.SpliceReal)
	}
	return ids
}

// chainOf grades every junction of a recipe's declared donor chain: the asset
// against its nearest donor, that donor against the next, down to the deepest.
// The card's own statistics grade the first junction only, because only there
// does the asset itself exist to be the judge; this is where the rest of the
// file answers for itself.
func chainOf(f Fetcher, r Recipe) []Junction {
	if len(r.Donors) == 0 {
		return nil
	}
	ids := append([]string{r.ID}, r.Donors...)
	series := make([]*marketdata.Series, len(ids))
	for i, id := range ids {
		if s, err := f.Fetch(id, ComponentsFrom); err == nil && s != nil && len(s.Points) > 60 {
			series[i] = s
		}
	}
	var out []Junction
	for i := 0; i+1 < len(ids); i++ {
		near, deep := series[i], series[i+1]
		j := Junction{Pair: ids[i+1] + " vs " + ids[i]}
		switch {
		case near == nil || deep == nil:
			j.Note = "series unavailable"
		case near.Currency != "" && deep.Currency != "" && near.Currency != deep.Currency:
			j.Note = "different currencies (the recipe converts or hedges this junction)"
		default:
			j.Span = deep.First().Date.Format("2006") + " to " + near.First().Date.Format("2006")
			m, note, err := monthly(deep, near, time.Time{}, time.Time{})
			switch {
			case err != nil:
				j.Note = "no monthly comparison: " + err.Error()
			case m.Periods < minMonths:
				j.Months, j.Note = m.Periods, "overlap too short"
			default:
				j.Months, j.Measured, j.Note = m.Periods, true, note
				j.Corr, j.GapYear = m.Corr, m.Difference
			}
		}
		out = append(out, j)
	}
	return out
}

// grade turns the measurements into the two verdicts and a severity score.
func grade(a AuditResult) (level, path Verdict, score float64) {
	gap := math.Abs(a.Delta) * 100
	switch {
	case gap > 2.5:
		level = VerdictBad
	case gap > 1.0:
		level = VerdictWarn
	default:
		level = VerdictOK
	}
	corr := a.MonthlyCorr
	if a.Months < minMonths {
		corr = a.WeeklyCorr
	}
	rel := 1.0
	if a.VolReal > 0 {
		rel = a.RelativeTE()
	}
	switch {
	case math.IsNaN(corr):
		path = VerdictUnknown
	case corr < 0.75 && rel > 0.6:
		path = VerdictBad
	case corr < 0.90 || rel > 0.4:
		path = VerdictWarn
	default:
		path = VerdictOK
	}
	score = gap + 4*rel
	if a.Short {
		score *= 0.6 // a one-year gap is mostly noise: do not head the list with it
	}
	return level, path, score
}

// isQuote reports whether a series is market data rather than something pofo
// reconstructed (a bundled simdata or reference file, an index rebuild).
func isQuote(s *marketdata.Series) bool {
	return s != nil && len(s.Points) > 0 && s.Source != "index" && s.Source != "simdata"
}

func upper(s string) string { return strings.ToUpper(s) }

// clip returns the series restricted to [from, to], dropping non-positive
// closes; the result is a copy and never nil.
func clip(s *marketdata.Series, from, to time.Time) *marketdata.Series {
	out := &marketdata.Series{Symbol: s.Symbol, Name: s.Name, Currency: s.Currency, Source: s.Source}
	for _, p := range s.Points {
		if p.Date.Before(from) || p.Date.After(to) || p.Close <= 0 {
			continue
		}
		out.Points = append(out.Points, p)
	}
	return out
}

// Drift is the cumulative ratio of the engine to the reference on their common
// dates, rebased at 100: a flat line means the engine tracks, a slope means a
// systematic return gap. It returns nil when the two share no date.
func (a AuditResult) Drift() ([]time.Time, []float64) {
	if a.Engine == nil || a.Real == nil {
		return nil, nil
	}
	byDate := make(map[time.Time]float64, len(a.Real.Points))
	for _, p := range a.Real.Points {
		byDate[p.Date] = p.Close
	}
	var dates []time.Time
	var vals []float64
	for _, p := range a.Engine.Points {
		r, ok := byDate[p.Date]
		if !ok || r <= 0 {
			continue
		}
		dates = append(dates, p.Date)
		vals = append(vals, p.Close/r)
	}
	return dates, Rebase(vals)
}

// Rebase scales a value series to 100 at its first point.
func Rebase(v []float64) []float64 {
	out := make([]float64, len(v))
	if len(v) == 0 || v[0] == 0 {
		return out
	}
	for i, x := range v {
		out[i] = 100 * x / v[0]
	}
	return out
}

// minMonths is the fewest whole calendar months a monthly correlation is
// read on, for the card and for a donor-chain junction alike.
const minMonths = 12

// monthly reads a against b on the whole calendar months both quote inside
// [from, to] (zero bounds open), a marketdata.Panel: the honest yardstick
// for a reconstruction meant to be held for years, since daily and weekly
// figures are dominated by intra-month texture, which no reconstruction of a
// fifty-market programme can match day by day.
//
// A month one side skips cannot be paired: its return would span two months
// against the other's one (a fund that stopped quoting for two years once
// read as a single month's move). The reading then starts after the last
// such hole, on the unbroken stretch that ends the overlap, and note says
// so; it is empty when the whole overlap was read.
//
// It is the one month pairing of the package: the audit's card and its
// donor-chain junctions read it, and so does monthlyVolMatch, the scale
// factor the insurance-linked files are built with.
func monthly(a, b *marketdata.Series, from, to time.Time) (t metrics.Tracking, note string, err error) {
	if a.Len() == 0 || b.Len() == 0 {
		return metrics.Tracking{}, "", errors.New("empty series")
	}
	lo, hi := later(from, a.First().Date, b.First().Date), earlier(to, a.Last().Date, b.Last().Date)
	if resume := later(resumes(a, lo, hi), resumes(b, lo, hi)); resume.After(lo) {
		lo, note = resume, "months before "+resume.Format("2006-01")+" left out: one side skips a month there"
	}
	p, err := pairPanel(marketdata.Monthly, a.Trim(lo, hi), b.Trim(lo, hi))
	if err != nil {
		return metrics.Tracking{}, note, err
	}
	if p.Len() < 2 {
		return metrics.Tracking{Periods: p.Len()}, note, nil
	}
	t, err = p.Track(columnA, columnB)
	return t, note, err
}

// resumes is the first date of s inside [from, to] after the last calendar
// month it skips there, or the zero time when it skips none.
func resumes(s *marketdata.Series, from, to time.Time) time.Time {
	var at, prev time.Time
	month := func(d time.Time) int { return d.Year()*12 + int(d.Month()) }
	for _, p := range s.Trim(from, to).Points {
		if !prev.IsZero() && month(p.Date)-month(prev) > 1 {
			at = p.Date
		}
		prev = p.Date
	}
	return at
}

// later is the latest of the dates, earlier the earliest non-zero one; a
// zero date is an open bound and never wins.
func later(ds ...time.Time) time.Time {
	var out time.Time
	for _, d := range ds {
		if d.After(out) {
			out = d
		}
	}
	return out
}

func earlier(ds ...time.Time) time.Time {
	var out time.Time
	for _, d := range ds {
		if !d.IsZero() && (out.IsZero() || d.Before(out)) {
			out = d
		}
	}
	return out
}

// worstPeriod is the worst single-period return of s over the window, on its
// own calendar (a day for a daily series): a replication that levers into a
// volatility spike shows it here long before the CAGR does. It is zero when
// s never fell.
func worstPeriod(s *marketdata.Series, from, to time.Time) float64 {
	r := metrics.Returns(clip(s, from, to).Values())
	if k := metrics.LowestK(r, 1); len(k) == 1 && r[k[0]] < 0 {
		return r[k[0]]
	}
	return 0
}

// String renders one audit as a single log line.
func (a AuditResult) String() string {
	if !a.Measured() {
		return fmt.Sprintf("%-14s %s", a.ID, a.Err)
	}
	return fmt.Sprintf("%-14s level=%-4s path=%-4s monthly=%s gap=%+.2f%%/yr over %.1fy vs %s",
		a.ID, a.Level, a.Path, a.monthly(), a.Delta*100, a.Years, a.Reference)
}

// monthly is MonthlyCorr to two decimals, or "-" when too few months carry it.
func (a AuditResult) monthly() string {
	if a.Months < 12 {
		return "-"
	}
	return fmt.Sprintf("%.2f", a.MonthlyCorr)
}

// RelativeTE is the tracking error over the reference's own volatility, the
// ratio the path verdict reads beside the correlation; zero when the
// reference does not move.
func (a AuditResult) RelativeTE() float64 {
	if a.VolReal > 0 {
		return a.TrackingErr / a.VolReal
	}
	return 0
}

// WriteAuditText prints groups as plain text, one aligned row per recipe
// under each family's title: the two verdicts, the correlations, the level
// gap (points a year) with its standard error and the relative tracking
// error that decided them, the window and the reference. A recipe that could not be measured prints its reason instead.
// It is the machine-friendly twin of the HTML report: one line per verdict,
// nothing to scrape.
func WriteAuditText(w io.Writer, groups []AuditGroup) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for i, g := range groups {
		if i > 0 {
			fmt.Fprintln(tw)
		}
		fmt.Fprintf(tw, "# %s\n", g.Title)
		fmt.Fprintln(tw, "ID\tLEVEL\tPATH\tMONTHLY\tWEEKLY\tDAILY\tGAP %/YR\tSE\tTE/VOL\tYEARS\tREFERENCE")
		for _, a := range g.Results {
			if !a.Measured() {
				fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", a.ID, a.Level, a.Path, a.Err)
				continue
			}
			short := ""
			if a.Short {
				short = " (short)"
			}
			fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%.2f\t%.2f\t%+.2f\t%.2f\t%.2f\t%.1f%s\t%s\n",
				a.ID, a.Level, a.Path, a.monthly(), a.WeeklyCorr, a.DailyCorr,
				a.Delta*100, a.GapSE*100, a.RelativeTE(), a.Years, short, a.Reference)
		}
	}
	return tw.Flush()
}
