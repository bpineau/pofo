package main

import (
	"math"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/bpineau/pofo/pkg/portfolio"
)

func mustQuery(t *testing.T, raw string) url.Values {
	t.Helper()
	q, err := url.ParseQuery(raw)
	if err != nil {
		t.Fatal(err)
	}
	return q
}

func TestViewComposerMount(t *testing.T) {
	vr, err := parseViewQuery(mustQuery(t, "ex=golden-butterfly&p=IWDA:60,IGLN:40"), viewBase(), nil)
	if err != nil {
		t.Fatal(err)
	}
	mount := string(composerMount(vr, 0))
	for _, want := range []string{"composer", "data-caps", "data-fork-0", "golden-butterfly"} {
		if !strings.Contains(mount, want) {
			t.Errorf("mount missing %q", want)
		}
	}
	// On a result page the charts are the content: the /view composer renders
	// collapsed (its chip-bar summary shows, the editor is folded) regardless of
	// the portfolios present. Expanding it is a user gesture.
	if !strings.Contains(mount, "<details class=\"cmp\" id=\"composer\" data-caps") {
		t.Error("mount must carry the composer details element")
	}
	if strings.Contains(mount, "open>") {
		t.Error("the /view composer must render collapsed by default")
	}
	// The blank-boot attributes belong to hubComposerMount alone: /view always
	// hydrates from the URL's portfolios, never from an empty first card.
	for _, unwanted := range []string{"data-boot", "data-globals"} {
		if strings.Contains(mount, unwanted) {
			t.Errorf("/view mount must not carry %q", unwanted)
		}
	}
	// The bundled presets ride the /view mount too, so "add preset" works from
	// a result page without a detour through the hub.
	for _, want := range []string{"data-preset-count", "data-preset-0"} {
		if !strings.Contains(mount, want) {
			t.Errorf("/view mount missing %q", want)
		}
	}
	// The mount rides into the render options for the web app only.
	o := vr.serverOptions(viewBase())
	if o.composer == "" {
		t.Error("serverOptions must carry the composer mount")
	}
}

// TestViewComposerMountEscapesName locks the html/template escaping invariant:
// a portfolio name carrying markup rides the mount as an inert data value, so
// the raw "<script>" can never appear unescaped even though adhocSpec accepts
// the string (it holds no control character or "!" separator).
func TestViewComposerMountEscapesName(t *testing.T) {
	// Encode what adhocSpec needs: the "!name:" delimiter stays literal, the
	// payload is URL-encoded so it survives ParseQuery intact.
	raw := "IWDA:100!name:" + url.QueryEscape(`"><script>alert(1)</script>`)
	vr, err := parseViewQuery(mustQuery(t, "p="+raw), viewBase(), nil)
	if err != nil {
		t.Fatalf("adhocSpec rejected a control-char-free name: %v", err)
	}
	mount := string(composerMount(vr, 0))
	if strings.Contains(mount, "<script>alert") {
		t.Error("portfolio name must be html-escaped in the composer mount")
	}
}

// TestComposerMountUnforkable checks that an example with no locally
// resolvable holding renders read-only, with no Fork affordance.
func TestComposerMountUnforkable(t *testing.T) {
	vr := &viewRequest{
		specs: []*portfolio.Spec{{
			Name:     "opaque",
			Holdings: []portfolio.Holding{{ID: "NOSUCHFUND", RawWeight: 100}},
		}},
		fireHrefs: map[string]string{"opaque": "/firesimulator/e/opaque/"},
	}
	mount := string(composerMount(vr, 0))
	if strings.Contains(mount, "data-fork-0") {
		t.Error("an all-dropped example must not be forkable")
	}
	if !strings.Contains(mount, "not composable") && !strings.Contains(mount, "cannot express") {
		t.Error("an all-dropped example must render a not-composable note")
	}
}

// viewBase is the server-default options the /view parser layers overrides on.
func viewBase() *options {
	return &options{currency: "EUR", benchmark: "^GSPC", rebalance: 90}
}

