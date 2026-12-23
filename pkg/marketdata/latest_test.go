package marketdata

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"sync/atomic"
	"testing"
	"time"
)

// spotJSON builds a Yahoo chart-meta fixture carrying a live regular-market
// price. A zero price omits the field, to exercise the not-covered path.
func spotJSON(currency, tz string, price float64, at time.Time) string {
	priceField := ""
	if price > 0 {
		priceField = fmt.Sprintf(`"regularMarketPrice":%v,`, price)
	}
	return fmt.Sprintf(`{"chart":{"result":[{"meta":{"currency":%q,"exchangeTimezoneName":%q,%s"regularMarketTime":%d}}],"error":null}}`,
		currency, tz, priceField, at.Unix())
}

func TestLatestLiveSpot(t *testing.T) {
	at := time.Date(2024, 3, 1, 18, 0, 0, 0, time.UTC) // 13:00 New York
	mux := http.NewServeMux()
	mux.HandleFunc("/v8/finance/chart/VOO", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, spotJSON("USD", "America/New_York", 501.25, at))
	})
	c, srv := newTestClient(t, t.TempDir(), mux)
	defer srv.Close()

	q, err := c.Latest(t.Context(), "VOO")
	if err != nil {
		t.Fatal(err)
	}
	if !q.Live || q.Price != 501.25 || q.Currency != "USD" || q.Source != "yahoo" {
		t.Fatalf("quote misread: %+v", q)
	}
	if h := q.Time.Hour(); h != 13 {
		t.Errorf("quote hour = %d, want 13 (exchange local time)", h)
	}
}

func TestLatestStripsSIM(t *testing.T) {
	at := time.Date(2024, 3, 1, 18, 0, 0, 0, time.UTC)
	mux := http.NewServeMux()
	mux.HandleFunc("/v8/finance/chart/VOO", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, spotJSON("USD", "America/New_York", 501.25, at))
	})
	c, srv := newTestClient(t, t.TempDir(), mux)
	defer srv.Close()

	q, err := c.Latest(t.Context(), "VOOSIM")
	if err != nil {
		t.Fatal(err)
	}
	if !q.Live || q.Price != 501.25 {
		t.Fatalf("SIM id should quote as its base: %+v", q)
	}
}

func TestLatestFallsBackToClose(t *testing.T) {
	days := testDays(3)
	closes := []float64{10, 11, 12.5}
	mux := http.NewServeMux()
	// The chart fixture carries a daily series but no regularMarketPrice, so the
	// spot step is not covered and Latest falls through to the last close.
	mux.HandleFunc("/v8/finance/chart/SPY", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, chartJSON("SPY", days, closes))
	})
	c, srv := newTestClient(t, t.TempDir(), mux)
	defer srv.Close()

	q, err := c.Latest(t.Context(), "SPY")
	if err != nil {
		t.Fatal(err)
	}
	if q.Live {
		t.Errorf("expected a non-live (daily close) quote, got Live=true")
	}
	if q.Price != 12.5 || q.Source != "yahoo" {
		t.Fatalf("quote misread: %+v", q)
	}
	if !q.Time.Equal(days[2]) {
		t.Errorf("quote time = %v, want last close date %v", q.Time, days[2])
	}
}

func TestLatestSurvivesYahooOutage(t *testing.T) {
	mux := http.NewServeMux()
	// Yahoo down across the board (chart and search): the spot step fails and
	// the daily-close fallback rides the Stooq leg of the Fetch chain.
	mux.HandleFunc("/v8/finance/chart/", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "yahoo down", http.StatusInternalServerError)
	})
	mux.HandleFunc("/v1/finance/search", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "yahoo down", http.StatusInternalServerError)
	})
	mux.HandleFunc("/q/d/l/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "Date,Open,High,Low,Close,Volume\n2020-01-06,1,1,1,42.5,100\n2020-01-07,1,1,1,43,100\n")
	})
	c, srv := newTestClient(t, t.TempDir(), mux)
	defer srv.Close()

	q, err := c.Latest(t.Context(), "XYZ")
	if err != nil {
		t.Fatal(err)
	}
	if q.Live || q.Source != "stooq" || q.Price != 43 {
		t.Fatalf("quote should degrade to the last stooq close: %+v", q)
	}
}

