//go:build js

package main

import (
	"syscall/js"
)

func init() {
	window := js.Global()
	location := window.Get("location")
	Pathname = location.Get("pathname").String()
}
