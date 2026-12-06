package metrics_test

import (
	"fmt"
	"math"
	"time"

	"github.com/bpineau/pofo/pkg/metrics"
)

// Compute derives every statistic from a series of dated values.
func ExampleCompute() {
	start := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	dates := make([]time.Time, 5)
	for i := range dates {
		dates[i] = start.AddDate(0, 0, i)
	}
	stats, err := metrics.Compute(dates, []float64{100, 110, 99, 104, 108})
	if err != nil {
		panic(err)
	}
	fmt.Printf("MaxDrawdown: %.1f %%\n", stats.MaxDrawdown*100)
	fmt.Printf("TTR: %d days (ongoing: %v)\n", stats.TTRDays, stats.TTROngoing)
	// Output:
	// MaxDrawdown: -10.0 %
	// TTR: 3 days (ongoing: true)
}

// DrawdownEpisodes dates every peak-to-trough-to-recovery fall; MaxDrawdown
// is the deepest of them, and an episode not recovered by the end is Ongoing.
func ExampleDrawdownEpisodes() {
	start := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	values := []float64{100, 90, 100, 105, 80, 95, 110, 104}
	dates := make([]time.Time, len(values))
	for i := range dates {
		dates[i] = start.AddDate(0, i, 0)
	}
	for _, e := range metrics.DrawdownEpisodes(dates, values) {
		fmt.Printf("peak %s, trough %s, %+.0f %%, ongoing %v\n",
			e.PeakDate.Format("2006-01"), e.TroughDate.Format("2006-01"), e.Depth*100, e.Ongoing)
	}
	worst := metrics.MaxDrawdown(dates, values)
	fmt.Printf("deepest: %+.0f %%, recovered %s\n", worst.Depth*100, worst.RecoverDate.Format("2006-01"))
	// Output:
	// peak 2020-01, trough 2020-02, -10 %, ongoing false
	// peak 2020-04, trough 2020-05, -24 %, ongoing false
	// peak 2020-07, trough 2020-08, -5 %, ongoing true
	// deepest: -24 %, recovered 2020-07
}

// Compute annualizes at the series' own cadence: a monthly index is read at
// twelve periods a year, so a 3 % monthly standard deviation is a 10.4 %
// annual volatility, not the 47.6 % a fixed 252-day factor would claim.
func ExampleCompute_monthly() {
	var dates []time.Time
	var values []float64
	v := 100.0
	for m := range 120 { // ten years of month-end closes
		dates = append(dates, time.Date(2010, time.Month(m+2), 0, 0, 0, 0, 0, time.UTC))
		values = append(values, v)
		if m%2 == 0 {
			v *= 1.03
		} else {
			v *= 0.97
		}
	}
	stats, err := metrics.Compute(dates, values)
	if err != nil {
		panic(err)
	}
	fmt.Printf("%.0f periods a year, volatility %.1f %%/yr\n", stats.PeriodsPerYear, stats.Volatility*100)
	// Output:
	// 12 periods a year, volatility 10.4 %/yr
}

// PeriodsPerYear reads a series' cadence off its dates: trading days,
// holidays included, snap to 252; a weekly NAV reads 52.
func ExamplePeriodsPerYear() {
	var daily, weekly []time.Time
	for d := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC); d.Year() == 2024; d = d.AddDate(0, 0, 1) {
		if wd := d.Weekday(); wd != time.Saturday && wd != time.Sunday && d.YearDay() != 1 {
			daily = append(daily, d) // weekdays, New Year's Day off
		}
		if d.Weekday() == time.Friday {
			weekly = append(weekly, d)
		}
	}
	fmt.Println(metrics.PeriodsPerYear(daily), metrics.PeriodsPerYear(weekly))
	// Output:
	// 252 52
}

// QuantilesInPlace reads order statistics without cloning the caller's scratch
// slice, reordering it in place instead.
func ExampleQuantilesInPlace() {
	scratch := []float64{40, 10, 50, 20, 30}
	q := metrics.QuantilesInPlace(scratch, 0.25, 0.50, 0.75)
	fmt.Printf("p25=%.0f p50=%.0f p75=%.0f\n", q[0], q[1], q[2])
	// Output:
	// p25=20 p50=30 p75=40
}

