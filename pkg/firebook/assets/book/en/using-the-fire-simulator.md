# Using the FIRE simulator
<!-- source: utiliser-la-page-fire @ 047898efdb9c -->

pofo's FIRE simulator is a laboratory for a retirement plan, and it runs in a browser. The exact control labels appear here in quotes, and this reference page is meant to sit open next to the simulator. You describe your situation there: capital, spending, age, pension, spending rules. It then runs that plan through six market models: some replay your own funds, others calibrate them cautiously, and the last two put your plan through crash tests harsher than your portfolio. This page says which order to read the sections in, what each group of parameters controls, and above all how to **read** what you are looking at. The tool is built to inform a decision, not to hand down a verdict.

::: cle The idea behind the tool
A single ruin figure is one model's opinion ([[failure-probability]]). So the page shows your plan through six lenses at once, split into two groups. The first four columns look at **your portfolio** (historical replay, block bootstrap, central Student-t and sequence stress). The last two (Broad-sample and Lost decade) are **crash tests** that answer "what if?", not estimates of your risk. The decision to make is the one that stays comfortable in your portfolio's columns and passes the crash tests at a price you accept.

The two historical columns need a portfolio. Without one they simply disappear, and the page says so under the gauge with the "History: Parametric" chip. That leaves the parametric models, plus the 16-country century, which needs no portfolio at all.
:::

## Getting started: with a portfolio, or without one

**With no portfolio**, the page opens in parametric mode, where the market is three dials and nothing else: real return μ, volatility σ, and tail thickness df. This is sandbox mode, and it is the right place to learn the mechanics and size things roughly. It starts on a textbook case that describes nobody: $600,000 of capital, $24,000 of net spending a year, retirement at 40, a 42-year horizon, a $12,000 pension from year 25, a three-year buffer, and a market at μ 5%, σ 11%, df 5. Those are demo numbers. Replace them with yours before you read anything into the output.

**With your portfolio**, the tool rebuilds the long real history of **your** holdings (through the `SIM` extensions), deflates it into constant dollars, and gets two things out of it. First the central model's parameters: μ, σ and df fitted to your funds, then blended toward the broad-sample prior (generic world equities; more on that below). Then two purely historical models, historical windows and block bootstrap ([[historical-vs-parametric]]). You can also drag each holding's weight and watch the ruin figure recompute live. This is the mode worth the trouble: the two data columns exist at no other price.

On the web, the portfolio travels in the URL: `/firesimulator/e/<example>/` loads one of the example portfolios, `/firesimulator/p/<composition>/` a composition you write by hand, in the same grammar as the comparison page. The page's full URL also encodes your entire scenario (every slider, rule and dated flow), so you can bookmark it or share it as a single link. At the bottom of the parameters panel, the "Save as my defaults" button stores your personal starting values (capital, age, horizon, spending, pension and annuity) in a local browser cookie. From the command line, `pofo -fire` opens the bare simulator and `pofo -fire portfolio.txt` opens it with that portfolio loaded.

Every amount on the page is **real** (constant purchasing power: inflation is already out, so a dollar in year 30 buys what a dollar buys today) and **net of tax** (tax is modeled separately, in the Taxes group). The one exception is capital: enter it at market value, unrealized gains included, since the page works out the tax on those gains itself. $60,000 a year means $5,000 a month of today's spending, forever ([[inflation-and-withdrawal-rates]], [[tracking-inflation]]).

## The dashboard: the model strip

As soon as you scroll, the plan bar pinned to the top of the page reduces each model to a colored chip (green is safe, red is catastrophic at your spending level). The main table lines up the six columns, grouped into "your portfolio" and "stress tests · not forecasts". **The table is a selector.** Click a column and **every** detail section below recomputes under that lens; the amber underline marks the active column.

