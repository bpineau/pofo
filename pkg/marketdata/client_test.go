package marketdata

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func chartJSON(symbol string, days []time.Time, closes []float64) string {
	ts, cl := "", ""
	for i := range days {
		if i > 0 {
			ts += ","
			cl += ","
		}
		// 14:30 UTC, like a US close.
		ts += fmt.Sprint(days[i].Add(14*time.Hour + 30*time.Minute).Unix())
		cl += fmt.Sprint(closes[i])
	}
	return fmt.Sprintf(`{"chart":{"result":[{"meta":{"currency":"USD","symbol":%q,"longName":"Test Fund %s"},"timestamp":[%s],"indicators":{"quote":[{"close":[%s]}],"adjclose":[{"adjclose":[%s]}]}}],"error":null}}`,
		symbol, symbol, ts, cl, cl)
}

// chartJSONOpens is chartJSON with the open column Yahoo serves next to the
// close, which the open-anchored nowcast reads.
func chartJSONOpens(symbol string, days []time.Time, opens, closes []float64) string {
	ts, op, cl := "", "", ""
	for i := range days {
		if i > 0 {
			ts, op, cl = ts+",", op+",", cl+","
		}
		ts += fmt.Sprint(days[i].Add(14*time.Hour + 30*time.Minute).Unix())
		op += fmt.Sprint(opens[i])
		cl += fmt.Sprint(closes[i])
	}
	return fmt.Sprintf(`{"chart":{"result":[{"meta":{"currency":"USD","symbol":%q,"longName":"Test Fund %s"},"timestamp":[%s],"indicators":{"quote":[{"open":[%s],"close":[%s]}],"adjclose":[{"adjclose":[%s]}]}}],"error":null}}`,
		symbol, symbol, ts, op, cl, cl)
}

func testDays(n int) []time.Time {
	out := make([]time.Time, n)
	for i := range out {
		out[i] = time.Date(2020, 1, 6, 0, 0, 0, 0, time.UTC).AddDate(0, 0, i)
	}
	return out
}

func newTestClient(t *testing.T, dir string, mux *http.ServeMux) (*Client, *httptest.Server) {
	t.Helper()
	ts := httptest.NewServer(mux)
	c := NewClient(dir)
	stubAllBases(c, ts.URL)
	c.retryDelay = time.Millisecond
	return c, ts
}

// stubAllBases points every data source at the test server so that no test
// can ever reach the real APIs.
func stubAllBases(c *Client, base string) {
	c.ChartBase, c.SearchBase, c.StooqBase = base, base, base
	c.CookieBase = base // the v7 quote path bootstraps its cookie here
	c.FTBase, c.BoursoramaBase, c.MorningstarBase = base, base, base
	c.JustETFBase = base
	c.EurostatBase = base
	c.FredBase = base
	c.FedBoardBase = base
	c.DBnomicsBase = base
	c.NYFedBase = base
	c.ECBBase = base
	c.CBOEBase = base
	c.AirfundBase = base
	c.IMGPBase = base
	c.retryDelay = time.Millisecond
}

func TestHistoryFetchParseAndCache(t *testing.T) {
	days := testDays(3)
	closes := []float64{100, 101.5, 99}
	requests := 0
	mux := http.NewServeMux()
	mux.HandleFunc("/v8/finance/chart/VOO", func(w http.ResponseWriter, r *http.Request) {
		requests++
		fmt.Fprint(w, chartJSON("VOO", days, closes))
	})
	dir := t.TempDir()
	c, srv := newTestClient(t, dir, mux)
	from := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)

	s, err := c.History(context.Background(), "VOO", from)
	if err != nil {
		t.Fatal(err)
	}
	if s.Name != "Test Fund VOO" || s.Currency != "USD" || len(s.Points) != 3 {
		t.Fatalf("series misread: %+v", s)
	}
	if !s.Points[0].Date.Equal(days[0]) {
		t.Errorf("date not normalized to midnight UTC: %v", s.Points[0].Date)
	}
	if s.Points[2].Close != 99 {
		t.Errorf("close: %v", s.Points[2].Close)
	}

	// A second client (without the memo) pointing at a dead server must
	// serve the same series from the disk cache, with no network request.
	srv.Close()
	c2 := NewClient(dir)
	stubAllBases(c2, srv.URL)
	s2, err := c2.History(context.Background(), "VOO", from)
	if err != nil {
		t.Fatalf("the cache should have answered: %v", err)
	}
	if len(s2.Points) != 3 || s2.Points[1].Close != 101.5 {
		t.Fatalf("corrupted cache: %+v", s2.Points)
	}
	if requests != 1 {
		t.Errorf("expected exactly 1 request, counted: %d", requests)
	}
}

func TestHistoryCacheExpiry(t *testing.T) {
	days := testDays(2)
	requests := 0
	mux := http.NewServeMux()
	mux.HandleFunc("/v8/finance/chart/SPY", func(w http.ResponseWriter, r *http.Request) {
		requests++
		fmt.Fprint(w, chartJSON("SPY", days, []float64{10, 11}))
	})
	dir := t.TempDir()
	c, srv := newTestClient(t, dir, mux)
	defer srv.Close()
	from := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)

	if _, err := c.History(context.Background(), "SPY", from); err != nil {
		t.Fatal(err)
	}
	// With a negative MaxAge the cache is always stale: a new request.
	c2 := NewClient(dir)
	stubAllBases(c2, srv.URL)
	c2.MaxAge = -time.Second
	if _, err := c2.History(context.Background(), "SPY", from); err != nil {
		t.Fatal(err)
	}
	if requests != 2 {
		t.Errorf("expected 2 requests, counted: %d", requests)
	}
}

