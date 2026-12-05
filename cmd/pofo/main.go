// Command pofo reads portfolio description files, downloads the price
// history of each asset, simulates the portfolios with periodic rebalancing
// and produces a self-contained HTML report comparing them.
package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"html/template"
	iofs "io/fs"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/bpineau/pofo/pkg/chart"
	"github.com/bpineau/pofo/pkg/compare"
	"github.com/bpineau/pofo/pkg/datasets"
	"github.com/bpineau/pofo/pkg/marketdata"
	"github.com/bpineau/pofo/pkg/portfolio"
	"github.com/bpineau/pofo/pkg/remote"
	"github.com/bpineau/pofo/pkg/report"
	"github.com/bpineau/pofo/pkg/seo"
	"github.com/bpineau/pofo/pkg/suggest"
)

func main() {
	log.SetFlags(0)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:]); err != nil {
		log.Fatal("pofo: ", err)
	}
}

type options struct {
	out        string
	dataDir    string
	simdataDir string
	simdata    iofs.FS // source of the simulated histories (embedded or -simdata)
	rebalance  int
	start      time.Time
	end        time.Time // zero = up to today
	benchmark  string
	noOpen     bool
	noSim      bool
	noFees     bool
	currency   string
	cli        bool
	web        bool              // rendered inside the -serve web app (warm skin + site nav)
	fireHref   map[string]string // per-spec-name simulator links for the web report (opt.web only)
	composer   template.HTML     // live composer panel injected under the site nav (opt.web only)
	width      int
	cacheAge   time.Duration
	offline    bool              // serve the quote cache and the bundled data only, never the network
	monthly    bool              // with -dump: month-end closes only
	fw         suggest.Framework // classification used by coverage and -suggest
	// indexNowKey publishes the IndexNow ownership key file at the root of
	// the -serve mux ("/<key>.txt"); empty leaves the feature off.
	indexNowKey string
	// cfBeaconToken puts the Cloudflare Web Analytics tag on every HTML page
	// the -serve and -fire mounts emit (webui.Beacon); empty leaves the
	// feature off and every page byte-identical.
	cfBeaconToken string
	// foreignPerHour and foreignGlobalPerHour are the -serve fetch budgets
	// for identifiers outside the bundled catalog: how many NEW ones one
	// client, and the whole process, may have resolved upstream per hour.
	// A zero foreignPerHour leaves the feature off, and only catalog
	// identifiers are accepted from the web (see cmd/pofo/foreign.go).
	serveAPI             bool
	serveMCP             bool
	serveOrigins         string
	foreignPerHour       int
	foreignGlobalPerHour int
	// exactForeign resolves identifiers outside the bundled catalog exactly,
	// with no fuzzy name search, so a visitor's typo fails instead of
	// quoting an unrelated fund. Set by -serve when it accepts such
	// identifiers; the CLI keeps the fuzzy convenience.
	exactForeign bool
}

// generatorCacheAge is the quote freshness the DATA GENERATORS default to.
// The interactive default (-cache-age, 30 days) exists to keep an ordinary
// report run off the network, but a generator writes a file that then ships
// inside the binary: reading a month-old cached quote silently freezes the
// series it rebuilds. That happened on 2026-09-10, when -gen-simdata rebuilt
// BTOP50E, DTLETR and ILSFUNDE on a 22-day-old ^IRX and none of the three
// advanced. An explicit -cache-age still wins, in either direction.
const generatorCacheAge = 24 * time.Hour

// generatorAge is the cache age a generator mode runs with: the short
// generatorCacheAge unless the command line pinned -cache-age itself, in
// which case the operator's choice is honoured.
func generatorAge(fs *flag.FlagSet, chosen time.Duration) time.Duration {
	if pinned(fs, "cache-age") {
		return chosen
	}
	return generatorCacheAge
}

// pinned reports whether the command line set the named flag, for the modes
// whose default differs from the flag's own.
func pinned(fs *flag.FlagSet, name string) bool {
	set := false
	fs.Visit(func(f *flag.Flag) { set = set || f.Name == name })
	return set
}

