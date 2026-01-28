# Option Info

**Option Info** is a real-time market intelligence dashboard designed for  XSP traders. It aggregates critical options data, greek calculations, dark pool prints, and institutional sentiment into a single, unified view to aid in decision-making.

---

## 🚀 Key Features

### 1. Market Dashboard
- **Live Greeks**: Real-time calculation of Gamma.
- **Key Levels**:
  - **Gamma Flip**: The price level where dealer gamma flips from positive (mean-reverting) to negative (acceleration).
  - **Max Pain**: The strike price with the maximum open interest (options tend to gravitate here at expiry).
  - **Expected Move**: 1-Standard Deviation move based on implied volatility.
- **RSI & PCR**: Relative Strength Index and Put/Call Ratios for sentiment analysis.

### 2. Dark Pool Intelligence
- **Dark Pool Prints (Est)**: Identifies High Volume Nodes (HVN) in SPY intraday volume as proxies for dark pool block trades.
  - *Above Print*: Support (Bullish)
  - *Below Print*: Resistance (Bearish)
- **Institutional Sentiment**:
  - **DIX (Dark Index)**: Measures short volume in dark pools. High DIX (>45%) often indicates smart money buying.
  - **GEX (Gamma Exposure)**: Total dealer gamma exposure in billions.

### 3. Market Scenarios Engine
An algorithmic analysis engine that evaluates 16 different market conditions based on the interplay of:
- Price vs. Gamma Flip
- Price vs. Max Pain
- RSI State (Overbought/Oversold)
- Dark Pool Print Relation

**Output**: Computes a specific scenario (e.g., "Violent Squeeze Up", "Volatile Chop", "Crash Continues") with actionable strategy suggestions (e.g., "Sell Put Credit Spread").

### 4. Earnings Calendar
- **Full Year Integration**: Tracks major corporate earnings for 2026.
- **Impact Badges**: Automatically flags events with "EARNINGS" badges on the Upcoming Events grid.
- **Focus**: Key movers like Magnificent 7, Major Banks, and Healthcare.

---

## 🛠 Usage guide

The dashboard is divided into three main sections:

1.  **Market Overview (Top Left)**:
    *   Current Price & Change.
    *   **Sentiment Card**: Shows DIX/GEX data and a summarized outlook (Bullish/Bearish).
    *   **Greeks**: Live Gamma/Vanna/Charm values.

2.  **Scenario & Levels (Top Right)**:
    *   **Scenario Box**: The large colored card indicating the current market regime. Follow the "Action" and "Strategy" prompts.
    *   **Key Levels Table**: Specific price targets for Gamma Flip, Max Pain, and Dark Pool Prints.

3.  **Charts & Events (Bottom)**:
    *   **Intraday VIX**: Highcharts visualization of VIX movement.
    *   **Upcoming Events**: Economic calendar and Earnings releases.

---

## 🏗 Infrastructure

The application is deployed on **Rancher Desktop** (local Kubernetes cluster) and exposed securely via **Tailscale**.

### Components
- **Kubernetes**: Rancher Desktop (k3s) on macOS.
- **Networking**: Tailscale Operator for secure remote access with automatic HTTPS.
- **Environments**:
  - `development` namespace: Dev/testing environment.
  - `production` namespace: Production environment.

### Remote Access
Once deployed, the application is accessible via Tailscale MagicDNS:
- **Dev**: `https://option-info-dev.<tailnet>.ts.net`
- **Prod**: `https://option-info.<tailnet>.ts.net`

See [docs/remote_access.md](docs/remote_access.md) for detailed setup instructions.

---

## 💻 Local Development

### Prerequisites
- Go 1.22+
- Docker (optional, for container build)

### Running Locally
```bash
# Clone the repository
git clone https://github.com/venkystays/option-info.git
cd option-info

# Run the server
go run cmd/server/main.go
```
Access the dashboard at `http://localhost:8080`.

---

## 📦 Deployment

The project is designed for deployment on Kubernetes (k3s/Rancher Desktop).

### Scripts
- **`./scripts/deploy-dev.sh`**: Deploys to the `development` namespace.
- **`./scripts/deploy.sh`**: Deploys to the `production` namespace.

### Kubernetes Manifests
Located in `k8s/`:
- `dev/`: Namespace, Deployment, Service, Ingress for Dev.
- `prod/`: Namespace, Deployment, Service, Ingress for Prod.

### Docker Build
The Dockerfile is optimized for Linux AMD64 (Generic) and ARM64 (Apple Silicon) builds.
```bash
docker build -t option-info .
```

---

## 📜 License
Private Repository. All rights reserved.
