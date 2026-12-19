# The stock and bond allocation in retirement
<!-- source: allocation-actions-obligations @ 15a47c2793dd -->

"How much in stocks?" is the first question anyone asks about a retirement portfolio. Since Bengen, research has answered it with remarkable consistency. Plot the sustainable withdrawal rate against the equity share and you get a **plateau**. It is surprisingly wide and surprisingly flat, roughly 50 to 80% stocks, and it falls away on **both** sides. Too few stocks is more dangerous than too many. It collides head on with the instinct bank advice hands down: retirement means caution, and caution means bonds.

This chapter sets out the result and the mechanism behind it, which is why a plan **needs** growth to fund forty years of real withdrawals. It describes what happens at each edge of the plateau. It shows how your horizon, the coverage of your floor and your withdrawal rule move your best spot inside it. It takes stock of what recent research has added and what it has put in perspective, with Anarkulova-Cederburg and the 100% stocks debate. It ends with how to test all of it against your own plan, by re-simulating the allocation one notch at a time and reading the failure probability each time. The method that frames all this, designing by risks rather than by assets, is in [[designing-a-portfolio]]. This chapter opens the allocation decisions. The ones that follow refine each block, starting with the full atlas of bonds ([[bonds-in-retirement]]), gold ([[gold-in-retirement]]), all-weather mixes ([[all-weather-portfolios]]) and the time dimension ([[glidepaths]]).

::: cle The central result
Across most datasets and withdrawal models, the sustainable withdrawal rate at a long horizon traces the same curve against the equity share. It stays low from 0 to 30% stocks, because bonds alone do not beat inflation plus withdrawals. It peaks and goes **flat** from about 50 to about 80%. It sags a little past 90%, where raw volatility starts to cost more than the premium pays. Two things follow. The serious mistake is sitting below the plateau, not above it. And inside the plateau, the fine choice between 60/40 and 75/25 barely moves the failure probability. It gets settled on other grounds: how deep a hole you can live through, and which withdrawal rule you run.
:::

::: figure allocation-plateau
The sustainable withdrawal rate as a function of the equity share (ballpark numbers from US 30-year history). Too few stocks and erosion wins; at the far right, raw volatility starts to weigh over 30 years (over 45 to 60 years the right edge flattens out more, though the drawdowns stay violent). Between the two, a wide plateau that forgives imprecision.
:::

## Why the plan needs growth: the arithmetic of the plateau

Start with the mechanism. A 3.5% withdrawal plan over 45 years has to deliver **real** withdrawals, indexed, for decades. It needs an engine that durably produces a real return not too far from that rate, volatility drag and sequence included: eating into capital, about 2.3% is just enough over 45 years ([[arithmetic-vs-geometric-returns]]). Over long periods, high-quality nominal bonds return 1 to 2% real ([[expected-returns]]). A 20/80 portfolio therefore has a real geometric expectation near 2%. Arithmetically, it funds less than a 2% perpetual withdrawal (and strictly less once volatility and sequence join in). At 3.5% it runs dry **not** through bad luck but by construction, slowly, surely, with no crash anywhere. That is the erosion failure mode ([[reading-a-fan-chart]]), and it is the left edge of the plateau. It is why the Trinity grid already showed 25/75 failing one year in three where 75/25 held ([[the-trinity-study]]).

The right edge is subtler. From 80 to 100% stocks the expectation still rises, but two costs rise faster. The first is the drag: σ²/2, so going from 12 to 16% volatility costs about 0.6 points of compounding. The second, and the heavier one, is **sequence**. With no shock absorber at all, an early 50% crash hits the plan square in its fragile window ([[sequence-of-returns]]). Net result: over 30 years in the US historical record, the SAFEMAX of an all-stock portfolio sits slightly **below** that of a 70/30 (over 45 to 60 years the gap nearly closes, though the worst drawdowns stay far deeper). The plateau exists because those two forces, the need for growth and the cost of volatility, balance over a wide range. That is a piece of luck, because the problem itself forgives imprecision on this parameter.

Inside that frame, bonds have a precise and bounded job. They are not there to "pay" but to deliver three services. First, they **cushion** equity crashes: in a disinflationary regime their negative correlation lifts their price while stocks fall, and that is the shock absorber that worked so well from 2000 to 2021. Second, they **supply** the cash for withdrawals during the holes: you sell the bond that went up rather than the stock that went down, funding the withdrawal by selling the overweight ([[fixed-inflation-adjusted-withdrawal]]). Third, they **cap** the depth of drawdowns at a level your rule and your nerves can hold. Their Achilles heel is inflation, which breaks all three at once. That is the subject of [[bonds-in-retirement]] and the reason the rest of this part exists ([[market-regimes]]).