func TestHistoryStaleCacheFallback(t *testing.T) {
	days := testDays(3)
	requests := 0
	mux := http.NewServeMux()
	mux.HandleFunc("/v8/finance/chart/SPY", func(w http.ResponseWriter, r *http.Request) {
		requests++
		if requests > 1 {
			http.Error(w, "boom", http.StatusInternalServerError)
			return
		}
		fmt.Fprint(w, chartJSON("SPY", days, []float64{10, 11, 12}))
	})
	mux.HandleFunc("/q/d/l/", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	})
	dir := t.TempDir()
	c, srv := newTestClient(t, dir, mux)
	defer srv.Close()
	from := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)

	if _, err := c.History(context.Background(), "SPY", from); err != nil {
		t.Fatal(err)
	}
	// Stale cache + failed refresh: the stale data must be served with a
	// warning, never lost.
	c2 := NewClient(dir)
	stubAllBases(c2, srv.URL)
	c2.MaxAge = -time.Second
	warned := false
	c2.Logf = func(format string, args ...any) {
		if strings.Contains(fmt.Sprintf(format, args...), "refreshing SPY failed") {
			warned = true
		}
	}
	s, err := c2.History(context.Background(), "SPY", from)
	if err != nil {
		t.Fatalf("the stale cache should have been served: %v", err)
	}
	if len(s.Points) != 3 || s.Points[2].Close != 12 {
		t.Fatalf("stale data altered: %+v", s.Points)
	}
	if !warned {
		t.Error("a stderr warning was expected")
	}
}

func TestFetchISINViaYahoo(t *testing.T) {
	// 100 points: deep enough for the resolution to be deemed reliable.
	days := testDays(100)
	closes := make([]float64, len(days))
	for i := range closes {
		closes[i] = 70 + float64(i)
	}
	searches := 0
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/finance/search", func(w http.ResponseWriter, r *http.Request) {
		searches++
		if q := r.URL.Query().Get("q"); q != "FR0000120271" {
			t.Errorf("unexpected search query: %q", q)
		}
		fmt.Fprint(w, `{"quotes":[{"symbol":"IWDA.AS","longname":"iShares Core MSCI World UCITS ETF","quoteType":"ETF"}]}`)
	})
	mux.HandleFunc("/v8/finance/chart/IWDA.AS", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, chartJSON("IWDA.AS", days, closes))
	})
	dir := t.TempDir()
	c, srv := newTestClient(t, dir, mux)
	from := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)

	s, err := c.Fetch(context.Background(), "FR0000120271", from)
	if err != nil {
		t.Fatal(err)
	}
	if s.Symbol != "IWDA.AS" || s.Source != "yahoo" || len(s.Points) != 100 {
		t.Fatalf("series resolved incorrectly: %+v", s)
	}
	// Resolution and history are cached on disk: a new client pointing at
	// a dead server must work without the network.
	srv.Close()
	c2 := NewClient(dir)
	stubAllBases(c2, srv.URL)
	if s2, err := c2.Fetch(context.Background(), "FR0000120271", from); err != nil || s2.Symbol != "IWDA.AS" {
		t.Errorf("resolution from the cache: %+v, %v", s2, err)
	}
	if searches != 1 {
		t.Errorf("expected exactly 1 search, counted: %d", searches)
	}
}

func TestFetchISINFallsBackToFT(t *testing.T) {
	days := testDays(80)
	var ftDates, ftCloses []string
	for i, d := range days {
		ftDates = append(ftDates, fmt.Sprintf("%q", d.Format("2006-01-02T15:04:05")))
		ftCloses = append(ftCloses, fmt.Sprintf("%g", 10.5+float64(i)))
	}
	mux := http.NewServeMux()
	// Yahoo does not know this fund.
	mux.HandleFunc("/v1/finance/search", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"quotes":[]}`)
	})
	mux.HandleFunc("/data/searchapi/searchsecurities", func(w http.ResponseWriter, r *http.Request) {
		if q := r.URL.Query().Get("query"); q != "DE0007164600" {
			t.Errorf("unexpected FT search: %q", q)
		}
		fmt.Fprint(w, `{"data":{"security":[{"name":"BGF World Technology A2","symbol":"DE0007164600:EUR","xid":"28295854","isPrimary":true}]}}`)
	})
	mux.HandleFunc("/data/chartapi/series", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("unexpected FT method: %s", r.Method)
		}
		var req struct {
			Elements []struct {
				Symbol string `json:"Symbol"`
			} `json:"elements"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Elements) != 1 || req.Elements[0].Symbol != "28295854" {
			t.Errorf("unexpected FT request body: %+v (%v)", req, err)
		}
		fmt.Fprintf(w, `{"Dates":[%s],"Elements":[{"Currency":"EUR","ComponentSeries":[{"Type":"Open","Values":[%s]},{"Type":"Close","Values":[%s]}]}]}`,
			strings.Join(ftDates, ","), strings.Join(ftCloses, ","), strings.Join(ftCloses, ","))
	})
	dir := t.TempDir()
	c, srv := newTestClient(t, dir, mux)
	from := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)

	s, err := c.Fetch(context.Background(), "DE0007164600", from)
	if err != nil {
		t.Fatal(err)
	}
	if s.Symbol != "DE0007164600" || s.Source != "ft" || s.Currency != "EUR" || s.Name != "BGF World Technology A2" {
		t.Fatalf("FT series misread: %+v", s)
	}
	if len(s.Points) != 80 || s.Points[0].Close != 10.5 || !s.Points[0].Date.Equal(days[0]) {
		t.Fatalf("FT points: %d points, first %+v", len(s.Points), s.Points[0])
	}
	// The FT resolution is cached: no further requests needed.
	srv.Close()
	c2 := NewClient(dir)
	stubAllBases(c2, srv.URL)
	if s2, err := c2.Fetch(context.Background(), "DE0007164600", from); err != nil || s2.Source != "ft" || len(s2.Points) != 80 {
		t.Errorf("FT reload from the cache: %+v, %v", s2, err)
	}
}