| Model | Mean (μ) | Volatility and tails (σ, df) | Sequence of years | Role |
|---|---|---|---|---|
| **Historical windows** | Real monthly returns of **your** funds (sliders ignored) | Observed returns of your funds | Actual consecutive windows | Optimistic bound (one lived past) |
| **Block bootstrap** | Real monthly returns of **your** funds (sliders ignored) | Observed returns of your funds | Block resampling of your own history | Rearranged optimistic bound |
| **Student-t** (central) | μ slider (fitted to your funds then blended toward the prior; "Anchor return to today's valuation (CAPE)" replaces μ alone) | σ and df sliders (fitted then blended toward the prior) | Independent annual draws | Default planning case |
| **Sequence stress** | Same long-run mean as Student-t, by construction | Same parameters, volatility ×1.5 in bear markets | Persistent bear clusters (Markov, ~19% of years) | Measures sequence risk ([[sequence-of-returns]]) |
| **Broad-sample** | JST panel of 16 developed countries, 1870 to 2020, in a **domestic 60/40** (portfolio and sliders ignored) | Empirical national data | Blocks drawn inside one country (1929, the 1970s, Japan) | Global historical crash test ([[anarkulova-cederburg]]) |
| **Lost decade** | Your central μ, pulled down by the trough (not mean-preserving) | Your central σ and df, volatility ×1.4 in bear phases | Synthetic decade-long bear market | Extreme crash test (make it **survivable**) |

The suggested rule: plan on the central case (Student-t) and check that sequence stress does not overturn your decision. Then run Broad-sample and Lost decade as crash tests, and decide for yourself what you are willing to pay to pass them.

Next to the table, the gauge shows the selected model's ruin against the ruin you are willing to accept (the Acceptable ruin field, 5% by default). Every solver on the page is solved against that threshold ([[failure-probability]] to pick it well).

## The sections, in reading order

**§00 Where we are in the cycle**: today's Shiller CAPE, placed against a century of history. Not a timing signal: a reminder that where you start shapes the first decade, and the first decade decides ([[valuations-and-cape]]).

**§01 Simulated futures**: the wealth fans under four lenses side by side, with sample paths drawn in and the failed ones in red. How to read a fan without fooling yourself: [[reading-a-fan-chart]].

