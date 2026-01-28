package handlers

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"option-info/internal/services"
	"option-info/internal/version"
	"path/filepath"
	"strings"
)

func Home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	// Auth Check removed
	log.Println("Handling request to Home...")

	files := []string{
		filepath.Join("templates", "base.html"),
		filepath.Join("templates", "index.html"),
	}

	funcMap := template.FuncMap{
		"div": func(a, b float64) float64 { return a / b },
		"add": func(a, b float64) float64 { return a + b },
		"mul": func(a, b float64) float64 { return a * b },
		"contains": func(s, substr string) bool {
			return strings.Contains(s, substr)
		},
	}

	ts, err := template.New("base").Funcs(funcMap).ParseFiles(files...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Fetch Market Data (Price, High, Low, PrevClose)
	marketData, err := services.FetchMarketData()
	price := "N/A"
	if err != nil {
		log.Printf("Failed to fetch market data: %v", err)
	} else {
		price = fmt.Sprintf("%.2f", marketData.Price)
	}

	// Fetch VIX Data
	vixData, err := services.FetchVIXData()
	vix := "N/A"
	if err != nil {
		log.Printf("Failed to fetch VIX data: %v", err)
	} else {
		vix = fmt.Sprintf("%.2f", vixData.Price)
	}

	// Fetch VIX History & Analyze Context
	var vixContext services.VIXContextResult
	var vixDisplayHistory []services.HistoricalData

	vixHistory, err := services.FetchVIXHistory()
	if err != nil {
		log.Printf("Failed to fetch VIX history: %v", err)
		vixContext = services.VIXContextResult{Label: "N/A", Color: "gray", Desc: "History unavailable"}
	} else {
		// Context Analysis
		if vixData != nil {
			vixContext = services.AnalyzeVIXContext(vixData.Price, vixHistory)
		} else {
			vixContext = services.VIXContextResult{Label: "N/A", Color: "gray", Desc: "Current VIX unavailable"}
		}

		// Prepare History for Display (Last 20, Reversed)
		// vixHistory is Ascending.
		// We want the end of the list.
		count := 0
		for i := len(vixHistory) - 1; i >= 0; i-- {
			vixDisplayHistory = append(vixDisplayHistory, vixHistory[i])
			count++
			if count >= 20 {
				break
			}
		}
	}

	// Fetch Options Data (once)
	optionsData, err := services.FetchOptionsData()
	if err != nil {
		log.Printf("Failed to fetch options data: %v", err)
		// Set optionsData to nil explicitly to prevent nil pointer dereference
		optionsData = nil
	}

	// Fetch Expirations
	var expiries []string
	if optionsData != nil {
		expiries, err = services.FetchExpiries(optionsData)
		if err != nil {
			log.Printf("Failed to fetch expirations: %v", err)
		}
	}

	// Determine selected expiration
	selectedExpiry := r.URL.Query().Get("expiration")
	if selectedExpiry == "" && len(expiries) > 0 {
		selectedExpiry = expiries[0]
	}

	// Fetch PCRs until selected date
	var pcrs []services.PCRResult
	if selectedExpiry != "" && optionsData != nil {
		pcrs, err = services.GetPCRsUntil(optionsData, selectedExpiry)
		if err != nil {
			log.Printf("Failed to calculate PCRs: %v", err)
		}
	}

	// Calculate Levels
	var levels []services.Level
	var gammaFlip, maxPain float64

	if marketData != nil && optionsData != nil && selectedExpiry != "" {
		levels, err = services.CalculateLevels(marketData, optionsData, selectedExpiry)
		if err != nil {
			log.Printf("Failed to calculate levels: %v", err)
		}

		// Find Gamma Flip and Max Pain
		for _, l := range levels {
			if l.Name == "Gamma Flip" {
				gammaFlip = l.Price
			} else if l.Name == "Max Pain" {
				maxPain = l.Price
			}
		}
	}

	// Calculate RSI
	rsi := 50.0 // Default neutral
	history, err := services.FetchHistoricalData()
	if err != nil {
		log.Printf("Failed to fetch historical data for RSI: %v", err)
	} else {
		rsiVal, err := services.CalculateRSI(history, 14)
		if err != nil {
			log.Printf("Failed to calculate RSI: %v", err)
		} else {
			rsi = rsiVal
		}
	}

	// Analyze Scenario
	var scenario services.Scenario
	// Find current PCR
	var currentPCR float64
	for _, p := range pcrs {
		if p.Date == selectedExpiry {
			currentPCR = p.PCR
			break
		}
	}

	// Calculate Vol Skew
	var skew services.SkewResult
	if optionsData != nil && marketData != nil && selectedExpiry != "" {
		skew, err = services.CalculateSkew(optionsData, marketData.Price, selectedExpiry)
		if err != nil {
			log.Printf("Failed to calculate skew: %v", err)
		}
	}

	// Analyze Unusual Activity (Needs to be before Scenario for Sentiment)
	var unusualCalls []services.UnusualOption
	var unusualPuts []services.UnusualOption
	var sentiment services.UnusualSentiment
	if optionsData != nil && marketData != nil && selectedExpiry != "" {
		unusualCalls, unusualPuts, sentiment = services.AnalyzeUnusualActivity(optionsData, marketData.Price, selectedExpiry)
	}

	// Analyze Scenario (Now includes Sentiment)
	// Analyze Scenario (Now includes Sentiment and Dark Pool)
	if marketData != nil {
		// Find Dark Pool Level
		dpp := 0.0
		for _, l := range levels {
			if len(l.Name) >= 9 && l.Name[:9] == "Dark Pool" {
				dpp = l.Price
				break
			}
		}
		// If no DPP found (error or API fail), default to Price so Diff=0 -> "AT" or handle as neutral.
		// However, "AT" logic with 0.2% diff means if dpp=0, diff is huge.
		// Let's set it to price to force "AT" which might be safer or handle explicit fail.
		if dpp == 0 {
			dpp = marketData.Price
		}

		scenario = services.AnalyzeScenario(marketData.Price, gammaFlip, maxPain, currentPCR, rsi, dpp, sentiment)
	}

	// Fetch Upcoming Economic Events
	events := services.GetUpcomingEvents(selectedExpiry)

	// Fetch DIX Data
	dixData, err := services.FetchDIXData()
	if err != nil {
		log.Printf("Failed to fetch DIX data: %v", err)
		dixData = &services.DIXResult{DIX: 0, GEX: 0, Date: "N/A"}
	}

	data := struct {
		Price          string
		Expirations    []string
		SelectedExpiry string
		PCRs           []services.PCRResult
		Levels         []services.Level
		Scenario       services.Scenario
		Skew           services.SkewResult
		VIX            string
		VIXContext     services.VIXContextResult
		VIXHistory     []services.HistoricalData
		UnusualCalls   []services.UnusualOption
		UnusualPuts    []services.UnusualOption
		Sentiment      services.UnusualSentiment
		Events         []services.EconomicEvent
		Version        string
		IsLoggedIn     bool
		DIX            services.DIXResult
	}{
		Price:          price,
		Expirations:    expiries,
		SelectedExpiry: selectedExpiry,
		PCRs:           pcrs,
		Levels:         levels,
		Scenario:       scenario,
		Skew:           skew,
		VIX:            vix,
		VIXContext:     vixContext,
		VIXHistory:     vixDisplayHistory,
		UnusualCalls:   unusualCalls,
		UnusualPuts:    unusualPuts,
		Sentiment:      sentiment,
		Events:         events,
		Version:        version.Version,
		DIX:            *dixData,
	}

	err = ts.ExecuteTemplate(w, "base", data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
