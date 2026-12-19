package marketdata

import (
	"cmp"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// cacheFormat is stamped on every file this package writes, so a fix that
// changes what a correct file contains can tell its own output from the
// output of the code it replaced. It is NOT a blanket invalidation: a bump
// costs every user a full refetch of every instrument, which is the wrong
// price for a fault that touches a handful of series, so each bump names the
// fingerprint of the files it distrusts (see misdated) and keeps the rest.
//
//	1: daily bars dated in the venue's own time zone (sessionDay). Before
//	   it, a session opening before midnight UTC landed a day early, which
//	   shows as a weekend-dated close on an exchange-traded series.
//	2: currency crosses dated on the session whose close they hold
//	   (crossSessionDay). An older cross file has no fingerprint (its winter
//	   is simply a day late), so every cross below 2 is distrusted; they are
//	   a handful of files.
//	3: Morningstar charts request the currency they report. Older files from
//	   this provider could silently contain values in a different currency.
const cacheFormat = 3

// cacheFile is the JSON document stored in the cache directory, one per
// series view (a raw view lives under its own "SYMBOL~raw" identity).
// Dividend dates and amounts are parallel arrays; files written before the
// dividend columns existed simply load with none.
type cacheFile struct {
	Version       int       `json:"v,omitempty"`
	Symbol        string    `json:"symbol"`
	Name          string    `json:"name"`
	Currency      string    `json:"currency"`
	Source        string    `json:"source"`
	Warnings      []string  `json:"warnings,omitempty"`
	RequestedFrom string    `json:"requested_from"`
	FetchedAt     time.Time `json:"fetched_at"`
	Dates         []string  `json:"dates"`
	Closes        []float64 `json:"closes"`
	DivDates      []string  `json:"div_dates,omitempty"`
	DivAmounts    []float64 `json:"div_amounts,omitempty"`
}

func (c *Client) cachePath(symbol string) string {
	return filepath.Join(c.CacheDir, sanitizeFilename(symbol)+".json")
}

// loadCache returns the cached series for symbol if it is fresh enough, was
// downloaded with a start date covering the requested one, and is not a file
// an older format left mis-dated (see cacheFormat and misdated): such a file
// is refetched rather than served, while the stale-cache fallback below still
// reads it, an outdated date being better than no data during an outage. An
// Offline client takes a file of any age: what it holds is all there is.
func (c *Client) loadCache(symbol string, from time.Time) (*Series, bool) {
	return c.loadCacheContext(context.Background(), symbol, from)
}

func (c *Client) loadCacheContext(ctx context.Context, symbol string, from time.Time) (*Series, bool) {
	offline := c.Offline && !cacheOnly(ctx)
	s, cf, ok := c.loadCacheEntryMode(symbol, from, offline)
	if !ok || (!offline && time.Since(cf.FetchedAt) > c.MaxAge) {
		return nil, false
	}
	if misdated(s, cf.Version) {
		c.Logf("cached %s was written before the session-day fix and shows it: downloading again…", symbol)
		return nil, false
	}
	return s, true
}

// misdated reports a file that a later cacheFormat distrusts. Format 1's
// fingerprint is an exchange-traded series carrying a Saturday or Sunday
// close: the venues that legitimately trade at the weekend (Tel Aviv on
// Sunday, a crypto pair every day) simply refetch once and are then stamped
// with the current format like everything else. Format 2 distrusts every
// currency cross written before it, the old cross dating having no
// fingerprint (see crossSessionDay).
func misdated(s *Series, version int) bool {
	if version >= cacheFormat {
		return false
	}
	if _, _, isCross := fxCross(s.Symbol); isCross {
		return version < 2
	}
	if version >= 1 {
		return false
	}
	for _, p := range s.Points {
		if wd := p.Date.Weekday(); wd == time.Saturday || wd == time.Sunday {
			return true
		}
	}
	return false
}

// loadCacheAnyAge returns the cached series for symbol regardless of its
// age, along with its download time. It backs the stale-cache fallback: a
// failed refresh must never lose previously downloaded data.
func (c *Client) loadCacheAnyAge(symbol string, from time.Time) (*Series, time.Time, bool) {
	s, cf, ok := c.loadCacheEntry(symbol, from)
	return s, cf.FetchedAt, ok
}

// loadCacheEntry reads a cache file and returns the series it holds together
// with the envelope, so a caller can judge the file as well as the data. A
// file downloaded from a later start than from is refused, since a refetch
// would be deeper, except by an Offline client, which has no refetch to wait
// for and serves the shorter history.
func (c *Client) loadCacheEntry(symbol string, from time.Time) (*Series, cacheFile, bool) {
	return c.loadCacheEntryMode(symbol, from, c.Offline)
}

func (c *Client) loadCacheEntryMode(symbol string, from time.Time, offline bool) (*Series, cacheFile, bool) {
	if c.CacheDir == "" {
		return nil, cacheFile{}, false
	}
	data, err := os.ReadFile(c.cachePath(symbol))
	if err != nil {
		return nil, cacheFile{}, false
	}
	var cf cacheFile
	if err := json.Unmarshal(data, &cf); err != nil || len(cf.Dates) == 0 || len(cf.Dates) != len(cf.Closes) {
		return nil, cacheFile{}, false
	}
	// An old Morningstar file has no evidence of the currency of its numbers.
	// Even a stale or offline fallback must not book them in the labelled currency.
	if cf.Source == "morningstar" && cf.Version < 3 {
		return nil, cacheFile{}, false
	}
	reqFrom, err := time.ParseInLocation("2006-01-02", cf.RequestedFrom, time.UTC)
	if err != nil || (reqFrom.After(from) && !offline) {
		return nil, cacheFile{}, false
	}
	s := &Series{Symbol: cf.Symbol, Name: cf.Name, Currency: cf.Currency, Source: cf.Source, Warnings: cf.Warnings, cacheFetchedAt: cf.FetchedAt, cacheRelaxed: offline && reqFrom.After(from)}
	s.Warnings = s.DataWarnings()
	for i, d := range cf.Dates {
		t, err := time.ParseInLocation("2006-01-02", d, time.UTC)
		if err != nil {
			return nil, cacheFile{}, false
		}
		if t.Before(from) {
			continue
		}
		s.Points = append(s.Points, Point{Date: t, Close: cf.Closes[i]})
	}
	if len(s.Points) == 0 {
		return nil, cacheFile{}, false
	}
	if len(cf.DivDates) == len(cf.DivAmounts) {
		for i, d := range cf.DivDates {
			t, err := time.ParseInLocation("2006-01-02", d, time.UTC)
			if err != nil || t.Before(from) {
				continue
			}
			s.Dividends = append(s.Dividends, Dividend{Date: t, Amount: cf.DivAmounts[i]})
		}
	}
	// A file written before the sub-unit rescaling existed still holds pence
	// under a "GBp" label; the rescaling is driven by that label, so reading it
	// back through the same pass heals the file without a format version.
	normalizeUnits(s)
	return s, cf, true
}

// saveCache persists a downloaded series under its own symbol; failures are
// logged, never fatal.
func (c *Client) saveCache(s *Series, from time.Time) {
	c.saveCacheAs(s.Symbol, s, from)
}

// saveCacheAs persists a downloaded series under an explicit cache identity
// (the view key: "VOO", "VOO~raw", or the original ISIN for fund sources).
func (c *Client) saveCacheAs(cacheID string, s *Series, from time.Time) {
	s.cacheFetchedAt = time.Now()
	s.cacheRelaxed = false
	cf := cacheFile{
		Symbol:        s.Symbol,
		Name:          s.Name,
		Currency:      s.Currency,
		Source:        s.Source,
		Warnings:      s.DataWarnings(),
		Version:       cacheFormat,
		RequestedFrom: from.UTC().Format("2006-01-02"),
		FetchedAt:     time.Now(),
		Dates:         make([]string, 0, len(s.Points)),
		Closes:        make([]float64, 0, len(s.Points)),
	}
	for _, p := range s.Points {
		cf.Dates = append(cf.Dates, p.Date.Format("2006-01-02"))
		cf.Closes = append(cf.Closes, p.Close)
	}
	for _, d := range s.Dividends {
		cf.DivDates = append(cf.DivDates, d.Date.Format("2006-01-02"))
		cf.DivAmounts = append(cf.DivAmounts, d.Amount)
	}
	data, err := json.Marshal(cf)
	if err != nil {
		return
	}
	c.writeCacheFile(c.cachePath(cacheID), data)
}

// writeCacheFile writes data atomically, creating the cache directory on
// demand. A cache-less client (empty CacheDir) never touches the disk.
//
// Each write goes through its OWN temporary file in the destination
// directory, closed before the rename: two writers sharing one "path.tmp"
// could truncate and rename the same inode while the other was still
// writing, leaving a file of one payload with another's tail. With a file
// apiece, concurrent writers each rename a complete payload and the last
// rename wins.
func (c *Client) writeCacheFile(path string, data []byte) {
	if c.CacheDir == "" {
		return
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		c.Logf("warning: cache directory unusable: %v", err)
		return
	}
	f, err := os.CreateTemp(dir, filepath.Base(path)+".*.tmp")
	if err != nil {
		c.Logf("warning: cache write failed: %v", err)
		return
	}
	tmp := f.Name()
	_, werr := f.Write(data)
	cerr := f.Close()
	if err := cmp.Or(werr, cerr, os.Chmod(tmp, 0o644)); err != nil {
		os.Remove(tmp)
		c.Logf("warning: cache write failed: %v", err)
		return
	}
	if err := os.Rename(tmp, path); err != nil {
		os.Remove(tmp)
		c.Logf("warning: cache write failed: %v", err)
	}
}

// sanitizeFilename keeps cache file names portable for symbols like ^GSPC or GC=F.
func sanitizeFilename(s string) string {
	out := make([]rune, 0, len(s))
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9',
			r == '.', r == '-', r == '_':
			out = append(out, r)
		default:
			out = append(out, '_')
		}
	}
	return string(out)
}