// newClient returns the quote client every mode fetches through: the -data
// cache, the given freshness, logging to stderr, and -offline.
func (opt *options) newClient(maxAge time.Duration) *marketdata.Client {
	c := marketdata.NewClient(opt.dataDir)
	c.MaxAge = maxAge
	c.Logf = log.Printf
	c.Offline = opt.offline
	return c
}

// frameworkFor resolves the -framework flag to a classification.
func frameworkFor(name string) (suggest.Framework, error) {
	switch name {
	case "", "regimes":
		return suggest.RegimeFramework(), nil
	case "factors":
		return suggest.FactorFramework(), nil
	default:
		return suggest.Framework{}, fmt.Errorf("unknown -framework %q (regimes or factors)", name)
	}
}

func run(ctx context.Context, argv []string) error {
	fs := flag.NewFlagSet("pofo", flag.ContinueOnError)
	var opt options
	var startStr string
	fs.StringVar(&opt.out, "out", "", "output HTML file (default: /tmp/pofo-<timestamp>.html)")
	fs.StringVar(&opt.dataDir, "data", defaultDataDir(), "quote cache directory")
	fs.StringVar(&opt.simdataDir, "simdata", "", "directory of simulated histories (default: embedded in the binary)")
	fs.IntVar(&opt.rebalance, "rebalance", 90, "rebalance every N calendar days (0 = never)")
	fs.StringVar(&startStr, "start", "", "desired start date (YYYY-MM-DD, default: earliest available)")
	fs.StringVar(&startStr, "s", "", "shorthand for -start")
	var endStr string
	fs.StringVar(&endStr, "end", "", "end date (YYYY-MM-DD, default: last available quote)")
	fs.StringVar(&endStr, "e", "", "shorthand for -end")
	fs.StringVar(&opt.benchmark, "benchmark", "^GSPC", "reference symbol for Beta (empty = no Beta)")
	fs.BoolVar(&opt.noOpen, "no-open", false, "do not open the report in the browser")
	fs.BoolVar(&opt.noSim, "no-simulate", false, "ignore SIM suffixes: real data only")
	fs.BoolVar(&opt.noFees, "no-fees", false, "do not fetch the assets' ongoing charges (TER)")
	fs.StringVar(&opt.currency, "currency", "EUR", "convert every series to this currency (empty: keep native currencies)")
	fs.BoolVar(&opt.cli, "cli", false, "render in the terminal (curves + summary table), no HTML")
	ratesFlag := fs.String("rates", "", "chart interest-rate levels in the terminal (comma-separated symbols, e.g. ^ESTR,^EURIBOR3M; \"list\" prints what is available), then exit")
	fs.IntVar(&opt.width, "width", 0, "chart width in -cli mode, in columns (default: $COLUMNS, else 100)")
	fs.DurationVar(&opt.cacheAge, "cache-age", 30*24*time.Hour, "re-download quotes older than this duration (the data generators, -gen-simdata and -verify-simdata, default to 24h instead)")
	warmup := fs.Bool("warmup", false, "pre-fetch the cache for the bundled asset catalog, then stop")
	verifyData := fs.Bool("verify-data", false, "data doctor: check the quotes of the referenced assets (or the whole catalog) for anomalies, then exit")
	suggestFlag := fs.Bool("suggest", false, "suggest catalog assets to add for better regime coverage/diversification, then exit")
	frameworkName := fs.String("framework", "regimes", "classification for coverage and -suggest: \"regimes\" (macro quadrants) or \"factors\" (risk factors)")
	coverageFlag := fs.Bool("coverage", false, "offline coverage advisor: show which regimes/factors a portfolio misses and the catalog assets that fill them, then exit")
	sweepFlag := fs.Bool("sweep", false, "per-holding weight sweep: what each line's weight buys and costs (CAGR, vol, Sharpe, drawdown, recovery, worst 5y), the other lines keeping their proportions, then exit")
	sweepStep := fs.Float64("sweep-step", 5, "with -sweep: grid step in weight percent")
	fireFlag := fs.Bool("fire", false, "open the decumulation/FIRE explorer (local web UI; optionally for a portfolio file), then serve until stopped")
	serveFlag := fs.Bool("serve", false, "serve the web app (hub, visualizer, FIRE simulator, book) until stopped; portfolio file args feed the FIRE historical models")
	listenAddr := fs.String("listen", "127.0.0.1:8787", "listen address for -serve")
	indexNow := fs.String("indexnow", "", "submit every published URL of this origin (e.g. https://example.org) to the IndexNow search engines, then exit; needs -indexnow-key")
	fs.StringVar(&opt.indexNowKey, "indexnow-key", "", "IndexNow ownership key: with -serve, serve it at /<key>.txt; with -indexnow, sign the submission with it (empty = read POFO_INDEXNOW_KEY from the environment; both empty = feature off)")
	fs.StringVar(&opt.cfBeaconToken, "cf-beacon-token", "", "Cloudflare Web Analytics site token: with -serve or -fire, put the cookieless beacon on every HTML page (empty = read POFO_CF_BEACON_TOKEN from the environment; both empty = feature off)")
	fs.BoolVar(&opt.serveAPI, "serve-api", false, "with -serve: enable the read-only numerical HTTP API at /api/v1/")
	fs.BoolVar(&opt.serveMCP, "serve-mcp", false, "with -serve: enable the stateless MCP endpoint at /mcp")
	mcpStdio := fs.Bool("mcp-stdio", false, "serve the read-only MCP JSON-RPC 2.0 server over stdin/stdout, then exit on EOF")
	fs.StringVar(&opt.serveOrigins, "serve-origins", "", "with -serve-api/-serve-mcp: comma-separated exact allowed browser origins (default none)")
	fs.IntVar(&opt.foreignPerHour, "serve-foreign-per-hour", 10, "with -serve: how many identifiers outside the bundled catalog one client may have fetched from the quote sources per hour (0 = refuse them all, catalog only)")
	fs.IntVar(&opt.foreignGlobalPerHour, "serve-foreign-global-per-hour", 60, "with -serve: the same budget for the whole process, all clients together")
	pprofAddr := fs.String("pprof", "", "temporarily serve net/http/pprof on this address (e.g. localhost:6060) for profiling -serve/-fire; empty = disabled")
	verifySimdata := fs.Bool("verify-simdata", false, "reconstruction quality report: replay every recipe's engine (or those named as arguments) against the real quotes, write an HTML page and open it, print one verdict row per recipe on stdout (-json: the audit as JSON, no page), then exit")
	genSimdata := fs.Bool("gen-simdata", false, "(re)generate the simulated histories (recipes as arguments, default: all) then stop; rebuild afterwards to re-embed them")
	exportEpub := fs.String("export-epub", "", "write one edition of the embedded FIRE book to this path as an EPUB 3 file, then exit (e.g. -export-epub le-fire-tranquille.epub)")
	bookLang := fs.String("book-lang", "fr", "with -export-epub: which edition of the FIRE book to write, fr (Le FIRE tranquille) or en (The Quiet FIRE)")
	bookDrift := fs.Bool("book-drift", false, "print what the FIRE book's translations owe their French source (stale and untranslated articles), then exit")
	dry := fs.Bool("dry", false, "with -gen-simdata: validate without writing")
	refdataDir := fs.String("refdata", "", "dev override: directory of extra local reference CSVs for -gen-simdata")
	assetsList := fs.String("assets", "", "comma-separated list of tickers/ISINs, each compared as a portfolio 100 % invested in it")
	fs.StringVar(assetsList, "a", "", "shorthand for -assets")
	simAll := fs.Bool("simulate", false, "backcast every identifier, as if each carried the SIM suffix (like \"#meta sim:on\"); one without a simulated history keeps its real quotes")
	fs.BoolVar(simAll, "b", false, "shorthand for -simulate")
	dumpList := fs.String("dump", "", "write the series of these comma-separated identifiers to stdout as long CSV (id,date,value), shaped by -start, -end, -currency (native unless set), -simulate and -monthly, then exit; bundled reference series (TREASURY-LONG-USD…) included; \"list\" prints what the binary bundles")
	fs.BoolVar(&opt.monthly, "monthly", false, "with -dump: keep the last close of each calendar month")
	pairArg := fs.String("pair", "", "compare two series, A,B: A the candidate (a reconstruction, a refreshed file), B the reference (the real fund, the index, the previous file); each an identifier (fetched as -dump fetches it) or the path of a date,value CSV file (it holds a slash or ends in .csv); prints the study as text, then exits")
	jsonOut := fs.Bool("json", false, "with -pair: print the study as JSON; with -verify-simdata: print the audit as JSON instead of writing the HTML report")
	leadLag := fs.Bool("lead-lag", false, "with -pair: rank the daily divergences forgiving a one-session difference in closing times (a Xetra close against a US one)")
	fs.BoolVar(&opt.offline, "offline", false, "never touch the network: serve the quote cache whatever its age, then the bundled data, and fail on anything else")
	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), `Usage: pofo [options] portfolio.txt [portfolio2.txt …]
       pofo [options] -assets VOO,IWDA,NTSG
       pofo [options] -b -assets AVWS,ZPRV
       pofo [options] -dump IWDA,TREASURY-LONG-USD -monthly > series.csv
       pofo [options] -pair SP500,SP500-USD
       pofo [options] -pair X,/tmp/X-before.csv -json
       pofo [options] -verify-simdata -json DBMF VTI > audit.json

Without files, -assets A,B,C compares each asset as a portfolio
100 %% invested in it (can be combined with files).

-dump A,B,C writes the series themselves to stdout as CSV, for another
program to read; "-dump list" names every series bundled in the binary.
-pair A,B measures A (a backcast, a refreshed file) against B (the real
fund, the index, the file as it was): level gap, correlation, tracking
error, beta, calendar years side by side, dated divergences. A side holding
a slash or ending in .csv is a file, e.g. from "git show HEAD~1:<path>".
-verify-simdata [ID...] grades every backcast engine against the real
quotes: an HTML report plus one text row per recipe on stdout, or the
whole audit as JSON under -json (no HTML then).
-offline keeps any mode off the network (quote cache and bundled data only).

-simulate (-b) backcasts every identifier of the run, so "-b -a AVWS,ZPRV"
means "-a AVWSSIM,ZPRVSIM" without the suffixes; -no-simulate overrides it.

File format: one line per asset:

    <weight in %%> <identifier> [fees in %%/yr]

  - Everything after a # is a comment, and nothing else may follow the
    optional fee column; blank lines are ignored.
  - Identifier: US ticker (VOO), European ticker from the bundled list
    (IWDA, CW8, CSPX…), ISIN, or catalog alias (GOLD, NTSG, BHMG…).
  - SIM suffix (VOOSIM, DBMFSIM…): extends the history before the first
    real quote via pkg/datasets/simdata/ or a proxy; bare = real data only.
  - Optional 3rd column: the asset's TER in %%/yr (overrides the automatic
    lookup); use a # comment for any other free text.
  - Per-portfolio directives:
        #meta rebalance:N    rebalance every N days (0 = never)
        #meta extra-fees:X   envelope fees in %%/yr, deducted from the
                             performance (synonym: envelope-fees)
        #meta sim:on         backcast every holding (as if each id carried
                             the SIM suffix); falls back to real quotes when
                             a holding has no simulated history
        #meta leverage:on    weights kept as written: sum > 100 %%
                             financed at the cash rate (^IRX) + spread
        #meta borrow-spread:X  borrowing spread in %%/yr (default 1.0)
        #meta capital:X      starting amount (required for flows; money
                             rows and IRR appear in the statistics)
        #meta contribute:A/P add A every period P in {week, month,
                             quarter, year}, e.g. contribute:500/month
        #meta withdraw:A/P   take out A, or A%% of the current value
                             (withdraw:4%%/year), every period P
        #meta optimize:OBJ   compute the weights: OBJ is max-sharpe,
                             min-volatility, max-return, risk-parity,
                             max-sortino, return-to-drawdown, min-ulcer,
                             max-worst-5y, cwarp (maximize CWARP vs the
                             benchmark) or black-litterman (start from the
                             returns the file's own weights imply, revise
                             them with your views). The report shows the
                             optimized weights next to the written ones.
                             Comma-separated constraints follow the
                             objective:
                               max-weight:25 / min-weight:5  caps and floors
                                             on every line
                               bounds:NTSG:15-30  a range for one line
                                             (repeat it; either end may be
                                             omitted, as in bounds:GDE:-25)
                               max-vol:9.5   volatility cap in %%/yr
                               min-return:10.5  CAGR floor in %%/yr
                               max-drawdown:20  drawdown budget in %%
                                             (these three limits do not
                                             combine with risk-parity or
                                             cwarp, which cannot enforce them)
                               train:..2015  fit on that window only, and
                                             report how the weights did over
                                             the years they did not see
                                             (START..END, each a year or a
                                             YYYY-MM-DD date, either omittable)
                               view:IGLN:2@60  a belief, black-litterman only:
                                             IGLN earns 2 %%/yr at 60 %%
                                             confidence (50 by default);
                                             view:A>B:3 says A beats B by 3
                                             points. Repeat it per belief
                               prior-return:4.6  black-litterman only: the
                                             return you expect from the
                                             written weights as a whole
                             e.g. optimize:max-return,max-vol:9.5,train:..2015
                                  optimize:black-litterman,view:GDE:2@60

Example:
    #meta rebalance:30
    #meta extra-fees:0.5
    60   VTI           US equities
    25,5 IE00B4L5Y983  # ISIN; decimal comma accepted
    14.5 GOLDSIM       gold, history extended before the first quote

Options:
`)
		fs.PrintDefaults()
	}
	if err := fs.Parse(argv); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	files := fs.Args()

	// -export-epub writes the embedded book and exits; it needs no portfolio,
	// quote cache or date window, so dispatch it before any of that. Same for
	// -book-drift, which only reads the embedded book.
	if *exportEpub != "" {
		return runExportEpub(*exportEpub, *bookLang)
	}
	if *bookDrift {
		return runBookDrift()
	}
	// The IndexNow key may come from the environment instead of the flag: a
	// container image with a fixed command line turns the feature on by
	// setting POFO_INDEXNOW_KEY, and an empty flag defers to it.
	if opt.indexNowKey == "" {
		opt.indexNowKey = os.Getenv("POFO_INDEXNOW_KEY")
	}
	// Same reasoning for the analytics site token: it belongs to the
	// deployment, not to the command line the image is built with.
	if opt.cfBeaconToken == "" {
		opt.cfBeaconToken = os.Getenv("POFO_CF_BEACON_TOKEN")
	}

	// -indexnow talks to a search engine and nothing else: no portfolio, no
	// quote cache, no date window. Dispatch it before any of that.
	if *indexNow != "" {
		return runIndexNow(ctx, *indexNow, opt.indexNowKey)
	}
	if opt.indexNowKey != "" && !seo.ValidIndexNowKey(opt.indexNowKey) {
		return fmt.Errorf("invalid -indexnow-key %q: 8 to 128 letters, digits and dashes", opt.indexNowKey)
	}

	if *mcpStdio {
		c := opt.newClient(opt.cacheAge)
		c.Controls = marketdata.NewControls(60, time.Minute, 10)
		return remote.ServeStdio(ctx, remote.New(c, "cli"), os.Stdin, os.Stdout)
	}

	if len(files) == 0 && *assetsList == "" && *ratesFlag == "" && *dumpList == "" && *pairArg == "" && !*warmup && !*genSimdata && !*verifySimdata && !*verifyData && !*suggestFlag && !*coverageFlag && !*sweepFlag && !*fireFlag && !*serveFlag {
		fs.Usage()
		return errors.New("no portfolio file and no -assets option")
	}
	// An empty -start means "earliest available": leave opt.start at the zero
	// time so fetches and the simdata trim keep every point, and the common
	// window then aligns on the youngest holding's inception. This surfaces the
	// full backcast by default instead of clipping it at a fixed recent date.
	if startStr != "" {
		start, err := time.ParseInLocation("2006-01-02", startStr, time.UTC)
		if err != nil {
			return fmt.Errorf("invalid -start option: %w", err)
		}
		opt.start = start
	}
	var err error
	if opt.fw, err = frameworkFor(*frameworkName); err != nil {
		return err
	}
	if endStr != "" {
		end, err := time.ParseInLocation("2006-01-02", endStr, time.UTC)
		if err != nil {
			return fmt.Errorf("invalid -end option: %w", err)
		}
		if !end.After(opt.start) {
			return errors.New("-end must be after -start")
		}
		opt.end = end
	}

	if opt.simdataDir != "" {
		opt.simdata = os.DirFS(opt.simdataDir)
	} else {
		opt.simdata = datasets.Simdata()
	}

	if *serveFlag {
		for name, on := range map[string]bool{
			"-fire": *fireFlag, "-cli": opt.cli, "-warmup": *warmup,
			"-verify-data": *verifyData, "-suggest": *suggestFlag,
			"-coverage": *coverageFlag, "-sweep": *sweepFlag,
			"-gen-simdata": *genSimdata, "-verify-simdata": *verifySimdata,
			"-dump": *dumpList != "", "-pair": *pairArg != "",
		} {
			if on {
				return fmt.Errorf("-serve cannot be combined with %s", name)
			}
		}
	}
	// A generator writes what ships inside the binary, and warming a cache is
	// downloading by definition: neither has anything to do offline.
	if opt.offline && (*genSimdata || *warmup) {
		return errors.New("-offline cannot be combined with -gen-simdata or -warmup, which exist to download")
	}

	// Rate charting, the dump and the pair take identifiers on their own flag
	// and never build a portfolio: dispatch before any portfolio parsing.
	if *ratesFlag != "" {
		return runRates(ctx, &opt, opt.newClient(opt.cacheAge), *ratesFlag)
	}
	d := dumpOptions{simAll: *simAll}
	if pinned(fs, "currency") {
		d.currency = opt.currency
	}
	if *dumpList != "" {
		return runDump(ctx, opt.newClient(opt.cacheAge), os.Stdout, splitIDs(*dumpList), &opt, d)
	}
	if *pairArg != "" {
		p := pairOptions{dumpOptions: d, json: *jsonOut, leadLag: *leadLag}
		return runPair(ctx, opt.newClient(opt.cacheAge), os.Stdout, *pairArg, &opt, p)
	}

	// The two simdata modes consume positional args as recipe ids, not files;
	// dispatch before any portfolio parsing.
	if *verifySimdata {
		return runVerifySimdata(ctx, opt.newClient(generatorAge(fs, opt.cacheAge)), os.Stdout, &opt, fs.Args(), *jsonOut)
	}
	if *genSimdata {
		return runGenSimdata(ctx, opt.newClient(generatorAge(fs, opt.cacheAge)), &opt, *refdataDir, fs.Args(), *dry)
	}

	specs, err := buildSpecs(files, *assetsList, *simAll)
	if err != nil {
		return err
	}
	if len(specs) == 0 && !*warmup && !*verifyData && !*suggestFlag && !*coverageFlag && !*sweepFlag && !*fireFlag && !*serveFlag {
		return errors.New("the -assets option contains no identifier")
	}

	client := opt.newClient(opt.cacheAge)

	if *warmup {
		return runWarmup(ctx, client, &opt)
	}
	if *verifyData {
		return runVerifyData(ctx, client, specs, &opt)
	}
	if *suggestFlag {
		return runSuggest(ctx, client, specs, &opt)
	}
	if *coverageFlag {
		return runCoverage(specs, &opt)
	}
	if *sweepFlag {
		return runSweep(ctx, client, specs, &opt, *sweepStep)
	}
	if *serveFlag {
		if *pprofAddr != "" {
			startPprof(*pprofAddr)
		}
		// A server that fetches identifiers it does not vet must resolve them
		// exactly: a visitor cannot read the resolution log to notice that a
		// typo landed on some unrelated fund (and cached it).
		opt.exactForeign = opt.foreignPerHour > 0
		return runServe(ctx, &opt, client, specs, *listenAddr)
	}
	if *fireFlag {
		if *pprofAddr != "" {
			startPprof(*pprofAddr)
		}
		return runFire(ctx, &opt, client, specs)
	}
	cmp, err := compare.Compute(ctx, client, specs, opt.compareOptions())
	if err != nil {
		return formatCLIError(err)
	}
	if opt.cli {
		return renderCLI(cmp, &opt)
	}
	var buf bytes.Buffer
	if err := report.Render(&buf, cmp.HTMLPage(opt.decoration())); err != nil {
		return err
	}
	outPath := opt.out
	if outPath == "" {
		outPath = fmt.Sprintf("/tmp/pofo-%s.html", time.Now().Format("20060102-150405"))
	}
	if err := os.WriteFile(outPath, buf.Bytes(), 0o644); err != nil {
		return err
	}
	log.Printf("report written to %s", outPath)
	if !opt.noOpen {
		openBrowser(outPath)
	}
	return nil
}

