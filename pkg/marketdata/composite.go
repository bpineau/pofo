package marketdata

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/bpineau/pofo/pkg/datasets"
)

// MaxCompositeLength and MaxCompositeOps bound composite identifiers so user
// and URL inputs stay compact, flat, and cheap to evaluate.
const (
	MaxCompositeLength = 160
	MaxCompositeOps    = 4
)

// CompositeOpKind identifies one operator in a composite series pipeline.
type CompositeOpKind string

// Supported operators in composite series identifiers (see [ParseComposite]).
const (
	OpPlus   CompositeOpKind = "plus"   // @plus(<pct>): compound fixed annual return on a level series (synthetic target)
	OpFee    CompositeOpKind = "fee"    // @fee(<pct>): subtract constant annual fee drag
	OpReal   CompositeOpKind = "real"   // @real(<cpi-id>): deflate by price index
	OpExcess CompositeOpKind = "excess" // @excess(<cash-id>): excess return over cash
	OpHedge  CompositeOpKind = "hedge"  // @hedge(<CCY>[~from=<id>][~to=<id>]): currency-hedged return
	OpLever  CompositeOpKind = "lever"  // @lever(<k>[~cash=<id>][~spread=<pct>]): constant-multiple leverage
	OpRatio  CompositeOpKind = "ratio"  // @ratio(<other-id>): relative strength curve
	OpCash   CompositeOpKind = "cash"   // @cash[(ACT360|ACT365|ACT36525)]: accrue rate level into cash index
)

// CompositeOp is one parsed stage in a [CompositeExpr] pipeline.
//
// Text identifiers state annual percentages (e.g. "@plus(3)", "@fee(0.25)",
// "~spread=0.5"), matching portfolio text files; the parsed Go struct converts
// every annual rate to a FRACTION (0.03, 0.0025, 0.005) matching the rest of
// the Go API.
type CompositeOp struct {
	// Kind selects the transformation applied at this stage.
	Kind CompositeOpKind
	// Rate holds the annual percentage parameter converted to a FRACTION per
	// year: target spread for OpPlus (in [-0.50, 0.50]), fee drag for OpFee
	// (in [0, 0.20]), or borrow spread for OpLever (in [0, 0.20]).
	Rate float64
	// Multiple holds the target exposure multiplier k in [0, 5] for OpLever.
	Multiple float64
	// Ref holds the single leaf identifier argument for OpReal, OpExcess,
	// OpRatio, or the optional "~cash=<id>" override on OpLever.
	Ref string
	// Currency holds the 3-letter uppercase ISO currency code for OpHedge.
	Currency string
	// FromCash holds the optional "~from=<id>" funding cash leaf for OpHedge.
	FromCash string
	// ToCash holds the optional "~to=<id>" target cash leaf for OpHedge.
	ToCash string
	// DayCount holds the optional day-count override for OpCash (empty uses
	// the rate symbol's registered convention from [RateDayCount]).
	DayCount DayCount
}

// CompositeExpr is a parsed left-to-right series composition pipeline
// (<leaf-id>@<op>[@<op>...]), produced by [ParseComposite].
type CompositeExpr struct {
	// Raw is the exact composite expression string passed to ParseComposite.
	Raw string
	// Base is the atomic leaf identifier that starts the pipeline.
	Base string
	// Ops is the ordered list of 1 to MaxCompositeOps operations applied left
	// to right.
	Ops []CompositeOp
}

// IsComposite reports whether id uses the composite series identifier syntax
// (contains an "@" operator separator). Use [ParseComposite] to validate and
// inspect the expression.
func IsComposite(id string) bool {
	return strings.ContainsRune(id, '@')
}

