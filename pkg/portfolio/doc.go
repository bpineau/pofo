// Package portfolio reads portfolio descriptions and simulates them over
// time: rebalancing, fees, external flows, leverage, and each holding's
// share of every day's return.
//
// # Start here
//
//   - [Parse] and [ParseFile] read a portfolio file (the format below);
//     [NewSpec] builds the same [Spec] in code, from [Line] values whose
//     weights are FRACTIONS. [NewSpecWith] applies [SpecOptions] before
//     normalization, so explicit leverage preserves exposures.
//   - [Build] resolves a Spec into a [Portfolio], fetching every holding
//     through the callback of [BuildOptions] (typically
//     marketdata.Client.FetchExtended); mixed currencies (or an unknown
//     currency when BaseCurrency is set) are rejected by default unless
//     AllowMixedCurrency is set.
//   - [Simulate] replays it over time into a [SimResult]: Index, the
//     time-weighted series every statistic reads, and Values, the money.
//     [SimulateWith] adds calendar schedules, drift-band rebalancing
//     (DriftBand), cashflow-directed rebalancing (CashflowRebalance), dynamic
//     weight callbacks receiving truncated history ([RebalanceState] via
//     TargetWeights), and per-side execution costs through [SimOptions],
//     exposing Costs and gross traded Turnover.
//
// For the statistics, the correlations and the attribution in one call, use
// pkg/analyze (analyze.Portfolio), which runs these three steps. Weights and
// annual fees are FRACTIONS in memory and PERCENT in files (see "Units"
// below).
//
// # File format
//
// One line per asset:
//
//	<weight in %> <identifier> [fees in %/year]
//
// Everything after a # is a comment, and nothing else may follow the
// optional fee column; blank lines are ignored; the weight and fees accept
// a decimal comma and a % suffix. Weights that do not sum
// to 100 are normalized (warning in Spec.Warnings). "#meta key:value"
// lines carry directives:
//
//	#meta rebalance:N     rebalance every N days (0 = never)
//	#meta extra-fees:X    yearly fees applied to the whole portfolio
//	                      (envelope, managed account), deducted by Simulate
//	#meta sim:on          fetch every holding through its SIM (backcast-
//	                      extended) variant, as if each id carried the "SIM"
//	                      suffix (Spec.Sim); a holding with no backcast falls
//	                      back to its real quotes (see Build, SimFetchID)
//	#meta leverage:on     weights kept as written; the residual
//	                      (100−sum) is a cash position, negative and
//	                      financed at the cash rate plus spread above 100 %
//	#meta borrow-spread:X borrowing spread in %/year (caller's default)
//	#meta capital:X       starting amount (required for flows)
//	#meta contribute:A/P  add amount A every period P (week, month,
//	                      quarter or year), e.g. contribute:500/month
//	#meta withdraw:A/P    take A (or A% of the value: withdraw:4%/year)
//	                      out every period P
//	#meta optimize:OBJ    compute the weights instead of using the written
//	                      ones; OBJ is max-sharpe, min-volatility,
//	                      risk-parity, black-litterman or any of the others
//	                      pkg/optimize supports, with optional constraints
//	                      (",max-weight:40"). Parse only records the request
//	                      in Spec.Optimize; the caller runs it. Under
//	                      black-litterman the written weights are not merely
//	                      the baseline: they are the PRIOR the views tilt.
//	#meta currencies:C,D  evaluate the portfolio in several base currencies
//	                      (Spec.Currencies); the caller builds one column per
//	                      currency. Cannot be combined with optimize.
//
// Interpreting identifiers (tickers, ISIN, aliases, SIM suffix) is the
// caller's job: Build turns a parsed Spec into a simulatable Portfolio
// through a fetch callback, typically marketdata.Client.FetchExtended.
// Parse → Build → Simulate is the whole pipeline in three calls:
//
//	spec, _ := portfolio.ParseFile("p.txt")
//	p, _ := portfolio.Build(spec, portfolio.BuildOptions{
//		Fetch: func(id string) (*marketdata.Series, error) {
//			return client.FetchExtended(ctx, id, marketdata.FetchOptions{Currency: "EUR"})
//		},
//	})
//	sim, _ := portfolio.Simulate(p, 90)
//
// A portfolio assembled in code rather than read from a file starts from
// NewSpec instead of Parse. Its Line takes the weight as a FRACTION (the
// in-memory convention) and runs through the very validation and
// normalization Parse applies, so NewSpec on some lines and Parse on the
// same lines written as a file give the same Spec:
//
//	spec, _ := portfolio.NewSpec("60/40",
//		portfolio.Line{ID: "IWDA", Weight: 0.6, Fees: -1},
//		portfolio.Line{ID: "AGGH", Weight: 0.4, Fees: -1})
//
// NewSpec leaves directives unset. NewSpecWith accepts explicit leverage,
// rebalancing days, envelope fees and borrowing spread before normalization;
// pointer options distinguish an omitted directive from an explicit zero.
// Other directives remain Spec fields (Sim, Capital, flows, ...).
// For the numbers of such a portfolio in one call (statistics, per-holding
// studies, correlation, risk budget, look-through), see pkg/analyze.
//
// # Simulation
//
// Simulate replays the portfolio at base 100 over the union of the quoting
// calendars (prices forward-filled via marketdata.AlignSeries), from the first
// day every asset trades to the last day they all still trade, rebalancing
// back to the target weights every N calendar days and deducting envelope
// fees as it goes. Asset TERs are never deducted: they are already reflected
// in prices.
//
// The ASSETS alone decide that calendar. The financing rate of a levered
// portfolio is read onto it (marketdata.SampleAt) rather than merged into it,
// and held flat before its own history starts instead of reading as 0 %/yr;
// SimResult.Warnings says when it had to be.
//
// Everything quoted PER YEAR (envelope fees, the financing rate, the borrow
// spread) accrues over the calendar time each step spans, 365.25 days to the
// year. Charging a fixed 1/252 per quote instead only agrees with the quoted
// rate on a daily calendar: a weekly-quoting holding would pay a fifth of its
// envelope fee and a monthly one a twentieth.
//
// Along the way it attributes each day's time-weighted return to its
// holdings (SimResult.Contributions: held shares x price move / value;
// envelope fees and the leverage cash leg stay unattributed).
// SimResult.MonthlyContributions folds the attribution into calendar
// months, the input for contribution timelines and per-regime views.
//
// SimulateWith optionally rebalances Monthly, Quarterly or Yearly on the
// first observed date in each new calendar period. A calendar schedule and
// positive RebalanceDays are mutually exclusive. The zero SimOptions value
// means no rebalancing and no execution cost, as Simulate(p,0) does.
//
// TransactionCost is a FRACTION per side of gross asset notional traded.
// The simulation begins already invested and stops without a forced exit,
// so entry and terminal liquidation are excluded. A flow and a coincident
// rebalance execute as one net trade. Post-cost positions solve the funding
// equation, including the extra asset trades needed to pay the cost. Cash
// and debt movements are not separately charged. Costs lower Values and
// Index, remain outside holding Contributions, and are reported as money in
// SimResult.Costs. Turnover is gross purchases plus sales over the net value
// immediately before trading, after market moves and annual fees and before
// flows and execution costs. Both are date-aligned and start at zero.
//
// Execution follows the market move at that date's prices. Contributions
// enter before the execution cost is shared across capital; withdrawals
// leave afterward. A withdrawal can receive only net liquidation proceeds,
// so execution costs can reduce its funded amount. For a unique positive
// funding solution, positive-cost trades require cost times target gross
// exposure below 1 and enough post-flow capital to cover liquidation costs;
// an execution error reports violations instead of silently borrowing a fee.
//
// Three failures are typed so a caller can tell a request it should reword
// from a data problem: holdings quoting in different currencies without
// AllowMixedCurrency return a [MixedCurrenciesError], an asset with no point
// at all is a [NoQuotesError] naming it (a fetch window that excludes the
// asset entirely is the usual cause), and assets whose quoting spans never
// overlap are [ErrNoCommonPeriod].
//
// # Units
//
// Holding.Weight, Asset.Weight and Line.Weight are FRACTIONS (0.60 = 60 %);
// RawWeight is the PERCENT a file writes; Fees (Line's, Holding's and Asset's),
// EnvelopeFees and BorrowSpread are FRACTIONS per year in Go (0.0020 = 0.20 %/yr),
// matching marketdata.Client.Fees, marketdata.Series.LessFee and pkg/simgen;
// portfolio text files write weights and annual fees in PERCENT.
// SimOptions.TransactionCost is a FRACTION per traded side, not an annual
// fee; SimResult.Costs is money and Turnover is a gross fraction per date.
package portfolio