// formatCLIError translates library errors whose default message names a Go
// option into command-line vocabulary so CLI users get an actionable flag.
func formatCLIError(err error) error {
	var mixed *portfolio.MixedCurrenciesError
	if errors.As(err, &mixed) {
		return fmt.Errorf("portfolio %s mixes currencies (%s): choose a single evaluation currency, e.g. -currency EUR",
			mixed.Portfolio, strings.Join(mixed.Currencies, ", "))
	}
	return err
}

// buildSpecs assembles the run's portfolios: one per file, then one synthetic
// 100 %-invested portfolio per -assets identifier, with duplicate names
// disambiguated so two files called the same thing stay apart in the report.
//
// simAll is -simulate, the command-line form of a file's "#meta sim:on": it
// asks for the backcast on every identifier of the run at once, so comparing a
// handful of reconstructed assets needs no SIM suffix on each of them. It only
// ever turns the backcast ON: a file that already carries the directive, or an
// identifier already written with the suffix, is unaffected, and an asset with
// no simulated history falls back to its real quotes (see portfolio.Build).
func buildSpecs(files []string, assetsList string, simAll bool) ([]*portfolio.Spec, error) {
	specs := make([]*portfolio.Spec, 0, len(files))
	nameCount := map[string]int{}
	add := func(spec *portfolio.Spec) {
		if simAll {
			spec.Sim = true
		}
		nameCount[spec.Name]++
		if n := nameCount[spec.Name]; n > 1 {
			spec.Name = fmt.Sprintf("%s (%d)", spec.Name, n)
		}
		specs = append(specs, spec)
	}
	for _, f := range files {
		spec, err := portfolio.ParseFile(f)
		if err != nil {
			return nil, err
		}
		add(spec)
	}
	for _, id := range splitIDs(assetsList) {
		add(portfolio.Single(id))
	}
	return specs, nil
}

