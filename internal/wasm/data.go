package wasm

import (
	"encoding/json"
	"fmt"
	"option-info/internal/types"
	"strconv"
	"strings"
	"time"
)

// DataFetcher handles browser-based data fetching
type DataFetcher struct {
	cache *types.Cache[string]
}

// NewDataFetcher creates a new data fetcher with cache
func NewDataFetcher() *DataFetcher {
	return &DataFetcher{
		cache: &types.Cache[string]{Duration: 30 * time.Second},
	}
}

// FetchOptionsData fetches options data from CBOE CDN
func (df *DataFetcher) FetchOptionsData() ([]types.OptionData, error) {
	// Check cache first
	if df.cache.Data != "" && !df.cache.IsExpired() {
		return df.parseOptionsData(df.cache.Data)
	}

	url := "https://cdn.cboe.com/api/global/delayed_quotes/options/_XSP.json"
	body, err := Fetch(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch options data: %w", err)
	}

	// Update cache
	df.cache.Set(body, 30*time.Second)

	return df.parseOptionsData(body)
}

// parseOptionsData parses CBOE JSON response
func (df *DataFetcher) parseOptionsData(body string) ([]types.OptionData, error) {
	var response struct {
		Timestamp string `json:"timestamp"`
		Data      struct {
			Options []struct {
				Option         string  `json:"option"`
				Volume         float64 `json:"volume"`
				OpenInterest   float64 `json:"open_interest"`
				LastTradePrice float64 `json:"last_trade_price"`
				Bid            float64 `json:"bid"`
				Ask            float64 `json:"ask"`
				IV             float64 `json:"iv"`
			} `json:"options"`
		} `json:"data"`
	}

	if err := json.Unmarshal([]byte(body), &response); err != nil {
		return nil, fmt.Errorf("failed to parse options JSON: %w", err)
	}

	var options []types.OptionData
	for _, opt := range response.Data.Options {
		if len(opt.Option) < 18 {
			continue
		}

		parsed, err := df.parseOptionSymbol(opt.Option)
		if err != nil {
			continue
		}

		options = append(options, types.OptionData{
			Strike:         parsed.Strike,
			Type:           parsed.Type,
			Volume:         opt.Volume,
			OpenInterest:   opt.OpenInterest,
			LastTradePrice: opt.LastTradePrice,
			Bid:            opt.Bid,
			Ask:            opt.Ask,
			IV:             opt.IV,
			Expiry:         parsed.Expiry,
		})
	}

	return options, nil
}

// ParsedOption represents a parsed option symbol
type ParsedOption struct {
	Strike float64
	Type   string
	Expiry string
}

// parseOptionSymbol parses XSP option symbol (e.g., XSP251205C00400000)
func (df *DataFetcher) parseOptionSymbol(symbol string) (ParsedOption, error) {
	if len(symbol) < 18 {
		return ParsedOption{}, fmt.Errorf("invalid option symbol length")
	}

	// Extract date (YYMMDD)
	dateStr := symbol[3:9]
	if _, err := strconv.Atoi(dateStr); err != nil {
		return ParsedOption{}, fmt.Errorf("invalid date format")
	}

	// Convert to YYYY-MM-DD
	longDate := "20" + dateStr[0:2] + "-" + dateStr[2:4] + "-" + dateStr[4:6]

	// Extract type (C/P)
	if len(symbol) < 10 {
		return ParsedOption{}, fmt.Errorf("invalid option symbol")
	}
	typeChar := string(symbol[9])
	if typeChar != "C" && typeChar != "P" {
		return ParsedOption{}, fmt.Errorf("invalid option type: %s", typeChar)
	}

	// Extract strike (divided by 1000)
	strikeStr := symbol[10:]
	strike, err := strconv.ParseFloat(strikeStr, 64)
	if err != nil {
		return ParsedOption{}, fmt.Errorf("invalid strike price: %s", strikeStr)
	}
	strike /= 1000.0

	return ParsedOption{
		Strike: strike,
		Type:   typeChar,
		Expiry: longDate,
	}, nil
}

// GetExpiries extracts unique expiry dates from options
func (df *DataFetcher) GetExpiries(options []types.OptionData) []string {
	expiryMap := make(map[string]bool)
	for _, opt := range options {
		expiryMap[opt.Expiry] = true
	}

	var expiries []string
	for date := range expiryMap {
		expiries = append(expiries, date)
	}

	// Sort expiries
	for i := 0; i < len(expiries); i++ {
		for j := i + 1; j < len(expiries); j++ {
			if expiries[i] > expiries[j] {
				expiries[i], expiries[j] = expiries[j], expiries[i]
			}
		}
	}

	return expiries
}

