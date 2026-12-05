package marketdata

import (
	"fmt"
	"math"
	"strings"
	"time"
)

// LeverOptions configures [Series.Lever]. All annual rates are FRACTIONS.
type LeverOptions struct {
	// Multiple is the target exposure multiplier k in [0, 5] (e.g. 2.0 for 2x
	// exposure, 0.5 for 50 % asset and 50 % cash). Zero yields a pure cash leg.
	Multiple float64
	// Spread is the annual borrowing spread over cash, as a FRACTION per year
	// (e.g. 0.005 for 0.50 %/yr), charged on the borrowed excess (k - 1) only
	// when Multiple > 1, over actual calendar days (365.25-day years). Must be
	// finite and nonnegative.
	Spread float64
	// Adjustment controls coverage and staleness when reading the cash index
	// onto the asset's calendar. The zero value refuses extrapolation.
	Adjustment AdjustmentOptions
}

// Accrue compounds an annualized percent rate series ([KindRate]) into a
// base-one total-return cash index ([KindPrice]) on s's own dates via
// [CashIndex]. Pass an optional [DayCount] to override the rate symbol's
// registered market convention ([RateDayCount]); omitting it uses the
// registered convention and returns an error when none is registered.
// Currency is copied from s or filled from [RateCurrency] when absent.
func (s *Series) Accrue(basis ...DayCount) (*Series, error) {
	if s.Len() == 0 {
		return nil, fmt.Errorf("marketdata: Accrue: empty series")
	}
	if !s.isRate() {
		return nil, fmt.Errorf("marketdata: Accrue %s: expected an annualized rate level (KindRate), got %q", s.symbol(), kindLabel(s.Kind))
	}
	if len(basis) > 1 {
		return nil, fmt.Errorf("marketdata: Accrue %s: pass at most one DayCount", s.symbol())
	}
	var dc DayCount
	if len(basis) == 1 && basis[0] != "" {
		dc = basis[0]
	} else {
		var ok bool
		dc, ok = RateDayCount(s.Symbol)
		if !ok {
			return nil, fmt.Errorf("marketdata: Accrue %s: no registered day-count convention; pass Actual360, Actual365 or Actual36525", s.symbol())
		}
	}
	out, err := CashIndex(s, s.Dates(), dc)
	if err != nil {
		return nil, err
	}
	if out.Currency == "" {
		out.Currency = RateCurrency(s.Symbol)
	}
	out.Kind = KindPrice
	return out, nil
}

