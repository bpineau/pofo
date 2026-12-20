# Bonds in retirement: types, duration, the exact job
<!-- source: obligations-en-retrait @ 9b2e6540cf1f -->

Bonds are the most misunderstood asset a retiree owns. People think they are safe, and 2022 destroyed that belief: broad investment grade indexes lost double digits, long government bonds 30% and more, worse than stocks. People think they are complicated, when the mechanics come down to two ideas. And people ask them to do a job, to pay, that is not their job in a withdrawal plan. This chapter puts all of it back in order. First the mechanics, the minimum that is enough: price and rates, duration as the unit of both risk and horizon, the yield curve, yield to maturity as the only honest expectation, and what the vehicle changes. Then the species issuer by issuer, and what each one takes under deflation and under inflation. Next come the three services a retiree wants from the bond sleeve, the decisive history of the stock-bond correlation, and the full lesson of 2022. Finally the four concrete decisions and the stable value fund, a bond substitute with unusual properties in both directions.

By the end, your bond sleeve will have a written spec instead of being "the rest" of the portfolio.

::: cle The two ideas that are enough
One. A bond's price moves **the opposite way** from rates, in proportion to its **duration** (the weighted average life of its cash flows). One point more of yield knocks roughly the duration off the price, in percent. A duration-15 bond loses about 15% when rates rise a point, and that is all of 2022. Two. The yield to maturity (YTM) quoted today is the best forecast of the total return out to the duration horizon, price moves included. Bonds are the only asset class whose expected return is printed on the label ([[expected-returns]]). Everything else, funds against individual bonds, "holding to maturity" and the rest, follows from those two ideas.
:::

## The mechanics, no more than needed

**Price, maturity and duration.** A bond is a listed loan. An issuer, government or corporation, borrows a face amount (par), pays a fixed annual coupon, and repays principal on a known date, its **maturity**. When market rates rise, those old fixed flows are worth less, so the price falls. It falls by exactly what it takes to bring the buyer's yield back to today's rate.

**Duration** is the weighted average life of all flows, coupons included, and it is what measures that sensitivity. Because coupons return part of your cash along the way, they shorten duration below maturity. A 10-year bond with a 4% coupon thus sits around duration 8. By broad category, duration runs around 2 for a short-term fund, around 7 for the standard aggregate, and between 15 and 20 for long government funds. At the extreme, a zero-coupon bond pays nothing before maturity, and its duration equals its maturity.

Duration is also, roughly, the horizon after which a single rate shock at the start fades out. Held for roughly its duration in years, a bond fund catches back up to roughly its starting YTM, as reinvested coupons at the new rates offset the initial price drop. For a rolling fund that maintains a constant duration, however, a shock arriving partway through needs a full duration all over again to heal. Hence one basic consistency rule: the sleeve's duration must stay at or below the horizon it serves (`D <= H`) for a bond held to maturity. For a constant-duration rolling fund funding a dated liability, its duration should ideally stay at or below half that horizon (roughly `D <= H/2`). Money earmarked for the next three years of withdrawals and parked in duration 15 is a bet on rates, not a reserve.

::: figure duration-choc
One point of rates, five different pains. The price moves by about the duration for every point of rate change, in both directions. Money market barely feels it, the aggregate swings plus or minus 7%, the 30-year zero plus or minus 29%. Choosing your duration means setting that dial, not forecasting rates.
:::

**The yield curve.** Line up one issuer's yields to maturity from 3 months to 30 years and you get the yield curve. Its normal shape slopes up, because the long end pays a **term premium**, compensation for locking up capital and carrying rate risk, historically 1 to 2 points at the very long end ([[risk-premia]]). It flattens or inverts when the market expects rate cuts. For a retiree the curve is a price list: maturity by maturity, it displays the exact price at which you sell the calm of short duration.

