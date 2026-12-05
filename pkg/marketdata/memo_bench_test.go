package marketdata

import (
	"context"
	"testing"
	"time"
)

func syntheticDailySeries(sym string, n int) *Series {
	pts := make([]Point, n)
	start := time.Date(1970, 1, 2, 0, 0, 0, 0, time.UTC)
	for i := range n {
		pts[i] = Point{Date: start.AddDate(0, 0, i), Close: 100 + float64(i)*0.01}
	}
	return &Series{Symbol: sym, Currency: "EUR", Source: "yahoo", Points: pts}
}

func BenchmarkMemoReadLongDaily(b *testing.B) {
	c := NewOfflineClient("")
	c.memoize("DAILY|0001-01-01", syntheticDailySeries("DAILY", 15000))
	ctx := context.Background()
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		s, ok := c.memoizedContext(ctx, "DAILY|0001-01-01")
		if !ok || len(s.Points) != 15000 {
			b.Fatal("memo miss")
		}
	}
}

func BenchmarkMemoViewFourAssets(b *testing.B) {
	c := NewOfflineClient("")
	keys := []string{"A|0001-01-01", "B|0001-01-01", "C|0001-01-01", "D|0001-01-01"}
	for _, k := range keys {
		c.memoize(k, syntheticDailySeries(k[:1], 15000))
	}
	ctx := context.Background()
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		list := make([]*Series, len(keys))
		for i, k := range keys {
			s, ok := c.memoizedContext(ctx, k)
			if !ok {
				b.Fatal("memo miss")
			}
			list[i] = s
		}
		if _, err := NewPanel(Monthly, list...); err != nil {
			b.Fatal(err)
		}
	}
}
