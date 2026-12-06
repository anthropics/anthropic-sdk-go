//go:build !tinygo

// Package httpdump wraps net/http/httputil's dump helpers, which TinyGo's
// standard library does not provide.
package httpdump

import (
	"net/http"
	"net/http/httputil"
)

func DumpRequest(req *http.Request, body bool) ([]byte, error) {
	return httputil.DumpRequest(req, body)
}

func DumpRequestOut(req *http.Request, body bool) ([]byte, error) {
	return httputil.DumpRequestOut(req, body)
}

func DumpResponse(resp *http.Response, body bool) ([]byte, error) {
	return httputil.DumpResponse(resp, body)
}
