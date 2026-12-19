package marketdata

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

// fuzzyOnlyMux serves a source set where the queried ticker has no listing of
// its own and the search offers a single, deep, name-matched fund: exactly the
// stray hit FetchOptions.ExactOnly exists to refuse.
func fuzzyOnlyMux(t *testing.T) *http.ServeMux {
	t.Helper()
	deep := testDays(90)
	closes := make([]float64, len(deep))
	for i := range closes {
		closes[i] = 100 + float64(i)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/v8/finance/chart/FOOBAR", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "no such symbol", http.StatusNotFound)
	})
	mux.HandleFunc("/v1/finance/search", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"quotes":[{"symbol":"0P0000FOO.F","longname":"Foobar Emerging Opportunities","quoteType":"MUTUALFUND"}]}`)
	})
	mux.HandleFunc("/v8/finance/chart/0P0000FOO.F", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, chartJSON("0P0000FOO.F", deep, closes))
	})
	return mux
}

func TestFetchExactOnlyRefusesNameMatch(t *testing.T) {
	from := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)

	// The default: the fuzzy candidate is served, which is convenient for a
	// CLI user reading the resolution line and wrong for anyone else.
	t.Run("fuzzy match adopted by default", func(t *testing.T) {
		c, srv := newTestClient(t, t.TempDir(), fuzzyOnlyMux(t))
		defer srv.Close()
		s, err := c.FetchExtended(context.Background(), "FOOBAR", FetchOptions{From: from})
		if err != nil {
			t.Fatalf("the name-matched fund should have answered: %v", err)
		}
		if s.Symbol != "0P0000FOO.F" {
			t.Fatalf("resolved to %q, want the searched fund", s.Symbol)
		}
	})

	t.Run("exact-only fails instead", func(t *testing.T) {
		dir := t.TempDir()
		c, srv := newTestClient(t, dir, fuzzyOnlyMux(t))
		defer srv.Close()
		if s, err := c.FetchExtended(context.Background(), "FOOBAR",
			FetchOptions{From: from, ExactOnly: true}); err == nil {
			t.Fatalf("exact-only resolution served %q, want a miss", s.Symbol)
		}
		// A refused candidate must not be remembered either: the next
		// request has to search again, not read a poisoned resolution.
		if c.Cached("FOOBAR") {
			t.Error("a refused candidate was cached under the queried ticker")
		}
	})
}

func TestFetchExactOnlyKeepsISINResolution(t *testing.T) {
	// An ISIN is an identifier, not a name: every source is queried with the
	// code itself, so exact-only resolution must leave it alone even when the
	// listing it lands on shares nothing with the query but the instrument.
	deep := testDays(90)
	closes := make([]float64, len(deep))
	for i := range closes {
		closes[i] = 50 + float64(i)*0.5
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/finance/search", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"quotes":[{"symbol":"XFOO.AS","longname":"Foo Core World UCITS ETF","quoteType":"ETF"}]}`)
	})
	mux.HandleFunc("/v8/finance/chart/XFOO.AS", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, chartJSON("XFOO.AS", deep, closes))
	})
	c, srv := newTestClient(t, t.TempDir(), mux)
	defer srv.Close()

	s, err := c.FetchExtended(context.Background(), "IE00B4L5Y983",
		FetchOptions{From: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC), ExactOnly: true})
	if err != nil {
		t.Fatalf("an ISIN must still resolve under exact-only: %v", err)
	}
	if s.Symbol != "XFOO.AS" || len(s.Points) != 90 {
		t.Fatalf("ISIN resolved to %q (%d points)", s.Symbol, len(s.Points))
	}
}

func TestClientCached(t *testing.T) {
	days := testDays(80)
	closes := make([]float64, len(days))
	for i := range closes {
		closes[i] = 10 + float64(i)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/v8/finance/chart/VOO", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, chartJSON("VOO", days, closes))
	})
	dir := t.TempDir()
	c, srv := newTestClient(t, dir, mux)
	defer srv.Close()

	if c.Cached("VOO") {
		t.Error("nothing is cached before the first fetch")
	}
	if _, err := c.Fetch(context.Background(), "VOO", resolveFrom()); err != nil {
		t.Fatal(err)
	}
	if !c.Cached("VOO") {
		t.Error("a fetched ticker must read as cached: refetching it costs no upstream call")
	}
	if !c.Cached("voosim") {
		t.Error("the SIM suffix names the same quotes and must read the same")
	}
	if c.Cached("AVUV") {
		t.Error("an untouched identifier must not read as cached")
	}
	// A cache-less client keeps nothing, so nothing is ever free.
	cacheless := NewClient("")
	stubAllBases(cacheless, srv.URL)
	if cacheless.Cached("VOO") {
		t.Error("a cache-less client cannot answer offline")
	}
}