// Cached reports whether id's price history is already in this client's disk
// cache, fresh (Client.MaxAge) and deep enough to answer a long request: a
// fetch of it costs no upstream call. It follows a stored resolution, since an
// ISIN or a re-resolved ticker caches its history under the resolved symbol,
// and performs no network I/O and no writes. A cache-less client (empty
// CacheDir) always answers false.
//
// It exists for callers that must ration upstream requests rather than local
// ones: the web app charges an identifier outside the bundled catalog to a
// visitor's fetch budget only when it is not already cached here.
func (c *Client) Cached(id string) bool {
	base, _ := SplitSim(id)
	canonical := CanonicalID(base)
	from := resolveFrom()
	if res, ok := c.loadResolution(canonical); ok {
		// A fund source caches under the source AND the caller's identifier
		// (sourceCacheID); only Yahoo caches under the resolved symbol. Check
		// the resolution before any bare canonical file so a stray unprefixed
		// file (e.g. legacy DBMFE.json or colliding MTH.json) cannot mask a
		// missing pinned cache entry.
		if res.Source != "" && res.Source != "yahoo" {
			_, ok := c.loadCache(sourceCacheID(res.Source, canonical, false), from)
			return ok
		}
		if res.Symbol != "" {
			_, ok := c.loadCache(res.Symbol, from)
			return ok
		}
		return false
	}
	_, ok := c.loadCache(canonical, from)
	return ok
}
