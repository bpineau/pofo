package web

import (
	"context"
	"slices"
	"strconv"
	"testing"
	"testing/synctest"
)

func TestRiskTableKeysMatchTheSelectedSource(t *testing.T) {
	pr := tinyParams().withCentral(nil)
	first := pr.safeRateTable()
	pr.Central = "unknown"
	if &first[0] != &pr.safeRateTable()[0] {
		t.Fatal("an unknown lens did not reuse the default table")
	}
	pr.Glidepath = true
	if slices.Equal(first, pr.safeRateTable()) {
		t.Fatal("the glidepath reused the constant-allocation table")
	}
}

func TestRiskTablesBoundAndCancellation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var tables riskTables
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		var first, second, third []float64
		go func() { first = tables.get(ctx, "sample", func() []float64 { <-ctx.Done(); return []float64{0.01} }) }()
		synctest.Wait()
		ready := make(chan struct{})
		calls := 0
		build := func() []float64 { calls++; <-ready; return []float64{0.04} }
		go func() { second = tables.get(t.Context(), "sample", build) }()
		go func() { third = tables.get(t.Context(), "sample", build) }()
		synctest.Wait()
		if calls != 0 {
			t.Fatal("waiters started duplicate calculations")
		}
		cancel()
		synctest.Wait()
		if calls != 1 {
			t.Fatalf("after cancellation, got %d builders", calls)
		}
		close(ready)
		synctest.Wait()
		if first != nil || !slices.Equal(second, []float64{0.04}) || &second[0] != &third[0] {
			t.Fatal("waiters did not share the replacement table")
		}
		for i := range 2 * maxRiskTables {
			tables.get(t.Context(), strconv.Itoa(i), build)
		}
		if len(tables.completed) != maxRiskTables || len(tables.building) != 0 {
			t.Fatalf("retained %d tables and %d builds", len(tables.completed), len(tables.building))
		}
	})
}

func TestRiskTablesBelongToOnePanel(t *testing.T) {
	a, b := benchPanel(), benchPanel()
	for _, series := range b.Returns {
		for i := range series {
			series[i] += 0.02
		}
	}
	pr := tinyParams()
	pr.Central = "boot"
	if slices.Equal(pr.withCentral(a).safeRateTable(), pr.withCentral(b).safeRateTable()) {
		t.Fatal("equal-length panels produced the same bootstrap table")
	}
}

// The risk-guardrail safe-rate table must reflect the plan's tax book
// (embedded gain fraction, nominal inflation basis erosion, sheltered
// envelopes) and buffer/drawdown switches, both in its values and its cache
// key, and pvRate must follow the selected lens.
func TestRiskTableReflectsTaxBookAndLens(t *testing.T) {
	base := Params{
		Capital: 1e6, NeedAnnual: 40_000, Years: 40,
		Mu: 0.05, Sigma: 0.11, Df: 5,
		TaxRate: 0.314, BufferYears: 3, TargetRuin: 0.05,
	}.withCentral(nil)
	noGain := base.safeRateTable()

	withTaxDrag := base
	withTaxDrag.GainFrac = 0.50
	withTaxDrag.Inflation = 0.02
	taxed := withTaxDrag.safeRateTable()
	if !(taxed[0] < noGain[0]-0.002) {
		t.Errorf("50%% embedded gain + 2%% inflation should materially lower year-0 safe rate: got %.4f vs %.4f", taxed[0], noGain[0])
	}

	// Sheltering half the growth sleeve in a PEA (18.6% vs 31.4%) must raise
	// the safe rate back above the pure-CTO book.
	withPEA := withTaxDrag
	withPEA.PEACapital = 500_000
	sheltered := withPEA.safeRateTable()
	if !(sheltered[0] > taxed[0]) {
		t.Errorf("PEA shelter should raise year-0 safe rate above pure CTO: pea=%.4f cto=%.4f", sheltered[0], taxed[0])
	}

	// BufferRefill and MarketDrawdown must be part of the cache key.
	withRefill := withTaxDrag
	withRefill.BufferRefill = 0.05
	if &withRefill.safeRateTable()[0] == &taxed[0] {
		t.Error("BufferRefill reused the default cache entry")
	}
	withMktDD := withTaxDrag
	withMktDD.MarketDrawdown = true
	if &withMktDD.safeRateTable()[0] == &taxed[0] {
		t.Error("MarketDrawdown reused the wealth-drawdown cache entry")
	}

	// pvRate follows the selected non-parametric lens (lost decade < central).
	centralPV := base.pvRate()
	lost := base
	lost.Central = "lost"
	lost.RiskGuard = true
	lost = lost.withCentral(nil)
	if !(lost.pvRate() < centralPV) {
		t.Errorf("lost-decade pvRate %.4f should be below central pvRate %.4f", lost.pvRate(), centralPV)
	}
}
