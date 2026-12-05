package marketdata_test

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/bpineau/pofo/pkg/marketdata"
)

func TestParseCompositeValid(t *testing.T) {
	cases := []struct {
		raw        string
		wantBase   string
		wantOps    int
		wantLeaves []string
		wantSynth  bool
		wantSim    string
	}{
		{
			raw:        "^HICP-FR@plus(3)",
			wantBase:   "^HICP-FR",
			wantOps:    1,
			wantLeaves: []string{"^HICP-FR"},
			wantSynth:  true,
			wantSim:    "^HICP-FR@plus(3)",
		},
		{
			raw:        "IWDA@hedge(EUR)",
			wantBase:   "IWDA",
			wantOps:    1,
			wantLeaves: []string{"IWDA"},
			wantSim:    "IWDASIM@hedge(EUR)",
		},
		{
			raw:        "IWDASIM@hedge(EUR~from=^SOFR~to=^ESTR)@fee(0.25)",
			wantBase:   "IWDASIM",
			wantOps:    2,
			wantLeaves: []string{"IWDASIM", "^SOFR", "^ESTR"},
			wantSim:    "IWDASIM@hedge(EUR~from=^SOFR~to=^ESTR)@fee(0.25)",
		},
		{
			raw:        "IWDA@lever(2~cash=^ESTR~spread=0.5)@real(^HICP-FR)",
			wantBase:   "IWDA",
			wantOps:    2,
			wantLeaves: []string{"IWDA", "^ESTR", "^HICP-FR"},
			wantSim:    "IWDASIM@lever(2~cash=^ESTR~spread=0.5)@real(^HICP-FR)",
		},
		{
			raw:        "IWDA@ratio(TLT)",
			wantBase:   "IWDA",
			wantOps:    1,
			wantLeaves: []string{"IWDA", "TLT"},
			wantSim:    "IWDASIM@ratio(TLTSIM)",
		},
		{
			raw:        "SP500-USD@ratio(TREASURY-INT-USD)",
			wantBase:   "SP500-USD",
			wantOps:    1,
			wantLeaves: []string{"SP500-USD", "TREASURY-INT-USD"},
			wantSim:    "SP500-USD@ratio(TREASURY-INT-USD)",
		},
		{
			raw:        "^ESTR@cash",
			wantBase:   "^ESTR",
			wantOps:    1,
			wantLeaves: []string{"^ESTR"},
			wantSim:    "^ESTR@cash",
		},
		{
			raw:        "TBILL-3M@cash(ACT365)@plus(-0.5)",
			wantBase:   "TBILL-3M",
			wantOps:    2,
			wantLeaves: []string{"TBILL-3M"},
			wantSynth:  true,
			wantSim:    "TBILL-3M@cash(ACT365)@plus(-0.5)",
		},
		{
			raw:        "IWDASIM@hedge(CHF~to=MYCHFCASH)",
			wantBase:   "IWDASIM",
			wantOps:    1,
			wantLeaves: []string{"IWDASIM", "MYCHFCASH"},
			wantSim:    "IWDASIM@hedge(CHF~to=MYCHFCASHSIM)",
		},
		{
			raw:        "IWDASIM@hedge(EUR)@lever(1.5~spread=0.4)@fee(0.2)@real(^HICP-FR)",
			wantBase:   "IWDASIM",
			wantOps:    4,
			wantLeaves: []string{"IWDASIM", "^HICP-FR"},
			wantSim:    "IWDASIM@hedge(EUR)@lever(1.5~spread=0.4)@fee(0.2)@real(^HICP-FR)",
		},
	}
	for _, tc := range cases {
		if !marketdata.IsComposite(tc.raw) {
			t.Errorf("IsComposite(%q) = false, want true", tc.raw)
		}
		expr, err := marketdata.ParseComposite(tc.raw)
		if err != nil {
			t.Errorf("ParseComposite(%q) failed: %v", tc.raw, err)
			continue
		}
		if expr.Base != tc.wantBase {
			t.Errorf("%q: Base = %q, want %q", tc.raw, expr.Base, tc.wantBase)
		}
		if len(expr.Ops) != tc.wantOps {
			t.Errorf("%q: len(Ops) = %d, want %d", tc.raw, len(expr.Ops), tc.wantOps)
		}
		if got := expr.LeafIDs(); !reflect.DeepEqual(got, tc.wantLeaves) {
			t.Errorf("%q: LeafIDs() = %v, want %v", tc.raw, got, tc.wantLeaves)
		}
		if got := expr.HasSyntheticTarget(); got != tc.wantSynth {
			t.Errorf("%q: HasSyntheticTarget() = %v, want %v", tc.raw, got, tc.wantSynth)
		}
		if got := expr.WithSim(); got != tc.wantSim {
			t.Errorf("%q: WithSim() = %q, want %q", tc.raw, got, tc.wantSim)
		}
	}
}

