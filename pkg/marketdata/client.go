package marketdata

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
	"unsafe"

	"github.com/bpineau/pofo/pkg/datasets"
)

const defaultUserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0 Safari/537.36"

// Client downloads price histories with an on-disk cache.
// The zero value is not usable; use NewClient.
type Client struct {
	// Controls optionally coalesces fetches and limits outgoing requests. Set
	// before concurrent use. Nil preserves the library's unrestricted behavior.
	Controls *Controls
	HTTP     *http.Client  // every request goes through it (timeouts included)
	CacheDir string        // on-disk quote cache; "" disables caching
	MaxAge   time.Duration // how long a cached download stays fresh

	// The base URLs of the sources, one per provider. NewClient sets the
	// public ones; a test points them at an httptest server.
	ChartBase       string // Yahoo chart API (daily and intraday bars)
	SearchBase      string // Yahoo search API (identifier resolution)
	StooqBase       string // Stooq CSV download
	FTBase          string // Financial Times markets data (fund NAVs)
	JustETFBase     string // justETF profiles (TERs)
	BoursoramaBase  string // Boursorama search (Morningstar id fallback; unused while MorningstarBase is empty)
	MorningstarBase string // Morningstar screener and NAV histories ("" disables Morningstar; disabled by default)
	IMGPBase        string // iM Global Partner official share-class NAVs
	EurostatBase    string // Eurostat API (^HICP-<geo>)
	FredBase        string // FRED CSV download (^CPI-US, dollar rates)
	FedBoardBase    string // Federal Reserve Board DDP (H.15 ^FEDFUNDS since 1954)
	DBnomicsBase    string // DBnomics API (ECB policy and money-market rates)
	NYFedBase       string // New York Fed markets API (dollar reference rates)
	ECBBase         string // ECB Data Portal (euro reference FX rates)
	CBOEBase        string // CBOE (^VIX history)
	AirfundBase     string // airfund.io delivery API (FCPE NAV histories)
	CookieBase      string // Yahoo cookie bootstrap host (fc.yahoo.com)

	UserAgent string                           // sent with every request
	Logf      func(format string, args ...any) // informational lines and warnings; never nil (NewClient sets a no-op)

	// RefreshInflation forces the bundled CPI/HICP deflators (^CPI-US,
	// ^HICP-<geo>) to be fetched from their live source instead of served
	// offline-first from the embedded snapshot. It is set during warmup so
	// "pofo -warmup" refreshes them; a normal run leaves it false and never
	// downloads them inline.
	RefreshInflation bool

	// Offline keeps the client off the network: it downloads nothing and
	// serves what is already local, the disk cache whatever its age and its
	// depth, then the snapshots bundled in the binary (the euro crosses, ^VIX,
	// the inflation indices, an FCPE's NAV, a catalog index, and through
	// FetchExtended the backcast behind a SIM identifier). A request nothing
	// local answers fails with an error wrapping ErrOffline, and a live-only
	// one (Intraday, a search) always does. It holds for every method, which
	// is why it lives on the Client rather than in FetchOptions.
	//
	// The cache is pofo's own (DefaultCacheDir, the CLI's -data): its file
	// format is private and changes without notice, so a caller that wants
	// cached quotes without the network sets Offline instead of reading it.
	Offline bool

	// MemoTTL bounds how long the per-process memoization keeps a series.
	// The memo exists to dedupe the same series inside one computation, not
	// to freeze it: its key pins the request window to the day, so without a
	// TTL a long-lived process (a served web UI, a daemon) would replay the
	// series it first downloaded until it exits, however often it asks. Zero
	// means no expiry, for callers that want a stable snapshot.
	MemoTTL time.Duration

	// MemoMaxBytes caps the approximate in-memory footprint (in bytes) of
	// memoized series. Positive values enforce that exact byte budget via LRU
	// eviction (a single series larger than the budget is not retained). Zero
	// uses a 4 MiB default when MemoTTL > 0, and stays unbounded when
	// MemoTTL == 0 so stable-snapshot callers keep their exact contract.
	// Negative values disable the byte cap explicitly.
	MemoMaxBytes int

	retryDelay time.Duration
	mu         sync.Mutex
	memo       map[string]memoEntry
	memoBytes  int
	memoSeq    uint64
	ecbRows    [][]string           // the ECB eurofxref-hist file, see ecbTable
	ecbRowsAt  time.Time            // when ecbRows was downloaded
	fees       map[string]feesEntry // TER cache, lazily loaded from fees.json
	authMu     sync.Mutex
	auth       *yahooAuth // cached Yahoo cookie+crumb, nil until first use
}

// NewClient returns a Client caching downloads under cacheDir. An empty
// cacheDir disables the disk cache entirely (series, resolutions and fees
// live only in the process memory): every fresh client refetches, which
// suits privacy-sensitive callers that keep their own store and do not
// want plaintext quote files revealing their holdings. DefaultCacheDir
// returns the standard shared location.
func NewClient(cacheDir string) *Client {
	return &Client{
		HTTP:            &http.Client{Timeout: 30 * time.Second},
		CacheDir:        cacheDir,
		MaxAge:          30 * 24 * time.Hour,
		ChartBase:       yahooHost2, // query2 first; yahooGet falls back to query1
		SearchBase:      yahooHost2,
		StooqBase:       "https://stooq.com",
		FTBase:          "https://markets.ft.com",
		JustETFBase:     "https://www.justetf.com",
		BoursoramaBase:  "https://www.boursorama.com",
		MorningstarBase: "", // disabled: public view id ok91jeenoo revoked (401 / XML 102); restore "https://lt.morningstar.com" once a new public view id is found
		IMGPBase:        "https://www.imgp.com",
		EurostatBase:    "https://ec.europa.eu",
		FredBase:        "https://fred.stlouisfed.org",
		FedBoardBase:    "https://www.federalreserve.gov",
		DBnomicsBase:    "https://api.db.nomics.world",
		NYFedBase:       "https://markets.newyorkfed.org",
		ECBBase:         "https://www.ecb.europa.eu",
		CBOEBase:        "https://cdn.cboe.com",
		AirfundBase:     "https://core.communicate.airfund.io",
		CookieBase:      "https://fc.yahoo.com",
		UserAgent:       defaultUserAgent,
		Logf:            func(string, ...any) {},
		MemoTTL:         15 * time.Minute,
		retryDelay:      time.Second,
		memo:            make(map[string]memoEntry),
	}
}

// NewOfflineClient returns a Client with Offline set so no network request is
// ever issued. Pass an empty cacheDir to read only the embedded bundle and
// offline snapshots, or DefaultCacheDir to also read cached quotes from disk.
func NewOfflineClient(cacheDir string) *Client {
	c := NewClient(cacheDir)
	c.Offline = true
	return c
}

// resolution is the cached mapping from an ISIN to a quotable instrument.
type resolution struct {
	Source   string `json:"source"` // "yahoo", "ft" or "morningstar"; empty means yahoo (legacy cache files)
	Symbol   string `json:"symbol"` // yahoo symbol, Morningstar id (0P…), or FT base ticker (informational)
	Xid      string `json:"xid"`    // FT internal id, unused otherwise
	Name     string `json:"name"`
	Currency string `json:"currency"`
}

// ErrWrongCurrency reports that no source could serve the instrument
// natively in the requested currency (FetchOptions.Currency combined with
// NoConvert, or QuoteOptions likewise). Detect it with errors.Is.
var ErrWrongCurrency = errors.New("no native quote line in the requested currency")

