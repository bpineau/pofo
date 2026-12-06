package web

import (
	"fmt"

	"github.com/bpineau/pofo/pkg/chart"
	"github.com/bpineau/pofo/pkg/scenario"
)

// SpendingResult shows the plan from the household's point of view: the
// delivered real spending per year (fan of percentiles across paths) and the
// lived cost of the adaptive policy, i.e. how often, how soon and for how long
// the standard of living actually dropped below the uncut plan.
type SpendingResult struct {
	SVG   string `json:"spendingSvg"` // the section's chart
	Cards []Card `json:"cards"`       // its headline figures
	Note  string `json:"note"`        // caveat; "" when none
}

// spendPercentiles are the bands drawn on the spending fan.
var spendPercentiles = []float64{0.05, 0.25, 0.50, 0.75, 0.95}

// Spending simulates the central model at the user's planned spend, under the
// full adaptive policy (flex/guardrails/ratchet), and reports the spending the
// household actually lives on.
func Spending(pr Params, panel *scenario.Panel) SpendingResult {
	if pr.NPaths == 0 {
		pr.NPaths = 2000
	}
	base := pr.plan()
	base.Monthly = false
	base.Source = pr.detailSource(panel, pr.Years)

	e, err := base.SimulateContext(pr.computationContext(), pr.NPaths, simWorkers(), 7)
	if err != nil {
		return SpendingResult{Note: err.Error()}
	}
	bands := e.SpendBands(spendPercentiles)
	s := e.SpendStats()

	// The kernel's Spend series is what the portfolio delivered, net of
	// cashflows; the household's standard of living adds the pension and side
	// income back. Cashflows are deterministic per year, so adding them to
	// each quantile is exact (floored at 0 so a ruined path with a dated
	// expense never plots negative spending).
	for _, band := range bands {
		for k := range band {
			band[k] = max(0, band[k]+pr.cashflowAt(k))
		}
	}

	cards := []Card{
		{Label: "Paths ever cut", Value: fmtMetric("%.0f%%", s.EverCutShare*100)},
		{Label: "First cut (median year)", Value: firstCutText(s.EverCutShare, s.FirstCutMedian)},
		{Label: "Years lived cut (median)", Value: cutYearsText(s.EverCutShare, s.CutYearsMedian)},
		{Label: "Years lived cut (p90)", Value: cutYearsText(s.EverCutShare, s.CutYearsP90)},
		{Label: "Spending floor (p5, year 10)", Value: floorText(bands, 10)},
	}
	// Mark the deterministic income switch points, so the fan's steps have
	// names: the pension start, and the side income's end while it lasts.
	var markers []chart.Marker
	if pr.PensionAnnual > 0 && pr.PensionYear > 0 && pr.PensionYear < pr.Years {
		markers = append(markers, chart.Marker{Axis: 'x', Value: float64(pr.PensionYear), Label: "pension starts"})
	}
	if pr.SideAnnual > 0 && pr.SideUntilYear > 0 && pr.SideUntilYear < pr.Years {
		markers = append(markers, chart.Marker{Axis: 'x', Value: float64(pr.SideUntilYear), Label: "side income ends"})
	}
	svg := darkFan(
		chart.Options{Title: "Household real spending €/yr, incl. pension & side income (central model)", Width: 900, Height: 360},
		"Year", bands, nil, markers...)
	return SpendingResult{SVG: svg, Cards: cards}
}

// cashflowAt is the deterministic income (pension, side income, the dated
// list's yearly rows, an expense counting negative) active in a year,
// mirroring the plan's cashflow construction. Added to what the portfolio
// delivered, it gives the standard of living: a dated expense is paid by the
// portfolio and taken back out here, since it funds no lifestyle. An annuity
// is not among them: it is priced and paid in the mortality kernel alone (see
// annuity.go), so this fixed-horizon fan neither spends its premium nor
// collects its income.
func (pr Params) cashflowAt(year int) float64 {
	return flowAt(pr.pension(), year) + flowAt(pr.side(), year) + flowAt(pr.flowCashflows(), year)
}

// firstCutText formats the median first-cut year, or a dash when no path cut.
func firstCutText(share, year float64) string {
	if share == 0 {
		return "-"
	}
	return fmtMetric("year %.0f", year)
}

// cutYearsText formats a cut-years figure, or a dash when no path cut.
func cutYearsText(share, years float64) string {
	if share == 0 {
		return "-"
	}
	return fmtMetric("%.0f y", years)
}

// floorText is the p5 spending at the given year: the bad-case standard of
// living the policy would actually deliver.
func floorText(bands [][]float64, year int) string {
	if len(bands) == 0 || year >= len(bands[0]) {
		return "-"
	}
	return fmt.Sprintf("%.1f k€", bands[0][year]/1000)
}