// CWARP scores whether overlaying an asset on a replacement portfolio (here
// equity beta) improves its risk-adjusted returns. An anti-correlated sleeve
// with positive carry scores above zero.
func ExampleCWARP() {
	equity := make([]float64, 250)
	diversifier := make([]float64, 250)
	for i := range equity {
		equity[i] = 0.001 + 0.006*math.Sin(float64(i)*0.3)
		if i >= 100 && i < 115 {
			equity[i] = -0.010 // a drawdown
		}
		diversifier[i] = -equity[i] + 0.0007 // hedge plus carry
	}
	score, ok := metrics.CWARP(diversifier, equity, metrics.TradingDaysPerYear, metrics.CWARPParams{})
	fmt.Printf("improves the portfolio: %v\n", ok && score > 0)
	// Output:
	// improves the portfolio: true
}

// ReturnToMaxDrawdown is the Calmar-style ratio of annualized growth to the
// worst peak-to-trough loss, the return-to-drawdown building block CWARP and
// the optimizer reuse.
func ExampleReturnToMaxDrawdown() {
	returns := make([]float64, 250)
	for i := range returns {
		returns[i] = 0.002 // steady gains…
		if i >= 100 && i < 110 {
			returns[i] = -0.02 // …interrupted by a drawdown
		}
	}
	r, ok := metrics.ReturnToMaxDrawdown(returns, 0, metrics.TradingDaysPerYear)
	fmt.Printf("defined: %v, positive: %v\n", ok, r > 0)
	// Output:
	// defined: true, positive: true
}

// Ulcer measures how painful the drawdowns were (depth and duration), and
// WorstRollingReturn the worst outcome over any window of the given length:
// the two underwater-robustness quantities the decumulation-minded optimizer
// objectives (min-ulcer, max-worst-5y) target.
func ExampleUlcer() {
	returns := make([]float64, 300)
	for i := range returns {
		returns[i] = 0.001
		if i >= 100 && i < 130 {
			returns[i] = -0.01 // a prolonged drawdown
		}
	}
	worst, _ := metrics.WorstRollingReturn(returns, 252, metrics.TradingDaysPerYear)
	fmt.Printf("Ulcer > 0: %v, worst 1y return negative: %v\n",
		metrics.Ulcer(returns) > 0, worst < 0)
	// Output:
	// Ulcer > 0: true, worst 1y return negative: true
}

// RollingCAGRs dates every holding period, so the worst one says when it
// started, and a custom count reads the share of windows that lost money.
func ExampleRollingCAGRs() {
	// Yearly closes through a bust and a recovery.
	var dates []time.Time
	for y := 2000; y <= 2006; y++ {
		dates = append(dates, time.Date(y, 12, 31, 0, 0, 0, 0, time.UTC))
	}
	values := []float64{100, 110, 55, 60, 110, 121, 133}

	windows := metrics.RollingCAGRs(dates, values, 2)
	worst, lost := windows[0], 0
	for _, w := range windows {
		if w.CAGR < worst.CAGR {
			worst = w
		}
		if w.CAGR < 0 {
			lost++
		}
	}
	fmt.Printf("%d two-year windows, %d lost money; the worst ran %d to %d at %.1f %%/yr\n",
		len(windows), lost, worst.Start.Year(), worst.End.Year(), worst.CAGR*100)
	// Output:
	// 5 two-year windows, 2 lost money; the worst ran 2001 to 2003 at -26.2 %/yr
}

// Beta regresses a series' daily returns on a benchmark's, matching
// observations by date.
func ExampleBeta() {
	start := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	n := 40
	dates := make([]time.Time, n)
	bench := make([]float64, n)
	port := make([]float64, n)
	bench[0], port[0] = 100, 100
	for i := 1; i < n; i++ {
		dates[i-1] = start.AddDate(0, 0, i-1)
		r := 0.01 * float64(i%5-2)
		bench[i] = bench[i-1] * (1 + r)
		port[i] = port[i-1] * (1 + 2*r) // exactly twice the benchmark
	}
	dates[n-1] = start.AddDate(0, 0, n-1)
	beta, ok := metrics.Beta(dates, port, dates, bench)
	fmt.Printf("beta=%.1f ok=%v\n", beta, ok)
	// Output:
	// beta=2.0 ok=true
}

// TWR neutralizes external flows: a deposit is not performance. Here the
// market gains 10 % on day 2, then a 100 deposit lands on day 3: the
// money-agnostic return stays +10 %.
func ExampleTWR() {
	d0 := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	dates := []time.Time{d0, d0.AddDate(0, 0, 1), d0.AddDate(0, 0, 2)}
	values := []float64{100, 110, 210}
	flows := []metrics.Flow{{Date: dates[2], Amount: 100}}
	twr, ok := metrics.TWR(dates, values, flows)
	fmt.Printf("ok=%v TWR=%.1f %%\n", ok, twr*100)
	// Output:
	// ok=true TWR=10.0 %
}

