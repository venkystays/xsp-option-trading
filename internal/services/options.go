package services

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"time"
)

// Package-level compiled regex patterns to avoid recompilation on each request
var (
	priceRegex     = regexp.MustCompile(`class="YMlKec fxKbKc">([^<]+)</div>`)
	highRegex      = regexp.MustCompile(`data-source="([^"]+)">\s*High\s*</div>\s*<div[^>]*class="P6K39c">([^<]+)</div>`)
	lowRegex       = regexp.MustCompile(`data-source="([^"]+)">\s*Low\s*</div>\s*<div[^>]*class="P6K39c">([^<]+)</div>`)
	prevCloseRegex = regexp.MustCompile(`data-source="([^"]+)">\s*Previous close\s*</div>\s*<div[^>]*class="P6K39c">([^<]+)</div>`)
)

// CboeJSON structure
type CboeJSON struct {
	Timestamp string `json:"timestamp"`
	Data      struct {
		Options []struct {
			Option         string  `json:"option"` // e.g., XSP251205C00400000
			Volume         float64 `json:"volume"`
			OpenInterest   float64 `json:"open_interest"`
			LastTradePrice float64 `json:"last_trade_price"`
			Bid            float64 `json:"bid"`
			Ask            float64 `json:"ask"`
			IV             float64 `json:"iv"`
		} `json:"options"`
	} `json:"data"`
}

type PCRResult struct {
	Date    string
	PCR     float64
	CallVol float64
	PutVol  float64
}

type HistoricalData struct {
	Date  string
	Close float64
}

type MarketData struct {
	Price     float64
	High      float64
	Low       float64
	PrevClose float64
}

type Level struct {
	Name        string
	Price       float64
	Type        string // "Resistance", "Support", "Neutral"
	Description string
	Badge       string
	BadgeColor  string // "green", "red", "gray"
}

// FetchOptionsData fetches the JSON from CBOE CDN
func FetchOptionsData() (*CboeJSON, error) {
	url := "https://cdn.cboe.com/api/global/delayed_quotes/options/_XSP.json"
	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("status code: %d", resp.StatusCode)
	}

	var data CboeJSON
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	return &data, nil
}

// FetchMarketData scrapes the current XSP index price, high, low, and prev close from Google Finance.
func FetchMarketData() (*MarketData, error) {
	url := "https://www.google.com/finance/quote/XSP:INDEXCBOE"
	client := &http.Client{Timeout: 5 * time.Second}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	bodyStr := string(body)

	// Regex to find price in <div class="YMlKec fxKbKc">687.04</div>
	rePrice := regexp.MustCompile(`class="YMlKec fxKbKc">([^<]+)</div>`)
	matchesPrice := rePrice.FindStringSubmatch(bodyStr)
	if len(matchesPrice) < 2 {
		return nil, fmt.Errorf("price not found")
	}
	price, err := parsePrice(matchesPrice[1])
	if err != nil {
		return nil, err
	}

	// Regex for Prev Close and Day Range (High/Low)
	// They are usually in <div class="P6K39c">...</div>
	// The order is usually Prev Close, Day Range, Year Range...
	// We'll find all matches and try to parse.
	reP6 := regexp.MustCompile(`class="P6K39c">([^<]+)</div>`)
	matchesP6 := reP6.FindAllStringSubmatch(bodyStr, -1)

	var prevClose, high, low float64

	// Heuristic: Prev Close is a single number. Day Range is "Low - High".
	for _, m := range matchesP6 {
		val := m[1]
		// Check for range "685.83 - 689.58"
		if regexp.MustCompile(`[0-9,.]+\s-\s[0-9,.]+`).MatchString(val) {
			parts := regexp.MustCompile(`\s-\s`).Split(val, 2)
			if len(parts) == 2 {
				l, err1 := parsePrice(parts[0])
				h, err2 := parsePrice(parts[1])
				if err1 == nil && err2 == nil {
					low = l
					high = h
				}
			}
		} else {
			// Single number, likely Prev Close (if we haven't found it yet and it's close to price)
			v, err := parsePrice(val)
			if err == nil && prevClose == 0 {
				// Simple check to ensure it's not some other metric like Volume (which would be huge or int)
				// XSP is around 600-700.
				if v > 100 && v < 10000 {
					prevClose = v
				}
			}
		}
	}

	// Fallback if scraping fails (use current price)
	if high == 0 {
		high = price
	}
	if low == 0 {
		low = price
	}
	if prevClose == 0 {
		prevClose = price
	}

	return &MarketData{
		Price:     price,
		High:      high,
		Low:       low,
		PrevClose: prevClose,
	}, nil
}

// FetchVIXData scrapes the current VIX price from Google Finance.
func FetchVIXData() (*MarketData, error) {
	url := "https://www.google.com/finance/quote/VIX:INDEXCBOE"
	client := &http.Client{Timeout: 5 * time.Second}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	bodyStr := string(body)

	// Regex to find price in <div class="YMlKec fxKbKc">15.42</div>
	rePrice := regexp.MustCompile(`class="YMlKec fxKbKc">([^<]+)</div>`)
	matchesPrice := rePrice.FindStringSubmatch(bodyStr)
	if len(matchesPrice) < 2 {
		return nil, fmt.Errorf("price not found")
	}
	price, err := parsePrice(matchesPrice[1])
	if err != nil {
		return nil, err
	}

	// For VIX, we might not need High/Low/PrevClose strictly, but populating them doesn't hurt if we want to expand later.
	// For now, just returning Price is sufficient for the requested feature.
	return &MarketData{
		Price: price,
	}, nil
}

func parsePrice(s string) (float64, error) {
	// Remove commas, currency symbols
	s = regexp.MustCompile(`[$,]`).ReplaceAllString(s, "")
	return strconv.ParseFloat(s, 64)
}

