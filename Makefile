# pofo Makefile: `make help` for the list of targets.

GO        ?= go
BINARIES  := pofo
# Every package of the module except the gitignored scratch/ programs (see
# AGENTS.md, "Ad hoc exploration in Go"): a throwaway main that stopped
# compiling must never fail the gate. Lazy (=), so only the targets that
# read it pay for the listing; -e lists a broken package instead of failing.
PKGS       = $(shell $(GO) list -e ./... | grep -v -e '/scratch$$' -e '/scratch/')
# The Go files gofmt checks, scratch/ left out for the same reason.
GOFILES    = $(shell find . -name '*.go' -not -path './scratch/*')
# Local staticcheck if available, otherwise a pinned version via `go run`.
STATICCHECK ?= $(shell command -v staticcheck 2>/dev/null || echo "$(GO) run honnef.co/go/tools/cmd/staticcheck@2026.2.2")

.DEFAULT_GOAL := build

.PHONY: build
build: ## Build the ./pofo binary (pkg/datasets/ embedded)
	$(GO) build -o pofo ./cmd/pofo

.PHONY: install
install: ## Install the pofo binary (go install → GOBIN or GOPATH/bin)
	$(GO) install ./cmd/pofo

.PHONY: docker-image
docker-image: ## Build the Docker image (BuildKit; tag pofo:dev)
	DOCKER_BUILDKIT=1 docker build -f deploy/docker/Dockerfile -t pofo:dev .

.PHONY: fmt
fmt: ## Reformat all the code (gofmt -w)
	gofmt -w .

.PHONY: fmt-check
fmt-check: ## Fail if any code is not gofmt-formatted
	@out="$$(gofmt -l $(GOFILES))"; \
	if [ -n "$$out" ]; then \
		echo "unformatted files:"; echo "$$out"; exit 1; \
	fi

.PHONY: vet
vet: ## go vet on all packages (scratch/ excluded)
	@echo "$(GO) vet ./... (scratch/ excluded)"
	@$(GO) vet $(PKGS)

.PHONY: lint
lint: vet ## vet + staticcheck
	@echo "staticcheck ./... (scratch/ excluded)"
	@$(STATICCHECK) $(PKGS)

.PHONY: test
test: ## Unit tests + examples (no network)
	@echo "$(GO) test ./... (scratch/ excluded)"
	@$(GO) test $(PKGS)

.PHONY: golden
golden: ## Golden tests (computations vs external references)
	$(GO) test -v ./pkg/datasets/golden/

.PHONY: cover
cover: ## Tests with coverage
	@echo "$(GO) test -cover ./... (scratch/ excluded)"
	@$(GO) test -cover $(PKGS)