func TestFTSearchISINMustMatchTheHitSymbol(t *testing.T) {
	// Regression: FT's securities search is full-text and always answers
	// something, so an ISIN no listing carries came back as a completely
	// unrelated security (probing AT0000979794 resolved to "Adeia Inc.",
	// symbol 0M2A:LSE) whose prices were then served, and cached, as the
	// queried fund's own. A genuine hit carries the ISIN in its own symbol.
	days := testDays(80)
	var ftDates, ftCloses []string
	for i, d := range days {
		ftDates = append(ftDates, fmt.Sprintf("%q", d.Format("2006-01-02T15:04:05")))
		ftCloses = append(ftCloses, fmt.Sprintf("%g", 10.5+float64(i)))
	}
	serve := func(hit string) *http.ServeMux {
		mux := http.NewServeMux()
		mux.HandleFunc("/v1/finance/search", func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, `{"quotes":[]}`) // Yahoo knows neither.
		})
		mux.HandleFunc("/data/searchapi/searchsecurities", func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, `{"data":{"security":[%s]}}`, hit)
		})
		mux.HandleFunc("/data/chartapi/series", func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprintf(w, `{"Dates":[%s],"Elements":[{"Currency":"USD","ComponentSeries":[{"Type":"Close","Values":[%s]}]}]}`,
				strings.Join(ftDates, ","), strings.Join(ftCloses, ","))
		})
		mux.HandleFunc("/recherche/ajax", func(w http.ResponseWriter, r *http.Request) {}) // Boursorama neither.
		return mux
	}
	from := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)

	t.Run("stranger rejected", func(t *testing.T) {
		c, srv := newTestClient(t, t.TempDir(), serve(
			`{"name":"Adeia Inc.","symbol":"0M2A:LSE","xid":"449940151","isPrimary":true}`))
		defer srv.Close()
		if s, err := c.Fetch(context.Background(), "AT0000979794", from); err == nil {
			t.Fatalf("adopted %q (%s) with %d points", s.Name, s.Symbol, len(s.Points))
		}
	})

	t.Run("the ISIN's own listing accepted", func(t *testing.T) {
		c, srv := newTestClient(t, t.TempDir(), serve(
			`{"name":"Man AHL Diversified DN USD","symbol":"IE0000360275:USD","xid":"449940152","isPrimary":true}`))
		defer srv.Close()
		s, err := c.Fetch(context.Background(), "IE0000360275", from)
		if err != nil {
			t.Fatal(err)
		}
		if s.Source != "ft" || s.Currency != "USD" || len(s.Points) != 80 {
			t.Fatalf("FT series misread: %+v (%d points)", s, len(s.Points))
		}
	})
}