**Funds against individual bonds: what is identical and what differs.** "I hold my bond to maturity, so I never lose" is the most stubborn illusion in the asset class. Holding to maturity locks in the nominal yield you were promised. If rates have risen, you take the same loss the fund took, as an opportunity cost. You collect 2% while the market pays 4, instead of a visible drop in price. For one and the same position, final wealth is identical; only the accounting changes. Comparing an individual bond held to maturity against a rolling fund, however, is no longer a false debate. Because the fund renews its holdings to maintain a constant duration, it can finish below the hold-to-maturity bond if rates climb partway through. Both tools are legitimate for two distinct jobs. The fund serves permanent sleeves, the shock absorber you rebalance. The individual bond, or a dated-maturity ETF like iBonds or BulletShares, serves dated liabilities. That is the ladder principle, covered in [[bond-ladders]].

::: figure tenir-echeance
A seven-year bond position, a two-point rate shock in the twelfth month, and the same position under two accountings: the fund marks to market and prints an 11% fall at once (taking 36 months after the shock, to month 48, to recover its prior level), while the bond held to maturity stays at amortized cost and prints nothing, yet remains locked at 2% while the market pays 4. The band between the two curves is the same loss under its two names. At maturity the two accountings of this same position give the same number.
:::

**Rolling ETFs, target-maturity funds, zero-coupons: the vehicle changes things.** A classic bond ETF holds hundreds of issues and renews them continuously to stay inside its maturity band. Its duration therefore stays roughly **constant**: a "7 to 10 year" fund will still be a 7 to 10 year fund twenty years from now. On an upward-sloping curve, that fund adds, if the curve stays unchanged, a small **roll-down** bonus, the capital gain as a bond ages down the curve before the fund sells it. If rates rise as the forward curve priced, that bonus is absorbed.

Dated-maturity ETFs, such as iBonds, BulletShares and their equivalents, work the other way. They hold a basket maturing in the same year and then liquidate, so their duration melts down to zero. That format makes them natural rungs for a ladder.

A **zero-coupon** bond, finally, pays no coupon before final repayment. Its purchase yield is therefore locked in with no reinvestment risk on interim coupons, and its duration equals its maturity. For a 30-year zero, a one-point move in rates shifts the price by roughly 29%. That is only an average, because the move is not symmetric. Starting from a 3% yield, the price gains roughly 34% if rates fall by one point, and loses only 25% if they rise by the same amount: that is convexity. A zero-coupon bond has two legitimate uses: matching a dated expense with nothing to reinvest, or concentrating maximum deflation insurance per dollar invested ([[all-weather-portfolios]]). As a misuse, reaching for yield with long STRIPS (stripped US Treasuries, or long zero-coupon funds) cost −40 to −50% in 2022. Where pure zero-coupon funds are scarce or too volatile, long sovereign ETFs of 20 years and up, with durations of 16 to 20, deliver most of the deflation punch with less extreme whipsaw.

::: figure duration-vehicules
Remaining duration is the weighted average life of the flows still to come, which is the price's sensitivity to rates. The rolling ETF renews its band and keeps its duration forever, while the dated fund and the zero-coupon watch theirs melt to zero on the day they hand the capital back (pure arithmetic, coupon and yield set at 3%, duration measured each year after the coupon).
:::

## The species, issuer by issuer

Every bond yield is assembled from four blocks: the real risk-free rate, expected inflation, the term premium (which grows with maturity), and the **credit spread** (which pays for default risk). Each species doses them differently.

**Core sovereigns.** US Treasuries are the risk-free yardstick in dollars. German Bunds fill that role in the euro area, with French OATs paying a few tenths more (the France-Germany spread for residual fiscal and political risk), and UK gilts fill it in sterling. These are the crisis havens: when recession or panic strikes, money flows here. In the 2024 to 2026 window, core 10-year sovereigns yield roughly 1 to 2% real, about 1 to 1.5% in the euro core and closer to 2% for US Treasuries.

