package portfolio

import (
	"math"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/bpineau/pofo/pkg/marketdata"
)

func TestParseCurrencies(t *testing.T) {
	spec, err := Parse("p", strings.NewReader("#meta currencies:usd,EUR,usd\n100 VOO\n"))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if got, want := spec.Currencies, []string{"USD", "EUR"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Currencies = %v, want %v", got, want)
	}
	if spec.Meta["currencies"] != "usd,EUR,usd" {
		t.Errorf("Meta[currencies] = %q, want verbatim", spec.Meta["currencies"])
	}
}

func TestParseCurrenciesInvalid(t *testing.T) {
	for _, in := range []string{
		"#meta currencies:US\n100 VOO\n",   // too short
		"#meta currencies:USD,\n100 VOO\n", // empty token
		"#meta currencies:US1\n100 VOO\n",  // not alpha
	} {
		if _, err := Parse("p", strings.NewReader(in)); err == nil {
			t.Errorf("Parse(%q): expected error", in)
		}
	}
}

func TestParseCurrenciesOptimizeConflict(t *testing.T) {
	in := "#meta currencies:USD,EUR\n#meta optimize:max-sharpe\n100 VOO\n"
	if _, err := Parse("p", strings.NewReader(in)); err == nil {
		t.Error("Parse: expected error combining currencies and optimize")
	}
}

