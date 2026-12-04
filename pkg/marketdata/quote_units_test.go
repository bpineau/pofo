package marketdata

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

// ANX.PA (LU1681038243). Yahoo changes units one week before the published
// ex-date. Both sides match independent, split-adjusted EUR quotes.
func TestAmundiNasdaqSplitInCachedHistory(t *testing.T) {
	from := time.Date(2026, 11, 13, 0, 0, 0, 0, time.UTC)
	c := NewClient(t.TempDir())
	c.Offline = true
	for _, raw := range []bool{false, true} {
		for _, prior := range []float64{288.75, 4.8125} {
			s := &Series{Symbol: "ANX.PA", Currency: "EUR", Source: "yahoo", Points: []Point{{Date: from, Close: prior}, {Date: from.AddDate(0, 0, 3), Close: 4.77667}}}
			c.saveCacheAs(viewKey(s.Symbol, raw), s, from)
			reader := NewClient(c.CacheDir)
			reader.Offline = true
			got, err := reader.historyView(context.Background(), s.Symbol, from, raw)
			if err != nil || got.Points[0].Close != 4.8125 || got.Last().Close != 4.77667 {
				t.Fatalf("prior=%g raw=%v: %v, %v", prior, raw, got, err)
			}
		}
	}
}

func TestMorningstarRequestsMajorCurrency(t *testing.T) {
	for _, pair := range [][2]string{{"USD", "USD"}, {"GBp", "GBP"}} {
		t.Run(pair[0], func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Query().Get("currencyId") != pair[1] {
					t.Errorf("requested currency %q", r.URL.Query().Get("currencyId"))
				}
				fmt.Fprint(w, "[[1704067200000,117.89]]")
			}))
			defer srv.Close()
			c := NewClient("")
			c.MorningstarBase = srv.URL
			s, err := c.fetchMorningstar(context.Background(), "fund", resolution{Symbol: "fund", Currency: pair[0]}, time.Time{})
			if err != nil || s.Currency != pair[1] || s.Last().Close != 117.89 {
				t.Fatalf("series %v, error %v", s, err)
			}
		})
	}
}

// Old chart files can hold EUR values labelled USD. An offline reader cannot
// recover their original currency; an online reader must refetch them.
func TestLegacyMorningstarCacheCurrency(t *testing.T) {
	from := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	c := NewClient(t.TempDir())
	key := sourceCacheID("morningstar", "fund", false)
	cf := cacheFile{Version: 2, Source: "morningstar", Currency: "USD", Symbol: "fund", RequestedFrom: from.Format(time.DateOnly), FetchedAt: time.Now(), Dates: []string{from.Format(time.DateOnly)}, Closes: []float64{100}}
	b, err := json.Marshal(cf)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(c.cachePath(key), b, 0600); err != nil {
		t.Fatal(err)
	}
	if _, ok := c.loadCache(key, from); ok {
		t.Fatal("old chart served as fresh")
	}
	c.Offline = true
	if _, _, ok := c.loadCacheAnyAge(key, from); ok {
		t.Fatal("old chart served as offline fallback")
	}
}
