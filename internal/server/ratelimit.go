package server

import (
	"net/http"
	"slices"

	"github.com/dmikalova/project-standards/web/ratelimit"
)

// limits are the per-IP request limits (project-standards ADR 0010). A page
// loads many icons, so the icon proxy is exempt. The link preview image is
// exempt too: chat apps fetch it from a few shared IPs.
var limits = ratelimit.Config{
	PerSecond: ratelimit.Default.PerSecond,
	Burst:     ratelimit.Default.Burst,
	PerHour:   ratelimit.Default.PerHour,
	Exempt:    slices.Concat(ratelimit.Default.Exempt, []string{"/icons/", "/og.jpg"}),
}

// limit puts h behind the per-IP request limits.
func limit(h http.Handler) http.Handler {
	return ratelimit.Wrap(h, limits)
}
