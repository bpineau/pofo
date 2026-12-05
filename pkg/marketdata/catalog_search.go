package marketdata

import (
	"slices"
	"strings"
	"sync"

	"github.com/bpineau/pofo/pkg/datasets"
)

// CatalogQuery filters the embedded asset catalog in [SearchCatalog]. Every
// field is optional; the zero value returns the full catalog sorted by ID.
type CatalogQuery struct {
	Query      string // Case-insensitive substring matched against ID, ISIN, aliases and name.
	AssetClass string // Exact asset_class filter (empty matches all classes).
	Currency   string // Exact quote currency filter (empty matches all currencies).
}

// SearchCatalog searches the embedded catalog without network access and
// returns matching records in deterministic order: exact matches on ID, ISIN
// or alias first, then substring matches on ID or name, each group sorted by
// canonical ID.
func SearchCatalog(q CatalogQuery) []datasets.Asset {
	needle := strings.ToLower(strings.TrimSpace(q.Query))
	resolved, known := Lookup(q.Query)
	var exact, rest []datasets.Asset
	for _, a := range datasets.Catalog() {
		if q.AssetClass != "" && a.AssetClass != q.AssetClass {
			continue
		}
		if q.Currency != "" && a.Currency != q.Currency {
			continue
		}
		match := known && a.ID == resolved.ID ||
			strings.EqualFold(a.ID, needle) ||
			needle != "" && strings.EqualFold(a.ISIN, needle) ||
			slices.ContainsFunc(a.Aliases, func(v string) bool { return strings.EqualFold(v, needle) })
		if match {
			exact = append(exact, a)
		} else if needle == "" ||
			strings.Contains(strings.ToLower(a.Name), needle) ||
			strings.Contains(strings.ToLower(a.ID), needle) {
			rest = append(rest, a)
		}
	}
	byID := func(a, b datasets.Asset) int { return strings.Compare(a.ID, b.ID) }
	slices.SortFunc(exact, byID)
	slices.SortFunc(rest, byID)
	return append(exact, rest...)
}

// BundledInfo describes one series returned by [Bundled] without requiring
// the caller to open and parse every embedded CSV.
type BundledInfo struct {
	ID         string // Canonical identifier accepted by Bundled (e.g. "SP500-USD", "IE00B4L5Y983SIM").
	Kind       string // Classification: "simdata", "index", "rate", "inflation", or "refdata".
	Name       string // Human-readable series name from the catalog or file header.
	Currency   string // Quote currency when known (empty for rates, inflation, or currency-free shapes).
	AssetClass string // Catalog asset class when the entry belongs to the catalog.
	ISIN       string // ISIN when the entry belongs to a catalog fund.
}

var bundledInfos = sync.OnceValue(func() []BundledInfo {
	ids := BundledIDs()
	out := make([]BundledInfo, 0, len(ids))
	for _, id := range ids {
		info := BundledInfo{ID: id}
		base, sim := SplitSim(id)
		if a, ok := catalogByID()[CanonicalID(base)]; ok {
			info.Name = a.Name
			info.Currency = a.Currency
			info.AssetClass = a.AssetClass
			info.ISIN = a.ISIN
			if info.ISIN == "" && IsISIN(a.ID) {
				info.ISIN = a.ID
			}
			if sim {
				info.Kind = "simdata"
			} else {
				info.Kind = "index"
			}
			out = append(out, info)
			continue
		}
		info.Currency = refdataCurrency(id)
		switch {
		case IsRate(id):
			info.Kind = "rate"
		case IsPriceIndex(id):
			info.Kind = "inflation"
		default:
			info.Kind = "refdata"
		}
		if s, err := Bundled(id); err == nil {
			info.Name = s.Name
			if info.Currency == "" {
				info.Currency = s.Currency
			}
		}
		out = append(out, info)
	}
	return out
})

// DescribeBundled returns metadata for every series [Bundled] can serve,
// sorted by ID, including catalog SIM reconstructions, catalog indices, and
// bundled reference/rate/inflation series.
func DescribeBundled() []BundledInfo {
	return slices.Clone(bundledInfos())
}
