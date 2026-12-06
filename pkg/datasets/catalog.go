package datasets

import (
	"encoding/json"
	"slices"
	"sync"
)

// StrategySingleStock is the Strategy of a record holding ONE issuer: a
// single-stock fund, an employee-savings vehicle invested in its employer's
// share. Consumers treat such a record apart, because its class label
// ("equity") describes a diversified fund and it is not one: the data doctor
// widens its plausibility band (marketdata.VerifyAsset) and the coverage
// advisor never proposes it (suggest.RankCandidates).
const StrategySingleStock = "single-stock"

// The NowcastAnchor values: which print of its nowcast proxy a fund's NAV of
// day D is struck on. An empty record anchors on the close, the convention of
// a fund valued after its market has closed; NowcastAnchorOpen belongs to a
// fund whose valuation rules name the opening price of the valuation day, whose
// nowcast must therefore leave that session's open-to-close move out of the
// anchor (marketdata.Client nowcast, docs/specs/eres-fcpe-design.md).
const (
	NowcastAnchorClose = "close"
	NowcastAnchorOpen  = "open"
)

// Asset is one row of the bundled asset catalog
// (pkg/datasets/assetmeta/assets.json): a fund, ETF, index or commodity with its
// resolution metadata (how to fetch its quotes) and its descriptive metadata
// (class, geography, sectors…). It is the single canonical catalog type,
// consumed across the toolkit (marketdata for resolution, suggest for the
// regime/factor analysis).
//
// Units: Fees is a published TER as a FRACTION per year (0.0020 for 0.20 %/yr,
// 0 = unknown; assets.json stores percentages and Asset's JSON codec converts
// at the boundary); Geography and Sectors map a label to a percent of holdings (each map sums to ~100);
// Leverage is a notional exposure multiple (1 = unlevered); Duration is in
// years (for a stacked fund, the effective duration of its bond exposure per
// unit of notional); Exposures maps asset_class → notional weight (may sum
// past 1 for stacked funds); CurrencyExposure maps a fiat currency (ISO 4217,
// plus "None" for real assets, "Dynamic" for futures books and "Unknown"
// for an unidentified net currency exposure) to a percent
// of capital, and any shortfall below 100 counts as "None". AsOf is the
// source month (YYYY-MM) of the breakdowns, or of the verified fund terms when
// no breakdown applies; empty for a spot or continuous-futures series, which
// nothing on a page can date.
type Asset struct {
	ID       string   `json:"id"`                  // canonical identifier (European ticker or ISIN)
	ISIN     string   `json:"isin"`                // ISIN; may be empty for indices/commodities
	Aliases  []string `json:"aliases"`             // alternative identifiers accepted on input
	Name     string   `json:"name"`                // full asset / share-class name
	UCITS    bool     `json:"ucits"`               // UCITS-regulated fund or ETF
	EURetail bool     `json:"eu_retail,omitempty"` // buyable by an EU/French retail investor: UCITS, or EU-listed with a PRIIPs KID (ETCs, listed closed-end funds); false for US-listed funds without a KID; omitted for non-tradable series (indices, spot, futures)
	Source   string   `json:"source"`              // quote source: "yahoo", "ft", "morningstar", "stooq", "imgp" (issuer NAV), "airfund" (an FCPE's official NAV feed) or "index" (served from the embedded reconstruction, no live symbol)
	Symbol   string   `json:"symbol"`              // Yahoo/Stooq symbol, Morningstar id or airfund share code; empty for ft and index
	Xid      string   `json:"xid"`                 // FT internal id or airfund widget id; empty otherwise
	Currency string   `json:"currency"`            // quote currency (ISO 4217)
	Fees     float64  `json:"fees"`                // published TER, fraction per year (0.0020 = 0.20 %/yr); 0 = unknown
	Since    string   `json:"since,omitempty"`     // inception date (YYYY-MM-DD); bounds real-data coverage before SIM extension

	AssetClass       string             `json:"asset_class"`                 // e.g. "equity", "government-bond", "gold"
	Underlying       string             `json:"underlying"`                  // free-text description of the holdings
	Benchmark        string             `json:"benchmark_index"`             // tracked index, when applicable
	Strategy         string             `json:"strategy"`                    // e.g. "physical-replication", "synthetic-swap"
	Geography        map[string]float64 `json:"geography"`                   // country/region → percent of holdings
	Sectors          map[string]float64 `json:"sectors"`                     // GICS sector → percent of holdings
	Distribution     string             `json:"distribution"`                // "accumulating" or "distributing"
	Leverage         float64            `json:"leverage"`                    // notional exposure multiple (1 = unlevered)
	CurrencyHedged   bool               `json:"currency_hedged,omitempty"`   // share class hedges FX exposure back to HedgedTo
	HedgedTo         string             `json:"hedged_to,omitempty"`         // target currency of the hedge (ISO 4217); empty = unhedged
	Duration         float64            `json:"duration,omitempty"`          // effective duration in years (fixed income); 0 = n/a
	Exposures        map[string]float64 `json:"exposures,omitempty"`         // asset_class → notional weight, for stacked / efficient-core funds
	CurrencyExposure map[string]float64 `json:"currency_exposure,omitempty"` // fiat currency → percent of capital, overriding the geography/hedging derivation (see suggest.CurrencySplit)
	Factors          []string           `json:"factors,omitempty"`           // explicit factor tilts: value, size, momentum, quality, low-vol
	NowcastProxy     string             `json:"nowcast_proxy,omitempty"`     // catalog id whose daily and intraday moves (converted to Currency) stand in for the fund after its last published NAV; for funds priced once a day with a lag (an FCPE)
	NowcastAnchor    string             `json:"nowcast_anchor,omitempty"`    // which print of NowcastProxy the NAV of a day is struck on: "close" (the default, also when empty) or "open"
	Notes            string             `json:"notes"`                       // human-readable notes
	Confidence       string             `json:"confidence"`                  // metadata confidence: "high", "medium", "low"
	Sources          []string           `json:"sources"`                     // provenance URLs
	AsOf             string             `json:"as_of,omitempty"`             // source reference month (YYYY-MM); empty only for spot and continuous futures
}

// UnmarshalJSON decodes one catalog record from assets.json, converting the
// file's percent-per-year "fees" field into a fraction per year on Asset.Fees.
func (a *Asset) UnmarshalJSON(data []byte) error {
	type alias Asset
	var raw alias
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	raw.Fees /= 100
	*a = Asset(raw)
	return nil
}

// MarshalJSON encodes one catalog record in assets.json's format, converting
// Asset.Fees (fraction per year) back to percent per year.
func (a Asset) MarshalJSON() ([]byte, error) {
	type alias Asset
	raw := alias(a)
	raw.Fees *= 100
	return json.Marshal(raw)
}

var bundledCatalog = sync.OnceValue(func() []Asset {
	var assets []Asset
	if err := json.Unmarshal(AssetMeta(), &assets); err != nil {
		panic("datasets: cannot parse the embedded asset catalog: " + err.Error())
	}
	return assets
})

// Catalog returns the embedded asset metadata as the full list of catalog
// assets, the structured, typed view of assets.json for library consumers.
// For the raw bytes (to decode into your own type), use AssetMeta instead.
//
// The underlying JSON is parsed once per process; the returned slice is a
// shallow copy so callers may sort or reslice it, while nested maps and slices
// on each Asset are shared read-only. It panics only if the bundled JSON is
// corrupt, which is impossible at runtime: the file is validated at build time.
func Catalog() []Asset {
	return slices.Clone(bundledCatalog())
}