**Sovereigns with a spread.** Peripheral euro sovereigns such as Italian BTPs, and to a lesser extent Spanish and Portuguese debt, slip credit risk into government debt. The extra yield, 0.5 to 2 points depending on the year, pays for a real risk, seen in 2011-2012 when peripheral debt sold off in the middle of a crisis instead of cushioning it.

Watch the composition of debt-weighted euro government ETFs accordingly. They put nearly half their assets in just two issuers, roughly 25% France and 23% Italy, far from a pure AAA Bund profile. Anyone seeking maximum sovereign crisis cushioning sticks to core sovereigns, US Treasuries in dollars or AAA-AA sovereigns in euros, accepting a slightly lower yield.

**Inflation-linked bonds.** US TIPS (and their European equivalents, French OATi and OAT€i): the contract is written in real terms, principal and coupons follow the price index, and the quoted yield is a real yield guaranteed at maturity. It is the only species that covers surprise inflation, detailed in [[inflation-linked-bonds]].

**Investment grade credit.** Well-rated corporate bonds (BBB− and above) pay the sovereign yield plus 0.8 to 1.5 points of spread. That extra yield is conditional: spreads widen in recessions, right when stocks fall. Investment grade therefore cushions less well than government bonds and belongs as a moderate complement, never the core.

**High yield and exotics.** Below BBB−, the gross spread on high yield (junk) climbs to 3 to 5 points, yet defaults eat a large share of it and correlation with stocks climbs toward 0.7 in a crisis. It is a disguised equity position, never a defensive block ([[false-defensive-assets]]). Same verdict for emerging market debt and subordinated bank bonds (CoCos). By contrast, supranationals and top-rated agencies (EIB, KfW, US Treasury-backed agencies) behave much like core sovereigns.

| Species | Examples | Yield or spread | In a crisis |
|---|---|---|---|
| Core sovereigns | Treasuries, Bunds, OATs, gilts | 1 to 2% real (10-year core, 2024-2026) | Haven |
| Sovereigns with a spread | Italian BTPs, Spain, Portugal | +0.5 to 2 pts over core (by regime) | Sells off (2011-2012) |
| Inflation-linked | TIPS, OATi, OAT€i | Real yield guaranteed at maturity | Protects in inflation shock, fragile in panic |
| Investment grade credit | Corporate bonds (BBB− and above) | +0.8 to 1.5 pts over sovereigns | Cushions less well |
| High yield and exotics | Below BBB−, emerging, CoCos | +3 to 5 pts before defaults | Falls with stocks (correlation ~0.7) |

::: figure obligations-rendements
What each species pays, in real terms and in ballpark numbers (the 2024-2026 window, [[expected-returns]]). Going down the list you first add duration (the term premium), then credit (the spread). Every notch of extra yield is paid for, in rate risk first, in correlation to stocks second. The high end of the range is never free.
:::

## Inflation, deflation: what each species takes

Two textbook shocks organize bond behavior ([[market-regimes]]). First, the **deflationary shock**, as in 2008 or 2020: central banks cut rates, and quality nominals gain in proportion to their duration (+8% for the aggregate in 2008, +25% and more for long US Treasuries). Credit moves the opposite way: spreads widen and high yield lost roughly 25% in 2008, alongside stocks. Inflation-linked bonds hit a temporary air pocket in a liquidity panic. In autumn 2008, TIPS real yields briefly spiked, dragging TIPS funds down before they rebounded in late 2008 and 2009; across the episode as a whole, linkers still come out far more neutral than long nominals.

Second, the **inflation shock** (1973 or 2022): rates jump, and every nominal bond loses its duration multiplied by the rise in yields. Short bonds have an escape hatch because maturing holdings reinvest rapidly at the new yields; long bonds absorb the full hit (−30 to −40% for durations of 15 and up in 2022) and take years to recover in real terms. Only short linkers cross without a major break ([[inflation-linked-bonds]]), while credit takes both duration pain and recession risk. No species wins in both shocks: long duration is deflation insurance, the linker is inflation insurance, and short duration is the compromise that survives both.