// Hedge turns a funded total-return series s into its currency-hedged return
// in toCash's currency, on s's own calendar: over every step, the local asset
// return minus fromCash's return plus toCash's return, compounded from base 1.
//
// All three inputs must be investable price/cash index levels ([KindPrice]),
// never raw annualized rates (convert rates with [CashIndex] or [Series.Accrue]
// first) nor consumer price indices. If both s.Currency and fromCash.Currency
// are known they must match; toCash.Currency must be non-empty and becomes
// the result's Currency.
// The output always stops at s.Last().Date (never forward-filling s past its
// last quote). Coverage defaults are strict; opt controls extrapolation and
// staleness for both cash legs. Dividends are cleared; provenance and Warnings
// from all three inputs are retained.
func (s *Series) Hedge(fromCash, toCash *Series, opt AdjustmentOptions) (*Series, error) {
	if err := requirePriceSeries("Hedge", s); err != nil {
		return nil, err
	}
	if err := requirePriceSeries("Hedge fromCash", fromCash); err != nil {
		return nil, err
	}
	if err := requirePriceSeries("Hedge toCash", toCash); err != nil {
		return nil, err
	}
	if toCash.Currency == "" {
		return nil, fmt.Errorf("marketdata: Hedge %s: target cash %s states no currency", s.symbol(), toCash.symbol())
	}
	if s.Currency != "" && fromCash.Currency != "" && s.Currency != fromCash.Currency {
		return nil, fmt.Errorf("marketdata: Hedge %s: asset currency %s does not match funding cash currency %s", s.symbol(), s.Currency, fromCash.Currency)
	}
	fromLvl, fromWarn, err := adjustmentLevels(s, fromCash, opt)
	if err != nil {
		return nil, fmt.Errorf("marketdata: Hedge %s (fromCash): %w", s.symbol(), err)
	}
	toLvl, toWarn, err := adjustmentLevels(s, toCash, opt)
	if err != nil {
		return nil, fmt.Errorf("marketdata: Hedge %s (toCash): %w", s.symbol(), err)
	}
	out := s.clone()
	out.Kind = KindPrice
	out.Currency = toCash.Currency
	out.Dividends = nil
	out.inheritProvenance(fromCash)
	out.inheritProvenance(toCash)
	out.Warnings = append(out.Warnings, fromWarn...)
	out.Warnings = append(out.Warnings, toWarn...)
	out.Points[0].Close = 1
	for i := 1; i < s.Len(); i++ {
		rLocal := s.Points[i].Close/s.Points[i-1].Close - 1
		rFrom := fromLvl[i]/fromLvl[i-1] - 1
		rTo := toLvl[i]/toLvl[i-1] - 1
		growth := 1 + rLocal - rFrom + rTo
		if !(growth > 0) || !finite(growth) {
			return nil, fmt.Errorf("marketdata: Hedge %s: path exhausted on %s", s.symbol(), s.Points[i].Date.Format(time.DateOnly))
		}
		out.Points[i].Close = out.Points[i-1].Close * growth
		if !finite(out.Points[i].Close) || out.Points[i].Close <= 0 {
			return nil, fmt.Errorf("marketdata: Hedge %s: accumulation overflow or underflow", s.symbol())
		}
	}
	return out, nil
}

// Lever returns a base-one curve with constant target exposure opt.Multiple (k)
// to s, with the residual (1 - k) earning or financed at cash, resetting
// exposure to k at EVERY step of s's calendar:
//
//	r[i] = k * r_asset[i] + (1 - k) * r_cash[i] - max(k-1, 0) * Spread * dt
//
// where dt is elapsed calendar days divided by 365.25 (capped at 1 year per
// step, matching pkg/portfolio). Because the leverage ratio resets on s's own
// cadence, a daily series behaves like a daily-reset leveraged ETF whereas a
// monthly series behaves like a monthly-rebalanced levered portfolio:
// IWDASIM@lever(2) (daily) and SP500-USD@lever(2) (monthly) are not directly
// comparable without resampling both to a common cadence first (see
// [Series.Resample]). Use [Series.LessFee] to apply an additional annual fee
// on capital.
//
// Both s and cash must be investable levels ([KindPrice]), never rates or
// price indices; when Multiple == 1, cash may be nil. Known currencies of s
// and cash must match. A step that exhausts capital (1 + r <= 0) is an error.
func (s *Series) Lever(cash *Series, opt LeverOptions) (*Series, error) {
	if err := requirePriceSeries("Lever", s); err != nil {
		return nil, err
	}
	if !finite(opt.Multiple) || opt.Multiple < 0 || opt.Multiple > 5 {
		return nil, fmt.Errorf("marketdata: Lever %s: Multiple %v must be finite and in [0, 5]", s.symbol(), opt.Multiple)
	}
	if !finite(opt.Spread) || opt.Spread < 0 || opt.Spread > 1 {
		return nil, fmt.Errorf("marketdata: Lever %s: Spread %v must be a finite fraction in [0, 1]", s.symbol(), opt.Spread)
	}
	if opt.Multiple == 1 && cash == nil {
		if err := validLevels(s, true); err != nil {
			return nil, err
		}
		if j, ok := s.junctionIn(s.First().Date, s.Last().Date); ok {
			return nil, fmt.Errorf("marketdata: Lever %s: definition junction on %s", s.symbol(), j.Format(time.DateOnly))
		}
		out := s.Rebase(1)
		out.Dividends = nil
		return out, nil
	}
	if err := requirePriceSeries("Lever cash", cash); err != nil {
		return nil, err
	}
	if s.Currency != "" && cash.Currency != "" && s.Currency != cash.Currency {
		return nil, fmt.Errorf("marketdata: Lever %s: asset currency %s does not match cash currency %s", s.symbol(), s.Currency, cash.Currency)
	}
	cashLvl, cashWarn, err := adjustmentLevels(s, cash, opt.Adjustment)
	if err != nil {
		return nil, fmt.Errorf("marketdata: Lever %s: %w", s.symbol(), err)
	}
	out := s.clone()
	out.Kind = KindPrice
	out.Dividends = nil
	out.inheritProvenance(cash)
	out.Warnings = append(out.Warnings, cashWarn...)
	out.Points[0].Close = 1
	k := opt.Multiple
	for i := 1; i < s.Len(); i++ {
		rAsset := s.Points[i].Close/s.Points[i-1].Close - 1
		rCash := cashLvl[i]/cashLvl[i-1] - 1
		r := k*rAsset + (1-k)*rCash
		if k > 1 && opt.Spread > 0 {
			dt := s.Points[i].Date.Sub(s.Points[i-1].Date).Hours() / 24 / 365.25
			if dt > 1 {
				dt = 1
			} else if dt < 0 {
				dt = 0
			}
			r -= (k - 1) * opt.Spread * dt
		}
		growth := 1 + r
		if !(growth > 0) || !finite(growth) {
			return nil, fmt.Errorf("marketdata: Lever %s: capital exhausted on %s", s.symbol(), s.Points[i].Date.Format(time.DateOnly))
		}
		out.Points[i].Close = out.Points[i-1].Close * growth
		if !finite(out.Points[i].Close) || out.Points[i].Close <= 0 {
			return nil, fmt.Errorf("marketdata: Lever %s: accumulation overflow or underflow", s.symbol())
		}
	}
	return out, nil
}

