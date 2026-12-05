package web

import (
	"net/url"
	"strconv"

	"github.com/a-h/templ"
	"github.com/dmikalova/keyforge-data/card"
	kfui "github.com/dmikalova/keyforge-ui"
	"github.com/dmikalova/mklv-ui/peek"
)

// PeekSections are the sections of the hover peek of a related card or a
// card name in the card view: the line and the card text.
const PeekSections = kfui.SectionLine | kfui.SectionText

// PeekPath is the path of the card view fragment of a card, for the hover
// peek in the gallery.
func PeekPath(id string) string {
	return "/peek/" + url.PathEscape(id) + "?s=" + url.QueryEscape(PeekSections.String())
}

// zoomView is the card view of the gallery: every section of the card, the
// sets with the All Sets view, the filter buttons, and the related cards.
func zoomView(v CardView, h1 bool) peek.View {
	return peek.View{
		Title: v.Title,
		H1:    h1,
		Image: peek.Image{URL: v.Current().Image, ID: "zoom-img"},
		Close: true,
		Sections: []templ.Component{
			zoomFacts(v),
			zoomText(v),
			zoomSets(v, h1),
			zoomRelated(v, h1),
		},
	}
}

// PeekCard is the card c, with its printing shown, for the card view of
// another site (kfui.PeekURL). cv is the card view of the gallery, for the
// labels and the icons.
func PeekCard(c *card.Card, shown int, cv CardView) kfui.Card {
	k := kfui.Card{
		ID:     c.ID,
		Title:  cv.Title,
		House:  cv.House.Value,
		Type:   cv.Type.Value,
		Traits: c.Traits,
		Text:   c.Text,
		Image:  cv.Current().Image,
		Notes:  cv.Notes,
	}

	if !cv.House.Icon.Mask {
		k.HouseIcon = cv.House.Icon.URL
	}

	if c.Power != nil {
		k.Power = c.Power.String()
		k.Armor = strconv.Itoa(c.Armor)
	}

	if c.Aember > 0 {
		k.Aember = strconv.Itoa(c.Aember)
	}

	if shown >= 0 && shown < len(c.Printings) {
		p := c.Printings[shown]
		k.Rarity = rarityLabel(printRarity(p))
		k.Flavor = p.Flavor

		if p.Text != "" {
			k.Text = p.Text
		}
	}

	if cv.LocalText != "" {
		k.Text = cv.LocalText
	}

	if cv.LocalFlavor != "" {
		k.Flavor = cv.LocalFlavor
	}

	if cv.LocalTraits != nil {
		k.Traits = cv.LocalTraits
	}

	return k
}