::: figure obligations-regimes
Five species, two shocks, no double winner (stylized real returns over the year of the shock, 2008 for deflation, 2022 for inflation). Long nominals shine in deflation and sink in a rate shock. Short linkers protect purchasing power across an inflationary regime, even though a sudden jump in real rates dents them temporarily in a single year. Credit loses on both sides, through the spread in a recession and through duration in inflation.
:::


## The three services, and what each one needs to work

The retiree's bond sleeve delivers three services ([[stock-bond-allocation]]), and each has its regime conditions ([[market-regimes]]).

**Service 1: cushioning stock crashes.** It works when the crash is a growth shock, a recession or a panic. Central banks cut rates and bonds rise. That is what happened in 2000-2002, in 2020, and in 2008: that year, while stocks fell 40%, the aggregate gained 8% and long government bonds gained 25%. It breaks when the shock is inflation. Rates rise and bonds fall alongside stocks, as in 1973-74 and in 2022. The service is conditional on the regime, and its power grows with duration. Hence a dose of long bonds held as explicit deflation insurance ([[defensive-assets]]).

**Service 2: funding withdrawals through the holes.** This is the logistics service. While stocks recover, which takes anywhere from one to seven years ([[market-regimes]]), the withdrawals come out of the bond sleeve, which is flat or up. This is funding the withdrawal by selling the overweight ([[fixed-inflation-adjusted-withdrawal]]), and the real mechanism behind the bucket intuition ([[the-bucket-strategy]]). It demands quality (see below) and a short to intermediate duration, because the sleeve has to be stable at the moment you spend it.

**Service 3: capping total volatility.** This is the statistical service. It brings the portfolio's drawdown back inside what your rule and your nerves can hold ([[stock-bond-allocation]]). It works by plain dilution, even when the correlation is unhelpful, because a sleeve at 4% volatility always dilutes one at 16%. But it works twice as well when the correlation is negative. Which brings us to the parameter at the center of everything.

**The stock-bond correlation, a story in three acts.** Before 2000 it was positive on average. The world lived under the threat of inflation, and bad inflation news hit both assets at once. From 2000 to 2021 it turned negative. The world was disinflationary, the bad news was growth shocks, and growth shocks are good for bonds. That was the golden age of the 60/40, when the bond was perfect insurance and got paid for it. Since 2022 it has turned positive in episodes, following the inflation regime. Research has identified what drives it: the inflation regime itself. When inflation is low and stable, the correlation is negative; when it is high or uncertain, it is positive. The practical consequence is large. The insurance quality of your bond sleeve is not a constant you can copy out of the 2000-2020 backtests. It depends on the world you land in. Hence the backups in the table of defenses, gold, linkers (inflation-linked bonds) and trend, for the worlds where the bond sleeve is not there ([[defensive-assets]]).

::: figure correl-sign
The rolling correlation between stocks and bonds is not a constant. It changes **sign** with the inflation regime. Positive through the inflationary years of the 1970s and 1980s, it turns clearly negative from 2000 to 2021, the golden age of the 60/40, when bonds cushioned the crashes. Then it goes positive again in 2022, when stocks and bonds fall together. So the insurance quality of the bond sleeve is never a given. It depends on the world.
:::

::: attention 2022, the year that taught the lesson
Read 2022 again with the grid in hand. Inflation at 8 to 10%, policy rates off the floor and up several points in eighteen months. Duration 7 lost in the teens, duration 15 and up lost 30 to 40%. Stocks fell 15 to 20% at the same time, the signature of a positive correlation. Long linkers fell too, because real rates were rising ([[inflation-linked-bonds]]). Only three assets held up better. Money market funds quickly lifted their nominal yield as rates climbed, even though their real return stayed negative in 2022 as inflation outran cash. Gold was flat in nominal dollars and near 0% real in euros, before moving on to record highs. Only managed futures posted strong gains, at +20 to +30% nominal by selling the bond downtrend ([[managed-futures]]). A "prudent" 60/40 retiree lived through the worst real year of the half century. Not through bad luck, but because the entire defensive sleeve was betting on a single regime. The doctrine of this whole part of the book, diversify your defenses by regime, is the lesson of 2022. Putting it in place cost about a point of expected return in 2021; skipping it cost fifteen points of portfolio.
:::

