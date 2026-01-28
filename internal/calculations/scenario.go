package calculations

import (
	"fmt"
	"math"
	"option-info/internal/types"
)

// AnalyzeScenario performs comprehensive market scenario analysis
func AnalyzeScenario(price, gammaFlip, maxPain, pcr, rsi, dpp float64, sentiment types.UnusualSentiment) types.Scenario {
	var s types.Scenario
	s.RSI = rsi

	// RSI State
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

	// PCR State
	pcrLag := "Neut"
	if pcr > 1.0 {
		pcrLag = "> 1.0"
	} else if pcr < 0.7 {
		pcrLag = "< 0.7"
	}

	// DPP Relation
	dppLag := ""
	diff := (price - dpp) / dpp
	if math.Abs(diff) <= 0.002 {
		dppLag = "AT"
	} else if price > dpp {
		dppLag = "BELOW"
	} else {
		dppLag = "ABOVE"
	}

	// Price condition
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
	s.PCRState = fmt.Sprintf("%.2f", pcr)

	// Scenario mapping
	key := cond + "|" + pcrLag + "|" + rsiLag + "|" + dppLag

	switch key {
	case "P < GF < MP|> 1.0|< 30|BELOW":
		s.Action = "Violent Squeeze Up"
		s.Strategy = "Sell Put Credit Spread"
		s.Mechanics = "Squeeze Setup. Overcrowded shorts meeting a massive dark pool floor."
		s.Color = "green"
	case "P < GF < MP|> 1.0|Neut|ABOVE":
		s.Action = "Volatile Chop"
		s.Strategy = "Sell Put Credit Spread (Wide)"
		s.Mechanics = "Put holders want a rally, but the dark pool ceiling prevents a breakout."
		s.Color = "amber"
	case "P < GF < MP|< 0.7|Neut|ABOVE":
		s.Action = "Crash Continues"
		s.Strategy = "Sell Call Credit Spread"
		s.Mechanics = "Falling Knife. No one is hedging and whales are selling above."
		s.Color = "red"
	case "P < GF < MP|< 0.7|< 30|AT":
		s.Action = "Weak Bounce -> New Lows"
		s.Strategy = "Sell Call Credit Spread"
		s.Mechanics = "Dark pool is providing temporary support, but the Gamma regime is too bearish."
		s.Color = "red"
	case "P < MP < GF|> 1.0|< 30|BELOW":
		s.Action = "Aggressive Rally to MP"
		s.Strategy = "Sell Put Credit Spread"
		s.Mechanics = "'Triple Support': Oversold, Put-heavy, and Dark Pool floor."
		s.Color = "green"
	case "P < MP < GF|< 0.7|Neut|ABOVE":
		s.Action = "Grind Lower (No Mercy)"
		s.Strategy = "Sell Call Credit Spread"
		s.Mechanics = "Institutional selling above overrides the Max Pain magnet."
		s.Color = "red"
	case "MP < P < GF|> 1.0|Neut|BELOW":
		s.Action = "Fake Breakdown"
		s.Strategy = "Sell Put Credit Spread"
		s.Mechanics = "Bear Trap. Dark pool floor prevents a drop to Max Pain."
		s.Color = "amber"
	case "MP < P < GF|< 0.7|Neut|ABOVE":
		s.Action = "Fast Drop to Max Pain"
		s.Strategy = "Sell Call Credit Spread"
		s.Mechanics = "The Flush. Dark pool ceiling confirms the Gamma Flip resistance."
		s.Color = "red"
	case "GF < P < MP|> 1.0|Neut|BELOW":
		s.Action = "Steady Grind Up"
		s.Strategy = "Sell Put Credit Spread"
		s.Mechanics = "Dealer hedging + Whale buying = High probability trend."
		s.Color = "green"
	case "GF < P < MP|> 1.0|> 70|AT":
		s.Action = "Pause / Bull Flag"
		s.Strategy = "Iron Condor (Delta Neutral)"
		s.Mechanics = "Overbought, but the dark pool level is holding as new support."
		s.Color = "blue"
	case "GF < P < MP|< 0.7|> 70|ABOVE":
		s.Action = "Sideways / Distribution"
		s.Strategy = "Iron Condor / Bearish Skew"
		s.Mechanics = "Retail is euphoric, but Whales are selling into the strength."
		s.Color = "gray"
	case "MP < GF < P|> 1.0|> 70|BELOW":
		s.Action = "Float Higher"
		s.Strategy = "Sell Put Credit Spread"
		s.Mechanics = "The Melt Up. Whales moving their floor up supports the trend."
		s.Color = "green"
	case "MP < GF < P|< 0.7|> 70|ABOVE":
		s.Action = "Sharp Correction Risk"
		s.Strategy = "Sell Call Credit Spread"
		s.Mechanics = "'Air Pocket' below. No hedging and Whales exiting above."
		s.Color = "red"
	case "GF < MP < P|> 1.0|Neut|AT":
		s.Action = "Pinned (Vol Crush)"
		s.Strategy = "Iron Condor / Butterfly"
		s.Mechanics = "Price trapped between Max Pain and Dark Pool."
		s.Color = "gray"
	case "GF < MP < P|< 0.7|Neut|ABOVE":
		s.Action = "Slow Drift to Max Pain"
		s.Strategy = "Sell Call Credit Spread"
		s.Mechanics = "Dark pool ceiling confirms the drift toward Max Pain."
		s.Color = "blue"
	case "GF < MP < P|< 0.7|> 70|ABOVE":
		s.Action = "Slow Bleed / Rollover"
		s.Strategy = "Sell Call Credit Spread"
		s.Mechanics = "Maximum distribution. Retail buying, Whales selling."
		s.Color = "amber"
	default:
		s.Action = "Mixed Signals"
		s.Strategy = "Wait for Confirmation"
		s.Mechanics = fmt.Sprintf("Factors do not align with a prime setup (PCR: %s, RSI: %s).", pcrLag, rsiLag)
		s.Color = "gray"
	}

	// Add sentiment context
	techBullish := s.Color == "green"
	techBearish := s.Color == "red"
	sentimentBullish := sentiment.Verdict == "Bullish"
	sentimentBearish := sentiment.Verdict == "Bearish"

	if sentiment.Verdict != "Quiet" && sentiment.Verdict != "Neutral" {
		if techBullish && sentimentBullish {
			s.Mechanics += "\n\nSmart Money Aligning: Whales are also betting on upside."
		} else if techBearish && sentimentBearish {
			s.Mechanics += "\n\nSmart Money Aligning: Whales are heavily short/hedging."
		} else if techBullish && sentimentBearish {
			s.Mechanics += "\n\nSmart Money Divergence: While technicals look bullish, big money is positioning for a drop."
		} else if techBearish && sentimentBullish {
			s.Mechanics += "\n\nSmart Money Divergence: Technicals are bearish, but whales are buying calls."
		}
	}

	return s
}

