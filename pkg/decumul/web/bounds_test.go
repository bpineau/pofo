package web

import (
	"bytes"
	"context"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/bpineau/pofo/pkg/fire"
	"github.com/bpineau/pofo/pkg/scenario"
)

func TestBoundedClampsEverySizeField(t *testing.T) {
	pr := Params{NPaths: 1 << 30, Years: 1 << 30, PensionYear: -5, SideUntilYear: 9999, BufferStopYear: 9999, Age: 500}.bounded()
	if pr.NPaths != maxPaths || pr.Years != maxYears {
		t.Errorf("paths/years not clamped: %d %d", pr.NPaths, pr.Years)
	}
	if pr.PensionYear != 0 || pr.SideUntilYear != maxYears || pr.BufferStopYear != maxYears || pr.Age != 110 {
		t.Errorf("year-like fields not clamped: %+v", pr)
	}
	// In-range values pass through untouched.
	in := Params{NPaths: 3000, Years: 35, PensionYear: 12, Age: 52}
	if got := in.bounded(); got.NPaths != in.NPaths || got.Years != in.Years || got.PensionYear != in.PensionYear || got.Age != in.Age {
		t.Errorf("in-range params altered: %+v", got)
	}
}

// The tax book has bounds of its own: a gain fraction is a fraction, and
// neither envelope can hold more than the invested capital (1 M€ less the
// 120 k€ of cash buffer here).
func TestBoundedClampsTheTaxBook(t *testing.T) {
	in := Params{Capital: 1_000_000, NeedAnnual: 40_000, BufferYears: 3,
		GainFrac: 3, PEACapital: 5_000_000, AVCapital: -1}
	pr := in.bounded()
	if pr.GainFrac != 1 || pr.PEACapital != 880_000 || pr.AVCapital != 0 {
		t.Errorf("tax book not clamped: %+v", pr)
	}
	// A coherent book passes through untouched.
	ok := Params{Capital: 1_000_000, NeedAnnual: 40_000, BufferYears: 3,
		GainFrac: 0.5, PEACapital: 200_000, AVCapital: 100_000}
	if got := ok.bounded(); got.GainFrac != ok.GainFrac || got.PEACapital != ok.PEACapital || got.AVCapital != ok.AVCapital {
		t.Errorf("coherent tax book altered: %+v", got)
	}
	if err := ok.validate(nil); err != nil {
		t.Errorf("coherent tax book refused: %v", err)
	}
}

// Two pockets that add up to more than the sleeve they are carved from are a
// contradiction, not a plan: clamping would silently pro-rate them and drop
// the taxable pocket, so the request is refused and told why.
func TestValidateRejectsAnOverfullTaxBook(t *testing.T) {
	pr := Params{Capital: 1_000_000, NeedAnnual: 40_000, BufferYears: 3,
		PEACapital: 600_000, AVCapital: 400_000}
	err := pr.validate(nil)
	if err == nil {
		t.Fatal("an over-full envelope book was accepted")
	}
	for _, want := range []string{"PEA 600000", "assurance-vie 400000", "880000", "cash buffer"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("message %q does not name %s", err, want)
		}
	}
	body := `{"capital":1000000,"needAnnual":40000,"bufferYears":3,"years":30,` +
		`"mu":0.05,"sigma":0.11,"df":5,"nPaths":200,"peaCapital":600000,"avCapital":400000}`
	req := httptest.NewRequest(http.MethodPost, "/api/sim", strings.NewReader(body))
	rec := httptest.NewRecorder()
	Handler(nil, nil).ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "more than the invested capital") {
		t.Errorf("body = %q", rec.Body.String())
	}
}

// A request asking for a billion paths must be answered from the clamped
// count, in the time a normal request takes, never allocated as asked.
func TestAPISimClampsHugePathCount(t *testing.T) {
	body := []byte(`{"capital":1000000,"needAnnual":40000,"years":40,"mu":0.04,"sigma":0.12,"df":5,"nPaths":1000000000}`)
	req := httptest.NewRequest(http.MethodPost, "/api/sim", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	start := time.Now()
	Handler(nil, nil).ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("status = %d: %s", rec.Code, rec.Body.String())
	}
	if d := time.Since(start); d > 30*time.Second {
		t.Errorf("clamped request took %s", d)
	}
}