// ErrOffline reports that a Client set Offline needed the network: nothing
// cached or bundled answers the request. Detect it with errors.Is.
var ErrOffline = errors.New("offline, and nothing cached or bundled answers")

// ErrUnknownCurrency reports that a conversion was asked of a series that
// states no currency (a bundled reference series whose identifier names
// none, a CSV file without a "# currency:" header): converting it would be a
// guess, and passing it through would be a silent wrong number. Detect it
// with errors.Is.
var ErrUnknownCurrency = errors.New("the series states no currency to convert from")

// fetchSpec carries the per-request constraints threaded through the
// internal fetch path (fetch, fetchISIN/fetchTicker, resolveBest). The
// public option surface stays FetchOptions; this is its internal shadow,
// so a new constraint never grows a positional parameter.
type fetchSpec struct {
	raw          bool   // unadjusted closes (FetchOptions.Raw)
	wantCurrency string // restrict resolution to this quote currency; "" = unconstrained
	nativeOnly   bool   // only meaningful with wantCurrency (FetchOptions.NoConvert)

	// preferCurrency is a soft ranking preference, not a constraint: when a
	// catalogued asset must be re-resolved (its pinned line is missing or
	// degenerate), candidates quoted in the record's own currency win over
	// deeper candidates in another one. A cross-currency listing is priced
	// correctly but arrives as one more FX layer, so it is a last resort,
	// never a depth upgrade (the IBGS.L lesson: a euro fund served through
	// its London pound line invented a 2008 crash once converted back).
	// Unlike wantCurrency it never rejects: with no candidate in the
	// preferred currency, the off-currency one is still served.
	preferCurrency string

	// exactOnly refuses a candidate tied to the query by NAME alone
	// (FetchOptions.ExactOnly): a ticker resolves only to listings of that
	// same ticker, so a typo fails instead of adopting an unrelated fund.
	// It has no effect on an ISIN request, where every source is queried
	// with the identifier itself.
	exactOnly bool
}

// currencyOK reports whether a quote currency satisfies the constraint:
// empty on either side always passes (a source that does not report its
// currency cannot be judged), and the comparison ignores case and the venue
// sub-unit (sameCurrency), the London pence line being the pound line - its
// PRICES are rescaled on the way in, see units.go.
func (spec fetchSpec) currencyOK(currency string) bool {
	return !spec.nativeOnly || spec.wantCurrency == "" || currency == "" ||
		sameCurrency(currency, spec.wantCurrency)
}

// Fetch returns the price history for a user-supplied identifier, after
// resolving aliases (see CanonicalID). A plain ticker goes through Yahoo
// with Stooq as fallback, then through the same search-based resolution as
// ISINs when no direct quote exists (typically European listings needing an
// exchange suffix). An ISIN is resolved via the Yahoo search API, then the
// Financial Times (and Morningstar when MorningstarBase is set).
//
// Memoized reads return a shallow Series copy sharing capacity-clipped
// read-only slices (Points, Dividends, Junctions, Warnings) with the client's
// in-memory cache; do not mutate Points elements in place without calling
// [Series.Clone] first.
func (c *Client) Fetch(ctx context.Context, id string, from time.Time) (*Series, error) {
	return c.fetch(ctx, id, from, fetchSpec{})
}

// fetch is Fetch under a fetchSpec: the close-column choice (spec.raw asks
// for unadjusted closes, see FetchOptions.Raw - only Yahoo distinguishes
// the two views; fund NAVs and rate symbols are their own raw price) and
// the currency constraint.
func (c *Client) fetch(ctx context.Context, id string, from time.Time, spec fetchSpec) (*Series, error) {
	canonical := CanonicalID(id)
	if canonical != strings.ToUpper(strings.TrimSpace(id)) {
		c.Logf("%s → %s", strings.ToUpper(strings.TrimSpace(id)), canonical)
	}
	if e, ok := catalogByID()[canonical]; ok && spec.preferCurrency == "" {
		// The catalog states the currency the asset quotes in; should its
		// pinned line fail and a search take over, candidates in that
		// currency must outrank deeper cross-currency listings.
		spec.preferCurrency = e.Currency
	}
	var s *Series
	var err error
	switch {
	case isHICP(canonical):
		geo, _ := hicpGeo(canonical)
		s, err = c.fetchHICP(ctx, canonical, geo, from)
	case canonical == cpiUSSymbol:
		s, err = c.fetchCPIUS(ctx, from)
	case isPolicyRate(canonical):
		s, err = c.fetchPolicyRate(ctx, canonical, from)
	case isIndexAsset(canonical):
		s, err = c.fetchIndexAsset(canonical, from, spec)
	case isWithdrawnIndex(canonical):
		s, err = c.fetchWithdrawnIndex(canonical, from, spec)
	case IsISIN(canonical):
		s, err = c.fetchISIN(ctx, canonical, from, spec)
	default:
		s, err = c.fetchTicker(ctx, canonical, from, spec)
	}
	// A canceled context surfaces as such (errors.Is-able) instead of the
	// per-source failure summary it caused.
	if err != nil && ctx.Err() != nil {
		return nil, fmt.Errorf("%s: %w", canonical, ctx.Err())
	}
	// Offline, every source reports the same refusal, and the per-source
	// summary of a search would only repeat it: say it once. A currency
	// refusal stays itself, the instrument having been found.
	if err != nil && (c.Offline || cacheOnly(ctx)) && !errors.Is(err, ErrWrongCurrency) {
		return nil, fmt.Errorf("%s: %w", canonical, ErrOffline)
	}
	if err == nil && s != nil && s.Kind == KindPrice {
		s.Kind = kindForSymbol(s.Symbol)
	}
	return s, err
}

func isHICP(symbol string) bool { _, ok := hicpGeo(symbol); return ok }

// minGoodPoints is the size below which a series is considered degenerate
// (e.g. a moribund exchange listing): other sources are then consulted in
// the hope of finding a deeper history.
const minGoodPoints = 60

// minGoodWindow is the request span below which depth cannot judge a
// series: a few days can never contain minGoodPoints trading days, so any
// quote inside the window is a complete answer. The typical case is an
// incremental refresh restarting from the last known close.
const minGoodWindow = 90 * 24 * time.Hour

// goodFor reports whether a series is solid enough to settle on for a
// request starting at from: minGoodPoints quotes, or any quote at all when
// the requested window is shorter than minGoodWindow.
func goodFor(s *Series, from time.Time) bool {
	if s == nil || len(s.Points) == 0 {
		return false
	}
	return len(s.Points) >= minGoodPoints || time.Since(from) < minGoodWindow
}

// deeper reports whether b offers a deeper usable history than a, for a
// request starting at from.
func deeper(a, b *Series, from time.Time) bool {
	floor := 2
	if time.Since(from) < minGoodWindow {
		floor = 1 // a short window legitimately holds a single quote
	}
	if b == nil || len(b.Points) < floor {
		return false
	}
	if a == nil || len(a.Points) < floor {
		return true
	}
	switch {
	case goodFor(a, from) && !goodFor(b, from):
		return false
	case goodFor(b, from) && !goodFor(a, from):
		return true
	case b.First().Date.Before(a.First().Date):
		return true
	case b.First().Date.Equal(a.First().Date) && len(b.Points) > len(a.Points):
		return true
	}
	return false
}

