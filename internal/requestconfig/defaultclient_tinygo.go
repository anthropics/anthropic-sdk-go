//go:build tinygo

package requestconfig

import "net/http"

// DefaultHTTPClient returns a new [http.Client] for clients that were not given
// one with option.WithHTTPClient. TinyGo's [http.Transport] has no Clone method
// or ResponseHeaderTimeout field, so [http.DefaultTransport] is used as is.
func DefaultHTTPClient() *http.Client {
	return &http.Client{Transport: http.DefaultTransport}
}