// ParseComposite parses and validates a composite series identifier of the
// form <leaf-id>@<op>[@<op>...] with 1 to 4 left-to-right operators and no
// nesting (no operator argument may contain "@").
//
// Supported operators (annual rates in percent in text, stored as fractions
// in [CompositeOp.Rate]):
//
//   - @plus(<pct>)                         pct in [-50, 50]
//   - @fee(<pct>)                          pct in [0, 20]
//   - @real(<cpi-id>)
//   - @excess(<cash-id>)
//   - @hedge(<CCY>[~from=<id>][~to=<id>])  CCY is a 3-letter ISO code
//   - @lever(<k>[~cash=<id>][~spread=<pct>]) k in [0, 5], spread in [0, 20]
//   - @ratio(<other-id>)
//   - @cash or @cash(ACT360|ACT365|ACT36525)
//
// Identifiers exceeding [MaxCompositeLength] bytes, containing whitespace,
// control characters, path separators, URL/portfolio delimiters, nested "@",
// unknown operators, or out-of-range parameters are rejected with an error.
func ParseComposite(id string) (*CompositeExpr, error) {
	if id == "" {
		return nil, fmt.Errorf("marketdata: empty composite identifier")
	}
	if len(id) > MaxCompositeLength {
		return nil, fmt.Errorf("marketdata: composite identifier exceeds %d-byte limit (%d bytes)", MaxCompositeLength, len(id))
	}
	if !strings.ContainsRune(id, '@') {
		return nil, fmt.Errorf("marketdata: %q is not a composite identifier (missing '@')", id)
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		if c <= 0x20 || c >= 0x7f {
			return nil, fmt.Errorf("marketdata: composite identifier %q contains whitespace or non-ASCII characters", id)
		}
	}
	parts := strings.Split(id, "@")
	if len(parts)-1 > MaxCompositeOps {
		return nil, fmt.Errorf("marketdata: composite identifier %q has %d operators (max %d)", id, len(parts)-1, MaxCompositeOps)
	}
	base := parts[0]
	if err := validCompositeLeaf(base); err != nil {
		return nil, fmt.Errorf("marketdata: composite base %q: %w", base, err)
	}
	ops := make([]CompositeOp, 0, len(parts)-1)
	for _, seg := range parts[1:] {
		op, err := parseCompositeOp(seg)
		if err != nil {
			return nil, fmt.Errorf("marketdata: composite %q: %w", id, err)
		}
		ops = append(ops, op)
	}
	return &CompositeExpr{Raw: id, Base: base, Ops: ops}, nil
}

// LeafIDs returns all distinct atomic leaf identifiers referenced by e (the
// base identifier followed by any explicit CPI, cash, or ratio leaf arguments),
// in order of first appearance. Every element is guaranteed not to contain "@".
func (e *CompositeExpr) LeafIDs() []string {
	if e == nil {
		return nil
	}
	seen := make(map[string]bool, 1+len(e.Ops))
	var out []string
	add := func(id string) {
		if id == "" || seen[id] {
			return
		}
		seen[id] = true
		out = append(out, id)
	}
	add(e.Base)
	for _, op := range e.Ops {
		add(op.Ref)
		add(op.FromCash)
		add(op.ToCash)
	}
	return out
}

// HasSyntheticTarget reports whether e contains an [OpPlus] stage, which
// synthesizes an uninvestable target curve (e.g. CPI + 3 %/yr) suitable as a
// benchmark rather than a portfolio holding.
func (e *CompositeExpr) HasSyntheticTarget() bool {
	if e == nil {
		return false
	}
	for _, op := range e.Ops {
		if op.Kind == OpPlus {
			return true
		}
	}
	return false
}

// DisplayName formats a human-readable label for e starting from baseName
// (e.g. "IWDA (EUR-hedged)", "French HICP (+3%/yr)").
func (e *CompositeExpr) DisplayName(baseName string) string {
	if e == nil {
		return baseName
	}
	name := strings.TrimSpace(baseName)
	if name == "" {
		name = e.Base
	}
	for _, op := range e.Ops {
		switch op.Kind {
		case OpCash:
			if op.DayCount != "" {
				name = fmt.Sprintf("%s (cash index, %s)", name, op.DayCount)
			} else {
				name = fmt.Sprintf("%s (cash index)", name)
			}
		case OpPlus:
			name = fmt.Sprintf("%s (%+.4g%%/yr)", name, op.Rate*100)
		case OpFee:
			name = fmt.Sprintf("%s (-%.4g%%/yr fee)", name, op.Rate*100)
		case OpReal:
			name = fmt.Sprintf("%s (real, %s)", name, op.Ref)
		case OpExcess:
			name = fmt.Sprintf("%s (excess over %s)", name, op.Ref)
		case OpHedge:
			name = fmt.Sprintf("%s (%s-hedged)", name, op.Currency)
		case OpLever:
			if op.Rate > 0 {
				name = fmt.Sprintf("%s (%.4gx levered, +%.4g%% spread)", name, op.Multiple, op.Rate*100)
			} else {
				name = fmt.Sprintf("%s (%.4gx levered)", name, op.Multiple)
			}
		case OpRatio:
			name = fmt.Sprintf("%s / %s", name, op.Ref)
		}
	}
	return name
}

