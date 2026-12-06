//go:build tinygo

package requestconfig

// TinyGo's crypto/tls has no CertificateVerificationError type.
func isCertVerificationError(err error) bool { return false }
