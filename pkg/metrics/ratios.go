package metrics

import "math"

// LogReturns computes continuously compounded (logarithmic) returns between
// consecutive positive values: ln(values[i] / values[i-1]). Non-positive or
// non-finite adjacent values yield NaN for that step. Returns nil for fewer
// than two values.
func LogReturns(values []float64) []float64 {
	if len(values) < 2 {
		return nil
	}
	out := make([]float64, len(values)-1)
	for i := 1; i < len(values); i++ {
		a, b := values[i-1], values[i]
		if a > 0 && b > 0 && !isNaNOrInf(a) && !isNaNOrInf(b) {
			out[i-1] = math.Log(b / a)
		} else {
			out[i-1] = math.NaN()
		}
	}
	return out
}

// Omega returns the Keating-Shadwick Omega ratio of per-period simple returns
// (as fractions) at per-period threshold (also a fraction): the sum of gains
// above threshold divided by the sum of shortfalls below threshold. Values
// above 1 indicate more upside than downside relative to threshold. Returns
// NaN when returns is empty, threshold or any return is non-finite, or no
// return falls below threshold.
func Omega(returns []float64, threshold float64) float64 {
	if len(returns) == 0 || isNaNOrInf(threshold) {
		return math.NaN()
	}
	var up, down float64
	for _, r := range returns {
		if isNaNOrInf(r) {
			return math.NaN()
		}
		if d := r - threshold; d > 0 {
			up += d
		} else if d < 0 {
			down += -d
		}
	}
	if down == 0 {
		return math.NaN()
	}
	return up / down
}

// GainToPain returns Schwager's gain-to-pain ratio of per-period simple
// returns (as fractions): the sum of all returns divided by the absolute sum
// of negative returns. Returns NaN when returns is empty, any return is
// non-finite, or there are no negative returns.
func GainToPain(returns []float64) float64 {
	if len(returns) == 0 {
		return math.NaN()
	}
	var sum, pain float64
	for _, r := range returns {
		if isNaNOrInf(r) {
			return math.NaN()
		}
		sum += r
		if r < 0 {
			pain += -r
		}
	}
	if pain == 0 {
		return math.NaN()
	}
	return sum / pain
}

// WinRate summarizes the sign distribution of per-period simple returns (as
// fractions): winRate is the fraction of strictly positive periods in [0,1],
// avgWin is the mean of strictly positive returns, and avgLoss is the mean of
// strictly negative returns (negative). Any undefined component (empty or
// non-finite sample, no wins, or no losses) is NaN.
func WinRate(returns []float64) (winRate, avgWin, avgLoss float64) {
	if len(returns) == 0 {
		return math.NaN(), math.NaN(), math.NaN()
	}
	var wins, losses int
	var sumWin, sumLoss float64
	for _, r := range returns {
		if isNaNOrInf(r) {
			return math.NaN(), math.NaN(), math.NaN()
		}
		switch {
		case r > 0:
			wins++
			sumWin += r
		case r < 0:
			losses++
			sumLoss += r
		}
	}
	winRate = float64(wins) / float64(len(returns))
	avgWin = math.NaN()
	if wins > 0 {
		avgWin = sumWin / float64(wins)
	}
	avgLoss = math.NaN()
	if losses > 0 {
		avgLoss = sumLoss / float64(losses)
	}
	return winRate, avgWin, avgLoss
}
