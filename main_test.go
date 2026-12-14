package main

import "testing"

func TestNewServer(t *testing.T) {
	srv := newServer(":0")
	if srv.TLSConfig == nil || srv.TLSConfig.MinVersion == 0 {
		t.Fatal("expected a TLS config with a minimum version")
	}
}