// CalculateSkew analyzes volatility skew
func CalculateSkew(options []types.OptionData, spotPrice float64, selectedExpiry string) types.SkewResult {
	targetPutStrike := spotPrice * 0.95
	targetCallStrike := spotPrice * 1.05

	var putIV, callIV float64
	minPutDiff := math.MaxFloat64
	minCallDiff := math.MaxFloat64

	for _, opt := range options {
		if opt.Expiry != selectedExpiry {
			continue
		}

		if opt.Type == "P" {
			diff := math.Abs(opt.Strike - targetPutStrike)
			if opt.IV > 0 && diff < minPutDiff {
				minPutDiff = diff
				putIV = opt.IV
			}
		}

		if opt.Type == "C" {
			diff := math.Abs(opt.Strike - targetCallStrike)
			if opt.IV > 0 && diff < minCallDiff {
				minCallDiff = diff
				callIV = opt.IV
			}
		}
	}

	if putIV == 0 || callIV == 0 {
		return types.SkewResult{Type: "N/A", Color: "gray"}
	}

	skew := putIV - callIV
	res := types.SkewResult{Value: skew}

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

	// Add expiry label
	if len(selectedExpiry) >= 10 {
		if t, err := time.Parse("2006-01-02", selectedExpiry); err == nil {
			res.ExpiryLabel = t.Format("Jan 02")
		}
	}

	return res
}