// WithSim returns the expression string with the "SIM" suffix appended to
// price-asset leaves that do not already carry it, leaving rates, price
// indices, and bundled reference series untouched. Used by portfolio.SimFetchID
// so "#meta sim:on" extends asset leaves without mangling macro or cash leaves.
func (e *CompositeExpr) WithSim() string {
	if e == nil {
		return ""
	}
	var b strings.Builder
	b.WriteString(simLeaf(e.Base))
	for _, op := range e.Ops {
		b.WriteByte('@')
		switch op.Kind {
		case OpCash:
			b.WriteString("cash")
			if op.DayCount != "" {
				b.WriteByte('(')
				b.WriteString(dayCountToken(op.DayCount))
				b.WriteByte(')')
			}
		case OpPlus:
			fmt.Fprintf(&b, "plus(%s)", strconv.FormatFloat(op.Rate*100, 'f', -1, 64))
		case OpFee:
			fmt.Fprintf(&b, "fee(%s)", strconv.FormatFloat(op.Rate*100, 'f', -1, 64))
		case OpReal:
			fmt.Fprintf(&b, "real(%s)", op.Ref)
		case OpExcess:
			fmt.Fprintf(&b, "excess(%s)", simLeaf(op.Ref))
		case OpHedge:
			b.WriteString("hedge(")
			b.WriteString(op.Currency)
			if op.FromCash != "" {
				b.WriteString("~from=")
				b.WriteString(simLeaf(op.FromCash))
			}
			if op.ToCash != "" {
				b.WriteString("~to=")
				b.WriteString(simLeaf(op.ToCash))
			}
			b.WriteByte(')')
		case OpLever:
			b.WriteString("lever(")
			b.WriteString(strconv.FormatFloat(op.Multiple, 'f', -1, 64))
			if op.Ref != "" {
				b.WriteString("~cash=")
				b.WriteString(simLeaf(op.Ref))
			}
			if op.Rate > 0 {
				b.WriteString("~spread=")
				b.WriteString(strconv.FormatFloat(op.Rate*100, 'f', -1, 64))
			}
			b.WriteByte(')')
		case OpRatio:
			fmt.Fprintf(&b, "ratio(%s)", simLeaf(op.Ref))
		}
	}
	return b.String()
}

func simLeaf(id string) string {
	if id == "" {
		return id
	}
	if _, already := SplitSim(id); already {
		return id
	}
	if IsRate(id) || IsPriceIndex(id) {
		return id
	}
	// Bundled reference series (SP500-USD, EURCASH-EUR, TBILL-3M, ...) have no
	// SIM form; only quoted assets (or catalog assets) get suffixed.
	if _, found, _ := ReadSimdataFS(datasets.Refdata(), id); found {
		return id
	}
	if e, ok := catalogByID()[CanonicalID(id)]; ok && e.Source == "index" {
		return id
	}
	return id + "SIM"
}

func validCompositeLeaf(id string) error {
	if id == "" {
		return fmt.Errorf("empty leaf identifier")
	}
	if strings.Contains(id, "..") {
		return fmt.Errorf("invalid leaf identifier %q: '..' is forbidden", id)
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		if c <= 0x20 || c >= 0x7f {
			return fmt.Errorf("invalid leaf identifier %q: non-ASCII or whitespace", id)
		}
		switch c {
		case '@', '(', ')', '~', '=', '/', '\\', ':', ',', '!', '#', ';', '+', '"', '\'', '?', '&', '*', '<', '>', '|':
			return fmt.Errorf("invalid leaf identifier %q: character %q is not allowed", id, c)
		}
	}
	return nil
}

func parseCompositeFloat(s, field string) (float64, error) {
	if s == "" {
		return 0, fmt.Errorf("empty %s", field)
	}
	if strings.HasPrefix(s, "+") {
		return 0, fmt.Errorf("invalid %s %q: omit leading '+'", field, s)
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, fmt.Errorf("invalid %s %q", field, s)
	}
	return v, nil
}

func parseDayCountToken(tok string) (DayCount, error) {
	switch strings.ToUpper(tok) {
	case "ACT360":
		return Actual360, nil
	case "ACT365":
		return Actual365, nil
	case "ACT36525":
		return Actual36525, nil
	default:
		return "", fmt.Errorf("unknown day-count %q (choose ACT360, ACT365, or ACT36525)", tok)
	}
}

func dayCountToken(dc DayCount) string {
	switch dc {
	case Actual360:
		return "ACT360"
	case Actual365:
		return "ACT365"
	case Actual36525:
		return "ACT36525"
	default:
		return string(dc)
	}
}

func validCurrencyCode(s string) (string, error) {
	if len(s) != 3 {
		return "", fmt.Errorf("currency %q must be a 3-letter ISO code (e.g. EUR, USD)", s)
	}
	u := strings.ToUpper(s)
	for i := 0; i < 3; i++ {
		if u[i] < 'A' || u[i] > 'Z' {
			return "", fmt.Errorf("currency %q must be a 3-letter ISO code (e.g. EUR, USD)", s)
		}
	}
	return u, nil
}