func (c *Client) fetchISIN(ctx context.Context, isin string, from time.Time, spec fetchSpec) (*Series, error) {
	short, ok := c.cachedResolutionHistory(ctx, isin, from, spec)
	if ok {
		return short, nil
	}
	s, res, failures, verdict := c.resolveBest(ctx, isin, from, "", spec)
	if !replacesShort(short, s, from, spec) {
		if short != nil {
			return short, nil
		}
		if verdict.offCurrency {
			return nil, fmt.Errorf("ISIN %s: %w (%s)",
				isin, ErrWrongCurrency, strings.Join(failures, "; "))
		}
		return nil, noUsableSource("ISIN", isin, failures, verdict.absentOnly)
	}
	c.adoptResolution(isin, res)
	return s, nil
}

// replacesShort reports whether a freshly resolved series s should replace a
// too-short cached/pinned series short: it must be strictly deeper, and an
// off-preferred-currency or unknown-currency line must never displace a
// preferred-currency one.
func replacesShort(short, s *Series, from time.Time, spec fetchSpec) bool {
	if s == nil {
		return false
	}
	if short == nil {
		return true
	}
	if spec.preferCurrency != "" &&
		sameCurrency(short.Currency, spec.preferCurrency) &&
		!sameCurrency(s.Currency, spec.preferCurrency) {
		return false
	}
	return deeper(short, s, from)
}

// fetchTicker downloads a plain ticker, falling back to the search-based
// resolution (preferring listings of the same ticker on other exchanges)
// when the direct quote is missing or degenerate. An index symbol ("^...")
// is never resolved by name: the fallback keeps only listings of the symbol
// itself, and a cached resolution to anything else is ignored (see
// withdrawnIndexSymbols for why).
//
// Curated catalog pins are authoritative and are never discarded by exactOnly.
// When a catalog-pinned ticker's source fails, it never falls through to a bare
// Yahoo quote of the same ticker (which can collide with an unrelated US equity
// such as MTH or MTI); online re-resolution searches by the catalog ISIN alone.
func (c *Client) fetchTicker(ctx context.Context, ticker string, from time.Time, spec fetchSpec) (*Series, error) {
	if isIndexSymbol(ticker) {
		spec.exactOnly = true
	}
	if _, pinned := catalogResolution(ticker); pinned {
		return c.fetchPinnedTicker(ctx, ticker, from, spec)
	}
	// Under exactOnly a cached resolution obeys the rule a fresh search does
	// (exactMiss in resolveBest): a listing of the ticker itself, or nothing.
	// A permissive caller sharing the cache may have stored a name match, and
	// trusting it here would serve that unrelated instrument to a caller that
	// asked for exactly this ticker.
	var short *Series
	if res, ok := c.loadResolution(ticker); ok && spec.exactOnly && !isListingOf(res.Symbol, ticker) {
		c.Logf("warning: ignoring the cached resolution of %s to %s (%s): an exact lookup takes listings of the ticker only",
			ticker, res.Symbol, res.Name)
	} else if s, ok := c.cachedResolutionHistory(ctx, ticker, from, spec); ok {
		return s, nil
	} else {
		short = s
	}
	direct, directErr := c.historyView(ctx, ticker, from, spec.raw)
	offCurrency := false
	if directErr == nil && !spec.currencyOK(direct.Currency) {
		// The direct line trades in another currency: under the native
		// constraint it must never be served, but a listing of the same
		// ticker on another exchange may still satisfy it.
		directErr = fmt.Errorf("%s: quotes in %s, want %s", ticker, direct.Currency, spec.wantCurrency)
		direct, offCurrency = nil, true
	}
	if directErr == nil && goodFor(direct, from) {
		return direct, nil
	}
	if replacesShort(short, direct, from, spec) {
		short = direct
	}
	resolved, res, failures, verdict := c.resolveBest(ctx, ticker, from, ticker, spec)
	verdict.offCurrency = verdict.offCurrency || offCurrency
	if directErr != nil {
		failures = append([]string{directErr.Error()}, failures...)
		if !offCurrency {
			// When offCurrency is set, directErr is the rewritten one above:
			// a perfectly good direct line refused for its currency, which
			// says nothing about the identifier existing.
			verdict.note(directErr)
		}
	}
	if !replacesShort(short, resolved, from, spec) {
		if short != nil {
			return short, nil
		}
		if verdict.offCurrency {
			return nil, fmt.Errorf("ticker %s: %w (%s)",
				ticker, ErrWrongCurrency, strings.Join(failures, "; "))
		}
		return nil, noUsableSource("ticker", ticker, failures, verdict.absentOnly)
	}
	c.adoptResolution(ticker, res)
	return resolved, nil
}

// fetchPinnedTicker fetches a non-ISIN catalogued asset through its curated
// catalog pin. Unlike an uncatalogued ticker, exactOnly never rejects the pin,
// and a failed pin never falls through to a bare Yahoo lookup of ticker (which
// would resolve colliding EU tickers like MTH or MTI to unrelated US equities,
// or serve stale pre-prefix cache files). When online and the catalog record
// carries an ISIN, fallback re-resolution searches by that ISIN alone.
func (c *Client) fetchPinnedTicker(ctx context.Context, ticker string, from time.Time, spec fetchSpec) (*Series, error) {
	short, ok, offCurrency, pinErr := c.cachedResolutionHistoryResult(ctx, ticker, from, spec)
	if ok {
		return short, nil
	}
	if c.Offline || cacheOnly(ctx) {
		if short != nil {
			return short, nil
		}
		if offCurrency {
			return nil, fmt.Errorf("ticker %s: %w (%v)", ticker, ErrWrongCurrency, pinErr)
		}
		if pinErr != nil {
			return nil, pinErr
		}
		return nil, fmt.Errorf("%s: %w", ticker, ErrOffline)
	}
	e := catalogByID()[ticker]
	if e.ISIN == "" {
		if short != nil {
			return short, nil
		}
		if offCurrency {
			return nil, fmt.Errorf("ticker %s: %w (%v)", ticker, ErrWrongCurrency, pinErr)
		}
		if pinErr != nil {
			return nil, pinErr
		}
		return nil, noUsableSource("ticker", ticker, nil, false)
	}
	resolved, _, failures, verdict := c.resolveBest(ctx, e.ISIN, from, "", spec)
	verdict.offCurrency = verdict.offCurrency || offCurrency
	if pinErr != nil {
		failures = append([]string{pinErr.Error()}, failures...)
		if !offCurrency {
			verdict.note(pinErr)
		}
	}
	if !replacesShort(short, resolved, from, spec) {
		if short != nil {
			return short, nil
		}
		if verdict.offCurrency {
			return nil, fmt.Errorf("ticker %s: %w (%s)",
				ticker, ErrWrongCurrency, strings.Join(failures, "; "))
		}
		return nil, noUsableSource("ticker", ticker, failures, verdict.absentOnly)
	}
	return resolved, nil
}

// isIndexAsset reports whether a canonical id is a catalog "index" asset: a
// non-investable benchmark (MSCIWORLD, SP500) whose series is served straight
// from its embedded total-return reconstruction rather than any live source.
func isIndexAsset(canonical string) bool {
	e, ok := catalogByID()[canonical]
	return ok && e.Source == "index"
}

