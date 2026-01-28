package calculations

import (
	"fmt"
	"math"
	"option-info/internal/types"
	"sort"
	"time"
)

// CalculateRSI calculates Relative Strength Index
func CalculateRSI(data []types.HistoricalData) (float64, error) {
	period := 14
	if len(data) < period+1 {
		return 50.0, fmt.Errorf("not enough data for RSI calculation")
	}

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

	// Calculate exponential moving averages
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

// CalculatePCR calculates Put/Call Ratio for given expiry
func CalculatePCR(options []types.OptionData, expiry string) []types.PCRResult {
	type volStats struct {
		CallVol float64
		PutVol  float64
	}
	stats := make(map[string]*volStats)

	for _, opt := range options {
		if opt.Expiry > expiry {
			continue
		}

		if _, ok := stats[opt.Expiry]; !ok {
			stats[opt.Expiry] = &volStats{}
		}

		if opt.Type == "C" {
			stats[opt.Expiry].CallVol += opt.Volume
		} else if opt.Type == "P" {
			stats[opt.Expiry].PutVol += opt.Volume
		}
	}

	var results []types.PCRResult
	for date, s := range stats {
		pcr := 0.0
		if s.CallVol > 0 {
			pcr = s.PutVol / s.CallVol
		}
		results = append(results, types.PCRResult{
			Date:    date,
			PCR:     pcr,
			CallVol: s.CallVol,
			PutVol:  s.PutVol,
		})
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Date < results[j].Date
	})

	return results
}

// CalculatePivotPoints calculates pivot point levels
func CalculatePivotPoints(market *types.MarketData) []types.Level {
	p := (market.High + market.Low + market.Price) / 3
	r1 := 2*p - market.Low
	s1 := 2*p - market.High
	r2 := p + (market.High - market.Low)
	s2 := p - (market.High - market.Low)
	r3 := market.High + 2*(p-market.Low)
	s3 := market.Low - 2*(market.High-p)

	return []types.Level{
		{Name: "Pivot (P)", Price: p, Type: "Neutral"},
		{Name: "Resistance 1 (R1)", Price: r1, Type: "Resistance"},
		{Name: "Support 1 (S1)", Price: s1, Type: "Support"},
		{Name: "Resistance 2 (R2)", Price: r2, Type: "Resistance"},
		{Name: "Support 2 (S2)", Price: s2, Type: "Support"},
		{Name: "Resistance 3 (R3)", Price: r3, Type: "Resistance"},
		{Name: "Support 3 (S3)", Price: s3, Type: "Support"},
	}
}

// CalculateExpectedMove calculates expected move from ATM straddle
func CalculateExpectedMove(market *types.MarketData, options []types.OptionData, expiry string) (float64, []types.Level) {
	var atmCall, atmPut float64
	minDiff := 1000000.0

	// Find ATM options
	for _, opt := range options {
		if opt.Expiry != expiry {
			continue
		}

		diff := math.Abs(opt.Strike - market.Price)
		if diff < minDiff {
			minDiff = diff
			atmCall = 0
			atmPut = 0
		}
		if diff == minDiff {
			mid := (opt.Bid + opt.Ask) / 2
			if opt.Type == "C" {
				atmCall = mid
			} else if opt.Type == "P" {
				atmPut = mid
			}
		}
	}

	expectedMove := atmCall + atmPut
	sd1High := market.Price + expectedMove
	sd1Low := market.Price - expectedMove
	sd2High := market.Price + 2*expectedMove
	sd2Low := market.Price - 2*expectedMove

	levels := []types.Level{
		{Name: "Expected Move High (1SD)", Price: sd1High, Type: "Resistance"},
		{Name: "Expected Move Low (1SD)", Price: sd1Low, Type: "Support"},
		{Name: "2SD High", Price: sd2High, Type: "Resistance"},
		{Name: "2SD Low", Price: sd2Low, Type: "Support"},
		{Name: "Current Price", Price: market.Price, Type: "Neutral"},
	}

	return expectedMove, levels
}

// CalculateMaxPain calculates maximum pain strike price
func CalculateMaxPain(options []types.OptionData, expiry string) float64 {
	if len(options) == 0 {
		return 0
	}

	// Group by strike
	strikeMap := make(map[float64][]types.OptionData)
	uniqueStrikes := make(map[float64]bool)

	for _, opt := range options {
		if opt.Expiry != expiry {
			continue
		}
		strikeMap[opt.Strike] = append(strikeMap[opt.Strike], opt)
		uniqueStrikes[opt.Strike] = true
	}

	if len(strikeMap) == 0 {
		return 0
	}

	minPain := -1.0
	maxPainStrike := 0.0

	// Calculate pain for each strike
	for candidatePrice := range uniqueStrikes {
		totalPain := 0.0
		for strike, opts := range strikeMap {
			for _, opt := range opts {
				intrinsicValue := 0.0
				if opt.Type == "C" {
					if candidatePrice > strike {
						intrinsicValue = candidatePrice - strike
					}
				} else {
					if candidatePrice < strike {
						intrinsicValue = strike - candidatePrice
					}
				}
				totalPain += intrinsicValue * opt.OpenInterest
			}
		}

		if minPain == -1.0 || totalPain < minPain {
			minPain = totalPain
			maxPainStrike = candidatePrice
		}
	}

	return maxPainStrike
}

// CalculateWalls finds call and put walls (highest OI)
func CalculateWalls(options []types.OptionData, expiry string) (float64, float64) {
	maxCallOI := -1.0
	callWall := 0.0
	maxPutOI := -1.0
	putWall := 0.0

	for _, opt := range options {
		if opt.Expiry != expiry {
			continue
		}

		if opt.Type == "C" {
			if opt.OpenInterest > maxCallOI {
				maxCallOI = opt.OpenInterest
				callWall = opt.Strike
			}
		} else if opt.Type == "P" {
			if opt.OpenInterest > maxPutOI {
				maxPutOI = opt.OpenInterest
				putWall = opt.Strike
			}
		}
	}

	return callWall, putWall
}

// AnalyzeVIXContext analyzes VIX relative to historical data
func AnalyzeVIXContext(currentVIX float64, history []types.HistoricalData) types.VIXContext {
	if len(history) < 20 {
		return types.VIXContext{Label: "N/A", Color: "gray", Desc: "Not enough data"}
	}

	sum := 0.0
	count := 0
	start := len(history) - 20
	for i := start; i < len(history); i++ {
		sum += history[i].Close
		count++
	}
	sma := sum / float64(count)

	ratio := currentVIX / sma

	if ratio < 0.9 {
		return types.VIXContext{
			Label: "Low",
			Color: "green",
			Desc:  fmt.Sprintf("VIX is %.1f%% below its 20-day average (%.2f). Complacency.", (1-ratio)*100, sma),
		}
	} else if ratio > 1.15 {
		return types.VIXContext{
			Label: "Elevated",
			Color: "red",
			Desc:  fmt.Sprintf("VIX is %.1f%% above its 20-day average (%.2f). Fear is rising.", (ratio-1)*100, sma),
		}
	}
	return types.VIXContext{
		Label: "Normal",
		Color: "gray",
		Desc:  fmt.Sprintf("VIX is near its 20-day average (%.2f). Standard regime.", sma),
	}
}

// PrepareVIXHistory prepares VIX history for display
func PrepareVIXHistory(history []types.HistoricalData) []types.HistoricalData {
	var display []types.HistoricalData
	count := 0
	for i := len(history) - 1; i >= 0; i-- {
		display = append(display, history[i])
		count++
		if count >= 20 {
			break
		}
	}
	return display
}