func parseCompositeOp(seg string) (CompositeOp, error) {
	if seg == "" {
		return CompositeOp{}, fmt.Errorf("empty operator after '@'")
	}
	if strings.EqualFold(seg, "cash") {
		return CompositeOp{Kind: OpCash}, nil
	}
	open := strings.IndexByte(seg, '(')
	if open <= 0 || seg[len(seg)-1] != ')' {
		return CompositeOp{}, fmt.Errorf("malformed operator %q (expected @op(arg) or @cash)", seg)
	}
	name := strings.ToLower(seg[:open])
	arg := seg[open+1 : len(seg)-1]
	if strings.ContainsAny(arg, "()") {
		return CompositeOp{}, fmt.Errorf("operator %q: nested parentheses are not allowed", seg)
	}
	switch CompositeOpKind(name) {
	case OpCash:
		if arg == "" {
			return CompositeOp{}, fmt.Errorf("@cash() takes no empty parentheses; use @cash or @cash(ACT360|ACT365|ACT36525)")
		}
		dc, err := parseDayCountToken(arg)
		if err != nil {
			return CompositeOp{}, fmt.Errorf("@cash: %w", err)
		}
		return CompositeOp{Kind: OpCash, DayCount: dc}, nil

	case OpPlus:
		pct, err := parseCompositeFloat(arg, "annual rate")
		if err != nil {
			return CompositeOp{}, fmt.Errorf("@plus: %w", err)
		}
		if pct < -50 || pct > 50 {
			return CompositeOp{}, fmt.Errorf("@plus(%s): annual rate %.4g %% outside [-50, 50]", arg, pct)
		}
		return CompositeOp{Kind: OpPlus, Rate: pct / 100}, nil

	case OpFee:
		pct, err := parseCompositeFloat(arg, "annual fee")
		if err != nil {
			return CompositeOp{}, fmt.Errorf("@fee: %w", err)
		}
		if pct < 0 || pct > 20 {
			return CompositeOp{}, fmt.Errorf("@fee(%s): annual fee %.4g %% outside [0, 20]", arg, pct)
		}
		return CompositeOp{Kind: OpFee, Rate: pct / 100}, nil

	case OpReal:
		if err := validCompositeLeaf(arg); err != nil {
			return CompositeOp{}, fmt.Errorf("@real: %w", err)
		}
		return CompositeOp{Kind: OpReal, Ref: arg}, nil

	case OpExcess:
		if err := validCompositeLeaf(arg); err != nil {
			return CompositeOp{}, fmt.Errorf("@excess: %w", err)
		}
		return CompositeOp{Kind: OpExcess, Ref: arg}, nil

	case OpRatio:
		if err := validCompositeLeaf(arg); err != nil {
			return CompositeOp{}, fmt.Errorf("@ratio: %w", err)
		}
		return CompositeOp{Kind: OpRatio, Ref: arg}, nil

	case OpHedge:
		tokens := strings.Split(arg, "~")
		ccy, err := validCurrencyCode(tokens[0])
		if err != nil {
			return CompositeOp{}, fmt.Errorf("@hedge: %w", err)
		}
		op := CompositeOp{Kind: OpHedge, Currency: ccy}
		for _, tok := range tokens[1:] {
			k, v, ok := strings.Cut(tok, "=")
			if !ok {
				return CompositeOp{}, fmt.Errorf("@hedge: malformed option %q (expected ~from=<id> or ~to=<id>)", tok)
			}
			switch strings.ToLower(k) {
			case "from":
				if op.FromCash != "" {
					return CompositeOp{}, fmt.Errorf("@hedge: duplicate ~from option")
				}
				if err := validCompositeLeaf(v); err != nil {
					return CompositeOp{}, fmt.Errorf("@hedge ~from: %w", err)
				}
				op.FromCash = v
			case "to":
				if op.ToCash != "" {
					return CompositeOp{}, fmt.Errorf("@hedge: duplicate ~to option")
				}
				if err := validCompositeLeaf(v); err != nil {
					return CompositeOp{}, fmt.Errorf("@hedge ~to: %w", err)
				}
				op.ToCash = v
			default:
				return CompositeOp{}, fmt.Errorf("@hedge: unknown option %q (supported: from, to)", k)
			}
		}
		return op, nil

	case OpLever:
		tokens := strings.Split(arg, "~")
		kVal, err := parseCompositeFloat(tokens[0], "leverage multiple")
		if err != nil {
			return CompositeOp{}, fmt.Errorf("@lever: %w", err)
		}
		if kVal < 0 || kVal > 5 {
			return CompositeOp{}, fmt.Errorf("@lever(%s): multiple %.4g outside [0, 5]", tokens[0], kVal)
		}
		op := CompositeOp{Kind: OpLever, Multiple: kVal}
		var seenSpread bool
		for _, tok := range tokens[1:] {
			key, val, ok := strings.Cut(tok, "=")
			if !ok {
				return CompositeOp{}, fmt.Errorf("@lever: malformed option %q (expected ~cash=<id> or ~spread=<pct>)", tok)
			}
			switch strings.ToLower(key) {
			case "cash":
				if op.Ref != "" {
					return CompositeOp{}, fmt.Errorf("@lever: duplicate ~cash option")
				}
				if err := validCompositeLeaf(val); err != nil {
					return CompositeOp{}, fmt.Errorf("@lever ~cash: %w", err)
				}
				op.Ref = val
			case "spread":
				if seenSpread {
					return CompositeOp{}, fmt.Errorf("@lever: duplicate ~spread option")
				}
				sp, err := parseCompositeFloat(val, "borrow spread")
				if err != nil {
					return CompositeOp{}, fmt.Errorf("@lever ~spread: %w", err)
				}
				if sp < 0 || sp > 20 {
					return CompositeOp{}, fmt.Errorf("@lever ~spread=%s: spread %.4g %% outside [0, 20]", val, sp)
				}
				op.Rate = sp / 100
				seenSpread = true
			default:
				return CompositeOp{}, fmt.Errorf("@lever: unknown option %q (supported: cash, spread)", key)
			}
		}
		return op, nil

	default:
		return CompositeOp{}, fmt.Errorf("unknown operator %q (supported: plus, fee, real, excess, hedge, lever, ratio, cash)", name)
	}
}

