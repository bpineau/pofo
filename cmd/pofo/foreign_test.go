package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/bpineau/pofo/pkg/marketdata"
	"github.com/bpineau/pofo/pkg/portfolio"
	"github.com/bpineau/pofo/pkg/scenario"
)

// testGate returns a gate with a generous budget and a fixed clock, plus the
// budget so a test can inspect or exhaust it.
func testGate(perClient, global int) (*foreignGate, *foreignBudget) {
	b := newForeignBudget(perClient, global, time.Hour)
	return &foreignGate{ctx: context.Background(), budget: b, client: "203.0.113.7"}, b
}

// A client-supplied XFF prefix must not mint a fresh upstream allowance.
func TestForeignBudgetIgnoresForgedForwardedPrefix(t *testing.T) {
	for _, edgeHeader := range []bool{false, true} {
		t.Run(fmt.Sprintf("cloudflare=%t", edgeHeader), func(t *testing.T) {
			b := newForeignBudget(1, 100, time.Hour)
			for i := range 2 {
				r := httptest.NewRequest(http.MethodGet, "/", nil)
				r.RemoteAddr = "127.0.0.1:1234"
				r.Header.Set("X-Forwarded-For", fmt.Sprintf("192.0.2.%d, 198.51.100.7", i+1))
				if edgeHeader {
					r.Header.Set("CF-Connecting-IP", "203.0.113.9")
				}
				err := b.charge(clientIP(r), 1)
				if i == 0 && err != nil {
					t.Fatalf("first request: %v", err)
				}
				if i == 1 && !errors.Is(err, errForeignBudget) {
					t.Fatalf("forged prefix bypassed per-client budget: %v", err)
				}
			}
		})
	}
}

// TestForeignSyntacticGate pins what a p= holding may be: a catalog
// identifier always, an identifier outside it only when the server runs a
// budget AND the identifier looks like an ISIN or a ticker.
func TestForeignSyntacticGate(t *testing.T) {
	cases := []struct {
		id       string
		withGate bool // accepted when the server accepts foreign identifiers
		why      string
	}{
		{"IWDA", true, "a catalog id needs no budget"},
		{"IWDASIM", true, "a catalog id with the SIM suffix"},
		{"DGRO", true, "a plain foreign ticker"},
		{"DGRO.US", true, "a foreign ticker with an exchange suffix"},
		{"US0378331005", true, "a valid ISIN outside the catalog"},
		{"US0378331004", false, "the same ISIN with a wrong check digit"},
		{"^GSPC", false, "a raw quote symbol"},
		{"AVERYLONGIDENTIFIER", false, "too long for any ticker"},
		{"DGRO/../ETC", false, "path characters"},
	}
	for _, c := range cases {
		local := marketdata.KnownLocal(c.id)
		// With no gate (the CLI, and a server with the feature off) only the
		// catalog is accepted: today's policy, unchanged.
		_, err := adhocSpec(c.id+":100", 1, nil)
		if (err == nil) != local {
			t.Errorf("no gate: adhocSpec(%s) error = %v, want accepted = %v", c.id, err, local)
		}
		if err != nil && !strings.Contains(err.Error(), "not in the local catalog") {
			t.Errorf("no gate: adhocSpec(%s) should keep the catalog message, got %v", c.id, err)
		}
		gate, _ := testGate(10, 60)
		_, err = adhocSpec(c.id+":100", 1, gate)
		if (err == nil) != c.withGate {
			t.Errorf("with a budget: adhocSpec(%s) error = %v, want accepted = %v (%s)",
				c.id, err, c.withGate, c.why)
		}
	}
}

