package metrics_test

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/bpineau/pofo/pkg/metrics"
)

func TestLogReturns(t *testing.T) {
	if got := metrics.LogReturns([]float64{100}); got != nil {
		t.Fatalf("short slice got %v, want nil", got)
	}
	got := metrics.LogReturns([]float64{100, 100 * math.E, 100})
	if len(got) != 2 || math.Abs(got[0]-1) > 1e-12 || math.Abs(got[1]+1) > 1e-12 {
		t.Fatalf("LogReturns = %v, want [1 -1]", got)
	}
	bad := metrics.LogReturns([]float64{100, 0, 100})
	if !math.IsNaN(bad[0]) || !math.IsNaN(bad[1]) {
		t.Fatalf("non-positive values should yield NaN: %v", bad)
	}
}

func TestOmegaGainToPainWinRate(t *testing.T) {
	r := []float64{0.04, -0.02, 0.06, -0.01, 0.0}
	// gains above 0: 0.10, losses below 0: 0.03 => Omega(0) = 10/3, GainToPain = (0.10-0.03)/0.03 = 7/3.
	if got := metrics.Omega(r, 0); math.Abs(got-10.0/3.0) > 1e-12 {
		t.Fatalf("Omega(0) = %v, want %v", got, 10.0/3.0)
	}
	if got := metrics.GainToPain(r); math.Abs(got-7.0/3.0) > 1e-12 {
		t.Fatalf("GainToPain = %v, want %v", got, 7.0/3.0)
	}
	// Threshold 0.01: gains (0.03+0.05)=0.08, shortfalls (0.03+0.02+0.01)=0.06 => 4/3.
	if got := metrics.Omega(r, 0.01); math.Abs(got-4.0/3.0) > 1e-12 {
		t.Fatalf("Omega(0.01) = %v, want %v", got, 4.0/3.0)
	}
	wr, avgW, avgL := metrics.WinRate(r)
	if math.Abs(wr-0.4) > 1e-12 || math.Abs(avgW-0.05) > 1e-12 || math.Abs(avgL+0.015) > 1e-12 {
		t.Fatalf("WinRate = (%v, %v, %v)", wr, avgW, avgL)
	}

	// Undefined cases must return NaN, never 0.
	posOnly := []float64{0.01, 0.02}
	if !math.IsNaN(metrics.Omega(posOnly, 0)) || !math.IsNaN(metrics.GainToPain(posOnly)) {
		t.Fatal("all-positive returns should yield NaN for Omega/GainToPain")
	}
	_, _, noLoss := metrics.WinRate(posOnly)
	if !math.IsNaN(noLoss) {
		t.Fatalf("avgLoss with no losses = %v, want NaN", noLoss)
	}
	if !math.IsNaN(metrics.Omega(nil, 0)) || !math.IsNaN(metrics.GainToPain(nil)) {
		t.Fatal("empty slice should yield NaN")
	}
	wrEmpty, _, _ := metrics.WinRate(nil)
	if !math.IsNaN(wrEmpty) {
		t.Fatal("empty WinRate should be NaN")
	}
}

func TestRollingMaxDrawdownAndInfoRatio(t *testing.T) {
	n := 36
	dates := make([]time.Time, n)
	vals := make([]float64, n)
	bench := make([]float64, n)
	v, b := 100.0, 100.0
	for i := range n {
		dates[i] = time.Date(2020, time.Month(i+1), 1, 0, 0, 0, 0, time.UTC)
		r := 0.015 + 0.003*float64(i%3-1)
		if i == 15 {
			r = -0.20
		}
		v *= 1 + r
		b *= 1.005
		vals[i], bench[i] = v, b
	}
	pts, mdd, ok := metrics.RollingMaxDrawdown(dates, vals, 1)
	if !ok || len(pts) == 0 || len(pts) != len(mdd) {
		t.Fatalf("RollingMaxDrawdown failed: ok=%v len=%d", ok, len(pts))
	}
	deepest := 0.0
	for _, d := range mdd {
		if d > 0 {
			t.Fatalf("drawdown must be <= 0, got %v", d)
		}
		if d < deepest {
			deepest = d
		}
	}
	if math.Abs(deepest+0.20) > 1e-9 {
		t.Fatalf("deepest rolling drawdown = %v, want -0.20", deepest)
	}

	irPts, ir, ok := metrics.RollingInfoRatio(dates, vals, dates, bench, 1)
	if !ok || len(irPts) == 0 || len(irPts) != len(ir) {
		t.Fatalf("RollingInfoRatio failed: ok=%v len=%d", ok, len(irPts))
	}
	if math.IsNaN(ir[len(ir)-1]) {
		t.Fatal("expected finite trailing info ratio")
	}
}

