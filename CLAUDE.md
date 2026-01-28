# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Architecture Overview

This is a WebAssembly-based real-time market intelligence dashboard for XSP options trading. The application has a dual architecture:

### Browser Client (Primary)
- **WASM Module**: Compiled Go code (`cmd/wasm/main.go`) running in the browser
  - Registers JavaScript functions: `loadDashboard()`, `changeExpiration()`, `refreshData()`
  - Handles all data fetching, processing, and UI updates client-side
  - 30-second data caching with background refresh
- **Services Layer**: Market data fetching and options calculations (`internal/services/`)
  - `options.go`: Options data processing, Greeks calculations, PCR/RSI analysis
  - `darkpool.go`: Dark pool sentiment indicators (DIX/GEX) and HVN analysis
  - `economics.go`: Economic calendar and earnings data processing
- **Presentation Layer**: DOM manipulation and HTML rendering (`internal/wasm/`)
  - `dom.go`: DOM manipulation utilities for dashboard updates
  - `render.go`: HTML template rendering and chart generation
  - `fetch.go`: HTTP client for external API calls from browser

### Server (Fallback/Static)
- **Server Layer**: HTTP server and template handling (`cmd/server/main.go`, `internal/handlers/`)
  - Serves static files and WASM module
  - Handles fallback for non-WASM environments
  - Version display and basic routing
  - HTTPS mode with certificate support for Kubernetes deployment

The application aggregates multiple data sources to provide trader insights: RSI, PCR, volatility skew, dark pool sentiment (DIX/GEX), unusual activity detection, and scenario analysis based on 16 market condition combinations, all running client-side in the browser without server infrastructure.

## Git Workflow Rules

Critical branching and merge rules that must be followed:

- **Feature Branches**: All work must be done on `feature/*` branches
- **Merge Flow**: `feature/*` → `develop` → `main` (NEVER merge feature directly to main)
- **Auto-merge Prohibition**: NEVER automatically merge any branch - always ask for explicit user approval
- **Branch Cleanup**: ALWAYS delete feature branches after merging to develop
- **Server Restart**: ALWAYS restart the server from main branch after merging develop into main

## Data Sources and APIs

The application fetches data from multiple external sources:

- **CBOE CDN**: Options chain data (XSP options) via JSON endpoint
- **Google Finance**: Market price data (current, high, low, previous close) via web scraping
- **Dark Pool Indicators**: DIX/GEX sentiment data from specialized providers
- **Economic Calendar**: Corporate earnings and economic events data

All data fetching happens client-side in the WASM module, requiring CORS-compatible endpoints.

## Key Technical Details

### WASM Build Constraints
- Uses `//go:build js && wasm` constraint for browser compilation
- Compiled with `GOOS=js GOARCH=wasm` targeting browser JavaScript runtime
- Interfaces with browser DOM via `syscall/js` package

### Data Processing Patterns
- Compiled regex patterns for HTML scraping (price, high, low, previous close)
- Structured options data processing from CBOE JSON format
- Real-time Greeks calculations using options chain data
- Market scenario analysis engine evaluating 16 condition combinations

### Performance Considerations
- Client-side processing reduces server load
- 30-second caching minimizes API calls
- Background data refresh for real-time updates
- Efficient DOM manipulation for dashboard rendering

## Development Commands

### Local Development
- Start server in HTTP mode (development): `go run cmd/server/main.go`
  - Serves on `http://localhost:8080`
  - Falls back to HTTP if certificates missing
- HTTPS mode (Kubernetes): Checks for certificates at `/certs/cert.pem`/`key.pem`, falls back to HTTP
- Build server binary: `make server` or `go build -o bin/server ./cmd/server`

### WASM Compilation
- Build WASM module: `make wasm` → builds `cmd/wasm/main.go` to `web/main.wasm`
- Copy WASM runtime: `make runtime` → copies `wasm_exec.js` from Go installation
- Full build: `make build` → runtime + wasm + server
- Serve WASM locally: `make serve` (builds and starts Python HTTP server on port 8080)
- Development workflow: `make dev` → builds and serves in one command

### Version Management
- Bump version: `./scripts/bump-version.sh [patch|minor|major]`
  - Updates `internal/version/version.go`
  - Adds entry to `CHANGELOG.md`
  - Follow semantic versioning

### Docker and Deployment
- Build Docker image: `docker build -t option-info .` (AMD64 and ARM64 multi-architecture)
- Using nerdctl (Rancher Desktop): `nerdctl -n k8s.io build --no-cache -t option-info:dev .`

### Kubernetes Deployment
- Deploy to development namespace: `./scripts/deploy-dev.sh`
  - Applies `k8s/dev/` manifests
  - Uses Rancher Desktop networking
- Deploy to production namespace: `./scripts/deploy.sh`
  - Applies `k8s/prod/` manifests
  - Uses Go 1.24.0 replace directive for go-webauthn compatibility
  - Builds Linux ARM64 binary and Docker image
  - Waits for rollout completion
- Runs on Rancher Desktop (k3s) for local development and deployment
- Remote access via Tailscale MagicDNS with automatic HTTPS

### Testing
- Browser testing: Open `web/index.html` directly in browser
- CORS testing: Ensure market data APIs allow browser requests
- Manual validation of calculations: RSI, PCR, gamma calculations, expected move
- No automated test suite currently exists