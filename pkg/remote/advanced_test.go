package remote_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/bpineau/pofo/pkg/marketdata"
	"github.com/bpineau/pofo/pkg/remote"
)

func offlineService() *remote.Service {
	return remote.New(marketdata.NewOfflineClient(""), "test")
}

func TestSearchBundledAndAllScopes(t *testing.T) {
	svc := offlineService()
	_, data, err := remote.Call[remote.SearchInput, remote.SearchData](context.Background(), svc, "search_assets", remote.SearchInput{
		Query: "SP500-USD",
		Scope: "bundled",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(data.Items) == 0 || data.Items[0].ID != "SP500-USD" || data.Items[0].Kind != "refdata" {
		t.Fatalf("unexpected bundled search: %+v", data.Items)
	}

	_, all, err := remote.Call[remote.SearchInput, remote.SearchData](context.Background(), svc, "search_assets", remote.SearchInput{
		Query: "TBILL",
		Scope: "all",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(all.Items) == 0 || all.Items[0].Kind != "rate" {
		t.Fatalf("expected rate in all scope: %+v", all.Items)
	}
}

func TestRealAndRiskFreeAnalysis(t *testing.T) {
	svc := offlineService()
	cur := "USD"
	rf := 2.0
	res, data, err := remote.Call[remote.AssetsInput, remote.AssetsData](context.Background(), svc, "analyze_assets", remote.AssetsInput{
		AnalysisInput: remote.AnalysisInput{
			Currency:    &cur,
			From:        "2000-01-01",
			To:          "2020-12-31",
			InflationID: "^CPI-US",
			RiskFreePct: &rf,
		},
		IDs: []string{"SP500-USD"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(data.Assets) != 1 || data.Assets[0].Real == nil || data.Assets[0].Statistics == nil {
		t.Fatalf("expected nominal and real statistics: %+v", data.Assets)
	}
	if float64(data.Assets[0].Real.CAGR) >= float64(data.Assets[0].Statistics.CAGR) {
		t.Fatalf("real CAGR %v should be below nominal CAGR %v over 2000-2020",
			data.Assets[0].Real.CAGR, data.Assets[0].Statistics.CAGR)
	}
	assumptions, ok := res.Meta.Assumptions.(remote.AnalysisAssumptions)
	if !ok || assumptions.ReturnBasis != "nominal_and_real" || assumptions.RiskFreePct != 2.0 || assumptions.InflationID != "^CPI-US" {
		t.Fatalf("unexpected assumptions: %+v", res.Meta.Assumptions)
	}
}

func TestComparePairOptimizeAndSuggestOperations(t *testing.T) {
	svc := offlineService()
	ctx := context.Background()
	usd := "USD"

	// compare_pair
	_, pair, err := remote.Call[remote.PairInput, remote.PairData](ctx, svc, "compare_pair", remote.PairInput{
		A:        "SP500-USD",
		B:        "TREASURY-INT-USD",
		Currency: &usd,
		From:     "2000-01-01",
		To:       "2020-12-31",
	})
	if err != nil {
		t.Fatal(err)
	}
	if pair.Monthly == nil || pair.Monthly.Observations < 200 {
		t.Fatalf("unexpected compare_pair monthly block: %+v", pair.Monthly)
	}

	// optimize_portfolio with train_end OOS split + Ledoit-Wolf
	w60, w40 := 60.0, 40.0
	_, optData, err := remote.Call[remote.OptimizeInput, remote.OptimizeData](ctx, svc, "optimize_portfolio", remote.OptimizeInput{
		Holdings: []remote.Holding{
			{ID: "SP500-USD", WeightPct: &w60},
			{ID: "TREASURY-INT-USD", WeightPct: &w40},
		},
		Objective:  "min-volatility",
		LedoitWolf: true,
		TrainEnd:   "2010-12-31",
		Currency:   &usd,
		From:       "2000-01-01",
		To:         "2020-12-31",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !optData.Feasible || optData.OutOfSample == nil || optData.TestWindow == nil || len(optData.Weights) != 2 {
		t.Fatalf("unexpected optimize_portfolio: %+v", optData)
	}

	// suggest_portfolio (100% world equities should detect non-growth regime gaps)
	w100 := 100.0
	ext := "extended"
	_, sugData, err := remote.Call[remote.SuggestInput, remote.SuggestData](ctx, svc, "suggest_portfolio", remote.SuggestInput{
		Holdings: []remote.Holding{{ID: "IWDASIM", WeightPct: &w100}},
		Currency: &usd,
		History:  &ext,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(sugData.Gaps) == 0 || len(sugData.Suggestions) == 0 {
		t.Fatalf("expected regime gaps and suggestions for 100%% equity: %+v", sugData)
	}
}

func TestServeStdioMCP(t *testing.T) {
	svc := offlineService()
	input := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"agent","version":"1.0"}}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"search_assets","arguments":{"query":"IWDA","limit":1}}}`,
	}, "\n") + "\n"

	var out bytes.Buffer
	if err := remote.ServeStdio(context.Background(), svc, strings.NewReader(input), &out); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 3 { // notification produces no response
		t.Fatalf("expected 3 JSON-RPC responses, got %d:\n%s", len(lines), out.String())
	}
	for i, line := range lines {
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			t.Fatalf("response %d invalid JSON: %v", i, err)
		}
		if m["error"] != nil {
			t.Fatalf("response %d unexpected error: %s", i, line)
		}
	}
	if !strings.Contains(lines[1], "optimize_portfolio") || !strings.Contains(lines[1], "suggest_portfolio") || !strings.Contains(lines[1], "compare_pair") {
		t.Fatalf("tools/list missing new tools: %s", lines[1])
	}
	if !strings.Contains(lines[2], "IE00B4L5Y983") {
		t.Fatalf("search_assets result missing IWDA ISIN: %s", lines[2])
	}
}

func ExampleCall() {
	svc := remote.New(nil, "example")
	limit := 1
	_, page, err := remote.Call[remote.SearchInput, remote.SearchData](
		context.Background(), svc, "search_assets", remote.SearchInput{Query: "IWDA", Limit: &limit},
	)
	if err != nil {
		panic(err)
	}
	fmt.Println(len(page.Items), page.Items[0].ISIN)
	// Output:
	// 1 IE00B4L5Y983
}

func TestCompositeIDsThroughRemote(t *testing.T) {
	c := marketdata.NewOfflineClient("")
	svc := remote.New(c, "test")
	ctx := context.Background()
	eur := "EUR"

	// search_assets exposes composition syntax without indexing composites.
	_, sdata, err := remote.Call[remote.SearchInput, remote.SearchData](ctx, svc, "search_assets", remote.SearchInput{Query: "IWDA", Scope: "catalog"})
	if err != nil {
		t.Fatalf("search_assets: %v", err)
	}
	if !strings.Contains(sdata.CompositionSyntax, "@hedge(") || !strings.Contains(sdata.CompositionSyntax, "@plus(") {
		t.Errorf("CompositionSyntax missing expected operators: %q", sdata.CompositionSyntax)
	}

	// analyze_assets evaluates composite targets, hedged series, and ratios.
	_, adata, err := remote.Call[remote.AssetsInput, remote.AssetsData](ctx, svc, "analyze_assets", remote.AssetsInput{
		AnalysisInput: remote.AnalysisInput{
			From:        "2018-01-01",
			To:          "2024-12-31",
			Currency:    &eur,
			BenchmarkID: "^HICP-FR@plus(3)",
		},
		IDs: []string{"IWDASIM@hedge(EUR)", "SP500-USD@ratio(TREASURY-INT-USD)"},
	})
	if err != nil {
		t.Fatalf("analyze_assets composites: %v", err)
	}
	if len(adata.Assets) != 2 {
		t.Fatalf("got %d assets, want 2", len(adata.Assets))
	}
	if adata.Assets[0].Statistics == nil || adata.Assets[0].Statistics.CAGR != adata.Assets[0].Statistics.CAGR {
		t.Errorf("IWDASIM@hedge(EUR) missing CAGR")
	}
	if adata.Assets[0].Relative == nil || adata.Assets[0].Relative.BenchmarkID != "^HICP-FR@plus(3)" {
		t.Errorf("composite benchmark not evaluated: %+v", adata.Assets[0].Relative)
	}

	// compare_pair works on composite series.
	_, pdata, err := remote.Call[remote.PairInput, remote.PairData](ctx, svc, "compare_pair", remote.PairInput{
		A:        "IWDASIM@hedge(EUR)",
		B:        "IWDASIM",
		From:     "2018-01-01",
		To:       "2024-12-31",
		Currency: &eur,
	})
	if err != nil {
		t.Fatalf("compare_pair composite: %v", err)
	}
	if pdata.Shared < 1000 {
		t.Errorf("compare_pair shared dates = %d, want >= 1000", pdata.Shared)
	}

	// Invalid composite IDs are rejected.
	for _, bad := range []string{"IWDASIM@fee(-1)", "IWDASIM@ratio(TLT@fee(0.2))", "IWDASIM@unknown(1)"} {
		if _, _, err := remote.Call[remote.AssetsInput, remote.AssetsData](ctx, svc, "analyze_assets", remote.AssetsInput{IDs: []string{bad}}); err == nil {
			t.Errorf("expected error for invalid composite %q", bad)
		}
	}
}
