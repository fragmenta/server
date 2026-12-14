package server

import (
	"fmt"
	"net/http"
	"time"
)

//

// daysToSeconds is a time constant for converting days to seconds
const daysToSeconds = 86400

// AddCacheHeaders adds Cache-Control, Expires and Etag headers
// using the age in days and content hash provided
func AddCacheHeaders(w http.ResponseWriter, days int, hash string) {
	// Cache for the given age in days
	w.Header().Set("Cache-Control", fmt.Sprintf("max-age=%d", days*daysToSeconds))

	// Set an expires header in the http date format - Mon, 02 Jan 2006 15:04:05 GMT
	w.Header().Set("Expires", time.Now().AddDate(0, 0, days).UTC().Format(http.TimeFormat))

	// For etag send the hash given
	w.Header().Set("ETag", fmt.Sprintf("\"%s\"", hash))
}
