package main

import (
	"net/url"
	"strings"
)

// todo: make more robust
func TransformGifUrl(uri *url.URL) {
	switch uri.Hostname() {
	case "tenor.com":
		if !strings.HasSuffix(uri.Path, ".gif") {
			uri.Path += ".gif"
		}
	}
}
