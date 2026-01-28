package wasm

import (
	"fmt"
	"option-info/internal/calculations"
	"option-info/internal/types"
	"time"
)

// Dashboard manages the main dashboard functionality
type Dashboard struct {
	fetcher         *DataFetcher
	currentExpiry   string
	allExpiries     []string
	lastUpdate      time.Time
}

// NewDashboard creates a new dashboard instance
func NewDashboard() *Dashboard {
	return &Dashboard{
		fetcher: NewDataFetcher(),
	}
}

// LoadDashboard loads and displays the main dashboard
func (d *Dashboard) LoadDashboard(selectedExpiry string) error {
	// Show loading states
	d.showLoading()

	// Fetch all data
	options, err := d.fetcher.FetchOptionsData()
	if err != nil {
		ConsoleError("Failed to fetch options: " + err.Error())
		SetInnerHTML("price", RenderError("Failed to load options data"))
		return err
	}

	// Get expiries
	expiries := d.fetcher.GetExpiries(options)
	d.allExpiries = expiries

	// Set selected expiry
	if selectedExpiry == "" && len(expiries) > 0 {
		selectedExpiry = expiries[0]
	}
	d.currentExpiry = selectedExpiry

	// Update expiration dropdown
	SetInnerHTML("expiration", RenderExpirationOptions(expiries, selectedExpiry))

	// Fetch market data
	marketData, err := d.fetcher.FetchMarketDataFromYahoo()
	if err != nil {
		ConsoleError("Failed to fetch market data: " + err.Error())
		SetInnerHTML("price", RenderError("Failed to load price data"))
	} else {
		SetInnerHTML("price", RenderPrice(fmt.Sprintf("%.2f", marketData.Price)))
	}

	// Fetch VIX data
	vixData, vixHistory, err := d.fetcher.FetchVIXData()
	if err != nil {
		ConsoleError("Failed to fetch VIX: " + err.Error())
		SetInnerHTML("vix", RenderError("Failed to load VIX data"))
	} else {
		vixContext := calculations.AnalyzeVIXContext(vixData.Price, vixHistory)
		displayHistory := calculations.PrepareVIXHistory(vixHistory)
		SetInnerHTML("vix", RenderVIX(fmt.Sprintf("%.2f", vixData.Price), vixContext, displayHistory))
	}

	// Calculate and display PCRs
	if selectedExpiry != "" {
		pcrs := calculations.CalculatePCR(options, selectedExpiry)
		SetInnerHTML("pcr", RenderPCR(pcrs))
	}

	// Calculate and display levels
	if marketData != nil && selectedExpiry != "" {
		levels := d.calculateLevels(marketData, options, selectedExpiry)
		SetInnerHTML("em", RenderLevels(levels))
	}

	// Calculate RSI
	rsi := d.calculateRSI()

	// Get current PCR
	var currentPCR float64
	pcrs := calculations.CalculatePCR(options, selectedExpiry)
	for _, p := range pcrs {
		if p.Date == selectedExpiry {
			currentPCR = p.PCR
			break
		}
	}

	// Calculate skew
	var skew types.SkewResult
	if marketData != nil && selectedExpiry != "" {
		skew = calculations.CalculateSkew(options, marketData.Price, selectedExpiry)
	}

	// Analyze unusual activity
	var unusualCalls, unusualPuts []types.UnusualOption
	var sentiment types.UnusualSentiment
	if marketData != nil && selectedExpiry != "" {
		unusualCalls, unusualPuts, sentiment = calculations.AnalyzeUnusualActivity(options, marketData.Price, selectedExpiry)
	}
	SetInnerHTML("unusual", RenderUnusual(unusualCalls, unusualPuts, sentiment, selectedExpiry))

	// Analyze scenario
	if marketData != nil {
		scenario := d.analyzeScenario(marketData, options, selectedExpiry, rsi, currentPCR, sentiment)
		SetInnerHTML("scenario", RenderScenario(scenario, skew))
	}

	// Fetch and display DIX data
	dixData, err := d.fetcher.FetchDIXData()
	if err != nil {
		ConsoleError("Failed to fetch DIX: " + err.Error())
		SetInnerHTML("darkpool", RenderError("Failed to load DIX data"))
	} else {
		SetInnerHTML("darkpool", RenderDarkPool(dixData))
	}

	// Get and display economic events
	events := d.getUpcomingEvents(selectedExpiry)
	SetInnerHTML("events", RenderEvents(events, selectedExpiry))

	d.lastUpdate = time.Now()
	ConsoleLog("Dashboard loaded successfully")
	return nil
}

// RefreshData forces a refresh of all cached data
func (d *Dashboard) RefreshData() error {
	// Clear cache by creating new fetcher
	d.fetcher = NewDataFetcher()
	return d.LoadDashboard(d.currentExpiry)
}

