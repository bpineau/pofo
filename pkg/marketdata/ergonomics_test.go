package marketdata_test

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/bpineau/pofo/pkg/marketdata"
)

func TestSeriesCloneWithSymbolTrim(t *testing.T) {
	d := func(y, m, day int) time.Time { return time.Date(y, time.Month(m), day, 0, 0, 0, 0, time.UTC) }
	s, err := marketdata.NewSeries("ORIG", []time.Time{d(2020, 1, 1), d(2021, 1, 1), d(2022, 1, 1)}, []float64{100, 110, 121})
	if err != nil {
		t.Fatal(err)
	}
	s.Currency = "EUR"
	s.Warnings = []string{"w1"}

	cl := s.Clone()
	cl.Symbol = "MUTATED"
	cl.Points[0].Close = 999
	cl.Warnings[0] = "changed"
	if s.Symbol != "ORIG" || s.Points[0].Close != 100 || s.Warnings[0] != "w1" {
		t.Fatalf("Clone did not detach receiver: %+v", s)
	}
	if (*marketdata.Series)(nil).Clone() != nil || (*marketdata.Series)(nil).WithSymbol("X") != nil {
		t.Fatal("nil Clone/WithSymbol should return nil")
	}

	ws := s.WithSymbol("ALIAS")
	if ws.Symbol != "ALIAS" || s.Symbol != "ORIG" {
		t.Fatalf("WithSymbol got %q / orig %q", ws.Symbol, s.Symbol)
	}

	tr := s.Trim(d(2020, 6, 1), d(2021, 6, 1))
	if tr.Len() != 1 || !tr.First().Date.Equal(d(2021, 1, 1)) {
		t.Fatalf("Series.Trim got %d points", tr.Len())
	}
}

