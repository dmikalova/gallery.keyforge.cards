package server

import (
	"net/http"
	"slices"

	"github.com/dmikalova/project-standards/web/ratelimit"
)

// limits are the per-IP request limits (project-standards ADR 0010). The link
// preview image is exempt: chat apps fetch it from a few shared IPs. The icons
// come from the public bucket, not from this site.
var limits = ratelimit.Config{
	PerSecond: ratelimit.Default.PerSecond,
	Burst:     ratelimit.Default.Burst,
	PerHour:   ratelimit.Default.PerHour,
	Exempt:    slices.Concat(ratelimit.Default.Exempt, []string{"/og.jpg"}),
}

// limit puts h behind the per-IP request limits.
func limit(h http.Handler) http.Handler {
	return ratelimit.Wrap(h, limits)
}
