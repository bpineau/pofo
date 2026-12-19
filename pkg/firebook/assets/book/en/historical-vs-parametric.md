# Historical windows, bootstrap, parametric: the three families of models
<!-- source: historique-vs-parametrique @ 67f057f07eff -->

A retirement simulator runs plans through generated futures ([[monte-carlo-strengths-and-limits]]). Everything turns on where those futures come from. There are only three broad answers, three families of models. You can replay history as it happened (historical windows). You can resample it, shuffled (the bootstrap). Or you can generate synthetic returns from a handful of parameters (parametric models).

Each family really answers a different question. Each has its virtues and its blind spots. And when their verdicts disagree about the same plan, that is not a glitch: it is the most valuable information you will get. This page takes all three in turn. For each one, the exact mechanics, the implementation choices that matter, the strengths and the traps. At the end comes the combined reading, which says what to believe for which question.

::: cle Three families, three questions
Historical windows: "how would my plan have done if I had retired on each date in the past?" Bootstrap: "and in **plausible** histories, made of the same ingredients as the past but put together differently?" Parametric: "and in a world whose mean, volatility and tails I set myself?" None of them answers "what is going to happen?"; together they **bracket** that unanswerable question. Which is why serious simulators show several families side by side instead of one verdict.
:::

## Family 1: historical windows (replay, cohorts)

**The mechanics.** This is Bengen's founding method ([[the-trinity-study]]). Take the real return series of your portfolio, or of an index. Then run the plan from every possible start date: the window from January 1975 to December 2019, then February 1975 to January 2020, and so on. Each window is a "vintage", a cohort. The failure rate is the fraction of vintages that ran out of money.

**The implementation choices that matter.** The sampling step, first. Starting once a month rather than once a year lets you compare nearby start dates, even though their windows overlap; that is the standard practice, and ERN's ([[the-ern-series]]). Then honesty about the horizon. When the history is shorter than the plan (20 years of data for a 45-year retirement), no complete window exists and the failure rate simply cannot be computed. A serious tool says so and refuses to answer, instead of quietly extrapolating. Last, the directed variant. Rather than running every start date, you replay the worst ones: the United States in 1929, 1966 and 2000, Japan in 1990. Real vintages picked for the ordeal, and the most vivid version of the family ([[the-trinity-study]]).

**The strengths.** Fidelity to the sequences actually observed. The correlations between assets, the clusters of crises, the crash-inflation-recovery chains: it is all in there, because nothing is modeled and everything is quoted. This is the only model whose every path really occurred. Hence a teaching power nothing else matches (watching your plan cross 1966 says more than a thousand probabilities) and an excellent detector of fragility against real regimes.

**The traps.** There are three, and they are serious. First, the tiny sample. A hundred years of data hold only three or four independent long retirements. The windows overlap massively: the same crash can show up in hundreds of monthly windows. So the "failure rate" carries enormous error bars, which its display never shows. Second, the ceiling of what happened. The worst of the past is treated as the worst there is, when nothing guarantees the worst is behind us. Third, the bias of the available window. Your funds' history usually covers the recent decades, which have been kind. If your history covers a favorable period, the replay will reflect that.

## Family 2: the bootstrap (block resampling)

**How it works.** Pick a month from the record and copy that month's returns for all the assets together. Continue with the following months, then start again at a randomly chosen date. The same block can turn up more than once. A block might preserve a stock market slump and its recovery, along with what bonds did over those same months. Where two blocks join, the historical sequence breaks.

In Politis and Romano's stationary bootstrap the length of each block varies. With a mean of 24 months, each month brings a one-in-24 chance of restarting at a random date. A three-year crisis can appear in full, be cut short or be missing altogether from a path.

::: figure bootstrap-blocs
To keep the diagram simple, each block here is a fixed two months long (in the stationary bootstrap described above, block length varies around a mean). The final draw selects months 5 and 6 a second time; stock and bond returns stay paired each time the months appear.
:::

**One engine, two questions.** Everything depends on the panel you reshuffle. Applied to your own funds' history at your current weights, the bootstrap builds thousands of variants of what your holdings actually lived. Applied to a long multi-country panel, it changes nature. That is the spirit of the Anarkulova-Cederburg method (38 countries on monthly data in their study): resample the developed world's century, here on the annual Jorda-Schularick-Taylor academic panel (16 surviving countries, 1870 to 2020, slightly less severe than the 38-country monthly sample), drawing each block inside a single country and making it long (ten years on average), so the great disasters (1929, the 1970s, Japan) largely survive in the paths, on a domestic 60/40 portfolio in line with the literature ([[anarkulova-cederburg]]). Same mathematical family, two different questions: "my funds, reshuffled" against "the developed century, reshuffled".

**The strengths.** The best trade-off between fidelity and variety. You keep the correlations and the short memory of the real thing, through the blocks, and you get thousands of distinct paths, through the reshuffling. The broad sample adds depth on top, with regimes your funds' history has never seen. This is the family modern research prefers for long-horizon risk, and it is Anarkulova-Cederburg's.

