package catalog

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/dmikalova/keyforge-data/card"

	"github.com/dmikalova/keyforge-gallery/internal/fixture"
)

// TestLoaderReadsTheLanguages checks that the loader reads the languages
// next to the pointer, and reads a language file again only for a new
// version.
func TestLoaderReadsTheLanguages(t *testing.T) {
	ds, err := fixture.Dataset()
	if err != nil {
		t.Fatal(err)
	}

	var (
		srv      *httptest.Server
		version  atomic.Value
		langGets atomic.Int32
	)

	version.Store("v1")

	mux := http.NewServeMux()
	mux.HandleFunc("/"+card.LatestPath, func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).
			Encode(card.Latest{Version: ds.Version, URL: srv.URL + "/" + card.VersionPath(ds.Version)})
	})
	mux.HandleFunc("/"+card.LocalesPath, func(w http.ResponseWriter, _ *http.Request) {
		v, _ := version.Load().(string)
		_ = json.NewEncoder(w).Encode(map[string]card.LocaleEntry{
			"de": {
				Version:    v,
				URL:        srv.URL + "/" + card.LocalizedPath("de", v),
				Cards:      2,
				Translated: 1,
			},
		})
	})
	mux.HandleFunc("/data/cards/", func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, ".de.json") {
			_ = json.NewEncoder(w).Encode(ds)

			return
		}

		langGets.Add(1)
		_ = json.NewEncoder(w).Encode(card.Localized{Locale: "de", Cards: 2, Translated: 1})
	})

	srv = httptest.NewServer(mux)
	t.Cleanup(srv.Close)

	l, err := NewLoader(srv.URL+"/"+card.LatestPath, nil)
	if err != nil {
		t.Fatal(err)
	}

	if got := l.Locales().Languages(); len(got) != 1 {
		t.Fatalf("languages before a refresh = %v", got)
	}

	ctx := context.Background()
	for range 2 {
		if err := l.Refresh(ctx); err != nil {
			t.Fatal(err)
		}
	}

	if !l.Locales().Has("de") || langGets.Load() != 1 {
		t.Fatalf("de loaded %v, %d reads", l.Locales().Has("de"), langGets.Load())
	}

	version.Store("v2")

	if err := l.Refresh(ctx); err != nil || langGets.Load() != 2 {
		t.Fatalf("err %v, %d reads after a new version", err, langGets.Load())
	}
}