## The four decisions

**1. Quality: government and investment grade, full stop.** The core stays Treasuries and quasi-sovereigns. Investment grade credit is acceptable in moderate size, since it adds 0.5 to 1 point of extra yield, net of defaults, for a limited increase in crisis correlation. High yield delivers none of the three services: it is an equity position in disguise, and one taxed as ordinary income at that ([[defensive-assets]]). No indulgence for complexity: emerging market debt, subordinated bank debt and CoCos stay outside a retiree's spec.

**2. Duration: by service, not by a view on rates.** Each service sets its own horizon, so its own duration, and the grid at the end of the chapter fixes them block by block. Most of the work happens in intermediate, the compromise between cushioning power and rate risk, with the broad aggregate or a 5 to 10 year government fund. The long dose stays optional and deliberate ([[all-weather-portfolios]]). The same rule decides the cautious sleeve of a glide path, which exists to be spent over the first ten years of retirement ([[glidepaths]]). What you do not do is steer duration off rate forecasts. The rate market is the most efficient in the world, and your view has no edge in it ([[simulator-traps]] shows that timing destroys value everywhere).

**3. The linked share: 25 to 50% of the sleeve.** Linkers cover the service the nominals never deliver, inflation by surprise. The chapter devoted to them takes apart the vehicle and the traps ([[inflation-linked-bonds]]). The split rule is simple. The more of your floor the portfolio funds, and so the longer the uncovered phase, the higher the linked share goes.

**4. Currency: home, or hedged.** The bond service is a stability service. An unhedged foreign bond stacks the currency's volatility (8 to 10%) on top of its own. It no longer delivers service 2 or service 3. Simple rule: hold the bond sleeve in your own currency, or hedged into it. In a hedged share class, the hedge turns the foreign bond's yield into your home short rate plus the slope of the foreign yield curve, minus roughly 0.2 to 0.3% a year of friction. On a normal upward-sloping curve, the short-rate differential is roughly offset by the foreign debt's higher yield. When the foreign curve is deeply inverted, however, as the US curve was in 2023-2024 for a euro investor, the hedging cost eats more than the extra long yield: a hedged foreign bond can then yield less than domestic sovereigns, or even home cash. Take the portfolio's currency exposure on the equity side, where it cushions ([[international-diversification]]).

## The stable value fund, in its right place

One vehicle deserves a section of its own, because nothing else on the menu behaves like it: the stable value fund offered inside many workplace plans. It is a managed bond portfolio wrapped by an insurer, who guarantees the principal and smooths the yield out of its own reserves (check the wrap fees, which reduce the credited rate on newer contracts). Its virtues for a retiree are real: its reported volatility is zero, which makes it the natural home of the cash buffer ([[cash-buffer]]) and of the short sleeve, delivering service 2 with no price risk at all in a tax-deferred account.

Its limits are the mirror image. The credited rate follows market rates with years of delay, the time it takes the underlying bond book to turn over, so it lagged by a point or two through the whole climb of 2022 to 2024. A stable value fund also has no crisis convexity and cannot jump 20% in a deflation, which rules out service 1 in the insured version.

Finally, the guarantee rests on the insurer or wrap providers behind the contract, not FDIC insurance, and on plan rules that can restrict or delay transfers in extreme conditions, such as equity-wash clauses or market-value adjustments on plan exit. That argues against overweighting it or relying on a single insurer. Its right place is clear: stable value beats money market funds and short duration for the same job, up to roughly half the bond sleeve. It replaces neither the long duration that insures against deflation nor the linkers. Where no such fund is on offer, money market funds and T-bills fill the same slot.

