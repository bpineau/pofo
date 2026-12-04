package marketdata

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestIMGPCatalogNAV(t *testing.T) {
	const id = "LU3024069877" // iMGP DBi Managed Futures ex-Commodities R USD
	const page = `const fund = {"isin":"LU3024069877","currency":"USD","share_class_inception":"2025-03-28"};
const fund_line_chart = [{"value_date":"2025-03-27 00:00:00","share_class_value":"95"},{"value_date":"2025-03-28 00:00:00","share_class_value":"100"},{"value_date":"2025-03-31 00:00:00","share_class_value":"100.43","share_class_value_base100":"102"}];`
	for _, tc := range []struct {
		name, page string
		valid      bool
	}{{"NAV", page, true}, {"other class", strings.Replace(page, id, "another ISIN", 1), false}, {"wrong currency", strings.Replace(page, "USD", "EUR", 1), false}, {"out of order", strings.Replace(page, "2025-03-31", "2025-03-28", 1), false}} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/fund/"+id+"/" {
					t.Errorf("path %s", r.URL.Path)
				}
				_, _ = w.Write([]byte(tc.page))
			}))
			defer srv.Close()
			c := NewClient(t.TempDir())
			c.IMGPBase = srv.URL
			res, _ := catalogResolution(id)
			s, err := c.historyForResolution(context.Background(), id, res, time.Time{}, false)
			if !tc.valid {
				if err == nil {
					t.Fatal("invalid NAV series accepted")
				}
				return
			}
			if err != nil || s.Source != "imgp" || s.Currency != "USD" || len(s.Points) != 2 || s.Last().Close != 100.43 {
				t.Fatalf("%v %v", s, err)
			}
		})
	}
}
