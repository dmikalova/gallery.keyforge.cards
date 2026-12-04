package server

import (
	"net/http"
	"slices"
	"strings"
	"sync"
	"unicode"

	"github.com/dmikalova/keyforge-data/card"
	"github.com/dmikalova/mklv-ui/layout"

	"github.com/dmikalova/keyforge-gallery/internal/search"
	"github.com/dmikalova/keyforge-gallery/internal/web"
)

// The kinds of browse pages. Each kind is the first part of the path:
// /house/dis, /set/grimreminders, /type/creature, /rarity/rare.
const (
	kindHouse  = "house"
	kindSet    = "set"
	kindType   = "type"
	kindRarity = "rarity"
)

// browseKinds are the kinds in the order of the sitemap.
var browseKinds = []string{kindHouse, kindSet, kindType, kindRarity}

// browsePage is one browse page: the results of one facet term.
type browsePage struct {
	kind string
	// slug is the canonical slug: lowercase letters and digits only. A
	// house, a type, and a rarity use the dataset value (staralliance,
	// tokencreature). A set uses the set slug (grimreminders).
	slug string
	// term is the query of the page, in canonical form (house:dis).
	term string
	// label is the value for people: "Dis", "Grim Reminders".
	label string
}

// path returns the canonical path of the page.
func (p *browsePage) path() string { return "/" + p.kind + "/" + p.slug }

// heading returns the h1 of the page: "Dis cards".
func (p *browsePage) heading() string { return p.label + " cards" }

// browseIndex holds the browse pages of one dataset.
type browseIndex struct {
	pages []*browsePage
	// bySlug finds a page by kind and by each spelling of its value in
	// slug form: the canonical slug, the label, and for a set the code.
	bySlug map[string]map[string]*browsePage
}

// browseCache keeps the browse index of the current dataset. The source
// can swap the dataset at any time, so the cache keys on the engine.
type browseCache struct {
	mu  sync.Mutex
	e   *search.Engine
	idx *browseIndex
}

// browse returns the browse index of the current dataset. It builds the
// index one time for each dataset, from the facets of all cards.
func (s *Server) browse() *browseIndex {
	e := s.src.Engine()

	s.browseCache.mu.Lock()
	defer s.browseCache.mu.Unlock()

	if s.browseCache.e != e || s.browseCache.idx == nil {
		s.browseCache.e = e
		s.browseCache.idx = newBrowseIndex(e)
	}

	return s.browseCache.idx
}

// newBrowseIndex makes the browse pages of every house, set, type, and
// rarity that a card has. The cards without a house get no page.
func newBrowseIndex(e *search.Engine) *browseIndex {
	idx := &browseIndex{bySlug: map[string]map[string]*browsePage{}}
	for _, k := range browseKinds {
		idx.bySlug[k] = map[string]*browsePage{}
	}

	res, err := e.Search("")
	if err != nil {
		return idx
	}

	for _, c := range res.Facets.Houses {
		if c.Value != search.HouseNone {
			idx.add(e, kindHouse, c.Value, c)
		}
	}

	// The key of a set count is the set slug, and the value is the code.
	for _, c := range res.Facets.Sets {
		if c.Key != "" {
			idx.add(e, kindSet, c.Key, c, c.Value)
		}
	}

	for _, c := range res.Facets.Types {
		idx.add(e, kindType, c.Value, c)
	}

	for _, c := range res.Facets.Rarities {
		idx.add(e, kindRarity, c.Value, c)
	}

	return idx
}

// add adds the page of a facet value. The label and the aliases are more
// spellings that redirect to it.
func (idx *browseIndex) add(
	e *search.Engine,
	kind, value string,
	c search.Count,
	aliases ...string,
) {
	p := &browsePage{kind: kind, slug: slugOf(value), term: canonical(e, c.Term), label: c.Label}
	if p.slug == "" || c.N == 0 || idx.bySlug[kind][p.slug] != nil {
		return
	}

	idx.pages = append(idx.pages, p)
	idx.bySlug[kind][p.slug] = p

	for _, a := range append([]string{c.Label}, aliases...) {
		if s := slugOf(a); s != "" && idx.bySlug[kind][s] == nil {
			idx.bySlug[kind][s] = p
		}
	}
}

// find returns the page of a kind and a slug in any spelling, or nil.
func (idx *browseIndex) find(kind, slug string) *browsePage {
	return idx.bySlug[kind][slugOf(slug)]
}

// slugOf returns the slug form of a value: lowercase ASCII letters and
// digits only. "Star Alliance" is "staralliance", and "Æmber Skies" is
// "aemberskies".
func slugOf(v string) string {
	var b strings.Builder

	for _, r := range strings.ToLower(v) {
		switch {
		case r == 'æ':
			b.WriteString("ae")
		case r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r)):
			b.WriteRune(r)
		}
	}

	return b.String()
}

// browseHandler serves the browse pages of a kind (GET /house/{slug}). A
// slug in another spelling (/house/Dis, /set/gr) redirects to the
// canonical path with 301. An unknown slug gets the 404 page.
func (s *Server) browseHandler(kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slug := r.PathValue("slug")

		p := s.browse().find(kind, slug)
		if p == nil {
			layout.NotFoundHandler(web.WithFeedback(s.feedback.Enabled())).ServeHTTP(w, r)

			return
		}

		if p.slug != slug {
			http.Redirect(w, r, p.path(), http.StatusMovedPermanently)

			return
		}

		// A card opened from the page (card=ID) shows as on the search
		// page: the card page is the canonical page then.
		if c := s.src.Engine().Card(r.URL.Query().Get("card")); c != nil {
			s.queryPage(w, r, p.term, c, nil)

			return
		}

		s.queryPage(w, r, p.term, nil, p)
	}
}

// landing returns the heading part of a browse page from its results: the
// houses and the sets of the cards, in the facet order.
func landing(p *browsePage, res *search.Result) *web.Landing {
	var houses, setList []string

	for _, c := range res.Facets.Houses {
		if c.N > 0 && c.Value != search.HouseNone {
			houses = append(houses, c.Label)
		}
	}

	for _, c := range res.Facets.Sets {
		if c.N > 0 {
			setList = append(setList, c.Label)
		}
	}

	return web.NewLanding(web.LandingInfo{
		Kind: p.kind, Label: p.label, Path: p.path(), Heading: p.heading(),
		Count: len(res.Items), Houses: houses, Sets: setList,
	})
}

// browseLinks returns the links of a card to its browse pages: its house,
// its type, and the sets of its printings.
func (s *Server) browseLinks(c *card.Card) []web.BrowseLink {
	idx := s.browse()

	var out []web.BrowseLink

	add := func(kind, value string) {
		p := idx.find(kind, value)
		if p == nil {
			return
		}

		l := web.BrowseLink{Label: p.heading(), URL: p.path()}
		if !slices.Contains(out, l) {
			out = append(out, l)
		}
	}

	add(kindHouse, search.ParentHouse(search.HouseOf(c)))
	add(kindType, c.Type)

	for _, p := range c.Printings {
		add(kindSet, p.Set)
	}

	return out
}

// browseURLs returns the absolute URLs of the browse pages for the
// sitemap.
func (s *Server) browseURLs() []string {
	idx := s.browse()
	out := make([]string, len(idx.pages))

	for i, p := range idx.pages {
		out[i] = web.Origin + p.path()
	}

	return out
}