Every thin line on a fan is a whole future, and it opens. Point at one and click (on a touch screen, tap it), and that future unfolds year by year, replayed from its own draw. For each year the table gives the Age, the Market (the growth sleeve's real return), the Opening wealth, any One-off flow, the Income received, what the portfolio paid (From portfolio, and of which buffer), what was Sold and the Tax on it, then the Buffer and the Closing wealth. Years lived below the planned standard show in amber, the years after the money ran out in red, and a totals row closes the account. It is the shortest road to why a future failed. A percentile turns back into a life you can check line by line.

**§02 The retirements that actually happened**: your plan replayed at the worst start dates of the century, the US in 1929, 1966 and 2000, Japan in 1990. Real vintages, not draws ([[the-trinity-study]]).

**§03 The decisive decade**: ruin broken out by what the first ten years of each scenario returned. Sequence risk made visible on **your** plan ([[sequence-of-returns]]).

**§04 The spending you actually live**: what your spending rules really deliver, the standard of living lived year by year and who pays for it (portfolio, pension or buffer). This section matters the moment you switch on a flexible rule. Ruin drops, and here is where you see the **price** you paid for it, counted in years of reduced spending ([[flexibility-in-practice]]).

**§05 Alive, broke or gone**: ruin crossed with a couple's odds of still being alive (the page uses French life tables). Going broke at 61 and going broke at 92 are not the same event. Here every future draws its own date of death for each member of the couple, from a law fitted to the French national tables. So the risk being counted is the one that actually matters, being alive with no money left ([[horizon-and-life-expectancy]]).

At every age, the chart sorts all the simulated households into five states stacked up to 100%. At the bottom, in red, the households that are alive and broke. At the top, in gray, the ones that are gone, both members dead. In between are the living who still have money, in three amber steps by real wealth against the starting capital: at most that capital, one to two times it, more than twice it. The brighter the step, the richer the household. That puts the two risks on the two edges, each read against an axis. The comparison to make is the red band against the gray one, the risk you plan against next to the one nobody plans for. The pension start and an annuity purchase are marked, and the last year's shares are labeled at the right edge. This is where a raw ruin figure gets put back in proportion, or does not.

**§06 What moves the risk**: the frontier of withdrawal rules, where each rule is one point, ruin against how much the standard of living swings ([[withdrawal-strategies-overview]]), then the levers ranked by sensitivity. You see what really moves your risk, and what does not.

**§07 Buffer & recovery**: the cash buffer trade-off, ruin and ending wealth by number of buffer years ([[cash-buffer]]), and the distribution of years spent underwater. It shows how long the crossings last, the stretches inside a bear market that the buffer is there to cover.

**§08 Plan detail** and **§09 Reaching your target**: the plan in numbers under the selected model, and the solver menu. The menu lists the equivalent moves (less spending, a temporary downturn cut, a cash buffer) that would each bring your ruin back under your threshold. This is the negotiate-with-yourself section, and it puts a price on every margin ([[one-more-year]]).

## The parameters panel, group by group

The parameters button opens the panel. Every control has a plain-language hover. Here is the map, the slider bounds and the traps. Note that three couple-level assumptions are hardcoded in the interface: joint-life mortality in §05, a joint-life annuity in Longevity insurance, and the annual couple's allowance on the French *assurance-vie* pocket in Taxes.

### Your situation

- **Deployed capital** ($600,000 to $6,000,000): liquid capital deployed for retirement, excluding your home and your emergency fund. For a Lean FIRE plan below $600k, the slider stops there; either scale the numbers up (multiplying capital, spending and pension by the same factor, outside any fixed-allowance tax pocket) or run it from the library or the command line.
- **Age at retirement** (20 to 60) and **Horizon (years)** (20 to 60): retirement age drives §05; plan **past** your life expectancy, since going from 40 to 50 years nearly doubles ruin ([[horizon-and-life-expectancy]]).
- **Net spending /yr** ($12,000 to $240,000): real annual spending net of tax; tax friction is modeled separately.

### Pension & side income

- **Pension /yr (net real)** and **Pension starts in year**: your net real pension and the year it starts. Work the number out beforehand as a range: a stressed case, a central case counting only what you have already earned, and whatever your official statement says ([[us-healthcare-and-social-security]] for reading a US one). The pension is the plan's second-biggest sensitivity after spending, so do not leave it at zero out of misplaced caution ([[ten-plan-wrecking-mistakes]]).
- **Side income /yr** and **Side income until year**: temporary income in the early years, the best sequence insurance there is ([[pensions-and-other-income]]).
- **Pension indexation vs prices /yr**: says how the pension is revalued against prices once it pays. The page works in real dollars, so zero describes a pension indexed exactly to inflation. That is not always what you get. A plan or a government can revalue below inflation, or freeze the amount outright, and every year lost stays lost. A private pension with no cost-of-living clause, for one, loses ground every single year. At −0.5% a year the pension keeps 82% of its purchasing power after forty years, and the page shows next to the slider how much of it is left at the horizon. The amount entered above stays the first payment, in today's dollars. The effect is far from marginal: on a textbook plan ($1M of capital, $52,000 of spending a year, a $24,000 pension from the first year, 40 years), ruin goes from 21% to 27%.
- **Dated flows** (the `dated flows` fold, up to twelve rows): takes what two sliders cannot say. Each row has a label, an amount in today's dollars (positive when money comes in, negative when it goes out) and a kind, `once` or `each year`. A one-off inflow, such as an inheritance or the sale of a house, is invested at the start of its year at a cost basis equal to its amount, so it carries no embedded gain. A one-off outflow, such as a purchase or a gift, is sold out of the portfolio and pays its tax like any sale; it moves your wealth, never your standard of living. A yearly flow, such as college costs or rent coming in, runs from its first year up to its last, which is excluded (zero runs it to the horizon), with its own drift against prices. The page turns every row into ages, marks every one-off flow on the wealth fans, and carries the whole list in the page's URL.

An inheritance belongs in this list, not in a year of income. Income above the year's need is received and then lost, never reinvested. On an $800,000 plan spending $26,000 a year, a $250,000 inheritance in year 12 cuts ruin from 36% to 12% as a one-off flow. Entered as a year of income, it only brings ruin down to 33%.

### Spending policy

This is the strategic heart of the panel. **Exactly one policy runs at a time**: the simulator makes you choose, and the rule you keep sets the amount withdrawn each year.

- **Fixed rule and adjustments**: the reversible cut in drawdown ("Cut in downturns (0 = fixed rule)", where a 15% cut roughly halves ruin), the current-withdrawal-rate trigger ("Also cut above this WR (0 = off)"), the upward ratchet ("Ratchet lifestyle up when rich"), structural spending drift ("Real spending drift /yr") and the retirement smile ("Retirement smile (down, plateau, up late)", [[spending-in-retirement]]).
- **Guardrails**: Guyton-Klinger guardrails with a floor ([[guyton-klinger]]), or the Kitces-Morningstar risk-based guardrails that track the safe rate for the horizon you have left, with an adjustable raise ceiling ([[morningstar-guardrails]]).
- **Wealth-linked rules**: the **fixed percentage of the portfolio** ("Spend % of portfolio (0 = off)", a constant share that does not rise with age, unlike actuarial VPW; see [[fixed-percentage]], and [[vpw]] for the actuarial table), the Vanguard-style bounded percentage ("Bounded % of portfolio (Vanguard-style)", [[floor-and-ceiling]]), and ABW/TPAW actuarial amortization ("Amortize over the horizon (ABW / TPAW)", [[amortization-based-withdrawal]]).

The engine underneath applies a fixed order of priority for anyone driving it from the library: ABW/TPAW amortization, then the bounded percentage, then the fixed percentage of the portfolio, then the risk-based guardrails, then Guyton-Klinger, then the fixed rule with its flexible cut and its ratchet. The "How this machine works" panel takes them one by one, and the withdrawal-strategies part of this book gives each of them an article ([[choosing-your-strategy]]).

### Longevity insurance

The life annuity is kept apart from the spending rules because it is not one ([[annuities-and-safety-first]]). "Annuitise % of the growth sleeve" converts the share you pick of the growth engine into a joint-life annuity indexed to prices, paid for as long as either of you is alive. "Buy in year" sets the year of the purchase, and "Insurer margin" the insurer's cut (10% by default). The sale that raises the premium pays its tax like any other, and the buffer is left alone. The annuity exists only in §05, the one section where death is drawn: with no lifespan there is no longevity to insure, so the fixed-horizon sections ignore it on purpose. Two parts of the price are not yours to set: a 1% real rate, and the regulatory annuitant table French insurers must use (TGF05, the women's table), applied to both members of the couple as a unisex price requires. That table gives 31.6 years of remaining life at 65, against 21.7 for the population as a whole. Bought at 65, the annuity therefore pays only about 2.9% of its premium a year after the margin. That is less than the payout rates insurers advertise, which cover a single life and do not keep up with prices. The `pays vs withdraws` card sets that rate against your withdrawal rate, and it is the card that tells you whether the purchase lowers your risk of running out or raises it.

