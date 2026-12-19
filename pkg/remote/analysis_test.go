package remote

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bpineau/pofo/pkg/analyze"
	"github.com/bpineau/pofo/pkg/marketdata"
	"github.com/bpineau/pofo/pkg/portfolio"
)

func fixtureSource() analyze.SeriesSource {
	src := analyze.SeriesSource{}
	for j, id := range []string{"AAA", "BBB", "BENCH"} {
		s := &marketdata.Series{Symbol: id, Currency: "EUR", Source: "fixture"}
		v := 100.
		for k := 0; k < 84; k++ {
			v *= 1 + .005 + .03*math.Sin(float64(k+j))
			s.Points = append(s.Points, marketdata.Point{Date: time.Date(2018, time.Month(1+k), 28, 0, 0, 0, 0, time.UTC), Close: v})
		}
		if j == 1 {
			s.Points = s.Points[12:72]
		}
		src[id] = s
	}
	return src
}
func TestAssetDirectParityAndNull(t *testing.T) {
	src := fixtureSource()
	s := New(src, "test")
	result, err := s.Execute(context.Background(), "analyze_assets", []byte(`{"ids":["AAA"],"benchmark_id":"BENCH","sections":["identity","statistics","annual_returns","drawdowns"]}`))
	if err != nil {
		t.Fatal(err)
	}
	a := result.Data.(AssetsData).Assets[0]
	direct, err := analyze.Asset(context.Background(), src, "AAA", analyze.Options{Currency: "EUR", Benchmark: "BENCH", ExactOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	if float64(a.Statistics.CAGR) != direct.Stats.CAGR*100 || a.Relative == nil || float64(a.Relative.Beta) != direct.Relative.Beta {
		t.Fatalf("parity: %+v", a)
	}
	b, err := json.Marshal(Number(math.NaN()))
	if err != nil || string(b) != "null" {
		t.Fatalf("undefined: %s %v", b, err)
	}
}
func TestPortfoliosCommonWindowFeeAndBuyHold(t *testing.T) {
	src := fixtureSource()
	s := New(src, "test")
	input := `{"portfolios":[{"holdings":[{"id":"AAA","weight_pct":60},{"id":"BBB","weight_pct":40}],"rebalance_days":0,"annual_fee_pct":1},{"holdings":[{"id":"AAA","weight_pct":100}]}],"sections":["statistics","composition","correlations","attribution"]}`
	r, err := s.Execute(context.Background(), "analyze_portfolio", []byte(input))
	if err != nil {
		t.Fatal(err)
	}
	out := r.Data.(PortfoliosData)
	if r.Meta.EffectiveWindow.From != "2019-01-28" || r.Meta.EffectiveWindow.To != "2023-12-28" {
		t.Fatalf("window %+v", r.Meta.EffectiveWindow)
	}
	spec, err := portfolio.NewSpecWith("", portfolio.SpecOptions{RebalanceDays: ptr(0), EnvelopeFees: ptr(0.01)}, portfolio.Line{ID: "AAA", Weight: .6}, portfolio.Line{ID: "BBB", Weight: .4})
	if err != nil {
		t.Fatal(err)
	}
	d, err := analyze.Portfolio(context.Background(), src, spec, analyze.Options{Currency: "EUR", CorrelationFrequency: marketdata.Monthly, ExactOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	if float64(out.Portfolios[0].Statistics.CAGR) != d.Stats.CAGR*100 {
		t.Fatal("fee/buy-hold parity")
	}
	if out.Portfolios[0].Statistics.Years != out.Portfolios[1].Statistics.Years {
		t.Fatal("different windows")
	}
	if _, err = json.Marshal(r); err != nil {
		t.Fatal(err)
	}
}
func TestIdentityOnlyDoesNotLoad(t *testing.T) {
	s := New(nil, "test")
	r, err := s.Execute(context.Background(), "analyze_assets", []byte(`{"ids":["IWDA"],"sections":["identity","metadata"],"data_policy":"cache_only"}`))
	if err != nil {
		t.Fatal(err)
	}
	d := r.Data.(AssetsData).Assets[0]
	if d.Identity == nil || d.Statistics != nil || d.Provenance != nil {
		t.Fatalf("%+v", d)
	}
}
func TestAtomicPortfolioValidation(t *testing.T) {
	s := New(nil, "test")
	called := false
	s.BeforeFetch = func(context.Context, string) error { called = true; return nil }
	_, err := s.Execute(context.Background(), "analyze_portfolio", []byte(`{"portfolios":[{"holdings":[{"id":"IWDA","weight_pct":100}]},{"holdings":[{"id":"IWDA","weight_pct":99}]}]}`))
	if err == nil || called {
		t.Fatalf("validation did IO: err=%v calls=%v", err, called)
	}
}

func TestComparisonRejectsDisjointQuotedCalendars(t *testing.T) {
	src := fixtureSource()
	for i := range src["BBB"].Points {
		src["BBB"].Points[i].Date = src["BBB"].Points[i].Date.AddDate(0, 0, 1)
	}
	s := New(src, "test")
	_, err := s.Execute(context.Background(), "analyze_portfolio", []byte(`{"portfolios":[{"holdings":[{"id":"AAA","weight_pct":100}]},{"holdings":[{"id":"BBB","weight_pct":100}]}]}`))
	if err == nil || publicError(err).Code != "no_common_period" {
		t.Fatalf("compared different calendars: %v", err)
	}
}

// Remote tools set ExactOnly on every fetch; catalog-pinned FT assets (MTH,
// DBMFE) must still use their curated FT pin in both cached_or_fetch and
// cache_only, never falling through to bare Yahoo tickers or stale legacy
// unprefixed cache files.
func TestRemoteCatalogPinsHonorFTAndIgnoreLegacyCache(t *testing.T) {
	dir := t.TempDir()
	// Seed a stale legacy DBMFE.json (pre-source-prefix) and a stray MTH.json.
	staleBody := `{"v":3,"symbol":"DBMFE","name":"Old","currency":"EUR","source":"ft","requested_from":"2000-01-01","fetched_at":"2025-01-01T00:00:00Z","dates":["2025-06-01","2025-06-02"],"closes":[100,101]}`
	if err := os.WriteFile(filepath.Join(dir, "DBMFE.json"), []byte(staleBody), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "MTH.json"), []byte(strings.ReplaceAll(staleBody, "DBMFE", "MTH")), 0o644); err != nil {
		t.Fatal(err)
	}

	var dates, vals []string
	start := time.Date(2025, 1, 2, 0, 0, 0, 0, time.UTC)
	for i := 0; i < 80; i++ {
		d := start.AddDate(0, 0, i)
		dates = append(dates, fmt.Sprintf("%q", d.Format("2006-01-02T15:04:05")))
		vals = append(vals, fmt.Sprintf("%.2f", 100+float64(i)*0.2))
	}
	ftPayload := fmt.Sprintf(`{"Dates":[%s],"Elements":[{"Currency":"EUR","ComponentSeries":[{"Type":"Close","Values":[%s]}]}]}`,
		strings.Join(dates, ","), strings.Join(vals, ","))

	mux := http.NewServeMux()
	mux.HandleFunc("/data/chartapi/series", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(ftPayload))
	})
	mux.HandleFunc("/v8/finance/chart/MTH", func(w http.ResponseWriter, r *http.Request) {
		t.Error("remote analyze_assets must never query bare Yahoo MTH")
		http.Error(w, "unexpected", http.StatusInternalServerError)
	})
	mux.HandleFunc("/v8/finance/chart/DBMFE", func(w http.ResponseWriter, r *http.Request) {
		t.Error("remote analyze_assets must never query bare Yahoo DBMFE")
		http.Error(w, "unexpected", http.StatusNotFound)
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	c := marketdata.NewClient(dir)
	c.ChartBase, c.SearchBase, c.StooqBase = srv.URL, srv.URL, srv.URL
	c.FTBase, c.BoursoramaBase, c.MorningstarBase = srv.URL, srv.URL, srv.URL
	c.JustETFBase, c.AirfundBase, c.IMGPBase = srv.URL, srv.URL, srv.URL

	svc := New(c, "test")
	for _, policy := range []string{"cached_or_fetch", "cache_only"} {
		body := fmt.Sprintf(`{"ids":["MTH","DBMFE"],"sections":["statistics"],"data_policy":%q}`, policy)
		res, err := svc.Execute(context.Background(), "analyze_assets", []byte(body))
		if err != nil {
			t.Fatalf("policy=%s: %v", policy, err)
		}
		assets := res.Data.(AssetsData).Assets
		for _, a := range assets {
			if a.Provenance == nil || a.Provenance.Source != "ft" || a.Provenance.Currency != "EUR" {
				t.Fatalf("policy=%s %s: provenance=%+v, want ft EUR", policy, a.RequestedID, a.Provenance)
			}
			if a.Provenance.Window.To != "2025-03-22" {
				t.Fatalf("policy=%s %s: window=%+v, want fresh FT end 2025-03-22", policy, a.RequestedID, a.Provenance.Window)
			}
		}
	}
}
