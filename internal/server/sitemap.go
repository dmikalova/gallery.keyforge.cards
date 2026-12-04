package server

import (
	"context"

	"github.com/dmikalova/mklv-ui/sitemap"

	"github.com/dmikalova/keyforge-gallery/internal/web"
)

// sitemapURLs gives the pages for search engines: the search page, the
// browse pages (/house/dis), and the page of each card. It reads the
// current dataset, so a new dataset gets into the sitemap without a
// deploy. The cards have no date of change, so the URLs have no LastMod.
func (s *Server) sitemapURLs(context.Context) ([]sitemap.URL, error) {
	res, err := s.src.Engine().Search("")
	if err != nil {
		return nil, err
	}

	browse := s.browseURLs()
	urls := make([]sitemap.URL, 0, len(res.Items)+len(browse)+1)
	urls = append(urls, sitemap.URL{Loc: web.Origin + "/"})

	for _, u := range browse {
		urls = append(urls, sitemap.URL{Loc: u})
	}

	seen := map[string]bool{}

	for _, it := range res.Items {
		id := it.Card.ID
		if seen[id] {
			continue
		}

		seen[id] = true
		urls = append(urls, sitemap.URL{Loc: web.Origin + web.CardPageURL(id)})
	}

	return urls, nil
}