// AddAnnual compounds a fixed annual return (annual as a FRACTION per year,
// e.g. 0.03 for +3 %/yr, strictly above -1) on top of a positive level series
// (such as a consumer price index ^HICP-FR or a cash index EURCASH-EUR) over
// 365.25-day calendar years, returning a base-one synthetic target curve with
// [KindPrice] suitable as a benchmark. Annualized rate levels ([KindRate]) are
// rejected; convert them with [Series.Accrue] or [CashIndex] first.
func (s *Series) AddAnnual(annual float64) (*Series, error) {
	if s.Len() == 0 {
		return nil, fmt.Errorf("marketdata: AddAnnual: empty series")
	}
	if s.isRate() {
		return nil, fmt.Errorf("marketdata: AddAnnual %s: annualized rate level cannot be compounded directly (use Accrue or CashIndex first)", s.symbol())
	}
	if !finite(annual) || annual <= -1 {
		return nil, fmt.Errorf("marketdata: AddAnnual %s: annual return %v must be finite and above -1 (fraction per year)", s.symbol(), annual)
	}
	if err := validLevels(s, true); err != nil {
		return nil, err
	}
	if j, ok := s.junctionIn(s.First().Date, s.Last().Date); ok {
		return nil, fmt.Errorf("marketdata: AddAnnual %s: definition junction on %s", s.symbol(), j.Format(time.DateOnly))
	}
	out := s.clone()
	out.Kind = KindPrice
	out.Dividends = nil
	if out.Currency == "" {
		out.Currency = priceIndexCurrency(s.Symbol)
	}
	t0 := s.Points[0].Date
	base0 := s.Points[0].Close
	for i, p := range s.Points {
		yrs := p.Date.Sub(t0).Hours() / 24 / 365.25
		v := (p.Close / base0) * math.Pow(1+annual, yrs)
		if !finite(v) || v <= 0 {
			return nil, fmt.Errorf("marketdata: AddAnnual %s: overflow or underflow on %s", s.symbol(), p.Date.Format(time.DateOnly))
		}
		out.Points[i].Close = v
	}
	return out, nil
}

