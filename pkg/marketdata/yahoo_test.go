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

// serveBody points every chart/search path of a stubbed client at one payload.
func serveBody(t *testing.T, body string) *Client {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, body) })
	c, srv := newTestClient(t, "", mux)
	t.Cleanup(srv.Close)
	return c
}

// TestFetchYahooPayloadEdges walks the answers the chart API really gives when
// something is off: a truncated body, a symbol it does not carry, a result
// without the close column, holes and repeats inside the columns.
func TestFetchYahooPayloadEdges(t *testing.T) {
	cases := []struct {
		name   string
		body   string
		err    string // expected error fragment ("" = success)
		absent bool   // the failure must read as evidence about the identifier
		check  func(*testing.T, *Series)
	}{
		{
			name: "truncated body",
			body: `{"chart":{"result":[{`,
			err:  "unreadable yahoo response",
		},
		{
			name:   "the API reports an unknown symbol",
			body:   `{"chart":{"result":null,"error":{"code":"Not Found","description":"No data found, symbol may be delisted"}}}`,
			err:    "No data found",
			absent: true,
		},
		{
			name:   "no result at all",
			body:   `{"chart":{"result":[],"error":null}}`,
			err:    "empty response",
			absent: true,
		},
		{
			name: "timestamps without a close column",
			body: `{"chart":{"result":[{"meta":{"currency":"USD"},"timestamp":[1578315600],"indicators":{}}],"error":null}}`,
			err:  "no close series",
		},
		{
			name: "short name stands in for the long one",
			body: `{"chart":{"result":[{"meta":{"currency":"USD","shortName":"Short Co"},"timestamp":[1578315600],` +
				`"indicators":{"quote":[{"close":[10]}]}}],"error":null}}`,
			check: func(t *testing.T, s *Series) {
				if s.Name != "Short Co" {
					t.Errorf("name = %q, want the shortName", s.Name)
				}
			},
		},
		{
			name: "no name at all falls back to the symbol",
			body: `{"chart":{"result":[{"meta":{"currency":"USD"},"timestamp":[1578315600],` +
				`"indicators":{"quote":[{"close":[10]}]}}],"error":null}}`,
			check: func(t *testing.T, s *Series) {
				if s.Name != "TST" {
					t.Errorf("name = %q, want the requested symbol", s.Name)
				}
			},
		},
		{
			name: "holes and a repeated day",
			// Three timestamps on two civil days: a null, then the same day
			// quoted twice (Yahoo repeats the current one), the later value
			// winning. The adjclose column is short, so the raw one is read.
			body: `{"chart":{"result":[{"meta":{"currency":"USD","longName":"Test"},` +
				`"timestamp":[1578315600,1578402000,1578412000],` +
				`"indicators":{"quote":[{"close":[null,10,11]}],"adjclose":[{"adjclose":[10]}]}}],"error":null}}`,
			check: func(t *testing.T, s *Series) {
				if len(s.Points) != 1 || s.Points[0].Close != 11 {
					t.Errorf("points = %+v, want one point holding the later value", s.Points)
				}
			},
		},
		{
			name: "a zero dividend is not a dividend",
			body: `{"chart":{"result":[{"meta":{"currency":"USD","longName":"Test"},"timestamp":[1578315600],` +
				`"events":{"dividends":{"1":{"amount":0,"date":1578315600},"2":{"amount":1.5,"date":1578315600}}},` +
				`"indicators":{"quote":[{"close":[10]}]}}],"error":null}}`,
			check: func(t *testing.T, s *Series) {
				if len(s.Dividends) != 1 || s.Dividends[0].Amount != 1.5 {
					t.Errorf("dividends = %+v, want only the positive one", s.Dividends)
				}
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := serveBody(t, tc.body)
			s, err := c.fetchYahoo(context.Background(), "TST", d(2020, 1, 1), false)
			if tc.err != "" {
				if err == nil || !strings.Contains(err.Error(), tc.err) {
					t.Fatalf("error = %v, want one about %q", err, tc.err)
				}
				if got := absent(err); got != tc.absent {
					t.Errorf("absent(err) = %v, want %v", got, tc.absent)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			tc.check(t, s)
		})
	}
}

func TestFetchYahooIntradayPayloadEdges(t *testing.T) {
	cases := []struct {
		name string
		body string
		err  string
		want int // points expected on success
	}{
		{"truncated body", `{"chart":{"result":[{`, "unreadable yahoo intraday response", 0},
		{"the API reports an error", `{"chart":{"error":{"description":"boom"}}}`, "yahoo intraday: boom", 0},
		{"no result", `{"chart":{"result":[]}}`, ErrNotCovered.Error(), 0},
		{
			name: "holes and a short close column are skipped",
			body: `{"chart":{"result":[{"meta":{"currency":"USD","shortName":"Short"},` +
				`"timestamp":[1578315600,1578315900,1578316200],` +
				`"indicators":{"quote":[{"close":[null,10]}]}}]}}`,
			want: 1,
		},
		{
			name: "an unknown exchange time zone falls back to UTC",
			body: `{"chart":{"result":[{"meta":{"currency":"USD","exchangeTimezoneName":"Mars/Olympus"},` +
				`"timestamp":[1578315600],"indicators":{"quote":[{"close":[10]}]}}]}}`,
			want: 1,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := serveBody(t, tc.body)
			s, err := c.fetchYahooIntraday(context.Background(), "TST")
			if tc.err != "" {
				if err == nil || !strings.Contains(err.Error(), tc.err) {
					t.Fatalf("error = %v, want one about %q", err, tc.err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if len(s.Points) != tc.want {
				t.Errorf("points = %+v, want %d", s.Points, tc.want)
			}
			if s.Last().Close != 10 || s.First().Close != 10 {
				t.Errorf("first/last = %v/%v", s.First(), s.Last())
			}
		})
	}
	// The zero value of both accessors, on an empty series.
	empty := &IntradaySeries{}
	if empty.First() != (IntradayPoint{}) || empty.Last() != (IntradayPoint{}) {
		t.Error("an empty intraday series must yield the zero point")
	}
}

func TestFetchYahooSpotPayloadEdges(t *testing.T) {
	cases := []struct {
		name string
		body string
		err  string
	}{
		{"truncated body", `{"chart":{"result":[{`, "unreadable yahoo spot response"},
		{"the API reports an error", `{"chart":{"error":{"description":"boom"}}}`, "yahoo spot: boom"},
		{"no result", `{"chart":{"result":[]}}`, ErrNotCovered.Error()},
		{
			name: "a price with no timestamp is not a quote",
			body: `{"chart":{"result":[{"meta":{"currency":"USD","regularMarketPrice":10}}]}}`,
			err:  ErrNotCovered.Error(),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := serveBody(t, tc.body)
			if _, err := c.fetchYahooSpot(context.Background(), "TST"); err == nil ||
				!strings.Contains(err.Error(), tc.err) {
				t.Fatalf("error = %v, want one about %q", err, tc.err)
			}
		})
	}
	// An unknown time zone still yields a quote, timed in UTC.
	c := serveBody(t, `{"chart":{"result":[{"meta":{"currency":"USD","exchangeTimezoneName":"Mars/Olympus",`+
		`"regularMarketPrice":10,"regularMarketTime":1578315600}}]}}`)
	q, err := c.fetchYahooSpot(context.Background(), "TST")
	if err != nil {
		t.Fatal(err)
	}
	if !q.Live || q.Price != 10 || q.Time.Location() != time.UTC {
		t.Errorf("quote = %+v, want a live UTC-timed one", q)
	}
}

func TestSearchPayloadEdges(t *testing.T) {
	c := serveBody(t, `{"quotes":[`)
	if _, err := c.search(context.Background(), "x"); err == nil ||
		!strings.Contains(err.Error(), "unreadable search response") {
		t.Fatalf("error = %v, want one about an unreadable payload", err)
	}
	// Symbol-less rows are dropped; nothing left reads as an absence, which
	// is what tells Fetch the identifier itself is the problem.
	c = serveBody(t, `{"quotes":[{"symbol":"","longname":"Nameless"}]}`)
	_, err := c.search(context.Background(), "x")
	if err == nil || !errors.Is(err, errAbsent) {
		t.Fatalf("error = %v, want an absence", err)
	}
	// shortname stands in for a missing longname.
	c = serveBody(t, `{"quotes":[{"symbol":"TST","shortname":"Short Co","quoteType":"ETF"}]}`)
	got, err := c.search(context.Background(), "x")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Name != "Short Co" || got[0].QuoteType != "ETF" {
		t.Errorf("candidates = %+v", got)
	}
}

func TestFetchYahooTrailingNullClose(t *testing.T) {
	// 2026-12-21 09:00 CET and 2026-12-22 09:00 CET; regularMarketTime 2026-12-22 17:36:54 CET.
	const (
		tsDec21 = 1797840000
		tsDec22 = 1797926400
		rmDec22 = 1797957414
		rmDec23 = 1798015000
	)
	cases := []struct {
		name      string
		symbol    string
		raw       bool
		body      string
		wantDates []time.Time
		wantClose []float64
		wantCcy   string
	}{
		{
			name:   "trailing null close and adjclose filled from regularMarketPrice on same session day",
			symbol: "SAP.DE",
			body: fmt.Sprintf(`{"chart":{"result":[{"meta":{"currency":"EUR","exchangeTimezoneName":"Europe/Berlin","regularMarketPrice":187.48,"regularMarketTime":%d},`+
				`"timestamp":[%d,%d],"indicators":{"quote":[{"close":[190.16,null]}],"adjclose":[{"adjclose":[190.16,null]}]}}],"error":null}}`,
				rmDec22, tsDec21, tsDec22),
			wantDates: []time.Time{d(2026, 12, 21), d(2026, 12, 22)},
			wantClose: []float64{190.16, 187.48},
			wantCcy:   "EUR",
		},
		{
			name:   "GBp trailing null filled from regularMarketPrice and normalized to GBP",
			symbol: "ULVR.L",
			body: fmt.Sprintf(`{"chart":{"result":[{"meta":{"currency":"GBp","exchangeTimezoneName":"Europe/London","regularMarketPrice":4550,"regularMarketTime":%d},`+
				`"timestamp":[%d,%d],"indicators":{"quote":[{"close":[4500,null]}],"adjclose":[{"adjclose":[4500,null]}]}}],"error":null}}`,
				rmDec22, tsDec21, tsDec22),
			wantDates: []time.Time{d(2026, 12, 21), d(2026, 12, 22)},
			wantClose: []float64{45.0, 45.5},
			wantCcy:   "GBP",
		},
		{
			name:   "trailing null adjclose falls back to non-null quote close",
			symbol: "SPY",
			body: fmt.Sprintf(`{"chart":{"result":[{"meta":{"currency":"USD","exchangeTimezoneName":"America/New_York"},`+
				`"timestamp":[%d,%d],"indicators":{"quote":[{"close":[731.48,728.70]}],"adjclose":[{"adjclose":[731.48,null]}]}}],"error":null}}`,
				tsDec21, tsDec22),
			wantDates: []time.Time{d(2026, 12, 21), d(2026, 12, 22)},
			wantClose: []float64{731.48, 728.70},
			wantCcy:   "USD",
		},
		{
			name:   "mismatched regularMarketTime day does not backfill trailing null",
			symbol: "SAP.DE",
			body: fmt.Sprintf(`{"chart":{"result":[{"meta":{"currency":"EUR","exchangeTimezoneName":"Europe/Berlin","regularMarketPrice":187.48,"regularMarketTime":%d},`+
				`"timestamp":[%d,%d],"indicators":{"quote":[{"close":[190.16,null]}],"adjclose":[{"adjclose":[190.16,null]}]}}],"error":null}}`,
				rmDec23, tsDec21, tsDec22),
			wantDates: []time.Time{d(2026, 12, 21)},
			wantClose: []float64{190.16},
			wantCcy:   "EUR",
		},
		{
			name:   "interior null is not filled from regularMarketPrice",
			symbol: "SAP.DE",
			body: fmt.Sprintf(`{"chart":{"result":[{"meta":{"currency":"EUR","exchangeTimezoneName":"Europe/Berlin","regularMarketPrice":187.48,"regularMarketTime":%d},`+
				`"timestamp":[%d,%d,%d],"indicators":{"quote":[{"close":[190.16,null,188.0]}],"adjclose":[{"adjclose":[190.16,null,188.0]}]}}],"error":null}}`,
				rmDec22, tsDec21, tsDec22, rmDec23),
			wantDates: []time.Time{d(2026, 12, 21), d(2026, 12, 23)},
			wantClose: []float64{190.16, 188.0},
			wantCcy:   "EUR",
		},
		{
			name:   "repeated same-session bars keep populated trailing bar (CBA.AX shape)",
			symbol: "CBA.AX",
			// 2026-12-22 23:00 UTC and 2026-12-23 05:15 UTC both fall on Sydney 2026-12-23.
			body: `{"chart":{"result":[{"meta":{"currency":"AUD","exchangeTimezoneName":"Australia/Sydney","regularMarketPrice":152.5,"regularMarketTime":1798002900},` +
				`"timestamp":[1797894000,1797980400,1798002900],"indicators":{"quote":[{"close":[150.0,null,152.5]}],"adjclose":[{"adjclose":[150.0,null,152.5]}]}}],"error":null}}`,
			wantDates: []time.Time{d(2026, 12, 22), d(2026, 12, 23)},
			wantClose: []float64{150.0, 152.5},
			wantCcy:   "AUD",
		},
		{
			name:   "currency cross trailing null is not filled from regularMarketPrice",
			symbol: "EURUSD=X",
			body: fmt.Sprintf(`{"chart":{"result":[{"meta":{"currency":"USD","exchangeTimezoneName":"Europe/London","regularMarketPrice":1.07,"regularMarketTime":%d},`+
				`"timestamp":[%d,%d],"indicators":{"quote":[{"close":[1.068,null]}],"adjclose":[{"adjclose":[1.068,null]}]}}],"error":null}}`,
				rmDec22, tsDec21, tsDec22),
			wantDates: []time.Time{d(2026, 12, 21)},
			wantClose: []float64{1.068},
			wantCcy:   "USD",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := serveBody(t, tc.body)
			s, err := c.fetchYahoo(context.Background(), tc.symbol, d(2026, 12, 1), tc.raw)
			if err != nil {
				t.Fatal(err)
			}
			if s.Currency != tc.wantCcy {
				t.Errorf("currency = %q, want %q", s.Currency, tc.wantCcy)
			}
			if len(s.Points) != len(tc.wantDates) {
				t.Fatalf("points = %+v, want %d points", s.Points, len(tc.wantDates))
			}
			for i := range tc.wantDates {
				if !s.Points[i].Date.Equal(tc.wantDates[i]) || s.Points[i].Close != tc.wantClose[i] {
					t.Errorf("point[%d] = {%s, %v}, want {%s, %v}",
						i, s.Points[i].Date.Format("2006-01-02"), s.Points[i].Close,
						tc.wantDates[i].Format("2006-01-02"), tc.wantClose[i])
				}
			}
		})
	}
}

func TestFetchYahooOpenFactorsTrailingNullClose(t *testing.T) {
	const (
		tsDec21 = 1797840000
		tsDec22 = 1797926400
		rmDec22 = 1797957414
		rmDec23 = 1798015000
	)
	// Same session day: open=189.22 and trailing null close filled by regularMarketPrice=187.48.
	body := fmt.Sprintf(`{"chart":{"result":[{"meta":{"currency":"EUR","exchangeTimezoneName":"Europe/Berlin","regularMarketPrice":187.48,"regularMarketTime":%d},`+
		`"timestamp":[%d,%d],"indicators":{"quote":[{"open":[187.38,189.22],"close":[190.16,null]}]}}],"error":null}}`,
		rmDec22, tsDec21, tsDec22)
	c := serveBody(t, body)
	s, err := c.fetchYahooOpenFactors(context.Background(), "SAP.DE", d(2026, 12, 1))
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Points) != 2 || !s.Points[1].Date.Equal(d(2026, 12, 22)) {
		t.Fatalf("points = %+v, want 2 sessions through 2026-12-22", s.Points)
	}
	if want := 189.22 / 187.48; s.Points[1].Close != want {
		t.Errorf("factor = %v, want %v", s.Points[1].Close, want)
	}

	// Mismatched regularMarketTime day must not fabricate a factor.
	mismatch := fmt.Sprintf(`{"chart":{"result":[{"meta":{"currency":"EUR","exchangeTimezoneName":"Europe/Berlin","regularMarketPrice":187.48,"regularMarketTime":%d},`+
		`"timestamp":[%d,%d],"indicators":{"quote":[{"open":[187.38,189.22],"close":[190.16,null]}]}}],"error":null}}`,
		rmDec23, tsDec21, tsDec22)
	c2 := serveBody(t, mismatch)
	s2, err := c2.fetchYahooOpenFactors(context.Background(), "SAP.DE", d(2026, 12, 1))
	if err != nil {
		t.Fatal(err)
	}
	if len(s2.Points) != 1 || !s2.Points[0].Date.Equal(d(2026, 12, 21)) {
		t.Fatalf("mismatched points = %+v, want only 2026-12-21", s2.Points)
	}
}
