package firebook

import (
	"encoding/xml"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/bpineau/pofo/pkg/datasets"
	"github.com/bpineau/pofo/pkg/marketdata"
)

func TestFauxDefBaselineMatchesBundledSP500(t *testing.T) {
	frozenAgainstData(t)
	s, ok, err := marketdata.ReadSimdataFS(datasets.Simdata(), "SP500")
	if err != nil || !ok {
		t.Fatalf("read SP500: ok=%v err=%v", ok, err)
	}
	asOf := func(iso string) float64 {
		d, err := time.Parse("2006-01-02", iso)
		if err != nil {
			t.Fatalf("parse %q: %v", iso, err)
		}
		v := 0.0
		for _, p := range s.Points {
			if p.Date.After(d) {
				break
			}
			v = p.Close
		}
		if v == 0 {
			t.Fatalf("no SP500 quote at or before %s", iso)
		}
		return v
	}
	for j, ep := range fauxDefEpisodes {
		got := (asOf(ep.to)/asOf(ep.from) - 1) * 100
		want := fauxDefRows[0].vals[j]
		if math.Abs(got-want) > 0.25 {
			t.Errorf("SP500 in %s: bundled data gives %+.2f %%, plate freezes %+.1f %%", ep.label, got, want)
		}
	}
}

func TestFauxDefCoreThesisHolds(t *testing.T) {
	// Every available false-defensive candidate drops steeply in both 2008 and
	// March 2020 growth crashes (no positive defender in either crash column).
	for i := 1; i < len(fauxDefRows); i++ {
		for _, col := range []int{0, 1} {
			if !fauxDefRows[i].has[col] {
				continue
			}
			if fauxDefRows[i].vals[col] >= -15 {
				t.Errorf("%s in %s = %.1f %%: expected a steep equity-like crash",
					fauxDefRows[i].name, fauxDefEpisodes[col].label, fauxDefRows[i].vals[col])
			}
		}
	}
	// None of the six candidates turns genuinely positive in 2022 either.
	for i := 1; i < len(fauxDefRows); i++ {
		if fauxDefRows[i].vals[2] > 0 {
			t.Errorf("%s in 2022 = %+.1f %%: expected non-positive return",
				fauxDefRows[i].name, fauxDefRows[i].vals[2])
		}
	}
	// Low Vol, High Div and Covered calls all lag S&P 500 sharply in the 2023 rebound.
	sp2023 := fauxDefRows[0].vals[3]
	for _, idx := range []int{1, 2, 3} {
		if fauxDefRows[idx].vals[3] >= sp2023/2 {
			t.Errorf("%s in 2023 = %+.1f %% vs S&P 500 %+.1f %%: expected rebound amputation",
				fauxDefRows[idx].name, fauxDefRows[idx].vals[3], sp2023)
		}
	}
}

func TestFauxDefAgreesWithItsArticle(t *testing.T) {
	art := bookArticle(t, "faux-actifs-defensifs")
	for _, want := range []string{
		"−29 %",
		"+11,8 % contre +26,3 %",
		"près de 65 % sur l'année civile 2022",
		"proches de l'équilibre",
	} {
		if !strings.Contains(art, want) {
			t.Errorf("faux-actifs-defensifs no longer says %q", want)
		}
	}
	// Exact cell outputs matching the article's cited figures.
	if got := fauxDefCell(0, fauxDefRows[3].vals[0]); got != figMinus+"29 %" {
		t.Errorf("BXM 2008 = %q, want %q", got, figMinus+"29 %")
	}
	if got := fauxDefCell(3, fauxDefRows[3].vals[3]); got != "+11,8 %" {
		t.Errorf("BXM 2023 = %q, want %q", got, "+11,8 %")
	}
	if got := fauxDefCell(3, fauxDefRows[0].vals[3]); got != "+26,3 %" {
		t.Errorf("S&P 500 2023 = %q, want %q", got, "+26,3 %")
	}
	if got := fauxDefCell(2, fauxDefRows[6].vals[2]); got != figMinus+"65 %" {
		t.Errorf("Bitcoin 2022 = %q, want %q", got, figMinus+"65 %")
	}
}

func TestFauxDefPlateRenders(t *testing.T) {
	svg := figFauxDefensifsBulletin()
	if !strings.HasPrefix(svg, "<svg viewBox=") {
		t.Fatal("the false-defensives plate must render an SVG")
	}
	var doc any
	if err := xml.Unmarshal([]byte(svg), &doc); err != nil {
		t.Fatalf("false-defensives SVG is not valid XML: %v", err)
	}
	for _, banned := range []string{
		"\u2014", "\u2013", "\u2018", "\u2019", "\u201c", "\u201d",
		"rgba(", "opacity", "linearGradient", "rotate(",
	} {
		if strings.Contains(svg, banned) {
			t.Errorf("the false-defensives plate uses banned token %q", banned)
		}
	}
	for _, row := range fauxDefRows {
		if !strings.Contains(svg, ">"+row.name+"<") {
			t.Errorf("missing row label %q", row.name)
		}
		for j := range fauxDefEpisodes {
			if !row.has[j] {
				continue
			}
			want := ">" + fauxDefCell(j, row.vals[j]) + "<"
			if !strings.Contains(svg, want) {
				t.Errorf("missing cell %q for %s in %s", want, row.name, fauxDefEpisodes[j].label)
			}
		}
	}
	if n := strings.Count(svg, ">n.d.<"); n != 1 {
		t.Errorf("got %d n.d. cells, want 1 (Bitcoin 2008)", n)
	}
	if n := strings.Count(svg, `class="cap"`); n != 1 {
		t.Errorf("got %d framed BXM cap cells, want 1", n)
	}
}