func TestAPIRejectsOversizedBody(t *testing.T) {
	body := `{"capital":1000000,"pad":"` + strings.Repeat("x", maxBodyBytes) + `"}`
	for _, path := range []string{"/api/sim", "/api/fit"} {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
		rec := httptest.NewRecorder()
		Handler(nil, nil).ServeHTTP(rec, req)
		if rec.Code == 200 {
			t.Errorf("%s accepted a %d-byte body", path, len(body))
		}
	}
}

// A request whose client has already gone away is refused at the gate, not
// computed: the gate's slots are all held, so acquire can only return on
// the context.
func TestSimGateRefusesAbandonedRequest(t *testing.T) {
	g := newSimGate(1)
	if !g.acquire(httptest.NewRequest(http.MethodPost, "/api/sim", nil)) {
		t.Fatal("first acquire should succeed")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	req := httptest.NewRequest(http.MethodPost, "/api/sim", nil).WithContext(ctx)
	if g.acquire(req) {
		t.Error("acquire succeeded on a canceled request with no free slot")
	}
	g.release()
	if !g.acquire(httptest.NewRequest(http.MethodPost, "/api/sim", nil)) {
		t.Error("slot not released")
	}
}

func TestAPISimGateReturns503WhenAbandoned(t *testing.T) {
	h := Handler(nil, nil, withSimGate(newSimGate(0)))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	body, _ := json.Marshal(Params{Capital: 1e6, NeedAnnual: 4e4, Years: 30, NPaths: 100})
	req := httptest.NewRequest(http.MethodPost, "/api/sim", bytes.NewReader(body)).WithContext(ctx)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want 503", rec.Code)
	}
}

