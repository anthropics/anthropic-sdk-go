//go:build !tinygo

package config

import "net/http"

// WithoutRedirects returns a copy of client that does not follow redirects,
// for sending token requests: a 307 or 308 would replay the body, which
// carries the credential, to a host [RequireSecureTokenEndpoint] never saw.
// The transport, timeout and cookie jar carry over, and client is not modified.
func WithoutRedirects(client *http.Client) *http.Client {
	c := *client
	c.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &c
}
