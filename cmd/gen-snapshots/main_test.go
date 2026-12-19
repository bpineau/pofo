package main

import (
	"strings"
	"testing"
	"time"
)

// TestStale pins the freshness guard: a monthly label is dated at the end of
// its month and a daily one at its day, each against its own allowance, so a
// source frozen for months (Eurostat's old HICP dataset, stuck at 2025-12) is
// refused while one a release behind is not.
func TestStale(t *testing.T) {
	now := time.Date(2026, 9, 27, 0, 0, 0, 0, time.UTC)
	for _, c := range []struct {
		last  string
		stale bool
	}{
		{"2026-08", false},    // the latest release
		{"2026-07", false},    // one release behind, 58 days after its month ended
		{"2026-06", true},     // 88 days: a missed release
		{"2025-12", true},     // the frozen dataset
		{"2026-09-18", false}, // FRED's weekly H.10 lag
		{"2026-08-31", true},  // four weeks of silence from a daily source
		{"n/a", false},        // not a date: not judged
	} {
		got := stale(c.last, now)
		if (got != "") != c.stale {
			t.Errorf("stale(%q) = %q, want stale=%v", c.last, got, c.stale)
		}
		if got != "" && !strings.Contains(got, c.last) {
			t.Errorf("stale(%q) = %q, which does not name the last row", c.last, got)
		}
	}
}

func TestParseBLSCPI(t *testing.T) {
	raw := `{"status":"REQUEST_SUCCEEDED","Results":{"series":[{"seriesID":"CUUR0000SA0","data":[` +
		`{"year":"2026","period":"M11","value":"336.040"},` +
		`{"year":"2025","period":"M13","value":"320.000"},` +
		`{"year":"2026","period":"M10","value":"337.511"}]}]}}`
	got, err := parseBLSCPI(raw)
	if err != nil {
		t.Fatalf("parseBLSCPI: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d rows, want 2 (M13 annual average skipped): %+v", len(got), got)
	}
	if got[0].label != "2026-10" || got[0].value != "337.511" {
		t.Errorf("row[0] = %+v, want 2026-10 337.511", got[0])
	}
	if got[1].label != "2026-11" || got[1].value != "336.040" {
		t.Errorf("row[1] = %+v, want 2026-11 336.040", got[1])
	}
}

func TestParseFedH10(t *testing.T) {
	csvData := "\"Series Description\",\"Euro\",\"Yen\"\n" +
		"\"Time Period\",\"RXI$US_N.B.EU\",\"RXI_N.B.JA\"\n" +
		"2026-12-10,1.0805,161.4600\n" +
		"2026-12-11,ND,161.3300\n"
	cols, err := parseFedH10(csvData)
	if err != nil {
		t.Fatalf("parseFedH10: %v", err)
	}
	if len(cols["RXI$US_N.B.EU"]) != 1 || cols["RXI$US_N.B.EU"][0].value != "1.0805" {
		t.Errorf("EU = %+v, want 1 row (ND skipped)", cols["RXI$US_N.B.EU"])
	}
	if len(cols["RXI_N.B.JA"]) != 2 || cols["RXI_N.B.JA"][1].value != "161.3300" {
		t.Errorf("JA = %+v, want 2 rows", cols["RXI_N.B.JA"])
	}
}