## Finding your spot on the plateau: the three dials that matter

Since failure probability barely tells 55/45 from 80/20, what should decide? Three things, in order.

**1. The drawdown you can live through.** This is the most concrete test. An equity bear market of −20 to −30% comes around once or twice a decade, but the deep real drawdown to expect once or twice over an entire retirement runs to about −0.55 × the equity share for a diversified portfolio: a 60/40 takes about −33%, an 80/20 about −44%, an all-stock portfolio −55% and worse. Two admission tests remain. Does your **rule** hold? That is the "stocks −50%" test of the proportional rules ([[vpw]]) and the floor under the guardrails ([[guyton-klinger]]). And do you hold? Your years as a saver prove nothing: taking −40% while you **live** off the portfolio is a different ordeal ([[the-psychology-of-spending]]). The maximum admissible equity share comes out of those two tests, not out of an optimizer.

**2. Floor coverage.** This is the big modulator, and it turns up everywhere. A floor covered by a pension, by Social Security or by an annuity ([[annuities-and-safety-first]]) frees the portfolio to move up the plateau. That is the TPAW logic: a discounted pension is a large implicit bond position ([[amortization-based-withdrawal]]), so the visible portfolio can carry more stocks. A floor funded entirely by the portfolio for twenty years pulls the other way, toward the middle and lower part of the plateau and toward dedicated defenses ([[cash-buffer]], [[glidepaths]]).

**3. The withdrawal rule.** Proportional and actuarial rules ([[fixed-percentage]], [[amortization-based-withdrawal]]) absorb volatility better by construction, because the withdrawal adjusts. They tolerate the top of the plateau. The fixed inflation-adjusted rule, which pushes the whole shock into capital, prefers the middle, 60 to 70%. Rule and allocation get chosen **together**. That is the whole point of the frontier that crosses the two ([[choosing-your-strategy]]).

::: science The 100% stocks debate (Anarkulova-Cederburg), put in its place
Cederburg's team made a lot of noise with "Beyond the Status Quo" (2023). In their world sample, an all-stock portfolio **diversified internationally** (a third domestic, two thirds international) beats the stock-bond mixes for a retiree. The reason: over a world century, nominal bonds get periodically destroyed by inflation, exactly when local stocks are suffering ([[anarkulova-cederburg]], [[market-regimes]]).

The honest reading is more nuanced. The result attacks, rightly, **domestic nominal bonds** as a long-term safe asset, not the idea of a shock absorber; in their portfolio, international equity diversification does the defensive work. ERN and Kitces pushed back on the violence of all-stock paths: real drawdowns of −60 to −80% in the tails, where no human admission test passes. They also point out how much rides on the treatment of the war years.

The takeaway you can use fits in two lines. The right edge of the plateau costs less than we used to say, **if** the stocks are diversified worldwide ([[international-diversification]]). And the real lesson is not "hold 100% stocks" but "the defensive sleeve must not be only nominal bonds". Hence linkers, gold and short duration, which the rest of this part covers ([[inflation-linked-bonds]], [[gold-in-retirement]], [[defensive-assets]]).
:::

## Past the ratio: what "stocks" and "bonds" have to contain

The ratio is not enough. What goes into the two sleeves moves the results as much as the ratio itself.

**The equity sleeve.** Global, broad cap, as simple as you can make it ([[building-it-with-us-etfs]]). Home bias is the first flaw to fix ([[international-diversification]]). Factor tilts (value, small caps, [[factors-in-retirement]]) are a second-order refinement, legitimate but optional. What is ruled out is concentration, whether in single stocks, in sectors or in one country: a retiree has no time left to average out an idiosyncratic risk.

**The bond sleeve.** This one takes the most care, because "bonds" is not one uniform block but a set of very different contracts (sovereigns, linkers, credit, rolling ETFs or target-maturity funds). The full atlas of species, duration and vehicles lives in [[bonds-in-retirement]]. Three decisions are enough in advance. **Quality** first: government bonds and investment grade only. High yield is a stock in disguise, defaulting exactly in the crashes and delivering none of the three services. **Duration** next: intermediate, 5 to 8 years, the standard compromise between cushioning power and rate risk. 2022 was a reminder of what long duration costs in an inflationary regime. And the **linked** share: linkers cover the service the nominals do not ([[inflation-linked-bonds]]).

