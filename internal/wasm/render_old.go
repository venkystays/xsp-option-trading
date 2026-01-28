//go:build js && wasm

package wasm

import (
	"fmt"
	"strings"
)

// RenderPrice renders the XSP price card
func RenderPrice(price string) string {
	return fmt.Sprintf(`
		<h3 style="margin-top: 0; font-size: 1.25rem; margin-bottom: 0.5rem;">XSP Price</h3>
		<p style="font-size: 2rem; font-weight: 700; color: var(--primary-color); margin: 0;">%s</p>
		<p style="color: #666; line-height: 1.6; margin-top: 0.5rem;">
			Source: <a href="https://finance.yahoo.com/quote/%%5EXSP" target="_blank"
				style="color: var(--primary-color); text-decoration: none;">Yahoo Finance</a>
		</p>
	`, price)
}

// VIXContext holds VIX analysis data
type VIXContext struct {
	Label string
	Color string
	Desc  string
}

// HistoricalData represents a single historical data point
type HistoricalData struct {
	Date  string
	Close float64
}

// RenderVIX renders the VIX level card
func RenderVIX(vix string, ctx VIXContext, history []HistoricalData) string {
	var historyRows strings.Builder
	for _, h := range history {
		historyRows.WriteString(fmt.Sprintf(`
			<tr style="border-bottom: 1px solid rgba(255, 255, 255, 0.05);">
				<td style="padding: 0.25rem;">%s</td>
				<td style="padding: 0.25rem; text-align: right;">%.2f</td>
			</tr>
		`, h.Date, h.Close))
	}

	return fmt.Sprintf(`
		<h3 style="margin-top: 0; font-size: 1.25rem; margin-bottom: 0.5rem;">VIX Level</h3>
		<div style="display: flex; align-items: baseline; gap: 0.5rem;">
			<p style="font-size: 2rem; font-weight: 700; color: var(--accent-color); margin: 0;">%s</p>
			<span class="badge badge-%s">%s</span>
		</div>
		<p style="color: #666; font-size: 0.875rem; margin-top: 0.25rem; line-height: 1.4;">
			%s
		</p>
		<div style="margin-top: 1rem; max-height: 200px; overflow-y: auto;">
			<table style="width: 100%%; border-collapse: collapse; color: #333; font-size: 0.85rem;">
				<thead>
					<tr style="border-bottom: 1px solid rgba(255, 255, 255, 0.1);">
						<th style="padding: 0.25rem; text-align: left;">Date</th>
						<th style="padding: 0.25rem; text-align: right;">Close</th>
					</tr>
				</thead>
				<tbody>%s</tbody>
			</table>
		</div>
		<p style="color: #666; line-height: 1.6; margin-top: 0.5rem; font-size: 0.8rem;">
			Source: <a href="https://finance.yahoo.com/quote/%%5EVIX" target="_blank"
				style="color: var(--accent-color); text-decoration: none;">Yahoo Finance</a>
		</p>
	`, vix, ctx.Color, ctx.Label, ctx.Desc, historyRows.String())
}

// PCRResult holds put/call ratio data
type PCRResult struct {
	Date    string
	PCR     float64
	CallVol float64
	PutVol  float64
}

// RenderPCR renders the put/call ratio table
func RenderPCR(pcrs []PCRResult) string {
	var rows strings.Builder
	for _, p := range pcrs {
		rows.WriteString(fmt.Sprintf(`
			<tr style="border-bottom: 1px solid rgba(255, 255, 255, 0.05);">
				<td style="padding: 0.25rem;">%s</td>
				<td style="padding: 0.25rem; text-align: right; font-weight: bold; color: var(--accent-color);">%.2f</td>
				<td style="padding: 0.25rem; text-align: right;">%.0f</td>
				<td style="padding: 0.25rem; text-align: right;">%.0f</td>
			</tr>
		`, p.Date, p.PCR, p.CallVol, p.PutVol))
	}

	return fmt.Sprintf(`
		<h3 style="margin-top: 0; font-size: 1.25rem; margin-bottom: 0.5rem;">Put/Call Ratio (Range)</h3>
		<div style="overflow-x: auto;">
			<table style="width: 100%%; border-collapse: collapse; color: #333;">
				<thead>
					<tr style="border-bottom: 1px solid rgba(255, 255, 255, 0.1);">
						<th style="padding: 0.25rem; text-align: left;">Date</th>
						<th style="padding: 0.25rem; text-align: right;">PCR</th>
						<th style="padding: 0.25rem; text-align: right;">Call Vol</th>
						<th style="padding: 0.25rem; text-align: right;">Put Vol</th>
					</tr>
				</thead>
				<tbody>%s</tbody>
			</table>
		</div>
		<p style="color: #666; line-height: 1.6; margin-top: 1rem; font-size: 0.875rem;">
			Source: <a href="https://www.cboe.com/delayed_quotes/xsp/quote_table" target="_blank"
				style="color: var(--accent-color); text-decoration: none;">CBOE</a>
		</p>
	`, rows.String())
}

