// Package decumul evaluates decumulation (withdrawal / retirement / FIRE)
// portfolios. It runs a withdrawal kernel over the real-return paths of a
// scenario.Source to estimate the probability of ruin, FIRE outcome metrics
// and parameter sweeps, and to size a starting capital or a cash buffer
// against a target ruin probability.
//
// # Start here
//
//   - A [Plan] is the question: Capital, NeedAnnual (real spending per
//     year), Years, a return [scenario.Source], optional Tax ([CTOFlatTax],
//     [AVTax]), Cashflows (pensions, rents, dated expenses), Lumps (one-off
//     capital in or out, see [Lump]), a Buffer, and optional spending rules
//     (Flex, Guard, RiskGuard, Percent, Bounded, Amortize: see "Spending
//     rules" below for which one wins). Call [Plan.Validate] up front to catch
//     conflicting rules, an Annuity without a Lifetime, or an invalid source.
//   - [Plan.Simulate] draws the paths into an [Ensemble];
//     [Ensemble.Outcome] summarizes it ([Outcome]: ruin probability,
//     terminal wealth percentiles, spending cuts) and [Ensemble.Fan] draws
//     its wealth bands.
//   - [Plan.Solve] turns the question around along an axis
//     ([WithdrawalAxis], [CapitalAxis]...): the spending, or the capital,
//     that meets a target ruin. [Plan.Sweep1D] and [Plan.Sweep2D] map ruin
//     across parameters.
//   - [Plan.RunPath] runs the kernel on one given return path, and
//     [Plan.RunLedger] runs it keeping the accounts: one [LedgerYear] per
//     year (market, income, what was paid and from where, sales, tax,
//     buffer, wealth). [Plan.DrawPath] replays path i of an ensemble alone,
//     and a fan's [SamplePath].Index names the path behind each sample, so
//     any line on a fan opens as its own ledger.
//   - Several questions about one plan: [Plan.Draw] the paths once, then ask
//     each On them ([Plan.SimulateOn], [Plan.RuinProbOn], [Plan.SolveOn]).
//     When only the ruin is read, [Plan.RuinProb] and [Plan.RuinProbOn] skip
//     building the Ensemble altogether.
//   - Request-scoped work uses [Plan.DrawContext], [Plan.SimulateContext],
//     [Plan.SimulateOnContext], [Plan.RuinProbOnContext] and
//     [Plan.SummaryOnContext] (ruin probability and median terminal wealth
//     without retaining per-path series). They validate the
//     plan via [Plan.Validate] and discard partial results on cancellation.
//     [Plan.SolveOnContext] and [Plan.SolveWithContext]
//     report endpoint feasibility, a verified candidate and search precision;
//     use these to distinguish a crossed target from a saturated bound.
//
// Undefined [Outcome] statistics are NaN in Go and null in JSON. This includes
// every statistic for an empty ensemble, decade returns without a complete
// positive-start decade, and effective tax without positive gross withdrawals.
// The effective-tax median excludes zero-withdrawal paths; cumulative tax
// includes their genuine zero tax payments.
//
// # Performance and determinism
//
// On a given CPU architecture and Go version, every result is a pure function
// of the plan, the path count and the seed, bit for bit, whatever the worker
// count (GOMAXPROCS): a shared FIRE URL reproduces byte for byte on that host,
// and the solvers bisect on common random numbers. [Plan.Draw] seeds every
// path's own RNG stream from the seed and the path's index, so the paths, like
// everything run on them (the kernel, the ruin counts, the solves, the
// statistics), are scheduled freely across the cores and answer the same
// whatever ran where. Across CPU architectures (arm64 vs amd64) or across Go
// upgrades, FMA contraction in the kernel and in stdlib math/math/rand/v2 can
// shift continuous floats by ~1 ULP (invisible on rendered figures; at most
// 0.5 px on discontinuous guardrail thresholds). [Ensemble.Outcome] and
// [Ensemble.Fan] spread their per-path work over GOMAXPROCS. The measurements
// and what did not pay: docs/specs/decumul-performance.md.
//
// A 1 M plan spending 32 000 a year for 35 years, on i.i.d. real returns:
//
//	p := decumul.Plan{
//		Capital: 1_000_000, NeedAnnual: 32_000, Years: 35,
//		Source: scenario.ParametricSource{Mu: 0.035, Sigma: 0.12, Df: 6, Periods: 35},
//	}
//	o := p.Simulate(20_000, 4, 7).Outcome() // paths, workers, seed
//	fmt.Println(o.RuinProb)
//
// Everything is in real euros: the spending floor is constant in purchasing
// power, returns are real, pensions are entered as real Cashflows. A flow
// that is NOT fully indexed says so with Cashflow.Drift, its real growth per
// year from its first payment (-0.005 for a pension revalued at inflation
// minus half a point, which has lost 18 % of its purchasing power after forty
// years; the Cashflow drift example prices it); the zero value keeps the flow
// indexed, which every flow silently was before the field existed. The one
// place the nominal world leaks back in is the tax law, which reads NOMINAL
// gains: set Plan.Inflation (a fraction per year) and every pocket's cost
// basis erodes at that rate in real terms, so a holding that merely kept its
// purchasing power still shows a taxable gain when sold (at 2 % a year, 49 %
// of its value after twenty years). Zero keeps taxes on real gains. The
// parametric model is i.i.d. with fat tails and is probably optimistic vs
// multi-country history; pair it with the bootstrap and historical-cohort
// scenario.Sources, and read ruin in relative orders of magnitude. This is a
// hypothesis-exploration tool, not investment advice.
//
// Spending rules. The kernel takes one policy per plan and applies them in a
// fixed precedence: Amortize (ABW/TPAW), Bounded (Vanguard dynamic spending),
// Percent (percentage of portfolio), RiskGuard (risk-based guardrails), Guard (Guyton-Klinger),
// then the plain fixed rule with its optional Flex cut and Ratchet. The two
// guardrail flavours share one architecture, +-10 % moves when the withdrawal
// rate leaves a band, and differ only in the sensor: Guard bands the rate the
// plan STARTED at, RiskGuard bands the rate still safe for the horizon LEFT
// and reads it on total wealth (portfolio plus discounted future cashflows),
// which is the Kitces/Morningstar answer to the 2006 rule's blindness to age
// and to pensions still to come.
//
// Written household rules need three more switches, all off by default.
// Guardrails.NetOfIncome reads the rate on what the portfolio actually pays
// (spending minus income) and re-centres the band each year an income starts
// or stops, and Guardrails.Cap bounds the raises. BufferSleeve.RefillThreshold
// refills the buffer only near the peak ("draw beyond 10 %, refill within
// 5 %"). Plan.MarketDrawdown reads the drawdown that taps the buffer and the
// flex cut on the growth sleeve's returns, so spending the capital down as
// planned is never mistaken for a crash.
//
// Lifetime. By default a plan runs Plan.Years for certain and mortality enters
// afterwards, as a weighting (Ensemble.LifeCurve). Setting Plan.Lifetime draws
// the household's lifespan inside every path instead, which unlocks what the
// weighting cannot produce: ruin as broke-WHILE-ALIVE counted exactly, the
// estate at death as a first-class output (Ensemble.LifeOutcome,
// Ensemble.Estates), the per-year split into gone, broke and funded
// households (Ensemble.LifeStates, and Ensemble.LifeBands, which opens the
// funded share up by wealth against the starting capital), couple dynamics (a survivor spending less, a pension only
// partly reverting via Cashflow.Owner and Cashflow.Reversion), and an optional
// Annuity whose income stops with its annuitant, so the mortality credit is
// realised rather than narrated. It is opt-in: a nil Lifetime is the special
// case where the household is certain to reach the horizon, and every result is
// bit-for-bit what it was.
//
// Two conventions come with it. Plan.Years is the simulation length, so set it
// past any plausible age and use Plan.PlanHorizon for the horizon the spending
// rules plan over: the drawn death is an outcome of the world, never an input
// to a policy, and a rule that amortized over it would describe a clairvoyant
// retiree. And a path's series are FROZEN at the household's end (Wealth holds
// the estate, Spend holds 0) rather than zeroed, so a death is never read as a
// crash; the statistics that are genuinely per-lifetime stop at
// PathResult.LifeYears.
//
// The mortality laws are Gompertz laws fitted on INSEE's 2023-2025 France
// table: FrenchMortality (both sexes, the default of every Life),
// FrenchWomen and FrenchMen, each within half a year of the published
// remaining life expectancy from 50 to 90 ([Gompertz.LifeExpectancy] reads
// it off a law). The insurer's side is FrenchAnnuitants, fitted on the
// regulatory generational annuitant table TGF05 (generation 1978), for
// Annuity.Law: a lifelong income is priced on people who expect to collect
// it, which buys 10 more years of life at 65 than the population law.
//
// Design and calibration, including what the bundled Gompertz law gets wrong
// and in which direction: docs/specs/stochastic-lifetime-kernel-design.md.
//
// # Realism: the optimism that was measured out (2026-06)
//
// A ruin figure is only as honest as its defaults, and the first defaults
// were measured materially more optimistic than the broad-sample evidence
// (Anarkulova, Cederburg and O'Doherty, "The Safe Withdrawal Rate: Evidence
// from a Broad Sample of Developed Markets", 2023, SSRN 4227132: a fixed 4 %
// rule fails far more often than US-only backtests suggest; their 5 %-failure
// rate is near 2.3 % real). Toggling one assumption at a time on a 1 M, 40-year
// plan at a 4 % withdrawal, ruin moved from 21.8 % to 48.5 % with the flex cut
// off, to 45.6 % at a 3 % real mean instead of 4.5, to 37.8 % at 17 % volatility
// instead of 12, to 38.9 % over 50 years, and to 82.8 % with all of them at
// once. The kernel was sound; the optimism was defaults, a short favourable
// fit and i.i.d. draws that cannot produce a Japan-1990 decade. What guards
// against it since: the flex cut is an explicit opt-in (a headline is the
// FIXED rule everyone means), the return defaults are cautious and a
// broad-sample prior is one toggle away, scenario.MarkovRegime clusters bad
// years so sequence risk exists, and the horizon defaults past a FIRE life
// expectancy. Any change that makes a headline rosier must say which of these
// it undid.
package decumul