func TestForeignBudgetPerClientWindow(t *testing.T) {
	gate, b := testGate(2, 10)
	now := time.Date(2026, 9, 10, 12, 0, 0, 0, time.UTC)
	b.now = func() time.Time { return now }

	if _, err := adhocSpec("DGRO:50,SCHG:50", 1, gate); err != nil {
		t.Fatalf("two new identifiers fit a budget of two: %v", err)
	}
	_, err := adhocSpec("FNDX:100", 1, gate)
	if !errors.Is(err, errForeignBudget) {
		t.Fatalf("the third identifier must be refused, got %v", err)
	}
	// A catalog identifier is never charged, so it still works.
	if _, err := adhocSpec("IWDA:100", 1, gate); err != nil {
		t.Fatalf("a catalog portfolio must stay servable: %v", err)
	}
	// An identifier already charged is not cached (nothing fetched here), so
	// it is charged again and refused too: the budget counts requests, not
	// distinct symbols.
	if _, err := adhocSpec("DGRO:100", 1, gate); !errors.Is(err, errForeignBudget) {
		t.Fatalf("the window is spent, got %v", err)
	}
	// The window rolls: an hour later the allowance is back.
	now = now.Add(time.Hour + time.Minute)
	if _, err := adhocSpec("FNDX:100", 1, gate); err != nil {
		t.Fatalf("the rolling window must free the allowance: %v", err)
	}
}

func TestForeignBudgetGlobalCeiling(t *testing.T) {
	b := newForeignBudget(2, 3, time.Hour)
	now := time.Date(2026, 9, 10, 12, 0, 0, 0, time.UTC)
	b.now = func() time.Time { return now }

	for i, client := range []string{"a", "a", "b"} {
		if err := b.charge(client, 1); err != nil {
			t.Fatalf("charge %d (%s) within both budgets: %v", i, client, err)
		}
	}
	// Client "c" has its full personal allowance, but the process does not.
	err := b.charge("c", 1)
	if !errors.Is(err, errForeignBudget) || !strings.Contains(err.Error(), "server-wide") {
		t.Fatalf("the global ceiling must bite and say so, got %v", err)
	}
	// An all-or-nothing charge leaves nothing behind: once the window rolls,
	// the refused client starts from a clean slate.
	now = now.Add(2 * time.Hour)
	if err := b.charge("c", 2); err != nil {
		t.Fatalf("after the window: %v", err)
	}
}

func TestForeignBudgetCacheHitsAndDuplicatesAreFree(t *testing.T) {
	gate, b := testGate(1, 10)
	b.now = time.Now
	gate.cached = func(id string) bool { return id == "DGRO" }

	// DGRO is already quotable offline, so only SCHG costs an upstream call.
	if _, err := adhocSpec("DGRO:50,SCHG:50", 1, gate); err != nil {
		t.Fatalf("a cached identifier must not be charged: %v", err)
	}
	if _, err := adhocSpec("DGRO:100", 1, gate); err != nil {
		t.Fatalf("a cached identifier stays free once the budget is spent: %v", err)
	}
	if _, err := adhocSpec("FNDX:100", 1, gate); !errors.Is(err, errForeignBudget) {
		t.Fatalf("the one new identifier was already spent, got %v", err)
	}

	// Within one portfolio the same identifier is fetched once, so it is
	// charged once, however often it is written.
	gate2, b2 := testGate(1, 10)
	b2.now = time.Now
	if _, err := adhocSpec("DFAC:50,dfac:50", 1, gate2); err != nil {
		t.Fatalf("a repeated identifier must be charged once: %v", err)
	}
}

func TestForeignBudgetClientTableBounded(t *testing.T) {
	b := newForeignBudget(1, maxForeignClients*2, time.Hour)
	base := time.Date(2026, 9, 10, 12, 0, 0, 0, time.UTC)
	tick := 0
	b.now = func() time.Time { tick++; return base.Add(time.Duration(tick) * time.Millisecond) }

	for i := range maxForeignClients {
		if err := b.charge(fmt.Sprintf("client-%d", i), 1); err != nil {
			t.Fatalf("charge %d: %v", i, err)
		}
	}
	if len(b.clients) != maxForeignClients {
		t.Fatalf("table holds %d entries, want %d", len(b.clients), maxForeignClients)
	}
	if err := b.charge("newcomer", 1); err != nil {
		t.Fatalf("a newcomer must still be served: %v", err)
	}
	if len(b.clients) > maxForeignClients {
		t.Errorf("the table grew to %d entries past its cap", len(b.clients))
	}
	if _, ok := b.clients["client-0"]; ok {
		t.Error("the least recently charged entry should have been evicted")
	}
	if _, ok := b.clients["newcomer"]; !ok {
		t.Error("the newcomer's window was not recorded")
	}
}