func TestLedoitWolfCovariance(t *testing.T) {
	ret := [][]float64{
		{0.02, -0.01, 0.03, 0.01, -0.02, 0.04, -0.03, 0.02, 0.01, -0.01},
		{0.01, -0.005, 0.02, 0.005, -0.01, 0.025, -0.02, 0.015, 0.005, -0.008},
		{-0.01, 0.02, -0.015, 0.01, 0.03, -0.02, 0.025, -0.01, 0.005, 0.015},
	}
	cov, shrink, err := metrics.LedoitWolfCovariance(ret)
	if err != nil {
		t.Fatal(err)
	}
	if !(shrink > 0 && shrink <= 1) {
		t.Fatalf("expected shrinkage in (0,1], got %v", shrink)
	}
	// Symmetry & scale invariance of shrinkage intensity.
	for i := range cov {
		for j := range cov {
			if math.Abs(cov[i][j]-cov[j][i]) > 1e-15 {
				t.Fatalf("non-symmetric covariance at (%d,%d)", i, j)
			}
		}
	}
	scaled := make([][]float64, len(ret))
	for i, row := range ret {
		scaled[i] = make([]float64, len(row))
		for j, v := range row {
			scaled[i][j] = v * 3
		}
	}
	cov3, shrink3, err := metrics.LedoitWolfCovariance(scaled)
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(shrink-shrink3) > 1e-12 {
		t.Fatalf("shrinkage not scale-invariant: %v vs %v", shrink, shrink3)
	}
	if math.Abs(cov3[0][0]-9*cov[0][0]) > 1e-12 {
		t.Fatalf("covariance did not scale by 9: %v vs %v", cov3[0][0], 9*cov[0][0])
	}
	// Single-asset series has d2=0 -> shrinkage=0 -> matches Covariance identically.
	cov1, s1, err := metrics.LedoitWolfCovariance(ret[:1])
	if err != nil {
		t.Fatal(err)
	}
	raw1, _ := metrics.Covariance(ret[:1])
	if s1 != 0 || cov1[0][0] != raw1[0][0] {
		t.Fatalf("1-asset LedoitWolf = (%v, %v), want (%v, 0)", cov1[0][0], s1, raw1[0][0])
	}
}

func ExampleLogReturns() {
	r := metrics.LogReturns([]float64{100, 110, 99})
	fmt.Printf("%.4f %.4f\n", r[0], r[1])
	// Output:
	// 0.0953 -0.1054
}

func ExampleOmega() {
	r := []float64{0.04, -0.02, 0.06, -0.01}
	fmt.Printf("Omega %.2f\n", metrics.Omega(r, 0))
	// Output:
	// Omega 3.33
}

func ExampleGainToPain() {
	r := []float64{0.04, -0.02, 0.06, -0.01}
	fmt.Printf("GainToPain %.2f\n", metrics.GainToPain(r))
	// Output:
	// GainToPain 2.33
}

func ExampleWinRate() {
	r := []float64{0.04, -0.02, 0.06, -0.01, 0.0}
	wr, avgW, avgL := metrics.WinRate(r)
	fmt.Printf("win %.0f%% avgW %.3f avgL %.3f\n", wr*100, avgW, avgL)
	// Output:
	// win 40% avgW 0.050 avgL -0.015
}

func ExampleRollingMaxDrawdown() {
	dates := make([]time.Time, 24)
	vals := make([]float64, 24)
	v := 100.0
	for i := range dates {
		dates[i] = time.Date(2020, time.Month(i+1), 1, 0, 0, 0, 0, time.UTC)
		if i == 10 {
			v *= 0.80
		} else {
			v *= 1.01
		}
		vals[i] = v
	}
	pts, mdd, ok := metrics.RollingMaxDrawdown(dates, vals, 1)
	fmt.Println(ok, len(pts) == len(mdd), mdd[0] <= 0)
	// Output:
	// true true true
}

func ExampleRollingInfoRatio() {
	dates := make([]time.Time, 24)
	vals, bench := make([]float64, 24), make([]float64, 24)
	v, b := 100.0, 100.0
	for i := range dates {
		dates[i] = time.Date(2020, time.Month(i+1), 1, 0, 0, 0, 0, time.UTC)
		v *= 1.012 + 0.002*float64(i%3-1)
		b *= 1.005
		vals[i], bench[i] = v, b
	}
	pts, ir, ok := metrics.RollingInfoRatio(dates, vals, dates, bench, 1)
	fmt.Println(ok, len(pts) == len(ir), ir[len(ir)-1] > 0)
	// Output:
	// true true true
}

func ExampleLedoitWolfCovariance() {
	r := [][]float64{
		{0.02, -0.01, 0.03, -0.02, 0.01},
		{0.01, 0.00, 0.02, -0.01, 0.01},
	}
	cov, shrinkage, err := metrics.LedoitWolfCovariance(r)
	if err != nil {
		panic(err)
	}
	fmt.Println(len(cov), shrinkage > 0 && shrinkage <= 1)
	// Output:
	// 2 true
}
