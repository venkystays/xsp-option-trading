package calculations

import (
	"math"
	"option-info/internal/types"
)

// CalculateGammaFlip calculates the price where net gamma exposure flips sign
func CalculateGammaFlip(options []types.OptionData, market *types.MarketData, expiry string, T float64) float64 {
	if len(options) == 0 || market == nil || T <= 0 {
		return 0
	}

	r := 0.045 // Risk-free rate

	// Build options chain with Greeks
	var chain []OptionGreeks
	for _, opt := range options {
		if opt.Expiry != expiry {
			continue
		}

		midPrice := (opt.Bid + opt.Ask) / 2
		if midPrice <= 0 {
			continue
		}

		iv := ImpliedVolatility(midPrice, opt.Type, market.Price, opt.Strike, T, r)

		chain = append(chain, OptionGreeks{
			Strike:       opt.Strike,
			Type:         opt.Type,
			OpenInterest: opt.OpenInterest,
			IV:           iv,
		})
	}

	if len(chain) == 0 {
		return 0
	}

	// Function to calculate net gamma exposure at a given price
	calcNetGEX := func(S float64) float64 {
		totalGEX := 0.0
		for _, opt := range chain {
			gamma := CalculateGamma(S, opt.Strike, T, r, opt.IV)
			gex := gamma * opt.OpenInterest * 100 * S

			if opt.Type == "P" {
				totalGEX += gex
			} else {
				totalGEX -= gex
			}
		}
		return totalGEX
	}

	// Use bisection method to find gamma flip point
	low := market.Price * 0.8
	high := market.Price * 1.2

	for iter := 0; iter < 50; iter++ {
		mid := (low + high) / 2
		gexMid := calcNetGEX(mid)

		if math.Abs(gexMid) < 1.0 {
			return mid
		}

		gexLow := calcNetGEX(low)
		if gexLow*gexMid < 0 {
			high = mid
		} else {
			low = mid
		}
	}

	return (low + high) / 2
}

// OptionGreeks represents option with calculated Greeks
type OptionGreeks struct {
	Strike       float64
	Type         string
	OpenInterest float64
	IV           float64
}

// CalculateNetGammaExposure calculates total gamma exposure at current price
func CalculateNetGammaExposure(options []types.OptionData, market *types.MarketData, expiry string, T float64) float64 {
	if len(options) == 0 || market == nil || T <= 0 {
		return 0
	}

	r := 0.045
	totalGEX := 0.0

	for _, opt := range options {
		if opt.Expiry != expiry {
			continue
		}

		midPrice := (opt.Bid + opt.Ask) / 2
		if midPrice <= 0 {
			continue
		}

		iv := ImpliedVolatility(midPrice, opt.Type, market.Price, opt.Strike, T, r)
		gamma := CalculateGamma(market.Price, opt.Strike, T, r, iv)
		gex := gamma * opt.OpenInterest * 100 * market.Price

		if opt.Type == "P" {
			totalGEX += gex
		} else {
			totalGEX -= gex
		}
	}

	return totalGEX
}

// CalculateGammaProfile calculates gamma exposure across price range
func CalculateGammaProfile(options []types.OptionData, market *types.MarketData, expiry string, T float64, priceRange float64, steps int) []GammaProfilePoint {
	if len(options) == 0 || market == nil || T <= 0 || steps <= 0 {
		return nil
	}

	r := 0.045
	lowPrice := market.Price * (1 - priceRange)
	highPrice := market.Price * (1 + priceRange)
	stepSize := (highPrice - lowPrice) / float64(steps)

	var profile []GammaProfilePoint

	// Build options chain with Greeks
	var chain []OptionGreeks
	for _, opt := range options {
		if opt.Expiry != expiry {
			continue
		}

		midPrice := (opt.Bid + opt.Ask) / 2
		if midPrice <= 0 {
			continue
		}

		iv := ImpliedVolatility(midPrice, opt.Type, market.Price, opt.Strike, T, r)

		chain = append(chain, OptionGreeks{
			Strike:       opt.Strike,
			Type:         opt.Type,
			OpenInterest: opt.OpenInterest,
			IV:           iv,
		})
	}

	// Calculate gamma at each price point
	for i := 0; i <= steps; i++ {
		price := lowPrice + float64(i)*stepSize
		totalGEX := 0.0

		for _, opt := range chain {
			gamma := CalculateGamma(price, opt.Strike, T, r, opt.IV)
			gex := gamma * opt.OpenInterest * 100 * price

			if opt.Type == "P" {
				totalGEX += gex
			} else {
				totalGEX -= gex
			}
		}

		profile = append(profile, GammaProfilePoint{
			Price: price,
			GEX:   totalGEX,
		})
	}

	return profile
}

// GammaProfilePoint represents gamma exposure at a specific price
type GammaProfilePoint struct {
	Price float64
	GEX   float64
}