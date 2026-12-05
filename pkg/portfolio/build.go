package portfolio

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/bpineau/pofo/pkg/marketdata"
)

// MixedCurrenciesError is returned by Build when holdings quote in different
// currencies and AllowMixedCurrency is false.
type MixedCurrenciesError struct {
	Portfolio  string   // Portfolio is the Spec.Name that failed currency validation.
	Currencies []string // Currencies lists the sorted distinct ISO currency codes found.
}

// Error implements the error interface.
func (e *MixedCurrenciesError) Error() string {
	return fmt.Sprintf("portfolio %s: mixed currencies (%s); convert every holding to one currency first or set AllowMixedCurrency",
		e.Portfolio, strings.Join(e.Currencies, ", "))
}

// BuildOptions supplies the environment Build needs beyond the parsed spec.
// Fetch is required; everything else is optional.
type BuildOptions struct {
	// Fetch returns the price series of one holding identifier, typically
	// a closure over marketdata.Client.FetchExtended so SIM extension and
	// currency conversion are applied per asset.
	Fetch func(id string) (*marketdata.Series, error)

	// Fees returns an asset's TER as a fraction per year (0.002 = 0.20 %/yr)
	// when the file does not declare one, typically marketdata.Client.Fees on
	// the bare identifier. Nil leaves undeclared TERs unknown (negative), which
	// Simulate accepts: asset TERs are informational, already net in prices.
	Fees func(id string) (float64, bool)

	// Cash is the financing/deposit rate series used when the spec
	// declares leverage, in annualized percent levels (e.g. ^IRX). Nil
	// means a flat 0 % rate.
	Cash *marketdata.Series

	// BorrowSpread is the default spread over the cash rate paid on
	// borrowed money, as a fraction per year (0.01 = 1 %/yr), applied when
	// the spec does not set "#meta borrow-spread". The pofo CLI uses 0.01.
	BorrowSpread float64

	// BaseCurrency is the currency the fetched series are expected to be
	// quoted in. When set, holdings whose currency is unknown are rejected
	// unless AllowMixedCurrency is true (in which case a warning is recorded).
	BaseCurrency string

	// AllowMixedCurrency opts out of Build's default strict currency check.
	// By default (false), Build rejects mixed currencies across holdings and
	// rejects an unknown holding currency when BaseCurrency is set, preventing
	// unconverted multi-currency prices from being summed 1:1. Set true only
	// when intentionally combining unconverted series (warnings are still
	// recorded on Portfolio.Warnings).
	AllowMixedCurrency bool
}

