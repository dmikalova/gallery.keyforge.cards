package search

import (
	"testing"

	"github.com/dmikalova/keyforge-data/card"
)

func TestCardPackets(t *testing.T) {
	e, err := New(&card.Dataset{
		Cards: []card.Card{
			{ID: "clock-logos", Title: "Clock", House: "logos", Type: "artifact"},
			{ID: "gear-logos", Title: "Gear", House: "logos", Type: "artifact"},
			{ID: "cog-logos", Title: "Cog", House: "logos", Type: "artifact"},
		},
		Packets: []card.Packet{
			{
				Name: "Clocks", Confidence: "high", Cards: []card.PacketCard{
					{Title: "Clock", Signature: true, In: 0.1},
					{Title: "Gear", In: 0.25},
					{Title: "Cog", In: 0.24},
					{Signature: true, In: 0.9},
				},
			},
			{
				Name:       "Unknown",
				Confidence: "none",
				Cards:      []card.PacketCard{{Title: "Cog", Signature: true}},
			},
			{
				Name:       "Leader",
				Confidence: PacketLow,
				Cards:      []card.PacketCard{{Title: "Clock", In: 0.9}},
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	names := func(title string) []string {
		var out []string
		for _, p := range e.CardPackets(&card.Card{Title: title}) {
			out = append(out, p.Name)
		}

		return out
	}

	if got := names("Clock"); len(got) != 2 || got[0] != "Clocks" || got[1] != "Leader" {
		t.Errorf("Clock = %v", got)
	}

	if got := names("Gear"); len(got) != 1 {
		t.Errorf("Gear = %v", got)
	}

	if got := names("Cog"); len(got) != 0 {
		t.Errorf("Cog = %v", got)
	}

	if got := names(""); len(got) != 0 {
		t.Errorf("a feature without a title = %v", got)
	}
}

func TestPacketLikely(t *testing.T) {
	one := card.Packet{Confidence: "high", Cards: []card.PacketCard{
		{Title: "Niffle Kong", Signature: true, In: 1},
		{Title: "Niffle Ape", In: 0.4},
	}}
	trait := card.Packet{Confidence: "high", Cards: []card.PacketCard{
		{Trait: "niffle", Min: 3, Signature: true, In: 1},
	}}
	pulled := card.Packet{Confidence: "high", Cards: []card.PacketCard{
		{Title: "Niffle Kong", Signature: true, In: 1},
		{Title: "Niffle Queen", In: 0.6},
	}}
	low := card.Packet{Confidence: PacketLow, Cards: pulled.Cards}

	for name, c := range map[string]struct {
		p    card.Packet
		want bool
	}{
		"one card": {one, true}, "low": {low, true}, "a trait": {trait, false}, "pulled": {pulled, false},
	} {
		if got := PacketLikely(c.p); got != c.want {
			t.Errorf("%s: PacketLikely = %v, want %v", name, got, c.want)
		}
	}
}
