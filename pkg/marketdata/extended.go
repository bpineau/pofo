package marketdata

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/bpineau/pofo/pkg/datasets"
)

// DefaultCacheDir returns the standard per-user cache directory for pofo
// downloads ("~/Library/Caches/pofo" on macOS, "~/.cache/pofo" on Linux),
// the same directory the pofo CLI uses, so a library consumer and the CLI
// share their cache. It falls back to "data" in the current directory when
// the user cache directory cannot be determined.
func DefaultCacheDir() string {
	if c, err := os.UserCacheDir(); err == nil {
		return filepath.Join(c, "pofo")
	}
	return "data"
}

// FetchOptions parameterizes Client.FetchExtended. The zero value keeps
// every default: full available history, SIM suffixes honored against the
// simulated histories embedded in the binary, no currency conversion.
type FetchOptions struct {
	// From is the history depth requested from the sources (the zero time
	// requests everything). The returned series may still start later, when
	// quotes only begin later, or earlier, when a deeper download is
	// already cached.
	From time.Time

	// To clamps the end of the returned series; the zero time keeps every
	// point through today.
	To time.Time

	// NoSim disables the SIM-suffix convention: "VOOSIM" is then fetched
	// as "VOO", real quotes only, with no history extension.
	NoSim bool

	// Simdata is the source of the simulated histories used to extend a
	// SIM asset. Nil uses the series embedded in the binary
	// (datasets.Simdata); use os.DirFS for a development directory.
	Simdata fs.FS

	// Currency converts the series into this quote currency using daily FX
	// crosses (see Client.ConvertCurrency); empty keeps the native
	// currency. A fetched series whose source states no currency passes
	// through unchanged with a Client.Logf warning naming it; Client.Load
	// refuses the same request on a bundled or file series whose currency
	// is unknown (ErrUnknownCurrency).
	Currency string

	// Raw asks for unadjusted closes: split-adjusted but with dividends
	// NOT reinvested (the price actually traded), instead of the default
	// adjusted (total-return) closes. Pair it with Series.Dividends to
	// account for income separately. Raw combined with a SIM suffix is an
	// error: simulated histories are total-return by construction.
	Raw bool

	// NoConvert, with Currency set, demands the native quote line: the
	// resolution is restricted to listings quoted in Currency and the
	// fetch fails with ErrWrongCurrency when none exists, instead of
	// converting a twin listing through FX crosses. Callers that merge
	// incremental fetches into a persistent series want this: converted
	// twin closes never splice cleanly into a native history. Without
	// Currency it is a no-op.
	NoConvert bool

	// ExactOnly forbids adopting an instrument matched by NAME instead of
	// by identifier: a ticker then resolves only to listings of that same
	// ticker (IWDA, IWDA.AS, IWDA.L) and the name-searched fallbacks (an FT
	// or Morningstar entry found by full text) are skipped, so a typo fails
	// instead of quoting, and caching, an unrelated fund. An ISIN request is
	// unaffected: every source is then queried with the ISIN itself, which
	// is an identifier and not a name (PlausibleID rejects a wrong check
	// digit before it gets that far). Callers that accept identifiers from
	// untrusted hands want this; the CLI, whose user can read the resolution
	// line and retry, leaves it off and keeps the fuzzy convenience.
	ExactOnly bool
}

// FetchExtended fetches an asset the way the pofo CLI does: Fetch, then for
// "…SIM" identifiers (see SplitSim) the history extension, splicing the
// bundled simulated series or else a known long-history proxy (ProxySymbol,
// a total-return series itself fetched extended and converted into the
// asset's quote currency) in front of the real quotes, then the optional conversion into a target
// currency. Real quotes always take precedence wherever they exist;
// Series.SimulatedBefore marks the frontier. Progress and degradations
// (unreadable simdata, unavailable proxy, FX rates held flat before their
// history) are reported through Client.Logf. When the real quotes cannot be
// read at all, a SIM identifier with a bundled history is served from it
// alone, under the same currency contract (stated, converted, or refused
// under NoConvert) as the quotes it stands in for.
//
// Plain identifiers skip the extension: FetchExtended("VOO", …) behaves
// like Fetch plus the window and currency handling, and bundled reference
// series ("EURCASH-EUR", "SP500-USD", "TBILL-3M", …) are served from the
// embedded refdata bundle when Raw is false, so bare identifiers and
// composite leaves resolve identically through this single entry point.
// Composite identifiers ("IWDASIM@hedge(EUR)", "^HICP-FR@plus(3)", see
// [ParseComposite]) are evaluated here too and memoized in memory only (never
// written to the disk quote cache).
//
// As with [Client.Fetch], memoized reads share capacity-clipped read-only
// Points slices with the client's in-memory cache; do not mutate Points
// elements in place without calling [Series.Clone] first.
func (c *Client) FetchExtended(ctx context.Context, id string, opt FetchOptions) (*Series, error) {
	return c.coalesced(ctx, id, opt)
}