// CalculateLevels computes Expected Move, SD Ranges, and Pivot Points
func CalculateLevels(market *MarketData, options *CboeJSON, expiry string) ([]Level, error) {
	var levels []Level

	// 1. Pivot Points (Standard)
	// P = (H + L + C) / 3
	// R1 = 2*P - L
	// S1 = 2*P - H
	// R2 = P + (H - L)
	// S2 = P - (H - L)
	// R3 = H + 2*(P - L)
	// S3 = L - 2*(H - P)

	// Using Prev Close as "Close" for today's pivots? Or Current Price?
	// User said "Today's High, Low, and Current Price". So C = Current Price.
	p := (market.High + market.Low + market.Price) / 3
	r1 := 2*p - market.Low
	s1 := 2*p - market.High
	r2 := p + (market.High - market.Low)
	s2 := p - (market.High - market.Low)
	r3 := market.High + 2*(p-market.Low)
	s3 := market.Low - 2*(market.High-p)

	levels = append(levels, Level{Name: "Pivot (P)", Price: p, Type: "Neutral", Description: "Average of previous High, Low, and Close. Key test point."})
	levels = append(levels, Level{Name: "Resistance 1 (R1)", Price: r1, Type: "Resistance", Description: "First resistance level above Pivot."})
	levels = append(levels, Level{Name: "Support 1 (S1)", Price: s1, Type: "Support", Description: "First support level below Pivot."})
	levels = append(levels, Level{Name: "Resistance 2 (R2)", Price: r2, Type: "Resistance", Description: "Second resistance level."})
	levels = append(levels, Level{Name: "Support 2 (S2)", Price: s2, Type: "Support", Description: "Second support level."})
	levels = append(levels, Level{Name: "Resistance 3 (R3)", Price: r3, Type: "Resistance", Description: "Third resistance level (Strong)."})
	levels = append(levels, Level{Name: "Support 3 (S3)", Price: s3, Type: "Support", Description: "Third support level (Strong)."})

	// 2. Expected Move (ATM Straddle)
	// Find ATM Strike
	var atmCall, atmPut float64
	minDiff := 1000000.0

	// Need to find the strike closest to market.Price in the selected expiry
	// Parse options again...
	// This is inefficient, but okay for now.

	// Filter options for expiry
	// XSP (0-2) + YYMMDD (3-8)
	// Expiry format: YYYY-MM-DD -> YYMMDD
	if len(expiry) == 10 {
		shortExpiry := expiry[2:4] + expiry[5:7] + expiry[8:10]

		for _, opt := range options.Data.Options {
			if len(opt.Option) < 18 {
				continue
			}
			if opt.Option[3:9] != shortExpiry {
				continue
			}

			strikeStr := opt.Option[10:]
			strike, err := strconv.ParseFloat(strikeStr, 64)
			if err != nil {
				continue
			}
			strike /= 1000.0

			diff := strike - market.Price
			if diff < 0 {
				diff = -diff
			}

			if diff < minDiff {
				minDiff = diff
				// Reset found prices
				atmCall = 0
				atmPut = 0
			}

			if diff == minDiff {
				// Mid price
				mid := (opt.Bid + opt.Ask) / 2
				if opt.Option[9] == 'C' {
					atmCall = mid
				} else if opt.Option[9] == 'P' {
					atmPut = mid
				}
			}
		}
	}

	expectedMove := atmCall + atmPut

	// 3. SD Ranges
	// 1SD = Price +/- EM
	// 2SD = Price +/- 2*EM

	sd1High := market.Price + expectedMove
	sd1Low := market.Price - expectedMove
	sd2High := market.Price + 2*expectedMove
	sd2Low := market.Price - 2*expectedMove

	levels = append(levels, Level{Name: "Expected Move High (1SD)", Price: sd1High, Type: "Resistance", Description: "Top of expected move (68% prob)."})
	levels = append(levels, Level{Name: "Expected Move Low (1SD)", Price: sd1Low, Type: "Support", Description: "Bottom of expected move (68% prob)."})
	levels = append(levels, Level{Name: "2SD High", Price: sd2High, Type: "Resistance", Description: "Top of 2 Standard Deviations (95% prob)."})
	levels = append(levels, Level{Name: "2SD Low", Price: sd2Low, Type: "Support", Description: "Bottom of 2 Standard Deviations (95% prob)."})
	levels = append(levels, Level{Name: "Current Price", Price: market.Price, Type: "Neutral", Description: "Real-time market price of XSP."})

	// 4. Max Pain
	maxPain, err := CalculateMaxPain(options, expiry)
	if err == nil {
		levels = append(levels, Level{Name: "Max Pain", Price: maxPain, Type: "Neutral", Description: "Strike with most worthless options. Price magnet."})
	}

	// 5. Gamma Flip
	gammaFlip, err := CalculateGammaFlip(options, market, expiry)
	if err == nil {
		levels = append(levels, Level{
			Name:        "Gamma Flip",
			Price:       gammaFlip,
			Type:        "Neutral",
			Description: "Level where dealers flip from Long to Short Gamma.",
		})
	}

	// 6. Call/Put Walls
	callWall, putWall, err := CalculateWalls(options, expiry)
	if err == nil {
		levels = append(levels, Level{Name: "Call Wall", Price: callWall, Type: "Resistance", Description: "Highest Call Open Interest. Major Resistance."})
		levels = append(levels, Level{Name: "Put Wall", Price: putWall, Type: "Support", Description: "Highest Put Open Interest. Major Support."})
	}

	// 7. Dark Pool Level (SPY Proxy)
	dpLevel, err := FetchSPYDarkPoolLevel(market.Price)
	if err == nil {
		levelType := "Neutral"
		badgeColor := "blue"
		if dpLevel.Price < market.Price {
			levelType = "Support"
			badgeColor = "green"
		} else if dpLevel.Price > market.Price {
			levelType = "Resistance"
			badgeColor = "red"
		}

		name := fmt.Sprintf("Dark Pool Print (%s)", dpLevel.Direction)
		levels = append(levels, Level{
			Name:        name,
			Price:       dpLevel.Price,
			Type:        levelType,
			Description: dpLevel.Description,
			Badge:       "DARK POOL",
			BadgeColor:  badgeColor,
		})
	} else {
		// Log error but don't fail entire request
		log.Printf("Failed to fetch Dark Pool Level: %v", err)
	}

	// Filter levels:
	// 1. Must be within 2SD range (Price >= sd2Low && Price <= sd2High)
	// 2. Must be OUTSIDE 1SD range (Price <= sd1Low || Price >= sd1High)
	// effectively: [sd2Low, sd1Low] OR [sd1High, sd2High]
	// EXCEPTION: Always include "Current Price", "Max Pain", "Gamma Flip", "Call Wall", "Put Wall", "Dark Pool Print"

	pinnedLevels := map[string]bool{
		"Current Price": true,
		"Max Pain":      true,
		"Gamma Flip":    true,
		"Call Wall":     true,
		"Put Wall":      true,
	}

	var filteredLevels []Level
	for _, l := range levels {
		// Check if pinned (starts with Dark Pool Print to handle dynamic direction)
		isPinned := pinnedLevels[l.Name]
		if !isPinned && len(l.Name) >= 9 && l.Name[:9] == "Dark Pool" {
			isPinned = true
		}

		if isPinned {
			filteredLevels = append(filteredLevels, l)
			continue
		}

		in2SD := l.Price >= sd2Low && l.Price <= sd2High
		outside1SD := l.Price <= sd1Low || l.Price >= sd1High

		if in2SD && outside1SD {
			filteredLevels = append(filteredLevels, l)
		}
	}

	// Sort by Price Descending
	sort.Slice(filteredLevels, func(i, j int) bool {
		return filteredLevels[i].Price > filteredLevels[j].Price
	})

	return filteredLevels, nil
}