// A name match a permissive caller cached is not trusted by an exact one
// sharing the cache: the cached resolution obeys the rule a fresh search does.
func TestFetchExactOnlyIgnoresACachedNameMatch(t *testing.T) {
	from := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	dir := t.TempDir()
	c, srv := newTestClient(t, dir, fuzzyOnlyMux(t))
	defer srv.Close()
	if _, err := c.FetchExtended(context.Background(), "FOOBAR", FetchOptions{From: from}); err != nil {
		t.Fatalf("the permissive fetch should have cached the name match: %v", err)
	}
	exact, srv2 := newTestClient(t, dir, fuzzyOnlyMux(t))
	defer srv2.Close()
	if s, err := exact.FetchExtended(context.Background(), "FOOBAR", FetchOptions{From: from, ExactOnly: true}); err == nil {
		t.Fatalf("exact-only served the cached name match %q, want a miss", s.Symbol)
	}
}

func ftEURSeriesJSON(days []time.Time, base float64) string {
	dates := make([]string, len(days))
	vals := make([]string, len(days))
	for i, d := range days {
		dates[i] = fmt.Sprintf("%q", d.Format("2006-01-02T15:04:05"))
		vals[i] = fmt.Sprintf("%.2f", base+float64(i)*0.1)
	}
	return fmt.Sprintf(`{"Dates":[%s],"Elements":[{"Currency":"EUR","ComponentSeries":[{"Type":"Close","Values":[%s]}]}]}`,
		strings.Join(dates, ","), strings.Join(vals, ","))
}