**Rebalancing**, finally, is the third silent actor. It is what turns the allocation into a benefit: sell what went up to fund the withdrawals, buy back what fell when the bounds are hit. Practice converges on band rebalancing, plus or minus 5 absolute points around the target, rather than a strict calendar, and it uses the withdrawals themselves as the first tool for getting back to target. The exact frequency is third-order (ERN Part 39). The enemy is not the fine setting, it is failing to execute in a crash. So the rebalancing rule goes into the written plan, like the withdrawal rule ([[building-your-plan]]).

## Testing it on your plan: the allocation sweep

Everything above can be checked against your own plan, and the exercise asks for one discipline: vary the equity share and nothing else, re-simulate, and read the failure probability at each notch. Here is a typical session. Start from your real allocation. Raise the equity share from 40 to 90% in steps of 10, noting at each step the failure probability under the central model, then under sequence stress (not under the broad sample, which keeps its own 60/40 whatever your weights). You will **see** your plateau, usually flatter than you expected, and both of its edges. Then set the admissible share with your two tests, the drawdown you can live through and your withdrawal rule. Finally, look at what the surviving allocations do in the first decade, the one that decides everything ([[sequence-of-returns]]), and then in the real vintages. Look hard at what 80/20 did in 1966 and in 2000 before you sign. One caveat when you read it: the historical models replay **your** window, which has flattered stocks lately, while the broad sample tests the same flows on a domestic 60/40, whatever your allocation. The tradeoff between the two is the same as everywhere else ([[historical-vs-parametric]]).

You still need a tool that takes your portfolio as it is. The US historical replayers (cFIREsim, FICalc) work in broad asset classes over long US data, which is enough to find the plateau. A simulator that reads the portfolio holding by holding shows you more, namely what the contents of the sleeves do to the verdict. Either way the drill is the same, and a plan entered once can be replayed as often as you like.

::: exemple A plateau made visible
The plan: $1.5M, $52,000 a year with guardrails, 45 years, a pension starting in year 16. The sweep gives, central failure then under sequence stress: 30/70 gives 11% and 19% (left edge, erosion), 50/50 gives 5% and 11%, 65/35 gives 4% and 9%, 80/20 gives 4% and 9%, 95/5 gives 5% and 10% (right edge, gentle because the rule is flexible). The 50 to 90 plateau is plain to see. Then come the admission tests. The guardrail floor holds up to about 75% stocks; past that, the worst quartile of delivered spending spends years below the floor. The couple themselves have been through −35% in 2020 without selling, and that is their limit. The decision: 70/30, with a bond sleeve of 20 in intermediate nominals and 10 in linkers, band rebalancing at plus or minus 5, written into the plan. The sweep took ten minutes. The conversation about the drawdown they could live through took an evening. The right proportions, once again.
:::

## The essentials

- The curve of sustainable rate against equity share is a wide plateau (about 50 to 80%) that falls away on both sides: the serious mistake is holding too few stocks (certain erosion), not too many (expensive volatility).
- Bonds are not there to pay, but to deliver three services: cushion the crashes, fund the withdrawals in the holes, and cap the drawdowns. Those services depend on the regime (inflation breaks all three, hence linkers, gold and diversification alongside). The details on species, duration and vehicles are in [[bonds-in-retirement]].
- Inside the plateau, three dials decide: the drawdown you can live through (about −0.55 × the equity share, tested against your rule and your nerves), floor coverage (a pension is an implicit bond and frees you upward), and the withdrawal rule (proportional tolerates more stocks than fixed).
- The 100% stocks debate mostly teaches that the defensive sleeve must not be all domestic nominal bonds, and that international equity diversification is itself defensive.
- Sweep **your** plateau in ten minutes (one equity share per notch, re-simulated, read under the central model and then under sequence stress), set the share with the admission tests, and write down the ratio, the contents and the rebalancing rule. Then move on to the time dimension: [[glidepaths]].

---

## Going further

- Bengen (1996) on the optimal allocation; Trinity (1998) for the grid by allocation ([[the-trinity-study]]).
- Cederburg et al., "Beyond the Status Quo" (2023) and the replies from ERN and Kitces: the 100% stocks debate in the original ([[anarkulova-cederburg]]).
- Early Retirement Now, Parts 19-20 (allocation and glidepaths) and Part 39 (rebalancing) ([[the-ern-series]]).
- In this book: the whole rest of part V, which fills the two sleeves block by block.