// FetchExpiries extracts available expiration dates from the provided data.
func FetchExpiries(data *CboeJSON) ([]string, error) {
	expiryMap := make(map[string]bool)
	for _, opt := range data.Data.Options {
		if len(opt.Option) < 18 {
			continue
		}
		// XSP (0-2) + YYMMDD (3-8)
		dateStr := opt.Option[3:9]
		// Validate it's digits
		if _, err := strconv.Atoi(dateStr); err != nil {
			continue
		}

		longDate := "20" + dateStr[0:2] + "-" + dateStr[2:4] + "-" + dateStr[4:6]
		expiryMap[longDate] = true
	}

	var expiries []string
	for date := range expiryMap {
		expiries = append(expiries, date)
	}
	sort.Strings(expiries)
	return expiries, nil
}

// GetPCRsUntil calculates PCRs for all dates up to and including maxDate.
func GetPCRsUntil(data *CboeJSON, maxDate string) ([]PCRResult, error) {
	// Group volumes by date
	type volStats struct {
		CallVol float64
		PutVol  float64
	}
	stats := make(map[string]*volStats)

	for _, opt := range data.Data.Options {
		if len(opt.Option) < 18 {
			continue
		}

		dateStr := opt.Option[3:9]
		longDate := "20" + dateStr[0:2] + "-" + dateStr[2:4] + "-" + dateStr[4:6]

		if longDate > maxDate {
			continue
		}

		if _, ok := stats[longDate]; !ok {
			stats[longDate] = &volStats{}
		}

		typeChar := opt.Option[9]
		if typeChar == 'C' {
			stats[longDate].CallVol += opt.Volume
		} else if typeChar == 'P' {
			stats[longDate].PutVol += opt.Volume
		}
	}

	var results []PCRResult
	for date, s := range stats {
		pcr := 0.0
		if s.CallVol > 0 {
			pcr = s.PutVol / s.CallVol
		}
		results = append(results, PCRResult{
			Date:    date,
			PCR:     pcr,
			CallVol: s.CallVol,
			PutVol:  s.PutVol,
		})
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Date < results[j].Date
	})

	return results, nil
}

// CalculateMaxPain calculates the Max Pain strike price for a given expiry.
// Max Pain is the strike price at which the total value of all options (Calls + Puts) expiring is minimized.
func CalculateMaxPain(options *CboeJSON, expiry string) (float64, error) {
	// 1. Filter options for the selected expiry and collect unique strikes
	type OptionData struct {
		Strike       float64
		Type         string // "C" or "P"
		OpenInterest float64
	}
	var relevantOptions []OptionData
	uniqueStrikes := make(map[float64]bool)

	if len(expiry) != 10 {
		return 0, fmt.Errorf("invalid expiry format")
	}
	shortExpiry := expiry[2:4] + expiry[5:7] + expiry[8:10]

	for _, opt := range options.Data.Options {
		if len(opt.Option) < 18 {
			continue
		}
		if opt.Option[3:9] != shortExpiry {
			continue
		}

		strikeStr := opt.Option[10:]
		strike, err := strconv.ParseFloat(strikeStr, 64)
		if err != nil {
			continue
		}
		strike /= 1000.0

		uniqueStrikes[strike] = true
		relevantOptions = append(relevantOptions, OptionData{
			Strike:       strike,
			Type:         string(opt.Option[9]),
			OpenInterest: opt.OpenInterest,
		})
	}

	if len(relevantOptions) == 0 {
		return 0, fmt.Errorf("no options found for expiry %s", expiry)
	}

	// 2. Calculate Total Pain for each candidate strike price
	// We assume the stock could close at any of the available strike prices.
	minPain := -1.0
	maxPainStrike := 0.0

	for candidatePrice := range uniqueStrikes {
		totalPain := 0.0
		for _, opt := range relevantOptions {
			intrinsicValue := 0.0
			if opt.Type == "C" {
				if candidatePrice > opt.Strike {
					intrinsicValue = candidatePrice - opt.Strike
				}
			} else { // Put
				if candidatePrice < opt.Strike {
					intrinsicValue = opt.Strike - candidatePrice
				}
			}
			totalPain += intrinsicValue * opt.OpenInterest
		}

		if minPain == -1.0 || totalPain < minPain {
			minPain = totalPain
			maxPainStrike = candidatePrice
		}
	}
	return maxPainStrike, nil
}

// FetchHistoricalData scrapes Google Finance for historical XSP prices
// YahooChartResponse matches the JSON structure from Yahoo Finance Chart API
type YahooChartResponse struct {
	Chart struct {
		Result []struct {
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
		Error interface{} `json:"error"`
	} `json:"chart"`
}

// FetchHistoricalData retrieves historical price data from Yahoo Finance
func FetchHistoricalData() ([]HistoricalData, error) {
	// Yahoo Finance Chart API for ^XSP
	url := "https://query1.finance.yahoo.com/v8/finance/chart/^XSP?interval=1d&range=3mo"
	client := &http.Client{Timeout: 5 * time.Second}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("status code: %d", resp.StatusCode)
	}

	var chartResp YahooChartResponse
	if err := json.NewDecoder(resp.Body).Decode(&chartResp); err != nil {
		return nil, err
	}

	if len(chartResp.Chart.Result) == 0 {
		return nil, fmt.Errorf("no chart result found: %v", chartResp.Chart.Error)
	}

	result := chartResp.Chart.Result[0]
	timestamps := result.Timestamp
	if len(result.Indicators.Quote) == 0 {
		return nil, fmt.Errorf("no quote data found")
	}
	// Quote might handle nulls? Yahoo sometimes puts null in array
	closes := result.Indicators.Quote[0].Close

	if len(timestamps) != len(closes) {
		return nil, fmt.Errorf("mismatch timestamps/closes count")
	}

	var history []HistoricalData
	for i, ts := range timestamps {
		val := closes[i]
		if val == 0 {
			continue
		}

		date := time.Unix(ts, 0).Format("2006-01-02")
		history = append(history, HistoricalData{
			Date:  date,
			Close: val,
		})
	}

	// Sort by date ascending
	sort.Slice(history, func(i, j int) bool {
		return history[i].Date < history[j].Date
	})

	return history, nil
}

// CalculateRSI computes the Relative Strength Index
func CalculateRSI(data []HistoricalData, period int) (float64, error) {
	if len(data) < period+1 {
		return 50.0, fmt.Errorf("not enough data for RSI")
	}

	// Calculate initial Gain/Loss
	var gains, losses float64
	for i := 1; i <= period; i++ {
		change := data[i].Close - data[i-1].Close
		if change > 0 {
			gains += change
		} else {
			losses -= change
		}
	}

	avgGain := gains / float64(period)
	avgLoss := losses / float64(period)

	// Calculate subsequent RS
	for i := period + 1; i < len(data); i++ {
		change := data[i].Close - data[i-1].Close
		gain := 0.0
		loss := 0.0
		if change > 0 {
			gain = change
		} else {
			loss = -change
		}

		avgGain = (avgGain*float64(period-1) + gain) / float64(period)
		avgLoss = (avgLoss*float64(period-1) + loss) / float64(period)
	}

	if avgLoss == 0 {
		return 100, nil
	}

	rs := avgGain / avgLoss
	rsi := 100 - (100 / (1 + rs))

	return rsi, nil
}