func TestParseBasic(t *testing.T) {
	in := `
# comment
60   VOO    # Vanguard S&P 500
40	BND  # US bonds
`
	spec, err := Parse("test", strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if len(spec.Holdings) != 2 {
		t.Fatalf("want 2 lines, got %d", len(spec.Holdings))
	}
	h := spec.Holdings[0]
	if h.ID != "VOO" || math.Abs(h.Weight-0.60) > 1e-12 {
		t.Errorf("line 1 misread: %+v", h)
	}
	h = spec.Holdings[1]
	if h.ID != "BND" || math.Abs(h.Weight-0.40) > 1e-12 {
		t.Errorf("line 2 misread: %+v", h)
	}
	if len(spec.Warnings) != 0 {
		t.Errorf("no warning expected, got %v", spec.Warnings)
	}
}

func TestParseInlineComments(t *testing.T) {
	in := `
# Test portfolio
# https://example.invalid/doc

60 VOO # the S&P 500
40 BND# glued to the ticker
`
	spec, err := Parse("t", strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if len(spec.Holdings) != 2 {
		t.Fatalf("want 2 lines, got %d", len(spec.Holdings))
	}
	if h := spec.Holdings[0]; h.ID != "VOO" {
		t.Errorf("comment not stripped: %+v", h)
	}
	if h := spec.Holdings[1]; h.ID != "BND" {
		t.Errorf("glued comment not stripped: %+v", h)
	}
	// Free text after the ticker, without a "#", is now rejected.
	if _, err := Parse("t", strings.NewReader("60 VOO useful note")); err == nil {
		t.Error("expected error for un-commented free text after the ticker")
	}
}

func TestParseDecimalCommaAndPercent(t *testing.T) {
	spec, err := Parse("t", strings.NewReader("33,5% IWDA.AS\n66.5 IE00B4L5Y983 # world"))
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(spec.Holdings[0].RawWeight-33.5) > 1e-12 {
		t.Errorf("decimal comma: %v", spec.Holdings[0].RawWeight)
	}
	if math.Abs(spec.Holdings[1].RawWeight-66.5) > 1e-12 {
		t.Errorf("decimal point: %v", spec.Holdings[1].RawWeight)
	}
}

func TestParseNormalizesWeights(t *testing.T) {
	spec, err := Parse("t", strings.NewReader("50 A\n100 B"))
	if err != nil {
		t.Fatal(err)
	}
	if len(spec.Warnings) != 1 {
		t.Fatalf("normalization warning expected, got %v", spec.Warnings)
	}
	if math.Abs(spec.Holdings[0].Weight-1.0/3) > 1e-12 || math.Abs(spec.Holdings[1].Weight-2.0/3) > 1e-12 {
		t.Errorf("weights not normalized: %+v", spec.Holdings)
	}
}

func TestParseMetaRebalance(t *testing.T) {
	in := `
#meta rebalance:30   # comment tolerated
60 VOO
40 BND
`
	spec, err := Parse("t", strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if spec.RebalanceDays != 30 {
		t.Errorf("RebalanceDays = %d, want 30", spec.RebalanceDays)
	}
	if spec.Meta["rebalance"] != "30" {
		t.Errorf("raw Meta: %+v", spec.Meta)
	}

	// Without a directive: -1 (the caller's default applies).
	spec, err = Parse("t", strings.NewReader("100 VOO"))
	if err != nil {
		t.Fatal(err)
	}
	if spec.RebalanceDays != -1 {
		t.Errorf("RebalanceDays without directive = %d, want -1", spec.RebalanceDays)
	}

	// rebalance:0 = never rebalance (distinct from unspecified).
	spec, err = Parse("t", strings.NewReader("#meta rebalance:0"+"\n"+"100 VOO"))
	if err != nil {
		t.Fatal(err)
	}
	if spec.RebalanceDays != 0 {
		t.Errorf("RebalanceDays = %d, want 0", spec.RebalanceDays)
	}

	// Unknown key: warning, not an error.
	spec, err = Parse("t", strings.NewReader("#meta fancy:yes"+"\n"+"100 VOO"))
	if err != nil {
		t.Fatal(err)
	}
	if len(spec.Warnings) != 1 {
		t.Errorf("warning expected for unknown key: %v", spec.Warnings)
	}

	// "#metadata" is not a directive, just a comment.
	if _, err := Parse("t", strings.NewReader("#metadata blabla"+"\n"+"100 VOO")); err != nil {
		t.Errorf("#metadata must stay a comment: %v", err)
	}

	// Invalid value: explicit error.
	if _, err := Parse("t", strings.NewReader("#meta rebalance:often"+"\n"+"100 VOO")); err == nil {
		t.Error("expected error for a non-numeric value")
	}
}

func TestParseFeesColumnAndEnvelope(t *testing.T) {
	in := `
#meta extra-fees:0,60  # life-insurance envelope
60 VOO 0.03  # 3rd numeric column = TER
40 BND       # no declared fees
`
	spec, err := Parse("t", strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if spec.EnvelopeFees != 0.006 {
		t.Errorf("EnvelopeFees = %v, want 0.006", spec.EnvelopeFees)
	}
	if h := spec.Holdings[0]; math.Abs(h.Fees-0.0003) > 1e-12 {
		t.Errorf("fees column: %+v", h)
	}
	if h := spec.Holdings[1]; h.Fees != -1 {
		t.Errorf("absent fees: %+v", h)
	}
	// Fees out of range: error.
	if _, err := Parse("t", strings.NewReader("60 VOO 25 # note")); err == nil {
		t.Error("expected error for 25 %/year fees")
	}
	// Decimal point (default convention) with a % suffix, plus a comment.
	sp2bis, err := Parse("t", strings.NewReader("100 VOO 0.25% # note"))
	if err != nil || sp2bis.Holdings[0].Fees != 0.0025 {
		t.Errorf("fees 0.25%%: %+v, %v", sp2bis.Holdings, err)
	}
	// Decimal comma and %% suffix accepted in the 3rd column.
	sp2, err := Parse("t", strings.NewReader("100 VOO 0,25%"))
	if err != nil || sp2.Holdings[0].Fees != 0.0025 {
		t.Errorf("fees 0,25%%: %+v, %v", sp2.Holdings, err)
	}
	// A 3rd column that is neither a number nor a "#" comment = error.
	if _, err := Parse("t", strings.NewReader("100 VOO 3a-long-term goal")); err == nil {
		t.Error("expected error for a non-numeric, un-commented 3rd column")
	}
	// Accepted synonym.
	sp, err := Parse("t", strings.NewReader("#meta envelope-fees:1"+"\n"+"100 VOO"))
	if err != nil || sp.EnvelopeFees != 0.01 {
		t.Errorf("envelope-fees: %+v, %v", sp, err)
	}
	// The old French key no longer exists: unknown key = plain warning.
	sp, err = Parse("t", strings.NewReader("#meta frais:1"+"\n"+"100 VOO"))
	if err != nil || sp.EnvelopeFees != -1 || len(sp.Warnings) != 1 {
		t.Errorf("frais must be an unknown key: %+v, %v", sp, err)
	}
}

func TestSimulateEnvelopeFees(t *testing.T) {
	// constSeries quotes every calendar day, so each step spans 1/365.25 of
	// a year: a fee quoted per year accrues that much of itself per step.
	n := 253
	p := &Portfolio{
		Name:         "t",
		EnvelopeFees: 0.036525, // 0.01 %/calendar day
		Assets: []Asset{
			{Symbol: "A", Weight: 1, Series: constSeries("A", 0, n, 100)},
		},
	}
	sim, err := Simulate(p, 0)
	if err != nil {
		t.Fatal(err)
	}
	want := 100 * math.Pow(1-0.0001, float64(n-1))
	got := sim.Values[len(sim.Values)-1]
	if math.Abs(got-want) > 1e-9 {
		t.Errorf("final value with envelope fees: %v, want %v", got, want)
	}
}

// A yearly fee must cost a year of itself per calendar year, whatever the
// quoting cadence: counting sessions instead charged a weekly-quoting book a
// fifth of what its owner pays.
func TestSimulateEnvelopeFeesCadenceInvariant(t *testing.T) {
	daily := &marketdata.Series{Symbol: "A"}
	weekly := &marketdata.Series{Symbol: "A"}
	for i := range 3653 { // ten years of calendar days
		pt := marketdata.Point{Date: day(i), Close: 100}
		daily.Points = append(daily.Points, pt)
		if i%7 == 0 {
			weekly.Points = append(weekly.Points, pt)
		}
	}
	for _, s := range []*marketdata.Series{daily, weekly} {
		p := &Portfolio{Name: "t", EnvelopeFees: 0.01,
			Assets: []Asset{{Symbol: "A", Weight: 1, Series: s}}}
		sim, err := Simulate(p, 0)
		if err != nil {
			t.Fatal(err)
		}
		last := len(sim.Dates) - 1
		years := sim.Dates[last].Sub(sim.Dates[0]).Hours() / 24 / 365.25
		drag := math.Pow(sim.Index[last]/100, 1/years) - 1
		if math.Abs(drag+0.00995) > 1e-4 {
			t.Errorf("%d quotes over %.2f years: drag %.4f %%/yr, want -1 %%/yr compounded",
				len(s.Points), years, drag*100)
		}
	}
}

func TestParseLeverage(t *testing.T) {
	// Without leverage:on, sum > 100 with a weight > 100: error with a hint.
	if _, err := Parse("t", strings.NewReader("150 SPY")); err == nil || !strings.Contains(err.Error(), "leverage:on") {
		t.Errorf("expected error with leverage hint, got: %v", err)
	}
	// With leverage:on: weights kept as written (fractions of capital).
	spec, err := Parse("t", strings.NewReader("#meta leverage:on\n#meta borrow-spread:0.5\n90 SPY\n60 IEF"))
	if err != nil {
		t.Fatal(err)
	}
	if !spec.Leverage || spec.BorrowSpread != 0.005 {
		t.Errorf("leverage meta: %+v", spec)
	}
	if spec.Holdings[0].Weight != 0.90 || spec.Holdings[1].Weight != 0.60 {
		t.Errorf("non-normalized weights expected: %+v", spec.Holdings)
	}
	if len(spec.Warnings) != 1 || !strings.Contains(spec.Warnings[0], "total exposure 150") {
		t.Errorf("exposure warning expected: %v", spec.Warnings)
	}
	// Cap.
	if _, err := Parse("t", strings.NewReader("#meta leverage:on\n400 SPY\n200 IEF")); err == nil {
		t.Error("expected 500 % cap error")
	}
	// Invalid value.
	if _, err := Parse("t", strings.NewReader("#meta leverage:maybe\n100 SPY")); err == nil {
		t.Error("expected invalid leverage error")
	}
}

func TestParseSim(t *testing.T) {
	// "on" sets the flag; the holdings themselves are untouched.
	spec, err := Parse("t", strings.NewReader("#meta sim:on\n60 NTSG\n40 XAUUSDSIM"))
	if err != nil {
		t.Fatal(err)
	}
	if !spec.Sim {
		t.Errorf("sim:on must set Spec.Sim, got %+v", spec)
	}
	if spec.Holdings[0].ID != "NTSG" || spec.Holdings[1].ID != "XAUUSDSIM" {
		t.Errorf("identifiers must be kept verbatim: %+v", spec.Holdings)
	}
	// Anything other than "on" (including "off") leaves Sim false, like the
	// leverage meta.
	for _, val := range []string{"off", "yes", "true", "1"} {
		sp, err := Parse("t", strings.NewReader("#meta sim:"+val+"\n100 VOO"))
		if err != nil {
			t.Fatalf("sim:%s should parse, got %v", val, err)
		}
		if sp.Sim {
			t.Errorf("sim:%s must leave Sim false", val)
		}
	}
}

func TestSimFetchID(t *testing.T) {
	cases := []struct {
		id   string
		sim  bool
		want string
	}{
		{"NTSG", false, "NTSG"},          // no meta: verbatim
		{"NTSG", true, "NTSGSIM"},        // meta: suffix appended
		{"XAUUSDSIM", true, "XAUUSDSIM"}, // already SIM: never double-suffixed
		{"NTSGSIM", true, "NTSGSIM"},     // idem, upper-case suffix
	}
	for _, c := range cases {
		if got := SimFetchID(c.id, c.sim); got != c.want {
			t.Errorf("SimFetchID(%q, %v) = %q, want %q", c.id, c.sim, got, c.want)
		}
	}
}

func TestSimulateLeverage(t *testing.T) {
	n := 253
	flat := constSeries("A", 0, n, 100)
	rate := &marketdata.Series{Symbol: "^IRX"}
	for i := range n {
		rate.Points = append(rate.Points, marketdata.Point{Date: day(i), Close: 3.6525}) // 0.01 %/calendar day
	}
	// 150 % of a flat asset, financed at 3.6525 % + 3.6525 % spread: the debt
	// of 50 compounds at 0.02 %/day, eroding the NAV by as much.
	p := &Portfolio{
		Name: "t", Leverage: true, BorrowSpread: 0.036525, Cash: rate,
		Assets: []Asset{{Symbol: "A", Weight: 1.5, Series: flat}},
	}
	sim, err := Simulate(p, 0)
	if err != nil {
		t.Fatal(err)
	}
	wantDebt := 50 * math.Pow(1.0002, float64(n-1))
	want := 150 - wantDebt
	got := sim.Values[len(sim.Values)-1]
	if math.Abs(got-want) > 1e-9 {
		t.Errorf("NAV with financing: %v, want %v", got, want)
	}
	// Amplification without fees: asset +1 %/day at 1.5x leverage, zero rate.
	up := &marketdata.Series{Symbol: "B"}
	v := 100.0
	for i := range 50 {
		up.Points = append(up.Points, marketdata.Point{Date: day(i), Close: v})
		v *= 1.01
	}
	p2 := &Portfolio{Name: "t", Leverage: true, Assets: []Asset{{Symbol: "B", Weight: 1.5, Series: up}}}
	sim2, err := Simulate(p2, 0)
	if err != nil {
		t.Fatal(err)
	}
	want2 := 150*math.Pow(1.01, 49) - 50
	if got2 := sim2.Values[len(sim2.Values)-1]; math.Abs(got2-want2) > 1e-9 {
		t.Errorf("amplification: %v, want %v", got2, want2)
	}
	// Ruin: 3x leverage on a collapsing asset.
	down := &marketdata.Series{Symbol: "C"}
	v = 100.0
	for i := range 60 {
		down.Points = append(down.Points, marketdata.Point{Date: day(i), Close: v})
		v *= 0.95
	}
	p3 := &Portfolio{Name: "t", Leverage: true, Assets: []Asset{{Symbol: "C", Weight: 3, Series: down}}}
	sim3, err := Simulate(p3, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !sim3.Ruined {
		t.Error("ruin should have been detected")
	}
	if len(sim3.Values) >= 60 {
		t.Error("the series should have been truncated")
	}
}

// A levered wipeout ends the series ON the observation that crossed zero,
// at a total loss, never on the surviving point before it (which would
// report the pre-loss gain as the investment's return).
func TestSimulateWipeoutKeepsTheLoss(t *testing.T) {
	dates := []time.Time{
		time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2021, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2022, 1, 1, 0, 0, 0, 0, time.UTC),
	}
	s, err := marketdata.NewSeries("T", dates, []float64{100, 110, 44})
	if err != nil {
		t.Fatal(err)
	}
	sim, err := Simulate(&Portfolio{Leverage: true, Assets: []Asset{{ID: "T", Symbol: "T", Weight: 2, Series: s}}}, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !sim.Ruined || len(sim.Dates) != 3 || !sim.Dates[2].Equal(dates[2]) {
		t.Fatalf("ruined=%v dates=%v, want the wipeout on %v", sim.Ruined, sim.Dates, dates[2])
	}
	if sim.Values[2] != 0 || sim.Index[2] != 0 {
		t.Errorf("terminal value %v index %v, want 0", sim.Values[2], sim.Index[2])
	}
	if c := sim.Contributions[0][2]; math.Abs(c+1) > 1e-12 {
		t.Errorf("wipeout contribution %v, want -1 (limited liability)", c)
	}
}

func TestSingle(t *testing.T) {
	spec := Single(" NTSG ")
	if spec.Name != "NTSG" || len(spec.Holdings) != 1 {
		t.Fatalf("spec: %+v", spec)
	}
	h := spec.Holdings[0]
	if h.ID != "NTSG" || h.Weight != 1 || h.RawWeight != 100 {
		t.Errorf("holding: %+v", h)
	}
}

func TestParseErrors(t *testing.T) {
	for _, in := range []string{
		"", // empty
		"# only comments",
		"VOO",     // no weight
		"abc VOO", // non-numeric weight
		"0 VOO",   // zero weight
		"150 VOO", // weight > 100
		"60",      // no identifier
	} {
		if _, err := Parse("t", strings.NewReader(in)); err == nil {
			t.Errorf("expected error for %q", in)
		}
	}
}
