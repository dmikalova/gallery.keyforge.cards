package web

import (
	"path"
	"slices"
	"strings"
	"testing"

	"github.com/dmikalova/keyforge-data/card"
)

func TestTextParts(t *testing.T) {
	bold := func(parts []TextPart) []string {
		var out []string
		for _, p := range parts {
			if p.Bold {
				out = append(out, p.Text)
			}
		}

		return out
	}

	cases := []struct {
		line string
		want []string
	}{
		{"Play: Gain 1 Æmber.", []string{"Play:"}},
		{"Fight/Reap: Draw a card.", []string{"Fight/Reap:"}},
		{"Play/After Fight/After Reap: Steal 1 Æmber.", []string{"Play/After Fight/After Reap:"}},
		{"Elusive. Before Fight: Deal 2 damage.", []string{"Before Fight:"}},
		{"Each creature gains, “Reap: Draw a card.”", []string{"Reap:"}},
		{"This creature gains, \"Fight/Reap: Archive it.\"", []string{"Fight/Reap:"}},
		{"It gains elusive. Reap something: no", nil},
		{"Destroy a creature. Destroyed: Purge it.", []string{"Destroyed:"}},
		{"{tide} Play: Raise the tide.", []string{"Play:"}},
		{"It gains, ‘Destroyed: Draw a card.’", []string{"Destroyed:"}},
	}
	for _, c := range cases {
		parts := TextParts(c.line)
		if got := bold(parts); !slices.Equal(got, c.want) {
			t.Errorf("TextParts(%q) bold = %q, want %q", c.line, got, c.want)
		}

		var all string
		for _, p := range parts {
			all += p.Text
		}

		if all != c.line {
			t.Errorf("TextParts(%q) joins to %q", c.line, all)
		}
	}
}

func TestIcons(t *testing.T) {
	if i := HouseIcon("dis", "Dis"); i.URL != iconBase+"house-circle/dis.webp" || i.Mask {
		t.Errorf("dis icon = %+v", i)
	}

	if i := TypeIcon("creature", "Creature"); i.URL != iconBase+"type/creature.svg" || !i.Mask {
		t.Errorf("creature icon = %+v", i)
	}

	// Elders has no icon of its own: it shows the Mars icon.
	if i := HouseIcon("elders", "Elders"); i.URL != iconBase+"house-circle/mars.webp" {
		t.Errorf("elders icon = %+v", i)
	}

	if i := HouseIcon("none", "Other"); i.URL != iconBase+"house/other.svg" || !i.Mask {
		t.Errorf("other icon = %+v", i)
	}

	if i := EnhanceIcon("capture", "Capture"); i.URL != iconBase+"bonus/capture.svg" || i.Mask {
		t.Errorf("capture icon = %+v", i)
	}

	// The +1 power icon of Enhance (Draconian Measures).
	if i := EnhanceIcon("power", "Power"); i.URL != iconBase+"bonus/power.svg" || i.Mask {
		t.Errorf("power icon = %+v", i)
	}

	if i := RarityIcon("Mythic"); i.URL != "" {
		t.Errorf("an unknown rarity has no icon: %+v", i)
	}

	if i := RarityIcon("Token Creature"); !strings.HasSuffix(i.URL, "type/tokencreature.svg") {
		t.Errorf("token creature rarity icon: %+v", i)
	}

	if i := SetIcon("moremutation", "MoMu"); !strings.HasSuffix(i.URL, "set/moremutation.svg") {
		t.Errorf("more mutation icon = %+v", i)
	}

	if i := StatIcon("Æmber"); i.Mask || i.URL == "" {
		t.Errorf("aember icon = %+v", i)
	}
}

func TestLinkParts(t *testing.T) {
	ms := []card.Mention{
		{ID: "tt", Title: "Timetraveller"},
		{ID: "hf", Title: "Help from Future Self"},
		{ID: "self", Title: "Me"},
	}

	parts := LinkParts(
		[]TextPart{
			{Text: "Play: ", Bold: true},
			{Text: "Search for Help from Future Self or Timetraveller. Me."},
		},
		ms,
		"self",
	)

	var links, all []string
	for _, p := range parts {
		all = append(all, p.Text)
		if p.Link != "" {
			links = append(links, p.Link+"="+p.Text)
		}
	}

	if want := []string{
		"hf=Help from Future Self",
		"tt=Timetraveller",
	}; !slices.Equal(
		links,
		want,
	) {
		t.Errorf("links = %q, want %q", links, want)
	}

	if got := strings.Join(
		all,
		"",
	); got != "Play: Search for Help from Future Self or Timetraveller. Me." {
		t.Errorf("parts join to %q", got)
	}

	if !parts[0].Bold || parts[0].Link != "" {
		t.Errorf("the bold run changed: %+v", parts[0])
	}
}

func TestIconPartsShowThePrintedIcons(t *testing.T) {
	show := func(parts []TextPart) string {
		var b strings.Builder
		for _, p := range parts {
			if p.Icon.URL != "" {
				b.WriteString(
					"[" + strings.TrimSuffix(path.Base(p.Icon.URL), path.Ext(p.Icon.URL)) + "]",
				)
			} else {
				b.WriteString(p.Text)
			}
		}

		return b.String()
	}

	for in, want := range map[string]string{
		"Play: Gain 2 Æmber. Deal 3 damage to a creature.": "Play: Gain 2[aember]. Deal 3[damage] to a creature.",
		"Enhance capture capture. Taunt.":                  "Enhance [capture][capture]. Taunt.",
		"Enhance Æmber draw.":                              "Enhance [aember][draw].",
		"Enhance Æmber power power.":                       "Enhance [aember][power][power].",
		"Enhance Star Alliance.":                           "Enhance [staralliance].",
		"Your opponent has no Æmber.":                      "Your opponent has no Æmber.",
		"Enhance the creature.":                            "Enhance the creature.",
		"{tide} Reap: Keys cost +1 Æmber.":                 "[tide] Reap: Keys cost +1[aember].",
	} {
		if got := show(IconParts([]TextPart{{Text: in}})); got != want {
			t.Errorf("IconParts(%q) = %q, want %q", in, got, want)
		}
	}
}