// Level represents a price level
type Level struct {
	Name        string
	Price       float64
	Type        string
	Description string
	Badge       string
	BadgeColor  string
}

// RenderLevels renders the expected move and levels table
func RenderLevels(levels []Level) string {
	var rows strings.Builder
	for _, l := range levels {
		textClass := ""
		if l.Type == "Resistance" {
			textClass = "text-resistance"
		} else if l.Type == "Support" {
			textClass = "text-support"
		}

		bgClass := "bg-neutral"
		if l.Type == "Resistance" {
			bgClass = "bg-resistance"
		} else if l.Type == "Support" {
			bgClass = "bg-support"
		}

		badge := ""
		if l.Badge != "" {
			badge = fmt.Sprintf(`<span class="badge badge-%s">%s</span>`, l.BadgeColor, l.Badge)
		}

		rows.WriteString(fmt.Sprintf(`
			<tr style="border-bottom: 1px solid rgba(255, 255, 255, 0.05);">
				<td style="padding: 0.25rem 0.5rem; white-space: nowrap; width: 1%%;" class="%s">
					%s %s
				</td>
				<td style="padding: 0.25rem 0.5rem; text-align: right; font-weight: bold;" class="%s">%.2f</td>
				<td style="padding: 0.25rem 0.5rem; text-align: right;">
					<span style="padding: 0.2rem 0.4rem; border-radius: 9999px; font-size: 0.7rem; font-weight: bold;" class="%s">%s</span>
				</td>
			</tr>
		`, textClass, l.Name, badge, textClass, l.Price, bgClass, l.Type))
	}

	return fmt.Sprintf(`
		<h3 style="margin-top: 0; font-size: 1.25rem; margin-bottom: 0.5rem;">Expected Move & Levels</h3>
		<div>
			<table style="width: 100%%; border-collapse: collapse; color: #333; font-size: 0.9rem;">
				<thead>
					<tr style="border-bottom: 1px solid rgba(255, 255, 255, 0.1);">
						<th style="padding: 0.25rem 0.5rem; text-align: left; white-space: nowrap; width: 1%%;">Level</th>
						<th style="padding: 0.25rem 0.5rem; text-align: right;">Price</th>
						<th style="padding: 0.25rem 0.5rem; text-align: right;">Type</th>
					</tr>
				</thead>
				<tbody>%s</tbody>
			</table>
		</div>
		<p style="color: #666; line-height: 1.6; margin-top: 1rem; font-size: 0.875rem;">
			Source:
			<a href="https://finance.yahoo.com/quote/%%5EXSP" target="_blank"
				style="color: var(--primary-color); text-decoration: none;">Yahoo Finance</a> &amp;
			<a href="https://www.cboe.com/delayed_quotes/xsp/quote_table" target="_blank"
				style="color: var(--accent-color); text-decoration: none;">CBOE</a>
		</p>
	`, rows.String())
}

// Scenario holds market scenario analysis
type Scenario struct {
	Condition string
	PCRState  string
	Mechanics string
	Action    string
	Strategy  string
	RSI       float64
	RSIState  string
	Color     string
}

// SkewResult holds volatility skew data
type SkewResult struct {
	Value       float64
	Type        string
	Color       string
	ExpiryLabel string
}