// Curated catalog pins are authoritative under ExactOnly even when the pinned
// source is not Yahoo (FT, iMGP) or uses a different Yahoo symbol (EEAU.DE for
// FOLOW, GC=F for XAUUSD).
func TestFetchExactOnlyKeepsCatalogPins(t *testing.T) {
	days := testDays(90)
	closes := linear(90, 100)
	mux := http.NewServeMux()
	mux.HandleFunc("/v8/finance/chart/MTH", func(w http.ResponseWriter, r *http.Request) {
		t.Error("bare Yahoo chart/MTH must never be queried for catalog-pinned MTH")
		fmt.Fprint(w, chartJSONCcy("MTH", "USD", testDays(200), linear(200, 70)))
	})
	mux.HandleFunc("/v8/finance/chart/FOLOW", func(w http.ResponseWriter, r *http.Request) {
		t.Error("bare Yahoo chart/FOLOW must never be queried for catalog-pinned FOLOW")
		http.Error(w, "not found", http.StatusNotFound)
	})
	mux.HandleFunc("/v8/finance/chart/EEAU.DE", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, chartJSONCcy("EEAU.DE", "EUR", days, closes))
	})
	mux.HandleFunc("/v8/finance/chart/GC=F", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, chartJSONCcy("GC=F", "USD", days, closes))
	})
	mux.HandleFunc("/data/chartapi/series", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, ftEURSeriesJSON(days, 90))
	})
	mux.HandleFunc("/fund/LU3359622902/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `const fund = {"isin":"LU3359622902","currency":"EUR","share_class_inception":"2026-05-13"};
const fund_line_chart = [{"value_date":"2026-05-13 00:00:00","share_class_value":"100"},{"value_date":"2026-05-14 00:00:00","share_class_value":"100.5"}];`)
	})

	c, srv := newTestClient(t, t.TempDir(), mux)
	defer srv.Close()
	from := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)

	s, err := c.FetchExtended(context.Background(), "MTH", FetchOptions{From: from, ExactOnly: true})
	if err != nil || s.Source != "ft" || s.Currency != "EUR" {
		t.Fatalf("MTH under ExactOnly: got %+v, err=%v; want ft EUR", s, err)
	}
	s, err = c.FetchExtended(context.Background(), "FOLOW", FetchOptions{From: from, ExactOnly: true})
	if err != nil || s.Symbol != "EEAU.DE" || s.Currency != "EUR" {
		t.Fatalf("FOLOW under ExactOnly: got %+v, err=%v; want EEAU.DE EUR", s, err)
	}
	s, err = c.FetchExtended(context.Background(), "XAUUSD", FetchOptions{From: from, ExactOnly: true})
	if err != nil || s.Symbol != "GC=F" || s.Currency != "USD" {
		t.Fatalf("XAUUSD under ExactOnly: got %+v, err=%v; want GC=F USD", s, err)
	}
	s, err = c.FetchExtended(context.Background(), "MFEH", FetchOptions{From: from, ExactOnly: true})
	if err != nil || s.Source != "imgp" || s.Symbol != "MFEH" || s.Currency != "EUR" {
		t.Fatalf("MFEH under ExactOnly: got %+v, err=%v; want imgp EUR", s, err)
	}
}

// Even when MTH's pinned FT source fails, fetch must never fall through to
// Yahoo's bare "MTH" US equity listing or search by bare ticker "MTH": fallback
// re-resolution searches by the catalog ISIN LU1686832194 alone.
func TestPinnedTickerNeverFallsThroughToCollidingBareYahoo(t *testing.T) {
	from := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	var searched []string
	mux := http.NewServeMux()
	mux.HandleFunc("/data/chartapi/series", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "FT down", http.StatusInternalServerError)
	})
	mux.HandleFunc("/v8/finance/chart/MTH", func(w http.ResponseWriter, r *http.Request) {
		t.Error("bare Yahoo chart/MTH must never be queried on FT failure")
		fmt.Fprint(w, chartJSONCcy("MTH", "USD", testDays(200), linear(200, 70)))
	})
	mux.HandleFunc("/v1/finance/search", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query().Get("q")
		searched = append(searched, q)
		if q == "MTH" {
			t.Error("fallback search must use catalog ISIN, never bare ticker MTH")
			fmt.Fprint(w, `{"quotes":[{"symbol":"MTH","longname":"Meritage Homes Corporation","quoteType":"EQUITY"}]}`)
			return
		}
		fmt.Fprint(w, `{"quotes":[]}`)
	})

	c, srv := newTestClient(t, t.TempDir(), mux)
	defer srv.Close()

	for _, exact := range []bool{false, true} {
		if s, err := c.FetchExtended(context.Background(), "MTH", FetchOptions{From: from, ExactOnly: exact}); err == nil {
			t.Fatalf("exact=%v: want error when FT and ISIN search fail, got %+v", exact, s)
		}
	}
	if len(searched) == 0 || searched[0] != "LU1686832194" {
		t.Fatalf("search queries = %q, want ISIN LU1686832194", searched)
	}
	if _, err := c.FetchExtended(context.Background(), "MTH", FetchOptions{
		From: from, Currency: "USD", NoConvert: true, ExactOnly: true,
	}); !errors.Is(err, ErrWrongCurrency) {
		t.Fatalf("NoConvert USD on EUR MTH: err=%v, want ErrWrongCurrency", err)
	}
}

// A stray unprefixed legacy cache file (DBMFE.json, MTH.json) must never
// shadow or satisfy a catalog-pinned non-Yahoo asset in Cached or FetchExtended.
func TestCatalogPinIgnoresStrayUnprefixedCache(t *testing.T) {
	dir := t.TempDir()
	from := resolveFrom()
	days := testDays(90)

	mux := http.NewServeMux()
	mux.HandleFunc("/data/chartapi/series", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, ftEURSeriesJSON(days, 120))
	})
	c, srv := newTestClient(t, dir, mux)
	defer srv.Close()

	// Seed a stray unprefixed MTH.json (as if bare Yahoo MTH had been cached).
	stray := &Series{
		Symbol: "MTH", Name: "Wrong US Equity", Currency: "USD", Source: "yahoo",
		Points: []Point{{Date: days[0], Close: 70}, {Date: days[1], Close: 71}},
	}
	c.saveCacheAs("MTH", stray, from)

	if c.Cached("MTH") {
		t.Fatal("Cached(MTH) must ignore stray MTH.json when ft_MTH.json is absent")
	}
	if _, err := c.FetchExtended(WithCacheOnly(context.Background()), "MTH", FetchOptions{From: from, ExactOnly: true}); !errors.Is(err, ErrOffline) {
		t.Fatalf("cache_only MTH with only stray MTH.json: err=%v, want ErrOffline", err)
	}

	// Fetch live via FT: now ft_MTH.json exists and Cached/cache_only succeed.
	s, err := c.FetchExtended(context.Background(), "MTH", FetchOptions{From: from, ExactOnly: true})
	if err != nil || s.Source != "ft" || s.Currency != "EUR" {
		t.Fatalf("live FT fetch of MTH: %+v, err=%v", s, err)
	}
	if !c.Cached("MTH") {
		t.Fatal("Cached(MTH) should be true once ft_MTH.json is cached")
	}
	s2, err := c.FetchExtended(WithCacheOnly(context.Background()), "MTH", FetchOptions{From: from, ExactOnly: true})
	if err != nil || s2.Source != "ft" || s2.Currency != "EUR" {
		t.Fatalf("cache_only MTH after FT cache: %+v, err=%v", s2, err)
	}
}

func TestYahooSymbolFollowsCatalogPins(t *testing.T) {
	c := NewClient("")
	ctx := context.Background()
	for _, tc := range []struct {
		id, want string
		ok       bool
	}{
		{"VOO", "VOO", true},
		{"FOLOW", "EEAU.DE", true},
		{"WPEA", "WPEA.PA", true},
		{"DTLA", "DTLA.L", true},
		{"XAUUSD", "GC=F", true},
		{"NTSX-US", "NTSX", true},
		{"MTH", "", false},
		{"DBMFE", "", false},
		{"MFEH", "", false},
		{"ERESMONDEM", "", false},
	} {
		got, ok := c.yahooSymbol(ctx, tc.id)
		if got != tc.want || ok != tc.ok {
			t.Errorf("yahooSymbol(%q) = (%q, %v), want (%q, %v)", tc.id, got, ok, tc.want, tc.ok)
		}
	}
}