func TestParseViewQueryExamples(t *testing.T) {
	vr, err := parseViewQuery(mustQuery(t, "ex=golden-butterfly&ex=chimera-three-thirds"), viewBase(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(vr.specs) != 2 {
		t.Fatalf("specs = %d, want 2", len(vr.specs))
	}
	if vr.specs[0].Name != "golden-butterfly" {
		t.Errorf("name = %q", vr.specs[0].Name)
	}
	if len(vr.specs[0].Holdings) == 0 {
		t.Error("no holdings parsed from the embedded file")
	}
}

func TestParseViewQueryAdhoc(t *testing.T) {
	vr, err := parseViewQuery(mustQuery(t,
		"p=NTSG:60,IGLN:20,IBCI:20!rebalance:30!sim:on!name:essai"), viewBase(), nil)
	if err != nil {
		t.Fatal(err)
	}
	s := vr.specs[0]
	if s.Name != "essai" {
		t.Errorf("name = %q, want essai", s.Name)
	}
	if len(s.Holdings) != 3 {
		t.Fatalf("holdings = %d, want 3", len(s.Holdings))
	}
	if s.Holdings[0].ID != "NTSG" || s.Holdings[0].RawWeight != 60 {
		t.Errorf("holding[0] = %+v", s.Holdings[0])
	}
	if s.RebalanceDays != 30 {
		t.Errorf("RebalanceDays = %d, want 30", s.RebalanceDays)
	}
	if !s.Sim {
		t.Error("sim:on not applied")
	}
}

func TestParseViewQueryGlobals(t *testing.T) {
	vr, err := parseViewQuery(mustQuery(t,
		"ex=golden-butterfly&start=2015-07-18&end=2026-06-30&rebalance=180&currency=USD&bench=&sim=off"), viewBase(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if vr.start != time.Date(2015, 7, 18, 0, 0, 0, 0, time.UTC) {
		t.Errorf("start = %v", vr.start)
	}
	if vr.rebalance == nil || *vr.rebalance != 180 {
		t.Error("rebalance override missing")
	}
	if vr.currency == nil || *vr.currency != "USD" {
		t.Errorf("currency = %v", vr.currency)
	}
	if vr.bench == nil || *vr.bench != "" {
		t.Error("bench= (empty) must disable Beta, not keep the default")
	}
	if vr.noSim == nil || !*vr.noSim {
		t.Error("sim=off must set noSim")
	}
	opt := &options{currency: "EUR", benchmark: "^GSPC", rebalance: 90}
	o := vr.serverOptions(opt)
	if o.currency != "USD" || o.benchmark != "" || o.rebalance != 180 || !o.noSim {
		t.Errorf("serverOptions = %+v", o)
	}
	if opt.currency != "EUR" {
		t.Error("serverOptions must not mutate the base options")
	}
}

// The web's global "sim=on" is a POSITIVE control: it must turn the backcast
// on for every portfolio on the page, including a composed p= card that carries
// no "!sim:on" of its own (otherwise a live portfolio never shows its
// reconstructed history). "sim=on" also clears any inherited noSim.
func TestParseViewQuerySimOnEnablesBackcast(t *testing.T) {
	vr, err := parseViewQuery(mustQuery(t, "p=IWDA:60,IGLN:40&ex=golden-butterfly&sim=on"),
		&options{currency: "EUR", rebalance: 90, noSim: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if vr.noSim == nil || *vr.noSim {
		t.Error("sim=on must clear noSim")
	}
	for _, s := range vr.specs {
		if !s.Sim {
			t.Errorf("sim=on must set Sim on every spec, %q has it off", s.Name)
		}
	}
	// Absent the sim param, each spec keeps whatever its own text declared: a
	// composed card with no "!sim:on" stays real-quotes-only.
	plain, err := parseViewQuery(mustQuery(t, "p=IWDA:60,IGLN:40"), viewBase(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if plain.specs[0].Sim {
		t.Error("no sim param must leave a plain p= card real-quotes-only")
	}
}

func TestParseViewQueryErrors(t *testing.T) {
	cases := []struct{ name, raw, wantErr string }{
		{"unknown example", "ex=nope", "unknown example"},
		{"traversal", "ex=../../etc/passwd", "unknown example"},
		{"unknown id", "p=ZZZNOTANID:100", "not in the local catalog"},
		{"quote symbol", "p=^GSPC:100", "not in the local catalog"},
		{"malformed weight", "p=NTSG:abc", "ID or ID:WEIGHT"},
		{"empty id", "p=:50", "ID or ID:WEIGHT"},
		{"nothing left to share", "p=NTSG:100,IGLN", "already reach 100"},
		{"over-written", "p=NTSG:70,IGLN:40,IBCI", "already reach 110"},
		{"too many portfolios", "ex=golden-butterfly&ex=golden-butterfly&ex=golden-butterfly&ex=golden-butterfly&ex=golden-butterfly&ex=golden-butterfly&ex=golden-butterfly", "at most 6"},
		{"too many holdings", "p=" + strings.Repeat("NTSG:1,", 20) + "NTSG:1", "at most 20"},
		{"bad start", "ex=golden-butterfly&start=notadate", "start"},
		{"end before start", "ex=golden-butterfly&start=2020-01-01&end=2019-01-01", "after"},
		{"bad rebalance", "ex=golden-butterfly&rebalance=x", "rebalance"},
		{"bad sim", "ex=golden-butterfly&sim=maybe", "sim"},
		{"newline injection", "p=NTSG:100!rebalance:30%0A50%20BADIDXYZ", "control character"},
		{"carriage return", "p=NTSG:100%0D:1", "control character"},
	}
	for _, c := range cases {
		_, err := parseViewQuery(mustQuery(t, c.raw), viewBase(), nil)
		if err == nil || !strings.Contains(err.Error(), c.wantErr) {
			t.Errorf("%s: err = %v, want containing %q", c.name, err, c.wantErr)
		}
	}
}

func TestParseViewQueryBenchGate(t *testing.T) {
	// An arbitrary symbol must be rejected before it can reach an outbound
	// fetch or poison the shared quote cache.
	if _, err := parseViewQuery(mustQuery(t, "ex=golden-butterfly&bench=ZZZNOPE"), viewBase(), nil); err == nil ||
		!strings.Contains(err.Error(), "not in the local catalog") {
		t.Errorf("bench=ZZZNOPE: err = %v, want a catalog rejection", err)
	}
	// The exact server default (a quote symbol KnownLocal deliberately rejects)
	// is accepted, so the gate never 400s the default.
	vr, err := parseViewQuery(mustQuery(t, "ex=golden-butterfly&bench=^GSPC"), viewBase(), nil)
	if err != nil {
		t.Fatalf("bench=^GSPC (the server default): %v", err)
	}
	if vr.bench == nil || *vr.bench != "^GSPC" {
		t.Errorf("bench = %v, want ^GSPC accepted", vr.bench)
	}
	// A catalog identifier is accepted as a benchmark.
	if _, err := parseViewQuery(mustQuery(t, "ex=golden-butterfly&bench=IWDA"), viewBase(), nil); err != nil {
		t.Errorf("bench=IWDA (catalog): %v", err)
	}
	// Empty explicitly disables Beta.
	vr, err = parseViewQuery(mustQuery(t, "ex=golden-butterfly&bench="), viewBase(), nil)
	if err != nil {
		t.Fatalf("bench= (empty): %v", err)
	}
	if vr.bench == nil || *vr.bench != "" {
		t.Errorf("bench= must disable Beta, got %v", vr.bench)
	}
}

func TestParseViewQueryCurrency(t *testing.T) {
	// Absent: no override, serverOptions keeps the server default.
	vr, err := parseViewQuery(mustQuery(t, "ex=golden-butterfly"), viewBase(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if vr.currency != nil {
		t.Errorf("absent currency = %v, want nil (no override)", vr.currency)
	}
	if o := vr.serverOptions(viewBase()); o.currency != "EUR" {
		t.Errorf("absent currency serverOptions = %q, want the EUR default", o.currency)
	}

	// currency=native (any case) keeps native currencies: a non-nil, empty
	// override, so serverOptions clears the server default.
	for _, raw := range []string{"currency=native", "currency=NATIVE", "currency=Native"} {
		vr, err := parseViewQuery(mustQuery(t, "ex=golden-butterfly&"+raw), viewBase(), nil)
		if err != nil {
			t.Fatalf("%s: %v", raw, err)
		}
		if vr.currency == nil || *vr.currency != "" {
			t.Errorf("%s: currency = %v, want a non-nil empty override", raw, vr.currency)
		}
		if o := vr.serverOptions(viewBase()); o.currency != "" {
			t.Errorf("%s: serverOptions currency = %q, want empty (native)", raw, o.currency)
		}
	}

	// Junk currency is a 400, never bytes reaching an FX fetch URL.
	if _, err := parseViewQuery(mustQuery(t, "ex=golden-butterfly&currency=DROP%20TABLE"), viewBase(), nil); err == nil ||
		!strings.Contains(err.Error(), "invalid currency") {
		t.Errorf("junk currency: err = %v, want a shape rejection", err)
	}
}

func TestViewFireHrefs(t *testing.T) {
	vr, err := parseViewQuery(url.Values{
		"ex": {"golden-butterfly"},
		"p":  {"IWDA:60,IGLN:40!sim:on"},
	}, viewBase(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := vr.fireHrefs["golden-butterfly"]; got != "/firesimulator/e/golden-butterfly/" {
		t.Errorf("example href = %q", got)
	}
	adhoc := vr.specs[1].Name
	want := "/firesimulator/p/" + url.PathEscape("IWDA:60,IGLN:40!sim:on") + "/"
	if got := vr.fireHrefs[adhoc]; got != want {
		t.Errorf("adhoc href = %q, want %q", got, want)
	}
	// The hrefs ride into the render options only for the web app.
	o := vr.serverOptions(&options{})
	if o.fireHref[adhoc] != want {
		t.Errorf("serverOptions fireHref = %q", o.fireHref[adhoc])
	}

	// The page's global sim=on travels into the simulator's spec, so both
	// study the same history; a spec already carrying it is left alone.
	vr, err = parseViewQuery(url.Values{"p": {"DTLA", "IWDA!sim:on"}, "sim": {"on"}}, viewBase(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for name, raw := range map[string]string{vr.specs[0].Name: "DTLA!sim:on", vr.specs[1].Name: "IWDA!sim:on"} {
		if got, want := vr.fireHrefs[name], "/firesimulator/p/"+url.PathEscape(raw)+"/"; got != want {
			t.Errorf("sim=on href for %s = %q, want %q", name, got, want)
		}
	}
}

// An optimized spec draws two columns (written and optimized weights), so
// six of them are twelve columns, past the page cap.
func TestColumnBudgetCountsTheOptimizerColumn(t *testing.T) {
	q := url.Values{}
	for range 3 {
		q.Add("p", "SP500!optimize:min-volatility")
	}
	if _, err := parseViewQuery(q, viewBase(), nil); err != nil {
		t.Fatalf("three optimized specs are six columns: %v", err)
	}
	q.Add("p", "SP500!optimize:min-volatility")
	if _, err := parseViewQuery(q, viewBase(), nil); err == nil || !strings.Contains(err.Error(), "8 columns") {
		t.Errorf("four optimized specs: err %v, want the 8 columns refused", err)
	}
}

func TestParseViewQueryEmpty(t *testing.T) {
	vr, err := parseViewQuery(mustQuery(t, ""), viewBase(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(vr.specs) != 0 {
		t.Error("empty query must yield zero specs (the handler redirects)")
	}
}

func TestParseViewQueryDuplicateNames(t *testing.T) {
	vr, err := parseViewQuery(mustQuery(t, "ex=golden-butterfly&ex=golden-butterfly"), viewBase(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if vr.specs[0].Name == vr.specs[1].Name {
		t.Error("duplicate names must be disambiguated like the CLI does")
	}
}

// The page cap counts COLUMNS, not parameters. A "#meta currencies" list
// expands one portfolio into one fetched, simulated and rendered column per
// currency, and the list has no length of its own: a single 2 kB p= naming
// hundreds of codes used to sail past the six-portfolio guardrail and set the
// server to work on hundreds of full simulations.
func TestParseViewQueryCountsCurrencyColumns(t *testing.T) {
	base := &options{currency: "EUR", rebalance: 90, benchmark: "^GSPC"}

	q := url.Values{"p": {"MSCIWORLD:100!currencies:USD,EUR,GBP,JPY,CHF,CAD,AUD,SEK"}}
	if _, err := parseViewQuery(q, base, nil); err == nil {
		t.Fatal("eight currencies from one p= were accepted past the six-column cap")
	} else if !strings.Contains(err.Error(), "columns") {
		t.Errorf("error = %v, want it to name the column count", err)
	}

	// Under the cap it still parses, and the currencies are carried through.
	q = url.Values{"p": {"MSCIWORLD:100!currencies:USD,EUR,GBP"}}
	vr, err := parseViewQuery(q, base, nil)
	if err != nil {
		t.Fatalf("three currencies rejected: %v", err)
	}
	if got := len(vr.specs[0].Currencies); got != 3 {
		t.Errorf("currencies = %d, want 3", got)
	}

	// The budget is shared across portfolios: four single-currency cards plus
	// a three-currency one is seven columns.
	q = url.Values{"p": {
		"MSCIWORLD:100", "MSCIWORLD:100", "MSCIWORLD:100", "MSCIWORLD:100",
		"MSCIWORLD:100!currencies:USD,EUR,GBP",
	}}
	if _, err := parseViewQuery(q, base, nil); err == nil {
		t.Error("seven columns spread over five p= parameters were accepted")
	}
}

// A weight may be left out: the unweighted holdings share what the written
// ones leave below 100, and a lone unnamed holding names its portfolio.
func TestParseViewQueryOptionalWeights(t *testing.T) {
	cases := []struct {
		raw     string
		name    string
		weights []float64
	}{
		{"p=NTSG", "NTSG", []float64{100}},
		{"p=NTSG:", "NTSG", []float64{100}},
		{"p=NTSG,IGLN", "adhoc-1", []float64{50, 50}},
		{"p=NTSG:60,IGLN,IBCI", "adhoc-1", []float64{60, 20, 20}},
		{"p=NTSG:60,IGLN:,IBCI:", "adhoc-1", []float64{60, 20, 20}},
		{"p=NTSG,IGLN,IBCI!name:trio", "trio", []float64{100.0 / 3, 100.0 / 3, 100.0 / 3}},
		{"p=NTSG:100", "NTSG", []float64{100}},
		{"p=NTSG:40,IGLN:60", "adhoc-1", []float64{40, 60}},
	}
	for _, c := range cases {
		vr, err := parseViewQuery(mustQuery(t, c.raw), viewBase(), nil)
		if err != nil {
			t.Errorf("%s: %v", c.raw, err)
			continue
		}
		s := vr.specs[0]
		if s.Name != c.name {
			t.Errorf("%s: name = %q, want %q", c.raw, s.Name, c.name)
		}
		if len(s.Holdings) != len(c.weights) {
			t.Errorf("%s: %d holdings, want %d", c.raw, len(s.Holdings), len(c.weights))
			continue
		}
		for i, w := range c.weights {
			if got := s.Holdings[i].RawWeight; math.Abs(got-w) > 1e-9 {
				t.Errorf("%s: holding %d weight = %g, want %g", c.raw, i, got, w)
			}
		}
		if len(s.Warnings) != 0 {
			t.Errorf("%s: warnings = %v, want none (the shares must sum to 100 exactly)", c.raw, s.Warnings)
		}
	}
}

func TestParseViewQueryCompositeIDs(t *testing.T) {
	// Valid composite holdings and benchmarks using local catalog / bundled /
	// rate / price-index leaves pass without needing a foreign gate.
	vr, err := parseViewQuery(mustQuery(t, "p=IWDASIM@hedge(EUR):60,SP500-USD@ratio(TREASURY-INT-USD):40&bench=^HICP-FR@plus(3)"), viewBase(), nil)
	if err != nil {
		t.Fatalf("valid composites rejected: %v", err)
	}
	if len(vr.specs) != 1 || len(vr.specs[0].Holdings) != 2 {
		t.Fatalf("unexpected specs: %+v", vr.specs)
	}
	if vr.bench == nil || *vr.bench != "^HICP-FR@plus(3)" {
		t.Errorf("bench = %v, want ^HICP-FR@plus(3)", vr.bench)
	}

	// Malformed or out-of-bounds composites are rejected.
	for _, q := range []string{
		"p=IWDASIM@fee(-1)",
		"p=IWDASIM@hedge(XXX):100",
		"p=IWDASIM@ratio(TLT@fee(0.2))",
		"p=IWDASIM@unknown(1)",
		"p=NTSG&bench=^HICP-FR@plus(99)",
		"p=NTSG&bench=FOREIGNTICKER@fee(0.2)",
	} {
		if _, err := parseViewQuery(mustQuery(t, q), viewBase(), nil); err == nil {
			t.Errorf("query %q accepted, want error", q)
		}
	}

	// Foreign leaf inside a composite is rejected when gate is nil, and
	// tracked in vr.foreign when gate accepts it.
	if _, err := parseViewQuery(mustQuery(t, "p=DGRO@hedge(EUR)"), viewBase(), nil); err == nil {
		t.Error("foreign composite leaf accepted with nil gate")
	}
	gate, _ := testGate(5, 10)
	vr, err = parseViewQuery(mustQuery(t, "p=DGRO@hedge(EUR)"), viewBase(), gate)
	if err != nil {
		t.Fatalf("foreign composite leaf rejected with open gate: %v", err)
	}
	if len(vr.foreign) != 1 || len(vr.foreign[0]) != 1 || vr.foreign[0][0] != "DGRO" {
		t.Errorf("vr.foreign = %v, want [[DGRO]]", vr.foreign)
	}
}