// Ratio returns the relative strength curve (s[t]/s[0]) / (other[t]/other[0])
// on the strict intersection of both series' quoted dates (no forward-fill).
//
// Both inputs must be investable price levels ([KindPrice]) with positive
// closes and compatible currencies (when both know their currency, they must
// match). Definition junctions inside the shared span are refused, as are
// overlaps with fewer than two shared dates (resample both series to a common
// cadence with [Series.Resample] first). The result is base 1, dimensionless
// (Currency = ""), with Dividends cleared and provenance/Warnings from both.
func (s *Series) Ratio(other *Series) (*Series, error) {
	if err := requirePriceSeries("Ratio", s); err != nil {
		return nil, err
	}
	if err := requirePriceSeries("Ratio denominator", other); err != nil {
		return nil, err
	}
	if err := validLevels(s, true); err != nil {
		return nil, err
	}
	if err := validLevels(other, true); err != nil {
		return nil, err
	}
	if s.Currency != "" && other.Currency != "" && s.Currency != other.Currency {
		return nil, fmt.Errorf("marketdata: Ratio %s/%s: currencies differ (%s vs %s); convert both to one currency first",
			s.symbol(), other.symbol(), s.Currency, other.Currency)
	}
	// Exact intersection of strictly ascending UTC dates.
	var pts []Point
	var a0, b0 float64
	i, j := 0, 0
	for i < len(s.Points) && j < len(other.Points) {
		da, db := s.Points[i].Date, other.Points[j].Date
		switch da.Compare(db) {
		case -1:
			i++
		case 1:
			j++
		default:
			if len(pts) == 0 {
				a0, b0 = s.Points[i].Close, other.Points[j].Close
			}
			v := (s.Points[i].Close / a0) / (other.Points[j].Close / b0)
			if !finite(v) || v <= 0 {
				return nil, fmt.Errorf("marketdata: Ratio %s/%s: invalid ratio on %s", s.symbol(), other.symbol(), da.Format(time.DateOnly))
			}
			pts = append(pts, Point{Date: da, Close: v})
			i++
			j++
		}
	}
	if len(pts) < 2 {
		return nil, fmt.Errorf("marketdata: Ratio %s/%s: only %d shared quote date(s) (need at least 2; try Resample(Monthly) first)",
			s.symbol(), other.symbol(), len(pts))
	}
	start, end := pts[0].Date, pts[len(pts)-1].Date
	for _, x := range []*Series{s, other} {
		if jn, ok := x.junctionIn(start, end); ok {
			return nil, fmt.Errorf("marketdata: Ratio %s/%s: %s definition junction on %s",
				s.symbol(), other.symbol(), x.symbol(), jn.Format(time.DateOnly))
		}
	}
	out := &Series{
		Symbol:   s.symbol() + "@ratio(" + other.symbol() + ")",
		Name:     s.symbol() + " / " + other.symbol(),
		Source:   "composite",
		Kind:     KindPrice,
		Points:   pts,
		Warnings: append(s.DataWarnings(), other.DataWarnings()...),
	}
	out.inheritProvenance(s)
	out.inheritProvenance(other)
	return out, nil
}

func requirePriceSeries(op string, s *Series) error {
	if s.Len() == 0 {
		return fmt.Errorf("marketdata: %s: empty series", op)
	}
	if s.isRate() {
		return fmt.Errorf("marketdata: %s %s: annualized rate level, not a price or cash index (use Accrue or CashIndex first)", op, s.symbol())
	}
	if s.Kind == KindPriceIndex {
		return fmt.Errorf("marketdata: %s %s: consumer price index, not an investable price or cash series", op, s.symbol())
	}
	return nil
}

func kindLabel(k SeriesKind) string {
	if k == KindPrice {
		return "price"
	}
	return string(k)
}

// priceIndexCurrency returns the implicit currency of a known bundled inflation
// index so a synthetic target (^HICP-FR@plus(3)) carries its consumption-area
// currency when evaluated in a single-currency portfolio.
func priceIndexCurrency(symbol string) string {
	base, _ := SplitSim(symbol)
	s := strings.ToUpper(strings.TrimSpace(base))
	switch {
	case strings.HasPrefix(s, "^HICP"):
		return "EUR"
	case strings.HasPrefix(s, "^CPI-US"):
		return "USD"
	default:
		return ""
	}
}
