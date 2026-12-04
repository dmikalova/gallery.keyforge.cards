package web

import (
	"regexp"
	"slices"
	"strings"

	"github.com/a-h/templ"
	"github.com/dmikalova/keyforge-data/card"

	"github.com/dmikalova/keyforge-gallery/internal/search"
)

// iconBase is where keyforge-data publishes the shared icons (its ADR 0010).
// The page draws an SVG icon as a CSS mask straight from the bucket: a mask
// image from another origin needs CORS, and the public bucket allows GET from
// any origin.
const iconBase = "https://storage.googleapis.com/mklv-keyforge-cards-public/images/icons/"

// Icon is one icon image. An SVG icon draws with currentColor, so the page
// shows it as a CSS mask in the text color. A webp icon has its own colors.
type Icon struct {
	URL   string
	Mask  bool
	Label string
	// Blank is an empty space the size of an icon. It lines up a value
	// without an icon with the values that have one.
	Blank bool
}

// MaskStyle is the style that sets the mask image of a mask icon. The URL
// has no quotes: templ escapes quotes in a style attribute, and icon URLs
// have no spaces, quotes or parentheses.
func (i Icon) MaskStyle() templ.SafeCSS {
	return templ.SafeCSS("--ico:url(" + i.URL + ")")
}

// The icons that keyforge-data publishes. A value without an icon shows its
// text only.
var (
	houseIcons = setOf(
		"brobnar", "dis", "ekwidon", "geistoid", "ironyxrebels", "keyraken", "logos", "mars",
		"ouboros", "redemption", "sanctum", "saurian", "shadows", "skyborn", "staralliance",
		"unfathomable", "untamed",
	)
	rarityIcons = setOf("common", "uncommon", "rare", "special", "anomaly", "eviltwin")
	setIcons    = setOf(
		"aemberskies",
		"ageofascension",
		"anomalyexpansion",
		"callofthearchons",
		"crucibleclash",
		"darktidings",
		"discovery",
		"draconianmeasures",
		"grimreminders",
		"martiancivilwar",
		"massmutation",
		"menagerie",
		"moremutation",
		"propheticvisions",
		"tokensofchange",
		"unchained2022",
		"vaultmasters2023",
		"vaultmasters2024",
		"vaultmasters2025",
		"vaultmasters2026",
		"windsofexchange",
		"worldscollide",
	)
	typeIcons = setOf(
		"action",
		"artifact",
		"creature",
		"upgrade",
		"tokencreature",
		"archonpower",
		"prophecy",
		"tide",
	)
)

func setOf(names ...string) map[string]bool {
	m := make(map[string]bool, len(names))
	for _, n := range names {
		m[n] = true
	}

	return m
}

// The icons of the groups without a house: the reference cards, and the
// other cards without a house (houseNone). They draw in the text color.
const (
	referenceIcon = iconBase + "house/reference.svg"
	otherIcon     = iconBase + "house/other.svg"
)

// subHouses are the factions of a house: Elders and Ironyx Rebels are Mars
// factions in Martian Civil War.
var subHouses = search.HouseParents

// HouseIcon returns the round house badge of a house slug, as on the Master
// Vault deck page, or the zero Icon (keyforge-data ADR 0013).
func HouseIcon(slug, label string) Icon {
	switch slug {
	case "none":
		return Icon{URL: otherIcon, Mask: true, Label: label}
	case "reference":
		return Icon{URL: referenceIcon, Mask: true, Label: label}
	}

	// A faction without its own icon (Elders) shows the icon of its house.
	if parent, ok := subHouses[slug]; ok && !houseIcons[slug] {
		return HouseIcon(parent, label)
	}

	if !houseIcons[slug] {
		return Icon{}
	}

	return Icon{URL: iconBase + "house-circle/" + slug + ".webp", Label: label}
}

// RarityIcon returns the icon of a rarity, or the zero Icon. The rarity Token
// Creature uses the token creature type icon.
func RarityIcon(rarity string) Icon {
	r := strings.ToLower(rarity)
	if r == "token creature" {
		return Icon{URL: iconBase + "type/tokencreature.svg", Mask: true, Label: rarity}
	}

	r = strings.ReplaceAll(r, " ", "")
	if !rarityIcons[r] {
		return Icon{}
	}

	return Icon{URL: iconBase + "rarity/" + r + ".svg", Mask: true, Label: rarity}
}