// fetchIndexAsset serves a catalog "index" benchmark from its embedded simdata
// series (native currency, total return, gross of any fund fee), bypassing all
// network resolution. Currency conversion and trimming happen in the caller,
// exactly as for any other quote line, so the index composes with the rest of
// the pipeline unchanged and is long by default (no SIM suffix needed).
func (c *Client) fetchIndexAsset(canonical string, from time.Time, spec fetchSpec) (*Series, error) {
	e := catalogByID()[canonical]
	s, ok, err := ReadSimdataFS(datasets.Simdata(), canonical)
	if err != nil {
		return nil, fmt.Errorf("index %s: %w", canonical, err)
	}
	if !ok || len(s.Points) == 0 {
		return nil, fmt.Errorf("index %s: no embedded reconstruction", canonical)
	}
	s.Name, s.Symbol, s.Source = e.Name, canonical, "index"
	markSimdataProvenance(s)
	if s.Currency == "" {
		s.Currency = e.Currency
	}
	if !spec.currencyOK(s.Currency) {
		return nil, fmt.Errorf("index %s: quotes in %s, want %s: %w",
			canonical, s.Currency, spec.wantCurrency, ErrWrongCurrency)
	}
	return s.Trim(from, time.Time{}), nil
}

// cachedResolutionHistory serves an identifier from its cached resolution,
// reporting false when it must be re-resolved.
func (c *Client) cachedResolutionHistory(ctx context.Context, id string, from time.Time, spec fetchSpec) (*Series, bool) {
	s, ok, _, _ := c.cachedResolutionHistoryResult(ctx, id, from, spec)
	return s, ok
}

// cachedResolutionHistoryResult is cachedResolutionHistory with the reason a
// pinned/cached resolution was not accepted (currency refusal vs fetch error),
// so fetchPinnedTicker can preserve ErrWrongCurrency and source errors without
// falling through to a colliding bare ticker.
func (c *Client) cachedResolutionHistoryResult(ctx context.Context, id string, from time.Time, spec fetchSpec) (s *Series, ok, offCurrency bool, err error) {
	res, found := c.loadResolution(id)
	if !found {
		return nil, false, false, nil
	}
	if !spec.currencyOK(res.Currency) {
		c.Logf("cached resolution for %s is quoted in %s, want %s: resolving again...",
			id, res.Currency, spec.wantCurrency)
		return nil, false, true, fmt.Errorf("%s: quotes in %s, want %s", id, res.Currency, spec.wantCurrency)
	}
	s, err = c.historyForResolution(ctx, id, res, from, spec.raw)
	if err == nil && (res.Source == "airfund" || res.Source == "imgp") && len(s.Points) > 0 && spec.currencyOK(s.Currency) {
		// An issuer NAV feed is as long as the share class is old and is pinned
		// specifically to avoid illiquid or nonexistent exchange listings:
		// re-resolving a short one would only search for a worse source.
		return s, true, false, nil
	}
	if err == nil && len(s.Points) > 0 && spec.currencyOK(s.Currency) &&
		(youngCatalogPin(id) || c.Offline || cacheOnly(ctx)) {
		// A recently launched fund pinned in the catalog legitimately has
		// under minGoodPoints trading days; offline lookups cannot search
		// anyway. Accept the cached/pinned series without triggering a full
		// network re-resolution on every call.
		return s, true, false, nil
	}
	if err == nil && goodFor(s, from) && !spec.currencyOK(s.Currency) {
		// A legacy resolution file may lack the currency; the series knows.
		c.Logf("cached history for %s is quoted in %s, want %s: resolving again...",
			id, s.Currency, spec.wantCurrency)
		return nil, false, true, fmt.Errorf("%s: quotes in %s, want %s", id, s.Currency, spec.wantCurrency)
	}
	if err == nil && goodFor(s, from) {
		return s, true, false, nil
	}
	if err != nil {
		c.Logf("warning: cached source for %s no longer responds (%v), resolving again...", id, err)
		return nil, false, false, err
	}
	if !spec.currencyOK(s.Currency) {
		c.Logf("cached history for %s is quoted in %s, want %s: resolving again...",
			id, s.Currency, spec.wantCurrency)
		return nil, false, true, fmt.Errorf("%s: quotes in %s, want %s", id, s.Currency, spec.wantCurrency)
	}
	c.Logf("warning: cached history for %s is too short (%d quotes), resolving again...", id, len(s.Points))
	if len(s.Points) > 0 {
		return s, false, false, nil // keep as fallback if re-resolution finds nothing deeper
	}
	return nil, false, false, nil
}

// adoptResolution persists a freshly won resolution and logs it.
func (c *Client) adoptResolution(id string, res resolution) {
	c.saveResolution(id, res)
	via := res.Symbol
	switch res.Source {
	case "ft":
		via = "FT"
	case "morningstar":
		via = "Morningstar " + res.Symbol
	}
	c.Logf("%s resolved via %s: %s", id, via, res.Name)
}

// searchVerdict is why a resolution search found nothing usable, in the two
// dimensions a caller must act on: offCurrency means a candidate existed but
// quoted the wrong currency (ErrWrongCurrency, not a miss), absentOnly that
// every source that spoke reported it holds nothing (an unknown identifier,
// not an outage). See errAbsent for why the second is built the safe way
// round.
type searchVerdict struct {
	offCurrency bool
	absentOnly  bool
}

// note records what one source failure implies: a single source that did not
// answer is enough to make the whole search uninformative about the
// identifier.
func (v *searchVerdict) note(err error) { v.absentOnly = v.absentOnly && absent(err) }