// --- Math Helpers for Gamma Flip ---

// Standard Normal CDF
func NormCDF(x float64) float64 {
	return 0.5 * (1 + math.Erf(x/math.Sqrt2))
}

// Standard Normal PDF
func NormPDF(x float64) float64 {
	return (1 / math.Sqrt(2*math.Pi)) * math.Exp(-0.5*x*x)
}

// Black-Scholes d1
func d1(S, K, T, r, v float64) float64 {
	return (math.Log(S/K) + (r+0.5*v*v)*T) / (v * math.Sqrt(T))
}

// Black-Scholes Price
func BlackScholes(optionType string, S, K, T, r, v float64) float64 {
	d1Val := d1(S, K, T, r, v)
	d2Val := d1Val - v*math.Sqrt(T)

	if optionType == "C" {
		return S*NormCDF(d1Val) - K*math.Exp(-r*T)*NormCDF(d2Val)
	}
	// Put
	return K*math.Exp(-r*T)*NormCDF(-d2Val) - S*NormCDF(-d1Val)
}

// Calculate Gamma
func CalculateGamma(S, K, T, r, v float64) float64 {
	if T <= 0 || v <= 0 || S <= 0 {
		return 0
	}
	d1Val := d1(S, K, T, r, v)
	return NormPDF(d1Val) / (S * v * math.Sqrt(T))
}

// Implied Volatility using Newton-Raphson
func ImpliedVolatility(price float64, optionType string, S, K, T, r float64) float64 {
	v := 0.5 // Initial guess (50%)
	for i := 0; i < 100; i++ {
		bsPrice := BlackScholes(optionType, S, K, T, r, v)
		diff := bsPrice - price
		if math.Abs(diff) < 1e-4 {
			return v
		}

		// Vega (derivative of price w.r.t volatility)
		d1Val := d1(S, K, T, r, v)
		vega := S * NormPDF(d1Val) * math.Sqrt(T)

		if vega == 0 {
			break
		}

		v = v - diff/vega
		if v <= 0 {
			v = 0.01 // Prevent negative volatility
		}
		if v > 5.0 {
			v = 5.0 // Cap at 500%
			break
		}
	}
	return v
}

// CalculateGammaFlip calculates the zero gamma level
func CalculateGammaFlip(options *CboeJSON, market *MarketData, expiry string) (float64, error) {
	// Constants
	r := 0.045 // Risk-free rate assumption (4.5%)

	// 1. Filter options and calculate IV/Gamma for each
	type OptionGreeks struct {
		Strike       float64
		Type         string
		OpenInterest float64
		IV           float64
	}
	var chain []OptionGreeks

	if len(expiry) != 10 {
		return 0, fmt.Errorf("invalid expiry format")
	}
	shortExpiry := expiry[2:4] + expiry[5:7] + expiry[8:10]

	// Let's use end of day expiry (4:00 PM ET).
	// ET is UTC-5 (Standard) or UTC-4 (Daylight). Let's assume UTC-5 for now or load location.
	loc, _ := time.LoadLocation("America/New_York")
	if loc == nil {
		loc = time.UTC
	}

	// Expiry is at 16:00 ET on the expiry date
	expiryTime, err := time.ParseInLocation("2006-01-02", expiry, loc)
	if err != nil {
		return 0, err
	}
	marketClose := expiryTime.Add(16 * time.Hour)
	timeUntil := time.Until(marketClose)

	T := timeUntil.Hours() / 24.0 / 365.0

	// If options are expired (or within 15 mins of close), returns error
	if T < 0.00003 { // approx 1 min
		return 0, fmt.Errorf("options expired")
	}

	for _, opt := range options.Data.Options {
		if len(opt.Option) < 18 {
			continue
		}
		if opt.Option[3:9] != shortExpiry {
			continue
		}

		strikeStr := opt.Option[10:]
		strike, err := strconv.ParseFloat(strikeStr, 64)
		if err != nil {
			continue
		}
		strike /= 1000.0

		midPrice := (opt.Bid + opt.Ask) / 2
		if midPrice <= 0 {
			continue
		}

		// Calculate IV
		iv := ImpliedVolatility(midPrice, string(opt.Option[9]), market.Price, strike, T, r)

		chain = append(chain, OptionGreeks{
			Strike:       strike,
			Type:         string(opt.Option[9]),
			OpenInterest: opt.OpenInterest,
			IV:           iv,
		})
	}

	if len(chain) == 0 {
		return 0, fmt.Errorf("no options found")
	}

	// 2. Define NetGEX function
	// Net GEX = Sum(Put Gamma * Put OI) - Sum(Call Gamma * Call OI)
	// We calculate this for a given Spot Price (S)

	calcNetGEX := func(S float64) float64 {
		totalGEX := 0.0
		for _, opt := range chain {
			gamma := CalculateGamma(S, opt.Strike, T, r, opt.IV)
			gex := gamma * opt.OpenInterest * 100 * S // Scaled by Spot

			if opt.Type == "P" {
				totalGEX += gex // Dealers Long Puts -> Positive Gamma
			} else {
				totalGEX -= gex // Dealers Short Calls -> Negative Gamma
			}
		}
		return totalGEX
	}

	// 3. Find Root (Zero Gamma Level)
	// Search range: +/- 20% of current price
	low := market.Price * 0.8
	high := market.Price * 1.2

	// Bisection Method
	iter := 0
	for iter < 50 {
		mid := (low + high) / 2
		gexMid := calcNetGEX(mid)

		if math.Abs(gexMid) < 1.0 { // Tolerance
			return mid, nil
		}

		gexLow := calcNetGEX(low)

		if gexLow*gexMid < 0 {
			high = mid
		} else {
			low = mid
		}
		iter++
	}

	return (low + high) / 2, nil
}

// CalculateWalls finds the strikes with the highest Open Interest for Calls and Puts for a given expiry.
func CalculateWalls(options *CboeJSON, expiry string) (float64, float64, error) {
	if len(expiry) != 10 {
		return 0, 0, fmt.Errorf("invalid expiry format")
	}
	shortExpiry := expiry[2:4] + expiry[5:7] + expiry[8:10]

	maxCallOI := -1.0
	callWall := 0.0
	maxPutOI := -1.0
	putWall := 0.0

	for _, opt := range options.Data.Options {
		if len(opt.Option) < 18 {
			continue
		}
		if opt.Option[3:9] != shortExpiry {
			continue
		}

		strikeStr := opt.Option[10:]
		strike, err := strconv.ParseFloat(strikeStr, 64)
		if err != nil {
			continue
		}
		strike /= 1000.0

		if opt.Option[9] == 'C' {
			if opt.OpenInterest > maxCallOI {
				maxCallOI = opt.OpenInterest
				callWall = strike
			}
		} else if opt.Option[9] == 'P' {
			if opt.OpenInterest > maxPutOI {
				maxPutOI = opt.OpenInterest
				putWall = strike
			}
		}
	}

	if maxCallOI == -1.0 || maxPutOI == -1.0 {
		return 0, 0, fmt.Errorf("no options found for expiry")
	}

	return callWall, putWall, nil
}