func TestFetchISINPicksDeepestCandidate(t *testing.T) {
	// The first candidate (a moribund exchange listing) has only one point;
	// the second (a Morningstar "fund" entry) has a deep history and must
	// be picked even though it comes later in the initial ranking.
	deep := testDays(90)
	deepCloses := make([]float64, len(deep))
	for i := range deepCloses {
		deepCloses[i] = 100 + float64(i)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/finance/search", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"quotes":[
			{"symbol":"ERDV.F","longname":"BGF World Healthscience (Frankfurt)","quoteType":"EQUITY"},
			{"symbol":"0P0000VHO6.F","longname":"BGF World Healthscience A2","quoteType":"MUTUALFUND"}]}`)
	})
	mux.HandleFunc("/v8/finance/chart/ERDV.F", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, chartJSON("ERDV.F", testDays(1), []float64{42}))
	})
	mux.HandleFunc("/v8/finance/chart/0P0000VHO6.F", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, chartJSON("0P0000VHO6.F", deep, deepCloses))
	})
	c, srv := newTestClient(t, t.TempDir(), mux)
	defer srv.Close()

	s, err := c.Fetch(context.Background(), "LU0171307068", time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if s.Symbol != "0P0000VHO6.F" || len(s.Points) != 90 {
		t.Fatalf("the deepest candidate should have won: %s (%d points)", s.Symbol, len(s.Points))
	}
}

func TestFetchISINViaBoursoramaMorningstar(t *testing.T) {
	// Yahoo, FT and the Morningstar screener find nothing by ISIN (the
	// screener route is simply not stubbed here, so it errors); Boursorama,
	// the second bridge, supplies the Morningstar identifier, and the
	// Morningstar timeseries API carries the history.
	deep := testDays(70)
	var rows []string
	for i, d := range deep {
		rows = append(rows, fmt.Sprintf("[%d, %g]", d.UnixMilli(), 8+float64(i)*0.1))
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/finance/search", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"quotes":[]}`)
	})
	mux.HandleFunc("/data/searchapi/searchsecurities", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"data":{"security":[]}}`)
	})
	mux.HandleFunc("/recherche/ajax", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Requested-With") != "XMLHttpRequest" {
			t.Error("expected XMLHttpRequest header")
		}
		fmt.Fprint(w, `<a href="/bourse/opcvm/cours/0P0000VHO6/" class="search__list-link"><span class="search__item-title">BGF World Healthscience A2 </span></a>`)
	})
	mux.HandleFunc("/api/rest.svc/timeseries_price/"+morningstarToken, func(w http.ResponseWriter, r *http.Request) {
		// The disambiguating suffix must be there: without it the real
		// service answers an empty array with HTTP 200.
		if id := r.URL.Query().Get("id"); id != "0P0000VHO6"+morningstarIDSuffix {
			t.Errorf("unexpected morningstar identifier: %q", id)
		}
		fmt.Fprintf(w, "[%s]", strings.Join(rows, ","))
	})
	dir := t.TempDir()
	c, srv := newTestClient(t, dir, mux)
	from := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)

	s, err := c.Fetch(context.Background(), "US0378331005", from)
	if err != nil {
		t.Fatal(err)
	}
	if s.Symbol != "US0378331005" || s.Source != "morningstar" || len(s.Points) != 70 {
		t.Fatalf("Boursorama→Morningstar bridge: %+v (%d points)", s, len(s.Points))
	}
	if s.Name != "BGF World Healthscience A2" {
		t.Errorf("name extracted from the HTML: %q", s.Name)
	}
	if !s.Points[0].Date.Equal(deep[0]) || s.Points[0].Close != 8 {
		t.Errorf("first point: %+v", s.Points[0])
	}
	// Resolution and history cached: replayable without the network.
	srv.Close()
	c2 := NewClient(dir)
	stubAllBases(c2, srv.URL)
	if s2, err := c2.Fetch(context.Background(), "US0378331005", from); err != nil || s2.Source != "morningstar" || len(s2.Points) != 70 {
		t.Errorf("Morningstar reload from the cache: %v", err)
	}
}

func TestFetchISINViaMorningstarScreener(t *testing.T) {
	// Yahoo and FT find nothing by ISIN, and Boursorama (which only indexes
	// the French distribution list) finds nothing either. Morningstar's own
	// screener does: it supplies the fund id, the name and the quote
	// currency, which the timeseries API never reports.
	deep := testDays(70)
	var rows []string
	for i, d := range deep {
		rows = append(rows, fmt.Sprintf("[%d, %g]", d.UnixMilli(), 8+float64(i)*0.1))
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/finance/search", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"quotes":[]}`)
	})
	mux.HandleFunc("/data/searchapi/searchsecurities", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"data":{"security":[]}}`)
	})
	mux.HandleFunc("/recherche/ajax", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `<div>Aucun r&eacute;sultat</div>`)
	})
	mux.HandleFunc("/api/rest.svc/"+morningstarToken+"/security/screener", func(w http.ResponseWriter, r *http.Request) {
		if term := r.URL.Query().Get("term"); term != "IE0000360275" {
			t.Errorf("unexpected screener term: %q", term)
		}
		// The exact-ISIN row must win over the full-text hit listed first.
		fmt.Fprint(w, `{"total":2,"rows":[
			{"SecId":"F00001GMHF","Name":"HEL (Gross) MAN AHL Diversified","currencyId":"CU$$$$$USD"},
			{"SecId":"F0GBR05B68","Name":"Man AHL Diversified DN USD","isin":"IE0000360275","currencyId":"CU$$$$$USD"}]}`)
	})
	mux.HandleFunc("/api/rest.svc/timeseries_price/"+morningstarToken, func(w http.ResponseWriter, r *http.Request) {
		if id := r.URL.Query().Get("id"); id != "F0GBR05B68"+morningstarIDSuffix {
			t.Errorf("unexpected morningstar identifier: %q", id)
		}
		fmt.Fprintf(w, "[%s]", strings.Join(rows, ","))
	})
	c, _ := newTestClient(t, t.TempDir(), mux)
	from := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)

	s, err := c.Fetch(context.Background(), "IE0000360275", from)
	if err != nil {
		t.Fatal(err)
	}
	if s.Source != "morningstar" || len(s.Points) != 70 {
		t.Fatalf("screener bridge: %+v (%d points)", s, len(s.Points))
	}
	if s.Name != "Man AHL Diversified DN USD" {
		t.Errorf("the exact-ISIN row should have won, got name %q", s.Name)
	}
	if s.Currency != "USD" {
		t.Errorf("the screener reports the currency the timeseries API withholds, got %q", s.Currency)
	}
}

func TestMorningstarCurrency(t *testing.T) {
	cases := map[string]string{
		"CU$$$$$USD": "USD",
		"CU$$$$$EUR": "EUR",
		"eur":        "EUR",
		"":           "",
		"CU$$$$$":    "",
		"nonsense":   "",
	}
	for in, want := range cases {
		if got := morningstarCurrency(in); got != want {
			t.Errorf("morningstarCurrency(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFetchMorningstarXMLException(t *testing.T) {
	cases := []struct {
		name string
		body string
		want string
	}{
		{
			name: "web service exception surfaces status code and message",
			body: `<WebServiceException><StatusCode>102</StatusCode><StatusMessage>Authorization failed. Please contact webservice administrator.</StatusMessage></WebServiceException>`,
			want: "status 102: Authorization failed",
		},
		{
			name: "non-XML garbage keeps generic unreadable error",
			body: `<html>502 Bad Gateway</html>`,
			want: "unreadable morningstar response",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			mux := http.NewServeMux()
			mux.HandleFunc("/api/rest.svc/timeseries_price/"+morningstarToken, func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprint(w, tc.body)
			})
			c, srv := newTestClient(t, t.TempDir(), mux)
			defer srv.Close()

			_, err := c.fetchMorningstar(context.Background(), "IE0000360275",
				resolution{Source: "morningstar", Symbol: "F0GBR05B68", Currency: "EUR"},
				time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, want substring %q", err, tc.want)
			}
			if absent(err) {
				t.Errorf("auth/parse failure must not be marked absent: %v", err)
			}
		})
	}
}

func TestMorningstarDisabledByDefault(t *testing.T) {
	if got := NewClient("").MorningstarBase; got != "" {
		t.Fatalf("NewClient().MorningstarBase = %q, want empty (disabled by default)", got)
	}

	t.Run("unknown ISIN skips morningstar and boursorama and returns ErrUnknownIdentifier", func(t *testing.T) {
		mux := http.NewServeMux()
		mux.HandleFunc("/v1/finance/search", func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, `{"quotes":[]}`)
		})
		mux.HandleFunc("/data/searchapi/searchsecurities", func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, `{"data":{"security":[]}}`)
		})
		mux.HandleFunc("/recherche/ajax", func(w http.ResponseWriter, r *http.Request) {
			t.Error("boursorama must not be called when MorningstarBase is empty")
		})
		mux.HandleFunc("/api/rest.svc/", func(w http.ResponseWriter, r *http.Request) {
			t.Error("morningstar must not be called when MorningstarBase is empty")
		})
		c, srv := newTestClient(t, t.TempDir(), mux)
		defer srv.Close()
		c.MorningstarBase = ""

		_, err := c.Fetch(context.Background(), "US0378331005", from2020())
		if !errors.Is(err, ErrUnknownIdentifier) {
			t.Fatalf("err = %v, want ErrUnknownIdentifier", err)
		}
	})

	t.Run("legacy cached morningstar resolution keeps stale cached prices with warning", func(t *testing.T) {
		dir := t.TempDir()
		days := testDays(70)
		mux := http.NewServeMux()
		mux.HandleFunc("/v1/finance/search", func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, `{"quotes":[]}`)
		})
		mux.HandleFunc("/data/searchapi/searchsecurities", func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, `{"data":{"security":[]}}`)
		})
		c, srv := newTestClient(t, dir, mux)
		defer srv.Close()
		c.MorningstarBase = ""
		c.MaxAge = time.Hour

		const isin = "US0378331005"
		c.saveResolution(isin, resolution{Source: "morningstar", Symbol: "F00000TEST", Name: "Legacy Fund", Currency: "EUR"})
		seed := &Series{Symbol: isin, Name: "Legacy Fund", Currency: "EUR", Source: "morningstar"}
		for i, d := range days {
			seed.Points = append(seed.Points, Point{Date: d, Close: 100 + float64(i)})
		}
		c.saveCacheAs(sourceCacheID("morningstar", isin, false), seed, days[0])
		// Backdate fetched_at so the cache is expired and triggers a refresh attempt.
		path := c.cachePath(sourceCacheID("morningstar", isin, false))
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var cf cacheFile
		if err := json.Unmarshal(raw, &cf); err != nil {
			t.Fatal(err)
		}
		cf.FetchedAt = time.Now().Add(-48 * time.Hour)
		updated, _ := json.Marshal(cf)
		if err := os.WriteFile(path, updated, 0o644); err != nil {
			t.Fatal(err)
		}

		s, err := c.Fetch(context.Background(), isin, days[0])
		if err != nil {
			t.Fatalf("stale morningstar cache should survive while disabled: %v", err)
		}
		if s.Source != "morningstar" || len(s.Points) != len(days) {
			t.Fatalf("got %+v (%d pts), want cached morningstar series", s, len(s.Points))
		}
		joined := strings.Join(s.Warnings, "\n")
		if !strings.Contains(joined, "keeping cached data") {
			t.Errorf("expected stale-cache warning, got %v", s.Warnings)
		}
	})

	t.Run("legacy cached morningstar resolution without price cache re-resolves via FT", func(t *testing.T) {
		dir := t.TempDir()
		days := testDays(70)
		mux := http.NewServeMux()
		mux.HandleFunc("/v1/finance/search", func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, `{"quotes":[]}`)
		})
		mux.HandleFunc("/data/searchapi/searchsecurities", func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, `{"data":{"security":[{"name":"Recovered Fund","symbol":"US0378331005:EUR","xid":"9999"}]}}`)
		})
		mux.HandleFunc("/data/chartapi/series", func(w http.ResponseWriter, r *http.Request) {
			fmt.Fprint(w, ftSeriesJSON(days, 50))
		})
		c, srv := newTestClient(t, dir, mux)
		defer srv.Close()
		c.MorningstarBase = ""

		const isin = "US0378331005"
		c.saveResolution(isin, resolution{Source: "morningstar", Symbol: "F00000TEST", Name: "Legacy Fund", Currency: "EUR"})

		s, err := c.Fetch(context.Background(), isin, days[0])
		if err != nil {
			t.Fatalf("re-resolution via FT failed: %v", err)
		}
		if s.Source != "ft" || len(s.Points) != len(days) {
			t.Fatalf("got source=%q (%d pts), want ft", s.Source, len(s.Points))
		}
	})
}

func TestTrimMWRDPredecessor(t *testing.T) {
	days := []time.Time{
		time.Date(2016, 11, 17, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 16, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 17, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 1, 18, 0, 0, 0, 0, time.UTC),
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/data/chartapi/series", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, ftSeriesJSON(days, 100))
	})
	c, srv := newTestClient(t, t.TempDir(), mux)
	defer srv.Close()

	s, err := c.historyFT(context.Background(), "IE000BI8OT95",
		resolution{Source: "ft", Symbol: "MWRD", Xid: "101937627", Currency: "EUR"},
		time.Date(2016, 1, 1, 0, 0, 0, 0, time.UTC), false)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Points) != 2 || !s.Points[0].Date.Equal(mwrdInception) {
		t.Fatalf("IE000BI8OT95 points = %+v, want trimmed to 2024-01-17..", s.Points)
	}
	// Other FT assets must not be trimmed.
	other, err := c.historyFT(context.Background(), "FR0012336683",
		resolution{Source: "ft", Symbol: "FR0012336683", Xid: "535647031", Currency: "EUR"},
		time.Date(2016, 1, 1, 0, 0, 0, 0, time.UTC), false)
	if err != nil {
		t.Fatal(err)
	}
	if len(other.Points) != 4 {
		t.Fatalf("other FT asset trimmed unexpectedly: %+v", other.Points)
	}
}

func TestFetchTickerFallsBackToSearch(t *testing.T) {
	// NTSG does not exist as such on Yahoo (404): the search-based resolution
	// must find the European listing of the same ticker (NTSG.MI), preferring
	// it over a deeper namesake fund under a different ticker.
	days := testDays(100)
	closes := make([]float64, len(days))
	for i := range closes {
		closes[i] = 30 + float64(i)*0.1
	}
	searches := 0
	mux := http.NewServeMux()
	mux.HandleFunc("/v8/finance/chart/QQZZ", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not found", http.StatusNotFound)
	})
	mux.HandleFunc("/v1/finance/search", func(w http.ResponseWriter, r *http.Request) {
		searches++
		fmt.Fprint(w, `{"quotes":[
			{"symbol":"OTHER.F","longname":"Unrelated fund","quoteType":"MUTUALFUND"},
			{"symbol":"QQZZ.MI","longname":"WisdomTree Global Efficient Core UCITS ETF","quoteType":"ETF"}]}`)
	})
	mux.HandleFunc("/v8/finance/chart/QQZZ.MI", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, chartJSON("QQZZ.MI", days, closes))
	})
	dir := t.TempDir()
	c, srv := newTestClient(t, dir, mux)
	from := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)

	s, err := c.Fetch(context.Background(), "qqzz", from)
	if err != nil {
		t.Fatal(err)
	}
	if s.Symbol != "QQZZ.MI" || len(s.Points) != 100 {
		t.Fatalf("ticker resolution: %s (%d points)", s.Symbol, len(s.Points))
	}
	// The resolution is cached: replayable without the network.
	srv.Close()
	c2 := NewClient(dir)
	stubAllBases(c2, srv.URL)
	if s2, err := c2.Fetch(context.Background(), "QQZZ", from); err != nil || s2.Symbol != "QQZZ.MI" {
		t.Errorf("ticker resolution from the cache: %+v, %v", s2, err)
	}
	if searches != 1 {
		t.Errorf("expected exactly 1 search, counted: %d", searches)
	}
}

func TestFetchTickerRejectsUnrelatedFuzzyMatch(t *testing.T) {
	// Regression: a bare ticker with no exact listing anywhere must never
	// adopt a fuzzy name-search hit that has nothing to do with it. FT's
	// searchsecurities is a full-text search, so a query like "GLOBALEQ"
	// fuzzily matched "Fineco AM MSCI World Semiconductors …" (a wildly
	// different instrument, symbol FAMMWS) and pofo served it, producing
	// delirious statistics. (The real "MSCIWORLD" is now a catalog alias, so
	// this uses an unrelated query that still exercises the fuzzy gate.)
	days := testDays(120)
	closes := make([]float64, len(days))
	for i := range closes {
		closes[i] = 50 + float64(i) // deep, so depth alone would let it win
	}
	var ftDates, ftCloses []string
	for i, d := range days {
		ftDates = append(ftDates, fmt.Sprintf("%q", d.Format("2006-01-02T15:04:05")))
		ftCloses = append(ftCloses, fmt.Sprintf("%g", closes[i]))
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/v8/finance/chart/GLOBALEQ", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not found", http.StatusNotFound)
	})
	mux.HandleFunc("/v1/finance/search", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"quotes":[]}`)
	})
	mux.HandleFunc("/data/searchapi/searchsecurities", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"data":{"security":[{"name":"Fineco AM MSCI World Semiconductors and Semiconductor Equipment 20% Capped UCITS ETF A EUR Acc","symbol":"FAMMWS:MIL:EUR","xid":"99999","isPrimary":true}]}}`)
	})
	mux.HandleFunc("/data/chartapi/series", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"Dates":[%s],"Elements":[{"Currency":"EUR","ComponentSeries":[{"Type":"Open","Values":[%s]},{"Type":"Close","Values":[%s]}]}]}`,
			strings.Join(ftDates, ","), strings.Join(ftCloses, ","), strings.Join(ftCloses, ","))
	})
	mux.HandleFunc("/recherche/ajax", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, ``) // Boursorama knows nothing either.
	})
	c, srv := newTestClient(t, t.TempDir(), mux)
	defer srv.Close()

	s, err := c.Fetch(context.Background(), "GLOBALEQ", time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC))
	if err == nil {
		t.Fatalf("expected no usable source, got %q (%s) with %d points", s.Name, s.Symbol, len(s.Points))
	}
}

