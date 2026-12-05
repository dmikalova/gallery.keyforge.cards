package search

// Local are the titles and the texts of the cards in the other languages,
// by card ID. A bare word and name: match a title in any language, and
// text: matches a text in any language, so a reader can search with the
// words of the cards in the language of the reader.
type Local struct {
	Titles map[string][]string
	Texts  map[string][]string
}

// SetLocal sets the titles and the texts of the other languages. It is
// safe while the engine searches.
func (e *Engine) SetLocal(l *Local) { e.local.Store(l) }

// localTitles returns the titles of a card in the other languages.
func (e *Engine) localTitles(id string) []string {
	if l := e.local.Load(); l != nil {
		return l.Titles[id]
	}

	return nil
}

// localTexts returns the texts of a card in the other languages, in the
// search form.
func (e *Engine) localTexts(id string) []string {
	if l := e.local.Load(); l != nil {
		return l.Texts[id]
	}

	return nil
}
