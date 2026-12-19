package simgen

import (
	"testing"
	"time"

	"github.com/bpineau/pofo/pkg/marketdata"
)

func TestMTIBuildGuards(t *testing.T) {
	d0 := time.Date(2005, 11, 23, 0, 0, 0, 0, time.UTC)
	d1 := time.Date(2005, 11, 24, 0, 0, 0, 0, time.UTC)
	pts := []marketdata.Point{{Date: d0, Close: 157.6}, {Date: d1, Close: 158.0}}

	t.Run("observed EUR donor passes", func(t *testing.T) {
		f := fakeFetcher{
			mtiDonor: &marketdata.Series{Symbol: mtiDonor, Currency: "EUR", Points: pts},
		}
		got, err := mtiBuild(f, d0)
		if err != nil {
			t.Fatalf("mtiBuild: %v", err)
		}
		if got.Symbol != "MTI" || got.Currency != "EUR" || len(got.Points) != 2 {
			t.Fatalf("unexpected series: %+v", got)
		}
		if !got.SimulatedBefore.IsZero() {
			t.Errorf("SimulatedBefore = %v, want zero before SpliceReal", got.SimulatedBefore)
		}
	})

	t.Run("rejects reconstructed donor", func(t *testing.T) {
		f := fakeFetcher{
			mtiDonor: &marketdata.Series{Symbol: mtiDonor, Currency: "EUR", SimulatedBefore: d1, Points: pts},
		}
		if _, err := mtiBuild(f, d0); err == nil {
			t.Error("expected error when donor is already reconstructed")
		}
	})

	t.Run("rejects non-EUR donor", func(t *testing.T) {
		f := fakeFetcher{
			mtiDonor: &marketdata.Series{Symbol: mtiDonor, Currency: "USD", Points: pts},
		}
		if _, err := mtiBuild(f, d0); err == nil {
			t.Error("expected error when donor currency is USD")
		}
	})
}