func TestFetchIndexAssetServesEmbeddedReconstruction(t *testing.T) {
	// A catalog "index" benchmark (MSCIWORLD) is served entirely from its
	// embedded total-return reconstruction: long by default (no SIM suffix),
	// in its native USD, with zero network calls.
	hit := false
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		hit = true
		http.Error(w, "no network for an index asset", http.StatusInternalServerError)
	})
	c, srv := newTestClient(t, t.TempDir(), mux)
	defer srv.Close()

	from := time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC)
	s, err := c.Fetch(context.Background(), "msci-world", from)
	if err != nil {
		t.Fatal(err)
	}
	if s.Source != "index" || s.Currency != "USD" || s.Symbol != "MSCIWORLD" {
		t.Fatalf("index series metadata: %+v", s)
	}
	if len(s.Points) < 500 || s.First().Date.After(time.Date(1980, 2, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("expected a long series trimmed to 1980: %d points from %v", len(s.Points), s.First().Date)
	}
	if hit {
		t.Error("an index asset must never touch the network")
	}
}

func TestFetchTickerUppercases(t *testing.T) {
	days := testDays(2)
	mux := http.NewServeMux()
	mux.HandleFunc("/v8/finance/chart/VOO", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, chartJSON("VOO", days, []float64{10, 11}))
	})
	c, srv := newTestClient(t, t.TempDir(), mux)
	defer srv.Close()
	s, err := c.Fetch(context.Background(), "voo", time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC))
	if err != nil || s.Symbol != "VOO" {
		t.Errorf("lowercase ticker: %+v, %v", s, err)
	}
}

