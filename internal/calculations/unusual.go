package calculations

import (
	"fmt"
	"math"
	"option-info/internal/types"
	"sort"
	"time"
)

// AnalyzeUnusualActivity detects unusual options activity
func AnalyzeUnusualActivity(options []types.OptionData, marketPrice float64, selectedExpiry string) ([]types.UnusualOption, []types.UnusualOption, types.UnusualSentiment) {
	var allCalls []types.UnusualOption
	var allPuts []types.UnusualOption

	currentDate := time.Now().Format("2006-01-02")

	for _, opt := range options {
		if opt.Expiry > selectedExpiry || opt.Expiry < currentDate {
			continue
		}

		// 3SD filter
		em := marketPrice * 0.01
		limit := 3.0 * em
		if opt.Strike > marketPrice+limit || opt.Strike < marketPrice-limit {
			continue
		}

		unusual, reasons := isUnusual(opt, marketPrice)
		if unusual {
			ratio := 0.0
			if opt.OpenInterest > 0 {
				ratio = opt.Volume / opt.OpenInterest
			} else {
				ratio = opt.Volume
			}

			color := "gray"
			for _, r := range reasons {
				if r == "Vol > OI" {
					color = "green"
				} else if r == "Whale" {
					color = "red"
				}
			}

			item := types.UnusualOption{
				Expiry:     opt.Expiry,
				Strike:     opt.Strike,
				Volume:     opt.Volume,
				VolOIRatio: ratio,
				NotionalK:  calculateNotional(opt),
				Reasons:    reasons,
				BadgeColor: color,
			}

			if opt.Type == "C" {
				allCalls = append(allCalls, item)
			} else {
				allPuts = append(allPuts, item)
			}
		}
	}

	// Sort and limit results
	sort.Slice(allCalls, func(i, j int) bool {
		return allCalls[i].NotionalK > allCalls[j].NotionalK
	})
	sort.Slice(allPuts, func(i, j int) bool {
		return allPuts[i].NotionalK > allPuts[j].NotionalK
	})

	if len(allCalls) > 10 {
		allCalls = allCalls[:10]
	}
	if len(allPuts) > 10 {
		allPuts = allPuts[:10]
	}

	// Calculate sentiment
	sentiment := calculateUnusualSentiment(allCalls, allPuts)

	return allCalls, allPuts, sentiment
}

// isUnusual determines if an option has unusual activity
func isUnusual(opt types.OptionData, marketPrice float64) (bool, []string) {
	var reasons []string
	isUnusual := false

	// Volume greater than open interest
	if opt.Volume > 10 && opt.Volume > opt.OpenInterest {
		reasons = append(reasons, "Vol > OI")
		isUnusual = true
	}

	// High OTM volume
	isOTM := (opt.Type == "C" && opt.Strike > marketPrice*1.01) || (opt.Type == "P" && opt.Strike < marketPrice*0.99)
	if isOTM && opt.Volume > 100 {
		msg := "High OTM Vol"
		if opt.Volume > 1000 {
			msg = "Explosive OTM Vol"
		}
		reasons = append(reasons, msg)
		isUnusual = true
	}

	// Whale activity (high notional)
	notional := calculateNotional(opt)
	if notional > 250000 {
		reasons = append(reasons, "Whale")
		isUnusual = true
	}

	return isUnusual, reasons
}

// calculateNotional calculates notional value of option position
func calculateNotional(opt types.OptionData) float64 {
	midPrice := (opt.Bid + opt.Ask) / 2
	return midPrice * opt.Volume * 100
}

// calculateUnusualSentiment calculates overall unusual activity sentiment
func calculateUnusualSentiment(calls, puts []types.UnusualOption) types.UnusualSentiment {
	var totalCallNotional, totalPutNotional float64
	for _, c := range calls {
		totalCallNotional += c.NotionalK * 1000
	}
	for _, p := range puts {
		totalPutNotional += p.NotionalK * 1000
	}

	var sentiment types.UnusualSentiment
	sentiment.CallNotional = totalCallNotional
	sentiment.PutNotional = totalPutNotional

	total := totalCallNotional + totalPutNotional
	if total > 0 {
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
		sentiment.Analysis = fmt.Sprintf("Flow is mixed. Bulls ($%.1fM) and Bears ($%.1fM) are battling.", totalCallNotional/1000000, totalPutNotional/1000000)
	}

	if total == 0 {
		sentiment.Verdict = "Quiet"
		sentiment.Analysis = "No significant institutional activity detected."
	}

	return sentiment
}