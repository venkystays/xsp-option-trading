//go:build js && wasm

package main

import (
	"option-info/internal/wasm"
	"syscall/js"
)

// Global dashboard instance
var dashboard *wasm.Dashboard

func main() {
	wasm.ConsoleLog("XSP Option Trading Dashboard - WASM Loaded (Refactored)")

	// Initialize dashboard
	dashboard = wasm.NewDashboard()

	// Register global JavaScript functions
	js.Global().Set("loadDashboard", js.FuncOf(loadDashboard))
	js.Global().Set("changeExpiration", js.FuncOf(changeExpiration))
	js.Global().Set("refreshData", js.FuncOf(refreshData))

	// Initial load
	go func() {
		if err := dashboard.LoadDashboard(""); err != nil {
			wasm.ConsoleError("Failed to load initial dashboard: " + err.Error())
		}
	}()

	// Keep the program running
	select {}
}

// loadDashboard is called from JavaScript to load the dashboard
func loadDashboard(this js.Value, args []js.Value) interface{} {
	expiry := ""
	if len(args) > 0 && !args[0].IsNull() && !args[0].IsUndefined() {
		expiry = args[0].String()
	}

	go func() {
		if err := dashboard.LoadDashboard(expiry); err != nil {
			wasm.ConsoleError("Failed to load dashboard: " + err.Error())
		}
	}()

	return nil
}

// changeExpiration handles expiration dropdown changes
func changeExpiration(this js.Value, args []js.Value) interface{} {
	if len(args) > 0 {
		expiry := args[0].String()
		go func() {
			if err := dashboard.ChangeExpiration(expiry); err != nil {
				wasm.ConsoleError("Failed to change expiration: " + err.Error())
			}
		}()
	}
	return nil
}

// refreshData forces a data refresh
func refreshData(this js.Value, args []js.Value) interface{} {
	go func() {
		if err := dashboard.RefreshData(); err != nil {
			wasm.ConsoleError("Failed to refresh data: " + err.Error())
		}
	}()
	return nil
}