func TestHistoryFallsBackToStooq(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/v8/finance/chart/", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not found", http.StatusNotFound)
	})
	mux.HandleFunc("/q/d/l/", func(w http.ResponseWriter, r *http.Request) {
		if s := r.URL.Query().Get("s"); s != "xyz.us" {
			t.Errorf("unexpected stooq symbol: %q", s)
		}
		fmt.Fprint(w, "Date,Open,High,Low,Close,Volume\n2020-01-06,1,1,1,42.5,100\n2020-01-07,1,1,1,43,100\n")
	})
	dir := t.TempDir()
	c, srv := newTestClient(t, dir, mux)
	defer srv.Close()

	s, err := c.History(context.Background(), "XYZ", time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if s.Source != "stooq" || len(s.Points) != 2 || s.Points[0].Close != 42.5 {
		t.Fatalf("stooq fallback: %+v", s)
	}
}

func TestFetchTickerPrefersFundOverNamesakeStock(t *testing.T) {
	// A namesake stock with a deep history (Saipem under SPEA.MU) must not
	// steal the resolution of a young ETF with the same ticker (SPEA.PA).
	deepStock := testDays(500)
	stockCloses := make([]float64, len(deepStock))
	for i := range stockCloses {
		stockCloses[i] = 5 + float64(i)*0.01
	}
	youngETF := testDays(100)
	etfCloses := make([]float64, len(youngETF))
	for i := range etfCloses {
		etfCloses[i] = 10 + float64(i)*0.01
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/v8/finance/chart/SPEA", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "not found", http.StatusNotFound)
	})
	mux.HandleFunc("/v1/finance/search", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"quotes":[
			{"symbol":"SPEA.MU","longname":"Saipem SpA","quoteType":"EQUITY"},
			{"symbol":"SPEA.PA","longname":"iShares S&P 500 Swap PEA UCITS ETF","quoteType":"ETF"}]}`)
	})
	mux.HandleFunc("/v8/finance/chart/SPEA.MU", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, chartJSON("SPEA.MU", deepStock, stockCloses))
	})
	mux.HandleFunc("/v8/finance/chart/SPEA.PA", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, chartJSON("SPEA.PA", youngETF, etfCloses))
	})
	c, srv := newTestClient(t, t.TempDir(), mux)
	defer srv.Close()

	s, err := c.Fetch(context.Background(), "SPEA", time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if s.Symbol != "SPEA.PA" {
		t.Fatalf("the same-ticker ETF should have won, got %s (%s)", s.Symbol, s.Name)
	}
}

func TestFetchCanceledContext(t *testing.T) {
	// A server that always rate-limits: the client would normally retry
	// with a backoff; a canceled context must abort promptly instead.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()
	c := NewClient(t.TempDir())
	stubAllBases(c, srv.URL)
	c.retryDelay = time.Hour // a non-canceling run would hang here

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	done := make(chan error, 1)
	go func() {
		_, err := c.Fetch(ctx, "VOO", time.Time{})
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil || !errors.Is(err, context.Canceled) {
			t.Fatalf("err = %v, want context.Canceled", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Fetch did not honor the canceled context")
	}
}

func TestCachelessClient(t *testing.T) {
	days := []time.Time{dayUTC(time.Now().AddDate(0, 0, -3)), dayUTC(time.Now().AddDate(0, 0, -2))}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, chartJSON("VOO", days, []float64{100, 101}))
	}))
	defer srv.Close()

	// Run from a scratch working directory so a bug writing relative
	// paths would be caught by the directory staying empty.
	dir := t.TempDir()
	oldwd, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(oldwd)

	c := NewClient("")
	stubAllBases(c, srv.URL)
	s, err := c.Fetch(context.Background(), "VOO", time.Time{})
	if err != nil || len(s.Points) != 2 {
		t.Fatalf("cache-less Fetch: %v, %v", s, err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("cache-less client wrote files: %v", entries)
	}

	// A second, fresh client must hit the network again (nothing cached).
	c2 := NewClient("")
	stubAllBases(c2, srv.URL)
	if _, err := c2.Fetch(context.Background(), "VOO", time.Time{}); err != nil {
		t.Fatalf("second cache-less Fetch: %v", err)
	}
}

// TestFetchISINShortWindowSettlesOnSparseSeries: an incremental refresh
// (from = a few days back) can never yield minGoodPoints quotes; the single
// NAV the FT serves inside the window must be accepted, not discarded as
// degenerate (which used to end in "no usable source").
func TestFetchISINShortWindowSettlesOnSparseSeries(t *testing.T) {
	lastNAV := time.Now().AddDate(0, 0, -2)
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/finance/search", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"quotes":[]}`) // Yahoo does not know this fund
	})
	mux.HandleFunc("/data/searchapi/searchsecurities", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"data":{"security":[{"name":"Independance Europe Small","symbol":"LU1832174962:EUR","xid":"77","isPrimary":true}]}}`)
	})
	mux.HandleFunc("/data/chartapi/series", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"Dates":[%q],"Elements":[{"Currency":"EUR","ComponentSeries":[{"Type":"Close","Values":[244.53]}]}]}`,
			lastNAV.Format("2006-01-02T15:04:05"))
	})
	c, srv := newTestClient(t, t.TempDir(), mux)
	defer srv.Close()

	s, err := c.Fetch(context.Background(), "LU1832174962", time.Now().AddDate(0, 0, -3))
	if err != nil {
		t.Fatalf("short-window ISIN fetch: %v", err)
	}
	if s.Source != "ft" || len(s.Points) != 1 || s.Points[0].Close != 244.53 {
		t.Fatalf("series: %+v", s)
	}
}

