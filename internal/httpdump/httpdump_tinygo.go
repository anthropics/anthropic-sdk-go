//go:build tinygo

// Package httpdump provides a TinyGo-compatible replacement for the
// net/http/httputil dump helpers, which TinyGo's standard library lacks.
package httpdump

import (
	"bytes"
	"io"
	"net/http"
)

func DumpRequest(req *http.Request, body bool) ([]byte, error) {
	return dumpRequest(req, body)
}

func DumpRequestOut(req *http.Request, body bool) ([]byte, error) {
	return dumpRequest(req, body)
}

func dumpRequest(req *http.Request, body bool) ([]byte, error) {
	r := req.Clone(req.Context())
	r.Body = req.Body
	var saved []byte
	if body && req.Body != nil && req.Body != http.NoBody {
		var err error
		if saved, err = io.ReadAll(req.Body); err != nil {
			return nil, err
		}
		req.Body.Close()
		req.Body = io.NopCloser(bytes.NewReader(saved))
		r.Body = io.NopCloser(bytes.NewReader(saved))
		r.ContentLength = int64(len(saved))
	} else if !body {
		r.Body = nil
		r.ContentLength = 0
	}
	var buf bytes.Buffer
	if err := r.Write(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func DumpResponse(resp *http.Response, body bool) ([]byte, error) {
	r := *resp
	if body && resp.Body != nil {
		saved, err := io.ReadAll(resp.Body)
		if err != nil {
			return nil, err
		}
		resp.Body.Close()
		resp.Body = io.NopCloser(bytes.NewReader(saved))
		r.Body = io.NopCloser(bytes.NewReader(saved))
		r.ContentLength = int64(len(saved))
		r.TransferEncoding = nil
	} else if !body {
		r.Body = nil
		r.ContentLength = 0
	}
	var buf bytes.Buffer
	if err := r.Write(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
