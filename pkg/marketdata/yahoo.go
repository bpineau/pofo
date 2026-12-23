package marketdata

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"time"
)

// Yahoo serves the same data from two interchangeable API hosts, rate-limited
// independently: when one returns 429 the other usually still answers.
const (
	yahooHost1 = "https://query1.finance.yahoo.com"
	yahooHost2 = "https://query2.finance.yahoo.com"
)

// yahooGet fetches an absolute Yahoo API path (e.g. "/v8/finance/chart/AAPL?…")
// from base, retrying on the twin query1/query2 host so a per-host rate limit
// does not fail the run. A non-Yahoo base (a test server) is used on its own.
func (c *Client) yahooGet(ctx context.Context, base, path string) ([]byte, error) {
	hosts := []string{base}
	switch base {
	case yahooHost1:
		hosts = append(hosts, yahooHost2)
	case yahooHost2:
		hosts = append(hosts, yahooHost1)
	}
	var body []byte
	var err error
	for _, h := range hosts {
		if body, err = c.get(ctx, h+path); err == nil {
			return body, nil
		}
	}
	return body, err
}

// trailingYahooClose supplies the close of the final daily bar when Yahoo
// leaves its close (or adjclose) array entry null while still publishing the
// session's price elsewhere in the same response. For an adjusted view (!raw),
// a non-null unadjusted close on the final bar is identical to the adjusted
// one (no later corporate action exists to rescale it); failing that,
// meta.regularMarketPrice applies when meta.regularMarketTime falls on the
// exact same venue session day as the trailing bar.
func trailingYahooClose(raw bool, quoteClose, regularPrice *float64, regularTime *int64, day time.Time, tz string) (float64, bool) {
	if !raw && quoteClose != nil && *quoteClose > 0 {
		return *quoteClose, true
	}
	if regularPrice != nil && *regularPrice > 0 && regularTime != nil && sessionDay(*regularTime, tz).Equal(day) {
		return *regularPrice, true
	}
	return 0, false
}

// fetchYahooPreviousClose reads meta.chartPreviousClose from Yahoo's 1-day
// chart endpoint, which carries the closing price of the immediately preceding
// trading session when the main history chart temporarily leaves that
// penultimate bar null right after a market opens. ok is false unless
// meta.regularMarketTime still maps to wantDay (avoiding a race across a
// session boundary) and chartPreviousClose is positive.
func (c *Client) fetchYahooPreviousClose(ctx context.Context, symbol string, wantDay time.Time, tz string) (float64, bool) {
	path := fmt.Sprintf("/v8/finance/chart/%s?interval=1d&range=1d", url.PathEscape(symbol))
	body, err := c.yahooGet(ctx, c.ChartBase, path)
	if err != nil {
		return 0, false
	}
	var resp struct {
		Chart struct {
			Result []struct {
				Meta struct {
					ExchangeTimezoneName string   `json:"exchangeTimezoneName"`
					ChartPreviousClose   *float64 `json:"chartPreviousClose"`
					RegularMarketTime    *int64   `json:"regularMarketTime"`
				} `json:"meta"`
			} `json:"result"`
		} `json:"chart"`
	}
	if err := json.Unmarshal(body, &resp); err != nil || len(resp.Chart.Result) == 0 {
		return 0, false
	}
	m := resp.Chart.Result[0].Meta
	if m.ChartPreviousClose == nil || *m.ChartPreviousClose <= 0 || m.RegularMarketTime == nil {
		return 0, false
	}
	if tz == "" {
		tz = venueTimezone(symbol, m.ExchangeTimezoneName)
	}
	if !sessionDay(*m.RegularMarketTime, tz).Equal(wantDay) {
		return 0, false
	}
	return *m.ChartPreviousClose, true
}

