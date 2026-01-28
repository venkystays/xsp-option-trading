# Changelog

All notable changes to this project will be documented in this file.

## [v0.4.0] - 2026-01-24
### UI Improvements & HTTPS-Only Migration
- **Fixed**: Text visibility issues across all cards and tables
  - Changed table header color from #888 to #555 for better readability
  - Replaced all light text colors (white, #e2e8f0, #94a3b8, #64748b) with darker colors (#333, #555, #666, #888)
  - Fixed expiration dropdown text color from white to #333
- **Modified**: Migrated to HTTPS-only deployment
  - Removed HTTP server support (port 8080)
  - HTTPS server now runs exclusively on port 8443
  - Updated Kubernetes health probes to use HTTPS scheme
  - Certificate waiting logic improved with Tailscale cert provisioning
- **Modified**: Kubernetes service updated to expose port 443 (targeting 8443)
- **Modified**: Deployment configuration updated for HTTPS-only operation

## [v0.3.0] - 2026-01-10
### Refactoring & Cleanup
- **Modified**: Updated `main.go` to use a shared `version.Version` constant instead of hardcoded strings.
- **Added**: "Release Notes" link in the application footer, pointing to GitHub Releases.
- **Removed**: Deleted unused `static/js/auth.js` file (artifact of removed authentication system).

## [v0.2.0] - 2026-01-10
### Dark Pool Prints & Sentiment
- **Added**: "Dark Pool Print (Est)" level to the Market Levels table.
  - *Mechanism*: Uses SPY High Volume Nodes (HVN) as a proxy for Dark Pool prints.
  - *Logic*: Estimates Buy/Sell direction based on candle price action.
- **Added**: "Dark Pool Sentiment" card.
  - *Data*: Displays Dark Index (DIX) and Gamma Exposure (GEX) from SqueezeMetrics.
  - *UI*: Sentiment badges (Bullish/Bearish/Neutral).
- **Added**: "Earnings Calendar" integration.
  - *UI*: Blue "EARNINGS" badges on the Upcoming Events grid for major tickers (JPM, NFLX, TSLA, etc.).
- **Modified**: Market Scenario logic updated to include Dark Pool Prints (`dpp`) as a primary factor (16 specific cases).
- **Removed**: Authentication system (Login/Register/WebAuthn) was fully removed to simplify access.
- **Fixed**: Docker build architecture mismatch (forced manual Go build before Docker build).

## [v0.1.0] - 2026-01-09
### Initial Release
- **Added**: Core Options Dashboard.
- **Added**: Real-time Greeks calculation (Gamma, Vanna, Charm).
- **Added**: Key Levels calculation:
  - *Gamma Flip*: Level where dealer gamma flips from positive to negative.
  - *Max Pain*: Strike price with the most open interest.
  - *Expected Move*: 1-Standard Deviation levels based on IV.
- **Added**: Intraday VIX Chart (Highcharts integration).
- **Added**: "Unusual Whales" style flow analysis (Aggressive Calls/Puts).