### Market model

- **μ, σ, df**: "Real growth return" is μ, the **arithmetic** real mean of the growth engine (the geometric return you actually live is about μ − σ²/2); "Volatility (long-horizon)" is σ, the annual standard deviation of real returns; and "Tail df (low = fat)" sets how fat the tails are (at df 5, a catastrophic −3σ year is roughly three times as likely as at df 30, which is close to the normal distribution, [[fat-tails]]). In portfolio mode all three come pre-filled from your funds, then **blended** toward the broad-sample prior (μ 4.5%, σ 13%, df 4, a global equity portfolio) in proportion to how far the horizon runs past the history, up to half and half ([[making-monte-carlo-relevant]]). A prior, in statistics, is what you assume before you even look at your own data: here, what a century of developed markets suggests when your funds' history is too short to settle the question on its own. The blend also applies to values you type in by hand, with one effect worth knowing: a low-volatility portfolio gets a higher volatility than its own in the parametric models.
- **Anchors and variants**: "Broad-sample prior (override the fit)" rewrites all three sliders with those cautious assumptions (not to be confused with the Broad-sample column, which replays data). "Anchor return to today's valuation (CAPE)" replaces **only** the central mean with the return current valuations imply ([[cape-based-rules]]), while keeping the blend toward the prior on volatility σ and tail thickness df. The rising-equity glidepath ([[glidepaths]]) and monthly withdrawals ("Monthly withdrawals (salary-like)", which affect only sections §07 and §08) sit in this group too.

### Cash buffer

Years of spending in the buffer (three by default), its real return, and the year refills stop. Mind the convention: the buffer is **carved out of** your starting capital, never added on top ([[cash-buffer]], [[refilling-the-buffer]]).

### Taxes