// SetIcon returns the icon of a set slug, or the zero Icon.
func SetIcon(slug, label string) Icon {
	if !setIcons[slug] {
		return Icon{}
	}

	return Icon{URL: iconBase + "set/" + slug + ".svg", Mask: true, Label: label}
}

// TypeIcon returns the icon of a card type, or the zero Icon.
func TypeIcon(typ, label string) Icon {
	t := strings.ReplaceAll(strings.ToLower(typ), " ", "")
	if t == "reference" {
		return Icon{URL: referenceIcon, Mask: true, Label: label}
	}

	if !typeIcons[t] {
		return Icon{}
	}

	return Icon{URL: iconBase + "type/" + t + ".svg", Mask: true, Label: label}
}

// StatIcon returns the icon of power, armor, or aember.
func StatIcon(stat string) Icon {
	switch stat {
	case "Power":
		return Icon{URL: iconBase + "stat/power-badge.svg", Label: stat}
	case "Armor":
		return Icon{URL: iconBase + "stat/armor-badge.svg", Label: stat}
	case "Æmber":
		return Icon{URL: iconBase + "stat/aember.svg", Label: stat}
	}

	return Icon{}
}

// facetIcon returns the icon of a facet value.
func facetIcon(group, key, label string) Icon {
	switch group {
	case "House":
		return HouseIcon(key, label)
	case "Type":
		return TypeIcon(key, label)
	case "Rarity":
		return RarityIcon(key)
	case "Set":
		return SetIcon(key, label)
	case "Enhance":
		return EnhanceIcon(key, label)
	}

	return Icon{}
}

// TextPart is a run of card text. Bold runs are the ability triggers.
type TextPart struct {
	Text string
	Bold bool
	// Link is the ID of the card that the text names, or empty.
	Link string
	// Icon is an icon in the text, for example the tide icon of {tide}.
	// The run then has no text.
	Icon Icon
	// Changed marks words that differ from the card text, in the side-by-side
	// view of all sets.
	Changed bool
}

// triggerRe finds a trigger list at the start of a line, a sentence, or a
// quote: "Play:", "Fight/Reap:", "Play/After Fight/After Reap:", "Before
// Fight:". A trigger in quotes is bold too: the card prints it bold, and it
// is the trigger of the card that gains it. A trigger after an icon token
// ("{tide} Play:") is bold, with its colon.
var triggerRe = regexp.MustCompile(
	`(?:^|[.!”"’]\s+|[“"‘]|}\s*)((?:(?:After |Before )?(?:Play|Fight|Reap|Action|Omni|Destroyed|Leaves Play|Scrap|Fate)/?)+:)`,
)

// TextParts splits a line of card text into runs, with the trigger lists
// bold.
func TextParts(line string) []TextPart {
	var out []TextPart

	last := 0

	for _, m := range triggerRe.FindAllStringSubmatchIndex(line, -1) {
		start, end := m[2], m[3]
		if start > last {
			out = append(out, TextPart{Text: line[last:start]})
		}

		out = append(out, TextPart{Text: line[start:end], Bold: true})
		last = end
	}

	if last < len(line) {
		out = append(out, TextPart{Text: line[last:]})
	}

	return out
}

// LinkParts splits the plain runs of parts at the names of the mentioned
// cards. Each name becomes a run with the card's ID as its link. A longer
// name wins over a shorter name that it contains. The card's own name is
// not a link.
func LinkParts(parts []TextPart, mentions []card.Mention, self string) []TextPart {
	ms := slices.Clone(mentions)
	ms = slices.DeleteFunc(ms, func(m card.Mention) bool { return m.ID == self || m.Title == "" })
	slices.SortFunc(ms, func(a, b card.Mention) int { return len(b.Title) - len(a.Title) })

	if len(ms) == 0 {
		return parts
	}

	var out []TextPart

	for _, p := range parts {
		if p.Bold || p.Link != "" {
			out = append(out, p)

			continue
		}

		out = append(out, splitMentions(p.Text, ms)...)
	}

	return out
}

// splitMentions splits text at the first, longest mention, then splits the
// rest the same way.
func splitMentions(text string, ms []card.Mention) []TextPart {
	if text == "" {
		return nil
	}

	best, at := -1, len(text)

	for i, m := range ms {
		if j := strings.Index(text, m.Title); j >= 0 && j < at {
			best, at = i, j
		}
	}

	if best < 0 {
		return []TextPart{{Text: text}}
	}

	m := ms[best]

	var out []TextPart
	if at > 0 {
		out = append(out, TextPart{Text: text[:at]})
	}

	out = append(out, TextPart{Text: m.Title, Link: m.ID})

	return append(out, splitMentions(text[at+len(m.Title):], ms)...)
}