// foreignServer is a testServer whose /view accepts identifiers outside the
// catalog, with a cache-less client (so nothing ever reads as already cached)
// and the fake renderer, so no test touches the network.
func foreignServer(t *testing.T, perClient, global int) *server {
	t.Helper()
	s := newServer(&options{
		currency: "EUR", benchmark: "^GSPC", rebalance: 90,
		foreignPerHour: perClient, foreignGlobalPerHour: global,
	}, marketdata.NewClient(""))
	s.render = func(ctx context.Context, o *options, specs []*portfolio.Spec) ([]byte, error) {
		return []byte("<html>fake report</html>"), nil
	}
	s.buildPanel = func(ctx context.Context, spec *portfolio.Spec) fireBuild {
		return fireBuild{panel: &scenario.Panel{}, labels: stubLabels(spec)}
	}
	return s
}

// serveGetFrom is serveGet with an explicit client address, so the per-client
// budget can be exercised.
func serveGetFrom(t *testing.T, h http.Handler, path, addr string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, path, nil)
	r.RemoteAddr = addr + ":54321"
	h.ServeHTTP(rec, r)
	return rec
}

func TestServeForeignIdentifiers(t *testing.T) {
	s := foreignServer(t, 2, 3)
	h := s.handler(fireBuild{})

	if rec := serveGetFrom(t, h, "/view?p=DGRO:100", "198.51.100.1"); rec.Code != 200 {
		t.Fatalf("a well-formed foreign ticker should render: code=%d body=%q", rec.Code, rec.Body.String())
	}
	if rec := serveGetFrom(t, h, "/view?p=%5EGSPC:100", "198.51.100.1"); rec.Code != 400 ||
		!strings.Contains(rec.Body.String(), "not in the local catalog") {
		t.Errorf("a malformed identifier is a 400: code=%d body=%q", rec.Code, rec.Body.String())
	}
	// Second new identifier for this client: still inside its budget of two.
	if rec := serveGetFrom(t, h, "/view?p=SCHG:100", "198.51.100.1"); rec.Code != 200 {
		t.Fatalf("the second identifier fits the budget: code=%d", rec.Code)
	}
	rec := serveGetFrom(t, h, "/view?p=FNDX:100", "198.51.100.1")
	if rec.Code != http.StatusTooManyRequests || !strings.Contains(rec.Body.String(), "budget spent") {
		t.Fatalf("a spent budget is a 429 with an explanation: code=%d body=%q", rec.Code, rec.Body.String())
	}
	// The catalog is never rationed: the same client keeps composing.
	if rec := serveGetFrom(t, h, "/view?p=IWDA:100", "198.51.100.1"); rec.Code != 200 {
		t.Errorf("a catalog portfolio must stay servable: code=%d", rec.Code)
	}
	// Another client has its own allowance, but the process ceiling (3) is
	// one short of it.
	if rec := serveGetFrom(t, h, "/view?p=FNDX:100", "203.0.113.9"); rec.Code != 200 {
		t.Errorf("a fresh client's first identifier: code=%d", rec.Code)
	}
	rec = serveGetFrom(t, h, "/view?p=DFAC:100", "203.0.113.9")
	if rec.Code != http.StatusTooManyRequests || !strings.Contains(rec.Body.String(), "server-wide") {
		t.Errorf("the global ceiling must answer 429: code=%d body=%q", rec.Code, rec.Body.String())
	}
	// The FIRE mount of a composed portfolio shares the same gate.
	if rec := serveGetFrom(t, h, "/firesimulator/p/ZZZZ:100/", "192.0.2.5"); rec.Code != http.StatusTooManyRequests {
		t.Errorf("the composed FIRE mount must charge the same budget: code=%d", rec.Code)
	}
}

