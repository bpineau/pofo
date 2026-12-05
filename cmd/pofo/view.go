// /view URL parsing: translating a shareable query string into portfolio
// specs plus overrides for the server's default options. Each parsed
// portfolio section also carries a Simulate link to its FIRE mount
// (/firesimulator/e/<name>/ for an example, /firesimulator/p/<spec>/ for a p= spec).
//
// Under -serve the live composer (composer.go) is a front end that edits
// exactly this grammar in-page, keeping the URL equal to the edited state.
//
// What a p= holding identifier may be: any identifier the bundled catalog
// resolves offline (an id, an ISIN, an alias or an embedded fund ticker, with
// the optional SIM suffix), always; a composite series identifier
// (<leaf>@<op>..., see marketdata.ParseComposite) whose every leaf passes the
// same gate (catalog, bundled refdata/rate/CPI, or budgeted foreign leaf);
// plus, when the server was started with a foreign-identifier budget
// (-serve-foreign-per-hour, 10 by default, 0 = off), a well-formed ISIN or
// exchange ticker outside the catalog, fetched from the usual sources within
// an hourly per-client and per-process allowance. The gate and the budgets
// live in foreign.go. A well-formed identifier no source quotes gets its own
// answer rather than a generic failure: /view then reports 404 and names it
// (renderStatus in serve.go), while an upstream outage on a real identifier
// stays a 500.
package main

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/bpineau/pofo/examples/portfolios"
	"github.com/bpineau/pofo/pkg/marketdata"
	"github.com/bpineau/pofo/pkg/portfolio"
)

// /view guardrails: the composer is meant for humans on a small server.
// maxViewPortfolios bounds the COLUMNS the page renders (see columnBudget),
// which is not the same as the number of ex= and p= parameters.
const (
	maxViewPortfolios = 6
	maxViewHoldings   = 20
	maxViewSpecLen    = 2000
)

// viewRequest is a parsed /view query: the portfolios to compare and the
// global overrides to layer on the server's default options.
type viewRequest struct {
	specs      []*portfolio.Spec
	foreign    [][]string // foreign holdings per portfolio, checked under the render slot
	start, end time.Time
	rebalance  *int
	currency   *string // nil = no override; non-nil, "" = keep native currencies
	bench      *string
	noSim      *bool
	// fireHrefs maps each spec's (deduplicated) name to its FIRE simulator
	// link: /firesimulator/e/<name>/ for an embedded example,
	// /firesimulator/p/<escaped spec>/ for an ad-hoc p= portfolio. Only the
	// web report consumes it.
	fireHrefs map[string]string
}

// serverOptions returns a copy of the server defaults with this request's
// overrides applied, ready for renderComparison.
func (vr *viewRequest) serverOptions(base *options) *options {
	o := *base
	o.cli, o.out, o.noOpen = false, "", true
	o.web = true // warm skin + site nav in the rendered report
	if !vr.start.IsZero() {
		o.start = vr.start
	}
	if !vr.end.IsZero() {
		o.end = vr.end
	}
	if vr.rebalance != nil {
		o.rebalance = *vr.rebalance
	}
	if vr.currency != nil {
		o.currency = *vr.currency
	}
	if vr.bench != nil {
		o.benchmark = *vr.bench
	}
	if vr.noSim != nil {
		o.noSim = *vr.noSim
	}
	o.fireHref = vr.fireHrefs
	o.composer = composerMount(vr, base.foreignPerHour)
	return &o
}

