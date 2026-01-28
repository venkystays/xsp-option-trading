//go:build js && wasm

package wasm

import (
	"syscall/js"
)

// Document returns the global document object
func Document() js.Value {
	return js.Global().Get("document")
}

// GetElementByID returns an element by its ID
func GetElementByID(id string) js.Value {
	return Document().Call("getElementById", id)
}

// SetInnerHTML sets the innerHTML of an element
func SetInnerHTML(id, html string) {
	elem := GetElementByID(id)
	if !elem.IsNull() && !elem.IsUndefined() {
		elem.Set("innerHTML", html)
	}
}

// SetTextContent sets the textContent of an element
func SetTextContent(id, text string) {
	elem := GetElementByID(id)
	if !elem.IsNull() && !elem.IsUndefined() {
		elem.Set("textContent", text)
	}
}

// AddClass adds a CSS class to an element
func AddClass(id, className string) {
	elem := GetElementByID(id)
	if !elem.IsNull() && !elem.IsUndefined() {
		elem.Get("classList").Call("add", className)
	}
}

// RemoveClass removes a CSS class from an element
func RemoveClass(id, className string) {
	elem := GetElementByID(id)
	if !elem.IsNull() && !elem.IsUndefined() {
		elem.Get("classList").Call("remove", className)
	}
}

// SetAttribute sets an attribute on an element
func SetAttribute(id, attr, value string) {
	elem := GetElementByID(id)
	if !elem.IsNull() && !elem.IsUndefined() {
		elem.Call("setAttribute", attr, value)
	}
}

// GetAttribute gets an attribute from an element
func GetAttribute(id, attr string) string {
	elem := GetElementByID(id)
	if !elem.IsNull() && !elem.IsUndefined() {
		return elem.Call("getAttribute", attr).String()
	}
	return ""
}

// GetValue gets the value of a form element
func GetValue(id string) string {
	elem := GetElementByID(id)
	if !elem.IsNull() && !elem.IsUndefined() {
		return elem.Get("value").String()
	}
	return ""
}

// SetValue sets the value of a form element
func SetValue(id, value string) {
	elem := GetElementByID(id)
	if !elem.IsNull() && !elem.IsUndefined() {
		elem.Set("value", value)
	}
}

// AddEventListener adds an event listener to an element
func AddEventListener(id, event string, callback func(this js.Value, args []js.Value) interface{}) {
	elem := GetElementByID(id)
	if !elem.IsNull() && !elem.IsUndefined() {
		elem.Call("addEventListener", event, js.FuncOf(callback))
	}
}

// CreateElement creates a new DOM element
func CreateElement(tag string) js.Value {
	return Document().Call("createElement", tag)
}

// AppendChild appends a child element to a parent
func AppendChild(parentID string, child js.Value) {
	parent := GetElementByID(parentID)
	if !parent.IsNull() && !parent.IsUndefined() {
		parent.Call("appendChild", child)
	}
}

// QuerySelector returns the first element matching the selector
func QuerySelector(selector string) js.Value {
	return Document().Call("querySelector", selector)
}

// QuerySelectorAll returns all elements matching the selector
func QuerySelectorAll(selector string) js.Value {
	return Document().Call("querySelectorAll", selector)
}

// ConsoleLog logs a message to the browser console
func ConsoleLog(msg string) {
	js.Global().Get("console").Call("log", msg)
}

// ConsoleError logs an error to the browser console
func ConsoleError(msg string) {
	js.Global().Get("console").Call("error", msg)
}

// Alert shows a browser alert
func Alert(msg string) {
	js.Global().Call("alert", msg)
}

// Show makes an element visible
func Show(id string) {
	elem := GetElementByID(id)
	if !elem.IsNull() && !elem.IsUndefined() {
		elem.Get("style").Set("display", "")
	}
}

// Hide hides an element
func Hide(id string) {
	elem := GetElementByID(id)
	if !elem.IsNull() && !elem.IsUndefined() {
		elem.Get("style").Set("display", "none")
	}
}

// SetStyle sets a CSS style property on an element
func SetStyle(id, property, value string) {
	elem := GetElementByID(id)
	if !elem.IsNull() && !elem.IsUndefined() {
		elem.Get("style").Set(property, value)
	}
}
