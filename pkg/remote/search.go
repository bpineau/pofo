package remote

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/bpineau/pofo/pkg/datasets"
	"github.com/bpineau/pofo/pkg/marketdata"
)

var catalog = sync.OnceValue(datasets.Catalog)
var assetClasses = sync.OnceValue(func() []string {
	classes := map[string]bool{}
	for _, a := range catalog() {
		if a.AssetClass != "" {
			classes[a.AssetClass] = true
		}
	}
	return slices.Sorted(maps.Keys(classes))
})
var extensions = sync.OnceValue(func() map[string]bool {
	out := map[string]bool{}
	for _, id := range marketdata.BundledIDs() {
		base, sim := marketdata.SplitSim(id)
		if sim {
			out[marketdata.CanonicalID(base)] = true
		}
	}
	return out
})

func identity(a datasets.Asset) Identity {
	i := Identity{ID: a.ID, Name: a.Name, ISIN: a.ISIN, AssetClass: a.AssetClass, QuoteCurrency: a.Currency, ExtendedHistoryAvailable: extensions()[a.ID]}
	if i.ISIN == "" && marketdata.IsISIN(a.ID) {
		i.ISIN = a.ID
	}
	if a.Fees > 0 {
		i.TERPct = ptr(a.Fees * 100)
	}
	return i
}

func bundledIdentity(b marketdata.BundledInfo) Identity {
	return Identity{
		ID:                       b.ID,
		Name:                     b.Name,
		Kind:                     b.Kind,
		ISIN:                     b.ISIN,
		AssetClass:               b.AssetClass,
		QuoteCurrency:            b.Currency,
		ExtendedHistoryAvailable: b.Kind == "simdata",
	}
}

type cursor struct {
	Offset   int    `json:"o"`
	Revision string `json:"r"`
	Filter   string `json:"f"`
}

func (s *Service) search(in SearchInput, r *Result) (SearchData, error) {
	out := SearchData{
		Items:             []Identity{},
		CompositionSyntax: "Compose IDs left-to-right (max 4 ops, % in text): <id>@plus(<pct>)|@fee(<pct>)|@real(<cpi>)|@excess(<cash>)|@hedge(<CCY>[~from=<id>][~to=<id>])|@lever(<k>[~cash=<id>][~spread=<pct>])|@ratio(<other>)|@cash[(ACT360|ACT365|ACT36525)]",
	}
	limit := def(in.Limit, 10, "limit", r)
	if utf8.RuneCountInString(in.Query) > 200 || limit < 1 || limit > 50 {
		return out, invalid("query/limit", "Query is limited to 200 characters; limit must be 1 through 50.")
	}
	scope := in.Scope
	if scope == "" {
		scope = "catalog"
	}
	if scope != "catalog" && scope != "bundled" && scope != "all" {
		return out, invalid("scope", "Scope must be catalog, bundled, or all.")
	}
	classes, currencies := map[string]bool{}, map[string]bool{}
	for _, a := range catalog() {
		classes[a.AssetClass] = true
		currencies[a.Currency] = true
	}
	if scope != "catalog" {
		for _, b := range marketdata.DescribeBundled() {
			if b.Currency != "" {
				currencies[b.Currency] = true
			}
		}
	}
	if in.AssetClass != "" && !classes[in.AssetClass] {
		return out, invalid("asset_class", "Unknown catalog asset class; valid values: "+strings.Join(assetClasses(), ", ")+".")
	}
	if in.Currency != "" && !currencies[in.Currency] {
		return out, invalid("currency", "Unknown catalog quote currency.")
	}
	q := strings.ToLower(strings.TrimSpace(in.Query))
	h := sha256.Sum256([]byte(q + "\x00" + in.AssetClass + "\x00" + in.Currency + "\x00" + scope))
	finger := hex.EncodeToString(h[:8])
	rev := s.Version + ":" + revision()
	offset := 0
	if in.Cursor != "" {
		b, e := base64.RawURLEncoding.DecodeString(in.Cursor)
		var c cursor
		if e != nil || json.Unmarshal(b, &c) != nil || c.Revision != rev || c.Filter != finger || c.Offset < 0 {
			return out, invalid("cursor", "Invalid or expired cursor; restart pagination.")
		}
		offset = c.Offset
	}

	var items []Identity
	seen := map[string]bool{}
	if scope == "catalog" || scope == "all" {
		for _, a := range marketdata.SearchCatalog(marketdata.CatalogQuery{
			Query:      in.Query,
			AssetClass: in.AssetClass,
			Currency:   in.Currency,
		}) {
			items = append(items, identity(a))
			seen[a.ID] = true
		}
	}
	if scope == "bundled" || scope == "all" {
		var exact, rest []Identity
		for _, b := range marketdata.DescribeBundled() {
			if scope == "all" && seen[b.ID] {
				continue
			}
			if in.AssetClass != "" && b.AssetClass != in.AssetClass {
				continue
			}
			if in.Currency != "" && b.Currency != in.Currency {
				continue
			}
			if strings.EqualFold(b.ID, q) {
				exact = append(exact, bundledIdentity(b))
			} else if q == "" || strings.Contains(strings.ToLower(b.ID), q) || strings.Contains(strings.ToLower(b.Name), q) {
				rest = append(rest, bundledIdentity(b))
			}
		}
		items = append(items, exact...)
		items = append(items, rest...)
	}

	if offset > len(items) {
		return out, invalid("cursor", "Cursor is outside this catalog page.")
	}
	end := min(offset+limit, len(items))
	out.Items = append(out.Items, items[offset:end]...)
	if end < len(items) {
		b, _ := json.Marshal(cursor{end, rev, finger})
		out.NextCursor = base64.RawURLEncoding.EncodeToString(b)
	}
	return out, nil
}
