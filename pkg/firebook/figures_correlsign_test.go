package firebook

import (
	"encoding/xml"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/bpineau/pofo/pkg/datasets"
	"github.com/bpineau/pofo/pkg/marketdata"
	"github.com/bpineau/pofo/pkg/metrics"
)

// The stock-bond correlation plate is the one place in the book where a value
// axis runs through zero and labels both ends, so it is also the one place a
// negative tick can quietly fall back to Go's ASCII hyphen. It must set the
// book's typographic minus like every other negative number on a plate, in
// both editions: the tick is a wordless payload, so the English render takes
// it through the mechanical number reformat rather than the dictionary, and
// the sign has to survive that trip too.
func TestFigCorrelSign(t *testing.T) {
	fr := FigureSVG("correl-sign")
	for _, want := range []string{
		">+0,5<", ">" + figMinus + "0,5<", // the two ticks, signed at both ends
		">corrélation 0<",
		">La corrélation actions / obligations change de signe<",
		">1960<", ">2025<", // x-axis is calendar years
	} {
		if !strings.Contains(fr, want) {
			t.Errorf("the plate does not draw %q", want)
		}
	}
	en := FigureSVGEnglish("correl-sign")
	for _, want := range []string{">+0.5<", ">" + figMinus + "0.5<"} {
		if !strings.Contains(en, want) {
			t.Errorf("the English render does not draw %q", want)
		}
	}
	// U+2014 and U+2013 are the em- and en-dashes, banned from the book down to
	// its figure labels; they stay escaped here so a repository-wide grep never
	// trips on them. The ASCII hyphen is banned in front of a number for a
	// different reason: it is narrower and lighter than the digits it signs.
	for _, svg := range []string{fr, en} {
		for _, banned := range []string{"\u2014", "\u2013", ">-"} {
			if strings.Contains(svg, banned) {
				t.Errorf("the plate uses %q, which the book's figures never do", banned)
			}
		}
	}
}

// TestCorrelSignMatchesBundledData recomputes every frozen December reading of
// correlSignPoints from bundled SP500-USD and TREASURY-LONG-USD refdata and
// verifies the three inflation-regime acts under POFO_FIGURE_DRIFT=1.
func TestCorrelSignMatchesBundledData(t *testing.T) {
	frozenAgainstData(t)
	read := func(id string) *marketdata.Series {
		s, ok, err := marketdata.ReadSimdataFS(datasets.Refdata(), id)
		if err != nil || !ok {
			t.Fatalf("bundled %s refdata: ok=%v err=%v", id, ok, err)
		}
		return s
	}
	p, err := marketdata.NewPanel(marketdata.Monthly, read("SP500-USD"), read("TREASURY-LONG-USD"))
	if err != nil {
		t.Fatal(err)
	}
	var years []int
	var corr []float64
	for i := correlSignWindow - 1; i < p.Len(); i++ {
		end := p.Ends[i]
		if end.Month() != time.December || end.Year() < correlSignStartYear || end.Year() > 2025 {
			continue
		}
		c := metrics.Corr(p.R[0][i-correlSignWindow+1:i+1], p.R[1][i-correlSignWindow+1:i+1])
		years = append(years, end.Year())
		corr = append(corr, c)
	}
	if got, want := len(corr), len(correlSignPoints); got != want {
		t.Fatalf("bundled refdata yields %d December windows, plate freezes %d", got, want)
	}
	for i, want := range correlSignPoints {
		if yr := correlSignStartYear + i; years[i] != yr {
			t.Fatalf("index %d: got year %d want %d", i, years[i], yr)
		}
		got := math.Round(corr[i]*1000) / 1000
		if math.Abs(got-want) > 0.0011 {
			t.Errorf("December %d: bundled data reads %.3f, plate freezes %.3f", years[i], corr[i], want)
		}
	}
}

// TestCorrelSignHygiene checks XML validity and SVG house rules across all 15
// plates refactored in figures.go.
func TestCorrelSignHygiene(t *testing.T) {
	ids := []string{
		"fat-tails", "fan-anatomy", "fan-two-plans", "withdrawal-frontier",
		"retirement-smile", "wr-signal", "correl-sign", "franc-decay",
		"sequence-risk", "horizon-flatten", "allocation-plateau", "bond-tent",
		"cape-swr", "buffer-flat", "regime-grid",
	}
	banned := []string{
		"rgba", "opacity", "linearGradient", "rotate(",
		"\u2014", "\u2013", "\u2018", "\u2019", "\u201c", "\u201d", ">-",
	}
	for _, id := range ids {
		s := FigureSVG(id)
		if s == "" {
			t.Errorf("%s: empty SVG", id)
			continue
		}
		var doc any
		if err := xml.Unmarshal([]byte(s), &doc); err != nil {
			t.Errorf("%s: invalid XML: %v", id, err)
		}
		for _, tok := range banned {
			if strings.Contains(s, tok) {
				t.Errorf("%s: contains forbidden token %q", id, tok)
			}
		}
	}
}