// A p= identifier that passes the syntactic gate but that no source quotes
// (ZQXWVT is a perfectly well-formed ticker) is the request's own fault: a
// 404 naming it, since no retry will ever help. An upstream outage on the
// same URL keeps the opaque 500, so a broken source is never dressed up as a
// visitor's typo.
func TestServeUnknownIdentifierStatus(t *testing.T) {
	s := foreignServer(t, 5, 10)
	h := s.handler(fireBuild{})

	s.render = func(ctx context.Context, o *options, specs []*portfolio.Spec) ([]byte, error) {
		return nil, fmt.Errorf("portfolio %s, asset %q: %w", "p1", "ZQXWVT",
			&marketdata.UnknownIdentifierError{
				ID:       "ZQXWVT",
				Failures: errors.New("ticker ZQXWVT: no usable source (yahoo: HTTP 404)"),
			})
	}
	rec := serveGetFrom(t, h, "/view?p=ZQXWVT:100", "198.51.100.4")
	if rec.Code != http.StatusNotFound || !strings.Contains(rec.Body.String(), "no source quotes ZQXWVT") {
		t.Errorf("an identifier nothing quotes is a 404 naming it: code=%d body=%q", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "no usable source") {
		t.Error("the per-source detail belongs in the log, not in the page")
	}

	s.render = func(ctx context.Context, o *options, specs []*portfolio.Spec) ([]byte, error) {
		return nil, fmt.Errorf("portfolio %s, asset %q: %w", "p1", "IWDA",
			errors.New("downloading IWDA failed (yahoo: HTTP 500; stooq: HTTP 500)"))
	}
	rec = serveGetFrom(t, h, "/view?p=IWDA:100", "198.51.100.4")
	if rec.Code != http.StatusInternalServerError ||
		!strings.Contains(rec.Body.String(), "the comparison failed") {
		t.Errorf("an upstream outage stays a 500: code=%d body=%q", rec.Code, rec.Body.String())
	}
}

// With the feature off (the default), the whole surface behaves exactly as
// before: a foreign identifier is a 400, whatever its shape.
func TestServeForeignOffByDefault(t *testing.T) {
	s, _ := testServer(t)
	if s.foreign != nil {
		t.Fatal("the default options must leave the foreign-identifier budget off")
	}
	h := s.handler(fireBuild{})
	rec := serveGetFrom(t, h, "/view?p=DGRO:100", "198.51.100.1")
	if rec.Code != 400 || !strings.Contains(rec.Body.String(), "not in the local catalog") {
		t.Errorf("catalog-only server: code=%d body=%q", rec.Code, rec.Body.String())
	}
}

// The composer only advertises live identifiers when the server accepts them:
// the front end reds an unknown id otherwise.
func TestComposerForeignCaps(t *testing.T) {
	vr, err := parseViewQuery(mustQuery(t, "p=IWDA:100"), viewBase(), nil)
	if err != nil {
		t.Fatal(err)
	}
	off := string(composerMount(vr, 0))
	if strings.Contains(off, `&#34;foreign&#34;:true`) || strings.Contains(off, "per hour outside the catalog") {
		t.Error("a catalog-only server must not advertise live identifiers")
	}
	on := string(composerMount(vr, 10))
	if !strings.Contains(on, `&#34;foreign&#34;:true`) {
		t.Error("the caps must tell the front end that foreign identifiers are accepted")
	}
	if !strings.Contains(on, "10 new ones per hour outside the catalog") {
		t.Error("the panel must state the allowance")
	}
}

func TestForeignCacheChecksWaitForCapacity(t *testing.T) {
	s := foreignServer(t, 1, 2)
	req := httptest.NewRequest(http.MethodGet, "/view", nil)
	gate := s.foreignGate(req)
	calls := 0
	gate.cached = func(string) bool { calls++; return true }
	// Use one occupied slot and a zero-length waiting room.
	s.sem = make(chan struct{}, 1)
	s.sem <- struct{}{}
	s.workQueue = make(chan struct{})
	err := gate.charge([]string{"DGRO"})
	if err == nil || requestStatus(err) != http.StatusServiceUnavailable || calls != 0 {
		t.Fatalf("busy cache check: %v, calls %d", err, calls)
	}
	<-s.sem
	if err := gate.charge([]string{"DGRO"}); err != nil || calls != 1 || len(s.sem) != 0 {
		t.Fatalf("admitted cache check: %v, calls %d, held %d", err, calls, len(s.sem))
	}
}

// Time spent waiting to check the first portfolio comes out of the same
// budget as the subsequent portfolios and the render or cold-panel build.
func TestForeignChecksShareWorkDeadline(t *testing.T) {
	for _, tc := range []struct {
		path   string
		budget time.Duration
	}{
		{"/view?p=DGRO&p=SCHG", viewTimeout},
		{"/firesimulator/p/DGRO/", 90 * time.Second},
	} {
		t.Run(tc.path, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				s := foreignServer(t, 5, 10)
				s.sem = make(chan struct{}, 1)
				s.sem <- struct{}{}
				start := time.Now()
				var deadline time.Time
				s.render = func(ctx context.Context, _ *options, _ []*portfolio.Spec) ([]byte, error) {
					deadline, _ = ctx.Deadline()
					return []byte("ok"), nil
				}
				s.buildPanel = func(ctx context.Context, spec *portfolio.Spec) fireBuild {
					deadline, _ = ctx.Deadline()
					return fireBuild{panel: &scenario.Panel{}, labels: stubLabels(spec)}
				}
				h := s.handler(fireBuild{})
				req := httptest.NewRequest(http.MethodGet, tc.path, nil)
				rec := httptest.NewRecorder()
				go h.ServeHTTP(rec, req)
				synctest.Wait()
				time.Sleep(5 * time.Second)
				<-s.sem
				synctest.Wait()
				if rec.Code != http.StatusOK || !deadline.Equal(start.Add(tc.budget)) {
					t.Fatalf("status %d, work deadline %v after start, want %v", rec.Code, deadline.Sub(start), tc.budget)
				}
			})
		})
	}
}

