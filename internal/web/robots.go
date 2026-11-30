package web

import (
	_ "embed"
	"net/http"
	"strings"
)

// Robots is the robots.txt of the site. It turns away the AI crawlers and
// keeps the other crawlers off the queries: each query is a page, so a
// crawler that follows the facet links never runs out of pages.
//
//go:embed robots.txt
var Robots []byte

// Robot tags. Each response gets one in the X-Robots-Tag header. noai and
// noimageai are not a standard, but some AI crawlers read them.
const (
	robotsPage  = "noai, noimageai"
	robotsQuery = "noindex, nofollow, noai, noimageai"
)

// RobotsTag returns the X-Robots-Tag of a request. A query, the batches, the
// live results, the random redirect, and the API are not for an index.
func RobotsTag(r *http.Request) string {
	if r.URL.RawQuery != "" {
		return robotsQuery
	}

	for _, p := range []string{"/api/", "/batch", "/results", "/random"} {
		if strings.HasPrefix(r.URL.Path, p) {
			return robotsQuery
		}
	}

	return robotsPage
}

// NoIndex reports whether the page shows a query. A search engine indexes
// the empty search page and the card pages, not each query.
func (v PageView) NoIndex() bool {
	return v.Query != ""
}

// RobotsHandler serves robots.txt.
func RobotsHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = w.Write(Robots)
}
