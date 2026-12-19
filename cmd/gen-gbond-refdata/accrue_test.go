package main

import (
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAccruePaysTheLastMonthOnceClosed(t *testing.T) {
	jan := time.Date(1994, 1, 1, 0, 0, 0, 0, time.UTC)
	feb, mar := jan.AddDate(0, 1, 0), jan.AddDate(0, 2, 0)
	rates := []obs{{date: jan, val: 1}, {date: feb, val: 3}}
	years := func(from, to time.Time) float64 { return to.Sub(from).Hours() / 24 / 365.25 }
	janLevel := 100 * math.Pow(1.01, years(jan, feb))
	for _, tc := range []struct {
		end  time.Time
		want []float64
	}{
		{mar.AddDate(0, 0, -1), []float64{100, janLevel}},
		{mar, []float64{100, janLevel, janLevel * math.Pow(1.03, years(feb, mar))}},
	} {
		got := accrue(rates, tc.end)
		if len(got) != len(tc.want) {
			t.Fatalf("end %v: %d levels, want %d", tc.end, len(got), len(tc.want))
		}
		for i, p := range got {
			if math.Abs(p.Close-tc.want[i]) > 1e-12 {
				t.Errorf("end %v: level %d = %v, want %v", tc.end, i, p.Close, tc.want[i])
			}
		}
		if last := got[len(got)-1].Date; len(got) == 3 && !last.Equal(mar) {
			t.Errorf("last level dated %v, want %v", last, mar)
		}
	}
}

func TestReadAndParseBundesbankLocalFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "buba.csv")
	body := "unit,percent\n" +
		"1997-08-07,5.71,\n" +
		"1997-08-08,.,\n" +
		"2026-12-18,3.12,\n"
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	raw, err := readBundesbank(path)
	if err != nil {
		t.Fatalf("readBundesbank: %v", err)
	}
	got, err := parseBundesbank(raw)
	if err != nil {
		t.Fatalf("parseBundesbank: %v", err)
	}
	if len(got) != 2 || got[0].val != 5.71 || got[1].val != 3.12 {
		t.Fatalf("unexpected obs: %+v", got)
	}
}
