package firebook

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bpineau/pofo/pkg/datasets"
	"github.com/bpineau/pofo/pkg/marketdata"
	"github.com/bpineau/pofo/pkg/metrics"
)

// triReturns uses the same closes for the seven plotted rows and the small-value
// comparison in the footnote. Take the intersection of quote dates first, then
// the last common close of each month. A partial final month is never a return.
func triReturns(t *testing.T) *marketdata.Panel {
	t.Helper()
	frozenAgainstData(t)
	rows := append(slices.Clone(triRows), triSeries{id: "USSCV-USD", ref: "refdata"})
	var series []*marketdata.Series
	for _, s := range rows {
		fsys := datasets.Simdata()
		if s.ref == "refdata" {
			fsys = datasets.Refdata()
		}
		asset, ok, err := marketdata.ReadSimdataFS(fsys, s.id)
		if err != nil || !ok {
			t.Fatalf("bundled %s: ok=%v err=%v", s.id, ok, err)
		}
		series = append(series, asset)
	}
	daily, err := marketdata.NewPanel(marketdata.Daily, series...)
	if err != nil {
		t.Fatal(err)
	}
	for i, id := range daily.IDs {
		series[i], err = daily.Series(id)
		if err != nil {
			t.Fatal(err)
		}
	}
	monthly, err := marketdata.NewPanel(marketdata.Monthly, series...)
	if err != nil {
		t.Fatal(err)
	}
	p := monthly.Between(time.Date(2001, 1, 1, 0, 0, 0, 0, time.UTC), time.Time{})
	if p.Len() == 0 {
		t.Fatal("no shared monthly returns from January 2001")
	}
	return p
}

func TestTriangleWindowIsTheOneTheCaptionStates(t *testing.T) {
	p := triReturns(t)
	if p.Len() != 309 || p.Starts[0].Format(time.DateOnly) != "2000-12-31" ||
		p.Ends[p.Len()-1].Format(time.DateOnly) != "2026-09-30" {
		t.Fatalf("the shared record spans %s to %s (%d returns), the caption states January 2001 to September 2026 (309 months)",
			p.Starts[0].Format(time.DateOnly), p.Ends[p.Len()-1].Format(time.DateOnly), p.Len())
	}
	for i := 1; i < p.Len(); i++ {
		if !p.Starts[i].Equal(p.Ends[i-1]) {
			t.Fatalf("gap between %v and %v", p.Ends[i-1], p.Starts[i])
		}
	}
	if !strings.Contains(figTriangleCorrelations(), "janvier 2001 à septembre 2026, une seule fenêtre commune de 309 mois") {
		t.Error("the plate no longer states its measurement window")
	}
}

// Every one of the 21 frozen cells must be what pkg/datasets says.
func TestTriangleMatchesTheData(t *testing.T) {
	p := triReturns(t)
	for i := 1; i < len(triRows); i++ {
		if got, want := len(triCorr[i]), i; got != want {
			t.Fatalf("row %d freezes %d cells, the lower triangle has %d", i, got, want)
		}
		for j := 0; j < i; j++ {
			got := metrics.Corr(p.R[i], p.R[j])
			if math.Round(got*100)/100 != triCorr[i][j] {
				t.Errorf("%s against %s: the data reads %+.4f, the plate freezes %+.2f",
					triRows[i].id, triRows[j].id, got, triCorr[i][j])
			}
		}
	}
	// The article quotes the US pair to four places because the cell rounds to 1.00.
	if got := metrics.Corr(p.R[1], p.R[2]); math.Round(got*10000) != 9955 {
		t.Errorf("S&P 500 against the total US market: measured %.4f, the article quotes 0,9955", got)
	}
	if len(triCorr[0]) != 0 {
		t.Error("the first row of a lower triangle holds no cell")
	}
}

