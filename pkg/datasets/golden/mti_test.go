package golden

import (
	"math"
	"testing"
	"time"

	"github.com/bpineau/pofo/pkg/marketdata"
	"github.com/bpineau/pofo/pkg/metrics"
)

// Amundi's November 2026 factsheet publishes MTI's (LU1650491282) net calendar
// returns before its selected FT line (MTI:PAR:EUR) starts in September 2017.
// Reference: https://www.amundietf.fr/pdfDocuments/monthly-factsheet/LU1650491282/FRA/FRA/RETAIL/ETF
// Both MTI and its IBCI donor (IE00B0M62X26) track the Bloomberg Euro
// Government Inflation-Linked Bond Index at 0.09 %/yr TER.
func TestGoldenMTIPreQuotePublishedReturns(t *testing.T) {
	s := loadSimdata(t, "MTI")
	for _, v := range []struct {
		year                 int
		published, tolerance float64
	}{
		{2016, 3.78, 0.50},
		{2017, 1.17, 0.50},
	} {
		got := calendarYear(t, s, v.year)
		if math.Abs(got-v.published) > v.tolerance {
			t.Errorf("%d: MTI proxy %.2f %%, Amundi published %.2f %%, tolerance %.2f points", v.year, got, v.published, v.tolerance)
		}
	}
}

func TestGoldenMTIEmbeddedInvariants(t *testing.T) {
	s, err := marketdata.Bundled("MTISIM")
	if err != nil {
		t.Fatalf("Bundled(MTISIM): %v", err)
	}
	if got := s.First().Date.Format(time.DateOnly); got != "2005-11-23" {
		t.Errorf("MTI first date = %s, want 2005-11-23", got)
	}
	if s.SimulatedBefore.IsZero() || s.SimulatedBefore.Format(time.DateOnly) != "2017-09-25" {
		t.Errorf("MTI simulated-before = %v, want 2017-09-25", s.SimulatedBefore)
	}
	if s.Currency != "EUR" {
		t.Errorf("MTI currency = %q, want EUR", s.Currency)
	}
	// Check 2022 inflation/rate shock (Amundi published -9.75 % NAV, Paris close -10.00 %).
	if y2022 := calendarYear(t, s, 2022); math.Abs(y2022-(-10.00)) > 0.50 {
		t.Errorf("MTI 2022 return = %.2f %%, want ~-10.00 %%", y2022)
	}
	rets, err := s.Returns()
	if err != nil {
		t.Fatalf("MTI returns: %v", err)
	}
	vol := metrics.Volatility(rets, metrics.TradingDaysPerYear) * 100
	if vol < 4.5 || vol > 7.5 {
		t.Errorf("MTI 2005-2026 volatility = %.2f %%/yr, want 4.5..7.5 %%", vol)
	}
}