- **Tax on gains** and **Embedded gain in the capital**: "Tax on gains" is charged on the gain share of every sale, by grossing the sale up, so withdrawing $60k net sells more than $60k of assets. It bites on the gain alone, set by "Embedded gain in the capital" (50% by default, meaning a portfolio that has doubled). The effective burden therefore starts at that fraction of your rate and climbs toward the full rate as gains are realized. The 32.8% preset is one country's blended rate and nothing more: replace it with your own blended effective rate across your accounts ([[us-taxes-in-the-withdrawal-phase]]).
- **Inflation (the tax reads nominal gains)**: this slider feeds the tax alone. The page thinks in real dollars, but the tax code reads nominal gains, so a holding that merely kept its purchasing power still shows a taxable gain when sold (at 2% a year for twenty years, $100 becomes $149, and the gain is a third of the sale price). The slider erodes every cost basis at that rate; 2% is the usual central-bank target and the central setting, zero restores the older, kinder assumption that only real gains are taxed.
- **Envelopes** (the folded tax-pockets section): the simulator lets you name capital held in two French sheltered wrappers ("PEA capital" and "Assurance-vie capital"), with the remainder treated as a taxable brokerage account. When filled in, the page drains those pockets in that fixed order, **taxable account first, then PEA, then *assurance-vie* last**, each at its own French rate (18.6% on gains out of a mature PEA; 17.2% plus 7.5% above a hardcoded annual couple's allowance of EUR 9,200 of gains on an *assurance-vie* past 8 years), rather than applying one blended rate. Naming the structure is worth only 0.015 point of sustainable withdrawal rate, while moving embedded gain from zero to 50% is worth 0.30, twenty times more: set those first two sliders right, and leave the French envelope fields at zero if your blended rate is well calibrated.

### Simulation

"Simulated paths" sets how many paths each model draws, 2,000 by default and 10,000 at most. At 2,000 the ruin figure moves by roughly plus or minus 0.7 point from one run to the next with nothing changed. That is sampling noise, and it is the first reason never to read the second decimal ([[failure-probability]]).

::: astuce A typical session, in six moves
1) Enter your situation, your pension and your audited real spending ([[how-much-you-need]]). 2) Read the strip column by column, keeping your funds, the central case and the crash tests apart. 3) Click Broad-sample and look at §02 and §03: would the plan hold through the worst national histories of the century? 4) Switch on the spending rule you are considering and read §04: is the standard of living it delivers acceptable in the bad quarter? 5) Open §09: what would it cost to bring ruin under your threshold, and which lever is cheapest for you? 6) Write down the configuration you settled on, and its thresholds, in your written plan ([[building-your-plan]]). Honest timing: an hour the first time, ten minutes at the annual review ([[the-annual-review]]).
:::

::: attention The three classic misuses
Pushing μ up because your fund did better: a fund's short history is a favorable window, not an expectation ([[simulator-traps]]), and the blend toward the prior exists precisely to stop that. Looking only at the green column: a plan that is acceptable only in the optimistic model is not acceptable. And mistaking decimals for signal: read the **gaps**, between columns, between scenarios, between levers, and never the second decimal ([[failure-probability]]).
:::

## What the page does not do

Several things are deliberately out of scope. No forecast: no model here predicts anything, they bracket what is possible. No account-by-account tax detail: one blended rate, which you calibrate yourself, without your contribution history, your actual allowances or your filing options. No illiquid assets: a rental property is modeled as income, a yearly rent in the dated flows, then its sale as a one-off flow ([[real-estate-in-retirement]]). And no advice: the tool explores assumptions, the decisions stay yours. The models, the data feeding them and the methodological caveats are spelled out in the two fold-out panels at the bottom of the page, and at length in [[under-the-hood]].

## The essentials

- Two modes: the parametric sandbox, or the mode calibrated on your own funds, which is the only one that unlocks the data columns. Everything is in real dollars, and spending is net of tax.
- The table at the top is a selector: click a column and the whole page recomputes under that lens. Plan on the central case, and read Broad-sample and Lost decade as crash tests, not as a range for your risk.
- Reading order: the strip (the spread), §02 and §03 (the real disasters, and the sequence), §04 (what flexibility costs in lived spending), §09 (the price of each margin).
- Three moves take you from the figure to the life behind it: open a future from its fan with one click, read in §05 who is broke, funded or gone at every age, and put an inheritance or a purchase at its real date in the dated flows.
- The most powerful levers, in the usual order: spending and how flexible it is, the pension and early side income, and only then the portfolio.
- The market parameters come pre-filled and are deliberately pulled toward caution. The broad-sample and CAPE anchors are guardrails, not exotic options.

---

## Going further

- The two fold-out panels on the page itself: "How this machine works" (every control, every model) and "Method & honest caveats".
- The long version of the plumbing ([[under-the-hood]]), the families of models ([[historical-vs-parametric]]) and how to read the fans ([[reading-a-fan-chart]]).
- The FIRE guide in pofo's documentation (`docs/usage/fire.md` in the repository) for the command line and the Go library.