// resolveBest tries every known source for an identifier (ISIN or unknown
// ticker) and returns the series with the deepest usable history: each Yahoo
// search candidate (same-ticker listings and fund entries first), then the
// Financial Times when years remain uncovered, then (when MorningstarBase is
// non-empty) a Morningstar fund id from its screener or Boursorama as a last
// resort. When the identifier is a
// catalogued asset, candidates quoted in the record's own currency beat
// deeper cross-currency listings (fetchSpec.preferCurrency). All three fallbacks are
// full-text searches: a name-like query that does not match a candidate's
// name is rejected (fuzzyMatchRelevant) so a stray fuzzy hit can never be
// served in place of a real listing. Under fetchSpec.exactOnly a ticker query
// goes further and keeps only listings of that same ticker, dropping the
// name-matched candidates and the Morningstar bridge altogether.
// resolveBest returns the winning series and resolution, the per-source
// failure summaries, and the verdict a caller needs to phrase a miss (see
// searchVerdict).
func (c *Client) resolveBest(ctx context.Context, query string, from time.Time, preferBase string, spec fetchSpec) (*Series, resolution, []string, searchVerdict) {
	// Candidates compete in tiered slots so that the right instrument beats
	// the deep one: a young same-ticker ETF must win against a namesake
	// stock (SPEA the PEA ETF vs Saipem SpA) and against a fuzzy-matched
	// fund (SPRX). Within a slot, the deepest usable history wins. For ISIN
	// queries every candidate is the same instrument: one slot only.
	const (
		slotSameFund = iota // same base ticker, fund/ETF type
		slotSame            // same base ticker, anything else
		slotFund            // fund/ETF found by fuzzy search
		slotOther
		slotCount
	)
	var (
		failures []string
		verdict  = searchVerdict{absentOnly: true}
		series   [2 * slotCount]*Series // second half: off-preferred-currency lines
		resols   [2 * slotCount]resolution
	)
	consider := func(s *Series, res resolution, fund, sameBase bool) {
		// Clean before judging: FT, Morningstar and Stooq candidates bypass
		// history(), so this is where they get the hygiene a direct Yahoo
		// symbol already had. It also matters for the comparison itself,
		// since dropping a leading placeholder changes a candidate's depth.
		// Cleaning is idempotent, so the already-clean Yahoo ones are safe.
		if s != nil {
			s.Points = cleanQuotes(query, s.Currency, s.Points)
		}
		i := slotOther
		switch {
		case preferBase == "" && fund: // ISIN: funds beat namesake equities if a search mixes types
			i = slotSameFund
		case preferBase == "":
			i = slotSame
		case sameBase && fund:
			i = slotSameFund
		case sameBase:
			i = slotSame
		case fund:
			i = slotFund
		}
		// A line trading in another currency than the catalog states for
		// the asset drops behind every preferred-currency slot: depth never
		// buys back the extra FX layer (see fetchSpec.preferCurrency).
		if spec.preferCurrency != "" && s != nil && s.Currency != "" &&
			!sameCurrency(s.Currency, spec.preferCurrency) {
			i += slotCount
		}
		if deeper(series[i], s, from) {
			series[i], resols[i] = s, res
		}
	}
	preferred := func() (*Series, resolution) {
		for i := range 2 * slotCount {
			if series[i] != nil {
				return series[i], resols[i]
			}
		}
		return nil, resolution{}
	}
	// covered reports whether the requested start date is essentially
	// reached: no other source could meaningfully improve on it. Only
	// preferred-currency candidates count: an off-currency line, however
	// deep, must not stop the search for a native one.
	covered := func() bool {
		for i := range slotCount {
			if s := series[i]; s != nil {
				return goodFor(s, from) && !s.First().Date.After(from.AddDate(1, 0, 0))
			}
		}
		return false
	}
	matchesBase := func(symbol string) bool {
		return preferBase != "" && isListingOf(symbol, preferBase)
	}
	// exactMiss rejects, under fetchSpec.exactOnly, a candidate that is not a
	// listing of the queried ticker itself: the searches are full-text, so
	// anything else was matched by name and may be another instrument
	// entirely. It never bites on an ISIN query (preferBase empty), where
	// every candidate was found by the identifier itself.
	exactMiss := func(symbol string) bool {
		return spec.exactOnly && preferBase != "" && !matchesBase(symbol)
	}

	quotes, err := c.search(ctx, query)
	if err != nil {
		failures = append(failures, fmt.Sprintf("yahoo: %v", err))
		verdict.note(err)
	}
	tried := map[string]bool{}
	for _, q := range rankQuotes(quotes, preferBase) {
		// ISIN listings are interchangeable: stop as soon as the start date
		// is covered. Ticker candidates are different instruments: examine
		// the whole (bounded) shortlist before settling.
		if len(tried) >= 4 || (preferBase == "" && covered()) {
			break
		}
		if tried[q.Symbol] {
			continue
		}
		tried[q.Symbol] = true
		s, herr := c.historyView(ctx, q.Symbol, from, spec.raw)
		if herr != nil {
			failures = append(failures, fmt.Sprintf("yahoo %s: %v", q.Symbol, herr))
			verdict.note(herr)
			continue
		}
		if !spec.currencyOK(s.Currency) {
			failures = append(failures, fmt.Sprintf("%s: quotes in %s, want %s",
				q.Symbol, s.Currency, spec.wantCurrency))
			verdict.offCurrency = true
			continue
		}
		name := q.Name
		if name == "" {
			name = s.Name
		}
		sameBase := matchesBase(q.Symbol)
		if exactMiss(q.Symbol) {
			failures = append(failures, fmt.Sprintf("yahoo %s: not a listing of %s (exact-only resolution)", q.Symbol, preferBase))
			continue
		}
		if !sameBase && !fuzzyMatchRelevant(preferBase, name) {
			failures = append(failures, fmt.Sprintf("yahoo %s: %q unrelated to %q", q.Symbol, name, preferBase))
			continue
		}
		isFund := q.QuoteType == "ETF" || q.QuoteType == "MUTUALFUND"
		consider(s, resolution{Source: "yahoo", Symbol: q.Symbol, Name: name}, isFund, sameBase)
	}
	if !covered() {
		if res, ferr := c.ftSearch(ctx, query); ferr == nil {
			sameBase := matchesBase(res.Symbol)
			switch {
			case exactMiss(res.Symbol):
				failures = append(failures, fmt.Sprintf("ft %s: not a listing of %s (exact-only resolution)", res.Symbol, preferBase))
			case !sameBase && !fuzzyMatchRelevant(preferBase, res.Name):
				failures = append(failures, fmt.Sprintf("ft %s: %q unrelated to %q", res.Symbol, res.Name, preferBase))
			default:
				if s, herr := c.historyFT(ctx, query, res, from, spec.raw); herr == nil {
					if spec.currencyOK(s.Currency) {
						consider(s, res, true, sameBase)
					} else {
						failures = append(failures, fmt.Sprintf("ft %s: quotes in %s, want %s",
							res.Symbol, s.Currency, spec.wantCurrency))
						verdict.offCurrency = true
					}
				} else {
					failures = append(failures, fmt.Sprintf("ft: %v", herr))
					verdict.note(herr)
				}
			}
		} else {
			failures = append(failures, fmt.Sprintf("ft: %v", ferr))
			verdict.note(ferr)
		}
	}
	// Morningstar (and the Boursorama bridge behind it) only ever answers a
	// full-text search with a fund identifier of its own, which can never be
	// a listing of the queried ticker: under exact-only resolution there is
	// nothing it could legitimately contribute to a ticker query.
	if s, _ := preferred(); c.MorningstarBase != "" && !goodFor(s, from) && !(spec.exactOnly && preferBase != "") {
		res, msFailures, msAbsent := c.morningstarResolution(ctx, query, preferBase)
		failures = append(failures, msFailures...)
		verdict.absentOnly = verdict.absentOnly && msAbsent
		if res.Symbol != "" {
			if s, herr := c.historyMS(ctx, query, res, from, spec.raw); herr == nil {
				if spec.currencyOK(s.Currency) {
					consider(s, res, true, false)
				} else {
					failures = append(failures, fmt.Sprintf("morningstar %s: quotes in %s, want %s",
						res.Symbol, s.Currency, spec.wantCurrency))
					verdict.offCurrency = true
				}
			} else {
				failures = append(failures, fmt.Sprintf("morningstar %s: %v", res.Symbol, herr))
				verdict.note(herr)
			}
		}
	}
	best, bestRes := preferred()
	return best, bestRes, failures, verdict
}

// morningstarResolution finds the Morningstar identifier to fetch an
// instrument by, trying Morningstar's own screener first (funds and ETFs
// worldwide, currency reported) and Boursorama's search after it (the French
// distribution list only, but it indexes classes the screener misses). It
// returns the first candidate whose name matches the query, the failure
// summaries of the bridges that did not answer, and whether every one of
// those failures was an absence rather than an outage; a zero resolution
// means neither bridge produced a usable identifier.
//
// Only one candidate is returned because the history is cached under the
// QUERY rather than under the Morningstar id: trying a second candidate would
// read the first one's cache entry back.
func (c *Client) morningstarResolution(ctx context.Context, query, preferBase string) (resolution, []string, bool) {
	var failures []string
	absentOnly := true
	bridges := []struct {
		name string
		find func() (resolution, error)
	}{
		{"morningstar", func() (resolution, error) { return c.morningstarSearch(ctx, query) }},
		{"boursorama", func() (resolution, error) {
			id, name, err := c.boursoramaMorningstarID(ctx, query)
			return resolution{Source: "morningstar", Symbol: id, Name: name}, err
		}},
	}
	for _, b := range bridges {
		res, err := b.find()
		switch {
		case err != nil:
			failures = append(failures, fmt.Sprintf("%s: %v", b.name, err))
			absentOnly = absentOnly && absent(err)
		case !fuzzyMatchRelevant(preferBase, res.Name):
			// Both bridges search full text: a name-like query must not adopt
			// an unrelated fund found this way (see fuzzyMatchRelevant). The
			// bridge did answer, so this is evidence about the identifier.
			failures = append(failures, fmt.Sprintf("morningstar %s: %q unrelated to %q",
				res.Symbol, res.Name, preferBase))
		default:
			return res, failures, absentOnly
		}
	}
	return resolution{}, failures, absentOnly
}

