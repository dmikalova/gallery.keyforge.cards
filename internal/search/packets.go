package search

import "github.com/dmikalova/keyforge-data/card"

// The packet models of the dataset (card.Packet).
const (
	// packetNone is the confidence of a packet without a model.
	packetNone = "none"
	// PacketLow is the confidence of a model that is not sure.
	PacketLow = "low"
	// packetShare is the least share of the packet decks that have a card,
	// for a card that is not a signature card.
	packetShare = 0.25
)

// cardPackets maps each card title to the packets that it is a part of: a
// signature card, or a card of at least packetShare of the packet decks.
// It skips the packets without a model.
func cardPackets(ps []card.Packet) map[string][]card.Packet {
	out := map[string][]card.Packet{}

	for _, p := range ps {
		if p.Confidence == packetNone {
			continue
		}

		seen := map[string]bool{}

		for _, c := range p.Cards {
			// A feature without a title, such as a trait count, names no
			// card.
			if c.Title == "" || seen[c.Title] || (!c.Signature && c.In < packetShare) {
				continue
			}

			seen[c.Title] = true
			out[c.Title] = append(out[c.Title], p)
		}
	}

	return out
}

// CardPackets returns the Menagerie packets that the card is a part of.
func (e *Engine) CardPackets(c *card.Card) []card.Packet {
	return e.packets[c.Title]
}

// oneCardShare is the share of the packet decks of a feature that makes a
// model of more than one card.
const oneCardShare = 0.5

// PacketLikely reports whether a packet model is not sure: a model with a
// low confidence, or a model of one card. A model of one card has one
// signature feature, a card title, and no other feature that half of the
// packet decks have. Such a card can be a random pick of the deck, with the
// cards that its deck rules pull in (Niffle Kong). keyforge-decks has the
// same rule (cards.Likely).
func PacketLikely(p card.Packet) bool {
	if p.Confidence == PacketLow {
		return true
	}

	signatures, common := 0, 0
	plain := false

	for _, c := range p.Cards {
		switch {
		case c.Signature:
			signatures++
			plain = c.Title != "" && c.Trait == "" && !c.Token
		case c.In >= oneCardShare:
			common++
		}
	}

	return signatures == 1 && plain && common == 0
}