func (c *Client) fetchExtended(ctx context.Context, id string, opt FetchOptions) (*Series, error) {
	if IsComposite(id) {
		expr, err := ParseComposite(id)
		if err != nil {
			return nil, err
		}
		return c.evalComposite(ctx, expr, opt)
	}
	base, wantSim := SplitSim(id)
	if opt.NoSim {
		wantSim = false
	}
	if opt.Raw && wantSim {
		return nil, fmt.Errorf("%s: raw closes cannot be SIM-extended (simulated histories are total-return); set NoSim or drop Raw", id)
	}
	spec := fetchSpec{raw: opt.Raw, exactOnly: opt.ExactOnly}
	if opt.NoConvert && opt.Currency != "" {
		spec.wantCurrency, spec.nativeOnly = opt.Currency, true
	}
	if !wantSim {
		if !opt.Raw {
			if ref, rerr := c.bundledRefdata(ctx, base, opt); rerr != nil {
				return nil, rerr
			} else if ref != nil {
				return ref, nil
			}
		}
		s, err := c.fetch(ctx, base, opt.From, spec)
		if err != nil {
			return nil, err
		}
		// Under NoConvert the series is guaranteed native (or of unknown
		// currency): nothing to convert.
		if !opt.NoConvert {
			if s, err = c.convertTo(ctx, s, opt.Currency, opt.From); err != nil {
				return nil, err
			}
		}
		return s.Trim(time.Time{}, opt.To), nil
	}

	simdata := opt.Simdata
	if simdata == nil {
		simdata = datasets.Simdata()
	}
	canonical := CanonicalID(base)
	sim, simOK, simErr := ReadSimdataFS(simdata, canonical)
	if simErr != nil {
		c.Logf("warning: simdata %s unreadable: %v", canonical, simErr)
	}
	if simOK {
		sim = sim.Trim(opt.From, time.Time{})
		simOK = len(sim.Points) >= 2
	}
	s, err := c.fetch(ctx, base, opt.From, spec)
	if err != nil {
		if simOK {
			return c.simOnly(ctx, sim, canonical, base, err, opt)
		}
		return nil, err
	}
	// The client memoizes series by symbol: work on a copy so that the
	// extension never leaks into the bare (real-data-only) variant of the
	// same asset. ExtendBack allocates a fresh Points slice.
	cp := *s
	s = &cp
	if simOK && ExtendBack(s, sim) {
		// This file describes the same target, so its recorded real quote
		// frontier remains evidence even when today's download starts later.
		// A generic proxy's own real quotes are not evidence about the target.
		if !sim.SimulatedBefore.IsZero() && sim.SimulatedBefore.Before(s.SimulatedBefore) {
			s.SimulatedBefore = sim.SimulatedBefore
		}
		s.ProxySymbol = "simdata"
		c.Logf("%s: history extended via simdata starting %s",
			canonical, s.First().Date.Format("2006-01-02"))
	}
	// Only bother with a proxy when at least six months are missing.
	if s.SimulatedBefore.IsZero() && s.First().Date.After(opt.From.AddDate(0, 6, 0)) {
		proxySym, ok := ProxySymbol(canonical)
		if !ok {
			proxySym, ok = ProxySymbol(s.Symbol)
		}
		if ok {
			ps, perr := c.proxyHistory(ctx, proxySym, s.Currency, opt.From, simdata)
			if perr != nil {
				c.Logf("warning: proxy %s for %s unavailable: %v", proxySym, s.Symbol, perr)
			} else if ExtendBack(s, ps) {
				c.Logf("%s: history extended via %s starting %s",
					s.Symbol, proxySym, s.First().Date.Format("2006-01-02"))
			}
		}
	}
	if !opt.NoConvert {
		if s, err = c.convertTo(ctx, s, opt.Currency, opt.From); err != nil {
			return nil, err
		}
	}
	return s.Trim(time.Time{}, opt.To), nil
}

