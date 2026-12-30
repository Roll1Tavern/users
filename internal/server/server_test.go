package server_test

import (
	"net/http"
	"testing"

	"github.com/Roll1Tavern/users/internal/server"
)

func TestNewSetsTimeouts(t *testing.T) {
	srv := server.New("127.0.0.1:0", http.NotFoundHandler())

	if srv.Addr != "127.0.0.1:0" {
		t.Errorf("expected addr 127.0.0.1:0, got %q", srv.Addr)
	}
	if srv.ReadHeaderTimeout <= 0 || srv.ReadTimeout <= 0 || srv.WriteTimeout <= 0 || srv.IdleTimeout <= 0 {
		t.Errorf("expected every timeout to be set, got %+v", srv)
	}
}