// splitIDs reads a comma-separated identifier list (-assets, -dump), trimmed,
// empty entries dropped.
func splitIDs(list string) []string {
	var ids []string
	for id := range strings.SplitSeq(list, ",") {
		if id = strings.TrimSpace(id); id != "" {
			ids = append(ids, id)
		}
	}
	return ids
}

// renderComparison runs the whole pipeline and renders the HTML report:
// the single entry point the web server needs.
func renderComparison(ctx context.Context, client *marketdata.Client, opt *options, specs []*portfolio.Spec) ([]byte, error) {
	cmp, err := compare.Compute(ctx, client, specs, opt.compareOptions())
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := report.Render(&buf, cmp.HTMLPage(opt.decoration())); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// cliChartTitle names the scale of the terminal chart. Several columns plot
// their time-weighted indexes rebased to 100; a lone column plots its money
// value (SimValues), which is base 100 only without "#meta capital:", and
// with it starts at the capital and moves with the flows: calling that curve
// "base 100" read a decumulation plan's millions as an index and its
// withdrawals as losses. first is the plotted series of the first column.
func cliChartTitle(cols []compare.Column, first chart.Series) string {
	at := first.Dates[0].Format("2006-01-02")
	if len(cols) > 1 {
		return "Comparison (base 100 at " + at + ")"
	}
	if v0 := first.Values[0]; v0 != 100 {
		return fmt.Sprintf("%s (value from %.0f at %s, flows included)", cols[0].Name, v0, at)
	}
	return cols[0].Name + " (base 100 at " + at + ")"
}

// renderCLI prints the comparison curves and the summary table straight to
// the terminal, for quick checks without opening a browser. Per-portfolio
// details are intentionally omitted.
func renderCLI(cmp *compare.Comparison, opt *options) error {
	cols := cmp.Columns()
	color := os.Getenv("NO_COLOR") == "" && isTerminal(os.Stdout)
	names := make([]string, len(cols))
	series := make([]chart.Series, len(cols))
	for i, col := range cols {
		names[i] = col.Name
		if len(cols) == 1 {
			series[i] = chart.Series{Name: col.Name, Dates: col.SimDates, Values: col.SimValues}
		} else {
			series[i] = chart.Series{Name: col.Name, Dates: col.WinDates, Values: col.WinValues}
		}
	}
	title := cliChartTitle(cols, series[0])
	fmt.Print(chart.Term(chart.TermOptions{Title: title, Width: termWidth(opt.width), Color: color}, series))
	fmt.Println()

	page := &report.Page{
		Title:          "Portfolios: " + strings.Join(names, ", "),
		CommonStart:    cmp.CommonStart().Format("2006-01-02"),
		CommonEnd:      cmp.CommonEnd().Format("2006-01-02"),
		PortfolioNames: names,
		StatRows:       cmp.StatRows(),
	}
	if err := report.RenderText(os.Stdout, page, color); err != nil {
		return err
	}
	// The optimizer's account of its own work (weights, fitting window,
	// out-of-sample behavior) is the whole point of asking for it: print it
	// here too, not only in the HTML report.
	for _, col := range cols {
		if col.Note != "" {
			fmt.Printf("\n%s: %s\n", col.Name, col.Note)
		}
	}
	printCoverageCLI(cmp)
	return nil
}

// printCoverageCLI prints each portfolio's macro-regime coverage under the
// CLI summary table (same data as the HTML report and -suggest).
func printCoverageCLI(cmp *compare.Comparison) {
	var lines []string
	for _, col := range cmp.Columns() {
		bars := cmp.CoverageBars(col.Assets)
		if bars == nil {
			continue
		}
		parts := make([]string, len(bars))
		for i, b := range bars {
			parts[i] = fmt.Sprintf("%s %d %%", b.Regime, b.Pct)
			if b.Gap {
				parts[i] += " (gap)"
			}
		}
		lines = append(lines, "  "+col.Name+": "+strings.Join(parts, "   "))
	}
	if len(lines) == 0 {
		return
	}
	fmt.Println("\nRegime coverage (share of weight; gap = under-covered; run -suggest):")
	for _, l := range lines {
		fmt.Println(l)
	}
}

// isTerminal reports whether f is attached to a character device.
func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// termWidth picks the chart width: the explicit -width flag wins, then
// $COLUMNS (capped), then 100.
func termWidth(flag int) int {
	if flag >= 40 {
		return min(flag, 500)
	}
	if c := os.Getenv("COLUMNS"); c != "" {
		if n, err := strconv.Atoi(c); err == nil && n >= 40 {
			return min(n, 160)
		}
	}
	return 100
}

// defaultDataDir picks the standard per-user cache location
// (~/Library/Caches/pofo on macOS, ~/.cache/pofo on Linux),
// falling back to a local directory when the home is unknown.
func defaultDataDir() string {
	if c, err := os.UserCacheDir(); err == nil {
		return filepath.Join(c, "pofo")
	}
	return "data"
}

func openBrowser(path string) {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", path)
	case "linux":
		cmd = exec.Command("xdg-open", path)
	default:
		log.Printf("open %s manually", path)
		return
	}
	if err := cmd.Start(); err != nil {
		log.Printf("could not open the browser: %v", err)
	}
}