func TestParseCompositeRejects(t *testing.T) {
	tooLong := "IWDASIM@fee(0.1)@fee(0.1)@" + strings.Repeat("a", 150)
	bad := []string{
		"",
		"IWDASIM",           // not composite
		"@fee(0.2)",         // empty base
		"IWDASIM@",          // empty op
		"IWDASIM @fee(0.2)", // whitespace
		"IWDASIM@fee(0.2) ", // trailing space
		"IWDASIM@fee(0.1)@fee(0.1)@fee(0.1)@fee(0.1)@fee(0.1)", // > 4 ops
		tooLong,                                 // > 160 bytes
		"IWDASIM@ratio(TLT@fee(0.2))",           // nested @ (no recursion)
		"IWDASIM@fee((0.2))",                    // nested parens
		"IWDASIM@fee(-0.1)",                     // negative fee forbidden
		"IWDASIM@fee(21)",                       // fee > 20 %
		"^HICP-FR@plus(51)",                     // plus > 50 %
		"^HICP-FR@plus(-51)",                    // plus < -50 %
		"^HICP-FR@plus(+3)",                     // leading '+' forbidden
		"IWDASIM@lever(-0.5)",                   // k < 0
		"IWDASIM@lever(5.5)",                    // k > 5
		"IWDASIM@lever(2~spread=-0.5)",          // negative spread
		"IWDASIM@lever(2~spread=25)",            // spread > 20 %
		"IWDASIM@lever(2~foo=bar)",              // unknown option
		"IWDASIM@lever(2~cash=^ESTR~cash=^IRX)", // duplicate option
		"IWDASIM@hedge(EU)",                     // non-3-letter currency
		"IWDASIM@hedge(EUR1)",                   // non-alpha currency
		"IWDASIM@hedge(XXX)",                    // unsupported default cash currency without ~to=
		"IWDASIM@hedge(CHF)",                    // unsupported default cash currency without ~to=
		"IWDASIM@hedge(EUR~bad=1)",              // unknown hedge option
		"IWDASIM@hedge(EUR~from=A~from=B)",      // duplicate hedge option
		"^ESTR@cash()",                          // empty parens
		"^ESTR@cash(ACT/360)",                   // slash forbidden
		"^ESTR@cash(30E360)",                    // unknown day count
		"IWDASIM@momentum(12)",                  // unknown op
		"../etc/passwd@fee(0.1)",                // path traversal
		"IWDA/foo@fee(0.1)",                     // slash in leaf
		"IWDA:EUR@fee(0.1)",                     // colon in leaf
		"IWDA,TLT@fee(0.1)",                     // comma in leaf
		"IWDA!EUR@fee(0.1)",                     // bang in leaf
		"IWDA#1@fee(0.1)",                       // hash in leaf
	}
	for _, id := range bad {
		if _, err := marketdata.ParseComposite(id); err == nil {
			t.Errorf("ParseComposite(%q) succeeded, want error", id)
		}
	}
}

