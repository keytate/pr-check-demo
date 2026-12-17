// A minimal HTTPS server for the Keytate pull request check demo.
//
// Its TLS key exchange is pinned to classical curves only, which Keytate Fix
// reports as quantum-vulnerable (no hybrid post-quantum group such as
// X25519MLKEM768). That finding is on purpose: this repository exists to show
// the Keytate check on pull requests.
package main

import (
	"crypto/tls"
	"log"
	"net/http"
	"time"
)

func newServer(addr string) *http.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("hello over TLS\n"))
	})
	return &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
		TLSConfig: &tls.Config{
			MinVersion:       tls.VersionTLS12,
			CurvePreferences: []tls.CurveID{tls.X25519MLKEM768, tls.X25519, tls.CurveP256},
		},
	}
}

func main() {
	srv := newServer(":8443")
	log.Fatal(srv.ListenAndServeTLS("cert.pem", "key.pem"))
}