// maxMonthlyTailLag is the maximum tail lag (65 days) tolerated when a monthly
// CPI or bundled cash index trails a daily asset's latest quote. Within this
// lag, AdjustmentOptions{AllowExtrapolation: true} holds the last observation
// constant and records a Warning; a longer gap (e.g. a discontinued rate like
// ^EONIA) trims the composed series to the reference's end date instead of
// fabricating flat returns across years.
const maxMonthlyTailLag = 65 * 24 * time.Hour

// evalComposite evaluates a parsed composite series expression through c,
// memoizing the result in memory only (never in the disk quote cache).
func (c *Client) evalComposite(ctx context.Context, expr *CompositeExpr, opt FetchOptions) (*Series, error) {
	if opt.Raw {
		return nil, fmt.Errorf("%s: composite identifiers operate on total-return closes and cannot be combined with Raw", expr.Raw)
	}
	var memoKey string
	if opt.Simdata == nil {
		b, _ := json.Marshal(struct {
			Expr    string
			From    string
			To      string
			NoSim   bool
			Ccy     string
			NoConv  bool
			Exact   bool
			Offline bool
		}{
			Expr:    expr.Raw,
			From:    opt.From.Format(time.DateOnly),
			To:      opt.To.Format(time.DateOnly),
			NoSim:   opt.NoSim,
			Ccy:     opt.Currency,
			NoConv:  opt.NoConvert,
			Exact:   opt.ExactOnly,
			Offline: c.Offline || cacheOnly(ctx),
		})
		memoKey = "composite|" + string(b)
		if s, ok := c.memoizedContext(ctx, memoKey); ok {
			return s, nil
		}
	}

	hasHedge := false
	for _, op := range expr.Ops {
		if op.Kind == OpHedge {
			hasHedge = true
			break
		}
	}

	// Fetch the base leaf. When @hedge appears in the pipeline, keep the base
	// in its native currency so hedging operates on local returns; rates and
	// price indices also skip currency conversion until @cash / @plus converts
	// them to a price curve.
	baseOpt := FetchOptions{
		From:      opt.From,
		To:        opt.To,
		NoSim:     opt.NoSim,
		Simdata:   opt.Simdata,
		ExactOnly: opt.ExactOnly,
	}
	if !hasHedge && opt.Currency != "" && !IsRate(expr.Base) && !IsPriceIndex(expr.Base) {
		baseOpt.Currency = opt.Currency
		baseOpt.NoConvert = opt.NoConvert
	}
	baseSeries, err := c.loadCompositeLeaf(ctx, expr.Base, baseOpt)
	if err != nil {
		return nil, fmt.Errorf("%s: base %s: %w", expr.Raw, expr.Base, err)
	}
	baseName := baseSeries.Name
	if baseName == "" {
		baseName = baseSeries.Symbol
	}
	cur := baseSeries

	// Secondary leaves (cash, CPI) are fetched with an extra 95-day lead so
	// monthly series provide their prior month-end anchor at cur.First().Date.
	var refFrom time.Time
	if !opt.From.IsZero() {
		refFrom = opt.From.AddDate(0, 0, -95)
	}

	isRatioResult := false
	for _, op := range expr.Ops {
		isRatioResult = false
		switch op.Kind {
		case OpCash:
			if op.DayCount != "" {
				cur, err = cur.Accrue(op.DayCount)
			} else {
				cur, err = cur.Accrue()
			}
			if err != nil {
				return nil, fmt.Errorf("%s: %w", expr.Raw, err)
			}

		case OpPlus:
			cur, err = cur.AddAnnual(op.Rate)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", expr.Raw, err)
			}

		case OpFee:
			cur, err = cur.LessFee(op.Rate)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", expr.Raw, err)
			}

		case OpReal:
			cpi, lerr := c.loadCompositeLeaf(ctx, op.Ref, FetchOptions{
				From:      refFrom,
				To:        opt.To,
				NoSim:     opt.NoSim,
				Simdata:   opt.Simdata,
				ExactOnly: opt.ExactOnly,
			})
			if lerr != nil {
				return nil, fmt.Errorf("%s: @real(%s): %w", expr.Raw, op.Ref, lerr)
			}
			trimmed, adjOpt, cerr := clipToReference(cur, cpi)
			if cerr != nil {
				return nil, fmt.Errorf("%s: @real(%s): %w", expr.Raw, op.Ref, cerr)
			}
			cur, err = trimmed.Deflate(cpi, adjOpt)
			if err != nil {
				return nil, fmt.Errorf("%s: @real(%s): %w", expr.Raw, op.Ref, err)
			}

		case OpExcess:
			cash, lerr := c.resolveCashIndex(ctx, op.Ref, refFrom, opt)
			if lerr != nil {
				return nil, fmt.Errorf("%s: @excess(%s): %w", expr.Raw, op.Ref, lerr)
			}
			trimmed, adjOpt, cerr := clipToReference(cur, cash)
			if cerr != nil {
				return nil, fmt.Errorf("%s: @excess(%s): %w", expr.Raw, op.Ref, cerr)
			}
			cur, err = trimmed.Excess(cash, adjOpt)
			if err != nil {
				return nil, fmt.Errorf("%s: @excess(%s): %w", expr.Raw, op.Ref, err)
			}

		case OpHedge:
			var fromCash, toCash *Series
			if op.FromCash != "" {
				fromCash, err = c.resolveCashIndex(ctx, op.FromCash, refFrom, opt)
			} else {
				if cur.Currency == "" {
					return nil, fmt.Errorf("%s: @hedge(%s): base currency is unknown; pass ~from=<cash-id> explicitly", expr.Raw, op.Currency)
				}
				fromCash, err = c.defaultCashIndex(ctx, cur.Currency, refFrom)
			}
			if err != nil {
				return nil, fmt.Errorf("%s: @hedge(%s) funding leg: %w", expr.Raw, op.Currency, err)
			}
			if op.ToCash != "" {
				toCash, err = c.resolveCashIndex(ctx, op.ToCash, refFrom, opt)
				if err == nil && toCash.Currency != "" && toCash.Currency != op.Currency {
					err = fmt.Errorf("target cash %s is in %s, not %s", op.ToCash, toCash.Currency, op.Currency)
				}
			} else {
				toCash, err = c.defaultCashIndex(ctx, op.Currency, refFrom)
			}
			if err != nil {
				return nil, fmt.Errorf("%s: @hedge(%s) target leg: %w", expr.Raw, op.Currency, err)
			}
			trimmed, adjFrom, cerr := clipToReference(cur, fromCash)
			if cerr != nil {
				return nil, fmt.Errorf("%s: @hedge(%s) funding leg: %w", expr.Raw, op.Currency, cerr)
			}
			trimmed, adjTo, cerr := clipToReference(trimmed, toCash)
			if cerr != nil {
				return nil, fmt.Errorf("%s: @hedge(%s) target leg: %w", expr.Raw, op.Currency, cerr)
			}
			adjOpt := AdjustmentOptions{AllowExtrapolation: adjFrom.AllowExtrapolation || adjTo.AllowExtrapolation}
			cur, err = trimmed.Hedge(fromCash, toCash, adjOpt)
			if err != nil {
				return nil, fmt.Errorf("%s: @hedge(%s): %w", expr.Raw, op.Currency, err)
			}

		case OpLever:
			if op.Multiple == 1 && op.Ref == "" {
				cur, err = cur.Lever(nil, LeverOptions{Multiple: 1, Spread: op.Rate})
				if err != nil {
					return nil, fmt.Errorf("%s: @lever: %w", expr.Raw, err)
				}
				break
			}
			var cash *Series
			if op.Ref != "" {
				cash, err = c.resolveCashIndex(ctx, op.Ref, refFrom, opt)
			} else {
				if cur.Currency == "" {
					return nil, fmt.Errorf("%s: @lever: base currency is unknown; pass ~cash=<id> explicitly", expr.Raw)
				}
				cash, err = c.defaultCashIndex(ctx, cur.Currency, refFrom)
			}
			if err != nil {
				return nil, fmt.Errorf("%s: @lever cash leg: %w", expr.Raw, err)
			}
			trimmed, adjOpt, cerr := clipToReference(cur, cash)
			if cerr != nil {
				return nil, fmt.Errorf("%s: @lever cash leg: %w", expr.Raw, cerr)
			}
			cur, err = trimmed.Lever(cash, LeverOptions{
				Multiple:   op.Multiple,
				Spread:     op.Rate,
				Adjustment: adjOpt,
			})
			if err != nil {
				return nil, fmt.Errorf("%s: @lever: %w", expr.Raw, err)
			}

		case OpRatio:
			otherOpt := FetchOptions{
				From:      opt.From,
				To:        opt.To,
				NoSim:     opt.NoSim,
				Simdata:   opt.Simdata,
				Currency:  cur.Currency,
				ExactOnly: opt.ExactOnly,
			}
			other, lerr := c.loadCompositeLeaf(ctx, op.Ref, otherOpt)
			if lerr != nil {
				return nil, fmt.Errorf("%s: @ratio(%s): %w", expr.Raw, op.Ref, lerr)
			}
			cur, err = cur.Ratio(other)
			if err != nil {
				return nil, fmt.Errorf("%s: @ratio(%s): %w", expr.Raw, op.Ref, err)
			}
			isRatioResult = true
		}
	}

	cur = cur.Trim(opt.From, opt.To)
	if opt.Currency != "" && !isRatioResult && cur.Currency != opt.Currency {
		if cur.Currency == "" {
			return nil, fmt.Errorf("%s: composite states no currency to convert into %s: %w", expr.Raw, opt.Currency, ErrUnknownCurrency)
		}
		if opt.NoConvert {
			return nil, fmt.Errorf("%s is denominated in %s, not %s: %w", expr.Raw, cur.Currency, opt.Currency, ErrWrongCurrency)
		}
		cur, err = c.convertTo(ctx, cur, opt.Currency, opt.From)
		if err != nil {
			return nil, fmt.Errorf("%s: convert to %s: %w", expr.Raw, opt.Currency, err)
		}
	}

	out := cur.clone()
	out.Symbol = expr.Raw
	out.Name = expr.DisplayName(baseName)
	out.Source = "composite"
	if memoKey != "" {
		c.memoize(memoKey, out)
		if cached, ok := c.memoizedContext(ctx, memoKey); ok {
			return cached, nil
		}
	}
	return out, nil
}

