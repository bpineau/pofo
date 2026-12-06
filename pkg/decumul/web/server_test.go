package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/bpineau/pofo/pkg/webui"
)

func TestAPISim(t *testing.T) {
	body, _ := json.Marshal(Params{
		Capital: 1_500_000, NeedAnnual: 48000, BufferYears: 3,
		Mu: 0.035, Sigma: 0.12, Df: 6, Years: 35, NPaths: 3000, TaxRate: 0.30,
	})
	req := httptest.NewRequest(http.MethodPost, "/api/sim", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	Handler(nil, nil).ServeHTTP(rec, req)
	if rec.Code != 200 {
		t.Fatalf("status = %d", rec.Code)
	}
	var res Result
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("bad json: %v", err)
	}
	if res.ArbitrageSVG == "" || len(res.Cards) == 0 {
		t.Errorf("empty result: %+v", res.Cards)
	}
}

func TestServesFontsCSS(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/fonts.css", nil)
	rec := httptest.NewRecorder()
	Handler(nil, nil).ServeHTTP(rec, req)
	if rec.Code != 200 || rec.Header().Get("Content-Type") != "text/css; charset=utf-8" ||
		!bytes.Contains(rec.Body.Bytes(), []byte("Instrument Sans")) {
		t.Errorf("fonts.css not served: %d %q", rec.Code, rec.Header().Get("Content-Type"))
	}
}

// metaOf reads /api/meta off a handler built with the given options.
func metaOf(t *testing.T, opts ...Option) map[string]any {
	t.Helper()
	rec := httptest.NewRecorder()
	Handler(nil, nil, opts...).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/meta", nil))
	if rec.Code != 200 {
		t.Fatalf("status = %d", rec.Code)
	}
	var meta map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &meta); err != nil {
		t.Fatalf("bad json: %v", err)
	}
	return meta
}

// The bare mount announces a generic market and no loader: the front end
// then shows the "generic market" pill and the static command-line hint.
func TestMetaWithoutPickerOrLabel(t *testing.T) {
	meta := metaOf(t)
	if got, ok := meta["sourceLabel"].(string); !ok || got != "" {
		t.Errorf("sourceLabel = %v, want an empty string", meta["sourceLabel"])
	}
	if _, ok := meta["picker"]; ok {
		t.Errorf("picker present without WithPicker: %v", meta["picker"])
	}
	if meta["hasPanel"] != false {
		t.Errorf("hasPanel = %v, want false", meta["hasPanel"])
	}
}

// A -serve mount carries both its provenance label and the loader payload
// the drawer's empty state is built from.
func TestMetaWithPickerAndLabel(t *testing.T) {
	meta := metaOf(t,
		WithSourceLabel("dragon-decumulation-household"),
		WithPicker(Picker{
			Base:       "/firesimulator",
			CatalogURL: "/catalog.json",
			ViewURL:    "/view",
			Examples:   []ExampleRef{{Name: "all-weather-dalio", Title: "All Weather", Blurb: "modernized"}},
		}))
	if meta["sourceLabel"] != "dragon-decumulation-household" {
		t.Errorf("sourceLabel = %v", meta["sourceLabel"])
	}
	p, ok := meta["picker"].(map[string]any)
	if !ok {
		t.Fatalf("picker = %v, want an object", meta["picker"])
	}
	if p["base"] != "/firesimulator" || p["catalogURL"] != "/catalog.json" || p["viewURL"] != "/view" {
		t.Errorf("picker mount = %v", p)
	}
	exs, ok := p["examples"].([]any)
	if !ok || len(exs) != 1 {
		t.Fatalf("examples = %v", p["examples"])
	}
	ex := exs[0].(map[string]any)
	if ex["name"] != "all-weather-dalio" || ex["title"] != "All Weather" || ex["blurb"] != "modernized" {
		t.Errorf("example = %v", ex)
	}
}

func TestServesIndex(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	Handler(nil, nil).ServeHTTP(rec, req)
	if rec.Code != 200 || !bytes.Contains(rec.Body.Bytes(), []byte("<html")) {
		t.Errorf("index not served: %d", rec.Code)
	}
}