// textIcons are the icon tokens in the card text of the dataset. The tide
// icon is in color, as in the card text of the printed cards.
var textIcons = map[string]Icon{
	"{tide}": {URL: iconBase + "stat/tide.svg", Label: "Tide"},
}

// IconParts puts the icons of the printed card in the plain runs of parts:
// "{tide}" becomes the tide icon, an amount of Æmber or damage ("2 Æmber",
// "3 damage") becomes the number and the icon, and the Enhance list
// ("Enhance capture capture.", "Enhance Dis.") becomes the bonus and house
// icons.
func IconParts(parts []TextPart) []TextPart {
	var out []TextPart

	for _, p := range parts {
		if p.Bold || p.Link != "" {
			out = append(out, p)

			continue
		}

		for _, q := range splitIcons(p.Text) {
			if q.Icon.URL != "" {
				out = append(out, q)

				continue
			}

			out = append(out, printedIcons(q.Text)...)
		}
	}

	return out
}

// printedRe finds the words that the printed card shows as icons: an
// Enhance list, and an amount of Æmber or damage.
var printedRe = regexp.MustCompile(
	`\bEnhance ((?:(?:Æmber|capture|damage|draw|discard|power|Star Alliance|Ironyx Rebels|[A-Z][a-z]+) ?)+)\.` +
		`|(\+?\b(?:\d+|X)) (Æmber|damage)\b`,
)

// printedIcons splits text at the words that the printed card shows as
// icons.
func printedIcons(text string) []TextPart {
	var out []TextPart

	last := 0

	for _, m := range printedRe.FindAllStringSubmatchIndex(text, -1) {
		var icons []TextPart

		if m[2] >= 0 {
			list := enhanceList(text[m[2]:m[3]])
			if list == nil {
				continue
			}

			icons = append(append([]TextPart{{Text: "Enhance "}}, list...), TextPart{Text: "."})
		} else {
			word := text[m[6]:m[7]]
			kind := map[string]string{"Æmber": "aember", "damage": "damage"}[word]
			icons = []TextPart{{Text: text[m[4]:m[5]]}, {Icon: EnhanceIcon(kind, word)}}
		}

		if m[0] > last {
			out = append(out, TextPart{Text: text[last:m[0]]})
		}

		out = append(out, icons...)
		last = m[1]
	}

	if last < len(text) {
		out = append(out, TextPart{Text: text[last:]})
	}

	return out
}

// enhanceList returns the icons of an Enhance list such as "capture capture"
// or "Star Alliance", or nil if a word is not a bonus icon or a house.
func enhanceList(list string) []TextPart {
	var out []TextPart

	words := strings.Fields(list)
	for i := 0; i < len(words); i++ {
		key := strings.ToLower(words[i])
		if key == "æmber" {
			key = "aember"
		}

		if i+1 < len(words) && houseIcons[key+strings.ToLower(words[i+1])] {
			key += strings.ToLower(words[i+1])
			i++
		}

		if !enhanceIcons[key] && !houseIcons[key] {
			return nil
		}

		out = append(out, TextPart{Icon: EnhanceIcon(key, capitalize(key))})
	}

	return out
}

func splitIcons(text string) []TextPart {
	best, at := "", len(text)

	for tok := range textIcons {
		if j := strings.Index(text, tok); j >= 0 && j < at {
			best, at = tok, j
		}
	}

	if best == "" {
		if text == "" {
			return nil
		}

		return []TextPart{{Text: text}}
	}

	var out []TextPart
	if at > 0 {
		out = append(out, TextPart{Text: text[:at]})
	}

	out = append(out, TextPart{Icon: textIcons[best]})

	return append(out, splitIcons(text[at+len(best):])...)
}

// enhanceIcons are the enhance icons that are not houses. Each has a
// full-color icon in bonus/: the Master Vault bonus icon, traced.
var enhanceIcons = setOf("aember", "capture", "damage", "draw", "discard", "power")

// EnhanceIcon returns the icon of an enhance key: a bonus icon, or the
// icon of a house.
func EnhanceIcon(key, label string) Icon {
	if enhanceIcons[key] {
		return Icon{URL: iconBase + "bonus/" + key + ".svg", Label: label}
	}

	return HouseIcon(key, label)
}