// TestFetchTickerShortWindowSkipsSearch: a direct ticker answer inside a
// short window is complete; falling back to the search-based resolution
// would waste a search round-trip on every incremental refresh.
func TestFetchTickerShortWindowSkipsSearch(t *testing.T) {
	days := []time.Time{time.Now().AddDate(0, 0, -2), time.Now().AddDate(0, 0, -1)}
	searched := false
	mux := http.NewServeMux()
	mux.HandleFunc("/v8/finance/chart/TT", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, chartJSON("TT", days, []float64{10, 11}))
	})
	mux.HandleFunc("/v1/finance/search", func(w http.ResponseWriter, r *http.Request) {
		searched = true
		fmt.Fprint(w, `{"quotes":[]}`)
	})
	c, srv := newTestClient(t, t.TempDir(), mux)
	defer srv.Close()

	s, err := c.Fetch(context.Background(), "TT", time.Now().AddDate(0, 0, -3))
	if err != nil || len(s.Points) != 2 {
		t.Fatalf("short-window ticker fetch: %+v, %v", s, err)
	}
	if searched {
		t.Fatal("a complete short-window direct answer must not trigger the search fallback")
	}
}

// A long-lived process must not serve the series it first downloaded forever:
// the memo key pins the window to the day, so only MemoTTL makes a served UI
// or a daemon see a price move without restarting.
func TestMemoTTLExpires(t *testing.T) {
	var downloads int
	mux := http.NewServeMux()
	mux.HandleFunc("/v8/finance/chart/VOO", func(w http.ResponseWriter, _ *http.Request) {
		downloads++
		fmt.Fprint(w, chartJSON("VOO", testDays(3), []float64{100, 101, 102}))
	})
	c, srv := newTestClient(t, "", mux) // no disk cache: the memo is the only shield
	defer srv.Close()
	from := testDays(1)[0]

	c.MemoTTL = time.Hour
	for range 2 {
		if _, err := c.Fetch(t.Context(), "VOO", from); err != nil {
			t.Fatal(err)
		}
	}
	if downloads != 1 {
		t.Fatalf("within the TTL: %d downloads, want 1 (the memo must still dedupe)", downloads)
	}

	c.MemoTTL = time.Nanosecond
	memoized := downloads
	if _, err := c.Fetch(t.Context(), "VOO", from); err != nil {
		t.Fatal(err)
	}
	if downloads == memoized {
		t.Fatal("past the TTL the memo must expire, but nothing was downloaded again")
	}
}