func TestComposedFireAppKeepsClientDeadline(t *testing.T) {
	s := foreignServer(t, 5, 10)
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Minute)
	defer cancel()
	want, _ := ctx.Deadline()
	var got time.Time
	s.fireBySpec["DGRO"] = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, _ = r.Context().Deadline()
		w.WriteHeader(http.StatusNoContent)
	})
	req := httptest.NewRequest(http.MethodPost, "/firesimulator/p/DGRO/api/sim", nil).WithContext(ctx)
	rec := httptest.NewRecorder()
	s.handler(fireBuild{}).ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent || !got.Equal(want) {
		t.Fatalf("app received status %d, deadline %v, want %v", rec.Code, got, want)
	}
}

func TestWarmForeignMountSkipsComparatorAdmission(t *testing.T) {
	s := foreignServer(t, 2, 4)
	h := s.handler(fireBuild{})
	const prefix = "/firesimulator/p/DGRO/"
	if got := serveGetFrom(t, h, prefix, "192.0.2.1"); got.Code != 200 {
		t.Fatalf("cold mount: %d", got.Code)
	}
	if s.fireBySpec["DGRO"] == nil {
		t.Fatal("cold build never cached the mount")
	}
	s.sem = make(chan struct{}, 1)
	s.sem <- struct{}{}
	s.workQueue = make(chan struct{})
	// A call to Client.Cached would be a nil-receiver error. Serving the
	// prepared panel needs neither the market-data client nor another slot.
	s.client = nil
	const n = 24
	start := make(chan struct{})
	statuses := make(chan int, n)
	for i := range n {
		go func() {
			<-start
			w := httptest.NewRecorder()
			var req *http.Request
			switch i % 3 {
			case 0:
				req = httptest.NewRequest(http.MethodGet, prefix+"api/meta", nil)
			case 1:
				req = httptest.NewRequest(http.MethodGet, prefix+"theme.css", nil)
			case 2:
				req = httptest.NewRequest(http.MethodPost, prefix+"api/path", strings.NewReader("{}"))
			}
			h.ServeHTTP(w, req)
			statuses <- w.Code
		}()
	}
	close(start)
	for range n {
		if code := <-statuses; code != 200 {
			t.Errorf("warm mount status %d", code)
		}
	}
	if got := serveGetFrom(t, h, "/firesimulator/p/DGRO", "192.0.2.1"); got.Code != 301 {
		t.Errorf("warm redirect touched the comparator: %d", got.Code)
	}
}

