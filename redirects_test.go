package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestRedirect tests that we redirect only to paths on this site
func TestRedirect(t *testing.T) {
	tests := []struct {
		path string
		ok   bool
	}{
		{"/", true},
		{"/users/1/update", true},
		{"/pages?page=2&q=a+b#top", true},
		{"", false},
		{"users", false},
		{"https://example.com", false},
		{"/https://example.com", false},
		{"javascript:alert(1)", false},
		{"//example.com", false},
		{"///example.com", false},
		{"/\\example.com", false},
		{"\\\\example.com", false},
		{"/\t/example.com", false},
		{"/\n/example.com", false},
		{"/\r/example.com", false},
		{"/users\x00", false},
		{"/users\x7f", false},
	}

	for _, tt := range tests {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		err := Redirect(w, r, tt.path)
		location := w.Header().Get("Location")
		if tt.ok {
			if err != nil || w.Code != http.StatusFound || location != tt.path {
				t.Errorf("Redirect(%q) got err:%v code:%d location:%q, want redirect", tt.path, err, w.Code, location)
			}
			continue
		}
		if err == nil || location != "" {
			t.Errorf("Redirect(%q) got err:%v location:%q, want error and no redirect", tt.path, err, location)
		}
	}
}

// TestRedirectStatus tests that the status given is used
func TestRedirectStatus(t *testing.T) {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	err := RedirectStatus(w, r, "/users/login", http.StatusMovedPermanently)
	if err != nil || w.Code != http.StatusMovedPermanently {
		t.Errorf("RedirectStatus got err:%v code:%d", err, w.Code)
	}
}
