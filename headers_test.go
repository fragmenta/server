package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestAddCacheHeaders tests the cache headers set are valid
func TestAddCacheHeaders(t *testing.T) {
	w := httptest.NewRecorder()
	AddCacheHeaders(w, 2, "abc123")

	if got := w.Header().Get("Cache-Control"); got != "max-age=172800" {
		t.Errorf("Cache-Control got %q want %q", got, "max-age=172800")
	}
	if got := w.Header().Get("ETag"); got != `"abc123"` {
		t.Errorf("ETag got %q want %q", got, `"abc123"`)
	}

	expires, err := http.ParseTime(w.Header().Get("Expires"))
	if err != nil {
		t.Fatalf("Expires got %q which is not a valid http date: %s", w.Header().Get("Expires"), err)
	}
	want := time.Now().AddDate(0, 0, 2)
	if expires.Before(want.Add(-time.Minute)) || expires.After(want.Add(time.Minute)) {
		t.Errorf("Expires got %s want about %s", expires, want)
	}
}