// RenderScenario renders the market scenario card
func RenderScenario(s Scenario, skew SkewResult) string {
	skewColor := "rgba(255,255,255,0.9)"
	if skew.Color == "red" {
		skewColor = "#ef4444"
	} else if skew.Color == "green" {
		skewColor = "#22c55e"
	}

	return fmt.Sprintf(`
		<h3 style="margin-top: 0; font-size: 1.25rem; margin-bottom: 0.5rem;">Market Scenario</h3>
		<div style="display: grid; grid-template-columns: 1fr 1fr 1fr 1fr; gap: 1rem 1rem;">
			<div>
				<span style="font-size: 0.875rem; color: #666; display: block; margin-bottom: 0.25rem;">Condition</span>
				<span style="font-size: 0.95rem; font-weight: 600;">%s</span>
			</div>
			<div>
				<span style="font-size: 0.875rem; color: #666; display: block; margin-bottom: 0.25rem;">PCR State</span>
				<span style="font-size: 0.95rem; font-weight: 600;">%s</span>
			</div>
			<div>
				<span style="font-size: 0.875rem; color: #666; display: block; margin-bottom: 0.25rem;">Momentum (RSI)</span>
				<span style="font-size: 0.95rem; font-weight: 600;">
					%.2f
					<span style="font-size: 0.8rem; opacity: 0.7; font-weight: 400;">(%s)</span>
				</span>
			</div>
			<div>
				<span style="font-size: 0.875rem; color: #666; display: block; margin-bottom: 0.25rem;">Vol Skew <span style="opacity: 0.7; font-weight: 400; font-size: 0.8rem;">(%s)</span></span>
				<span style="font-size: 0.95rem; font-weight: 600; color: %s;">
					%s
					<span style="font-size: 0.8rem; opacity: 0.7; font-weight: 400; display: block;">%.2f</span>
				</span>
			</div>
			<div style="grid-column: span 4;">
				<span style="font-size: 0.875rem; color: #666; display: block; margin-bottom: 0.25rem;">Why? (The Mechanics)</span>
				<span style="font-size: 0.95rem; font-weight: 500; line-height: 1.4; display: block; white-space: pre-line;">%s</span>
			</div>
			<div style="grid-column: span 4;">
				<div style="display: flex; gap: 1rem;">
					<div style="flex: 1;">
						<span style="font-size: 0.875rem; color: #666; display: block; margin-bottom: 0.25rem;">Action (The Move)</span>
						<span style="font-size: 1.1rem; font-weight: 700;">%s</span>
					</div>
					<div style="flex: 1; border-left: 1px solid rgba(255,255,255,0.1); padding-left: 1rem;">
						<span style="font-size: 0.875rem; color: #666; display: block; margin-bottom: 0.25rem;">Strategy (The Play)</span>
						<span style="font-size: 1.1rem; font-weight: 700; color: #fbbf24;">%s</span>
					</div>
				</div>
			</div>
		</div>
	`, s.Condition, s.PCRState, s.RSI, s.RSIState, skew.ExpiryLabel, skewColor, skew.Type, skew.Value, s.Mechanics, s.Action, s.Strategy)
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

// UnusualSentiment holds sentiment analysis
type UnusualSentiment struct {
	Verdict      string
	Analysis     string
	CallNotional float64
	PutNotional  float64
	Score        float64
}

// RenderUnusual renders the unusual options activity section
func RenderUnusual(calls, puts []UnusualOption, sentiment UnusualSentiment, selectedExpiry string) string {
	// Sentiment badge
	sentimentBadge := `<span class="badge" style="background: rgba(148, 163, 184, 0.2); color: #666; border: 1px solid rgba(148, 163, 184, 0.3); font-size: 0.9rem;">NEUTRAL</span>`
	if sentiment.Verdict == "Bullish" {
		sentimentBadge = `<span class="badge badge-green" style="font-size: 0.9rem;">BULLISH</span>`
	} else if sentiment.Verdict == "Bearish" {
		sentimentBadge = `<span class="badge badge-red" style="font-size: 0.9rem;">BEARISH</span>`
	} else if sentiment.Verdict == "Quiet" {
		sentimentBadge = `<span class="badge" style="background: rgba(148, 163, 184, 0.2); color: #666; border: 1px solid rgba(148, 163, 184, 0.3); font-size: 0.9rem;">QUIET</span>`
	}

	// Sentiment bar
	total := sentiment.CallNotional + sentiment.PutNotional
	barContent := `<div style="width: 100%; background: #475569;"></div>`
	if total > 0 {
		callPct := (sentiment.CallNotional / total) * 100
		barContent = fmt.Sprintf(`
			<div style="width: %.1f%%; background: #4ade80;"></div>
			<div style="flex: 1; background: #f87171;"></div>
		`, callPct)
	}

	// Render calls table
	callsHTML := renderOptionsTable(calls, "Calls", "#4ade80")
	putsHTML := renderOptionsTable(puts, "Puts", "#f87171")

	return fmt.Sprintf(`
		<h3 style="margin-top: 0; font-size: 1.25rem; margin-bottom: 0.5rem;">Unusual Options Activity</h3>
		<p style="color: #666; font-size: 0.8rem; margin-top: -0.5rem; margin-bottom: 1rem;">
			Tracking large volume and aggressive positioning up to %s. Sorted by Notional Value (Top 10).
		</p>
		<div style="background: rgba(255,255,255,0.05); border-radius: 0.5rem; padding: 1rem; margin-bottom: 1rem; border: 1px solid rgba(255,255,255,0.1);">
			<div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 0.5rem;">
				<h4 style="margin: 0; font-size: 1rem; color: #333;">Smart Money Sentiment</h4>
				%s
			</div>
			<p style="margin: 0 0 0.75rem 0; font-size: 0.85rem; color: #555; line-height: 1.5;">
				%s
			</p>
			<div style="height: 6px; background: #334155; border-radius: 3px; overflow: hidden; display: flex;">
				%s
			</div>
			<div style="display: flex; justify-content: space-between; margin-top: 0.25rem; font-size: 0.75rem; color: #888;">
				<span>Calls: $%.1fM</span>
				<span>Puts: $%.1fM</span>
			</div>
		</div>
		<div style="display: grid; grid-template-columns: 1fr; gap: 1rem;">
			%s
			%s
		</div>
	`, selectedExpiry, sentimentBadge, sentiment.Analysis, barContent, sentiment.CallNotional/1000000, sentiment.PutNotional/1000000, putsHTML, callsHTML)
}

func renderOptionsTable(options []UnusualOption, title, color string) string {
	var rows strings.Builder
	if len(options) == 0 {
		rows.WriteString(fmt.Sprintf(`
			<tr>
				<td colspan="6" style="text-align: center; padding: 1rem; color: #888;">No unusual %s</td>
			</tr>
		`, strings.ToLower(title)))
	} else {
		for _, opt := range options {
			var badges strings.Builder
			for _, r := range opt.Reasons {
				badges.WriteString(fmt.Sprintf(`<span class="badge badge-%s" style="margin-right: 0.25rem;">%s</span>`, opt.BadgeColor, r))
			}
			rows.WriteString(fmt.Sprintf(`
				<tr style="border-bottom: 1px solid rgba(255, 255, 255, 0.05);">
					<td style="padding: 0.25rem; white-space: nowrap;">%s</td>
					<td style="padding: 0.25rem; text-align: right; font-weight: bold;">%.1f</td>
					<td style="padding: 0.25rem; text-align: right;">%.0f</td>
					<td style="padding: 0.25rem; text-align: right; color: #fbbf24; font-weight: bold;">%.1fx</td>
					<td style="padding: 0.25rem; text-align: right;">$%.0fk</td>
					<td style="padding: 0.25rem;">%s</td>
				</tr>
			`, opt.Expiry, opt.Strike, opt.Volume, opt.VolOIRatio, opt.NotionalK, badges.String()))
		}
	}

	return fmt.Sprintf(`
		<div>
			<h4 style="margin: 0 0 0.5rem 0; color: %s;">%s</h4>
			<div style="overflow-x: auto;">
				<table style="width: 100%%; border-collapse: collapse; color: #333; font-size: 0.8rem;">
					<thead>
						<tr style="border-bottom: 1px solid rgba(255, 255, 255, 0.1);">
							<th style="padding: 0.25rem; text-align: left;">Expiry</th>
							<th style="padding: 0.25rem; text-align: right;">Strike</th>
							<th style="padding: 0.25rem; text-align: right;">Vol</th>
							<th style="padding: 0.25rem; text-align: right;">V/OI</th>
							<th style="padding: 0.25rem; text-align: right;">$Not.</th>
							<th style="padding: 0.25rem; text-align: left;">Notes</th>
						</tr>
					</thead>
					<tbody>%s</tbody>
				</table>
			</div>
		</div>
	`, color, title, rows.String())
}

// EconomicEvent represents an economic event
type EconomicEvent struct {
	Date        string
	Time        string
	Event       string
	Importance  string
	Description string
}

// RenderEvents renders the economic events table
func RenderEvents(events []EconomicEvent, selectedExpiry string) string {
	if len(events) == 0 {
		return fmt.Sprintf(`
			<h3 style="margin-top: 0; font-size: 1.25rem; margin-bottom: 0.5rem;">Upcoming Impact Events</h3>
			<p style="color: #666; font-size: 0.8rem; margin-top: -0.5rem; margin-bottom: 1rem;">
				High-impact economic events through %s that could influence XSP volatility.
			</p>
			<div style="text-align: center; padding: 2rem; background: rgba(255,255,255,0.03); border-radius: 0.5rem; border: 1px dashed rgba(255,255,255,0.1);">
				<p style="color: #888; margin: 0; font-size: 0.95rem;">
					No significant economic events scheduled through %s
				</p>
			</div>
		`, selectedExpiry, selectedExpiry)
	}

	var rows strings.Builder
	for _, e := range events {
		earningsBadge := ""
		if strings.Contains(e.Event, "Earnings") {
			earningsBadge = `<span class="badge" style="background: rgba(96, 165, 250, 0.2); color: #60a5fa; border: 1px solid rgba(96, 165, 250, 0.3); font-size: 0.75rem; margin-left: 0;">EARNINGS</span>`
		}

		impBadge := `<span class="badge" style="background: rgba(148, 163, 184, 0.2); color: #666; border: 1px solid rgba(148, 163, 184, 0.3); font-size: 0.85rem;">LOW</span>`
		if e.Importance == "High" {
			impBadge = `<span class="badge badge-red" style="font-size: 0.85rem;">HIGH</span>`
		} else if e.Importance == "Medium" {
			impBadge = `<span class="badge" style="background: rgba(251, 191, 36, 0.2); color: #fbbf24; border: 1px solid rgba(251, 191, 36, 0.3); font-size: 0.85rem;">MEDIUM</span>`
		}

		rows.WriteString(fmt.Sprintf(`
			<tr style="border-bottom: 1px solid rgba(255, 255, 255, 0.05);">
				<td style="padding: 0.5rem; white-space: nowrap;">%s</td>
				<td style="padding: 0.5rem; white-space: nowrap; color: #666;">%s</td>
				<td style="padding: 0.5rem;">
					<div style="font-weight: 600; display: flex; align-items: center; gap: 0.5rem; flex-wrap: wrap;">
						%s %s
					</div>
					<div style="font-size: 0.8rem; color: #666; margin-top: 0.25rem;">%s</div>
				</td>
				<td style="padding: 0.5rem;">%s</td>
			</tr>
		`, e.Date, e.Time, e.Event, earningsBadge, e.Description, impBadge))
	}

	return fmt.Sprintf(`
		<h3 style="margin-top: 0; font-size: 1.25rem; margin-bottom: 0.5rem;">Upcoming Impact Events</h3>
		<p style="color: #666; font-size: 0.8rem; margin-top: -0.5rem; margin-bottom: 1rem;">
			High-impact economic events through %s that could influence XSP volatility.
		</p>
		<div style="overflow-x: auto;">
			<table style="width: 100%%; border-collapse: collapse; color: #333; font-size: 0.9rem;">
				<thead>
					<tr style="border-bottom: 1px solid rgba(255, 255, 255, 0.1);">
						<th style="padding: 0.5rem; text-align: left;">Date</th>
						<th style="padding: 0.5rem; text-align: left;">Time</th>
						<th style="padding: 0.5rem; text-align: left;">Event</th>
						<th style="padding: 0.5rem; text-align: left;">Impact</th>
					</tr>
				</thead>
				<tbody>%s</tbody>
			</table>
		</div>
	`, selectedExpiry, rows.String())
}

// RenderExpirationOptions renders the expiration dropdown options
func RenderExpirationOptions(expiries []string, selected string) string {
	var options strings.Builder
	for _, exp := range expiries {
		selectedAttr := ""
		if exp == selected {
			selectedAttr = " selected"
		}
		options.WriteString(fmt.Sprintf(`<option value="%s"%s>%s</option>`, exp, selectedAttr, exp))
	}
	return options.String()
}

// RenderLoading renders a loading spinner
func RenderLoading() string {
	return `
		<div style="display: flex; justify-content: center; align-items: center; padding: 2rem;">
			<div style="border: 3px solid #f3f3f3; border-top: 3px solid var(--primary-color); border-radius: 50%; width: 40px; height: 40px; animation: spin 1s linear infinite;"></div>
		</div>
		<style>
			@keyframes spin {
				0% { transform: rotate(0deg); }
				100% { transform: rotate(360deg); }
			}
		</style>
	`
}

// RenderError renders an error message
func RenderError(msg string) string {
	return fmt.Sprintf(`
		<div style="padding: 1rem; background: rgba(239, 68, 68, 0.1); border: 1px solid rgba(239, 68, 68, 0.3); border-radius: 0.5rem; color: #ef4444;">
			<strong>Error:</strong> %s
		</div>
	`, msg)
}

// DIXResult holds DIX/GEX data
type DIXResult struct {
	Date string
	DIX  float64
	GEX  float64
}

// RenderDarkPool renders the dark pool section
func RenderDarkPool(dix DIXResult) string {
	dixColor := "#666"
	dixLabel := "Neutral"
	if dix.DIX > 0.45 {
		dixColor = "#4ade80"
		dixLabel = "Bullish"
	} else if dix.DIX < 0.40 {
		dixColor = "#f87171"
		dixLabel = "Bearish"
	}

	gexColor := "#666"
	gexLabel := "Neutral"
	if dix.GEX > 0 {
		gexColor = "#4ade80"
		gexLabel = "Positive"
	} else if dix.GEX < 0 {
		gexColor = "#f87171"
		gexLabel = "Negative"
	}

	return fmt.Sprintf(`
		<h3 style="margin-top: 0; font-size: 1.25rem; margin-bottom: 0.5rem;">Dark Pool Sentiment</h3>
		<p style="color: #666; font-size: 0.8rem; margin-top: -0.5rem; margin-bottom: 1rem;">
			Data from SqueezeMetrics (%s)
		</p>
		<div style="display: grid; grid-template-columns: 1fr 1fr; gap: 1rem;">
			<div>
				<span style="font-size: 0.875rem; color: #666; display: block; margin-bottom: 0.25rem;">DIX (Dark Index)</span>
				<span style="font-size: 1.5rem; font-weight: 700; color: %s;">%.2f%%</span>
				<span class="badge badge-%s" style="margin-left: 0.5rem;">%s</span>
			</div>
			<div>
				<span style="font-size: 0.875rem; color: #666; display: block; margin-bottom: 0.25rem;">GEX (Gamma Exposure)</span>
				<span style="font-size: 1.5rem; font-weight: 700; color: %s;">%.2fB</span>
				<span class="badge badge-%s" style="margin-left: 0.5rem;">%s</span>
			</div>
		</div>
		<p style="color: #666; line-height: 1.6; margin-top: 1rem; font-size: 0.8rem;">
			Source: <a href="https://squeezemetrics.com/monitor/dix" target="_blank"
				style="color: var(--accent-color); text-decoration: none;">SqueezeMetrics</a>
		</p>
	`, dix.Date, dixColor, dix.DIX*100, getBadgeColor(dixColor), dixLabel, gexColor, dix.GEX/1000000000, getBadgeColor(gexColor), gexLabel)
}

func getBadgeColor(color string) string {
	if color == "#4ade80" {
		return "green"
	} else if color == "#f87171" {
		return "red"
	}
	return "gray"
}
