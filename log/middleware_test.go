package log

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestRequestIDMissing tests that a request without a request id
// returns nil and a blank trace, as GetRequestID used to panic.
func TestRequestIDMissing(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)

	rid := GetRequestID(r)
	if rid != nil {
		t.Errorf("GetRequestID got %v want nil", rid)
	}
	if rid.String() != "" {
		t.Errorf("String on nil request id got %q want blank", rid.String())
	}
	if Trace(r) != "" {
		t.Errorf("Trace got %q want blank", Trace(r))
	}
}

// TestRequestID tests that a request id set on a request is returned.
func TestRequestID(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	rid := newRequestID()
	r = SetRequestID(r, rid)

	if GetRequestID(r) != rid {
		t.Errorf("GetRequestID got %v want %v", GetRequestID(r), rid)
	}
	if len(rid.String()) != 19 || Trace(r) != rid.String() {
		t.Errorf("Trace got %q want %q", Trace(r), rid.String())
	}
}

// TestMiddlewareRequestID tests that the middleware sets a request id for handlers.
func TestMiddlewareRequestID(t *testing.T) {
	var trace string
	h := Middleware(func(w http.ResponseWriter, r *http.Request) {
		trace = Trace(r)
	})
	h(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))
	if len(trace) != 19 {
		t.Errorf("Trace in handler got %q want request id", trace)
	}
}

// TestMiddlewarePath tests that the middleware logs the escaped path of requests,
// without the query string, which may contain secrets.
func TestMiddlewarePath(t *testing.T) {
	var buf bytes.Buffer
	saved := loggers
	loggers = []StructuredLogger{&Default{Level: LevelDebug, Writer: &buf}}
	defer func() { loggers = saved }()

	h := Middleware(func(w http.ResponseWriter, r *http.Request) {})
	r := httptest.NewRequest(http.MethodGet, "/users/password%0Aforged%20line?token=SECRETTOKEN&page=2", nil)
	h(httptest.NewRecorder(), r)

	output := buf.String()
	if strings.Count(output, "url:/users/password%0Aforged%20line ") != 2 {
		t.Errorf("middleware did not log escaped path for request and response, got:%q", output)
	}
	if strings.Contains(output, "SECRETTOKEN") || strings.Contains(output, "token") || strings.Contains(output, "?") {
		t.Errorf("middleware logged query string, got:%q", output)
	}
	if strings.Count(output, "\n") != 2 {
		t.Errorf("middleware logged %d lines want 2, got:%q", strings.Count(output, "\n"), output)
	}
}
