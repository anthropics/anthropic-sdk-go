//go:debug x509usefallbackroots=1

package requestconfig

import (
	"crypto/x509"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

var trustTestServers = sync.OnceFunc(func() {
	server := httptest.NewTLSServer(nil)
	defer server.Close()
	roots := x509.NewCertPool()
	roots.AddCert(server.Certificate())
	x509.SetFallbackRoots(roots)
})

func TestDefaultHTTPClientReachesHTTP2ServerFromBareTransport(t *testing.T) {
	trustTestServers()
	server := httptest.NewUnstartedServer(http.NotFoundHandler())
	server.EnableHTTP2 = true
	server.StartTLS()
	defer server.Close()

	original := http.DefaultTransport
	http.DefaultTransport = &http.Transport{MaxIdleConnsPerHost: 100}
	defer func() { http.DefaultTransport = original }()

	res, err := DefaultHTTPClient().Get(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
}