// loadCompositeLeaf loads one atomic leaf identifier without ever opening a
// local filesystem path: bundled reference/index series first (when not SIM),
// then Client.FetchExtended.
func (c *Client) loadCompositeLeaf(ctx context.Context, id string, opt FetchOptions) (*Series, error) {
	if _, sim := SplitSim(id); !sim && !opt.Raw {
		s, err := Bundled(id)
		switch {
		case err == nil:
			return c.localTo(ctx, s, "the bundled file", opt)
		case !errors.Is(err, fs.ErrNotExist):
			return nil, err
		}
	}
	return c.FetchExtended(ctx, id, opt)
}

// resolveCashIndex loads id as a cash index: price/cash indices pass through,
// while annualized rate levels (KindRate) are accrued automatically using
// their registered market day-count convention via [Series.Accrue].
func (c *Client) resolveCashIndex(ctx context.Context, id string, from time.Time, opt FetchOptions) (*Series, error) {
	s, err := c.loadCompositeLeaf(ctx, id, FetchOptions{
		From:      from,
		To:        opt.To,
		NoSim:     opt.NoSim,
		Simdata:   opt.Simdata,
		ExactOnly: opt.ExactOnly,
	})
	if err != nil {
		return nil, err
	}
	if s.isRate() {
		return s.Accrue()
	}
	return s, nil
}