// fetchYahoo downloads daily history from the Yahoo Finance chart API,
// dividend events included. With raw it serves the unadjusted close column
// (split-adjusted but not dividend-adjusted) instead of the default
// adjusted one.
func (c *Client) fetchYahoo(ctx context.Context, symbol string, from time.Time, raw bool) (*Series, error) {
	path := fmt.Sprintf("/v8/finance/chart/%s?period1=%d&period2=%d&interval=1d&includeAdjustedClose=true&events=div,split",
		url.PathEscape(symbol), from.Unix(), time.Now().Add(24*time.Hour).Unix())
	body, err := c.yahooGet(ctx, c.ChartBase, path)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Chart struct {
			Result []struct {
				Meta struct {
					Currency             string   `json:"currency"`
					Symbol               string   `json:"symbol"`
					LongName             string   `json:"longName"`
					ShortName            string   `json:"shortName"`
					ExchangeTimezoneName string   `json:"exchangeTimezoneName"`
					RegularMarketPrice   *float64 `json:"regularMarketPrice"`
					RegularMarketTime    *int64   `json:"regularMarketTime"`
				} `json:"meta"`
				Timestamp []int64 `json:"timestamp"`
				Events    struct {
					Dividends map[string]struct {
						Amount float64 `json:"amount"`
						Date   int64   `json:"date"`
					} `json:"dividends"`
					Splits map[string]struct {
						Date int64 `json:"date"`
					} `json:"splits"`
				} `json:"events"`
				Indicators struct {
					Quote []struct {
						Close []*float64 `json:"close"`
					} `json:"quote"`
					Adjclose []struct {
						Adjclose []*float64 `json:"adjclose"`
					} `json:"adjclose"`
				} `json:"indicators"`
			} `json:"result"`
			Error *struct {
				Code        string `json:"code"`
				Description string `json:"description"`
			} `json:"error"`
		} `json:"chart"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("unreadable yahoo response: %w", err)
	}
	if resp.Chart.Error != nil {
		return nil, markAbsent(fmt.Errorf("yahoo: %s (%s)", resp.Chart.Error.Description, resp.Chart.Error.Code))
	}
	if len(resp.Chart.Result) == 0 {
		return nil, markAbsent(fmt.Errorf("yahoo: empty response for %s", symbol))
	}
	r := resp.Chart.Result[0]

	var rawCloses []*float64
	if len(r.Indicators.Quote) > 0 && len(r.Indicators.Quote[0].Close) == len(r.Timestamp) {
		rawCloses = r.Indicators.Quote[0].Close
	}
	var closes []*float64
	switch {
	case !raw && len(r.Indicators.Adjclose) > 0 && len(r.Indicators.Adjclose[0].Adjclose) == len(r.Timestamp):
		closes = r.Indicators.Adjclose[0].Adjclose
	case rawCloses != nil:
		closes = rawCloses
	default:
		return nil, fmt.Errorf("yahoo: no close series for %s", symbol)
	}

	name := r.Meta.LongName
	if name == "" {
		name = r.Meta.ShortName
	}
	if name == "" {
		name = symbol
	}
	s := &Series{Symbol: symbol, Name: name, Currency: r.Meta.Currency, Source: "yahoo"}
	tz := venueTimezone(symbol, r.Meta.ExchangeTimezoneName)
	_, _, isCross := fxCross(symbol)
	for i, ts := range r.Timestamp {
		day := sessionDay(ts, tz)
		if isCross {
			day = crossSessionDay(ts, r.Meta.ExchangeTimezoneName)
		}
		var closeVal float64
		if cl := closes[i]; cl != nil && *cl > 0 {
			closeVal = *cl
		} else if !isCross && i == len(r.Timestamp)-1 {
			var qc *float64
			if i < len(rawCloses) {
				qc = rawCloses[i]
			}
			v, ok := trailingYahooClose(raw, qc, r.Meta.RegularMarketPrice, r.Meta.RegularMarketTime, day, tz)
			if !ok {
				continue
			}
			closeVal = v
		} else {
			continue
		}
		// Yahoo sometimes repeats the current day; keep the latest value.
		if n := len(s.Points); n > 0 && s.Points[n-1].Date.Equal(day) {
			s.Points[n-1].Close = closeVal
			continue
		}
		s.Points = append(s.Points, Point{Date: day, Close: closeVal})
	}
	// Right after a venue opens, Yahoo appends today's bar while leaving the
	// prior session's penultimate bar entirely null. Two states occur:
	//   - before the first print arrives, both trailing bars are null and
	//     meta.regularMarketTime is still on penDay (regularMarketPrice holds
	//     penDay's close, zero extra requests);
	//   - once trading prints arrive, regularMarketTime advances to lastDay
	//     and range=1d meta.chartPreviousClose holds penDay's close.
	// Both paths skip backfill when a split (or, in adjusted view, an
	// ex-dividend) occurred on lastDay. On a holiday or zero-trade day whose
	// bar is null, this carries forward the prior close, which is acceptable.
	if !isCross && len(r.Timestamp) >= 2 && r.Meta.RegularMarketTime != nil {
		pen := len(r.Timestamp) - 2
		last := len(r.Timestamp) - 1
		if closes[pen] == nil || *closes[pen] <= 0 {
			penDay := sessionDay(r.Timestamp[pen], tz)
			lastDay := sessionDay(r.Timestamp[last], tz)
			hasPen := false
			for _, p := range s.Points {
				if p.Date.Equal(penDay) {
					hasPen = true
					break
				}
			}
			eventOnLast := false
			for _, sp := range r.Events.Splits {
				if sessionDay(sp.Date, tz).Equal(lastDay) {
					eventOnLast = true
					break
				}
			}
			if !raw && !eventOnLast {
				for _, ev := range r.Events.Dividends {
					if ev.Amount > 0 && sessionDay(ev.Date, tz).Equal(lastDay) {
						eventOnLast = true
						break
					}
				}
			}
			if !hasPen && !eventOnLast && penDay.Before(lastDay) {
				rmDay := sessionDay(*r.Meta.RegularMarketTime, tz)
				lastDropped := closes[last] == nil || *closes[last] <= 0
				switch {
				case lastDropped && rmDay.Equal(penDay) && r.Meta.RegularMarketPrice != nil && *r.Meta.RegularMarketPrice > 0:
					s.Points = append(s.Points, Point{Date: penDay, Close: *r.Meta.RegularMarketPrice})
				case rmDay.Equal(lastDay):
					if prevClose, ok := c.fetchYahooPreviousClose(ctx, symbol, lastDay, tz); ok {
						s.Points = append(s.Points, Point{Date: penDay, Close: prevClose})
					}
				}
			}
		}
	}
	sort.Slice(s.Points, func(i, j int) bool { return s.Points[i].Date.Before(s.Points[j].Date) })
	for _, ev := range r.Events.Dividends {
		if ev.Amount <= 0 {
			continue
		}
		s.Dividends = append(s.Dividends, Dividend{Date: sessionDay(ev.Date, tz), Amount: ev.Amount})
	}
	sort.Slice(s.Dividends, func(i, j int) bool { return s.Dividends[i].Date.Before(s.Dividends[j].Date) })
	normalizeUnits(s) // a London line comes back in pence, labelled "GBp"
	return s, nil
}

// fetchYahooOpenFactors downloads symbol's daily OPEN-to-CLOSE factors: one
// point per session whose value is that session's opening print divided by its
// closing print. Multiplying a value that stands on a session's close by its
// factor moves it back to that session's open, and the move survives any
// same-session transformation: the split/dividend adjustment and an exchange
// rate are both one multiplier a day, which the ratio cancels.
//
// A factor is all the nowcast of a fund valued at its proxy's opening price
// needs (Client.openAnchorFactor), so opening prices travel no further than
// this function: Point keeps carrying closes only, and the cache format is
// unchanged since the factors are stored as an ordinary series of their own.
//
// Right after a venue opens, Yahoo can temporarily leave the penultimate
// session's open and close both null; without an opening print no factor can
// be computed for that session, so an open-anchored nowcast falls back to
// close anchoring until Yahoo restores the bar.
func (c *Client) fetchYahooOpenFactors(ctx context.Context, symbol string, from time.Time) (*Series, error) {
	path := fmt.Sprintf("/v8/finance/chart/%s?period1=%d&period2=%d&interval=1d",
		url.PathEscape(symbol), from.Unix(), time.Now().Add(24*time.Hour).Unix())
	body, err := c.yahooGet(ctx, c.ChartBase, path)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Chart struct {
			Result []struct {
				Meta struct {
					Currency             string   `json:"currency"`
					Symbol               string   `json:"symbol"`
					ExchangeTimezoneName string   `json:"exchangeTimezoneName"`
					RegularMarketPrice   *float64 `json:"regularMarketPrice"`
					RegularMarketTime    *int64   `json:"regularMarketTime"`
				} `json:"meta"`
				Timestamp  []int64 `json:"timestamp"`
				Indicators struct {
					Quote []struct {
						Open  []*float64 `json:"open"`
						Close []*float64 `json:"close"`
					} `json:"quote"`
				} `json:"indicators"`
			} `json:"result"`
			Error *struct {
				Description string `json:"description"`
			} `json:"error"`
		} `json:"chart"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("unreadable yahoo response: %w", err)
	}
	if resp.Chart.Error != nil {
		return nil, markAbsent(fmt.Errorf("yahoo: %s", resp.Chart.Error.Description))
	}
	if len(resp.Chart.Result) == 0 {
		return nil, markAbsent(fmt.Errorf("yahoo: empty response for %s", symbol))
	}
	r := resp.Chart.Result[0]
	if len(r.Indicators.Quote) == 0 || len(r.Indicators.Quote[0].Open) != len(r.Timestamp) ||
		len(r.Indicators.Quote[0].Close) != len(r.Timestamp) {
		return nil, fmt.Errorf("yahoo: no open column for %s", symbol)
	}
	opens, closes := r.Indicators.Quote[0].Open, r.Indicators.Quote[0].Close
	// A ratio of two prices of the same session carries no currency, and must
	// carry none: a series labelled with a venue sub-unit ("GBp") is rescaled by
	// a hundredth on its way in (units.go), which would destroy a factor.
	s := &Series{Symbol: symbol, Name: symbol + " open-to-close factor", Source: "yahoo"}
	tz := venueTimezone(symbol, r.Meta.ExchangeTimezoneName)
	_, _, isCross := fxCross(symbol)
	for i, ts := range r.Timestamp {
		if opens[i] == nil || *opens[i] <= 0 {
			continue
		}
		day := sessionDay(ts, tz)
		var closeVal float64
		if closes[i] != nil && *closes[i] > 0 {
			closeVal = *closes[i]
		} else if !isCross && i == len(r.Timestamp)-1 {
			v, ok := trailingYahooClose(true, nil, r.Meta.RegularMarketPrice, r.Meta.RegularMarketTime, day, tz)
			if !ok {
				continue
			}
			closeVal = v
		} else {
			continue
		}
		factor := *opens[i] / closeVal
		// Yahoo sometimes repeats the current day; keep the latest value.
		if n := len(s.Points); n > 0 && s.Points[n-1].Date.Equal(day) {
			s.Points[n-1].Close = factor
			continue
		}
		s.Points = append(s.Points, Point{Date: day, Close: factor})
	}
	sort.Slice(s.Points, func(i, j int) bool { return s.Points[i].Date.Before(s.Points[j].Date) })
	return s, nil
}