// ChangeExpiration changes the selected expiration date
func (d *Dashboard) ChangeExpiration(expiry string) error {
	d.currentExpiry = expiry
	return d.LoadDashboard(expiry)
}

// calculateLevels calculates all important price levels
func (d *Dashboard) calculateLevels(market *types.MarketData, options []types.OptionData, expiry string) []types.Level {
	var levels []types.Level

	// Add pivot points
	pivotLevels := calculations.CalculatePivotPoints(market)
	levels = append(levels, pivotLevels...)

	// Add expected move levels
	expectedMove, emLevels := calculations.CalculateExpectedMove(market, options, expiry)
	levels = append(levels, emLevels...)

	// Add max pain
	maxPain := calculations.CalculateMaxPain(options, expiry)
	if maxPain > 0 {
		levels = append(levels, types.Level{Name: "Max Pain", Price: maxPain, Type: "Neutral"})
	}

	// Add gamma flip
	T, err := calculations.TimeToExpiry(expiry)
	if err == nil {
		gammaFlip := calculations.CalculateGammaFlip(options, market, expiry, T)
		if gammaFlip > 0 {
			levels = append(levels, types.Level{Name: "Gamma Flip", Price: gammaFlip, Type: "Neutral"})
		}
	}

	// Add walls
	callWall, putWall := calculations.CalculateWalls(options, expiry)
	if callWall > 0 {
		levels = append(levels, types.Level{Name: "Call Wall", Price: callWall, Type: "Resistance"})
	}
	if putWall > 0 {
		levels = append(levels, types.Level{Name: "Put Wall", Price: putWall, Type: "Support"})
	}

	// Filter levels
	levels = d.filterLevels(levels, expectedMove, market.Price)

	// Sort by price
	for i := 0; i < len(levels); i++ {
		for j := i + 1; j < len(levels); j++ {
			if levels[i].Price < levels[j].Price {
				levels[i], levels[j] = levels[j], levels[i]
			}
		}
	}

	return levels
}

// filterLevels filters levels based on relevance
func (d *Dashboard) filterLevels(levels []types.Level, expectedMove, currentPrice float64) []types.Level {
	sd1High := currentPrice + expectedMove
	sd1Low := currentPrice - expectedMove
	sd2High := currentPrice + 2*expectedMove
	sd2Low := currentPrice - 2*expectedMove

	pinnedLevels := map[string]bool{
		"Current Price": true,
		"Max Pain":      true,
		"Gamma Flip":    true,
		"Call Wall":     true,
		"Put Wall":      true,
	}

	var filteredLevels []types.Level
	for _, l := range levels {
		isPinned := pinnedLevels[l.Name]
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

	return filteredLevels
}

// calculateRSI calculates current RSI
func (d *Dashboard) calculateRSI() float64 {
	history, err := d.fetcher.FetchHistoricalData()
	if err != nil {
		ConsoleError("Failed to fetch historical data for RSI: " + err.Error())
		return 50.0
	}

	rsi, err := calculations.CalculateRSI(history)
	if err != nil {
		ConsoleError("Failed to calculate RSI: " + err.Error())
		return 50.0
	}

	return rsi
}

// analyzeScenario performs scenario analysis
func (d *Dashboard) analyzeScenario(market *types.MarketData, options []types.OptionData, expiry string, rsi, pcr float64, sentiment types.UnusualSentiment) types.Scenario {
	// Find gamma flip and max pain
	var gammaFlip, maxPain float64

	T, err := calculations.TimeToExpiry(expiry)
	if err == nil {
		gammaFlip = calculations.CalculateGammaFlip(options, market, expiry, T)
	}
	maxPain = calculations.CalculateMaxPain(options, expiry)

	// Find dark pool level (simplified - using current price)
	dpp := market.Price

	return calculations.AnalyzeScenario(market.Price, gammaFlip, maxPain, pcr, rsi, dpp, sentiment)
}

// getUpcomingEvents gets upcoming economic events
func (d *Dashboard) getUpcomingEvents(expiryDate string) []types.EconomicEvent {
	// This would be implemented to fetch from economics service
	// For now, return empty slice
	return []types.EconomicEvent{}
}

// showLoading displays loading states for all dashboard sections
func (d *Dashboard) showLoading() {
	loading := RenderLoading()
	SetInnerHTML("price", loading)
	SetInnerHTML("vix", loading)
	SetInnerHTML("pcr", loading)
	SetInnerHTML("em", loading)
	SetInnerHTML("scenario", loading)
	SetInnerHTML("unusual", loading)
	SetInnerHTML("events", loading)
	SetInnerHTML("darkpool", loading)
}