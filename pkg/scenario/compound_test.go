package scenario

import (
	"context"
	"math"
	"math/rand/v2"
	"sync"
	"testing"
)

func TestAnnualize(t *testing.T) {
	if got := Annualize(make(Sequence, 12), 12); len(got) != 1 || math.Abs(got[0]) > 1e-12 {
		t.Errorf("12 zeros -> %v, want [0]", got)
	}
	// two years of constant +1%/month: (1.01^12 - 1) each.
	monthly := make(Sequence, 24)
	for i := range monthly {
		monthly[i] = 0.01
	}
	got := Annualize(monthly, 12)
	want := math.Pow(1.01, 12) - 1
	if len(got) != 2 {
		t.Fatalf("len = %d, want 2", len(got))
	}
	for i, v := range got {
		if math.Abs(v-want) > 1e-12 {
			t.Errorf("year %d = %.6f, want %.6f", i, v, want)
		}
	}
}

// stubMonthly is a Source that always returns a fixed monthly sequence.
type stubMonthly struct{ seq Sequence }

func (s stubMonthly) Draw(*rand.Rand) Sequence { return s.seq }
func (s stubMonthly) Len() int                 { return len(s.seq) }

func TestCompounded(t *testing.T) {
	inner := stubMonthly{seq: Sequence{0.01, 0.01, 0.01, 0.01, 0.01, 0.01, 0.01, 0.01, 0.01, 0.01, 0.01, 0.01}}
	c := Compounded{Inner: inner, Group: 12}
	if c.Len() != 1 {
		t.Fatalf("Len = %d, want 1", c.Len())
	}
	got := c.Draw(rand.New(rand.NewPCG(1, 1)))
	want := math.Pow(1.01, 12) - 1
	if len(got) != 1 || math.Abs(got[0]-want) > 1e-12 {
		t.Errorf("Draw = %v, want [%.6f]", got, want)
	}
}

func TestCompoundedIntoDrawerParityAndRace(t *testing.T) {
	rows := make([][]float64, 2)
	for a := range rows {
		rows[a] = make([]float64, 240)
		for m := range rows[a] {
			rows[a][m] = 0.002 + 0.02*math.Sin(float64(m*(a+1))/5.0)
		}
	}
	panel := Panel{Returns: rows, Weights: []float64{0.6, 0.4}}
	sources := []struct {
		name  string
		inner Source
	}{
		{"block", BlockBootstrap{Panel: panel, BlockLen: 12, Periods: 120}},
		{"stationary", StationaryBootstrap{Panel: panel, MeanBlock: 18, Periods: 120}},
		{"cohorts", HistoricalCohorts{Panel: panel, Periods: 120}},
		{"cohorts-empty", HistoricalCohorts{Panel: panel, Periods: 360}},
	}
	for _, tc := range sources {
		t.Run(tc.name, func(t *testing.T) {
			prepInner := Prepare(tc.inner)
			c := Prepare(Compounded{Inner: tc.inner, Group: 12})
			// Bit-for-bit parity against Annualize(Inner.Draw(rng), 12).
			r1 := rand.New(rand.NewPCG(42, 99))
			r2 := rand.New(rand.NewPCG(42, 99))
			for i := range 50 {
				want := Annualize(prepInner.Draw(r1), 12)
				got, err := DrawContext(context.Background(), c, r2)
				if err != nil {
					t.Fatalf("draw %d: %v", i, err)
				}
				if len(got) != len(want) {
					t.Fatalf("draw %d len = %d, want %d", i, len(got), len(want))
				}
				for k := range want {
					if math.Float64bits(got[k]) != math.Float64bits(want[k]) {
						t.Fatalf("draw %d[%d]: got %.17g, want %.17g", i, k, got[k], want[k])
					}
				}
			}
			// Concurrent draws sharing one Compounded value must be race-free.
			var wg sync.WaitGroup
			for g := range 4 {
				wg.Go(func() {
					rng := rand.New(rand.NewPCG(uint64(g+1), 7))
					for range 100 {
						if seq, err := DrawContext(context.Background(), c, rng); err != nil || len(seq) != c.Len() {
							t.Errorf("concurrent draw failed: len=%d err=%v", len(seq), err)
							return
						}
					}
				})
			}
			wg.Wait()
		})
	}
}
