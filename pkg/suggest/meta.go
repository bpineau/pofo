package suggest

import (
	"encoding/json"
	"io"
	"sync"

	"github.com/bpineau/pofo/pkg/datasets"
)

// Meta is the factual metadata of one catalog asset. It is an alias for the
// canonical datasets.Asset (a full row of pkg/datasets/assetmeta/assets.json):
// load the bundled catalog directly with BundledMeta or datasets.Catalog, or
// decode any reader of the same JSON with LoadMeta.
type Meta = datasets.Asset

var bundledMeta = sync.OnceValue(func() map[string]Meta {
	list := datasets.Catalog()
	m := make(map[string]Meta, 2*len(list))
	for _, e := range list {
		m[e.ID] = e
		if e.ISIN != "" {
			m[e.ISIN] = e
		}
	}
	return m
})

// BundledMeta returns the bundled asset catalog keyed by both canonical id and
// ISIN, decoded once per process and shared with datasets.Catalog. Callers must
// treat the returned map and nested fields on its entries as read-only.
func BundledMeta() map[string]Meta {
	return bundledMeta()
}

// LoadMeta decodes a JSON array of assets (e.g. datasets.AssetMeta) into a
// map keyed by both the canonical id and the ISIN, so either resolves.
// Resolve a ticker/alias to its id with marketdata.CanonicalID before
// indexing the map.
func LoadMeta(r io.Reader) (map[string]Meta, error) {
	var list []Meta
	if err := json.NewDecoder(r).Decode(&list); err != nil {
		return nil, err
	}
	m := make(map[string]Meta, 2*len(list))
	for _, e := range list {
		m[e.ID] = e
		if e.ISIN != "" {
			m[e.ISIN] = e
		}
	}
	return m, nil
}
