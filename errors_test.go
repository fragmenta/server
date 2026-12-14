package server

import (
	"errors"
	"strings"
	"testing"
)

// TestFileLine tests that FileLine handles file paths of any length,
// as paths of fewer than four elements used to panic.
func TestFileLine(t *testing.T) {
	tests := []struct {
		file string
		line int
		want string
	}{
		{"/Users/name/go/src/github.com/fragmenta/server/errors.go", 10, "github.com/fragmenta/server/errors.go:10"},
		{"a/b/c/d.go", 4, "a/b/c/d.go:4"},
		{"app/src/main.go", 3, "app/src/main.go:3"},
		{"app/main.go", 2, "app/main.go:2"},
		{"main.go", 1, "main.go:1"},
		{"", 0, ":0"},
	}

	for _, tt := range tests {
		e := &StatusError{Err: errors.New("test"), Status: 500, File: tt.file, Line: tt.line}
		got := e.FileLine()
		if got != tt.want {
			t.Errorf("FileLine(%q) got %q want %q", tt.file, got, tt.want)
		}
		// Error and String call FileLine, so should not panic either
		if !strings.Contains(e.Error(), tt.want) || !strings.Contains(e.String(), tt.want) {
			t.Errorf("FileLine(%q) not found in %q or %q", tt.file, e.Error(), e.String())
		}
	}
}

// TestErrorCaller tests that errors record the file they were created in
func TestErrorCaller(t *testing.T) {
	err := NotFoundError(errors.New("test"))
	if !strings.Contains(err.FileLine(), "errors_test.go:") {
		t.Errorf("FileLine got %q want errors_test.go", err.FileLine())
	}
}