// SkewResult holds the calculated volatility skew data
type SkewResult struct {
	Value       float64
	Type        string // "Put Skew", "Call Skew", "Flat"
	Color       string // "red", "green", "gray"
	ExpiryLabel string // e.g., "Dec 05"
}

// CalculateSkew computes the volatility skew (5% OTM Put IV - 5% OTM Call IV)
func CalculateSkew(options *CboeJSON, spotPrice float64, selectedExpiry string) (SkewResult, error) {
	if options == nil || len(options.Data.Options) == 0 {
		return SkewResult{}, fmt.Errorf("no options data")
	}

	targetPutStrike := spotPrice * 0.95
	targetCallStrike := spotPrice * 1.05

	var putIV, callIV float64
	minPutDiff := math.MaxFloat64
	minCallDiff := math.MaxFloat64

	// Convert selected expiry to the format in the option string (YYMMDD)
	// Input selectedExpiry is YYYY-MM-DD. We need to match it.
	// Actually, the caller should handle filtering or we filter here.
	// Let's assume options passed are effectively the dataset we work with.
	// But `CboeJSON` contains ALL options. We need to filter by expiry.

	// Parse selectedExpiry "2025-12-05" -> "251205"
	shortExpiry := ""
	if len(selectedExpiry) == 10 {
		shortExpiry = selectedExpiry[2:4] + selectedExpiry[5:7] + selectedExpiry[8:10]
	}

	for _, opt := range options.Data.Options {
		// Filter by expiry if provided
		if shortExpiry != "" {
			if len(opt.Option) < 18 {
				continue
			}
			if opt.Option[3:9] != shortExpiry {
				continue
			}
		}

		// Parse Strike
		strikeStr := opt.Option[10:]
		strike, err := strconv.ParseFloat(strikeStr, 64)
		if err != nil {
			continue
		}
		strike /= 1000.0

		// Check for Put
		if opt.Option[9] == 'P' {
			diff := math.Abs(strike - targetPutStrike)
			// Prefer non-zero IV if close enough (within 10% of target)
			if opt.IV > 0 {
				if diff < minPutDiff {
					minPutDiff = diff
					putIV = opt.IV
				}
			} else {
				// Keep searching, but don't overwrite a valid IV with a 0 IV unless it's much much closer?
				// Actually, if IV is 0, it's useless. Ignore it entirley for now.
			}
		}

		// Check for Call
		if opt.Option[9] == 'C' {
			diff := math.Abs(strike - targetCallStrike)
			if opt.IV > 0 {
				if diff < minCallDiff {
					minCallDiff = diff
					callIV = opt.IV
				}
			}
		}
	}

	if putIV == 0 || callIV == 0 {
		// Fallback: If we couldn't find ANY non-zero IV options near targets
		log.Printf("Skew Calc Failed: PutIV=%.4f (Strike=%.1f), CallIV=%.4f (Strike=%.1f). No non-zero IVs found near targets.",
			putIV, targetPutStrike, callIV, targetCallStrike)

		// Optional: Scan for *any* ATM option just to see if data exists?
		// For now, return N/A
		return SkewResult{Type: "N/A", Color: "gray"}, nil
	}

	skew := putIV - callIV
	res := SkewResult{Value: skew}

	// Heuristic: If IV < 5.0, it's likely decimal (e.g. 0.15). Convert to points (15.0).
	comparisonSkew := skew
	if putIV < 5.0 && callIV < 5.0 {
		comparisonSkew = skew * 100
	}

	if comparisonSkew > 2.0 {
		res.Type = "Put Skew (Bearish)"
		res.Color = "red"
	} else if comparisonSkew < -2.0 {
		res.Type = "Call Skew (Bullish)"
		res.Color = "green"
	} else {
		res.Type = "Flat / Smile"
		res.Color = "gray"
	}

	// Format expiry label for UI confirmation
	if len(selectedExpiry) >= 10 {
		// "2025-12-05" -> parse to time to get "Dec 05"
		t, err := time.Parse("2006-01-02", selectedExpiry)
		if err == nil {
			res.ExpiryLabel = t.Format("Jan 02")
		} else {
			res.ExpiryLabel = selectedExpiry
		}
	}

	return res, nil
}

// Scenario represents the market state analysis
type Scenario struct {
	Condition     string
	PCRState      string
	Mechanics     string // Why?
	Action        string // The Move
	Strategy      string // The Strategy
	LikelyOutcome string // Mapped to Action for UI consistency
	Color         string
	RSI           float64
	RSIState      string
}