// The two ranges the plate prints, and the two claims the article makes about
// them. The equity block runs from 0,85 to 1,00 (0,9955 for the S&P 500
// against the whole US market, which the plate rounds to 1,00), so the
// article's own sentence must quote that upper bound and not 0,95. The bricks
// span −0,12 to +0,23.
func TestTriangleRangesAreTheOnesThePlatePrints(t *testing.T) {
	eqLo, eqHi := triRange(triEquityPairs())
	if got := len(triEquityPairs()); got != 6 {
		t.Fatalf("the equity block holds %d pairs, the plate says six", got)
	}
	if eqLo != 0.85 || eqHi != 1.00 {
		t.Errorf("the equity block runs from %+.2f to %+.2f, the plate says 0,85 to 1,00", eqLo, eqHi)
	}
	brLo, brHi := triRange(triBrickPairs())
	if got := len(triBrickPairs()); got != 6 {
		t.Fatalf("the four bricks hold %d pairs, the plate says six", got)
	}
	if brLo != -0.12 || brHi != 0.23 {
		t.Errorf("the bricks run from %+.2f to %+.2f, the plate says −0,12 to +0,23", brLo, brHi)
	}
	// Not one equity pair may be as loose as the loosest brick pair: that gap
	// is the whole plate.
	if eqLo <= brHi {
		t.Errorf("the blocks overlap: equity floor %+.2f, brick ceiling %+.2f", eqLo, brHi)
	}
	svg := figTriangleCorrelations()
	for _, want := range []string{"+0,85 à +1,00", "−0,12 à +0,23"} {
		if !strings.Contains(svg, want) {
			t.Errorf("the plate no longer prints %q", want)
		}
	}
}

// Recompute the small-value comparison and all three dated stock/bond readings.
//
// The small-value leg stays GROSS here, unlike the plates that quote a return
// (figScvEcart10Ans, figTousTempsEchange): a fee is a constant multiplicative
// drag, it moves no correlation, and the footnote reads a correlation.
func TestTriangleFootnoteNumbers(t *testing.T) {
	p := triReturns(t)
	svg := figTriangleCorrelations()
	if got := metrics.Corr(p.R[0], p.R[len(triRows)]); math.Round(got*100) != 79 || !strings.Contains(svg, "reste à 0,79 du fonds monde") {
		t.Errorf("small value against the world fund reads %+.4f, the plate prints 0,79", got)
	}

	// World equities against long Treasuries, slice by slice (the last one runs
	// from 2021 to the end of the window): the plate prints the extremes.
	lo, hi := 1.0, -1.0
	for _, d := range [][2]int{{2001, 2010}, {2011, 2020}, {2021, 2026}} {
		sub := p.Between(time.Date(d[0], 1, 1, 0, 0, 0, 0, time.UTC),
			time.Date(d[1], 12, 31, 0, 0, 0, 0, time.UTC))
		v := math.Round(metrics.Corr(sub.R[0], sub.R[4])*100) / 100
		lo, hi = math.Min(lo, v), math.Max(hi, v)
	}
	if quoted := fmt.Sprintf("de %s à %s", triSigned(lo), triSigned(hi)); lo != -0.42 || hi != 0.58 || !strings.Contains(svg, quoted) {
		t.Errorf("the slices run from %+.2f to %+.2f, the plate prints −0,42 to +0,58", lo, hi)
	}
}

// House rules on the rendered plate: no rgba, no opacity, no em-dash, no
// rotated label, and nothing running past the frozen viewBox.
func TestTrianglePlateRespectsTheHouseRules(t *testing.T) {
	svg := figTriangleCorrelations()
	if !strings.Contains(svg, `viewBox="0 0 640 466"`) {
		t.Error("the plate's viewBox moved: recheck the rendered PNG before freezing it")
	}
	for _, banned := range []string{"rgba(", "opacity", "\u2014", "\u2013", "rotate("} {
		if strings.Contains(svg, banned) {
			t.Errorf("the plate uses %q, banned in the book's figures", banned)
		}
	}
	for _, want := range []string{
		"DIVERSIFICATION", "fonds monde", "obligations longues", "trend",
		"programmes réels", "Ken French", "corrélation des rendements mensuels",
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("the plate no longer carries %q", want)
		}
	}
	// Every drawn cell carries its number, and the diagonal carries none.
	for i := 1; i < len(triRows); i++ {
		for j := 0; j < i; j++ {
			if !strings.Contains(svg, ">"+triNum(triCorr[i][j])+"<") {
				t.Errorf("cell (%d,%d) is missing from the plate", i, j)
			}
		}
	}
	if strings.Contains(svg, ">1,00<") != true {
		t.Error("the plate should print the 1,00 cell it is built around")
	}
	if strings.Count(svg, ">1,00<") != 1 {
		t.Error("only one cell may read 1,00: the plate draws no diagonal")
	}
}