## The spec, in one grid

Here is the opening promise, written down. One line per building block, with the service it delivers, the horizon over which it delivers it, the regime that puts it out of action, and the share it takes. Shares are counted over the bond sleeve alone; gold and the other defenses belong to the table of roles ([[defensive-assets]]).

| Block | Service | Duration | What breaks it | Share |
|---|---|---|---|---|
| Stable value, money market | 2, withdrawals in the holes | 0 to 0.2 (effective 0) | Falling behind rising rates | Up to 50% |
| Intermediate Treasuries | 3, and 1 in disinflation | 5 to 8 | An inflation shock | The remainder |
| Long Treasuries | 1, deflation insurance | 15 to 20 | An inflation shock, amplified | 10 to 20% |
| Short TIPS | Inflation by surprise | 3 to 5 | Rising real rates | 25 to 50% |
| Investment grade credit | 3, plus some yield | The core's | A severe recession | Moderate size |
| High yield, emerging, CoCos | None | Not applicable | Any recession | 0% |

The duration column is what makes the grid executable. It ties each block to the horizon of its use, and that consistency, not a view on rates, is what decides what you buy.

::: exemple A bond sleeve, written down
The plan: $1.6M, 65% stocks, 35% defensive, a 14-year uncovered phase. The defensive sleeve fills the grid service by service, in points of portfolio. Buffer and near-term withdrawals, 8% in stable value and T-bills (service 2, no volatility). Cushioning core, 12% in government bonds of 5 to 8 years (service 3, and service 1 in a disinflationary regime). Deflation insurance, 4% in government bonds of 15 years and up (service 1 in its powerful form, a deliberate dose). Inflation line, 8% in short linkers plus 3% in gold ([[inflation-linked-bonds]], [[gold-in-retirement]]). Checked in simulation against the same allocation held as "35% aggregate", the central case comes out the same, failure is 1.2 points lower under sequence stress, and the 1973 vintage gets through (the broad sample, which keeps its own 60/40, cannot measure this change). The sleeve has a spec, and every holding a job. That is all "bonds" ever meant.
:::

## The essentials

- Two ideas are enough: price ≈ −duration × the change in rates, and today's YTM = the expected return out to the duration horizon. Bonds are the only asset with their expectation printed on the label. "Holding to maturity" locks in the promised nominal yield without erasing the opportunity cost of rising rates. A constant-duration rolling fund also stays exposed to later rate shocks if its duration exceeds half your horizon.
- Three services (cushion the crashes, fund the withdrawals in the holes, cap the volatility), all conditional on the regime. The stock-bond correlation follows the inflation regime (negative from 2000 to 2021, positive before it and since 2022). Do not copy the backtests of the golden age.
- Four decisions, one grid line each: quality (government or investment grade, never high yield), duration by service, the linked share, and currency. That last one is not negotiable. The bond sleeve is held in your own currency or hedged into it, and the currency exposure is taken on the equity side.
- Stable value beats money market and short duration for the same job (guarantee, smoothing, tax deferral), but it replaces neither crisis convexity nor the linkers. Up to half the sleeve, no further.
- 2022 is the lesson to frame. A one-regime defensive sleeve costs fifteen points the year its regime breaks. Defense gets diversified ([[defensive-assets]]), and a simulator puts it to the test on the inflationary vintages.

---

## Going further

- Ilmanen, *Expected Returns*, the chapters on rates and the term premium: the reference on what bonds really pay.
- The research on the stock-bond correlation and the inflation regime (AQR, "A Changing Stock-Bond Correlation", and the BIS work): the central parameter, documented.
- Early Retirement Now, Part 21 (bonds and the mortgage) and the allocation analyses ([[the-ern-series]]).
- In this book: [[inflation-linked-bonds]] and [[bond-ladders]] (the two direct companions), [[defensive-assets]] (the table of roles), [[stock-bond-allocation]] (the ratio).