**The traps.** Historical continuity breaks where two blocks meet. A seven-year decline can come from one long block or from several bad blocks in a row. Mean reversion in valuations, spread over decades ([[valuations-and-cape]]), disappears too. The ingredients, next, are still those of the available past: the bootstrap reshuffles, it invents nothing. Applied to your funds' history alone, it inherits family 1's window bias, since variety in the draws does not fix poverty in the ingredients. Finally, block length is a real parameter. Too short and you kill the clusters; too long and you fall back into replay and its thin sample. The 24-month average applied to your funds is a common choice, long enough to hold a typical recession, short enough to diversify; the broad sample, which targets long disasters, draws blocks of ten years on average.

## Family 3: the parametric models (Student-t, and regimes)

**The mechanics.** You drop the raw data. You describe the world with a few parameters and draw from them. The simplest version is Gaussian i.i.d. (independent and identically distributed annual draws, summarized by a mean and a volatility), the one most commercial simulators use. It has two fixable defects: tails that are too thin, and no memory. A serious parametric model fixes the first by drawing from a three-parameter Student-t: μ (the mean), σ (the volatility) and df (how fat the tails are). At df 5 and the volatility of a balanced portfolio (σ around 12%, μ = 4% real), a −30% real year is about three times more likely than under a normal law of equal volatility ([[fat-tails]]). The most careful tools fit the three parameters to your funds' data, and blend them toward a broad-sample prior (a long-run reference drawn from the world sample, not from your funds alone) when the horizon runs past the history ([[making-monte-carlo-relevant]]).

The second defect, the missing memory, gives rise to the sub-family of regime models, parametric but sequenced. A Markov chain alternates a "normal" state and a "bear" state, with transition probabilities that make those bear markets persistent: entering one is rare, staying in it is likely, and bad years arrive in clusters of about three years. That is the principle behind a sequence stress. Built properly, it preserves the same long-run arithmetic mean as the central model, with no hidden pessimism about the expected level. It still does not isolate order alone: higher volatility in the bear phase and the gap between states widen the overall distribution, which adds volatility drag and trims the geometric mean slightly. Its extreme variant is the lost decade: a Japan-1990 bear market, long and deep, deliberately left uncompensated, with the mean pulled down. That one is a tail scenario to survive, not an expectation.

**The strengths.** Transparency and control, first: three explicit numbers, no black box. You can plug in forward-looking expectations ([[expected-returns]]) or the CAPE anchor ([[valuations-and-cape]]), and test "what if σ rose by two points". Generality, next: parametric models explore monthly returns that have never been observed, while the bootstrap creates new sequences of observed months. And isolating causes, last: the central/stress pair, with the same mean but its bad years bunched together (and a little deeper), shows what an unlucky sequence costs in your plan ([[sequence-of-returns]]). No other family makes that experiment so easy.

**The traps.** They mirror the strengths. Everything rests on three numbers nobody knows, and the input sensitivity described in [[monte-carlo-strengths-and-limits]] is at its worst here. The structure you pick, i.i.d. or a two-state Markov chain, is still a caricature of the real thing: no mean reversion in valuations, no stochastic correlation between assets in common engines that aggregate the portfolio first, and inflation left implicit (everything is in real terms). A parametric model is a laboratory instrument: perfect for controlled experiments, never to be confused with the world.

## The three families in common simulators

Knowing which is which changes how you use any tool, because a verdict only means something once you know which family produced it. The inventory below describes the models the most widely used simulators implement, as their documentation presents them at the time of writing (tools evolve, so check theirs). It is an inventory, not a ranking. An excellent single-family tool is worth more than a catch-all, and a missing family signals a design choice, not a flaw. One disclosure is owed to the reader: the simulator that comes with this book is not one its author can judge from the outside, which is one more reason to cross-check its verdicts against an independent tool.

