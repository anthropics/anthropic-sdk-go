//go:build !tinygo

package requestconfig

import "crypto/tls"

func isCertVerificationError(err error) bool {
	_, ok := err.(*tls.CertificateVerificationError)
	return ok
}