// fetchYahooIntraday downloads the current day's 5-minute price path from the
// Yahoo Finance chart API. It returns ErrNotCovered when Yahoo serves no
// intraday result for the symbol.
func (c *Client) fetchYahooIntraday(ctx context.Context, symbol string) (*IntradaySeries, error) {
	path := fmt.Sprintf("/v8/finance/chart/%s?interval=5m&range=1d", url.PathEscape(symbol))
	body, err := c.yahooGet(ctx, c.ChartBase, path)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Chart struct {
			Result []struct {
				Meta struct {
					Currency             string `json:"currency"`
					ExchangeTimezoneName string `json:"exchangeTimezoneName"`
					LongName             string `json:"longName"`
					ShortName            string `json:"shortName"`
				} `json:"meta"`
				Timestamp  []int64 `json:"timestamp"`
				Indicators struct {
					Quote []struct {
						Close []*float64 `json:"close"`
					} `json:"quote"`
				} `json:"indicators"`
			} `json:"result"`
			Error *struct {
				Description string `json:"description"`
			} `json:"error"`
		} `json:"chart"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("unreadable yahoo intraday response: %w", err)
	}
	if resp.Chart.Error != nil {
		return nil, fmt.Errorf("yahoo intraday: %s", resp.Chart.Error.Description)
	}
	if len(resp.Chart.Result) == 0 {
		return nil, fmt.Errorf("%s: %w", symbol, ErrNotCovered)
	}
	r := resp.Chart.Result[0]
	loc, err := time.LoadLocation(r.Meta.ExchangeTimezoneName)
	if err != nil {
		loc = time.UTC
	}
	name := r.Meta.LongName
	if name == "" {
		name = r.Meta.ShortName
	}
	s := &IntradaySeries{Symbol: symbol, Name: name, Currency: r.Meta.Currency, Source: "yahoo"}
	var closes []*float64
	if len(r.Indicators.Quote) > 0 {
		closes = r.Indicators.Quote[0].Close
	}
	for i, ts := range r.Timestamp {
		if i >= len(closes) || closes[i] == nil || *closes[i] <= 0 {
			continue
		}
		s.Points = append(s.Points, IntradayPoint{Time: time.Unix(ts, 0).In(loc), Close: *closes[i]})
	}
	normalizeIntradayUnits(s)
	return s, nil
}

// fetchYahooSpot reads the live regular-market price from the Yahoo chart meta.
// It returns ErrNotCovered when Yahoo serves no usable price for the symbol, so
// Latest can fall back to the last daily close.
func (c *Client) fetchYahooSpot(ctx context.Context, symbol string) (*Quote, error) {
	path := fmt.Sprintf("/v8/finance/chart/%s?interval=1d&range=1d", url.PathEscape(symbol))
	body, err := c.yahooGet(ctx, c.ChartBase, path)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Chart struct {
			Result []struct {
				Meta struct {
					Currency             string   `json:"currency"`
					ExchangeTimezoneName string   `json:"exchangeTimezoneName"`
					RegularMarketPrice   *float64 `json:"regularMarketPrice"`
					RegularMarketTime    *int64   `json:"regularMarketTime"`
				} `json:"meta"`
			} `json:"result"`
			Error *struct {
				Description string `json:"description"`
			} `json:"error"`
		} `json:"chart"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("unreadable yahoo spot response: %w", err)
	}
	if resp.Chart.Error != nil {
		return nil, fmt.Errorf("yahoo spot: %s", resp.Chart.Error.Description)
	}
	if len(resp.Chart.Result) == 0 {
		return nil, fmt.Errorf("%s: %w", symbol, ErrNotCovered)
	}
	m := resp.Chart.Result[0].Meta
	// No price, or a price with no timestamp: not a usable spot. Dating it at
	// the Unix epoch would splice a 1970 point into the caller's series.
	if m.RegularMarketPrice == nil || *m.RegularMarketPrice <= 0 || m.RegularMarketTime == nil {
		return nil, fmt.Errorf("%s: %w", symbol, ErrNotCovered)
	}
	loc, err := time.LoadLocation(m.ExchangeTimezoneName)
	if err != nil {
		loc = time.UTC
	}
	q := &Quote{
		Price:    *m.RegularMarketPrice,
		Time:     time.Unix(*m.RegularMarketTime, 0).In(loc),
		Currency: m.Currency,
		Symbol:   symbol,
		Source:   "yahoo",
		Live:     true,
		Session:  sessionRegular,
	}
	normalizeQuoteUnits(q)
	return q, nil
}

