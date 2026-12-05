# Todo

The open work for gallery.keyforge.cards. The vocabulary is in
[../CONTEXT.md](../CONTEXT.md). The done work is in the git history.

## Languages

keyforge-data publishes a file of card translations for each language
(`data/locales.json`). The gallery reads the list and the files with the
dataset, so a new language needs no deploy. The plan is in small steps.
Each step goes live alone.

1. Done: the card data. The tiles, the card view, the card page and the
   peek show the title, the traits, the text, the flavor text and the image
   in the language. A field without a translation shows the English value.
   A tile shows a printing with an image in the language first. The
   Language dialog lists the languages with data. The page has the lang
   attribute, the hreflang links, and a canonical URL with `?lang=`.
2. Done in part: a bare word and `name:` match the title of a card in each
   language, and `text:` matches the text in each language. Left: show the
   translated titles in the completions.
3. The page text: translate the labels of the card view (House, Type,
   Traits), the house and type names, and the search page text. Use the
   official KeyForge terms of each language. The term lists need a review
   by a reader of the language.
4. decks.keyforge.cards: the same card data in the deck list and the deck
   page, and the peek with `?lang=`.

## Site

- Add minimum and maximum controls for power, armor, and aember to the
  facets.
- Show all printings, all languages, and the variant groups on the
  `/card/{id}` page. Then add external links to the tiles.
- Add card ratings as a new numeric field.
- Add a table view and a CSV export.
- Move the search bar completions to the mklv-ui `complete` package (v0.16.0),
  as decks.keyforge.cards does. Give it the card fields as `complete.Field`
  values. Keep the `kfText` folding and the icons. Then delete the list code
  in `search.js`.

## Before sharing

- Review the gallery on a phone and on a desk, in dark mode and in light
  mode. The gallery is the pilot of the mklv-ui page frame.
