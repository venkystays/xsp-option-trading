package calculations

import (
	"math"
	"option-info/internal/types"
	"time"
)

// BlackScholes calculates option price using Black-Scholes model
func BlackScholes(optionType string, S, K, T, r, v float64) float64 {
	if T <= 0 || v <= 0 || S <= 0 || K <= 0 {
		return 0
	}

	d1Val := d1(S, K, T, r, v)
	d2Val := d1Val - v*math.Sqrt(T)

	if optionType == "C" {
		return S*normCDF(d1Val) - K*math.Exp(-r*T)*normCDF(d2Val)
	}
	return K*math.Exp(-r*T)*normCDF(-d2Val) - S*normCDF(-d1Val)
}

// CalculateGamma calculates option Gamma
func CalculateGamma(S, K, T, r, v float64) float64 {
	if T <= 0 || v <= 0 || S <= 0 || K <= 0 {
		return 0
	}
	d1Val := d1(S, K, T, r, v)
	return normPDF(d1Val) / (S * v * math.Sqrt(T))
}

// CalculateDelta calculates option Delta
func CalculateDelta(optionType string, S, K, T, r, v float64) float64 {
	if T <= 0 || v <= 0 || S <= 0 || K <= 0 {
		return 0
	}
	d1Val := d1(S, K, T, r, v)

	if optionType == "C" {
		return normCDF(d1Val)
	}
	return normCDF(d1Val) - 1
}

// CalculateTheta calculates option Theta
func CalculateTheta(optionType string, S, K, T, r, v float64) float64 {
	if T <= 0 || v <= 0 || S <= 0 || K <= 0 {
		return 0
	}

	d1Val := d1(S, K, T, r, v)
	d2Val := d1Val - v*math.Sqrt(T)

	theta := -(S*normPDF(d1Val)*v)/(2*math.Sqrt(T)) - r*K*math.Exp(-r*T)*normCDF(d2Val)

	if optionType == "P" {
		theta += r*K*math.Exp(-r*T)
	}

	return theta / 365.0 // Convert to daily theta
}

// CalculateVega calculates option Vega
func CalculateVega(S, K, T, r, v float64) float64 {
	if T <= 0 || v <= 0 || S <= 0 || K <= 0 {
		return 0
	}
	d1Val := d1(S, K, T, r, v)
	return S * normPDF(d1Val) * math.Sqrt(T) / 100.0 // Return per 1% change
}

// ImpliedVolatility calculates implied volatility using Newton-Raphson method
func ImpliedVolatility(price float64, optionType string, S, K, T, r float64) float64 {
	if price <= 0 || S <= 0 || K <= 0 || T <= 0 {
		return 0
	}

	v := 0.5 // Initial guess
	for i := 0; i < 100; i++ {
		bsPrice := BlackScholes(optionType, S, K, T, r, v)
		diff := bsPrice - price

		if math.Abs(diff) < 1e-4 {
			return v
		}

		d1Val := d1(S, K, T, r, v)
		vega := S * normPDF(d1Val) * math.Sqrt(T) / 100.0

		if vega == 0 {
			break
		}

		v = v - diff/vega

		// Keep volatility in reasonable bounds
		if v <= 0 {
			v = 0.01
		}
		if v > 5.0 {
			v = 5.0
			break
		}
	}
	return v
}

// CalculateGreeks calculates all Greeks for an option
func CalculateGreeks(optionType string, S, K, T, r, v float64) *types.Greeks {
	return &types.Greeks{
		Gamma:      CalculateGamma(S, K, T, r, v),
		Delta:      CalculateDelta(optionType, S, K, T, r, v),
		Theta:      CalculateTheta(optionType, S, K, T, r, v),
		Vega:       CalculateVega(S, K, T, r, v),
		ImpliedVol: v,
	}
}

// TimeToExpiry calculates years until expiry from expiry date string
func TimeToExpiry(expiry string) (float64, error) {
	expiryTime, err := time.Parse("2006-01-02", expiry)
	if err != nil {
		return 0, err
	}

	marketClose := expiryTime.Add(16 * time.Hour)
	timeUntil := time.Until(marketClose)
	T := timeUntil.Hours() / 24.0 / 365.0

	if T < 0.00003 {
		return 0, nil
	}

	return T, nil
}

// Helper functions
func d1(S, K, T, r, v float64) float64 {
	if T <= 0 || v <= 0 || S <= 0 || K <= 0 {
		return 0
	}
	return (math.Log(S/K) + (r+0.5*v*v)*T) / (v * math.Sqrt(T))
}

func normCDF(x float64) float64 {
	return 0.5 * (1 + math.Erf(x/math.Sqrt2))
}

func normPDF(x float64) float64 {
	return (1 / math.Sqrt(2*math.Pi)) * math.Exp(-0.5*x*x)
}