| Tool | Families | Worth knowing |
|---|---|---|
| cFIREsim | 1 (US replay since 1871) | Free. Shiller data for stocks, bonds and gold, configurable spending plans. The benchmark for simplicity. |
| ERN SWR Toolbox | 1 (monthly US replay since 1871, every start month) | Free. A spreadsheet to copy, auditable formula by formula, side flows and the series' CAPE rules included ([[the-ern-series]]). You have to get your hands into the spreadsheet. |
| FI Calc | 1 (US replay since 1871) | Free. The richest set of ready-made withdrawal rules (a dozen of them, guardrails and VPW included), carefully taught. |
| This book's simulator | 1, 2 and 3 (monthly windows of your own funds; bootstrap of your funds, and the broad sample of the 16-country century; fitted Student-t, sequence stress, lost decade) | The tool built alongside this book. The youngest on the list, taxes reduced to a single blended effective rate, no persistent-volatility model. |
| Portfolio Visualizer | 2 and 3 (draws of historical years or configurable block bootstrap; normal, Student-t, GARCH, forward-looking expectations) | The GARCH captures volatility clustering, which is rare, and the block bootstrap preserves short-run memory over the chosen block length (unlike year-by-year draws). A good share of the features has gone paid. |
| Rich, Broke or Dead | 1 (US cycles since 1871) | Free. Crosses every cycle with mortality tables: the most vivid "rich, broke or dead" picture of the genre. |
| TPAW Planner | 1 and 2 (historical sequences, and historical draws recentered on today's expectations, 1/CAPE and real rates) | Free. The reference implementation of amortization (ABW), and the only one on the list that anchors its expectations to valuations by default. |

Three remarks for using this table. First, identify the family before you read the verdict. A pure family-1 tool on American data shows how the plan would have fared through US history. Second, remember that in pofo μ, σ and df drive family 3 only; the data models ignore them, and a setting that "does nothing" is not a bug. Third, you can rebuild the multi-model evidence by hand well enough: the same plan entered into two tools from different families is a dashboard on its own. Note in passing that every replay tool named here works on American history; the multi-country century remains, to this day, the rare commodity of the inventory.

## Reading the three families together

That leaves the real question: what do you do when the families disagree, which is the normal state of affairs? Here is the grid, disagreement by disagreement.

**Historical and bootstrap optimistic, the central case harsher.** The most common case: your funds lived through a good window, and blending toward the prior pulls the central case down. The reading: check whether the return over that period exceeds the central model's assumption. Believe the central case, size the plan on it, and keep the historical models as the "the world keeps going as I have known it" scenario.

**The central case acceptable, the sequence stress clearly worse.** Your plan is exposed to the order of returns: a high initial withdrawal, little flexibility, no early income. This is not a problem of expected level but of structure. The defenses are the ones in the anti-sequence table ([[sequence-of-returns]]): flexibility in writing, a cash buffer, a glide path, income in the first years.

**Everything fine except the broad sample.** Your plan holds in the world of your assumptions, but your cash flows, applied to the domestic 60/40 of the developed century, do not get through. The broad sample does not look at your portfolio: it cannot tell you what your portfolio lacks, it tells you which regimes threaten the plan. Look at where its paths fail. It is almost always in the blocks of persistent inflation and in the countries falling behind. Then test, in the models that use your weights, what international diversification and regime assets change ([[anarkulova-cederburg]], [[all-weather-portfolios]]), before adding capital.

**Even the lost decade passes.** Your plan is probably oversized. Still check that this crash test was severe enough, since its depth grows with the model's volatility. The question is no longer ruin but opportunity cost: years of work too many, capital that will die intact ([[one-more-year]], [[spending-in-retirement]]).

The summary rule, given before but at its most useful here: **plan on the central case, test the order with the stress, run the broad sample and the lost decade as crash tests, and keep the historical models as a reference for the periods observed.**

::: exemple A useful disagreement
Plan: $1.4M, $50,000 a year (3.6%) over 40 years, with a portfolio whose funds have only 15 years of kind history (observed μ around 7% real, σ around 11%). The historical-windows entry must stay blank, because no 40-year window exists. A block bootstrap can assemble 40 years out of those 15 and return about 2% failure, but every block comes from the same strong decade. The central parametric model, which pulls μ back toward the world prior (about 5.5% real, Student-t), already climbs to about 6% failure. Lower the expected return further to 4% real (an expensive-valuations scenario), and failure rises to around 11%, with the first depletions arriving in years 28 to 30 instead of at the end of the horizon. The spread between 2%, 6% and 11% is not a bug across families: it measures the bias of your recent window and how sensitive the plan is to its mean return.
:::

## The essentials

- Three families: replay (windows and cohorts), reshuffle (block bootstrap, including the broad sample over the 16-country century), generate (parametric Student-t, and its regime variants for memory).
- Each one answers a different question, and their traps are complementary: a tiny sample and the ceiling of what happened (1), memory truncated at the block and ingredients taken from the past (2), sensitivity to the inputs and a caricature of structure (3).
- In pofo, μ, σ and df drive the parametric family only; the data models ignore them. Always know which family you are looking at.
- The disagreements between families are the real result: window bias, exposure to order, regime vulnerability, oversizing. Every pattern of disagreement has its diagnosis and its fix.
- The decision summary: size on the central case, test the order with the stress, run the broad sample and the lost decade as crash tests, keep the historical models as a reference for the periods observed.

---

## Going further

- Politis & Romano, [The Stationary Bootstrap (1994)](https://users.ssc.wisc.edu/~bhansen/718/Politis%20Romano.pdf), on how the random-length blocks are constructed.
- Anarkulova, Cederburg, O'Doherty & Sias (2023): the block bootstrap applied to the developed century, the reference for the broad-sample model ([[anarkulova-cederburg]]).
- Early Retirement Now, part 8: the systematic monthly replay method ([[the-ern-series]]).
- In this book: [[fat-tails]] (the Student-t choice in detail), [[making-monte-carlo-relevant]] (blending and the anchors of the central model), [[under-the-hood]] (exactly how each of these models is implemented).
