package types

import "time"

// MarketData represents current market information
type MarketData struct {
	Price     float64
	High      float64
	Low       float64
	PrevClose float64
}

// HistoricalData represents price history
type HistoricalData struct {
	Date  string
	Close float64
}

// PCRResult represents Put/Call Ratio data
type PCRResult struct {
	Date    string
	PCR     float64
	CallVol float64
	PutVol  float64
}

// Level represents a price level with analysis
type Level struct {
	Name        string
	Price       float64
	Type        string // "Resistance", "Support", "Neutral"
	Description string
	Badge       string
	BadgeColor  string // "green", "red", "gray"
}

// Greeks represents options Greeks calculations
type Greeks struct {
	Gamma  float64
	Delta  float64
	Theta  float64
	Vega   float64
	ImpliedVol float64
}

// OptionData represents a single option contract
type OptionData struct {
	Strike         float64
	Type           string // "C" or "P"
	Volume         float64
	OpenInterest   float64
	LastTradePrice float64
	Bid            float64
	Ask            float64
	IV             float64
	Expiry         string
}

// Scenario represents market analysis scenario
type Scenario struct {
	Action    string
	Strategy  string
	Mechanics string
	Color     string
	Condition string
	RSI       float64
	RSIState  string
	PCRState  string
}

// UnusualOption represents unusual options activity
type UnusualOption struct {
	Expiry     string
	Strike     float64
	Volume     float64
	VolOIRatio float64
	NotionalK  float64
	Reasons    []string
	BadgeColor string
}

// UnusualSentiment represents unusual activity sentiment
type UnusualSentiment struct {
	CallNotional float64
	PutNotional  float64
	Score        float64
	Verdict      string
	Analysis     string
}

// VIXContext represents VIX analysis context
type VIXContext struct {
	Label string
	Color string
	Desc  string
}

// SkewResult represents volatility skew analysis
type SkewResult struct {
	Value       float64
	Type        string
	Color       string
	ExpiryLabel string
}

// DIXResult represents dark pool indicators
type DIXResult struct {
	Date string
	DIX  float64
	GEX  float64
}

// EconomicEvent represents economic calendar events
type EconomicEvent struct {
	Date        string
	Time        string
	Event       string
	Importance  string
	Description string
}

// Cache represents cached data with timestamp
type Cache[T any] struct {
	Data      T
	Timestamp time.Time
	Duration  time.Duration
}

// IsExpired checks if cache is expired
func (c *Cache[T]) IsExpired() bool {
	return time.Since(c.Timestamp) > c.Duration
}

// Set updates cache with new data and timestamp
func (c *Cache[T]) Set(data T, duration time.Duration) {
	c.Data = data
	c.Timestamp = time.Now()
	c.Duration = duration
}