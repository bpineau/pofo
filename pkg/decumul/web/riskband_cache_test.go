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