// A horizon of zero is not a short retirement but an empty one, and several
// views index the last plan year unconditionally: a POST of "{}" used to
// index -1 inside /api/income and take the whole process down (the panic
// happens in a simulation worker, where net/http cannot recover it). The
// horizon is therefore floored at one year, not at zero.
func TestBoundedFloorsTheHorizon(t *testing.T) {
	if got := (Params{}).bounded().Years; got != 1 {
		t.Errorf("empty request: years = %d, want the 1-year floor", got)
	}
	if got := (Params{Years: -30}).bounded().Years; got != 1 {
		t.Errorf("negative years = %d, want the 1-year floor", got)
	}
	h := Handler(nil, nil)
	for _, path := range []string{"/api/income", "/api/sensitivity", "/api/lifecycle", "/api/sim"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{}`)))
		if rec.Code != http.StatusOK {
			t.Errorf("%s on an empty body: status %d: %s", path, rec.Code, rec.Body.String())
		}
	}
}

// The sensitivity chart's horizon lever shortens the plan by five years, so a
// plan shorter than that would hand the kernel a negative year count: an
// invalid plan, not a shorter one, and another crash of the whole process.
func TestSensitivityHorizonNudgeStaysValid(t *testing.T) {
	for _, years := range []int{1, 2, 4, 5, 6} {
		pr := Params{Capital: 1e6, NeedAnnual: 4e4, Years: years,
			Mu: 0.04, Sigma: 0.12, Df: 5, NPaths: 50}
		if svg := Sensitivity(pr, nil).SVG; !strings.HasPrefix(svg, "<svg") {
			t.Errorf("%d-year horizon: no chart", years)
		}
	}
}

// An allocation that does not fit the portfolio is a different household, not
// a repairable request: it is refused with a 400 rather than padded. Reading
// it used to index past the panel's asset rows and take the request's
// connection down with a runtime panic.
func TestValidateRejectsAMisfittingAllocation(t *testing.T) {
	panel := &scenario.Panel{
		Returns: [][]float64{{0.01, 0.02}, {0.00, 0.01}},
		Weights: []float64{0.5, 0.5},
	}
	pr := Params{Capital: 1_000_000, NeedAnnual: 40_000, Years: 30, Weights: []float64{1}}
	if err := pr.validate(panel); err == nil {
		t.Fatal("a one-weight allocation was accepted against a two-holding portfolio")
	}
	for _, path := range []string{"/api/fit", "/api/models", "/api/sim"} {
		body := `{"capital":1000000,"needAnnual":40000,"years":30,"nPaths":200,` +
			`"mu":0.05,"sigma":0.11,"df":5,"weights":[1]}`
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
		rec := httptest.NewRecorder()
		Handler(panel, []string{"A", "B"}).ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 400", path, rec.Code)
		}
	}
}

// A weight vector is defined up to scale, so an allocation posted as percents
// must describe the same portfolio as the same allocation posted as fractions.
// Taken literally it multiplied every return by a hundred, turning a 3.7 %
// fitted mean into 4962.
func TestWeightsAreReadUpToScale(t *testing.T) {
	panel := &scenario.Panel{
		Returns: [][]float64{{0.01, 0.02, -0.01}, {0.00, 0.01, 0.005}},
		Weights: []float64{0.6, 0.4},
	}
	frac := Params{Weights: []float64{0.6, 0.4}}.withCentral(panel)
	pct := Params{Weights: []float64{60, 40}}.withCentral(panel)
	a := FitParametric(*panel, frac.Weights)
	b := FitParametric(*panel, pct.Weights)
	if math.Abs(a.Mu-b.Mu) > 1e-12 || math.Abs(a.Sigma-b.Sigma) > 1e-12 {
		t.Errorf("percents and fractions disagree: %+v vs %+v", a, b)
	}
}

// The pension's indexation drift is a rate a pension can mean: anything past
// 5 % a year either way is clamped, and an in-range drift passes untouched.
func TestBoundedClampsThePensionDrift(t *testing.T) {
	for _, tc := range []struct{ in, want float64 }{{-3, -0.05}, {7, 0.05}, {-0.005, -0.005}, {0, 0}} {
		if got := (Params{PensionDrift: tc.in}).bounded().PensionDrift; got != tc.want {
			t.Errorf("PensionDrift %v -> %v, want %v", tc.in, got, tc.want)
		}
	}
}

// A finite but absurd model input (JSON carries any) is a 400 before any
// computation, never a 200 whose cards read NaN.
func TestAPIRejectsInputsOutsideTheModelDomain(t *testing.T) {
	for _, body := range []string{
		`{"capital":1000000,"needAnnual":30000,"years":1,"nPaths":1,"mu":1e308,"sigma":1e308,"df":5}`,
		`{"capital":1e308,"needAnnual":1e308,"years":1,"nPaths":1,"mu":0.05,"sigma":0.1,"df":5}`,
		`{"capital":1000000,"needAnnual":30000,"years":1,"nPaths":1,"mu":0.05,"sigma":-0.1,"df":5}`,
	} {
		rec := httptest.NewRecorder()
		Handler(nil, nil, Embedded()).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/sim", strings.NewReader(body)))
		if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "outside the model's domain") {
			t.Errorf("%s: status %d %q, want a 400 naming the domain", body, rec.Code, rec.Body.String())
		}
	}
	// The page's own default plan stays inside it.
	rec := httptest.NewRecorder()
	Handler(nil, nil, Embedded()).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/sim",
		strings.NewReader(`{"capital":600000,"needAnnual":24000,"years":42,"nPaths":200,"mu":0.05,"sigma":0.11,"df":5}`)))
	if rec.Code != http.StatusOK {
		t.Errorf("a slider-range plan: status %d %s", rec.Code, rec.Body.String())
	}
}

func TestAPIRejectsInvalidSharedPlan(t *testing.T) {
	h := Handler(nil, nil)
	for _, field := range []string{`"taxRate":1`, `"taxRate":-0.1`, `"bufferReturn":-1`} {
		for _, path := range []string{"/api/models", "/api/sim", "/api/spending"} {
			body := `{"capital":800000,"needAnnual":25000,"years":5,"nPaths":16,` + field + `}`
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("POST", path, strings.NewReader(body)))
			if w.Code != 400 {
				t.Errorf("%s %s: status %d, want 400", path, field, w.Code)
			}
		}
	}
}

func TestWebWaitsOnSharedFIRECapacity(t *testing.T) {
	for range max(2, runtime.GOMAXPROCS(0)/2) {
		release, err := fire.Acquire(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		defer release()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	w := httptest.NewRecorder()
	Handler(nil, nil).ServeHTTP(w, httptest.NewRequest("POST", "/api/models", strings.NewReader(`{"years":2,"nPaths":16}`)).WithContext(ctx))
	if w.Code != http.StatusServiceUnavailable || ctx.Err() == nil {
		t.Fatalf("web bypassed shared FIRE capacity: %d", w.Code)
	}
}

// Cancel after the request owns the slot. The handler must join the active
// computation, discard partial results and let another request run.
func TestActiveSimulationCancellation(t *testing.T) {
	gate := newSimGate(1)
	handler := Handler(nil, nil, withSimGate(gate))
	pr := tinyParams()
	pr.NPaths = 2500
	pr.Years = 60
	pr.Monthly = true
	body, err := json.Marshal(pr)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	req := httptest.NewRequest(http.MethodPost, "/api/sim", bytes.NewReader(body)).WithContext(ctx)
	done := make(chan struct{})
	rec := httptest.NewRecorder()
	go func() { defer close(done); handler.ServeHTTP(rec, req) }()
	for len(gate) == 0 {
		select {
		case <-done:
			t.Fatal("request finished before admission was observed")
		default:
			runtime.Gosched()
		}
	}
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("canceled calculation held the compute slot")
	}
	if rec.Code != http.StatusGatewayTimeout || len(gate) != 0 {
		t.Fatalf("canceled run returned %d and holds %d slots", rec.Code, len(gate))
	}
}

func TestValidateDomainPolicyFields(t *testing.T) {
	base := Params{Capital: 1e6, NeedAnnual: 40_000, Years: 30, Mu: 0.05, Sigma: 0.11, Df: 5}
	bad := []struct {
		name string
		mod  func(*Params)
	}{
		{"flexCut > 1", func(p *Params) { p.FlexCut = 1.5 }},
		{"flexCut < 0", func(p *Params) { p.FlexCut = -0.1 }},
		{"wrTrigger > 1", func(p *Params) { p.WRTrigger = 1.2 }},
		{"gkFloor > 1", func(p *Params) { p.GKFloor = 1.2 }},
		{"gkCap < 0", func(p *Params) { p.GKCap = -1 }},
		{"gkRaiseCap < 0", func(p *Params) { p.GKRaiseCap = -1 }},
		{"bufferRefill > 1", func(p *Params) { p.BufferRefill = 1.1 }},
		{"percent > 1", func(p *Params) { p.Percent = 1.1 }},
		{"targetRuin > 1", func(p *Params) { p.TargetRuin = 1.1 }},
		{"annuityShare > 1", func(p *Params) { p.AnnuityShare = 1.1 }},
		{"annuityLoad == 1", func(p *Params) { p.AnnuityLoad = 1.0 }},
	}
	for _, tc := range bad {
		p := base
		tc.mod(&p)
		if err := p.validate(nil); err == nil {
			t.Errorf("%s: expected validation error, got nil", tc.name)
		}
	}
}

func TestReliabilityCaveatOnlyForPanelResampling(t *testing.T) {
	short := monthlyPanel(120) // 10y < 30y horizon
	pr := Params{Capital: 1e6, NeedAnnual: 40_000, Years: 30, Mu: 0.05, Sigma: 0.11, Df: 5}
	for _, lens := range []string{"", "stress", "broad", "lost"} {
		pr.Central = lens
		if got := reliabilityCaveat(pr, &short); got != "" {
			t.Errorf("lens %q should not emit panel-resampling caveat, got %q", lens, got)
		}
	}
	for _, lens := range []string{"boot", "hist"} {
		pr.Central = lens
		if got := reliabilityCaveat(pr, &short); got == "" {
			t.Errorf("lens %q on 10y panel / 30y horizon should emit caveat", lens)
		}
	}
}

func TestCurveSpendsCentredOnPlan(t *testing.T) {
	spends := curveSpends(24_000)
	if len(spends) != 9 || spends[4] != 24_000 {
		t.Errorf("curveSpends(24000) = %v, want 9 points centred on 24000", spends)
	}
	if spends[0] >= 24_000 || spends[8] <= 24_000 {
		t.Errorf("curveSpends(24000) = %v does not bracket 24000", spends)
	}
}