// AnalyzeScenario determines the market scenario based on Price (P), Gamma Flip (GF), Max Pain (MP), PCR, and RSI
// AnalyzeScenario determines the market scenario based on Price (P), Gamma Flip (GF), Max Pain (MP), PCR, RSI, DPP, and Sentiment
func AnalyzeScenario(price, gammaFlip, maxPain, pcr float64, rsi float64, dpp float64, sentiment UnusualSentiment) Scenario {
	var s Scenario
	s.RSI = rsi

	// 1. Determine RSI State
	rsiLag := "Neut"
	if rsi > 70 {
		s.RSIState = "Overbought"
		rsiLag = "> 70"
	} else if rsi < 30 {
		s.RSIState = "Oversold"
		rsiLag = "< 30"
	} else {
		s.RSIState = "Neutral"
	}

	// 2. Determine PCR State
	pcrLag := "Neut"
	if pcr > 1.0 {
		pcrLag = "> 1.0"
	} else if pcr < 0.7 {
		pcrLag = "< 0.7"
	}

	// 3. Determine DPP Relation (Dark Pool Print)
	// "AT Price" defined as within 0.2%
	dppLag := ""
	diff := (price - dpp) / dpp
	if math.Abs(diff) <= 0.002 {
		dppLag = "AT"
	} else if price > dpp {
		dppLag = "BELOW" // DPP is below Price (Support)
	} else {
		dppLag = "ABOVE" // DPP is above Price (Resistance)
	}

	// 4. Determine Condition
	cond := ""
	if price < gammaFlip && gammaFlip < maxPain {
		cond = "P < GF < MP"
	} else if price < maxPain && maxPain < gammaFlip {
		cond = "P < MP < GF"
	} else if maxPain < price && price < gammaFlip {
		cond = "MP < P < GF"
	} else if gammaFlip < price && price < maxPain {
		cond = "GF < P < MP"
	} else if maxPain < gammaFlip && gammaFlip < price {
		cond = "MP < GF < P"
	} else if gammaFlip < maxPain && maxPain < price {
		cond = "GF < MP < P"
	}
	s.Condition = cond

	// 5. Default Formatting
	s.PCRState = fmt.Sprintf("%.2f", pcr)

	// 6. Match Rules (16 New Cases + Fallbacks)
	// Key: Condition | PCR | RSI | DPP
	key := cond + "|" + pcrLag + "|" + rsiLag + "|" + dppLag

	// NOTE: Because the 16 cases are specific, we need to be careful about fallbacks.
	// If a specific combination isn't hit, we return a generic "Transition" state.

	switch key {
	// --- Condition 1: P < GF < MP (Extreme Weakness) ---
	case "P < GF < MP|> 1.0|< 30|BELOW": // Case 1
		s.Action = "🚀 Violent Squeeze Up"
		s.Strategy = "Sell Put Credit Spread"
		s.Mechanics = "Squeeze Setup. Overcrowded shorts meeting a massive dark pool floor. Dealers are Short Gamma (acceleration mode) and the crowd is overly bearish. Max Pain is above, acting as a magnet."
		s.Color = "green"

	case "P < GF < MP|> 1.0|Neut|ABOVE": // Case 2
		s.Action = "⚠️ Volatile Chop"
		s.Strategy = "Sell Put Credit Spread (Wide)"
		s.Mechanics = "Put holders want a rally, but the dark pool ceiling prevents a breakout. Volatility is high. Use wide strikes to survive the chop; expect range-bound volatility."
		s.Color = "amber"

	case "P < GF < MP|< 0.7|Neut|ABOVE": // Case 3
		s.Action = "📉 Crash Continues"
		s.Strategy = "Sell Call Credit Spread"
		s.Mechanics = "Falling Knife. No one is hedging (Low PCR) and whales are selling above. There is no support. Sell calls above the Gamma Flip line (resistance)."
		s.Color = "red"

	case "P < GF < MP|< 0.7|< 30|AT": // Case 4
		s.Action = "🐈 Weak Bounce → New Lows"
		s.Strategy = "Sell Call Credit Spread"
		s.Mechanics = "Dark pool is providing temporary support, but the Gamma regime is too bearish. Oversold RSI triggers a small 'dead cat' bounce. Fade the bounce."
		s.Color = "red"

	// --- Condition 2: P < MP < GF (The Gravity State) ---
	case "P < MP < GF|> 1.0|< 30|BELOW": // Case 5
		s.Action = "🪃 Aggressive Rally to MP"
		s.Strategy = "Sell Put Credit Spread"
		s.Mechanics = "'Triple Support': Oversold, Put-heavy, and Dark Pool floor. Price is deep value. The snap-back to Max Pain is almost inevitable."
		s.Color = "green"

	case "P < MP < GF|< 0.7|Neut|ABOVE": // Case 6
		s.Action = "🩸 Grind Lower (No Mercy)"
		s.Strategy = "Sell Call Credit Spread"
		s.Mechanics = "Institutional selling above overrides the Max Pain magnet. Capitulation Phase. Don't catch a falling knife."
		s.Color = "red"

	// --- Condition 3: MP < P < GF (No Man's Land) ---
	case "MP < P < GF|> 1.0|Neut|BELOW": // Case 7
		s.Action = "🪚 Fake Breakdown"
		s.Strategy = "Sell Put Credit Spread"
		s.Mechanics = "Bear Trap. Dark pool floor prevents a drop to Max Pain. Everyone expects a crash, but the floor holds. The price will likely test MP and bounce hard."
		s.Color = "amber"

	case "MP < P < GF|< 0.7|Neut|ABOVE": // Case 8
		s.Action = "⛷️ Fast Drop to Max Pain"
		s.Strategy = "Sell Call Credit Spread"
		s.Mechanics = "The Flush. Dark pool ceiling confirms the Gamma Flip resistance. Dealers are accelerators. Gravity Play. Max Pain is pulling hard."
		s.Color = "red"

	// --- Condition 4: GF < P < MP (Bullish Regime) ---
	case "GF < P < MP|> 1.0|Neut|BELOW": // Case 9
		s.Action = "📈 Steady Grind Up"
		s.Strategy = "Sell Put Credit Spread"
		s.Mechanics = "Dealer hedging + Whale buying = High probability trend. Wall of Worry. Easy Mode. This is a low-stress 'escalator' ride."
		s.Color = "green"

	case "GF < P < MP|> 1.0|> 70|AT": // Case 10
		s.Action = "⏸️ Pause / Bull Flag"
		s.Strategy = "Iron Condor (Delta Neutral)"
		s.Mechanics = "Overbought, but the dark pool level is holding as new support. The market needs to consolidate to cool off momentum. Theta Play."
		s.Color = "blue"

	case "GF < P < MP|< 0.7|> 70|ABOVE": // Case 11
		s.Action = "🦀 Sideways / Distribution"
		s.Strategy = "Iron Condor / Bearish Skew"
		s.Mechanics = "Retail is euphoric, but Whales are selling into the strength. Stagnation. Upside is capped."
		s.Color = "gray"

	// --- Condition 5: MP < GF < P (The Overextended State) ---
	case "MP < GF < P|> 1.0|> 70|BELOW": // Case 12
		s.Action = "🎈 Float Higher"
		s.Strategy = "Sell Put Credit Spread"
		s.Mechanics = "The Melt Up. Whales moving their floor up supports the trend. Even though it's overbought, the 'Wall of Worry' keeps it floating."
		s.Color = "green"

	case "MP < GF < P|< 0.7|> 70|ABOVE": // Case 13
		s.Action = "📉 Sharp Correction Risk"
		s.Strategy = "Sell Call Credit Spread"
		s.Mechanics = "'Air Pocket' below. No hedging (Low PCR) and Whales exiting above. Reversion Trade. A drop back to the Gamma Flip is highly likely."
		s.Color = "red"

	// --- Condition 6: GF < MP < P (Current State - Overvalued/Pinned) ---
	case "GF < MP < P|> 1.0|Neut|AT": // Case 14
		s.Action = "🛑 Pinned (Vol Crush)"
		s.Strategy = "Iron Condor / Butterfly"
		s.Mechanics = "Price trapped between Max Pain (below) and Dark Pool (at price). Stable gamma. The Theta Grail. Price is stuck in cement."
		s.Color = "gray"

	case "GF < MP < P|< 0.7|Neut|ABOVE": // Case 15
		s.Action = "📉 Slow Drift to Max Pain"
		s.Strategy = "Sell Call Credit Spread"
		s.Mechanics = "Dark pool ceiling confirms the drift toward Max Pain. Magnet Drag. Crowd is too bullish. Gravity gently pulls price down."
		s.Color = "blue"

	case "GF < MP < P|< 0.7|> 70|ABOVE": // Case 16
		s.Action = "🐌 Slow Bleed / Rollover"
		s.Strategy = "Sell Call Credit Spread"
		s.Mechanics = "Maximum distribution. Retail buying, Whales selling, Dealers neutral. Price is exhausted. Easy money selling calls."
		s.Color = "amber"

	// Use existing logic logic for unmatched cases or return a minimal state.
	// We'll keep a generic default for safety.
	default:
		// Attempt to provide SOME insight if we fall through (e.g. RSI/DPP interaction without specific PCR match)
		s.Action = "⚠️ Mixed Signals"
		s.Strategy = "Wait for Confirmation"
		s.Mechanics = fmt.Sprintf("Condition %s match found no specific scenario for PCR:%s RSI:%s DPP:%s.", cond, pcrLag, rsiLag, dppLag)
		s.Color = "gray"
		s.Mechanics = fmt.Sprintf("Factors do not align with a prime setup (PCR: %s, RSI: %s).", pcrLag, rsiLag)
		s.Color = "gray"
	}

	s.LikelyOutcome = s.Action // Sync for template if needed
	// 6. Integrate Smart Money Sentiment (Mechanics Only)
	// We do NOT change Action or Strategy, only explain the context in Mechanics.

	mechanicsAddendum := ""
	techBullish := s.Color == "green"
	techBearish := s.Color == "red"

	sentimentBullish := sentiment.Verdict == "Bullish"
	sentimentBearish := sentiment.Verdict == "Bearish"

	if sentiment.Verdict != "Quiet" && sentiment.Verdict != "Neutral" {
		if techBullish && sentimentBullish {
			mechanicsAddendum = fmt.Sprintf("\n\n✅ **Smart Money Aligning:** Whales are also betting on upside (Sentiment: %s). This increases confidence in the squeeze/rally structure.", sentiment.Verdict)
		} else if techBearish && sentimentBearish {
			mechanicsAddendum = fmt.Sprintf("\n\n✅ **Smart Money Aligning:** Whales are heavily short/hedging (Sentiment: %s), confirming the bearish technical structure.", sentiment.Verdict)
		} else if techBullish && sentimentBearish {
			mechanicsAddendum = fmt.Sprintf("\n\n⚠️ **Smart Money Divergence:** While technicals look bullish, big money is positioning for a drop (Sentiment: %s). Be cautious of a bull trap or limited upside.", sentiment.Verdict)
		} else if techBearish && sentimentBullish {
			mechanicsAddendum = fmt.Sprintf("\n\n⚠️ **Smart Money Divergence:** Technicals are bearish, but whales are buying calls/selling puts (Sentiment: %s). A reversal or bear trap may be forming.", sentiment.Verdict)
		} else {
			// Catch-all for non-binary interactions
			mechanicsAddendum = fmt.Sprintf("\n\nℹ️ **Smart Money Context:** Whales are positioning %s.", sentiment.Verdict)
		}
	} else {
		mechanicsAddendum = "\n\nℹ️ **Smart Money:** Activity is relatively quiet or neutral; no strong directional bias from whales."
	}

	s.Mechanics += mechanicsAddendum

	return s
}