// isListingOf reports whether a quote symbol is a listing of the ticker base:
// the ticker itself, or it on an exchange ("IWDA.AS", "FAMMWS:MIL").
func isListingOf(symbol, base string) bool {
	return symbol == base || strings.HasPrefix(symbol, base+".") || strings.HasPrefix(symbol, base+":")
}

// rankQuotes orders Yahoo search candidates: listings of the searched ticker
// itself first, then fund and ETF entries (whose histories are usually the
// deepest), then plain exchange listings, which are sometimes moribund.
func rankQuotes(quotes []searchQuote, preferBase string) []searchQuote {
	sameTicker := func(symbol string) bool {
		return preferBase != "" &&
			(symbol == preferBase || strings.HasPrefix(symbol, preferBase+"."))
	}
	var prio, funds, others []searchQuote
	for _, q := range quotes {
		switch {
		case sameTicker(q.Symbol):
			prio = append(prio, q)
		case q.QuoteType == "MUTUALFUND" || q.QuoteType == "ETF":
			funds = append(funds, q)
		default:
			others = append(others, q)
		}
	}
	return append(append(prio, funds...), others...)
}

// fuzzyMatchRelevant guards the full-text search fallbacks (FT and Yahoo)
// against name-search noise. Those endpoints return a "best" fuzzy match for
// any string, so a bare identifier with no real listing (e.g. "MSCIWORLD")
// would otherwise adopt a wildly different instrument whose name merely
// shares a word ("Fineco AM MSCI World Semiconductors …", symbol FAMMWS),
// producing delirious statistics. A fuzzy candidate is kept only when every
// word of the query also appears as a word of the instrument name; a
// symbol-shaped query (a single token such as a ticker) therefore needs that
// exact token in the name, not a loose overlap. Direct matches (the same base
// ticker, an ISIN resolution) never reach this gate: their callers pass a
// same-base candidate or an empty query, both of which are admitted.
func fuzzyMatchRelevant(query, name string) bool {
	// An ISIN-shaped query (empty for a real ISIN, or the raw code when an
	// invalid check digit routed it through the ticker path) is resolved by
	// identifier, not by name: a search hit is the instrument itself and its
	// name never echoes the code, so the word gate must not apply.
	if query == "" || isinPattern.MatchString(query) {
		return true
	}
	q := searchWords(query)
	if len(q) == 0 {
		return true
	}
	have := make(map[string]bool, 8)
	for _, w := range searchWords(name) {
		have[w] = true
	}
	for _, w := range q {
		if !have[w] {
			return false
		}
	}
	return true
}

// searchWords lowercases a label and splits it into alphanumeric tokens.
func searchWords(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}

// historyForResolution fetches the history of an already-resolved ISIN from
// the source recorded in the resolution.
func (c *Client) historyForResolution(ctx context.Context, isin string, res resolution, from time.Time, raw bool) (*Series, error) {
	var s *Series
	var err error
	switch res.Source {
	case "ft":
		s, err = c.historyFT(ctx, isin, res, from, raw)
	case "morningstar":
		s, err = c.historyMS(ctx, isin, res, from, raw)
	case "stooq":
		s, err = c.cachedHistory(ctx, "stooq", isin, from, raw, func() (*Series, error) {
			return c.fetchStooq(ctx, res.Symbol, from)
		})
	case "imgp":
		s, err = c.cachedHistory(ctx, "imgp", isin, from, raw, func() (*Series, error) { return c.fetchIMGP(ctx, isin, res, from) })
	case "airfund":
		// A NAV is its own raw price, as for the fund sources above.
		s, err = c.cachedHistory(ctx, "airfund", isin, from, raw, func() (*Series, error) {
			return c.fetchAirfund(ctx, isin, res, from)
		})
		if e, ok := catalogByID()[isin]; ok && err == nil {
			s = c.nowcastForward(ctx, s, e) // a copy: the cache stays real
		}
	default:
		s, err = c.historyView(ctx, res.Symbol, from, raw)
		// The curated resolution name beats source metadata (e.g. Yahoo
		// labels continuous futures with their front-month contract).
		if err == nil && res.Name != "" {
			s.Name = res.Name
		}
		return s, err // historyView already ran cleanQuotes
	}
	// FT / Morningstar / Stooq bypass history(), so clean here: a resolved ISIN
	// must get the same scale-break / dropout hygiene as a direct symbol.
	if err == nil && s != nil {
		s.Points = cleanQuotes(isin, s.Currency, s.Points)
	}
	return s, err
}

// youngPinWindow is the age below which a catalog-pinned asset legitimately
// holds fewer than minGoodPoints (60) trading days (~150 calendar days covers
// launch, listing lag and holidays).
const youngPinWindow = 150 * 24 * time.Hour

// youngCatalogPin reports whether id has an explicit catalog quote pin and a
// documented inception date recent enough that fewer than minGoodPoints quotes
// is expected rather than a broken listing.
func youngCatalogPin(id string) bool {
	if _, ok := catalogResolution(id); !ok {
		return false
	}
	e, ok := catalogByID()[CanonicalID(id)]
	if !ok || e.Since == "" {
		return false
	}
	inception, err := time.Parse("2006-01-02", e.Since)
	if err != nil {
		return false
	}
	age := time.Since(inception)
	return age >= 0 && age < youngPinWindow
}

func (c *Client) resolutionPath(isin string) string {
	return filepath.Join(c.CacheDir, "isin_"+sanitizeFilename(isin)+".json")
}

func (c *Client) loadResolution(isin string) (resolution, bool) {
	// Pinned catalog entries win over anything cached on disk.
	if res, ok := catalogResolution(isin); ok {
		return res, true
	}
	var res resolution
	if c.CacheDir == "" {
		return res, false
	}
	data, err := os.ReadFile(c.resolutionPath(isin))
	if err != nil || json.Unmarshal(data, &res) != nil {
		return res, false
	}
	if res.Source == "" {
		res.Source = "yahoo"
	}
	ok := false
	switch res.Source {
	case "yahoo", "morningstar":
		ok = res.Symbol != ""
	case "ft":
		ok = res.Xid != ""
	case "airfund":
		ok = res.Symbol != "" && res.Xid != ""
	}
	return res, ok
}

func (c *Client) saveResolution(isin string, res resolution) {
	if data, err := json.MarshalIndent(res, "", "  "); err == nil {
		c.writeCacheFile(c.resolutionPath(isin), data)
	}
}

// History returns the daily history of a quotable symbol from `from` until
// today. Results come from the on-disk cache when fresh enough, otherwise
// from Yahoo Finance, with Stooq as a fallback source.
func (c *Client) History(ctx context.Context, symbol string, from time.Time) (*Series, error) {
	return c.historyView(ctx, symbol, from, false)
}