// FlowIndex is the series a scope with flows is measured on. Selling half of
// a line that stays flat halves its value and loses nothing: the index stays
// at 1, and the -10 % day after it is the only drawdown. The sale is booked at
// the day's close, so the whole line earned that day before half of it left.
func ExampleFlowIndex() {
	d0 := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	dates := []time.Time{d0, d0.AddDate(0, 0, 1), d0.AddDate(0, 0, 2), d0.AddDate(0, 0, 3)}
	values := []float64{100, 100, 50, 45}
	flows := []metrics.Flow{{Date: dates[2], Amount: -50}}
	index := metrics.FlowIndex(dates, values, flows)
	fmt.Printf("index %.2f, drawdown on the index %.0f %%, on the value %.0f %%\n",
		index, metrics.MaxDrawdown(dates, index).Depth*100, metrics.MaxDrawdown(dates, values).Depth*100)
	// Output:
	// index [1.00 1.00 1.00 0.90], drawdown on the index -10 %, on the value -55 %
}

// IRR weighs each cash flow by its date: money invested early counts more
// than money added late. Flows are signed from the investor's standpoint
// (negative going in, positive coming out).
func ExampleIRR() {
	d0 := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	dates := []time.Time{d0, d0.AddDate(1, 0, 0)}
	flows := []float64{-1000, -1000} // initial capital, then one contribution
	irr, ok := metrics.IRR(dates, flows, d0.AddDate(2, 0, 0), 2200)
	fmt.Printf("ok=%v IRR=%.1f %%/yr\n", ok, irr*100)
	// Output:
	// ok=true IRR=6.5 %/yr
}

func ExampleTopK() {
	// The worst 20 % of a set of drawdowns, as a conditional-tail statistic
	// reads them: the largest values first.
	dds := []float64{0.12, 0.41, 0.07, 0.33, 0.19, 0.05, 0.28, 0.16, 0.22, 0.09}
	worst := metrics.TopK(dds, 2)
	fmt.Printf("worst two: %.2f %.2f\n", worst[0], worst[1])
	// Output:
	// worst two: 0.41 0.33
}

// LowestK returns positions, smallest value first, so the worst months can
// be dated and read on other series.
func ExampleLowestK() {
	months := []string{"2022-01", "2022-02", "2022-03", "2022-04", "2022-05", "2022-06"}
	r := []float64{-0.05, -0.03, 0.03, -0.08, 0.00, -0.08}
	for _, t := range metrics.LowestK(r, 3) {
		fmt.Printf("%s %+.0f %%\n", months[t], r[t]*100)
	}
	// Output:
	// 2022-04 -8 %
	// 2022-06 -8 %
	// 2022-01 -5 %
}

// Regress fits a fund's monthly returns on its index and a currency: the
// fund tracks the index, is half exposed to the currency, and loses a
// little every month; the regression finds all three.
func ExampleRegress() {
	var fund, index, fx []float64
	for t := range 60 {
		i := 0.04 * math.Sin(float64(t)*0.9)
		c := 0.02 * math.Cos(float64(t)*1.7)
		noise := 0.002 * math.Sin(float64(t)*2.9+1)
		fund = append(fund, -0.001+1.0*i+0.5*c+noise)
		index, fx = append(index, i), append(fx, c)
	}
	reg, err := metrics.Regress(fund, index, fx)
	if err != nil {
		panic(err)
	}
	fmt.Printf("beta index %.2f, beta fx %.2f, R2 %.3f\n", reg.Betas[0].Value, reg.Betas[1].Value, reg.R2)
	fmt.Printf("alpha %.1f %%/yr (t %.1f), tracking error %.1f %%/yr\n",
		reg.AnnualAlpha(12)*100, reg.Alpha.T, reg.AnnualResidualVol(12)*100)
	// Output:
	// beta index 1.00, beta fx 0.50, R2 0.998
	// alpha -1.2 %/yr (t -5.4), tracking error 0.5 %/yr
}

func ExampleQuantiles() {
	xs := []float64{5, 1, 4, 2, 3}
	q := metrics.Quantiles(xs, 0.05, 0.50, 0.95)
	fmt.Printf("p5=%.1f p50=%.1f p95=%.1f\n", q[0], q[1], q[2])
	// Output:
	// p5=1.2 p50=3.0 p95=4.8
}