func TestLatestFXSurvivesYahooOutage(t *testing.T) {
	mux := http.NewServeMux()
	// Yahoo down across the board: the spot step fails and the daily-close
	// fallback rides the Stooq FX leg, inverting the conventional listing.
	mux.HandleFunc("/v8/finance/chart/", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "yahoo down", http.StatusInternalServerError)
	})
	mux.HandleFunc("/v1/finance/search", func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "yahoo down", http.StatusInternalServerError)
	})
	mux.HandleFunc("/q/d/l/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "Date,Open,High,Low,Close,Volume\n2020-01-06,1.11,1.12,1.10,1.1194,0\n2020-01-07,1.11,1.12,1.10,1.1025,0\n")
	})
	c, srv := newTestClient(t, t.TempDir(), mux)
	defer srv.Close()

	q, err := c.Latest(t.Context(), "USDEUR=X")
	if err != nil {
		t.Fatal(err)
	}
	if q.Live || q.Source != "stooq" || q.Currency != "EUR" {
		t.Fatalf("quote should degrade to the stooq daily close: %+v", q)
	}
	if want := 1 / 1.1025; math.Abs(q.Price-want) > 1e-9 {
		t.Errorf("price = %v, want %v (inverted eurusd close)", q.Price, want)
	}
}

func TestFetchYahooSpotMissingPriceNotCovered(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/v8/finance/chart/NOPX", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, spotJSON("USD", "America/New_York", 0, time.Now())) // price omitted
	})
	c, srv := newTestClient(t, t.TempDir(), mux)
	defer srv.Close()

	_, err := c.fetchYahooSpot(t.Context(), "NOPX")
	if !errors.Is(err, ErrNotCovered) {
		t.Fatalf("err = %v, want ErrNotCovered", err)
	}
}

func TestLatestUnseenISINReturnsLiveOnFirstCall(t *testing.T) {
	at := time.Date(2026, 12, 22, 16, 36, 54, 0, time.UTC) // 17:36:54 CET
	days := testDays(100)
	closes := linear(100, 100) // last close = 199, distinct from live 187.48

	for _, cacheMode := range []struct {
		name string
		dir  func(*testing.T) string
	}{
		{"with disk cache", func(t *testing.T) string { return t.TempDir() }},
		{"without disk cache", func(t *testing.T) string { return "" }},
	} {
		t.Run(cacheMode.name, func(t *testing.T) {
			mux := http.NewServeMux()
			mux.HandleFunc("/v1/finance/search", func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprint(w, `{"quotes":[{"symbol":"SAP.DE","longname":"SAP SE","quoteType":"EQUITY"}]}`)
			})
			mux.HandleFunc("/v8/finance/chart/SAP.DE", func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Query().Get("range") == "1d" {
					fmt.Fprint(w, spotJSON("EUR", "Europe/Berlin", 187.48, at))
					return
				}
				fmt.Fprint(w, chartJSONCcy("SAP.DE", "EUR", days, closes))
			})
			c, srv := newTestClient(t, cacheMode.dir(t), mux)
			defer srv.Close()

			q1, err := c.Latest(t.Context(), "DE0007164600")
			if err != nil {
				t.Fatal(err)
			}
			if !q1.Live || q1.Price != 187.48 || q1.Currency != "EUR" || q1.Symbol != "SAP.DE" || q1.Session != sessionRegular {
				t.Fatalf("call 1 = %+v, want live spot 187.48 EUR on SAP.DE", q1)
			}
			q2, err := c.Latest(t.Context(), "DE0007164600")
			if err != nil {
				t.Fatal(err)
			}
			if !q2.Live || q2.Price != q1.Price || !q2.Time.Equal(q1.Time) || q2.Symbol != q1.Symbol {
				t.Fatalf("call 2 = %+v, want parity with call 1 = %+v", q2, q1)
			}
		})
	}
}