// Build resolves a parsed Spec into a Portfolio ready for Simulate: each
// holding's series comes through opt.Fetch, a TER missing from the file is
// looked up via opt.Fees, and the spec's directives (capital, periodic
// flows, leverage, envelope fees) are carried over. Data quality remarks
// (unknown or mixed currencies) accumulate in Portfolio.Warnings. Build
// fails on the first holding Fetch cannot serve.
//
// When spec.Sim is set ("#meta sim:on"), Build fetches each holding through
// SimFetchID, i.e. its SIM (backcast-extended) variant, so a file need not
// suffix every line. A holding whose SIM fetch fails then falls back to its
// real quotes with a note in Portfolio.Warnings (see SimFetchID); explicit
// user-written "SIM" suffixes keep the stricter behavior of failing the
// build. The Asset.ID stays exactly as written in the file either way, so
// reports display the identifier the owner typed.
//
// Two spec fields intentionally stay with the caller: Spec.RebalanceDays
// (pass it, or a default when negative, to Simulate) and Spec.Optimize
// (run pkg/optimize and re-weight a copy if desired).
func Build(spec *Spec, opt BuildOptions) (*Portfolio, error) {
	if opt.Fetch == nil {
		return nil, fmt.Errorf("portfolio %s: BuildOptions.Fetch is required", spec.Name)
	}
	p := &Portfolio{Name: spec.Name, Warnings: slices.Clone(spec.Warnings)}
	if spec.EnvelopeFees > 0 {
		p.EnvelopeFees = spec.EnvelopeFees
	}
	if spec.Capital > 0 {
		p.Capital = spec.Capital
	}
	p.Contribute, p.Withdraw = spec.Contribute, spec.Withdraw
	if spec.Leverage {
		p.Leverage = true
		p.BorrowSpread = spec.BorrowSpread
		if p.BorrowSpread < 0 {
			p.BorrowSpread = opt.BorrowSpread
		}
		p.Cash = opt.Cash
	}
	currencies := map[string]bool{}
	for _, h := range spec.Holdings {
		fetchID := SimFetchID(h.ID, spec.Sim)
		s, err := opt.Fetch(fetchID)
		if err != nil && fetchID != h.ID {
			// "#meta sim:on" added the SIM suffix; the directive means "use
			// the backcast IF it exists", so a holding without one must not
			// fail the portfolio. Fall back to the asset's real quotes and
			// note it. Explicit user-written suffixes (fetchID == h.ID) keep
			// the stricter behavior: their error propagates.
			if real, rerr := opt.Fetch(h.ID); rerr == nil {
				s, err = real, nil
				p.Warnings = append(p.Warnings, fmt.Sprintf(
					"%s: no simulated history, using real quotes only", h.ID))
			}
		}
		if err != nil {
			return nil, fmt.Errorf("portfolio %s, asset %q: %w", spec.Name, h.ID, err)
		}
		if expr, perr := marketdata.ParseComposite(h.ID); perr == nil && expr.HasSyntheticTarget() {
			p.Warnings = append(p.Warnings, fmt.Sprintf(
				"%s: synthetic target (@plus), not an investable asset", h.ID))
		}
		fees := h.Fees // the file column takes precedence
		if fees < 0 && opt.Fees != nil {
			if ter, ok := opt.Fees(h.ID); ok {
				fees = ter
			}
		}
		p.Assets = append(p.Assets, Asset{
			ID:     h.ID,
			Symbol: s.Symbol,
			Name:   s.Name,
			Weight: h.Weight,
			Fees:   fees,
			Series: s,
		})
		if s.Currency != "" {
			currencies[s.Currency] = true
		} else if opt.BaseCurrency != "" {
			if !opt.AllowMixedCurrency {
				return nil, fmt.Errorf("portfolio %s, asset %q: unknown currency, cannot verify %s", spec.Name, h.ID, opt.BaseCurrency)
			}
			p.Warnings = append(p.Warnings, fmt.Sprintf(
				"%s: unknown currency, left unconverted", s.Symbol))
		}
	}
	if len(currencies) > 1 {
		list := make([]string, 0, len(currencies))
		for c := range currencies {
			list = append(list, c)
		}
		sort.Strings(list)
		if !opt.AllowMixedCurrency {
			return nil, &MixedCurrenciesError{Portfolio: spec.Name, Currencies: list}
		}
		p.Warnings = append(p.Warnings, fmt.Sprintf(
			"mixed currencies (%s), no FX conversion applied", strings.Join(list, ", ")))
	}
	return p, nil
}

// SimFetchID returns the identifier Build fetches for a holding written as
// id. With sim set ("#meta sim:on") it appends the "SIM" suffix so the
// backcast-extended history is spliced in, unless id already carries the
// suffix (marketdata.SplitSim detects it, so it is never double-suffixed).
// For composite identifiers (see marketdata.ParseComposite), only price-asset
// leaves are suffixed, leaving rates, price indices, and bundled reference
// series untouched. With sim false it returns id unchanged. Callers that
// pre-fetch series (the pofo CLI) key their cache by this same value so Build
// finds them.
func SimFetchID(id string, sim bool) string {
	if !sim {
		return id
	}
	if marketdata.IsComposite(id) {
		expr, err := marketdata.ParseComposite(id)
		if err != nil {
			return id
		}
		return expr.WithSim()
	}
	if _, already := marketdata.SplitSim(id); already {
		return id
	}
	return id + "SIM"
}