func TestViewValidatesAllPortfoliosBeforeAdmission(t *testing.T) {
	s := foreignServer(t, 2, 4)
	h := s.handler(fireBuild{})
	s.sem = make(chan struct{}, 1)
	s.sem <- struct{}{}
	s.workQueue = make(chan struct{})
	for _, tc := range []struct {
		path string
		want int
	}{
		{"/view?p=DGRO&p=%5EGSPC", 400}, {"/view?p=DGRO&currency=INVALID", 400}, {"/view", 303},
		{"/view?p=DGRO&p=SCHG", 503},
	} {
		w := serveGetFrom(t, h, tc.path, "192.0.2.1")
		if w.Code != tc.want {
			t.Errorf("%s: got %d, want %d", tc.path, w.Code, tc.want)
		}
	}
}

func TestForeignCancellationDuringDiskCheck(t *testing.T) {
	s := foreignServer(t, 1, 1)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	gate := s.foreignGate(httptest.NewRequest(http.MethodGet, "/view", nil).WithContext(ctx))
	calls := 0
	gate.cached = func(string) bool { calls++; cancel(); return false }
	err := gate.charge([]string{"DGRO", "SCHG"})
	if !errors.Is(err, context.Canceled) || calls != 1 || len(s.sem) != 0 || len(s.foreign.all.at) != 0 {
		t.Fatalf("got %v, disk checks %d, held slots %d, charges %d", err, calls, len(s.sem), len(s.foreign.all.at))
	}
}

func TestComposedRedirectPreservesForeignAllowance(t *testing.T) {
	s := foreignServer(t, 1, 1)
	h := s.handler(fireBuild{})
	for _, p := range []string{"/firesimulator/p/%5EGSPC", "/firesimulator/p/DGRO:bad"} {
		if w := serveGetFrom(t, h, p, "192.0.2.1"); w.Code != 400 {
			t.Fatalf("malformed spec %s returned %d", p, w.Code)
		}
	}
	const path = "/firesimulator/p/DGRO"
	w := serveGetFrom(t, h, path, "192.0.2.1")
	if w.Code != 301 || w.Header().Get("Location") != path+"/" || len(s.foreign.all.at) != 0 {
		t.Fatalf("redirect %d to %q, charges %d", w.Code, w.Header().Get("Location"), len(s.foreign.all.at))
	}
	w = serveGetFrom(t, h, w.Header().Get("Location"), "192.0.2.1")
	if w.Code != 200 || len(s.foreign.all.at) != 1 {
		t.Fatalf("first build returned %d, charges %d", w.Code, len(s.foreign.all.at))
	}
	if w := serveGetFrom(t, h, "/firesimulator/p/SCHG/", "192.0.2.1"); w.Code != 429 {
		t.Fatalf("second foreign holding returned %d", w.Code)
	}
}

func TestViewAdmissionCancellationStatus(t *testing.T) {
	s := foreignServer(t, 1, 1)
	h := s.handler(fireBuild{})
	for _, expired := range []bool{false, true} {
		var ctx context.Context
		var cancel context.CancelFunc
		want := http.StatusServiceUnavailable
		if expired {
			ctx, cancel = context.WithTimeout(t.Context(), 0)
			want = http.StatusGatewayTimeout
		} else {
			ctx, cancel = context.WithCancel(t.Context())
		}
		cancel()
		req := httptest.NewRequest(http.MethodGet, "/view?p=DGRO", nil).WithContext(ctx)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("expired %t: status %d, want %d", expired, w.Code, want)
		}
	}
}

func TestChargeAdmittedEmptyOrDisabled(t *testing.T) {
	var off *foreignGate
	for _, g := range []*foreignGate{off, {}} {
		if err := g.chargeAdmitted([]string{"DGRO"}); err != nil {
			t.Fatal(err)
		}
	}
	g := &foreignGate{budget: newForeignBudget(1, 1, time.Hour)}
	if err := g.chargeAdmitted(nil); err != nil {
		t.Fatal(err)
	}
}

// adhocSpec exercises parsing followed by the first-load budget check.
func adhocSpec(raw string, n int, gate *foreignGate) (*portfolio.Spec, error) {
	spec, foreign, err := parseAdhocSpec(raw, n, gate)
	if err != nil {
		return nil, err
	}
	if err := gate.charge(foreign); err != nil {
		return nil, err
	}
	return spec, nil
}