// fetchYahooSpotExtended reads one symbol's freshest print, extended hours
// included, through the v7 quote API - the only Yahoo endpoint that carries
// the preMarketPrice/postMarketPrice fields, the chart meta this file's spot
// path reads having none. ok is false when the call fails or the symbol is
// absent from the answer, so Latest can fall back to the regular-session spot.
func (c *Client) fetchYahooSpotExtended(ctx context.Context, symbol string) (*Quote, bool) {
	q, ok := c.fetchYahooQuoteBatch(ctx, []string{symbol}, true)[symbol]
	if !ok {
		return nil, false
	}
	return &q, true
}

// searchQuote is one candidate instrument returned by the Yahoo search API.
type searchQuote struct {
	Symbol    string
	Name      string
	QuoteType string
}

// search queries the Yahoo Finance search API and returns every candidate
// symbol matching the query (typically an ISIN).
func (c *Client) search(ctx context.Context, query string) ([]searchQuote, error) {
	path := fmt.Sprintf("/v1/finance/search?q=%s&quotesCount=10&newsCount=0&listsCount=0",
		url.QueryEscape(query))
	body, err := c.yahooGet(ctx, c.SearchBase, path)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Quotes []struct {
			Symbol    string `json:"symbol"`
			ShortName string `json:"shortname"`
			LongName  string `json:"longname"`
			QuoteType string `json:"quoteType"`
		} `json:"quotes"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("unreadable search response: %w", err)
	}
	var out []searchQuote
	for _, q := range resp.Quotes {
		if q.Symbol == "" {
			continue
		}
		name := q.LongName
		if name == "" {
			name = q.ShortName
		}
		out = append(out, searchQuote{Symbol: q.Symbol, Name: name, QuoteType: q.QuoteType})
	}
	if len(out) == 0 {
		return nil, markAbsent(fmt.Errorf("no results for %q", query))
	}
	return out, nil
}
