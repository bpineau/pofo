package fire

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"

	"github.com/bpineau/pofo/pkg/datasets"
	"github.com/bpineau/pofo/pkg/scenario"
)

// CountrySeries is one JST country's annual real returns, year-indexed from
// FirstYear (index y-FirstYear is calendar year y) so a specific historical
// start date (a "vintage") can be replayed. Missing calendar years (such as
// war breaks like Japan 1946-1947) are padded with math.NaN in both Returns
// and Bonds; Bonds also carries math.NaN where only the bond record is missing.
type CountrySeries struct {
	ISO       string    // country code in the bundled reference
	FirstYear int       // calendar year of Returns[0]
	Returns   []float64 // year-indexed annual equity real-return fractions; NaN for missing years
	Bonds     []float64 // matching bond real returns; NaN for missing years
}

// broadSampleCountries is the bundled Jorda-Schularick-Taylor per-country real
// equity history (annual, 1870-2020), parsed once into one series per country.
// It backs the empirical "Broad-sample" model: a pool of actual single-market
// records rather than a synthetic prior or a pre-diversified world index, so
// the real bear decades that cause ruin (France/Portugal early-century, Japan
// post-1990) can land inside a retirement at full force.
var broadSampleCountries = sync.OnceValue(func() []CountrySeries {
	return parseBroadSample(datasets.BroadSample())
})

// BroadSampleEquity is the bare per-country year-indexed equity series (with
// math.NaN for missing calendar years). The vintage replays (section 02)
// consume CountrySeries directly: the named worst cases are equity disasters,
// explicitly labelled as a growth-sleeve proxy. The Broad-sample model itself
// resamples broadSampleMixed, not this.
func BroadSampleEquity() [][]float64 {
	cs := broadSampleCountries()
	out := make([][]float64, len(cs))
	for i, c := range cs {
		out[i] = c.Returns
	}
	return out
}

// broadSampleMixed is the pool the Broad-sample model resamples: per-country
// annual real returns of a 60/40 domestic stock/bond portfolio (rebalanced
// yearly), the baseline allocation of the broad-sample SWR literature
// (Anarkulova, Cederburg & O'Doherty), whose ~2.26% safe rate this model is
// anchored against. Pure single-market equity would stress the ALLOCATION on
// top of the data (22% vol vs a diversified retiree's 10-15%), overstating
// ruin for reasons the column does not claim. Each country contributes its
// contiguous runs of years where both records exist; the war breaks in the
// bond record (Germany 1944-48, Japan 1946-47, Spain 1937-40, WWI) split a
// country into separate runs rather than splicing across the gap. The bond
// gaps do drop a few catastrophic equity years, a known survivorship caveat
// of the JST bond record; 1929, the inflationary 1970s and Japan 1990 all
// remain at full force.
var broadSampleMixed = sync.OnceValue(func() [][]float64 {
	const equityW = 0.60
	var pool [][]float64
	for _, c := range broadSampleCountries() {
		var run []float64
		flush := func() {
			if len(run) >= 10 { // shorter stubs hold no useful block
				pool = append(pool, run)
			}
			run = nil
		}
		for i, e := range c.Returns {
			b := c.Bonds[i]
			if math.IsNaN(e) || math.IsNaN(b) {
				flush()
				continue
			}
			run = append(run, equityW*e+(1-equityW)*b)
		}
		flush()
	}
	return pool
})

// BroadSampleSource pool-bootstraps annual real-return paths of the given
// length from the per-country 60/40 histories, preserving each market's
// internal ordering (so a bad decade stays a bad decade) while mixing markets
// between blocks. The horizon is annual, matching the annual data, so no
// compounding wrapper is needed.
func BroadSampleSource(years int) scenario.Source {
	return scenario.PooledBootstrap{
		Series:    broadSampleMixed(),
		MeanBlock: 10,
		Periods:   years,
	}
}

// parseBroadSample reads the iso,year,equity,bond,bill CSV (comment lines start
// with '#') into one year-indexed real-return series per country, ordered as
// the file is (ascending year within each country). Gaps between consecutive
// rows of a country are padded with NaN in both Returns and Bonds so index
// year-FirstYear always names that calendar year. Malformed numbers in the
// embedded reference panic immediately.
func parseBroadSample(csv []byte) []CountrySeries {
	byISO := map[string]*CountrySeries{}
	lastYear := map[string]int{}
	var order []string
	lineNo := 0
	for line := range strings.SplitSeq(string(csv), "\n") {
		lineNo++
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "iso,") {
			continue
		}
		f := strings.Split(line, ",")
		if len(f) < 4 || strings.TrimSpace(f[2]) == "" {
			continue
		}
		iso := strings.TrimSpace(f[0])
		year, err := strconv.Atoi(strings.TrimSpace(f[1]))
		if err != nil {
			panic(fmt.Sprintf("fire: broadsample line %d: invalid year %q: %v", lineNo, f[1], err))
		}
		eq := mustParseFloat(f[2], lineNo, "equity")
		bond := math.NaN()
		if strings.TrimSpace(f[3]) != "" {
			bond = mustParseFloat(f[3], lineNo, "bond")
		}
		c, seen := byISO[iso]
		if !seen {
			c = &CountrySeries{ISO: iso, FirstYear: year}
			byISO[iso] = c
			lastYear[iso] = year - 1
			order = append(order, iso)
		}
		if year <= lastYear[iso] {
			panic(fmt.Sprintf("fire: broadsample line %d: %s year %d is not after %d", lineNo, iso, year, lastYear[iso]))
		}
		for y := lastYear[iso] + 1; y < year; y++ {
			c.Returns = append(c.Returns, math.NaN())
			c.Bonds = append(c.Bonds, math.NaN())
		}
		c.Returns = append(c.Returns, eq)
		c.Bonds = append(c.Bonds, bond)
		lastYear[iso] = year
	}
	out := make([]CountrySeries, 0, len(order))
	for _, iso := range order {
		out = append(out, *byISO[iso])
	}
	return out
}

func mustParseFloat(s string, lineNo int, col string) float64 {
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		panic(fmt.Sprintf("fire: broadsample line %d: invalid %s %q", lineNo, col, s))
	}
	return v
}

// BroadSampleCountries returns the bundled annual country histories. Callers
// must not modify the returned slices, which are shared read-only reference data.
func BroadSampleCountries() []CountrySeries { return broadSampleCountries() }

// BroadSampleMixed returns contiguous domestic 60/40 histories, splitting at
// missing bond years. The returned slices are shared and must not be modified.
func BroadSampleMixed() [][]float64 { return broadSampleMixed() }
