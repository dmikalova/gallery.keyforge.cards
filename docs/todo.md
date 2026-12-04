# Todo

The open work for gallery.keyforge.cards. The vocabulary is in
[../CONTEXT.md](../CONTEXT.md). The done work is in the git history.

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