func TestIsRateIsPriceIndexAndStatsGuard(t *testing.T) {
	for _, id := range []string{"^IRX", "^ESTR", "^SOFR", "TBILL-3M", "TREASURY-LONG-YIELD", " ^irx "} {
		if !marketdata.IsRate(id) {
			t.Errorf("IsRate(%q) = false, want true", id)
		}
	}
	for _, id := range []string{"SP500-USD", "IWDA", "IWDASIM", "^HICP-FR"} {
		if marketdata.IsRate(id) {
			t.Errorf("IsRate(%q) = true, want false", id)
		}
	}
	for _, id := range []string{"^HICP-FR", "^CPI-US", "^HICP-EA"} {
		if !marketdata.IsPriceIndex(id) {
			t.Errorf("IsPriceIndex(%q) = false, want true", id)
		}
	}
	if marketdata.IsPriceIndex("SP500-USD") {
		t.Error("IsPriceIndex(SP500-USD) = true, want false")
	}

	rate, err := marketdata.Bundled("TBILL-3M")
	if err != nil {
		t.Fatal(err)
	}
	if rate.Kind != marketdata.KindRate {
		t.Fatalf("TBILL-3M Kind = %q, want %q", rate.Kind, marketdata.KindRate)
	}
	if _, err := rate.Stats(); err == nil || !strings.Contains(err.Error(), "CashIndex") {
		t.Fatalf("rate.Stats() = %v, want error mentioning CashIndex", err)
	}
	if _, err := rate.Returns(); err == nil || !strings.Contains(err.Error(), "CashIndex") {
		t.Fatalf("rate.Returns() = %v, want error mentioning CashIndex", err)
	}
	// Renaming via WithSymbol must preserve Kind so rate guards cannot be bypassed.
	renamed := rate.WithSymbol("CUSTOM-LABEL")
	if renamed.Kind != marketdata.KindRate {
		t.Fatalf("renamed rate Kind = %q, want %q", renamed.Kind, marketdata.KindRate)
	}
	if _, err := renamed.Stats(); err == nil || !strings.Contains(err.Error(), "CashIndex") {
		t.Fatalf("renamed rate.Stats() = %v, want CashIndex error", err)
	}
	if _, err := renamed.Returns(); err == nil || !strings.Contains(err.Error(), "CashIndex") {
		t.Fatalf("renamed rate.Returns() = %v, want CashIndex error", err)
	}
	// Kind must also round-trip through WriteCSV / ReadLongCSV even under a custom symbol.
	var csvBuf bytes.Buffer
	if err := marketdata.WriteCSV(&csvBuf, renamed); err != nil {
		t.Fatalf("WriteCSV(renamed rate): %v", err)
	}
	parsed, err := marketdata.ReadLongCSV(&csvBuf)
	if err != nil || len(parsed) != 1 || parsed[0].Kind != marketdata.KindRate {
		t.Fatalf("ReadLongCSV lost Kind: err=%v parsed=%+v", err, parsed)
	}

	// Inflation series loaded via Client carries KindPriceIndex.
	c := marketdata.NewOfflineClient("")
	hicp, err := c.Load(context.Background(), "^HICP-FR", marketdata.FetchOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if hicp.Kind != marketdata.KindPriceIndex {
		t.Fatalf("^HICP-FR Kind = %q, want %q", hicp.Kind, marketdata.KindPriceIndex)
	}

	// Series.Stats and Series.Returns must refuse to price across a definition junction.
	d := func(y, m, day int) time.Time { return time.Date(y, time.Month(m), day, 0, 0, 0, 0, time.UTC) }
	jSeries, err := marketdata.NewSeries("PRICE", []time.Time{d(2020, 1, 1), d(2021, 1, 1), d(2022, 1, 1)}, []float64{100, 110, 121})
	if err != nil {
		t.Fatal(err)
	}
	jSeries.Junctions = []time.Time{d(2021, 1, 1)}
	if _, err := jSeries.Stats(); err == nil || !strings.Contains(err.Error(), "junction") {
		t.Fatalf("jSeries.Stats() = %v, want junction error", err)
	}
	if _, err := jSeries.Returns(); err == nil || !strings.Contains(err.Error(), "junction") {
		t.Fatalf("jSeries.Returns() = %v, want junction error", err)
	}
	// Trimming to start at or after the junction clears the span and succeeds.
	after := jSeries.Trim(d(2021, 1, 1), time.Time{})
	if _, err := after.Stats(); err != nil {
		t.Fatalf("after-junction Stats() failed: %v", err)
	}
	if r, err := after.Returns(); err != nil || len(r) != 1 {
		t.Fatalf("after-junction Returns() = (%v, %v), want 1 return", r, err)
	}
}

func TestNewOfflineClientMemoIsolation(t *testing.T) {
	c := marketdata.NewOfflineClient("")
	if !c.Offline {
		t.Fatal("NewOfflineClient did not set Offline=true")
	}
	ctx := context.Background()
	// ^HICP-FR goes through Client's in-memory memo cache.
	s1, err := c.Load(ctx, "^HICP-FR", marketdata.FetchOptions{})
	if err != nil {
		t.Fatal(err)
	}
	origLen := len(s1.Points)
	s1.Symbol = "CORRUPTED"
	s1.Warnings = append(s1.Warnings, "injected")
	s1.Points = append(s1.Points, marketdata.Point{Date: time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC), Close: -1})

	s2, err := c.Load(ctx, "^HICP-FR", marketdata.FetchOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if s2.Symbol == "CORRUPTED" || len(s2.Points) != origLen || len(s2.Warnings) > 0 && s2.Warnings[len(s2.Warnings)-1] == "injected" {
		t.Fatalf("metadata or append mutation corrupted client memo: symbol=%q len=%d warnings=%v", s2.Symbol, len(s2.Points), s2.Warnings)
	}
}

func TestSearchCatalogAndDescribeBundled(t *testing.T) {
	hits := marketdata.SearchCatalog(marketdata.CatalogQuery{Query: "IWDA"})
	if len(hits) == 0 || hits[0].ID != "IE00B4L5Y983" {
		t.Fatalf("SearchCatalog(IWDA) = %+v, want IE00B4L5Y983 first", hits)
	}
	eurBonds := marketdata.SearchCatalog(marketdata.CatalogQuery{AssetClass: "bonds", Currency: "EUR"})
	for _, a := range eurBonds {
		if a.AssetClass != "bonds" || a.Currency != "EUR" {
			t.Fatalf("unexpected filtered asset %+v", a)
		}
	}

	infos := marketdata.DescribeBundled()
	ids := marketdata.BundledIDs()
	if len(infos) != len(ids) {
		t.Fatalf("DescribeBundled len %d != BundledIDs len %d", len(infos), len(ids))
	}
	kinds := map[string]int{}
	for _, info := range infos {
		kinds[info.Kind]++
		if info.ID == "" || info.Kind == "" {
			t.Fatalf("incomplete BundledInfo: %+v", info)
		}
	}
	if kinds["simdata"] == 0 || kinds["refdata"] == 0 || kinds["rate"] == 0 {
		t.Fatalf("unexpected kind distribution: %+v", kinds)
	}
}

func TestPanelSelectDropSplit(t *testing.T) {
	sp, err := marketdata.Bundled("SP500-USD")
	if err != nil {
		t.Fatal(err)
	}
	tr, err := marketdata.Bundled("TREASURY-INT-USD")
	if err != nil {
		t.Fatal(err)
	}
	au, err := marketdata.Bundled("XAUUSD-LBMA")
	if err != nil {
		t.Fatal(err)
	}
	p, err := marketdata.NewPanel(marketdata.Monthly, sp, tr, au)
	if err != nil {
		t.Fatal(err)
	}

	sub, err := p.Select("XAUUSD-LBMA", "SP500-USD")
	if err != nil {
		t.Fatal(err)
	}
	if len(sub.IDs) != 2 || sub.IDs[0] != "XAUUSD-LBMA" || sub.IDs[1] != "SP500-USD" {
		t.Fatalf("Select IDs = %v", sub.IDs)
	}
	if _, err := p.Select("SP500-USD", "SP500-USD"); err == nil {
		t.Fatal("duplicate Select should fail")
	}
	if _, err := p.Select("NOPE"); err == nil {
		t.Fatal("unknown Select should fail")
	}

	dropped, err := p.Drop("TREASURY-INT-USD")
	if err != nil {
		t.Fatal(err)
	}
	if len(dropped.IDs) != 2 || dropped.IDs[0] != "SP500-USD" || dropped.IDs[1] != "XAUUSD-LBMA" {
		t.Fatalf("Drop IDs = %v", dropped.IDs)
	}
	if _, err := p.Drop("SP500-USD", "TREASURY-INT-USD", "XAUUSD-LBMA"); err == nil {
		t.Fatal("dropping every column should fail")
	}
	if _, err := p.Drop("NOPE"); err == nil {
		t.Fatal("unknown Drop should fail")
	}

	cut := time.Date(2010, 12, 31, 0, 0, 0, 0, time.UTC)
	before, after := p.Split(cut)
	if before.Len()+after.Len() != p.Len() {
		t.Fatalf("Split lost periods: %d + %d != %d", before.Len(), after.Len(), p.Len())
	}
	if before.Ends[before.Len()-1].After(cut) || !after.Ends[0].After(cut) {
		t.Fatalf("Split boundary wrong: before last=%s, after first=%s", before.Ends[before.Len()-1], after.Ends[0])
	}
}

func ExampleSearchCatalog() {
	hits := marketdata.SearchCatalog(marketdata.CatalogQuery{Query: "IWDA"})
	fmt.Println(hits[0].ID, hits[0].Currency)
	// Output:
	// IE00B4L5Y983 USD
}

func ExamplePanel_Split() {
	sp, err := marketdata.Bundled("SP500-USD")
	if err != nil {
		panic(err)
	}
	tr, err := marketdata.Bundled("TREASURY-INT-USD")
	if err != nil {
		panic(err)
	}
	p, err := marketdata.NewPanel(marketdata.Monthly, sp, tr)
	if err != nil {
		panic(err)
	}
	train, test := p.Split(time.Date(2015, 12, 31, 0, 0, 0, 0, time.UTC))
	fmt.Println(train.Len() > 0, test.Len() > 0, train.Len()+test.Len() == p.Len())
	// Output:
	// true true true
}

func ExamplePanel_Drop() {
	sp, err := marketdata.Bundled("SP500-USD")
	if err != nil {
		panic(err)
	}
	tr, err := marketdata.Bundled("TREASURY-INT-USD")
	if err != nil {
		panic(err)
	}
	au, err := marketdata.Bundled("XAUUSD-LBMA")
	if err != nil {
		panic(err)
	}
	p, err := marketdata.NewPanel(marketdata.Monthly, sp, tr, au)
	if err != nil {
		panic(err)
	}
	sub, err := p.Drop("TREASURY-INT-USD")
	if err != nil {
		panic(err)
	}
	fmt.Println(sub.IDs)
	// Output:
	// [SP500-USD XAUUSD-LBMA]
}