// historyView is History with the close-column choice. Raw series live
// under their own cache identity ("SYMBOL~raw"): the price-cleaning passes
// may drop or repair points differently per view, so the views never share
// a file.
func (c *Client) historyView(ctx context.Context, symbol string, from time.Time, raw bool) (*Series, error) {
	symbol = strings.ToUpper(strings.TrimSpace(symbol))
	key := viewKey(symbol, raw) + "|" + from.Format("2006-01-02")
	if s, ok := c.memoizedContext(ctx, key); ok {
		return s, nil
	}
	s, err := c.history(ctx, symbol, from, raw)
	if err != nil {
		return nil, err
	}
	repairNasdaqETFUnits(s) // also repair files downloaded before the split adjustment
	extendFXBack(symbol, s) // splice the bundled long history behind EUR/GBP/JPY/CHF crosses
	c.memoize(key, s)
	return s, nil
}

// sourceCacheID is the cache and memoization identity of a series a named
// source serves under a caller's identifier: the source, then the view key.
// Yahoo histories do not go through it - they are keyed by the Yahoo symbol,
// which already names the source that can serve it.
func sourceCacheID(source, id string, raw bool) string {
	return source + ":" + viewKey(id, raw)
}

// viewKey is the cache and memoization identity of a series view.
func viewKey(id string, raw bool) string {
	if raw {
		return id + "~raw"
	}
	return id
}

func (c *Client) history(ctx context.Context, symbol string, from time.Time, raw bool) (*Series, error) {
	cacheID := viewKey(symbol, raw)
	if s, ok := c.loadCacheContext(ctx, cacheID, from); ok {
		return s, nil
	}
	if c.Offline {
		return c.staleFallback(ctx, cacheID, symbol, from, fmt.Errorf("%s: %w", symbol, ErrOffline))
	}
	c.Logf("downloading %s…", symbol)
	s, yahooErr := c.fetchYahoo(ctx, symbol, from, raw)
	if yahooErr != nil {
		var fallbackErr error
		s, fallbackErr = c.historyFallback(ctx, symbol, from, yahooErr)
		if fallbackErr != nil {
			return c.staleFallback(ctx, cacheID, symbol, from, fallbackErr)
		}
	}
	if len(s.Points) == 0 {
		return c.staleFallback(ctx, cacheID, symbol, from, markAbsent(fmt.Errorf("no quotes returned for %s", symbol)))
	}
	s.Points = cleanQuotes(symbol, s.Currency, s.Points)
	if _, _, ok := fxCross(symbol); ok && s.Source != "ecb" {
		c.fillFXHoles(ctx, symbol, s) // the days a market source skipped, from the ECB fixings
	}
	s.Warnings = s.DataWarnings()
	c.saveCacheAs(cacheID, s, from)
	c.Logf("%s: %s, %d quotes since %s", s.Symbol, s.Name, len(s.Points), s.First().Date.Format("2006-01-02"))
	return s, nil
}

// staleFallback serves the expired cache of a series when a refresh fails:
// charts then simply stop at the last cached date. With no cache at all, a
// bundled snapshot answers for the few identifiers that carry one (see
// embeddedHistory); the original error is returned only when neither exists.
//
// cacheID is the file to read, embedID the instrument to look for a bundled
// snapshot under. They differ wherever the cache identity carries more than
// the instrument (the source prefix, the "~raw" view), and the snapshot must
// be found by the instrument alone.
func (c *Client) staleFallback(ctx context.Context, cacheID, embedID string, from time.Time, cause error) (*Series, error) {
	if cacheOnly(ctx) {
		if emb, ok := embeddedHistory(embedID); ok {
			return emb, nil
		}
		return nil, ErrOffline
	}
	s, fetchedAt, ok := c.loadCacheAnyAge(cacheID, from)
	if ok {
		s.cacheRelaxed = true
	}
	if !ok {
		if emb, embOK := embeddedHistory(embedID); embOK {
			warning := fmt.Sprintf("data fallback: using the embedded %s snapshot (ends %s)",
				embedID, emb.Last().Date.Format("2006-01-02"))
			emb.Warnings = appendWarning(emb.DataWarnings(), warning)
			c.Logf("warning: %s (%v)", warning, cause)
			return emb, nil
		}
		return nil, cause
	}
	warning := fmt.Sprintf("refreshing %s failed; keeping cached data from %s (last quote %s)",
		embedID, fetchedAt.Format("2006-01-02"), s.Last().Date.Format("2006-01-02"))
	s.Warnings = appendWarning(s.DataWarnings(), warning)
	c.Logf("warning: %s (%v)", warning, cause)
	return s, nil
}

// historyFT returns the daily history of an FT-resolved instrument, cached
// under the FT source and the original identifier.
func (c *Client) historyFT(ctx context.Context, id string, res resolution, from time.Time, raw bool) (*Series, error) {
	s, err := c.cachedHistory(ctx, "ft", id, from, raw, func() (*Series, error) {
		return c.fetchFT(ctx, id, res, from)
	})
	if err == nil && s != nil {
		trimMWRDPredecessor(s)
	}
	return s, err
}

// historyMS returns the daily history of a Morningstar-resolved fund, cached
// under the Morningstar source and the original identifier.
func (c *Client) historyMS(ctx context.Context, id string, res resolution, from time.Time, raw bool) (*Series, error) {
	return c.cachedHistory(ctx, "morningstar", id, from, raw, func() (*Series, error) {
		return c.fetchMorningstar(ctx, id, res, from)
	})
}

// cachedHistory wraps a downloader with the memoization and on-disk cache
// shared by every non-Yahoo source, keyed by the SOURCE and the original
// identifier.
//
// The source belongs in the key. One identifier is served by several of these
// sources over its life (an ISIN resolved to the Financial Times today and to
// Morningstar tomorrow, a rate symbol with two publishers), and those sources
// do not agree: they stamp the same fund's NAVs on their own dates, which
// moves a long history by low double digits without either being wrong. Keyed
// by the identifier alone, the Morningstar path would read the FT file back
// and serve it as its own - and the stale-cache fallback would do it silently,
// during an outage, under a resolution that says Morningstar. The package
// documentation forbids exactly that splice; the key is what enforces it.
func (c *Client) cachedHistory(ctx context.Context, source, id string, from time.Time, raw bool, fetch func() (*Series, error)) (*Series, error) {
	cacheID := sourceCacheID(source, id, raw)
	key := cacheID + "|" + from.Format("2006-01-02")
	if s, ok := c.memoizedContext(ctx, key); ok {
		return s, nil
	}
	if s, ok := c.loadCacheContext(ctx, cacheID, from); ok {
		c.memoize(key, s)
		return s, nil
	}
	var s *Series
	var err error
	if c.Offline {
		err = fmt.Errorf("%s via %s: %w", id, source, ErrOffline)
	} else {
		c.Logf("downloading %s via %s…", id, source)
		s, err = fetch()
	}
	if err == nil && len(s.Points) == 0 {
		err = markAbsent(fmt.Errorf("no %s quotes for %s", source, id))
	}
	if err != nil {
		s, err = c.staleFallback(ctx, cacheID, id, from, err)
		if err != nil {
			return nil, err
		}
		c.memoize(key, s)
		return s, nil
	}
	s.Warnings = s.DataWarnings()
	c.saveCacheAs(cacheID, s, from)
	c.Logf("%s: %s, %d quotes since %s", s.Symbol, s.Name, len(s.Points), s.First().Date.Format("2006-01-02"))
	c.memoize(key, s)
	return s, nil
}