func TestMemoMaxBytesAndTTLPurge(t *testing.T) {
	c := NewOfflineClient("")
	// Each 1000-point series is ~32 KiB; budget of 80 KiB holds 2, not 3.
	s1 := syntheticDailySeries("S1", 1000)
	s2 := syntheticDailySeries("S2", 1000)
	s3 := syntheticDailySeries("S3", 1000)
	c.MemoMaxBytes = 80 << 10

	c.memoize("S1", s1)
	c.memoize("S2", s2)
	// Touch S1 so S2 becomes LRU.
	if _, ok := c.memoizedContext(t.Context(), "S1"); !ok {
		t.Fatal("S1 missing before eviction")
	}
	c.memoize("S3", s3)

	if c.memoBytes > c.MemoMaxBytes {
		t.Fatalf("memoBytes %d exceeds budget %d", c.memoBytes, c.MemoMaxBytes)
	}
	if _, ok := c.memoizedContext(t.Context(), "S2"); ok {
		t.Error("expected LRU entry S2 to be evicted")
	}
	if _, ok := c.memoizedContext(t.Context(), "S1"); !ok {
		t.Error("expected recently-used S1 to remain")
	}
	if _, ok := c.memoizedContext(t.Context(), "S3"); !ok {
		t.Error("expected freshly-stored S3 to remain")
	}

	// An oversized entry (> MemoMaxBytes) must be skipped without evicting existing entries.
	huge := syntheticDailySeries("HUGE", 5000)
	c.memoize("HUGE", huge)
	if _, ok := c.memoizedContext(t.Context(), "HUGE"); ok {
		t.Error("oversized series should not be retained")
	}
	if _, ok := c.memoizedContext(t.Context(), "S1"); !ok {
		t.Error("oversized write should not evict existing entries")
	}

	// Writing a new entry purges expired entries under MemoTTL > 0.
	c.MemoTTL = time.Nanosecond
	time.Sleep(time.Millisecond)
	c.memoize("FRESH", syntheticDailySeries("FRESH", 10))
	if len(c.memo) != 1 {
		t.Fatalf("expected expired entries purged on write, got %d entries", len(c.memo))
	}

	// MemoTTL == 0 with default MemoMaxBytes == 0 stays unbounded (stable snapshot contract).
	snap := NewOfflineClient("")
	snap.MemoTTL = 0
	for i := range 20 {
		snap.memoize(fmt.Sprintf("D%d", i), syntheticDailySeries("D", 10000))
	}
	if len(snap.memo) != 20 {
		t.Fatalf("MemoTTL=0 evicted entries: got %d, want 20", len(snap.memo))
	}
}