// Corr is the Pearson correlation of two samples, here the daily returns of
// two assets on one calendar.
func ExampleCorr() {
	a := []float64{0.010, -0.020, 0.015, 0.003, -0.007}
	b := []float64{0.020, -0.010, 0.010, 0.000, -0.012}
	fmt.Printf("corr=%.2f\n", metrics.Corr(a, b))
	// Output:
	// corr=0.84
}

// CorrelationMatrix reads [asset][period] returns on one calendar, the shape
// marketdata.Aligned.Returns produces.
func ExampleCorrelationMatrix() {
	returns := [][]float64{
		{0.010, -0.020, 0.015, 0.003, -0.007}, // equity
		{0.020, -0.010, 0.010, 0.000, -0.012}, // more equity
		{-0.005, 0.010, 0.002, -0.004, 0.006}, // a hedge
	}
	corr, err := metrics.CorrelationMatrix(returns)
	if err != nil {
		panic(err)
	}
	for _, row := range corr {
		fmt.Printf("%5.2f %5.2f %5.2f\n", row[0], row[1], row[2])
	}
	// Output:
	//  1.00  0.84 -0.77
	//  0.84  1.00 -0.77
	// -0.77 -0.77  1.00
}

// Covariance is per period: scale by 252 to annualize a daily one. The
// square root of the diagonal is then each asset's annualized volatility.
func ExampleCovariance() {
	returns := [][]float64{
		{0.010, -0.020, 0.015, 0.003, -0.007},
		{0.020, -0.010, 0.010, 0.000, -0.012},
	}
	cov, err := metrics.Covariance(returns)
	if err != nil {
		panic(err)
	}
	fmt.Printf("annualized vols: %.1f %% %.1f %%\n",
		math.Sqrt(cov[0][0]*252)*100, math.Sqrt(cov[1][1]*252)*100)
	fmt.Printf("annualized covariance: %.5f\n", cov[0][1]*252)
	// Output:
	// annualized vols: 22.2 % 21.5 %
	// annualized covariance: 0.03984
}

// CalendarReturns is the "annual returns" row: each calendar year's return,
// the first one flagged Partial because the series starts mid-year.
func ExampleCalendarReturns() {
	dates := []time.Time{
		time.Date(2021, 7, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2021, 12, 31, 0, 0, 0, 0, time.UTC),
		time.Date(2022, 6, 30, 0, 0, 0, 0, time.UTC),
		time.Date(2022, 12, 30, 0, 0, 0, 0, time.UTC),
		time.Date(2023, 3, 15, 0, 0, 0, 0, time.UTC),
	}
	values := []float64{100, 108, 90, 81, 89.1}
	years, err := metrics.CalendarReturns(dates, values, 12)
	if err != nil {
		panic(err)
	}
	for _, y := range years {
		fmt.Printf("%d: %+.1f %% (to %s, partial %v)\n",
			y.End.Year(), y.Return*100, y.End.Format(time.DateOnly), y.Partial)
	}
	// Output:
	// 2021: +8.0 % (to 2021-12-31, partial true)
	// 2022: -25.0 % (to 2022-12-30, partial false)
	// 2023: +10.0 % (to 2023-03-15, partial false)
}

// RollingBeta reads how a series' sensitivity to its benchmark evolves: here
// a sleeve that doubles its benchmark every day reads 2 in every window.
func ExampleRollingBeta() {
	start := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	n := 3 * 365
	dates := make([]time.Time, n)
	bench, sleeve := make([]float64, n), make([]float64, n)
	bench[0], sleeve[0] = 100, 100
	dates[0] = start
	for i := 1; i < n; i++ {
		dates[i] = start.AddDate(0, 0, i)
		r := 0.01 * math.Sin(float64(i))
		bench[i] = bench[i-1] * (1 + r)
		sleeve[i] = sleeve[i-1] * (1 + 2*r)
	}
	ends, betas, ok := metrics.RollingBeta(dates, sleeve, dates, bench, 1)
	fmt.Printf("ok=%v first window ends %s, beta %.2f; last %.2f\n",
		ok, ends[0].Format(time.DateOnly), betas[0], betas[len(betas)-1])
	// Output:
	// ok=true first window ends 2021-01-01, beta 2.00; last 2.00
}