// embeddedHistory serves a bundled long-history index (a CPI/HICP deflator)
// offline-first: memoized, then a fresh disk cache (written by a prior warmup),
// then the embedded snapshot, with no network access. The live source is
// consulted only when RefreshInflation is set (warmup) or when no embed is
// available for this id (embed returns false, e.g. a HICP geography without a
// bundled snapshot). It shares cachedHistory's memo/cache key convention.
func (c *Client) embeddedHistory(ctx context.Context, source, id string, from time.Time, embed func() (*Series, bool), live func() (*Series, error)) (*Series, error) {
	if c.RefreshInflation {
		return c.cachedHistory(ctx, source, id, from, false, live)
	}
	cacheID := sourceCacheID(source, id, false)
	key := cacheID + "|" + from.Format("2006-01-02")
	if s, ok := c.memoizedContext(ctx, key); ok {
		return s, nil
	}
	if s, ok := c.loadCacheContext(ctx, cacheID, from); ok {
		c.memoize(key, s)
		return s, nil
	}
	if s, ok := embed(); ok {
		c.memoize(key, s)
		return s, nil
	}
	return c.cachedHistory(ctx, source, id, from, false, live)
}

// memoEntry is a memoized series with its storage time (for MemoTTL),
// monotonic last-use counter (for LRU eviction) and approximate byte size.
type memoEntry struct {
	series *Series
	at     time.Time
	used   uint64
	bytes  int
}

// seriesBytes returns the approximate heap footprint of a capacity-clipped
// Series in bytes, used to bound Client.memo by memory rather than entry count.
func seriesBytes(s *Series) int {
	if s == nil {
		return 0
	}
	n := int(unsafe.Sizeof(*s)) +
		cap(s.Points)*int(unsafe.Sizeof(Point{})) +
		cap(s.Dividends)*int(unsafe.Sizeof(Dividend{})) +
		cap(s.Junctions)*int(unsafe.Sizeof(time.Time{})) +
		len(s.Symbol) + len(s.Name) + len(s.Currency) + len(s.Source)
	for _, w := range s.Warnings {
		n += len(w) + int(unsafe.Sizeof(w))
	}
	return n
}

func (c *Client) memoizedContext(ctx context.Context, key string) (*Series, bool) {
	c.mu.Lock()
	e, ok := c.memo[key]
	if ok && c.MemoTTL > 0 && time.Since(e.at) > c.MemoTTL {
		c.memoBytes -= e.bytes
		delete(c.memo, key)
		ok = false
	} else if ok {
		c.memoSeq++
		e.used = c.memoSeq
		c.memo[key] = e
	}
	c.mu.Unlock()
	if !ok {
		return nil, false
	}
	if cacheOnly(ctx) && (e.series.cacheRelaxed || !e.series.cacheFetchedAt.IsZero() && time.Since(e.series.cacheFetchedAt) > c.MaxAge) {
		return nil, false
	}
	// Shallow-copy the Series header while sharing the capacity-clipped
	// read-only slices stored by memoize: metadata edits and slice appends
	// cannot corrupt the cache, without copying ~0.5 MB per hot read.
	// Callers that mutate Points elements in place must call Series.Clone().
	cp := *e.series
	return &cp, true
}

const defaultMemoMaxBytes = 4 << 20

func (c *Client) effectiveMemoMaxBytes() int {
	if c.MemoMaxBytes < 0 {
		return 0
	}
	if c.MemoMaxBytes > 0 {
		return c.MemoMaxBytes
	}
	if c.MemoTTL == 0 {
		return 0
	}
	return defaultMemoMaxBytes
}

func (c *Client) memoize(key string, s *Series) {
	cl := s.Clone()
	if cl != nil {
		cl.Points = slices.Clip(cl.Points)
		cl.Dividends = slices.Clip(cl.Dividends)
		cl.Junctions = slices.Clip(cl.Junctions)
		cl.Warnings = slices.Clip(cl.Warnings)
	}
	sz := seriesBytes(cl)
	now := time.Now()
	maxBytes := c.effectiveMemoMaxBytes()
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.memo == nil {
		c.memo = make(map[string]memoEntry)
	}
	if c.MemoTTL > 0 {
		for k, e := range c.memo {
			if now.Sub(e.at) > c.MemoTTL {
				c.memoBytes -= e.bytes
				delete(c.memo, k)
			}
		}
	}
	if prev, ok := c.memo[key]; ok {
		c.memoBytes -= prev.bytes
		delete(c.memo, key)
	}
	if maxBytes > 0 {
		if sz > maxBytes {
			return
		}
		for c.memoBytes+sz > maxBytes && len(c.memo) > 0 {
			var oldestKey string
			var oldestUsed uint64
			first := true
			for k, e := range c.memo {
				if first || e.used < oldestUsed {
					oldestKey, oldestUsed, first = k, e.used, false
				}
			}
			c.memoBytes -= c.memo[oldestKey].bytes
			delete(c.memo, oldestKey)
		}
	}
	c.memoSeq++
	c.memo[key] = memoEntry{series: cl, at: now, used: c.memoSeq, bytes: sz}
	c.memoBytes += sz
}

func (c *Client) get(ctx context.Context, rawURL string) ([]byte, error) {
	return c.do(ctx, http.MethodGet, rawURL, "", nil, nil)
}

func (c *Client) post(ctx context.Context, rawURL, contentType string, payload []byte) ([]byte, error) {
	return c.do(ctx, http.MethodPost, rawURL, contentType, payload, nil)
}

// do performs an HTTP request with retries on transient failures; rate
// limiting (HTTP 429) backs off twice as long. A canceled context aborts
// both the in-flight request and the retry backoff.
//
// It is the single HTTP choke point every source goes through, so it is also
// where a failure is classified: an HTTP 404 or 410 is the source saying it
// has nothing under that path (markAbsent, evidence about the identifier),
// while a transport error, a rate limit, a 5xx or any other status is the
// source not answering and stays unmarked. See errAbsent.
func (c *Client) do(ctx context.Context, method, rawURL, contentType string, payload []byte, headers map[string]string) ([]byte, error) {
	if c.Offline || cacheOnly(ctx) {
		return nil, ErrOffline
	}
	var lastErr error
	rateLimited := false
	for attempt := range 3 {
		if attempt > 0 {
			delay := time.Duration(attempt) * c.retryDelay
			if rateLimited {
				delay *= 2
			}
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(delay):
			}
		}
		var reqBody io.Reader
		if payload != nil {
			reqBody = bytes.NewReader(payload)
		}
		req, err := http.NewRequestWithContext(ctx, method, rawURL, reqBody)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", c.UserAgent)
		req.Header.Set("Accept", "application/json,text/csv,*/*")
		if contentType != "" {
			req.Header.Set("Content-Type", contentType)
		}
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		resp, err := c.requestHTTP(c.HTTP, req)
		if err != nil {
			lastErr = err
			continue
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
		resp.Body.Close()
		if err != nil {
			lastErr = err
			continue
		}
		switch {
		case resp.StatusCode >= 200 && resp.StatusCode < 300:
			// Any success: the airfund API answers a POST with 201.
			return body, nil
		case resp.StatusCode == http.StatusTooManyRequests:
			rateLimited = true
			lastErr = fmt.Errorf("HTTP %d", resp.StatusCode)
		case resp.StatusCode >= 500:
			lastErr = fmt.Errorf("HTTP %d", resp.StatusCode)
		case resp.StatusCode == http.StatusNotFound, resp.StatusCode == http.StatusGone:
			return nil, markAbsent(fmt.Errorf("HTTP %d", resp.StatusCode))
		default:
			return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
		}
	}
	return nil, lastErr
}