// defaultCashIndex returns the deep default money-market index for a currency,
// reusing bundled reference histories so offline evaluation works out of the
// box:
//
//   - USD: ^IRX (when cached/reachable) extended back by TBILL-3M (1934->),
//     accrued at ACT/360; falls back to TBILL-3M alone offline.
//   - EUR: EURCASH-EUR (1993-12->) extended back by DECASH-EUR (1959-12->).
//   - GBP: GBCASH-GBP (1977-12->).
//   - JPY: JPCASH-JPY (1985-06->).
//
// Any other currency returns an explicit error rather than fabricating a 0 %
// cash curve; pass an explicit cash leg (~from=, ~to=, or ~cash=) instead.
func (c *Client) defaultCashIndex(ctx context.Context, currency string, from time.Time) (*Series, error) {
	ccy := strings.ToUpper(strings.TrimSpace(currency))
	switch ccy {
	case "USD":
		tbill, err := Bundled("TBILL-3M")
		if err != nil {
			return nil, fmt.Errorf("default USD cash (TBILL-3M): %w", err)
		}
		rate := tbill
		if irx, ierr := c.fetch(ctx, "^IRX", from, fetchSpec{}); ierr == nil && irx != nil && irx.Len() >= 2 {
			rate = prependRateHistory(irx, tbill)
		}
		idx, err := rate.Accrue(Actual360)
		if err != nil {
			return nil, fmt.Errorf("default USD cash: %w", err)
		}
		idx.Symbol = "USD-CASH"
		idx.Currency = "USD"
		return idx, nil

	case "EUR":
		eur, err := Bundled("EURCASH-EUR")
		if err != nil {
			return nil, fmt.Errorf("default EUR cash (EURCASH-EUR): %w", err)
		}
		idx := eur.clone()
		if from.IsZero() || from.Before(eur.First().Date) {
			if de, derr := Bundled("DECASH-EUR"); derr == nil && de != nil {
				idx.SimulatedBefore = time.Time{}
				ExtendBack(idx, de)
			}
		}
		idx.Currency = "EUR"
		return idx, nil

	case "GBP":
		gbp, err := Bundled("GBCASH-GBP")
		if err != nil {
			return nil, fmt.Errorf("default GBP cash (GBCASH-GBP): %w", err)
		}
		idx := gbp.clone()
		idx.Currency = "GBP"
		return idx, nil

	case "JPY":
		jpy, err := Bundled("JPCASH-JPY")
		if err != nil {
			return nil, fmt.Errorf("default JPY cash (JPCASH-JPY): %w", err)
		}
		idx := jpy.clone()
		idx.Currency = "JPY"
		return idx, nil

	default:
		return nil, fmt.Errorf("no default cash index for currency %q (built-in defaults: USD, EUR, GBP, JPY); specify an explicit cash leg (~from=, ~to=, or ~cash=)", ccy)
	}
}

