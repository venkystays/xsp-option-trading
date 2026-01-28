package services

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"time"
)

// DarkPoolLevel represents a calculated major liquidity level
type DarkPoolLevel struct {
	Price       float64
	Volume      float64
	Timestamp   int64
	Direction   string // "Buy" or "Sell" (Estimated)
	Description string
}

// FetchSPYDarkPoolLevel finds the most significant high-volume block trade proxy from SPY data.
// It looks for the highest volume 5m candle in the last 5 days (excluding Open/Close auctions).
func FetchSPYDarkPoolLevel(currentXSPPrice float64) (*DarkPoolLevel, error) {
	// 1. Fetch SPY 5d 5m data
	url := "https://query1.finance.yahoo.com/v8/finance/chart/SPY?interval=5m&range=5d"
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
		return nil, fmt.Errorf("yahoo api error: %d", resp.StatusCode)
	}

	var chartResp YahooChartResponse
	if err := json.NewDecoder(resp.Body).Decode(&chartResp); err != nil {
		return nil, err
	}

	if len(chartResp.Chart.Result) == 0 {
		return nil, fmt.Errorf("no chart result found")
	}

	result := chartResp.Chart.Result[0]
	timestamps := result.Timestamp
	quote := result.Indicators.Quote[0]

	// Ensure we have data
	if len(timestamps) == 0 || len(quote.Volume) == 0 {
		return nil, fmt.Errorf("no volume volume data")
	}

	// 2. Find Max Volume Candle (Excluding 09:30 Open and 16:00 Close)
	// We'll track the single biggest volume spike.
	var maxVol float64 = -1.0
	var bestIdx int = -1

	// Get current Spy price (last close) for basis adjustment
	lastIdx := len(quote.Close) - 1
	for lastIdx >= 0 && quote.Close[lastIdx] == 0 {
		lastIdx--
	}
	if lastIdx < 0 {
		return nil, fmt.Errorf("no valid close data")
	}
	currentSPY := quote.Close[lastIdx]

	for i, ts := range timestamps {
		vol := quote.Volume[i]
		if vol == 0 {
			continue // Skip missing data
		}

		// Convert timestamp to time to check for Open/Close
		t := time.Unix(ts, 0).In(time.FixedZone("EST", -5*60*60)) // Approx EST

		// Yahoo 5m timestamps are usually start of bar.
		// Market Open: 09:30. Market Close: 16:00 (often recorded as 15:55 or 16:00 bucket).
		// We want to skip the auctions which are naturally huge.
		// Skip 09:30 - 09:35
		if t.Hour() == 9 && t.Minute() == 30 {
			continue
		}
		// Skip 15:55 and 16:00 (MOC imbalances)
		if t.Hour() == 16 || (t.Hour() == 15 && t.Minute() >= 55) {
			continue
		}

		if vol > maxVol {
			maxVol = vol
			bestIdx = i
		}
	}

	if bestIdx == -1 {
		// Fallback: Just take max of anything if we filtered everything (unlikely)
		return nil, fmt.Errorf("no volume spikes found")
	}

	// 3. Analyze the Candle
	open := quote.Open[bestIdx]
	close := quote.Close[bestIdx]
	high := quote.High[bestIdx]
	low := quote.Low[bestIdx]

	// VWAP Estimate for that bar
	candleVWAP := (high + low + close) / 3.0

	// Direction Inference
	// If Close > Open, we assume aggressive buying absorbed the liquidity -> "Buy Print"
	// If Close < Open, we assume aggressive selling -> "Sell Print"
	direction := "Neutral"
	if close > open {
		direction = "Buy"
	} else if close < open {
		direction = "Sell"
	} else {
		// Doji: Check relative to High/Low. If closer to High, maybe buying.
		if (close - low) > (high - close) {
			direction = "Buy"
		} else {
			direction = "Sell"
		}
	}

	// 4. Adjust Price to XSP Basis
	// XSP and SPY trade very close (approx 1:1 ratio, maybe 0.2% diff).
	// Ratio = CurrentXSP / CurrentSPY
	// We apply this ratio to the historical SPY print level to define the equivalent XSP level.
	ratio := 1.0
	if currentSPY > 0 {
		ratio = currentXSPPrice / currentSPY
	}

	adjustedPrice := candleVWAP * ratio

	timestamp := timestamps[bestIdx]
	printTime := time.Unix(timestamp, 0)

	// Format description
	// "Est. 2.5M shares at 14:35 (Jan 10)"
	volStr := fmt.Sprintf("%.1fM", maxVol/1000000.0)
	timeStr := printTime.Format("Jan 02 15:04")

	desc := fmt.Sprintf("Volume Spike: %s shares at %s (SPY -> XSP adj).", volStr, timeStr)

	return &DarkPoolLevel{
		Price:       adjustedPrice,
		Volume:      maxVol,
		Timestamp:   timestamp,
		Direction:   direction,
		Description: desc,
	}, nil
}

// FetchYahooSPYQuote gets the latest SPY price for simple validation
func FetchYahooSPYQuote() (float64, error) {
	// Reuse the chart api for single point
	return 0, nil // Not strictly needed if we use the chart data above
}

// Add these to existing structs in other files if needed, but here we keep it self contained.
// Re-using YahooChartResponse from options.go (visible in package)

// DIXResult holds the SqueezeMetrics sentiment data
type DIXResult struct {
	Date string
	DIX  float64 // Dark Index
	GEX  float64 // Gamma Exposure
}

// FetchDIXData reads the latest DIX/GEX data from SqueezeMetrics CSV
func FetchDIXData() (*DIXResult, error) {
	url := "https://squeezemetrics.com/monitor/static/DIX.csv"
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
		return nil, fmt.Errorf("DIX api error: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// CSV Format: Date,SPX,DIX,GEX
	// 2024-01-01,4700,0.45,1000000
	// We want the last line.
	lines := regexp.MustCompile(`\r?\n`).Split(string(body), -1)

	// Find last non-empty line
	var lastLine string
	for i := len(lines) - 1; i >= 0; i-- {
		if len(lines[i]) > 10 { // Simple check for likely data line
			lastLine = lines[i]
			break
		}
	}

	if lastLine == "" {
		return nil, fmt.Errorf("no valid CSV data found")
	}

	parts := regexp.MustCompile(`,`).Split(lastLine, -1)
	if len(parts) < 4 {
		return nil, fmt.Errorf("invalid CSV format")
	}

	// Parse DIX (3rd column)
	dix, err := strconv.ParseFloat(parts[2], 64)
	if err != nil {
		return nil, err
	}

	// Parse GEX (4th column)
	gex, err := strconv.ParseFloat(parts[3], 64)
	if err != nil {
		return nil, err
	}

	return &DIXResult{
		Date: parts[0],
		DIX:  dix,
		GEX:  gex,
	}, nil
}