func TestLatestUnseenISINFallsBackToCloseWithoutSpot(t *testing.T) {
	days := testDays(100)
	closes := linear(100, 50)
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/finance/search", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"quotes":[{"symbol":"NOSPOT.PA","longname":"No Spot","quoteType":"ETF"}]}`)
	})
	mux.HandleFunc("/v8/finance/chart/NOSPOT.PA", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("range") == "1d" {
			fmt.Fprint(w, spotJSON("EUR", "Europe/Paris", 0, time.Now()))
			return
		}
		fmt.Fprint(w, chartJSONCcy("NOSPOT.PA", "EUR", days, closes))
	})
	c, srv := newTestClient(t, "", mux)
	defer srv.Close()

	q, err := c.Latest(t.Context(), "FR0000120271")
	if err != nil {
		t.Fatal(err)
	}
	if q.Live || q.Price != closes[len(closes)-1] || q.Symbol != "NOSPOT.PA" {
		t.Fatalf("got %+v, want daily-close fallback", q)
	}
}

func TestLatestDoesNotDoubleCallSpotForSameSymbol(t *testing.T) {
	var spotCalls atomic.Int32
	days := testDays(3)
	mux := http.NewServeMux()
	mux.HandleFunc("/v8/finance/chart/SPY", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("range") == "1d" {
			spotCalls.Add(1)
			fmt.Fprint(w, spotJSON("USD", "America/New_York", 0, time.Now()))
			return
		}
		fmt.Fprint(w, chartJSON("SPY", days, []float64{10, 11, 12.5}))
	})
	c, srv := newTestClient(t, t.TempDir(), mux)
	defer srv.Close()

	q, err := c.Latest(t.Context(), "SPY")
	if err != nil {
		t.Fatal(err)
	}
	if q.Live || q.Price != 12.5 {
		t.Fatalf("got %+v, want close 12.5", q)
	}
	if n := spotCalls.Load(); n != 1 {
		t.Fatalf("spot endpoint called %d times, want 1", n)
	}
}

func TestLatestUnseenISINExtendedHours(t *testing.T) {
	days := testDays(100)
	closes := linear(100, 100)
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.SetCookie(w, &http.Cookie{Name: "A3", Value: "ck"})
		w.WriteHeader(http.StatusNotFound)
	})
	mux.HandleFunc("/v1/test/getcrumb", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("crumb1"))
	})
	mux.HandleFunc("/v1/finance/search", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"quotes":[{"symbol":"EXTD","longname":"Extended Co","quoteType":"EQUITY"}]}`)
	})
	mux.HandleFunc("/v8/finance/chart/EXTD", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, chartJSON("EXTD", days, closes))
	})
	mux.HandleFunc("/v7/finance/quote", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"quoteResponse":{"result":[{"symbol":"EXTD","currency":"USD","exchangeTimezoneName":"America/New_York",`+
			`"regularMarketPrice":200,"regularMarketTime":1782999000,"postMarketPrice":205.5,"postMarketTime":1783002600}]}}`)
	})
	c, srv := newTestClient(t, "", mux)
	defer srv.Close()

	got := c.LatestBatchExtended(t.Context(), []string{"US0000000001"})
	q, ok := got["US0000000001"]
	if !ok {
		t.Fatalf("missing quote in LatestBatchExtended: %#v", got)
	}
	if !q.Live || q.Price != 205.5 || q.Session != sessionPost || q.Symbol != "EXTD" {
		t.Fatalf("got %+v, want post-market 205.5 on EXTD", q)
	}
}
