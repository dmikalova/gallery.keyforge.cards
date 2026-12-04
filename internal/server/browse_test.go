package server

import (
	"bytes"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/dmikalova/mklv-ui/robots"
)

// TestBrowsePages checks that each browse page has the results of its
// term, its own title, one h1, a canonical link to itself, and no noindex.
func TestBrowsePages(t *testing.T) {
	h := handler(t)

	for _, tc := range []struct {
		path, query, title, intro string
	}{
		{"/house/dis", "house:dis", "Dis cards", " in "},
		{"/house/staralliance", "house:staralliance", "Star Alliance cards", " in "},
		{"/set/grimreminders", "set:gr", "Grim Reminders cards", " house"},
		{"/type/creature", "type:creature", "Creature cards", " houses and "},
		{"/rarity/rare", "rarity:rare", "Rare cards", " houses and "},
	} {
		w := get(t, h, tc.path)
		if w.Code != http.StatusOK {
			t.Errorf("%s: status %d", tc.path, w.Code)

			continue
		}

		body := w.Body.String()
		canon := "https://gallery.keyforge.cards" + tc.path

		for _, want := range []string{
			"<title>" + tc.title + " · KeyForge card gallery</title>",
			"<h1>" + tc.title + "</h1>",
			`<link rel="canonical" href="` + canon + `">`,
			`<meta property="og:url" content="` + canon + `">`,
			`<meta name="description" content="Browse all `,
			`value="` + tc.query + `"`,
			tc.intro,
		} {
			if !strings.Contains(body, want) {
				t.Errorf("%s: no %q", tc.path, want)
			}
		}

		if n := strings.Count(body, "<h1"); n != 1 {
			t.Errorf("%s: %d h1, want 1", tc.path, n)
		}

		if strings.Contains(body, "noindex") {
			t.Errorf("%s: the page has noindex", tc.path)
		}

		if got := w.Header().Get("X-Robots-Tag"); got != robots.TagPage {
			t.Errorf("%s: X-Robots-Tag %q", tc.path, got)
		}

		// The page shows the same results as the search, with links to the
		// card pages.
		search := get(t, h, "/?q="+url.QueryEscape(tc.query)).Body.String()
		if got, want := tiles(body), tiles(search); len(got) == 0 || !slices.Equal(got, want) {
			t.Errorf("%s: tiles %v, want %v", tc.path, got, want)
		}
	}
}

var tileRE = regexp.MustCompile(`<a class="tile" href="(/card/[^"]+)"`)

// tiles returns the card links of the tiles of a page.
func tiles(body string) []string {
	var out []string
	for _, m := range tileRE.FindAllStringSubmatch(body, -1) {
		out = append(out, m[1])
	}

	return out
}

// TestBrowseRedirects checks that another spelling of a slug redirects to
// the canonical path, and that an unknown slug is a 404 page without a
// canonical link.
func TestBrowseRedirects(t *testing.T) {
	h := handler(t)

	for from, to := range map[string]string{
		"/house/Dis":              "/house/dis",
		"/house/DIS":              "/house/dis",
		"/house/star-alliance":    "/house/staralliance",
		"/house/Star%20Alliance":  "/house/staralliance",
		"/set/gr":                 "/set/grimreminders",
		"/set/GR":                 "/set/grimreminders",
		"/set/grim-reminders":     "/set/grimreminders",
		"/set/as":                 "/set/aemberskies",
		"/set/%C3%86mber%20Skies": "/set/aemberskies",
		"/type/Creature":          "/type/creature",
		"/rarity/RARE":            "/rarity/rare",
	} {
		w := get(t, h, from)
		if w.Code != http.StatusMovedPermanently || w.Header().Get("Location") != to {
			t.Errorf("%s: %d %q, want 301 %q", from, w.Code, w.Header().Get("Location"), to)
		}
	}

	for _, path := range []string{
		"/house/nosuch", "/set/nosuch", "/type/nosuch", "/rarity/nosuch", "/house/none",
		"/house/", "/house/dis/",
	} {
		w := get(t, h, path)
		if w.Code != http.StatusNotFound {
			t.Errorf("%s: status %d, want 404", path, w.Code)
		}

		if bytes.Contains(w.Body.Bytes(), []byte(`rel="canonical"`)) {
			t.Errorf("%s: the 404 page has a canonical link", path)
		}
	}
}

// TestBrowseLinks checks the sitemap entries of the browse pages, the
// links from a card page to them, and that robots.txt allows them.
func TestBrowseLinks(t *testing.T) {
	h := handler(t)

	sm := get(t, h, "/sitemap.xml").Body.String()
	for _, path := range []string{
		"/house/dis", "/house/staralliance", "/set/grimreminders", "/set/aemberskies",
		"/type/creature", "/rarity/rare",
	} {
		if !strings.Contains(sm, "<loc>https://gallery.keyforge.cards"+path+"</loc>") {
			t.Errorf("the sitemap has no %s", path)
		}

		if w := get(t, h, path); w.Code != http.StatusOK {
			t.Errorf("%s: status %d", path, w.Code)
		}
	}

	card := get(t, h, "/card/troll-brobnar").Body.String()
	for _, want := range []string{
		`<nav class="browse" aria-label="Browse">`,
		`<a href="/house/brobnar">Brobnar cards</a>`,
		`<a href="/type/creature">Creature cards</a>`,
		`<a href="/set/`,
	} {
		if !strings.Contains(card, want) {
			t.Errorf("the card page has no %s", want)
		}
	}

	rb := get(t, h, "/robots.txt").Body.String()
	for _, k := range browseKinds {
		if strings.Contains(rb, "Disallow: /"+k) {
			t.Errorf("robots.txt blocks /%s/", k)
		}
	}

	// A free query stays noindex.
	if body := get(t, h, "/?q=house%3Adis").Body.String(); !strings.Contains(body, "noindex") {
		t.Error("a query page has no noindex")
	}
}

func TestSlugOf(t *testing.T) {
	for in, want := range map[string]string{
		"Star Alliance":  "staralliance",
		"Æmber Skies":    "aemberskies",
		"Token Creature": "tokencreature",
		"VM23":           "vm23",
		"dis/../x":       "disx",
	} {
		if got := slugOf(in); got != want {
			t.Errorf("slugOf(%q) = %q, want %q", in, got, want)
		}
	}
}
