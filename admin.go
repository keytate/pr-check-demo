package main

import (
	"crypto/tls"
	"net/http"
	"time"
)

// newAdminServer serves an admin endpoint over TLS. Its key exchange is
// classical only (P-384), so the Keytate check flags this new line.
func newAdminServer(addr string) *http.Server {
	return &http.Server{
		Addr:              addr,
		ReadHeaderTimeout: 10 * time.Second,
		TLSConfig: &tls.Config{
			MinVersion:       tls.VersionTLS12,
			CurvePreferences: []tls.CurveID{tls.CurveP384},
		},
	}
}