// FetchMarketDataFromYahoo fetches market data from Yahoo Finance API
func (df *DataFetcher) FetchMarketDataFromYahoo() (*types.MarketData, error) {
	url := "https://query1.finance.yahoo.com/v8/finance/chart/%5EXSP?interval=1d&range=5d"
	body, err := Fetch(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch market data: %w", err)
	}

	var response struct {
		Chart struct {
			Result []struct {
				Meta struct {
					RegularMarketPrice float64 `json:"regularMarketPrice"`
					PreviousClose      float64 `json:"previousClose"`
				} `json:"meta"`
				Timestamp  []int64 `json:"timestamp"`
				Indicators struct {
					Quote []struct {
						Close  []float64 `json:"close"`
						Open   []float64 `json:"open"`
						High   []float64 `json:"high"`
						Low    []float64 `json:"low"`
						Volume []float64 `json:"volume"`
					} `json:"quote"`
				} `json:"indicators"`
			} `json:"result"`
		} `json:"chart"`
	}

	if err := json.Unmarshal([]byte(body), &response); err != nil {
		return nil, fmt.Errorf("failed to parse market data JSON: %w", err)
	}

	if len(response.Chart.Result) == 0 {
		return nil, fmt.Errorf("no data in market response")
	}

	result := response.Chart.Result[0]
	price := result.Meta.RegularMarketPrice
	prevClose := result.Meta.PreviousClose

	// Get high and low from today's data
	high := price
	low := price
	if len(result.Indicators.Quote) > 0 && len(result.Indicators.Quote[0].High) > 0 {
		quotes := result.Indicators.Quote[0]
		lastIdx := len(quotes.High) - 1
		if quotes.High[lastIdx] > 0 {
			high = quotes.High[lastIdx]
		}
		if quotes.Low[lastIdx] > 0 {
			low = quotes.Low[lastIdx]
		}
	}

	return &types.MarketData{
		Price:     price,
		High:      high,
		Low:       low,
		PrevClose: prevClose,
	}, nil
}

// FetchVIXData fetches VIX data and history
func (df *DataFetcher) FetchVIXData() (*types.MarketData, []types.HistoricalData, error) {
	url := "https://query1.finance.yahoo.com/v8/finance/chart/%5EVIX?interval=1d&range=3mo"
	body, err := Fetch(url)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to fetch VIX data: %w", err)
	}

	var response struct {
		Chart struct {
			Result []struct {
				Meta struct {
					RegularMarketPrice float64 `json:"regularMarketPrice"`
				} `json:"meta"`
				Timestamp  []int64 `json:"timestamp"`
				Indicators struct {
					Quote []struct {
						Close []float64 `json:"close"`
					} `json:"quote"`
				} `json:"indicators"`
			} `json:"result"`
		} `json:"chart"`
	}

	if err := json.Unmarshal([]byte(body), &response); err != nil {
		return nil, nil, fmt.Errorf("failed to parse VIX JSON: %w", err)
	}

	if len(response.Chart.Result) == 0 {
		return nil, nil, fmt.Errorf("no data in VIX response")
	}

	result := response.Chart.Result[0]
	price := result.Meta.RegularMarketPrice

	// Build historical data
	var history []types.HistoricalData
	if len(result.Indicators.Quote) > 0 {
		quotes := result.Indicators.Quote[0]
		for i, ts := range result.Timestamp {
			if i < len(quotes.Close) && quotes.Close[i] > 0 {
				date := time.Unix(ts, 0).Format("2006-01-02")
				history = append(history, types.HistoricalData{
					Date:  date,
					Close: quotes.Close[i],
				})
			}
		}
	}

	return &types.MarketData{Price: price}, history, nil
}

// FetchHistoricalData fetches historical price data
func (df *DataFetcher) FetchHistoricalData() ([]types.HistoricalData, error) {
	url := "https://query1.finance.yahoo.com/v8/finance/chart/%5EXSP?interval=1d&range=3mo"
	body, err := Fetch(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch historical data: %w", err)
	}

	var response struct {
		Chart struct {
			Result []struct {
				Timestamp  []int64 `json:"timestamp"`
				Indicators struct {
					Quote []struct {
						Close []float64 `json:"close"`
					} `json:"quote"`
				} `json:"indicators"`
			} `json:"result"`
		} `json:"chart"`
	}

	if err := json.Unmarshal([]byte(body), &response); err != nil {
		return nil, fmt.Errorf("failed to parse historical data JSON: %w", err)
	}

	if len(response.Chart.Result) == 0 {
		return nil, fmt.Errorf("no data in historical response")
	}

	result := response.Chart.Result[0]
	var history []types.HistoricalData
	if len(result.Indicators.Quote) > 0 {
		quotes := result.Indicators.Quote[0]
		for i, ts := range result.Timestamp {
			if i < len(quotes.Close) && quotes.Close[i] > 0 {
				date := time.Unix(ts, 0).Format("2006-01-02")
				history = append(history, types.HistoricalData{
					Date:  date,
					Close: quotes.Close[i],
				})
			}
		}
	}

	// Sort by date
	for i := 0; i < len(history); i++ {
		for j := i + 1; j < len(history); j++ {
			if history[i].Date > history[j].Date {
				history[i], history[j] = history[j], history[i]
			}
		}
	}

	return history, nil
}

// FetchDIXData fetches dark pool indicators from SqueezeMetrics
func (df *DataFetcher) FetchDIXData() (types.DIXResult, error) {
	url := "https://squeezemetrics.com/monitor/static/DIX.csv"
	body, err := Fetch(url)
	if err != nil {
		return types.DIXResult{}, fmt.Errorf("failed to fetch DIX data: %w", err)
	}

	lines := regexp.MustCompile(`\r?\n`).Split(body, -1)

	var lastLine string
	for i := len(lines) - 1; i >= 0; i-- {
		if len(lines[i]) > 10 {
			lastLine = lines[i]
			break
		}
	}

	if lastLine == "" {
		return types.DIXResult{}, fmt.Errorf("no valid CSV data")
	}

	parts := strings.Split(lastLine, ",")
	if len(parts) < 4 {
		return types.DIXResult{}, fmt.Errorf("invalid CSV format")
	}

	dix, _ := strconv.ParseFloat(parts[2], 64)
	gex, _ := strconv.ParseFloat(parts[3], 64)

	return types.DIXResult{
		Date: parts[0],
		DIX:  dix,
		GEX:  gex,
	}, nil
}