// parseViewQuery translates a /view query into a viewRequest. Portfolio
// parsing is delegated to pkg/portfolio by rebuilding the file text form,
// so the URL grammar can never drift from the file grammar. The gate carries
// the request's authority over identifiers the bundled catalog does not know
// (foreign.go); nil accepts none of them. Each parsed
// portfolio also gets a FIRE simulator link recorded in fireHrefs, keyed by
// its final (deduplicated) name: /firesimulator/e/<name>/ for an embedded
// example, /firesimulator/p/<escaped spec>/ for an ad-hoc p= portfolio. The rendered /view
// report surfaces these as per-section "Simulate" links.
func parseViewQuery(q url.Values, base *options, gate *foreignGate) (*viewRequest, error) {
	vr := &viewRequest{fireHrefs: map[string]string{}}
	exs, ps := q["ex"], q["p"]
	if len(exs)+len(ps) > maxViewPortfolios {
		return nil, fmt.Errorf("at most %d portfolios per page", maxViewPortfolios)
	}
	known := knownExamples()
	nameCount := map[string]int{}
	add := func(spec *portfolio.Spec) {
		nameCount[spec.Name]++
		if n := nameCount[spec.Name]; n > 1 {
			spec.Name = fmt.Sprintf("%s (%d)", spec.Name, n)
		}
		vr.specs = append(vr.specs, spec)
	}
	for _, name := range exs {
		if _, ok := known[name]; !ok {
			return nil, fmt.Errorf("unknown example %q", name)
		}
		raw, err := portfolios.FS.ReadFile(name + ".txt")
		if err != nil {
			return nil, fmt.Errorf("unknown example %q", name)
		}
		spec, err := portfolio.Parse(name, strings.NewReader(string(raw)))
		if err != nil {
			return nil, fmt.Errorf("example %s: %w", name, err)
		}
		add(spec)
		vr.fireHrefs[spec.Name] = fireBase + "/e/" + name + "/"
	}
	for i, raw := range ps {
		spec, foreign, err := parseAdhocSpec(raw, i+1, gate)
		if err != nil {
			return nil, err
		}
		add(spec)
		if len(foreign) > 0 {
			vr.foreign = append(vr.foreign, foreign)
		}
		// The page's global sim=on is the report's reading of every column:
		// the linked simulator must study the same history, so the toggle
		// travels into the spec it is mounted on.
		if q.Get("sim") == "on" && !strings.Contains(strings.ToLower(raw), "!sim:on") {
			raw += "!sim:on"
		}
		vr.fireHrefs[spec.Name] = fireBase + "/p/" + url.PathEscape(raw) + "/"
	}
	if err := columnBudget(vr.specs); err != nil {
		return nil, err
	}
	if err := parseViewGlobals(q, vr, base); err != nil {
		return nil, err
	}
	return vr, nil
}

// columnBudget enforces the page cap on the COLUMNS a request expands into,
// not on the ex= and p= parameters it is written with. One "currencies" meta
// turns a single portfolio into one fetched, simulated and fully rendered
// column per currency, and that list is unbounded: a lone 2 kB p= can name
// several hundred codes, so counting parameters let a page past its own limit
// by two orders of magnitude. The count is what the report will draw, and an
// "optimize" spec draws two columns, its written weights beside the
// optimizer's (compare.Compute).
func columnBudget(specs []*portfolio.Spec) error {
	cols := 0
	for _, s := range specs {
		n := max(len(s.Currencies), 1)
		if s.Optimize != nil {
			n *= 2
		}
		cols += n
	}
	if cols > maxViewPortfolios {
		return fmt.Errorf("at most %d portfolios per page; this one asks for %d columns (a \"currencies\" list counts once per currency, an optimizer twice)",
			maxViewPortfolios, cols)
	}
	return nil
}

