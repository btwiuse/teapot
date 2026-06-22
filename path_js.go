//go:build js

package main

import (
	"net/url"
	"syscall/js"
)

func init() {
	window := js.Global()
	location := window.Get("location")
	if location.Get("protocol").String() == "blob:" {
		u, err := url.Parse(location.Get("pathname").String())
		if err == nil {
			Pathname = u.Path
		}
	} else {
		Pathname = location.Get("pathname").String()
	}
}
