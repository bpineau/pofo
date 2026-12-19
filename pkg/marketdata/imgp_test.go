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
	cases := []struct {
		id, isin, ccy, inception string
	}{
		{"LU3024069877", "LU3024069877", "USD", "2025-03-28"},
		{"MFEH", "LU3359622902", "EUR", "2026-05-13"},
	}
	for _, asset := range cases {
		page := `const fund = {"isin":"` + asset.isin + `","currency":"` + asset.ccy + `","share_class_inception":"` + asset.inception + `"};
const fund_line_chart = [{"value_date":"2025-03-27 00:00:00","share_class_value":"95"},{"value_date":"` + asset.inception + ` 00:00:00","share_class_value":"100"},{"value_date":"2026-06-01 00:00:00","share_class_value":"100.43","share_class_value_base100":"102"}];`
		otherCcy := "EUR"
		if asset.ccy == "EUR" {
			otherCcy = "USD"
		}
		for _, tc := range []struct {
			name, page string
			valid      bool
		}{
			{"NAV", page, true},
			{"other class", strings.Replace(page, asset.isin, "another ISIN", 1), false},
			{"wrong currency", strings.Replace(page, asset.ccy, otherCcy, 1), false},
			{"out of order", strings.Replace(page, "2026-06-01", asset.inception, 1), false},
		} {
			t.Run(asset.id+"/"+tc.name, func(t *testing.T) {
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.URL.Path != "/fund/"+asset.isin+"/" {
						t.Errorf("path %s, want /fund/%s/", r.URL.Path, asset.isin)
					}
					_, _ = w.Write([]byte(tc.page))
				}))
				defer srv.Close()
				c := NewClient(t.TempDir())
				c.IMGPBase = srv.URL
				res, _ := catalogResolution(asset.id)
				s, err := c.historyForResolution(context.Background(), asset.id, res, time.Time{}, false)
				if !tc.valid {
					if err == nil {
						t.Fatal("invalid NAV series accepted")
					}
					return
				}
				if err != nil || s.Symbol != asset.id || s.Source != "imgp" || s.Currency != asset.ccy || len(s.Points) != 2 || s.Last().Close != 100.43 {
					t.Fatalf("%v %v", s, err)
				}
			})
		}
	}
}