// parseAdhocSpec parses one p= value: "ID[:WEIGHT],ID[:WEIGHT][!meta:value]...".
// The '!' meta delimiter keeps a shareable link hand-typable (a raw ';'
// is invalid in a Go query string). It rebuilds the portfolio file text
// and feeds portfolio.Parse. Control characters (notably a URL-decoded
// newline) are rejected up front: since the rebuilt text is line-based, a
// smuggled newline would inject an extra holding line that bypasses both
// the identifier gate and the holdings-count limit below.
//
// A weight may be left out ("SP500", or "SP500:" as the composer writes a
// blank field): the holdings without one share equally what the written
// weights leave below 100, so "SP500" alone is 100 %, "SP500,DTLA" is 50/50
// and "SP500:60,DTLA,IGLN" is 60/20/20. Written weights that already reach
// 100 leave nothing to share and the value is rejected. A portfolio of one
// holding and no "!name:" is named after that holding ("SP500" rather than
// "adhoc-1"), the common "compare bare assets" case.
//
// Identifiers the bundled catalog knows (marketdata.KnownLocal) are always
// accepted. The rest go through the gate: nil (the CLI, and a server with the
// feature off) rejects them all, otherwise they must look like an ISIN or a
// ticker (marketdata.PlausibleID). It returns the foreign holdings separately
// so callers can check the fetch allowance after full validation and admission.
func parseAdhocSpec(raw string, n int, gate *foreignGate) (*portfolio.Spec, []string, error) {
	if len(raw) > maxViewSpecLen {
		return nil, nil, fmt.Errorf("p parameter too long (%d bytes, max %d)", len(raw), maxViewSpecLen)
	}
	if strings.IndexFunc(raw, func(r rune) bool { return r < 0x20 || r == 0x7f }) >= 0 {
		return nil, nil, fmt.Errorf("control characters in p parameter")
	}
	segments := strings.Split(raw, "!")
	name := ""
	var text strings.Builder
	for _, meta := range segments[1:] {
		meta = strings.TrimSpace(meta)
		if meta == "" {
			continue
		}
		if v, ok := strings.CutPrefix(meta, "name:"); ok {
			if v = strings.TrimSpace(v); v != "" {
				name = v
			}
			continue
		}
		fmt.Fprintf(&text, "#meta %s\n", meta)
	}
	pairs := strings.Split(segments[0], ",")
	if len(pairs) > maxViewHoldings {
		return nil, nil, fmt.Errorf("at most %d holdings per portfolio", maxViewHoldings)
	}
	type holding struct{ id, weight string }
	var holdings []holding
	var foreign []string
	written, unweighted := 0.0, 0
	for _, pair := range pairs {
		id, weight, _ := strings.Cut(strings.TrimSpace(pair), ":")
		id, weight = strings.TrimSpace(id), strings.TrimSpace(weight)
		if id == "" {
			return nil, nil, fmt.Errorf("malformed holding %q, want ID or ID:WEIGHT (decimal point, no comma)", pair)
		}
		if weight == "" {
			unweighted++
		} else {
			w, err := strconv.ParseFloat(weight, 64)
			if err != nil {
				return nil, nil, fmt.Errorf("malformed holding %q, want ID or ID:WEIGHT (decimal point, no comma)", pair)
			}
			written += w
		}
		if marketdata.IsComposite(id) {
			expr, err := marketdata.ParseComposite(id)
			if err != nil {
				return nil, nil, fmt.Errorf("invalid composite holding %q: %w", id, err)
			}
			for _, leaf := range expr.LeafIDs() {
				if !knownLocalCompositeLeaf(leaf) {
					if !gate.accepts(leaf) {
						return nil, nil, fmt.Errorf("identifier not in the local catalog: %s", leaf)
					}
					foreign = append(foreign, leaf)
				}
			}
		} else if !marketdata.KnownLocal(id) {
			if !gate.accepts(id) {
				return nil, nil, fmt.Errorf("identifier not in the local catalog: %s", id)
			}
			foreign = append(foreign, id)
		}
		holdings = append(holdings, holding{id, weight})
	}
	if unweighted > 0 {
		if written >= 100 {
			return nil, nil, fmt.Errorf("%d holding(s) without a weight, but the written weights already reach %g %%", unweighted, written)
		}
		share := strconv.FormatFloat((100-written)/float64(unweighted), 'f', -1, 64)
		for i := range holdings {
			if holdings[i].weight == "" {
				holdings[i].weight = share
			}
		}
	}
	for _, h := range holdings {
		fmt.Fprintf(&text, "%s %s\n", h.weight, h.id)
	}
	if name == "" {
		name = fmt.Sprintf("adhoc-%d", n)
		if len(holdings) == 1 {
			name = holdings[0].id
		}
	}
	spec, err := portfolio.Parse(name, strings.NewReader(text.String()))
	if err != nil {
		return nil, nil, fmt.Errorf("portfolio %s: %w", name, err)
	}
	return spec, foreign, nil
}