// FetchVIXHistory retrieves historical VIX price data from Yahoo Finance
func FetchVIXHistory() ([]HistoricalData, error) {
	// Yahoo Finance Chart API for ^VIX
	// Range 3mo
	url := "https://query1.finance.yahoo.com/v8/finance/chart/^VIX?interval=1d&range=3mo"
	client := &http.Client{Timeout: 5 * time.Second}
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("status code: %d", resp.StatusCode)
	}

	var chartResp YahooChartResponse
	if err := json.NewDecoder(resp.Body).Decode(&chartResp); err != nil {
		return nil, err
	}

	if len(chartResp.Chart.Result) == 0 {
		return nil, fmt.Errorf("no chart result found: %v", chartResp.Chart.Error)
	}

	result := chartResp.Chart.Result[0]
	timestamps := result.Timestamp
	if len(result.Indicators.Quote) == 0 {
		return nil, fmt.Errorf("no quote data found")
	}
	closes := result.Indicators.Quote[0].Close

	if len(timestamps) != len(closes) {
		return nil, fmt.Errorf("mismatch timestamps/closes count")
	}

	var history []HistoricalData
	for i, ts := range timestamps {
		val := closes[i]
		if val == 0 {
			continue // Skip missing data
		}

		date := time.Unix(ts, 0).Format("2006-01-02")
		history = append(history, HistoricalData{
			Date:  date,
			Close: val,
		})
	}

	// Sort by date ascending (should be already, but to be safe)
	sort.Slice(history, func(i, j int) bool {
		return history[i].Date < history[j].Date
	})

	return history, nil
}

// VIXContextResult holds the analysis result
type VIXContextResult struct {
	Label string // Low, Normal, Elevated
	Color string // green, gray, amber/red
	Desc  string // Detailed description
}

// AnalyzeVIXContext compares current VIX to its historical moving average
func AnalyzeVIXContext(currentVIX float64, history []HistoricalData) VIXContextResult {
	if len(history) < 20 {
		return VIXContextResult{Label: "N/A", Color: "gray", Desc: "Not enough data"}
	}

	// Calculate SMA-20
	sum := 0.0
	count := 0
	// Take last 20 elements
	start := len(history) - 20
	for i := start; i < len(history); i++ {
		sum += history[i].Close
		count++
	}
	sma := sum / float64(count)

	ratio := currentVIX / sma

	var res VIXContextResult
	if ratio < 0.9 {
		res.Label = "Low"
		res.Color = "green"
		res.Desc = fmt.Sprintf("VIX is %.1f%% below its 20-day average (%.2f). Complacency.", (1-ratio)*100, sma)
	} else if ratio > 1.15 { // 15% above average
		res.Label = "Elevated"
		res.Color = "red"
		res.Desc = fmt.Sprintf("VIX is %.1f%% above its 20-day average (%.2f). Fear is rising.", (ratio-1)*100, sma)
	} else {
		res.Label = "Normal"
		res.Color = "gray"
		res.Desc = fmt.Sprintf("VIX is near its 20-day average (%.2f). Standard regime.", sma)
	}

	return res
}

// UnusualOption represents a contract with noteworthy activity
type UnusualOption struct {
	Option       string
	Expiry       string
	Strike       float64
	Type         string // "Call" or "Put"
	Volume       float64
	OpenInterest float64
	VolOIRatio   float64
	Notional     float64
	NotionalK    float64
	Reasons      []string
	BadgeColor   string
}

type UnusualSentiment struct {
	Verdict      string  // "Bullish", "Bearish", "Neutral"
	Score        float64 // -1.0 to 1.0
	CallNotional float64
	PutNotional  float64
	Analysis     string
}

