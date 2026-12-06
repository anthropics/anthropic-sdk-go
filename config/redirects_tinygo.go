//go:build tinygo

package config

import "net/http"

// WithoutRedirects returns a copy of client that does not follow redirects,
// for sending token requests: a 307 or 308 would replay the body, which
// carries the credential, to a host [RequireSecureTokenEndpoint] never saw.
// The transport, timeout and cookie jar carry over, and client is not modified.
// TinyGo's net/http.Client has no CheckRedirect field because it never follows
// redirects, so a copy of client already has the required behavior.
func WithoutRedirects(client *http.Client) *http.Client {
	c := *client
	return &c
}
