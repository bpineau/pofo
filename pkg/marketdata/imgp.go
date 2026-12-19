package marketdata

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// fetchIMGP reads the unrebased share-class NAV in the issuer's fund chart.
// The exchange listing can carry the last trade forward for weeks or trade at
// wide premiums to NAV on thin volume.
func (c *Client) fetchIMGP(ctx context.Context, id string, res resolution, from time.Time) (*Series, error) {
	isin := id
	if !IsISIN(isin) {
		if e, ok := catalogByID()[id]; ok && IsISIN(e.ISIN) {
			isin = e.ISIN
		}
	}
	body, err := c.get(ctx, c.IMGPBase+"/fund/"+isin+"/")
	if err != nil {
		return nil, err
	}
	read := func(variable string, dest any) error {
		_, tail, ok := bytes.Cut(body, []byte("const "+variable+" = "))
		if !ok {
			return fmt.Errorf("iMGP %s: missing %s", id, variable)
		}
		if err := json.NewDecoder(bytes.NewReader(tail)).Decode(dest); err != nil {
			return fmt.Errorf("iMGP %s: %s: %w", id, variable, err)
		}
		return nil
	}
	var fund struct {
		ISIN, Currency string
		Inception      string `json:"share_class_inception"`
	}
	if err := read("fund", &fund); err != nil {
		return nil, err
	}
	if fund.ISIN != isin || fund.Currency == "" || fund.Currency != res.Currency {
		return nil, fmt.Errorf("iMGP %s: unexpected share class %q (%q)", id, fund.ISIN, fund.Currency)
	}
	inception, err := time.Parse(time.DateOnly, fund.Inception)
	if err != nil {
		return nil, fmt.Errorf("iMGP %s: invalid inception %q", id, fund.Inception)
	}
	var navs []struct {
		Date  string  `json:"value_date"`
		Close float64 `json:"share_class_value,string"`
	}
	if err := read("fund_line_chart", &navs); err != nil {
		return nil, err
	}
	s := &Series{Symbol: id, Name: res.Name, Source: "imgp", Currency: fund.Currency}
	for _, row := range navs {
		d, err := time.Parse(time.DateTime, row.Date)
		if err != nil {
			return nil, fmt.Errorf("iMGP %s: invalid NAV on %q", id, row.Date)
		}
		d = dayUTC(d)
		if d.Before(inception) || d.Before(from) {
			continue
		}
		if row.Close <= 0 {
			return nil, fmt.Errorf("iMGP %s: non-positive NAV on %s", id, row.Date)
		}
		if len(s.Points) > 0 && !d.After(s.Last().Date) {
			return nil, fmt.Errorf("iMGP %s: unordered NAV on %s", id, row.Date)
		}
		s.Points = append(s.Points, Point{Date: d, Close: row.Close})
	}
	return s, nil
}