// RollingCorr shows a diversifier's correlation drifting from one regime to
// the other: moving with the benchmark for two years, against it after.
func ExampleRollingCorr() {
	start := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	n := 4 * 365
	dates := make([]time.Time, n)
	bench, fund := make([]float64, n), make([]float64, n)
	bench[0], fund[0] = 100, 100
	dates[0] = start
	for i := 1; i < n; i++ {
		dates[i] = start.AddDate(0, 0, i)
		r := 0.01 * math.Sin(float64(i))
		sign := 1.0
		if i >= 2*365 {
			sign = -1
		}
		bench[i] = bench[i-1] * (1 + r)
		fund[i] = fund[i-1] * (1 + sign*r)
	}
	_, corrs, _ := metrics.RollingCorr(dates, fund, dates, bench, 1)
	fmt.Printf("first window %.2f, last window %.2f\n", corrs[0], corrs[len(corrs)-1])
	// Output:
	// first window 1.00, last window -1.00
}

// VaR reads a return sample's tail as a positive loss: at 95 %, the daily
// loss exceeded on one day in twenty.
func ExampleVaR() {
	daily := []float64{
		0.004, -0.012, 0.007, 0.001, -0.021, 0.009, -0.003, 0.012, -0.006, 0.002,
		-0.015, 0.005, 0.011, -0.008, 0.003, -0.030, 0.006, -0.001, 0.008, -0.004,
	}
	v, ok := metrics.VaR(daily, 0.95)
	fmt.Printf("ok=%v 1-day VaR 95 %% = %.3f %%\n", ok, v*100)
	// Output:
	// ok=true 1-day VaR 95 % = 2.145 %
}

// CVaR (expected shortfall) is the mean loss at or beyond VaR, always at
// least as large: the size of a bad day once one happens.
func ExampleCVaR() {
	daily := []float64{
		0.004, -0.012, 0.007, 0.001, -0.021, 0.009, -0.003, 0.012, -0.006, 0.002,
		-0.015, 0.005, 0.011, -0.008, 0.003, -0.030, 0.006, -0.001, 0.008, -0.004,
	}
	cv, ok := metrics.CVaR(daily, 0.95)
	fmt.Printf("ok=%v 1-day CVaR 95 %% = %.3f %%\n", ok, cv*100)
	// Output:
	// ok=true 1-day CVaR 95 % = 3.000 %
}

// TrackingError is the annualized volatility of one return column minus
// another: here a replica that lags its index by a basis point on some
// months and leads it on others.
func ExampleTrackingError() {
	index := []float64{0.012, -0.020, 0.031, 0.004, -0.007, 0.015}
	replica := []float64{0.011, -0.019, 0.030, 0.005, -0.008, 0.015}
	fmt.Printf("%.2f %%/yr\n", metrics.TrackingError(replica, index, 12)*100)
	// Output:
	// 0.34 %/yr
}

// Track reads a replica against its index in one call: it moves with the
// index almost exactly, and trails it by about a fifth of a point a year,
// which six months cannot tell from zero (the difference is well inside two
// standard errors).
func ExampleTrack() {
	index := []float64{0.012, -0.020, 0.031, 0.004, -0.007, 0.015}
	replica := []float64{0.011, -0.019, 0.030, 0.005, -0.008, 0.015}
	t, err := metrics.Track(replica, index, 12)
	if err != nil {
		panic(err)
	}
	fmt.Printf("corr %.3f, beta %.2f, tracking error %.2f %%/yr\n", t.Corr, t.Beta, t.TrackingError*100)
	fmt.Printf("difference %+.2f pt/yr, standard error %.2f\n", t.Difference*100, t.DifferenceSE()*100)
	// Output:
	// corr 0.999, beta 0.97, tracking error 0.34 %/yr
	// difference -0.20 pt/yr, standard error 0.48
}

// LeadLagGaps forgives a one-session clock difference: a Xetra line that
// books each of New York's moves a session late disagrees with the index by
// two points and more on the days of the big move, and by nothing once the
// clock is allowed for. The last session is a real disagreement and stays
// one.
func ExampleLeadLagGaps() {
	index := []float64{0.001, 0.022, -0.004, 0.003, 0.010}
	xetra := []float64{0.000, 0.001, 0.022, -0.004, 0.030}
	for t, g := range metrics.LeadLagGaps(xetra, index) {
		fmt.Printf("session %d: |a-b| %.1f pt, forgiven %.1f pt\n", t, math.Abs(xetra[t]-index[t])*100, g*100)
	}
	// Output:
	// session 0: |a-b| 0.1 pt, forgiven 0.1 pt
	// session 1: |a-b| 2.1 pt, forgiven 0.0 pt
	// session 2: |a-b| 2.6 pt, forgiven 0.0 pt
	// session 3: |a-b| 0.7 pt, forgiven 0.0 pt
	// session 4: |a-b| 2.0 pt, forgiven 2.0 pt
}
