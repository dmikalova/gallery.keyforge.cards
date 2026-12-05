// Package locale holds the card translations that keyforge-data publishes:
// one file for each language (card.Localized). It gives the languages of
// the Language dialog, and the text of a card in one language with the
// English value for each field that has no translation.
package locale

import (
	"maps"
	"slices"
	"strconv"

	"github.com/dmikalova/keyforge-data/card"
	"github.com/dmikalova/mklv-ui/lang"

	"github.com/dmikalova/keyforge-gallery/internal/search"
)

// English is the language of the dataset.
const English = "en"

// Tag returns the BCP 47 tag of a Master Vault language code: "zhhans"
// becomes "zh-Hans". The other codes are the same.
func Tag(mv string) string {
	switch mv {
	case "zhhans":
		return "zh-Hans"
	case "zhhant":
		return "zh-Hant"
	default:
		return mv
	}
}

// Catalog is the set of the loaded languages. The zero Catalog has
// English only.
type Catalog struct {
	byTag map[string]*card.Localized
	langs []lang.Language
}

// New returns the catalog of the language files.
func New(files []*card.Localized) *Catalog {
	c := &Catalog{byTag: map[string]*card.Localized{}}

	for _, f := range files {
		if f == nil || f.Locale == "" {
			continue
		}

		c.byTag[Tag(f.Locale)] = f
	}

	c.langs = []lang.Language{{Code: English}}
	for _, tag := range slices.Sorted(maps.Keys(c.byTag)) {
		f := c.byTag[tag]
		c.langs = append(c.langs, lang.Language{Code: tag, Note: share(f.Translated, f.Cards)})
	}

	return c
}

// share returns the share of the cards with a translation, such as "90%".
func share(n, of int) string {
	if of <= 0 {
		return ""
	}

	return strconv.Itoa(n*100/of) + "%"
}

// Languages returns the languages of the Language dialog: English first,
// then the loaded languages by tag.
func (c *Catalog) Languages() []lang.Language {
	if c == nil || len(c.langs) == 0 {
		return []lang.Language{{Code: English}}
	}

	return c.langs
}

// Has reports whether the catalog has the language.
func (c *Catalog) Has(tag string) bool {
	if c == nil {
		return tag == English
	}

	_, ok := c.byTag[tag]

	return ok || tag == English
}

// Text returns the text of one language. English and an unknown language
// give the zero Text, which keeps every English value.
func (c *Catalog) Text(tag string) Text {
	if c == nil {
		return Text{}
	}

	f := c.byTag[tag]
	if f == nil {
		return Text{}
	}

	return Text{tag: tag, cards: f.Printings}
}

// Text is the translation of the cards in one language.
type Text struct {
	tag   string
	cards map[string]map[string]card.Localization
}

// Tag returns the language tag, or "en" for the zero Text.
func (t Text) Tag() string {
	if t.tag == "" {
		return English
	}

	return t.tag
}

// English reports whether the text is the English text.
func (t Text) English() bool { return t.cards == nil }

// any returns the first non-empty value of a field in the translations of
// the card's printings, newest first.
func (t Text) any(c *card.Card, field func(card.Localization) bool) (card.Localization, bool) {
	m := t.cards[c.ID]
	if m == nil {
		return card.Localization{}, false
	}

	for _, p := range slices.Backward(c.Printings) {
		if l, ok := m[p.Key()]; ok && field(l) {
			return l, true
		}
	}

	return card.Localization{}, false
}

// Title returns the title of a card in the language, or the English title.
func (t Text) Title(c *card.Card) string {
	if l, ok := t.any(c, func(l card.Localization) bool { return l.Title != "" }); ok {
		return l.Title
	}

	return c.Title
}

// Printing returns the translation of one printing of a card. Each field
// that the printing has no translation of takes the translation of another
// printing of the card: the title, the traits and the text. The flavor
// text and the image belong to the printing. An empty field means the
// English value.
func (t Text) Printing(c *card.Card, i int) card.Localization {
	if t.cards == nil || i < 0 || i >= len(c.Printings) {
		return card.Localization{}
	}

	out := t.cards[c.ID][c.Printings[i].Key()]

	if out.Title == "" {
		if l, ok := t.any(c, func(l card.Localization) bool { return l.Title != "" }); ok {
			out.Title = l.Title
		}
	}

	if len(out.Traits) == 0 {
		if l, ok := t.any(c, func(l card.Localization) bool { return len(l.Traits) > 0 }); ok {
			out.Traits = l.Traits
		}
	}

	// A printing with its own English text (card.Printing.Text) keeps it
	// when it has no translation: the text of another printing is another
	// text.
	if out.Text == "" && c.Printings[i].Text == "" {
		if l, ok := t.any(c, func(l card.Localization) bool { return l.Text != "" }); ok {
			out.Text = l.Text
		}
	}

	return out
}

// HasImage reports whether a printing of a card has an image in the
// language.
func (t Text) HasImage(c *card.Card, p *card.Printing) bool {
	if t.cards == nil || p == nil {
		return false
	}

	return t.cards[c.ID][p.Key()].Image != ""
}

// Local returns the titles and the texts of the cards in every loaded
// language, for the search (search.Engine.SetLocal).
func (c *Catalog) Local() *search.Local {
	l := &search.Local{Titles: map[string][]string{}, Texts: map[string][]string{}}
	if c == nil {
		return l
	}

	for _, tag := range slices.Sorted(maps.Keys(c.byTag)) {
		for id, prints := range c.byTag[tag].Printings {
			for _, key := range slices.Sorted(maps.Keys(prints)) {
				p := prints[key]
				if p.Title != "" && !slices.Contains(l.Titles[id], p.Title) {
					l.Titles[id] = append(l.Titles[id], p.Title)
				}

				if p.Text != "" && !slices.Contains(l.Texts[id], p.Text) {
					l.Texts[id] = append(l.Texts[id], p.Text)
				}
			}
		}
	}

	return l
}
