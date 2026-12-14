package server

import (
	"fmt"
	"net/http"
	"strings"
)

// Redirect uses status 302 StatusFound by default - this is not a permanent redirect
// We don't accept external or relative paths for security reasons
func Redirect(w http.ResponseWriter, r *http.Request, path string) error {
	// 301 - http.StatusMovedPermanently - permanent redirect
	// 302 - http.StatusFound - tmp redirect
	return RedirectStatus(w, r, path, http.StatusFound)
}

// RedirectStatus redirects setting the status code (for example unauthorized)
// We don't accept external or relative paths for security reasons
func RedirectStatus(w http.ResponseWriter, r *http.Request, path string, status int) error {

	// We check this is an internal path - to redirect externally use RedirectExternal
	if localPath(path) {
		// Status may be any value, e.g.
		// 301 - http.StatusMovedPermanently - permanent redirect
		// 302 - http.StatusFound - tmp redirect
		// 401 - Access denied
		http.Redirect(w, r, path, status)
		return nil
	}

	return fmt.Errorf("server: ignoring insecure redirect to external path %s", path)
}

// RedirectExternal redirects setting the status code
// (for example unauthorized), but does no checks on the path
// Use with caution and only on paths *fixed at compile time*.
func RedirectExternal(w http.ResponseWriter, r *http.Request, path string) error {
	http.Redirect(w, r, path, http.StatusFound)
	return nil
}

// localPath returns true if path is a path on this site.
// The path must start with a single / as browsers read //example.com
// as another site, and must not contain a colon.
// It must not contain a backslash, which some browsers treat as a slash
// (so /\example.com is another site), or a control character,
// as browsers remove tabs and newlines from urls
// (so /<tab>/example.com is read as //example.com).
func localPath(path string) bool {
	if !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") {
		return false
	}
	for i := 0; i < len(path); i++ {
		c := path[i]
		if c == ':' || c == '\\' || c < 0x20 || c == 0x7f {
			return false
		}
	}
	return true
}