// prependRateHistory prepends older annualized rate observations from back
// strictly before front's first date without rescaling levels (rates are
// percent levels, not price indices).
func prependRateHistory(front, back *Series) *Series {
	if front.Len() == 0 {
		return back.clone()
	}
	if back.Len() == 0 || !back.First().Date.Before(front.First().Date) {
		return front.clone()
	}
	cut := front.First().Date
	var pts []Point
	for _, p := range back.Points {
		if p.Date.Before(cut) {
			pts = append(pts, p)
		}
	}
	if len(pts) == 0 {
		return front.clone()
	}
	pts = append(pts, front.Points...)
	out := front.clone()
	out.Points = pts
	out.Kind = KindRate
	return out
}

// clipToReference aligns base's date span to ref's coverage honestly:
//   - If base starts before ref, base is trimmed to ref's first date (never
//     extrapolating backwards) with an explicit warning.
//   - If base ends more than maxMonthlyTailLag after ref, base is trimmed to
//     ref's last date (never fabricating years of flat cash/CPI) with a warning.
//   - If base ends within maxMonthlyTailLag after ref (normal monthly CPI/cash
//     publication lag), AllowExtrapolation is returned so the underlying
//     primitive holds the last level constant and records its own Warning.
func clipToReference(base, ref *Series) (*Series, AdjustmentOptions, error) {
	if base.Len() < 2 {
		return nil, AdjustmentOptions{}, fmt.Errorf("base series %s has fewer than 2 points", base.symbol())
	}
	if ref.Len() == 0 {
		return nil, AdjustmentOptions{}, fmt.Errorf("reference series %s is empty", ref.symbol())
	}
	start, end := base.First().Date, base.Last().Date
	var warns []string
	if start.Before(ref.First().Date) {
		warns = append(warns, fmt.Sprintf("%s trimmed to %s start (%s)", base.symbol(), ref.symbol(), ref.First().Date.Format(time.DateOnly)))
		start = ref.First().Date
	}
	var adjOpt AdjustmentOptions
	if !knowsLevelAt(ref.Last().Date, end) {
		if end.Sub(ref.Last().Date) > maxMonthlyTailLag {
			warns = append(warns, fmt.Sprintf("%s trimmed to %s end (%s)", base.symbol(), ref.symbol(), ref.Last().Date.Format(time.DateOnly)))
			end = ref.Last().Date
		} else {
			adjOpt.AllowExtrapolation = true
		}
	}
	out := base
	if len(warns) > 0 {
		out = base.Trim(start, end)
		if out.Len() < 2 {
			return nil, AdjustmentOptions{}, fmt.Errorf("insufficient overlap between %s (%s to %s) and %s (%s to %s)",
				base.symbol(), base.First().Date.Format(time.DateOnly), base.Last().Date.Format(time.DateOnly),
				ref.symbol(), ref.First().Date.Format(time.DateOnly), ref.Last().Date.Format(time.DateOnly))
		}
		out = out.clone()
		out.Warnings = append(out.Warnings, warns...)
	}
	return out, adjOpt, nil
}