# The scripts of examples/code are one main package per file behind a
# "//go:build ignore" line, so ./... never lists them and `go run FILE` runs
# each one. They carry no tests: this compiles, vets and lints every file on
# its own, so a library change that breaks a script fails the gate.
EXAMPLES = $(wildcard examples/code/*.go)

.PHONY: examples
examples: ## Build, vet and staticcheck every script of examples/code
	@echo "go build + vet + staticcheck examples/code/*.go, one file at a time"
	@for f in $(EXAMPLES); do \
		$(GO) build -o /dev/null $$f && $(GO) vet $$f && $(STATICCHECK) $$f || { echo "examples: $$f"; exit 1; }; \
	done

.PHONY: check
check: fmt-check lint test examples ## Everything: format, lint, tests, the example scripts (CI target)

.PHONY: warmup
warmup: build ## Pre-fetch the cache (quotes + fees) for the catalog
	./pofo -warmup

# Every generator that reads a live source, in dependency order: the panels and
# the reference series first, then the simdata reconstructions anchored on them,
# then the offline snapshots (independent). This is the one command to run when
# the bundled data should catch up with the world; expect a few minutes of
# network. A generator that fails stops the chain, so nothing downstream is
# rebuilt on half-refreshed inputs.
.PHONY: refresh
refresh: cape broadsample macropanel euro-refdata gbond-refdata tyield-refdata sp500-refdata usmkt-refdata msci-refdata french-refdata wti-refdata bcom-refdata trend-refdata trendnet-refdata sgtrend-refdata dbi-refdata catbond-refdata eres-refdata simdata snapshots ## Refresh every bundled series from its live source, except the gated gold fix (gold-refdata, by hand) (network, several minutes)
	@echo "refreshed; now run 'make check', 'make golden' and 'make verify-catalog'."
	@echo "'make figure-drift' says which FIRE book plates the new data left behind; that is optional, and the book may lag."

# The generator modes (-gen-simdata, -verify-simdata) re-download any quote
# older than a day, whatever the interactive -cache-age default is: what they
# write ships inside the binary, so a warm month-old cache would freeze the
# series they rebuild (see generatorCacheAge in cmd/pofo/main.go).
.PHONY: dataset-revision
dataset-revision: ## Recompute pkg/datasets/revision_gen.go from embedded datasets
	$(GO) generate ./pkg/datasets

.PHONY: simdata
simdata: build ## (Re)generate pkg/datasets/simdata/ then re-embed it into the binary
	./pofo -gen-simdata
	$(GO) generate ./pkg/datasets
	$(GO) build -o pofo ./cmd/pofo

.PHONY: simdata-qa
simdata-qa: build ## Reconstruction quality report: every engine vs the real quotes (network), opened in the browser
	./pofo -verify-simdata

# The data doctor over the whole bundled catalog, in each asset's native
# currency: series hygiene, plausibility against the asset class's band, and
# identity against the record (currency, share class, inception). Run it after
# any catalog edit and after `make refresh`. About a minute on a warm quote
# cache; a cold one takes as long as a `-warmup`. It exits non-zero only on
# error-grade data, so the warnings are yours to read, not to chase to zero.
.PHONY: verify-catalog
verify-catalog: build ## Data doctor over the whole bundled catalog (network), with a summary
	./pofo -verify-data

.PHONY: broadsample
broadsample: ## (Re)generate the bundled JST broad-sample panel (network) then rebuild
	$(GO) run ./cmd/gen-broadsample
	$(GO) generate ./pkg/datasets
	$(GO) build -o pofo ./cmd/pofo

.PHONY: cape
cape: ## (Re)generate the bundled Shiller CAPE series (network) then rebuild
	$(GO) run ./cmd/gen-cape
	$(GO) generate ./pkg/datasets
	$(GO) build -o pofo ./cmd/pofo

.PHONY: macropanel
macropanel: ## (Re)generate the bundled OECD monthly macro panel (network) then rebuild
	$(GO) run ./cmd/gen-macropanel
	$(GO) build -o pofo ./cmd/pofo

.PHONY: euro-refdata
euro-refdata: ## (Re)generate the bundled euro-area reference series (network) then rebuild
	$(GO) run ./cmd/gen-euro-refdata
	$(GO) build -o pofo ./cmd/pofo

.PHONY: gbond-refdata
gbond-refdata: ## (Re)generate the bundled German/Japanese/British government bond reference series (network); run `make simdata` after
	$(GO) run ./cmd/gen-gbond-refdata
	$(GO) build -o pofo ./cmd/pofo

.PHONY: tyield-refdata
tyield-refdata: ## (Re)generate the six US Treasury references: the long par yield the STRIPS reconstruction is priced off, the long and intermediate constant-maturity total returns, their daily shapes, and the 3-month bill rate TBILL-3M every dollar cash leg reads (network); run `make simdata` after
	$(GO) run ./cmd/gen-tyield-refdata
	$(GO) build -o pofo ./cmd/pofo

.PHONY: sp500-refdata
sp500-refdata: ## (Re)generate the month-end SP500-USD reference series (network); run `make simdata` after
	$(GO) run ./cmd/gen-sp500-refdata
	$(GO) build -o pofo ./cmd/pofo

.PHONY: usmkt-refdata
usmkt-refdata: ## (Re)generate USMKT-USD, the CRSP total-market factor behind the total-US-market backcast (network); validates against SP500-USD, so run after `make sp500-refdata` and `make simdata` after
	$(GO) run ./cmd/gen-usmkt-refdata
	$(GO) build -o pofo ./cmd/pofo

.PHONY: msci-refdata
msci-refdata: ## (Re)extend the MSCIWORLD-USD/DEVEXUS-USD/EM-USD monthly references with a validated ETF proxy tail (network); run `make simdata` after
	$(GO) run ./cmd/gen-msci-refdata
	$(GO) build -o pofo ./cmd/pofo

.PHONY: wti-refdata
wti-refdata: ## (Re)generate WTI-ER-USD, the rolled-futures EXCESS return of WTI crude, and refresh WTI-USD, the monthly spot price (network); run after `make tyield-refdata` (the check funds the roll with TBILL-3M) and `make simdata` after
	$(GO) run ./cmd/gen-wti-refdata
	$(GO) build -o pofo ./cmd/pofo

.PHONY: french-refdata
french-refdata: ## (Re)generate USSCV-USD and DEVEXUS-DAILY from the Ken French Data Library (network); run after `make msci-refdata` (DEVEXUS-DAILY is graded against DEVEXUS-USD) and `make simdata` after
	$(GO) run ./cmd/gen-french-refdata
	$(GO) build -o pofo ./cmd/pofo

# Not in the refresh chain: the LBMA gates plain clients since 2026-10, and the
# file only backs gold before ~2000, where it never changes (see the godoc of
# cmd/gen-gold-refdata).
.PHONY: gold-refdata
gold-refdata: ## (Re)generate XAUUSD-LBMA, the daily LBMA gold fix in USD since 1968 (network); run `make simdata` after
	$(GO) run ./cmd/gen-gold-refdata
	$(GO) build -o pofo ./cmd/pofo

.PHONY: bcom-refdata
bcom-refdata: ## (Re)generate BCOM-ER-USD, the daily Bloomberg Commodity Index (excess return) since 1991, from the FT (network); run after `make tyield-refdata` (the check funds it with TBILL-3M) and `make simdata` after
	$(GO) run ./cmd/gen-bcom-refdata
	$(GO) build -o pofo ./cmd/pofo

.PHONY: trend-refdata
trend-refdata: ## (Re)generate the monthly trend reference the managed-futures reconstructions are anchored on (network); run `make simdata` after
	$(GO) run ./cmd/gen-trend-refdata
	$(GO) build -o pofo ./cmd/pofo

.PHONY: trendnet-refdata
trendnet-refdata: ## (Re)generate the monthly NET managed-futures reference the deep trend tails are anchored on (network); run `make simdata` after
	$(GO) run ./cmd/gen-trendnet-refdata
	$(GO) build -o pofo ./cmd/pofo

.PHONY: catbond-refdata
catbond-refdata: ## (Re)generate the monthly NET insurance-linked-securities reference the cat bond reconstructions are anchored on (network); run `make simdata` after
	$(GO) run ./cmd/gen-catbond-refdata
	$(GO) build -o pofo ./cmd/pofo

.PHONY: sgtrend-refdata
sgtrend-refdata: ## (Re)generate the two daily NET managed-futures references (pure trend, all styles) the overlays and the fund donor chains use (network); run `make simdata` after
	$(GO) run ./cmd/gen-sgtrend-refdata
	$(GO) build -o pofo ./cmd/pofo

.PHONY: dbi-refdata
dbi-refdata: ## (Re)generate the DBi family's nearest donor, the all-styles composite half-projected on the fund's ten futures (network); run after `make sgtrend-refdata` and before `make simdata`
	$(GO) run ./cmd/gen-dbi-refdata
	$(GO) build -o pofo ./cmd/pofo

.PHONY: eres-refdata
eres-refdata: ## (Re)generate the bundled NAV snapshot of the catalog's FCPE funds (network); run `make simdata` after
	$(GO) run ./cmd/gen-eres-refdata
	$(GO) build -o pofo ./cmd/pofo

.PHONY: snapshots
snapshots: ## (Re)generate the offline fallback snapshots in pkg/marketdata/data/ (network) then rebuild
	$(GO) run ./cmd/gen-snapshots
	$(GO) build -o pofo ./cmd/pofo

.PHONY: book-drift
book-drift: build ## What the FIRE book's translations owe their French source
	./pofo -book-drift

# The book's plates freeze numbers read off the bundled datasets. Refreshing the
# data is allowed to move them, so those checks are kept out of `make check`
# (see frozenAgainstData in pkg/firebook): a data refresh never has to become a
# code change. This target is where the debt shows up, on demand.
.PHONY: figure-drift
figure-drift: ## What the FIRE book's frozen figures owe the bundled data (optional after make refresh)
	POFO_FIGURE_DRIFT=1 $(GO) test ./pkg/firebook/ -count=1

.PHONY: demo
demo: build ## Demo report on the example portfolios
	./pofo examples/portfolios/*.txt

.PHONY: suggest
suggest: build ## Demo the -suggest analysis on a catalog-based example
	./pofo -suggest examples/portfolios/msci-world.txt

.PHONY: clean
clean: ## Remove the binaries (not data/ nor pkg/datasets/)
	rm -f $(BINARIES)

.PHONY: help
help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*## ' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*## "}; {printf "  \033[36m%-10s\033[0m %s\n", $$1, $$2}'
