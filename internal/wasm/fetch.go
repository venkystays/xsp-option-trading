//go:build js && wasm

package wasm

import (
	"encoding/json"
	"errors"
	"syscall/js"
)

// Fetch performs an HTTP GET request using JavaScript's fetch API.
// Returns the response body as a string.
func Fetch(url string) (string, error) {
	// Create a promise channel
	done := make(chan struct{})
	var result string
	var fetchErr error

	// Get the global fetch function
	fetch := js.Global().Get("fetch")

	// Create options object with headers
	options := js.Global().Get("Object").New()
	headers := js.Global().Get("Object").New()
	headers.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	options.Set("headers", headers)
	options.Set("mode", "cors")

	// Call fetch
	promise := fetch.Invoke(url, options)

	// Handle the response
	thenFunc := js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		response := args[0]

		// Check if response is ok
		if !response.Get("ok").Bool() {
			status := response.Get("status").Int()
			statusText := response.Get("statusText").String()
			fetchErr = &FetchError{Status: status, Message: statusText}
			close(done)
			return nil
		}

		// Get text from response
		textPromise := response.Call("text")
		textThen := js.FuncOf(func(this js.Value, args []js.Value) interface{} {
			result = args[0].String()
			close(done)
			return nil
		})
		textCatch := js.FuncOf(func(this js.Value, args []js.Value) interface{} {
			fetchErr = errors.New("failed to read response body")
			close(done)
			return nil
		})
		textPromise.Call("then", textThen).Call("catch", textCatch)

		return nil
	})

	catchFunc := js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		errMsg := "fetch error"
		if len(args) > 0 {
			errMsg = args[0].Get("message").String()
		}
		fetchErr = errors.New(errMsg)
		close(done)
		return nil
	})

	promise.Call("then", thenFunc).Call("catch", catchFunc)

	// Wait for completion
	<-done

	return result, fetchErr
}

// FetchWithHeaders performs an HTTP request with custom headers
func FetchWithHeaders(url string, headers map[string]string) (string, error) {
	done := make(chan struct{})
	var result string
	var fetchErr error

	fetch := js.Global().Get("fetch")
	options := js.Global().Get("Object").New()
	jsHeaders := js.Global().Get("Object").New()

	for key, value := range headers {
		jsHeaders.Set(key, value)
	}

	options.Set("headers", jsHeaders)
	options.Set("mode", "cors")

	promise := fetch.Invoke(url, options)

	thenFunc := js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		response := args[0]

		if !response.Get("ok").Bool() {
			status := response.Get("status").Int()
			statusText := response.Get("statusText").String()
			fetchErr = &FetchError{Status: status, Message: statusText}
			close(done)
			return nil
		}

		textPromise := response.Call("text")
		textThen := js.FuncOf(func(this js.Value, args []js.Value) interface{} {
			result = args[0].String()
			close(done)
			return nil
		})
		textPromise.Call("then", textThen)

		return nil
	})

	catchFunc := js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		fetchErr = errors.New("fetch error")
		close(done)
		return nil
	})

	promise.Call("then", thenFunc).Call("catch", catchFunc)
	<-done

	return result, fetchErr
}

// FetchJSON performs fetch and parses response as JSON
func FetchJSON(url string, target interface{}) error {
	body, err := Fetch(url)
	if err != nil {
		return err
	}

	return json.Unmarshal([]byte(body), target)
}

// PostJSON performs a POST request with JSON payload
func PostJSON(url string, payload interface{}) (string, error) {
	done := make(chan struct{})
	var result string
	var fetchErr error

	jsonPayload, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	fetch := js.Global().Get("fetch")
	options := js.Global().Get("Object").New()
	headers := js.Global().Get("Object").New()

	headers.Set("Content-Type", "application/json")
	headers.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36")

	options.Set("method", "POST")
	options.Set("headers", headers)
	options.Set("body", string(jsonPayload))
	options.Set("mode", "cors")

	promise := fetch.Invoke(url, options)

	thenFunc := js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		response := args[0]

		if !response.Get("ok").Bool() {
			status := response.Get("status").Int()
			statusText := response.Get("statusText").String()
			fetchErr = &FetchError{Status: status, Message: statusText}
			close(done)
			return nil
		}

		textPromise := response.Call("text")
		textThen := js.FuncOf(func(this js.Value, args []js.Value) interface{} {
			result = args[0].String()
			close(done)
			return nil
		})
		textPromise.Call("then", textThen)

		return nil
	})

	catchFunc := js.FuncOf(func(this js.Value, args []js.Value) interface{} {
		fetchErr = errors.New("POST request failed")
		close(done)
		return nil
	})

	promise.Call("then", thenFunc).Call("catch", catchFunc)
	<-done

	return result, fetchErr
}

// FetchError represents a fetch operation error
type FetchError struct {
	Status  int
	Message string
}

func (e *FetchError) Error() string {
	return e.Message
}