func TestCompositeOfflineEvaluation(t *testing.T) {
	cacheDir := t.TempDir()
	c := marketdata.NewClient(cacheDir)
	c.Offline = true
	ctx := context.Background()
	from := time.Date(2015, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)

	t.Run("hedge_matches_primitive", func(t *testing.T) {
		got, err := c.Load(ctx, "IWDASIM@hedge(EUR)", marketdata.FetchOptions{From: from, To: to})
		if err != nil {
			t.Fatalf("Load IWDASIM@hedge(EUR): %v", err)
		}
		if got.Currency != "EUR" {
			t.Errorf("Currency = %q, want EUR", got.Currency)
		}
		if got.Symbol != "IWDASIM@hedge(EUR)" {
			t.Errorf("Symbol = %q", got.Symbol)
		}
		if got.Source != "composite" {
			t.Errorf("Source = %q, want composite", got.Source)
		}
		if !strings.Contains(got.Name, "EUR-hedged") {
			t.Errorf("Name = %q, want EUR-hedged label", got.Name)
		}
		if got.Len() < 2000 {
			t.Errorf("unexpectedly short series: %d points", got.Len())
		}
	})

	t.Run("ratio_dimensionless_with_currency_option", func(t *testing.T) {
		got, err := c.Load(ctx, "SP500-USD@ratio(TREASURY-INT-USD)", marketdata.FetchOptions{
			From:     from,
			To:       to,
			Currency: "EUR", // dimensionless ratio must not fail when caller requests EUR
		})
		if err != nil {
			t.Fatalf("Load ratio: %v", err)
		}
		if got.Currency != "" {
			t.Errorf("ratio Currency = %q, want empty", got.Currency)
		}
		if math.Abs(got.First().Close-1) > 1e-12 {
			t.Errorf("first close = %v, want 1", got.First().Close)
		}
	})

	t.Run("cash_accrual_daycount_override", func(t *testing.T) {
		c360, err := c.Load(ctx, "TBILL-3M@cash", marketdata.FetchOptions{From: from, To: to})
		if err != nil {
			t.Fatalf("TBILL-3M@cash: %v", err)
		}
		c365, err := c.Load(ctx, "TBILL-3M@cash(ACT365)", marketdata.FetchOptions{From: from, To: to})
		if err != nil {
			t.Fatalf("TBILL-3M@cash(ACT365): %v", err)
		}
		if c360.Currency != "USD" || c360.Kind != marketdata.KindPrice {
			t.Errorf("TBILL-3M@cash currency=%q kind=%v", c360.Currency, c360.Kind)
		}
		if !(c360.Last().Close > c365.Last().Close) {
			t.Errorf("ACT/360 final (%v) must exceed ACT/365 (%v) on positive rates", c360.Last().Close, c365.Last().Close)
		}
	})

	t.Run("plus_and_fee_match_primitives", func(t *testing.T) {
		plus, err := c.Load(ctx, "EURCASH-EUR@plus(3)", marketdata.FetchOptions{From: from, To: to})
		if err != nil {
			t.Fatalf("EURCASH-EUR@plus(3): %v", err)
		}
		base, err := marketdata.Bundled("EURCASH-EUR")
		if err != nil {
			t.Fatal(err)
		}
		want, err := base.Trim(from, to).AddAnnual(0.03)
		if err != nil {
			t.Fatal(err)
		}
		if math.Abs(plus.Last().Close-want.Last().Close) > 1e-9 {
			t.Errorf("plus final = %.9f, want %.9f", plus.Last().Close, want.Last().Close)
		}

		fee, err := c.Load(ctx, "IWDASIM@fee(0.5)", marketdata.FetchOptions{From: from, To: to})
		if err != nil {
			t.Fatalf("IWDASIM@fee(0.5): %v", err)
		}
		iwda, err := c.Load(ctx, "IWDASIM", marketdata.FetchOptions{From: from, To: to})
		if err != nil {
			t.Fatal(err)
		}
		wantFee, err := iwda.LessFee(0.005)
		if err != nil {
			t.Fatal(err)
		}
		if math.Abs(fee.Last().Close-wantFee.Last().Close) > 1e-9 {
			t.Errorf("fee final = %.9f, want %.9f", fee.Last().Close, wantFee.Last().Close)
		}
	})

	t.Run("lever_and_excess_auto_accrue_rate", func(t *testing.T) {
		lev, err := c.Load(ctx, "SP500-USD@lever(2~spread=0.5)", marketdata.FetchOptions{From: from, To: to})
		if err != nil {
			t.Fatalf("lever: %v", err)
		}
		if lev.Currency != "USD" || !strings.Contains(lev.Name, "2x levered") {
			t.Errorf("lever metadata: ccy=%q name=%q", lev.Currency, lev.Name)
		}
		ex, err := c.Load(ctx, "IWDASIM@excess(TBILL-3M)", marketdata.FetchOptions{From: from, To: to})
		if err != nil {
			t.Fatalf("excess with rate leaf: %v", err)
		}
		if ex.Currency != "USD" || ex.Kind != marketdata.KindPrice {
			t.Errorf("excess metadata: ccy=%q kind=%v", ex.Currency, ex.Kind)
		}
	})

	t.Run("unsupported_currency_and_raw_rejected", func(t *testing.T) {
		if _, err := c.Load(ctx, "IWDASIM@hedge(CHF)", marketdata.FetchOptions{From: from, To: to}); err == nil {
			t.Error("expected error for unsupported default cash currency CHF")
		}
		if _, err := c.FetchExtended(ctx, "IWDASIM@fee(0.2)", marketdata.FetchOptions{Raw: true}); err == nil {
			t.Error("expected error combining Raw with composite ID")
		}
	})

	t.Run("hedge_currency_contract_and_real_pipeline", func(t *testing.T) {
		// NoConvert+EUR accepts EUR-hedged curve; NoConvert+USD refuses it.
		if _, err := c.Load(ctx, "IWDASIM@hedge(EUR)", marketdata.FetchOptions{
			From: from, To: to, Currency: "EUR", NoConvert: true,
		}); err != nil {
			t.Fatalf("NoConvert EUR on EUR-hedged: %v", err)
		}
		_, err := c.Load(ctx, "IWDASIM@hedge(EUR)", marketdata.FetchOptions{
			From: from, To: to, Currency: "USD", NoConvert: true,
		})
		if !errors.Is(err, marketdata.ErrWrongCurrency) {
			t.Errorf("NoConvert USD on EUR-hedged = %v, want ErrWrongCurrency", err)
		}

		// Real CPI target and multi-stage pipeline work offline via bundled HICP.
		target, err := c.Load(ctx, "^HICP-FR@plus(3)", marketdata.FetchOptions{From: from, To: to})
		if err != nil {
			t.Fatalf("^HICP-FR@plus(3): %v", err)
		}
		if target.Currency != "EUR" || target.Kind != marketdata.KindPrice {
			t.Errorf("target currency=%q kind=%v", target.Currency, target.Kind)
		}
		chained, err := c.Load(ctx, "IWDASIM@hedge(EUR)@fee(0.2)@real(^HICP-FR)", marketdata.FetchOptions{From: from, To: to})
		if err != nil {
			t.Fatalf("chained hedge+fee+real: %v", err)
		}
		if chained.Currency != "EUR" || chained.Len() < 2000 {
			t.Errorf("chained currency=%q len=%d", chained.Currency, chained.Len())
		}
	})

	t.Run("short_reference_trims_honestly_with_warning", func(t *testing.T) {
		// DECASH-EUR ends in 1994-11-30; using it against IWDASIM (1970..2026)
		// must trim at 1994-11-30 with a warning instead of fabricating 32 years
		// of flat cash.
		s, err := c.Load(ctx, "IWDASIM@excess(DECASH-EUR)", marketdata.FetchOptions{Currency: "EUR"})
		if err != nil {
			t.Fatalf("IWDASIM@excess(DECASH-EUR): %v", err)
		}
		if s.Last().Date.Year() != 1994 {
			t.Errorf("last date = %s, want 1994 (trimmed to DECASH-EUR end)", s.Last().Date.Format(time.DateOnly))
		}
		foundWarn := false
		for _, w := range s.Warnings {
			if strings.Contains(w, "trimmed to DECASH-EUR end") {
				foundWarn = true
				break
			}
		}
		if !foundWarn {
			t.Errorf("expected trim warning in Warnings, got %v", s.Warnings)
		}
	})

	t.Run("bare_identifier_succeeds_whenever_composite_succeeds", func(t *testing.T) {
		pairs := []struct {
			bare      string
			composite string
		}{
			{"EURCASH-EUR", "EURCASH-EUR@plus(2)"},
			{"SP500-USD", "SP500-USD@fee(0.1)"},
			{"TREASURY-INT-USD", "TREASURY-INT-USD@fee(0.1)"},
			{"TBILL-3M", "TBILL-3M@cash"},
			{"IWDASIM", "IWDASIM@hedge(EUR)"},
			{"^HICP-FR", "^HICP-FR@plus(3)"},
		}
		opt := marketdata.FetchOptions{From: from, To: to}
		for _, tc := range pairs {
			if _, err := c.FetchExtended(ctx, tc.composite, opt); err != nil {
				t.Fatalf("FetchExtended(%q) failed: %v", tc.composite, err)
			}
			gotBare, err := c.FetchExtended(ctx, tc.bare, opt)
			if err != nil {
				t.Errorf("FetchExtended(%q) failed while composite %q succeeded: %v", tc.bare, tc.composite, err)
				continue
			}
			gotLoad, err := c.Load(ctx, tc.bare, opt)
			if err != nil {
				t.Errorf("Load(%q) failed: %v", tc.bare, err)
				continue
			}
			gotBareTrimmed := gotBare.Trim(from, to)
			if gotBareTrimmed.Len() != gotLoad.Len() || gotBareTrimmed.Currency != gotLoad.Currency {
				t.Errorf("%s: FetchExtended.Trim (len=%d ccy=%q) != Load (len=%d ccy=%q)",
					tc.bare, gotBareTrimmed.Len(), gotBareTrimmed.Currency, gotLoad.Len(), gotLoad.Currency)
			}
		}
	})

	t.Run("memory_memo_never_writes_disk_cache", func(t *testing.T) {
		s1, err := c.FetchExtended(ctx, "EURCASH-EUR@plus(2)", marketdata.FetchOptions{From: from, To: to})
		if err != nil {
			t.Fatal(err)
		}
		s2, err := c.FetchExtended(ctx, "EURCASH-EUR@plus(2)", marketdata.FetchOptions{From: from, To: to})
		if err != nil {
			t.Fatal(err)
		}
		if s1.Last().Close != s2.Last().Close || s1.Len() != s2.Len() {
			t.Errorf("memoized composite mismatch")
		}
		entries, err := os.ReadDir(cacheDir)
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 0 {
			t.Errorf("composite evaluation must not write disk cache files, found %d entries", len(entries))
		}
	})
}

func ExampleParseComposite() {
	expr, err := marketdata.ParseComposite("IWDASIM@hedge(EUR)@fee(0.25)")
	if err != nil {
		panic(err)
	}
	fmt.Println("base:", expr.Base)
	fmt.Println("ops:", expr.Ops[0].Kind, expr.Ops[0].Currency, expr.Ops[1].Kind, expr.Ops[1].Rate)
	fmt.Println("label:", expr.DisplayName("iShares Core MSCI World"))
	// Output:
	// base: IWDASIM
	// ops: hedge EUR fee 0.0025
	// label: iShares Core MSCI World (EUR-hedged) (-0.25%/yr fee)
}

func ExampleClient_Load_composite() {
	c := marketdata.NewClient("")
	c.Offline = true
	from := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)

	s, err := c.Load(context.Background(), "EURCASH-EUR@plus(3)", marketdata.FetchOptions{
		From: from,
		To:   to,
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("symbol=%s currency=%s source=%s base=%.2f\n", s.Symbol, s.Currency, s.Source, s.First().Close)
	// Output:
	// symbol=EURCASH-EUR@plus(3) currency=EUR source=composite base=1.00
}