// bundledRefdata serves an embedded reference series (pkg/datasets/refdata:
// EURCASH-EUR, SP500-USD, TBILL-3M, ...) offline with opt's window and
// currency contract, returning (nil, nil) for catalog assets or unknown ids so
// normal fetch resolution handles them.
func (c *Client) bundledRefdata(ctx context.Context, id string, opt FetchOptions) (*Series, error) {
	canonical := CanonicalID(id)
	if _, isAsset := catalogByID()[canonical]; isAsset {
		return nil, nil
	}
	s, found, err := ReadSimdataFS(datasets.Refdata(), id)
	if err != nil {
		return nil, fmt.Errorf("marketdata: bundled %s: %w", canonical, err)
	}
	if !found {
		return nil, nil
	}
	s.Symbol, s.Source, s.Currency = canonical, "refdata", refdataCurrency(id)
	if s.Kind == KindPrice {
		s.Kind = kindForSymbol(s.Symbol)
	}
	return c.localTo(ctx, s, "the bundled file", opt)
}

// simOnly serves a SIM request from its bundled history alone, when the real
// quotes could not be read (fetchErr). The file is in the asset's quote
// currency, the catalog's, and it goes through the same currency contract as
// the quotes it stands in for: converted into opt.Currency, or refused with
// ErrWrongCurrency under NoConvert when that is not its own. A currency
// nothing states is refused (ErrUnknownCurrency) when one was asked, never
// passed off unconverted as the requested one.
func (c *Client) simOnly(ctx context.Context, sim *Series, canonical, base string, fetchErr error, opt FetchOptions) (*Series, error) {
	cp := *sim
	sim = &cp
	if sim.Currency == "" {
		sim.Currency = catalogByID()[canonical].Currency
	}
	if opt.Currency != "" {
		switch {
		case sim.Currency == "":
			return nil, fmt.Errorf("%s unavailable (%v), and its simulated history states no currency to convert into %s: %w",
				base, fetchErr, opt.Currency, ErrUnknownCurrency)
		case opt.NoConvert && sim.Currency != opt.Currency:
			return nil, fmt.Errorf("%s unavailable (%v), and its simulated history is in %s, not %s: %w",
				base, fetchErr, sim.Currency, opt.Currency, ErrWrongCurrency)
		}
	}
	warning := fmt.Sprintf("%s real quotes unavailable; using bundled history only (ends %s)", base, sim.Last().Date.Format(time.DateOnly))
	sim.Warnings = appendWarning(sim.DataWarnings(), warning)
	c.Logf("warning: %s (%v)", warning, fetchErr)
	markSimdataProvenance(sim)
	sim.ProxySymbol = "simdata"
	if !opt.NoConvert {
		var err error
		if sim, err = c.convertTo(ctx, sim, opt.Currency, opt.From); err != nil {
			return nil, err
		}
	}
	return sim.Trim(time.Time{}, opt.To), nil
}

// proxyHistory fetches the proxy symbol sym for an asset quoted in currency,
// converted into it: ExtendBack keeps only the proxy's returns, and a USD
// index spliced under a EUR line would pass its dollar moves for euro ones.
// A proxy with a longer history of its own (a bundled reconstruction, a
// catalog index, another proxied fund) is fetched extended, SIM suffix and
// catalog resolution included; any other is read as the exact quote line it
// names, so a catalog alias cannot swap the US GDX (2006) for its UCITS
// namesake (2015).
func (c *Client) proxyHistory(ctx context.Context, sym, currency string, from time.Time, simdata fs.FS) (*Series, error) {
	quote, _, _ := majorUnit(currency)
	_, bundled, _ := ReadSimdataFS(simdata, sym)
	_, chained := ProxySymbol(sym)
	if bundled || chained || isIndexAsset(CanonicalID(sym)) {
		return c.FetchExtended(ctx, sym+"SIM", FetchOptions{From: from, Currency: quote, Simdata: simdata})
	}
	ps, err := c.History(ctx, sym, from)
	if err != nil {
		return nil, err
	}
	return c.convertTo(ctx, ps, quote, from)
}

// convertTo reprices s into currency via ConvertCurrency. It is a no-op
// when currency is empty or already the series' own. A series that reports
// no currency (a quote source that states none) is returned unconverted with
// a Logf warning naming it, never in silence; FX rates missing at the start
// of the window are held flat with a Logf warning.
func (c *Client) convertTo(ctx context.Context, s *Series, currency string, from time.Time) (*Series, error) {
	if currency == "" || s.Currency == currency {
		return s, nil
	}
	if s.Currency == "" {
		c.Logf("warning: %s states no currency, left unconverted rather than converted into %s", s.Symbol, currency)
		return s, nil
	}
	out, extrapolated, err := c.ConvertCurrency(ctx, s, currency, from)
	if err != nil {
		return nil, err
	}
	if !extrapolated.IsZero() {
		c.Logf("warning: %s: FX rate %s→%s unavailable before %s, held constant earlier",
			s.Symbol, s.Currency, currency, extrapolated.Format("2006-01-02"))
	}
	return out, nil
}