// The offline mount serves both editions of the FIRE book, each pointing at
// the other: the -fire explorer is a complete, self-contained reading surface.
func TestFirebookMounts(t *testing.T) {
	// The hreflang hrefs are fully qualified, built from the request's own
	// origin (httptest's default host).
	for path, want := range map[string]string{
		"/firebook/fr/": `<link rel="alternate" hreflang="en" href="http://example.com/firebook/en/">`,
		"/firebook/en/": `<link rel="alternate" hreflang="fr" href="http://example.com/firebook/fr/">`,
	} {
		rec := httptest.NewRecorder()
		Handler(nil, nil).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Errorf("%s: status = %d", path, rec.Code)
		}
		if !strings.Contains(rec.Body.String(), want) {
			t.Errorf("%s: misses the cross-edition link %q", path, want)
		}
	}
}

// The standalone explorer publishes the same machine-readable root files as
// the -serve constellation: a crawler or an agent that lands on this mount
// finds the book the same way.
func TestSEORootFiles(t *testing.T) {
	for path, want := range map[string]string{
		"/robots.txt":  "Sitemap: http://example.com/sitemap.xml",
		"/sitemap.xml": "<loc>http://example.com/firebook/fr/</loc>",
		"/llms.txt":    "# pofo",
		// Each edition's Atom feed rides its own mount, so this server
		// publishes them too, absolute URLs and all.
		"/firebook/fr/feed.xml": `<link rel="self" type="application/atom+xml; charset=utf-8" ` +
			`href="http://example.com/firebook/fr/feed.xml"/>`,
		"/firebook/en/feed.xml": `<title>The Quiet FIRE</title>`,
	} {
		rec := httptest.NewRecorder()
		Handler(nil, nil).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Errorf("%s: status = %d", path, rec.Code)
		}
		if !strings.Contains(rec.Body.String(), want) {
			t.Errorf("%s: misses %q", path, want)
		}
	}
}

// The IndexNow ownership key file is off unless a mount is told it is a public
// host with a key of its own.
func TestIndexNowKeyOption(t *testing.T) {
	const key = "1a2b3c4d5e6f7890"
	rec := httptest.NewRecorder()
	Handler(nil, nil).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/"+key+".txt", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("without the option: status %d, want 404", rec.Code)
	}
	rec = httptest.NewRecorder()
	Handler(nil, nil, WithIndexNowKey(key)).ServeHTTP(rec,
		httptest.NewRequest(http.MethodGet, "/"+key+".txt", nil))
	if rec.Code != http.StatusOK || rec.Body.String() != key {
		t.Errorf("key file: status %d body %q, want 200 and the key", rec.Code, rec.Body.String())
	}
}

// WithBeaconToken is the analytics half of the same bargain: off by default, and
// when a mount is told it is a public host, on every HTML page it serves, the
// book editions under it included, and on nothing else.
func TestBeaconTokenOption(t *testing.T) {
	const token = "0123456789abcdef0123456789abcdef"
	pages := []string{"/", "/firebook/fr/", "/firebook/en/"}
	others := []string{"/sitemap.xml", "/robots.txt", "/llms.txt",
		"/firebook/fr/feed.xml", "/theme.css", "/favicon.svg"}

	off := Handler(nil, nil)
	for _, path := range append(append([]string{}, pages...), others...) {
		rec := httptest.NewRecorder()
		off.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if strings.Contains(rec.Body.String(), "cloudflareinsights") {
			t.Errorf("%s: analytics markup without the option", path)
		}
	}

	on := Handler(nil, nil, WithBeaconToken(token))
	want := webui.BeaconSnippet(token)
	for _, path := range pages {
		rec := httptest.NewRecorder()
		on.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), want) {
			t.Errorf("%s: status %d, no analytics tag", path, rec.Code)
		}
	}
	for _, path := range others {
		rec := httptest.NewRecorder()
		on.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if strings.Contains(rec.Body.String(), "cloudflareinsights") {
			t.Errorf("%s: a non-page must carry no analytics markup", path)
		}
	}
}