// AnalyzeUnusualActivity filters and identifies unusual options up to the selected date
func AnalyzeUnusualActivity(options *CboeJSON, marketPrice float64, selectedExpiry string) ([]UnusualOption, []UnusualOption, UnusualSentiment) {
	var allCalls []UnusualOption
	var allPuts []UnusualOption

	currentDate := time.Now().Format("2006-01-02")

	// Pass 1: Calculate Expected Move (EM) for each expiry
	// Map: Expiry -> Expected Move (ATM Straddle Cost)
	expiryEM := make(map[string]float64)

	// We need to find the ATM strike for each unique expiry first
	type atmTracker struct {
		minDiff float64
		callMid float64
		putMid  float64
	}
	atmMap := make(map[string]*atmTracker)

	for _, opt := range options.Data.Options {
		if len(opt.Option) < 18 {
			continue
		}

		dateStr := opt.Option[3:9]
		longDate := "20" + dateStr[0:2] + "-" + dateStr[2:4] + "-" + dateStr[4:6]

		// Skip past dates or dates beyond selected
		if longDate > selectedExpiry || longDate < currentDate {
			continue
		}

		// Init tracker
		if _, ok := atmMap[longDate]; !ok {
			atmMap[longDate] = &atmTracker{minDiff: 1000000.0}
		}

		// Parse Strike
		strikeStr := opt.Option[10:]
		strike, err := strconv.ParseFloat(strikeStr, 64)
		if err != nil {
			continue
		}
		strike /= 1000.0

		diff := math.Abs(strike - marketPrice)
		tracker := atmMap[longDate]

		mid := (opt.Bid + opt.Ask) / 2

		if diff < tracker.minDiff {
			tracker.minDiff = diff
			tracker.callMid = 0
			tracker.putMid = 0
			if opt.Option[9] == 'C' {
				tracker.callMid = mid
			}
			if opt.Option[9] == 'P' {
				tracker.putMid = mid
			}
		} else if diff == tracker.minDiff {
			if opt.Option[9] == 'C' {
				tracker.callMid = mid
			}
			if opt.Option[9] == 'P' {
				tracker.putMid = mid
			}
		}
	}

	// Calculate EMs
	for date, tracker := range atmMap {
		em := tracker.callMid + tracker.putMid
		// Fallback if em is 0 (very illiquid or data error), imply 1% move to avoid blocking everything
		if em == 0 {
			em = marketPrice * 0.01
		}
		expiryEM[date] = em
	}

	// Pass 2: Filter and Analyze
	for _, opt := range options.Data.Options {
		if len(opt.Option) < 18 {
			continue
		}

		// Parse Expiry
		dateStr := opt.Option[3:9]
		longDate := "20" + dateStr[0:2] + "-" + dateStr[2:4] + "-" + dateStr[4:6]

		if longDate > selectedExpiry || longDate < currentDate {
			continue
		}

		// Parse Strike
		strikeStr := opt.Option[10:]
		strike, err := strconv.ParseFloat(strikeStr, 64)
		if err != nil {
			continue
		}
		strike /= 1000.0

		// 3SD Filter
		// Range: [Price - 3*EM, Price + 3*EM]
		// If EM missing (shouldn't happen), skip filter
		if em, ok := expiryEM[longDate]; ok {
			limit := 3.0 * em
			upper := marketPrice + limit
			lower := marketPrice - limit

			// If strike is OUTSIDE the 3SD range, skip it
			if strike > upper || strike < lower {
				continue
			}
		}

		typeChar := opt.Option[9]
		optType := "Call"
		if typeChar == 'P' {
			optType = "Put"
		}

		midPrice := (opt.Bid + opt.Ask) / 2
		notional := midPrice * opt.Volume * 100

		// Unusual Logic
		var reasons []string
		isUnusual := false

		// 1. Vol > OI
		// Filter noise: Volume must be > 10
		if opt.Volume > 10 && opt.Volume > opt.OpenInterest {
			reasons = append(reasons, "Vol > OI")
			isUnusual = true
		}

		// 2. High OTM Volume
		// Filter noise: Volume > 100
		isOTM := (typeChar == 'C' && strike > marketPrice*1.01) || (typeChar == 'P' && strike < marketPrice*0.99)
		if isOTM && opt.Volume > 100 {
			msg := "High OTM Vol"
			if opt.Volume > 1000 {
				msg = "Explosive OTM Vol"
			}
			reasons = append(reasons, msg)
			isUnusual = true
		}

		// 3. Whale (High Notional)
		// Threshold: $250k
		if notional > 250000 { // $250k
			reasons = append(reasons, "Whale")
			isUnusual = true
		}

		if isUnusual {
			ratio := 0.0
			if opt.OpenInterest > 0 {
				ratio = opt.Volume / opt.OpenInterest
			} else {
				ratio = opt.Volume // Infinite ratio effectively
			}

			// Determine badge color
			color := "gray"
			for _, r := range reasons {
				if r == "Vol > OI" {
					color = "green"
				} else if r == "Whale" {
					color = "red"
				}
			}

			item := UnusualOption{
				Option:       opt.Option,
				Expiry:       longDate,
				Strike:       strike,
				Type:         optType,
				Volume:       opt.Volume,
				OpenInterest: opt.OpenInterest,
				VolOIRatio:   ratio,
				Notional:     notional,
				NotionalK:    notional / 1000.0,
				Reasons:      reasons,
				BadgeColor:   color,
			}

			if optType == "Call" {
				allCalls = append(allCalls, item)
			} else {
				allPuts = append(allPuts, item)
			}
		}
	}

	// Helper to sort and limit
	processList := func(list []UnusualOption) []UnusualOption {
		// Sort by Notional Value Descending
		sort.Slice(list, func(i, j int) bool {
			return list[i].Notional > list[j].Notional
		})
		// Limit to top 10
		if len(list) > 10 {
			return list[:10]
		}
		return list
	}

	// Result Lists
	finalCalls := processList(allCalls)
	finalPuts := processList(allPuts)

	// Calculate Sentiment
	var totalCallNotional, totalPutNotional float64
	// Use ALL identified unusual options for sentiment, not just top 10
	for _, c := range allCalls {
		totalCallNotional += c.Notional
	}
	for _, p := range allPuts {
		totalPutNotional += p.Notional
	}

	var sentiment UnusualSentiment
	sentiment.CallNotional = totalCallNotional
	sentiment.PutNotional = totalPutNotional

	// Avoid divide by zero
	total := totalCallNotional + totalPutNotional
	if total > 0 {
		// Score: 1.0 (All Calls) to -1.0 (All Puts)
		sentiment.Score = (totalCallNotional - totalPutNotional) / total
	}

	if totalCallNotional > totalPutNotional*1.5 {
		sentiment.Verdict = "Bullish"
		sentiment.Analysis = fmt.Sprintf("Smart money is heavily positioning for upside. Call flow ($%.1fM) is significantly outpacing Puts ($%.1fM).", totalCallNotional/1000000, totalPutNotional/1000000)
	} else if totalPutNotional > totalCallNotional*1.5 {
		sentiment.Verdict = "Bearish"
		sentiment.Analysis = fmt.Sprintf("Smart money is betting on downside. Put protection/speculation ($%.1fM) dominates Calls ($%.1fM).", totalPutNotional/1000000, totalCallNotional/1000000)
	} else {
		sentiment.Verdict = "Neutral"
		sentiment.Analysis = fmt.Sprintf("Flow is mixed. Bulls ($%.1fM) and Bears ($%.1fM) are battling, suggesting uncertainty or consolidation.", totalCallNotional/1000000, totalPutNotional/1000000)
	}

	if total == 0 {
		sentiment.Verdict = "Quiet"
		sentiment.Analysis = "No significant institutional activity detected."
	}

	return finalCalls, finalPuts, sentiment
}