// parseViewGlobals fills the option overrides from the query's global
// parameters, mirroring the CLI flags they correspond to.
//
// Two parameters carry attacker-shaped identifiers that would otherwise reach
// an outbound fetch on behalf of an anonymous visitor, so both are gated:
//
//   - currency: absent leaves the server default; "native" (any case) or a
//     present-but-empty value keeps each series in its native currency;
//     otherwise a three-letter ISO code (validCurrency). Anything else is a
//     400, so no arbitrary bytes reach an FX fetch URL or mint an unbounded
//     cache file.
//   - bench: empty explicitly disables Beta; otherwise it must be a locally
//     resolvable identifier (marketdata.KnownLocal) or the exact server
//     default benchmark (a quote symbol like ^GSPC, which is not "local"), so
//     the shared quote cache can never be poisoned with an arbitrary symbol.
func parseViewGlobals(q url.Values, vr *viewRequest, base *options) error {
	if v := q.Get("start"); v != "" {
		t, err := time.ParseInLocation("2006-01-02", v, time.UTC)
		if err != nil {
			return fmt.Errorf("invalid start date %q (want YYYY-MM-DD)", v)
		}
		vr.start = t
	}
	if v := q.Get("end"); v != "" {
		t, err := time.ParseInLocation("2006-01-02", v, time.UTC)
		if err != nil {
			return fmt.Errorf("invalid end date %q (want YYYY-MM-DD)", v)
		}
		if !vr.start.IsZero() && !t.After(vr.start) {
			return fmt.Errorf("end must be after start")
		}
		vr.end = t
	}
	if v := q.Get("rebalance"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return fmt.Errorf("invalid rebalance %q (want a day count, 0 = never)", v)
		}
		vr.rebalance = &n
	}
	if vs, ok := q["currency"]; ok && len(vs) > 0 {
		cur := strings.ToUpper(strings.TrimSpace(vs[0]))
		switch {
		case cur == "NATIVE":
			native := ""
			vr.currency = &native
		case validCurrency(cur):
			c := cur
			vr.currency = &c
		default:
			return fmt.Errorf("invalid currency %q (want a 3-letter ISO code or native)", cur)
		}
	}
	if vs, ok := q["bench"]; ok && len(vs) > 0 {
		v := vs[0]
		if v != "" {
			if marketdata.IsComposite(v) {
				expr, err := marketdata.ParseComposite(v)
				if err != nil {
					return fmt.Errorf("invalid benchmark %q: %w", v, err)
				}
				for _, leaf := range expr.LeafIDs() {
					if !knownLocalCompositeLeaf(leaf) && leaf != base.benchmark {
						return fmt.Errorf("benchmark leaf %q is not in the local catalog (empty disables it)", leaf)
					}
				}
			} else if !marketdata.KnownLocal(v) && v != base.benchmark {
				return fmt.Errorf("benchmark %q is not in the local catalog (empty disables it)", v)
			}
		}
		vr.bench = &v
	}
	switch v := q.Get("sim"); v {
	case "":
	case "on":
		// The web's global sim toggle is a POSITIVE control: turn the
		// backcast on for every portfolio on the page. The CLI opts in per
		// file with "#meta sim:on"; a composed p= card carries no such line,
		// so without this the toggle could only ever turn sim off (noSim),
		// never on, and a live portfolio would show no reconstructed history.
		// Build fetches each holding's SIM variant; holdings with no backcast
		// fall back to real quotes, so this is safe to apply uniformly.
		off := false
		vr.noSim = &off
		for _, s := range vr.specs {
			s.Sim = true
		}
	case "off":
		off := true
		vr.noSim = &off
	default:
		return fmt.Errorf("invalid sim value %q (on or off)", v)
	}
	return nil
}

// bundledViewIDs indexes every identifier shipped in the binary (simdata and
// refdata), uppercased, so composite leaves referencing bundled references
// (SP500-USD, EURCASH-EUR, TBILL-3M, ...) pass the local gate without needing
// foreign-fetch allowance.
var bundledViewIDs = sync.OnceValue(func() map[string]bool {
	out := map[string]bool{}
	for _, id := range marketdata.BundledIDs() {
		out[strings.ToUpper(id)] = true
	}
	return out
})

// knownLocalCompositeLeaf reports whether a leaf inside a composite identifier
// resolves from local catalog, bundled data, or known rate/price-index tables.
func knownLocalCompositeLeaf(id string) bool {
	return marketdata.KnownLocal(id) ||
		marketdata.IsPriceIndex(id) ||
		marketdata.IsRate(id) ||
		bundledViewIDs()[strings.ToUpper(id)]
}

// knownExamples indexes the embedded portfolio files by name.
func knownExamples() map[string]portfolios.Info {
	byName := map[string]portfolios.Info{}
	for _, in := range portfolios.List() {
		byName[in.Name] = in
	}
	return byName
}