// Embedded marks a mount as an inner app under a larger site: the page and
// its API stay, the book mounts and the site files disappear, so a crawler
// wandering under the mount cannot find a republished book or a second
// sitemap.
func TestEmbeddedOption(t *testing.T) {
	h := Handler(nil, nil, Embedded())
	for _, path := range []string{"/", "/api/meta"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Errorf("embedded %s: status %d, want 200", path, rec.Code)
		}
	}
	for _, path := range []string{"/firebook/fr/", "/firebook/en/",
		"/firebook/fr/les-maths-du-4-pourcent", "/sitemap.xml", "/robots.txt",
		"/llms.txt"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusNotFound {
			t.Errorf("embedded %s: status %d, want 404", path, rec.Code)
		}
	}
	// The default handler is a site and keeps all of it.
	full := Handler(nil, nil)
	for _, path := range []string{"/firebook/fr/", "/sitemap.xml"} {
		rec := httptest.NewRecorder()
		full.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Errorf("standalone %s: status %d, want 200", path, rec.Code)
		}
	}
}

// Every href on the index page must be root-absolute (or external): a
// relative link resolved under an embedded mount (/firesimulator/e/<name>/)
// mints a crawlable 404 for every page that carries it, which is exactly how
// /firesimulator/e/<name>/firebook/... ended up in a search console.
func TestIndexLinksAbsolute(t *testing.T) {
	rec := httptest.NewRecorder()
	Handler(nil, nil, Embedded()).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	for _, m := range regexp.MustCompile(`<a [^>]*href="([^"]*)"`).FindAllStringSubmatch(rec.Body.String(), -1) {
		if href := m[1]; !strings.HasPrefix(href, "/") && !strings.HasPrefix(href, "http") {
			t.Errorf("index page: relative link href=%q; make it root-absolute", href)
		}
	}
}

// Every FIRE section whose figures come from an async /api/* call must declare
// its data-section key in index.html, be listed in ALL_SECTIONS, and clear its
// own stale state independently when its fresh response lands (or mark error on
// failure). The verdict panel, model strip and sticky plan bar are all wired.
func TestStaleSectionIndicators(t *testing.T) {
	h := Handler(nil, nil, Embedded())
	get := func(path string) string {
		t.Helper()
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s: status %d", path, rec.Code)
		}
		return rec.Body.String()
	}
	html := get("/")
	js := get("/app.js")
	css := get("/app.css")

	htmlKeys := map[string]int{}
	for _, m := range regexp.MustCompile(`data-section="([^"]+)"`).FindAllStringSubmatch(html, -1) {
		htmlKeys[m[1]]++
	}
	if len(htmlKeys) == 0 {
		t.Fatal("index.html declares no data-section attributes")
	}
	// Hero verdict, hero model strip and sticky plan bar must all track models.
	for _, want := range []string{
		`<div id="planbar" data-section="models"`,
		`<div class="hero-verdict" data-section="models">`,
		`<div class="hero-models" data-section="models">`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("index.html missing stale wiring %q", want)
		}
	}
	// Every section in index.html must be in ALL_SECTIONS and cleared by markFresh & markError.
	m := regexp.MustCompile(`(?s)const ALL_SECTIONS = \[(.*?)\];`).FindStringSubmatch(js)
	if m == nil {
		t.Fatal("app.js missing ALL_SECTIONS")
	}
	jsKeys := map[string]bool{}
	for _, km := range regexp.MustCompile(`"([^"]+)"`).FindAllStringSubmatch(m[1], -1) {
		jsKeys[km[1]] = true
	}
	for k := range htmlKeys {
		if !jsKeys[k] {
			t.Errorf("data-section=%q in index.html missing from ALL_SECTIONS in app.js", k)
		}
	}
	for k := range jsKeys {
		if htmlKeys[k] == 0 {
			t.Errorf("ALL_SECTIONS key %q has no matching data-section in index.html", k)
		}
		if !strings.Contains(js, `markFresh("`+k+`", id)`) {
			t.Errorf("app.js never calls markFresh(%q, id)", k)
		}
		if !strings.Contains(js, `markError("`+k+`", id)`) {
			t.Errorf("app.js never calls markError(%q, id)", k)
		}
	}
	if !strings.Contains(js, "const STALE_GRACE_MS = 120;") {
		t.Error("app.js missing 120ms stale grace period")
	}
	if strings.Contains(js, "slowTimer") || !strings.Contains(js, "runSlow(b, id);") {
		t.Error("app.js must chain runSlow(b, id) after Tier 2 without a fixed slowTimer")
	}
	if !strings.Contains(css, `[data-section][data-stale="true"]`) || !strings.Contains(css, "prefers-reduced-motion") {
		t.Error("app.css missing stale section styles or reduced-motion guard")
	}
}
