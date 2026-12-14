package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestRedirectServer tests that the server used for http redirects
// has timeouts set, and redirects to the host given.
func TestRedirectServer(t *testing.T) {
	server := redirectServer(":80", &redirectHandler{host: "https://example.com"})

	if server.Addr != ":80" {
		t.Errorf("redirectServer got addr %q want :80", server.Addr)
	}
	if server.ReadHeaderTimeout <= 0 || server.ReadTimeout <= 0 || server.WriteTimeout <= 0 || server.IdleTimeout <= 0 {
		t.Errorf("redirectServer has a timeout which is not set: header:%s read:%s write:%s idle:%s",
			server.ReadHeaderTimeout, server.ReadTimeout, server.WriteTimeout, server.IdleTimeout)
	}

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/users/1?page=2", nil)
	server.Handler.ServeHTTP(w, r)
	location := w.Header().Get("Location")
	if w.Code != http.StatusMovedPermanently || location != "https://example.com/users/1?page=2" {
		t.Errorf("redirectServer got code:%d location:%q", w.Code, location)
	}
}
