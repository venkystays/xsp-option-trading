package services

import (
	"sort"
	"time"
)

type EconomicEvent struct {
	Date        string // YYYY-MM-DD
	Time        string // e.g. "14:00 ET"
	Event       string // e.g. "FOMC Meeting"
	Importance  string // "High", "Medium", "Low"
	Description string
}

// FetchEconomicEvents returns a hardcoded list of major economic events for late 2025 and 2026.
func FetchEconomicEvents() []EconomicEvent {
	events := []EconomicEvent{
		// Late 2025
		{Date: "2025-12-05", Time: "08:30 ET", Event: "NFP (Nov)", Importance: "High", Description: "Non-Farm Payrolls employment data."},
		{Date: "2025-12-10", Time: "14:00 ET", Event: "FOMC Rate Decision", Importance: "High", Description: "Federal Reserve interest rate decision and economic projections."},
		{Date: "2025-12-11", Time: "08:30 ET", Event: "CPI (Nov)", Importance: "High", Description: "Consumer Price Index inflation data."},
		{Date: "2025-12-30", Time: "14:00 ET", Event: "FOMC Minutes", Importance: "High", Description: "Detailed record of the FOMC's December meeting."},

		// 2026 - TIER 1 & TIER 2 EVENTS

		// January 2026
		{Date: "2026-01-05", Time: "10:00 ET", Event: "ISM Manufacturing PMI", Importance: "High", Description: "Manufacturing sector health indicator."},
		{Date: "2026-01-09", Time: "08:30 ET", Event: "NFP (Dec)", Importance: "High", Description: "Non-Farm Payrolls employment data."},
		{Date: "2026-01-13", Time: "08:30 ET", Event: "CPI (Dec)", Importance: "High", Description: "Consumer Price Index inflation data."},
		{Date: "2026-01-14", Time: "08:30 ET", Event: "PPI (Nov)", Importance: "High", Description: "Producer Price Index - wholesale inflation."},
		{Date: "2026-01-14", Time: "08:30 ET", Event: "Retail Sales (Nov)", Importance: "High", Description: "Consumer spending indicator."},
		{Date: "2026-01-28", Time: "14:00 ET", Event: "FOMC Rate Decision", Importance: "High", Description: "Federal Reserve interest rate decision."},
		{Date: "2026-01-29", Time: "08:30 ET", Event: "PCE Price Index (Dec)", Importance: "High", Description: "Fed's preferred inflation gauge."},

		// February 2026
		{Date: "2026-02-02", Time: "10:00 ET", Event: "ISM Manufacturing PMI", Importance: "High", Description: "Manufacturing sector health indicator."},
		{Date: "2026-02-06", Time: "08:30 ET", Event: "NFP (Jan)", Importance: "High", Description: "Non-Farm Payrolls employment data."},
		{Date: "2026-02-12", Time: "08:30 ET", Event: "CPI (Jan)", Importance: "High", Description: "Consumer Price Index inflation data."},
		{Date: "2026-02-12", Time: "08:30 ET", Event: "PPI (Jan)", Importance: "High", Description: "Producer Price Index - wholesale inflation."},
		{Date: "2026-02-18", Time: "14:00 ET", Event: "FOMC Minutes", Importance: "High", Description: "Detailed record of the FOMC's January meeting."},
		{Date: "2026-02-26", Time: "08:30 ET", Event: "PCE Price Index (Jan)", Importance: "High", Description: "Fed's preferred inflation gauge."},
		{Date: "2026-02-26", Time: "08:30 ET", Event: "GDP (Q4 2025 - 2nd)", Importance: "High", Description: "Second estimate of Q4 2025 GDP growth."},

		// March 2026
		{Date: "2026-03-02", Time: "10:00 ET", Event: "ISM Manufacturing PMI", Importance: "High", Description: "Manufacturing sector health indicator."},
		{Date: "2026-03-06", Time: "08:30 ET", Event: "NFP (Feb)", Importance: "High", Description: "Non-Farm Payrolls employment data."},
		{Date: "2026-03-12", Time: "08:30 ET", Event: "CPI (Feb)", Importance: "High", Description: "Consumer Price Index inflation data."},
		{Date: "2026-03-12", Time: "08:30 ET", Event: "PPI (Feb)", Importance: "High", Description: "Producer Price Index - wholesale inflation."},
		{Date: "2026-03-18", Time: "14:00 ET", Event: "FOMC Rate Decision", Importance: "High", Description: "Federal Reserve interest rate decision and economic projections."},
		{Date: "2026-03-27", Time: "08:30 ET", Event: "PCE Price Index (Feb)", Importance: "High", Description: "Fed's preferred inflation gauge."},
		{Date: "2026-03-27", Time: "08:30 ET", Event: "GDP (Q4 2025 - Final)", Importance: "High", Description: "Final estimate of Q4 2025 GDP growth."},

		// April 2026
		{Date: "2026-04-01", Time: "10:00 ET", Event: "ISM Manufacturing PMI", Importance: "High", Description: "Manufacturing sector health indicator."},
		{Date: "2026-04-03", Time: "08:30 ET", Event: "NFP (Mar)", Importance: "High", Description: "Non-Farm Payrolls employment data."},
		{Date: "2026-04-08", Time: "14:00 ET", Event: "FOMC Minutes", Importance: "High", Description: "Detailed record of the FOMC's March meeting."},
		{Date: "2026-04-10", Time: "08:30 ET", Event: "CPI (Mar)", Importance: "High", Description: "Consumer Price Index inflation data."},
		{Date: "2026-04-14", Time: "08:30 ET", Event: "PPI (Mar)", Importance: "High", Description: "Producer Price Index - wholesale inflation."},
		{Date: "2026-04-29", Time: "14:00 ET", Event: "FOMC Rate Decision", Importance: "High", Description: "Federal Reserve interest rate decision."},
		{Date: "2026-04-30", Time: "08:30 ET", Event: "GDP (Q1 2026 - Advance)", Importance: "High", Description: "First estimate of Q1 2026 GDP growth."},

		// May 2026
		{Date: "2026-05-01", Time: "10:00 ET", Event: "ISM Manufacturing PMI", Importance: "High", Description: "Manufacturing sector health indicator."},
		{Date: "2026-05-08", Time: "08:30 ET", Event: "NFP (Apr)", Importance: "High", Description: "Non-Farm Payrolls employment data."},
		{Date: "2026-05-13", Time: "08:30 ET", Event: "CPI (Apr)", Importance: "High", Description: "Consumer Price Index inflation data."},
		{Date: "2026-05-13", Time: "08:30 ET", Event: "PPI (Apr)", Importance: "High", Description: "Producer Price Index - wholesale inflation."},
		{Date: "2026-05-20", Time: "14:00 ET", Event: "FOMC Minutes", Importance: "High", Description: "Detailed record of the FOMC's April meeting."},
		{Date: "2026-05-28", Time: "08:30 ET", Event: "GDP (Q1 2026 - 2nd)", Importance: "High", Description: "Second estimate of Q1 2026 GDP growth."},

		// June 2026
		{Date: "2026-06-01", Time: "10:00 ET", Event: "ISM Manufacturing PMI", Importance: "High", Description: "Manufacturing sector health indicator."},
		{Date: "2026-06-05", Time: "08:30 ET", Event: "NFP (May)", Importance: "High", Description: "Non-Farm Payrolls employment data."},
		{Date: "2026-06-11", Time: "08:30 ET", Event: "CPI (May)", Importance: "High", Description: "Consumer Price Index inflation data."},
		{Date: "2026-06-11", Time: "08:30 ET", Event: "PPI (May)", Importance: "High", Description: "Producer Price Index - wholesale inflation."},
		{Date: "2026-06-17", Time: "14:00 ET", Event: "FOMC Rate Decision", Importance: "High", Description: "Federal Reserve interest rate decision and economic projections."},
		{Date: "2026-06-17", Time: "08:30 ET", Event: "Retail Sales (May)", Importance: "High", Description: "Consumer spending indicator."},
		{Date: "2026-06-25", Time: "08:30 ET", Event: "GDP (Q1 2026 - Final)", Importance: "High", Description: "Final estimate of Q1 2026 GDP growth."},

		// July 2026
		{Date: "2026-07-01", Time: "10:00 ET", Event: "ISM Manufacturing PMI", Importance: "High", Description: "Manufacturing sector health indicator."},
		{Date: "2026-07-03", Time: "08:30 ET", Event: "NFP (Jun)", Importance: "High", Description: "Non-Farm Payrolls employment data."},
		{Date: "2026-07-08", Time: "14:00 ET", Event: "FOMC Minutes", Importance: "High", Description: "Detailed record of the FOMC's June meeting."},
		{Date: "2026-07-15", Time: "08:30 ET", Event: "CPI (Jun)", Importance: "High", Description: "Consumer Price Index inflation data."},
		{Date: "2026-07-15", Time: "08:30 ET", Event: "PPI (Jun)", Importance: "High", Description: "Producer Price Index - wholesale inflation."},
		{Date: "2026-07-29", Time: "14:00 ET", Event: "FOMC Rate Decision", Importance: "High", Description: "Federal Reserve interest rate decision."},
		{Date: "2026-07-30", Time: "08:30 ET", Event: "GDP (Q2 2026 - Advance)", Importance: "High", Description: "First estimate of Q2 2026 GDP growth."},

		// August 2026
		{Date: "2026-08-03", Time: "10:00 ET", Event: "ISM Manufacturing PMI", Importance: "High", Description: "Manufacturing sector health indicator."},
		{Date: "2026-08-07", Time: "08:30 ET", Event: "NFP (Jul)", Importance: "High", Description: "Non-Farm Payrolls employment data."},
		{Date: "2026-08-12", Time: "08:30 ET", Event: "CPI (Jul)", Importance: "High", Description: "Consumer Price Index inflation data."},
		{Date: "2026-08-13", Time: "08:30 ET", Event: "PPI (Jul)", Importance: "High", Description: "Producer Price Index - wholesale inflation."},
		{Date: "2026-08-19", Time: "14:00 ET", Event: "FOMC Minutes", Importance: "High", Description: "Detailed record of the FOMC's July meeting."},
		{Date: "2026-08-26", Time: "08:30 ET", Event: "GDP (Q2 2026 - 2nd)", Importance: "High", Description: "Second estimate of Q2 2026 GDP growth."},

		// September 2026
		{Date: "2026-09-01", Time: "10:00 ET", Event: "ISM Manufacturing PMI", Importance: "High", Description: "Manufacturing sector health indicator."},
		{Date: "2026-09-04", Time: "08:30 ET", Event: "NFP (Aug)", Importance: "High", Description: "Non-Farm Payrolls employment data."},
		{Date: "2026-09-10", Time: "08:30 ET", Event: "PPI (Aug)", Importance: "High", Description: "Producer Price Index - wholesale inflation."},
		{Date: "2026-09-11", Time: "08:30 ET", Event: "CPI (Aug)", Importance: "High", Description: "Consumer Price Index inflation data."},
		{Date: "2026-09-16", Time: "14:00 ET", Event: "FOMC Rate Decision", Importance: "High", Description: "Federal Reserve interest rate decision and economic projections."},
		{Date: "2026-09-30", Time: "08:30 ET", Event: "GDP (Q2 2026 - Final)", Importance: "High", Description: "Final estimate of Q2 2026 GDP growth."},

		// October 2026
		{Date: "2026-10-01", Time: "10:00 ET", Event: "ISM Manufacturing PMI", Importance: "High", Description: "Manufacturing sector health indicator."},
		{Date: "2026-10-02", Time: "08:30 ET", Event: "NFP (Sep)", Importance: "High", Description: "Non-Farm Payrolls employment data."},
		{Date: "2026-10-07", Time: "14:00 ET", Event: "FOMC Minutes", Importance: "High", Description: "Detailed record of the FOMC's September meeting."},
		{Date: "2026-10-14", Time: "08:30 ET", Event: "CPI (Sep)", Importance: "High", Description: "Consumer Price Index inflation data."},
		{Date: "2026-10-15", Time: "08:30 ET", Event: "PPI (Sep)", Importance: "High", Description: "Producer Price Index - wholesale inflation."},
		{Date: "2026-10-28", Time: "14:00 ET", Event: "FOMC Rate Decision", Importance: "High", Description: "Federal Reserve interest rate decision."},
		{Date: "2026-10-29", Time: "08:30 ET", Event: "GDP (Q3 2026 - Advance)", Importance: "High", Description: "First estimate of Q3 2026 GDP growth."},

		// November 2026
		{Date: "2026-11-02", Time: "10:00 ET", Event: "ISM Manufacturing PMI", Importance: "High", Description: "Manufacturing sector health indicator."},
		{Date: "2026-11-06", Time: "08:30 ET", Event: "NFP (Oct)", Importance: "High", Description: "Non-Farm Payrolls employment data."},
		{Date: "2026-11-12", Time: "08:30 ET", Event: "CPI (Oct)", Importance: "High", Description: "Consumer Price Index inflation data."},
		{Date: "2026-11-13", Time: "08:30 ET", Event: "PPI (Oct)", Importance: "High", Description: "Producer Price Index - wholesale inflation."},
		{Date: "2026-11-18", Time: "14:00 ET", Event: "FOMC Minutes", Importance: "High", Description: "Detailed record of the FOMC's October meeting."},
		{Date: "2026-11-25", Time: "08:30 ET", Event: "PCE Price Index (Oct)", Importance: "High", Description: "Fed's preferred inflation gauge."},
		{Date: "2026-11-25", Time: "08:30 ET", Event: "GDP (Q3 2026 - 2nd)", Importance: "High", Description: "Second estimate of Q3 2026 GDP growth."},

		// December 2026
		{Date: "2026-12-01", Time: "10:00 ET", Event: "ISM Manufacturing PMI", Importance: "High", Description: "Manufacturing sector health indicator."},
		{Date: "2026-12-04", Time: "08:30 ET", Event: "NFP (Nov)", Importance: "High", Description: "Non-Farm Payrolls employment data."},
		{Date: "2026-12-09", Time: "14:00 ET", Event: "FOMC Rate Decision", Importance: "High", Description: "Federal Reserve interest rate decision and economic projections."},
		{Date: "2026-12-10", Time: "08:30 ET", Event: "CPI (Nov)", Importance: "High", Description: "Consumer Price Index inflation data."},
		{Date: "2026-12-15", Time: "08:30 ET", Event: "PPI (Nov)", Importance: "High", Description: "Producer Price Index - wholesale inflation."},
		{Date: "2026-12-23", Time: "08:30 ET", Event: "PCE Price Index (Nov)", Importance: "High", Description: "Fed's preferred inflation gauge."},
		{Date: "2026-12-23", Time: "08:30 ET", Event: "GDP (Q3 2026 - Final)", Importance: "High", Description: "Final estimate of Q3 2026 GDP growth."},
		{Date: "2026-12-30", Time: "14:00 ET", Event: "FOMC Minutes", Importance: "High", Description: "Detailed record of the FOMC's December meeting."},

		// --- 2026 CORPORATE EARNINGS (High Impact) ---

		// Q4 2025 / Q1 2026 Earnings
		{Date: "2026-01-13", Time: "08:00 ET", Event: "JPM Earnings (Q4)", Importance: "High", Description: "JPMorgan Chase quarterly results (BMO)."},
		{Date: "2026-01-20", Time: "16:00 ET", Event: "NFLX Earnings (Q4)", Importance: "High", Description: "Netflix quarterly results (AMC)."},
		{Date: "2026-01-21", Time: "08:00 ET", Event: "JNJ Earnings (Q4)", Importance: "High", Description: "Johnson & Johnson quarterly results (BMO)."},
		{Date: "2026-01-22", Time: "08:00 ET", Event: "PG Earnings (Q4)", Importance: "High", Description: "Procter & Gamble quarterly results (BMO)."},
		{Date: "2026-01-27", Time: "08:00 ET", Event: "UNH Earnings (Q4)", Importance: "High", Description: "UnitedHealth Group quarterly results (BMO)."},
		{Date: "2026-01-28", Time: "16:00 ET", Event: "MSFT Earnings (Q4)", Importance: "High", Description: "Microsoft quarterly results (AMC)."},
		{Date: "2026-01-28", Time: "16:00 ET", Event: "TSLA Earnings (Q4)", Importance: "High", Description: "Tesla quarterly results (AMC)."},
		{Date: "2026-01-29", Time: "16:00 ET", Event: "AAPL Earnings (Q4)", Importance: "High", Description: "Apple quarterly results (AMC)."},
		{Date: "2026-01-29", Time: "16:00 ET", Event: "V Earnings (Q4)", Importance: "High", Description: "Visa quarterly results (AMC)."},
		{Date: "2026-02-03", Time: "16:00 ET", Event: "GOOGL Earnings (Q4)", Importance: "High", Description: "Alphabet quarterly results (AMC)."},
		{Date: "2026-02-04", Time: "16:00 ET", Event: "META Earnings (Q4)", Importance: "High", Description: "Meta Platforms quarterly results (AMC)."},
		{Date: "2026-02-05", Time: "16:00 ET", Event: "AMZN Earnings (Q4)", Importance: "High", Description: "Amazon quarterly results (AMC)."},
		{Date: "2026-02-25", Time: "16:00 ET", Event: "NVDA Earnings (Q4)", Importance: "High", Description: "NVIDIA quarterly results (AMC)."},

		// Q1 2026 Earnings (Projected)
		{Date: "2026-04-14", Time: "08:00 ET", Event: "JPM Earnings (Q1)", Importance: "High", Description: "JPMorgan Chase quarterly results (BMO)."},
		{Date: "2026-04-21", Time: "16:00 ET", Event: "NFLX Earnings (Q1)", Importance: "High", Description: "Netflix quarterly results (AMC)."},
		{Date: "2026-04-28", Time: "16:00 ET", Event: "MSFT Earnings (Q1)", Importance: "High", Description: "Microsoft quarterly results (AMC)."},
		{Date: "2026-04-28", Time: "16:00 ET", Event: "TSLA Earnings (Q1)", Importance: "High", Description: "Tesla quarterly results (AMC)."},
		{Date: "2026-05-05", Time: "16:00 ET", Event: "AAPL Earnings (Q1)", Importance: "High", Description: "Apple quarterly results (AMC)."},
		{Date: "2026-05-07", Time: "16:00 ET", Event: "NVDA Earnings (Q1)", Importance: "High", Description: "NVIDIA quarterly results (AMC)."},

		// Q2 2026 Earnings (Projected)
		{Date: "2026-07-14", Time: "08:00 ET", Event: "JPM Earnings (Q2)", Importance: "High", Description: "JPMorgan Chase quarterly results (BMO)."},
		{Date: "2026-07-21", Time: "16:00 ET", Event: "NFLX Earnings (Q2)", Importance: "High", Description: "Netflix quarterly results (AMC)."},
		{Date: "2026-07-28", Time: "16:00 ET", Event: "MSFT Earnings (Q2)", Importance: "High", Description: "Microsoft quarterly results (AMC)."},
		{Date: "2026-07-28", Time: "16:00 ET", Event: "TSLA Earnings (Q2)", Importance: "High", Description: "Tesla quarterly results (AMC)."},
		{Date: "2026-07-30", Time: "16:00 ET", Event: "AAPL Earnings (Q2)", Importance: "High", Description: "Apple quarterly results (AMC)."},
		{Date: "2026-08-19", Time: "16:00 ET", Event: "NVDA Earnings (Q2)", Importance: "High", Description: "NVIDIA quarterly results (AMC)."},

		// Q3 2026 Earnings (Projected)
		{Date: "2026-10-13", Time: "08:00 ET", Event: "JPM Earnings (Q3)", Importance: "High", Description: "JPMorgan Chase quarterly results (BMO)."},
		{Date: "2026-10-20", Time: "16:00 ET", Event: "NFLX Earnings (Q3)", Importance: "High", Description: "Netflix quarterly results (AMC)."},
		{Date: "2026-10-27", Time: "16:00 ET", Event: "MSFT Earnings (Q3)", Importance: "High", Description: "Microsoft quarterly results (AMC)."},
		{Date: "2026-10-27", Time: "16:00 ET", Event: "TSLA Earnings (Q3)", Importance: "High", Description: "Tesla quarterly results (AMC)."},
		{Date: "2026-10-29", Time: "16:00 ET", Event: "AAPL Earnings (Q3)", Importance: "High", Description: "Apple quarterly results (AMC)."},
		{Date: "2026-11-18", Time: "16:00 ET", Event: "NVDA Earnings (Q3)", Importance: "High", Description: "NVIDIA quarterly results (AMC)."},
	}

	// Sort by date
	sort.Slice(events, func(i, j int) bool {
		return events[i].Date < events[j].Date
	})

	return events
}

// GetUpcomingEvents filters events to show those between now and the selected expiry date.
func GetUpcomingEvents(expiryDate string) []EconomicEvent {
	allEvents := FetchEconomicEvents()
	var upcoming []EconomicEvent

	now := time.Now().Format("2006-01-02")

	for _, e := range allEvents {
		// Include events from today (or very recent) up to expiry date
		if e.Date >= now && e.Date <= expiryDate {
			upcoming = append(upcoming, e)
		}
	}

	return upcoming
}
