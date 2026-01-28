//go:build js && wasm

package wasm

import (
	"fmt"
	"option-info/internal/types"
	"strings"
	"time"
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

// RenderVIX renders the VIX level card with context
func RenderVIX(vix string, ctx types.VIXContext, history []types.HistoricalData) string {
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

// RenderPCR renders the put/call ratio table
func RenderPCR(pcrs []types.PCRResult) string {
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
						<th style="padding: 0.25rem; text-align: left;">Expiry</th>
						<th style="padding: 0.25rem; text-align: right;">PCR</th>
						<th style="padding: 0.25rem; text-align: right;">Call Vol</th>
						<th style="padding: 0.25rem; text-align: right;">Put Vol</th>
					</tr>
				</thead>
				<tbody>%s</tbody>
			</table>
		</div>
		<p style="color: #666; line-height: 1.6; margin-top: 0.5rem; font-size: 0.8rem;">
			PCR > 1.0 = Bearish, PCR < 0.7 = Bullish. Based on total volume.
		</p>
	`, rows.String())
}

// RenderLevels renders the important price levels table
func RenderLevels(levels []types.Level) string {
	var rows strings.Builder
	for _, level := range levels {
		badge := ""
		badgeColor := ""
		if level.Badge != "" {
			badgeColor = level.BadgeColor
			badge = fmt.Sprintf(`<span class="badge badge-%s">%s</span>`, badgeColor, level.Badge)
		}

		color := "#333"
		switch level.Type {
		case "Support":
			color = "var(--success-color)"
		case "Resistance":
			color = "var(--danger-color)"
		case "Neutral":
			color = "var(--accent-color)"
		}

		rows.WriteString(fmt.Sprintf(`
			<tr style="border-bottom: 1px solid rgba(255, 255, 255, 0.05);">
				<td style="padding: 0.25rem;">%s</td>
				<td style="padding: 0.25rem; text-align: right; font-weight: bold; color: %s;">%.2f</td>
				<td style="padding: 0.25rem;">%s</td>
				<td style="padding: 0.25rem;">%s</td>
			</tr>
		`, level.Name, color, level.Price, level.Type, badge))
	}

	return fmt.Sprintf(`
		<h3 style="margin-top: 0; font-size: 1.25rem; margin-bottom: 0.5rem;">Key Levels</h3>
		<div style="overflow-x: auto;">
			<table style="width: 100%%; border-collapse: collapse; color: #333;">
				<thead>
					<tr style="border-bottom: 1px solid rgba(255, 255, 255, 0.1);">
						<th style="padding: 0.25rem; text-align: left;">Level</th>
						<th style="padding: 0.25rem; text-align: right;">Price</th>
						<th style="padding: 0.25rem; text-align: left;">Type</th>
						<th style="padding: 0.25rem; text-align: left;">Badge</th>
					</tr>
				</thead>
				<tbody>%s</tbody>
			</table>
		</div>
	`, rows.String())
}

// RenderScenario renders the market scenario analysis
func RenderScenario(scenario types.Scenario, skew types.SkewResult) string {
	skewHTML := ""
	if skew.Type != "N/A" {
		skewHTML = fmt.Sprintf(`
			<div style="margin-top: 0.5rem; padding: 0.5rem; background: rgba(255,255,255,0.1); border-radius: 4px;">
				<strong>Skew:</strong> %s
				<span style="float: right; padding: 2px 8px; border-radius: 3px; font-size: 0.75rem; background: %s; color: white;">
					%s
				</span>
			</div>
		`, skew.Type, skew.Color, skew.Value)
	}

	return fmt.Sprintf(`
		<div class="scenario-card" style="background: var(--card-bg); border: 2px solid var(--%s-color); border-radius: 8px; padding: 1rem;">
			<div style="display: flex; justify-content: space-between; align-items: center; margin-bottom: 0.5rem;">
				<h3 style="margin: 0; font-size: 1.25rem;">Market Scenario</h3>
				<span class="badge badge-%s" style="font-size: 0.8rem;">%s</span>
			</div>

			<h4 style="color: var(--%s-color); margin-bottom: 0.5rem;">%s</h4>
			<p style="font-weight: bold; margin-bottom: 0.25rem;">Strategy: %s</p>
			<p style="line-height: 1.5; margin-bottom: 0.5rem; white-space: pre-line;">%s</p>

			<div style="display: grid; grid-template-columns: 1fr 1fr; gap: 0.5rem; font-size: 0.85rem;">
				<div><strong>Condition:</strong> %s</div>
				<div><strong>RSI:</strong> %.1f (%s)</div>
				<div><strong>PCR:</strong> %s</div>
				<div><strong>RSI State:</strong> %s</div>
			</div>

			%s
		</div>
	`, scenario.Color, scenario.Color, scenario.Action, scenario.Color, scenario.Action, scenario.Strategy, scenario.Mechanics, scenario.Condition, scenario.RSI, scenario.RSIState, scenario.PCRState, scenario.RSIState, skewHTML)
}

// RenderUnusual renders unusual options activity
func RenderUnusual(calls, puts []types.UnusualOption, sentiment types.UnusualSentiment, expiry string) string {
	var callRows, putRows strings.Builder

	// Render calls
	for _, call := range calls {
		callRows.WriteString(fmt.Sprintf(`
			<tr style="border-bottom: 1px solid rgba(255, 255, 255, 0.05);">
				<td style="padding: 0.25rem;">%s</td>
				<td style="padding: 0.25rem; text-align: right;">%.0f</td>
				<td style="padding: 0.25rem; text-align: right;">%.0f</td>
				<td style="padding: 0.25rem; text-align: right;">%.1f</td>
				<td style="padding: 0.25rem;">%s</td>
			</tr>
		`, call.Expiry, call.Strike, call.Volume, call.NotionalK, strings.Join(call.Reasons, ", ")))
	}

	// Render puts
	for _, put := range puts {
		putRows.WriteString(fmt.Sprintf(`
			<tr style="border-bottom: 1px solid rgba(255, 255, 255, 0.05);">
				<td style="padding: 0.25rem;">%s</td>
				<td style="padding: 0.25rem; text-align: right;">%.0f</td>
				<td style="padding: 0.25rem; text-align: right;">%.0f</td>
				<td style="padding: 0.25rem; text-align: right;">%.1f</td>
				<td style="padding: 0.25rem;">%s</td>
			</tr>
		`, put.Expiry, put.Strike, put.Volume, put.NotionalK, strings.Join(put.Reasons, ", ")))
	}

	return fmt.Sprintf(`
		<h3 style="margin-top: 0; font-size: 1.25rem; margin-bottom: 0.5rem;">Unusual Activity</h3>

		<div style="background: var(--card-bg); border-radius: 8px; padding: 1rem; margin-bottom: 1rem;">
			<div style="display: flex; justify-content: space-between; align-items: center;">
				<strong>Sentiment:</strong>
				<span class="badge badge-%s" style="font-size: 0.9rem;">%s</span>
			</div>
			<p style="margin: 0.5rem 0; line-height: 1.5; font-size: 0.9rem;">%s</p>
			<div style="display: grid; grid-template-columns: 1fr 1fr; gap: 0.5rem; font-size: 0.85rem;">
				<div><strong>Call Flow:</strong> $%.1fM</div>
				<div><strong>Put Flow:</strong> $%.1fM</div>
			</div>
		</div>

		<div style="display: grid; grid-template-columns: 1fr 1fr; gap: 1rem;">
			<div>
				<h4 style="color: var(--success-color); margin-bottom: 0.5rem;">Unusual Calls (%d)</h4>
				<div style="overflow-x: auto;">
					<table style="width: 100%%; border-collapse: collapse; color: #333; font-size: 0.8rem;">
						<thead>
							<tr style="border-bottom: 1px solid rgba(255, 255, 255, 0.1);">
								<th style="padding: 0.25rem; text-align: left;">Expiry</th>
								<th style="padding: 0.25rem; text-align: right;">Strike</th>
								<th style="padding: 0.25rem; text-align: right;">Vol</th>
								<th style="padding: 0.25rem; text-align: right;">Notional (K)</th>
								<th style="padding: 0.25rem; text-align: left;">Reasons</th>
							</tr>
						</thead>
						<tbody>%s</tbody>
					</table>
				</div>
			</div>

			<div>
				<h4 style="color: var(--danger-color); margin-bottom: 0.5rem;">Unusual Puts (%d)</h4>
				<div style="overflow-x: auto;">
					<table style="width: 100%%; border-collapse: collapse; color: #333; font-size: 0.8rem;">
						<thead>
							<tr style="border-bottom: 1px solid rgba(255, 255, 255, 0.1);">
								<th style="padding: 0.25rem; text-align: left;">Expiry</th>
								<th style="padding: 0.25rem; text-align: right;">Strike</th>
								<th style="padding: 0.25rem; text-align: right;">Vol</th>
								<th style="padding: 0.25rem; text-align: right;">Notional (K)</th>
								<th style="padding: 0.25rem; text-align: left;">Reasons</th>
							</tr>
						</thead>
						<tbody>%s</tbody>
					</table>
				</div>
			</div>
		</div>
	`, getSentimentColor(sentiment.Verdict), sentiment.Verdict, sentiment.Analysis, sentiment.CallNotional/1000000, sentiment.PutNotional/1000000, len(calls), callRows.String(), len(puts), putRows.String())
}

// RenderDarkPool renders dark pool indicators
func RenderDarkPool(dix types.DIXResult) string {
	dixColor := "gray"
	dixLabel := "Neutral"
	if dix.DIX > 45 {
		dixColor = "green"
		dixLabel = "Bullish"
	} else if dix.DIX < 35 {
		dixColor = "red"
		dixLabel = "Bearish"
	}

	return fmt.Sprintf(`
		<h3 style="margin-top: 0; font-size: 1.25rem; margin-bottom: 0.5rem;">Dark Pool Indicators</h3>
		<div style="display: grid; grid-template-columns: 1fr 1fr; gap: 1rem;">
			<div style="background: var(--card-bg); border-radius: 8px; padding: 1rem;">
				<h4 style="margin-top: 0; margin-bottom: 0.5rem;">DIX (Dark Index)</h4>
				<div style="font-size: 1.5rem; font-weight: bold; color: var(--%s-color); margin-bottom: 0.25rem;">%.1f%%</div>
				<span class="badge badge-%s">%s</span>
			</div>

			<div style="background: var(--card-bg); border-radius: 8px; padding: 1rem;">
				<h4 style="margin-top: 0; margin-bottom: 0.5rem;">GEX (Gamma Exposure)</h4>
				<div style="font-size: 1.5rem; font-weight: bold; color: var(--primary-color); margin-bottom: 0.25rem;">%.1fB</div>
				<span class="badge badge-blue">$Billions</span>
			</div>
		</div>

		<p style="margin-top: 1rem; color: #666; font-size: 0.85rem; line-height: 1.5;">
			<strong>DIX</strong> measures short volume in dark pools. High DIX (>45%%) often indicates smart money buying.<br>
			<strong>GEX</strong> represents total dealer gamma exposure. Sign indicates market pressure.
		</p>

		<p style="color: #666; margin-top: 0.5rem; font-size: 0.8rem;">
			Source: <a href="https://squeezemetrics.com/monitor" target="_blank"
				style="color: var(--primary-color); text-decoration: none;">SqueezeMetrics</a> • %s
		</p>
	`, dixColor, dix.DIX, dixColor, dixLabel, dix.GEX, dix.Date)
}

// RenderEvents renders economic events
func RenderEvents(events []types.EconomicEvent, selectedExpiry string) string {
	if len(events) == 0 {
		return fmt.Sprintf(`
			<h3 style="margin-top: 0; font-size: 1.25rem; margin-bottom: 0.5rem;">Upcoming Events</h3>
			<p style="color: #666; font-style: italic;">No events scheduled until %s</p>
		`, selectedExpiry)
	}

	var eventRows strings.Builder
	for _, event := range events {
		importanceColor := "gray"
		if event.Importance == "High" {
			importanceColor = "red"
		} else if event.Importance == "Medium" {
			importanceColor = "amber"
		}

		eventRows.WriteString(fmt.Sprintf(`
			<tr style="border-bottom: 1px solid rgba(255, 255, 255, 0.05);">
				<td style="padding: 0.25rem;">%s</td>
				<td style="padding: 0.25rem;">%s</td>
				<td style="padding: 0.25rem;">
					<span class="badge badge-%s" style="font-size: 0.75rem;">%s</span>
				</td>
				<td style="padding: 0.25rem;">%s</td>
			</tr>
		`, event.Date, event.Time, importanceColor, event.Importance, event.Event))
	}

	return fmt.Sprintf(`
		<h3 style="margin-top: 0; font-size: 1.25rem; margin-bottom: 0.5rem;">Upcoming Events (until %s)</h3>
		<div style="overflow-x: auto;">
			<table style="width: 100%%; border-collapse: collapse; color: #333;">
				<thead>
					<tr style="border-bottom: 1px solid rgba(255, 255, 255, 0.1);">
						<th style="padding: 0.25rem; text-align: left;">Date</th>
						<th style="padding: 0.25rem; text-align: left;">Time</th>
						<th style="padding: 0.25rem; text-align: left;">Importance</th>
						<th style="padding: 0.25rem; text-align: left;">Event</th>
					</tr>
				</thead>
				<tbody>%s</tbody>
			</table>
		</div>
	`, selectedExpiry, eventRows.String())
}

// RenderExpirationOptions renders the expiration dropdown
func RenderExpirationOptions(expiries []string, selected string) string {
	var options strings.Builder
	for _, expiry := range expiries {
		selected := ""
		if expiry == selected {
			selected = "selected"
		}

		// Format date nicely
		if t, err := time.Parse("2006-01-02", expiry); err == nil {
			formatted := t.Format("Jan 02, 2006")
			options.WriteString(fmt.Sprintf(`<option value="%s" %s>%s</option>`, expiry, selected, formatted))
		}
	}

	return fmt.Sprintf(`
		<select id="expiration" onchange="changeExpiration(this.value)" style="
			width: 100%%;
			padding: 0.5rem;
			border: 1px solid var(--border-color);
			border-radius: 4px;
			background: var(--card-bg);
			color: var(--text-color);
			font-size: 0.9rem;
		">
			%s
		</select>
	`, options.String())
}

// RenderLoading renders a loading indicator
func RenderLoading() string {
	return `
		<div style="text-align: center; padding: 2rem; color: #666;">
			<div style="
				display: inline-block;
				width: 20px;
				height: 20px;
				border: 2px solid #ccc;
				border-radius: 50%%;
				border-top-color: var(--primary-color);
				animation: spin 1s ease-in-out infinite;
				margin-right: 0.5rem;
			"></div>
			Loading...
		</div>
		<style>
			@keyframes spin {
				to { transform: rotate(360deg); }
			}
		</style>
	`
}

// RenderError renders an error message
func RenderError(message string) string {
	return fmt.Sprintf(`
		<div style="
			background: rgba(220, 53, 69, 0.1);
			border: 1px solid rgba(220, 53, 69, 0.3);
			border-radius: 4px;
			padding: 1rem;
			color: #dc3545;
			text-align: center;
		">
			<strong>Error:</strong> %s
		</div>
	`, message)
}

// Helper functions
func getSentimentColor(sentiment string) string {
	switch sentiment {
	case "Bullish":
		return "success"
	case "Bearish":
		return "danger"
	case "Neutral":
		return "gray"
	default:
		return "gray"
	}
}