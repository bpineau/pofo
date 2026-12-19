package firebook

import (
	"encoding/xml"
	"math"
	"strings"
	"testing"

	"github.com/bpineau/pofo/pkg/decumul"
	"github.com/bpineau/pofo/pkg/scenario"
)

func omySimulate(need float64, k int) (ruinPct, p50M float64) {
	yrs := omyStartYears - k
	p := decumul.Plan{
		Capital:    omyCapital(k),
		NeedAnnual: need,
		Years:      yrs,
		Source: scenario.ParametricSource{
			Mu: omyMu, Sigma: omySigma, Df: omyDf, Periods: yrs,
		},
	}
	out := p.Simulate(omyPaths, omyWorkers, omySeed).Outcome()
	return out.RuinProb * 100, out.TerminalP50 / 1e6
}

// Recomputes all twelve engine points under POFO_FIGURE_DRIFT=1 so the frozen
// arrays stay tied to pkg/decumul.
func TestOmyFrozenArraysMatchEngine(t *testing.T) {
	frozenAgainstData(t)
	check := func(name string, need float64, series []omyPoint) {
		for _, pt := range series {
			ruin, p50 := omySimulate(need, pt.extra)
			if math.Abs(ruin-pt.ruin) > 0.05 {
				t.Errorf("%s +%d yr: ruin=%.2f %%, frozen=%.2f %%", name, pt.extra, ruin, pt.ruin)
			}
			if math.Abs(p50-pt.p50) > 0.01 {
				t.Errorf("%s +%d yr: p50=%.3f M€, frozen=%.3f M€", name, pt.extra, p50, pt.p50)
			}
		}
	}
	check("tight", omyTightNeed, omyTight)
	check("healthy", omyHealthyNeed, omyHealthy)
}

func TestOmyDiminishingReturnsAndBequestGrowth(t *testing.T) {
	// Ruin strictly decreases and median wealth strictly rises with each extra year.
	for _, series := range [][]omyPoint{omyTight, omyHealthy} {
		for i := 1; i < len(series); i++ {
			if series[i].ruin >= series[i-1].ruin {
				t.Errorf("ruin did not decrease at +%d yr: %.2f -> %.2f", i, series[i-1].ruin, series[i].ruin)
			}
			if series[i].p50 <= series[i-1].p50 {
				t.Errorf("median wealth did not increase at +%d yr: %.3f -> %.3f", i, series[i-1].p50, series[i].p50)
			}
		}
	}
	// Diminishing marginal ruin reduction on both plans.
	tightFirst := omyTight[0].ruin - omyTight[1].ruin
	tightLast := omyTight[4].ruin - omyTight[5].ruin
	if tightFirst <= tightLast*2 {
		t.Errorf("tight plan first-year gain (%.2f) should strongly dominate fifth-year gain (%.2f)", tightFirst, tightLast)
	}
	healthyFifth := omyHealthy[4].ruin - omyHealthy[5].ruin
	if healthyFifth >= 1.0 {
		t.Errorf("healthy plan fifth-year gain = %.2f pts, expected under 1 point (decimals zone)", healthyFifth)
	}
	// Healthy plan adds over 2 M EUR of median bequest across 5 extra years.
	if gain := omyHealthy[5].p50 - omyHealthy[0].p50; gain < 2.0 {
		t.Errorf("healthy plan 5-year median bequest gain = %.2f M€, expected >= 2 M€", gain)
	}
}

func TestOmyAgreesWithItsArticle(t *testing.T) {
	art := bookArticle(t, "une-annee-de-plus")
	for _, want := range []string{
		"0,2 à 0,4 point de taux de retrait",
		"La cinquième année de plus n'achète presque rien",
		"dans sa succession",
	} {
		if !strings.Contains(art, want) {
			t.Errorf("une-annee-de-plus no longer says %q", want)
		}
	}
	// Effective withdrawal-rate drop from +0 to +1 on the tight plan falls right
	// inside ERN's 0.2 to 0.4 percentage point band cited in the article.
	wr0 := omyTightNeed / omyCapital(0) * 100
	wr1 := omyTightNeed / omyCapital(1) * 100
	if drop := wr0 - wr1; drop < 0.2 || drop > 0.4 {
		t.Errorf("first extra year WR drop = %.2f pts, expected in [0.2, 0.4]", drop)
	}
}

func TestOmyPlateRenders(t *testing.T) {
	svg := figOmyRendements()
	if !strings.HasPrefix(svg, "<svg viewBox=") {
		t.Fatal("the OMY plate must render an SVG")
	}
	var doc any
	if err := xml.Unmarshal([]byte(svg), &doc); err != nil {
		t.Fatalf("OMY SVG is not valid XML: %v", err)
	}
	for _, banned := range []string{
		"\u2014", "\u2013", "\u2018", "\u2019", "\u201c", "\u201d",
		"rgba(", "opacity", "linearGradient", "rotate(",
	} {
		if strings.Contains(svg, banned) {
			t.Errorf("the OMY plate uses banned token %q", banned)
		}
	}
	for _, want := range []string{
		"Probabilité de ruine (%)",
		"Patrimoine médian final (M€)",
		"Plan tendu",
		"Plan déjà sain",
		"20,1 %",
		"3,5 %",
		"8,8 %",
		"1,4 %",
		"3,2 M€",
		"5,3 M€",
		"40 000 trajectoires",
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("the OMY plate is missing %q", want)
		}
	}
}
