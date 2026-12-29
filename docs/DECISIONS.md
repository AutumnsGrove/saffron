# Decisions

Appended, never edited.

1. 2026-12-28: its own repo and app, not a screen inside the desktop. The desktop frames it.
2. 2026-12-28: the household shape from `homelab/docs/project-start.md`, on port 8905.
3. 2026-12-28: host networking, so the loopback rule is literally true inside the container.
4. 2026-12-28: the mockups in `mockups/` are the UI: Recipes, Plan and List.
5. 2026-12-28: a pasted link is read from its schema.org data first, then by Polaris, then by hand.
   Always checked by you before saving.
6. 2026-12-28: every ingredient has a picture drawn for this app, searchable by picture. Recipes and
   ingredients also take your own photos.
7. 2026-12-28: renamed Whisk to Saffron. The old working name belongs to Samsung.
8. 2026-12-29: an ingredient line keeps the words as written beside the amount, unit and food the
   rules took from it, so a line the rules miss survives to be fixed by hand.
9. 2026-12-29: a collection exists while it holds a recipe; the last recipe to leave takes it with it.
   Only collections in use are offered, and there is no separate shelf to tidy.
10. 2026-12-29: the recipe endpoints answer errors as `{"error": "..."}` in plain words; guard
    refusals and unknown routes stay plain text. Every `/api` answer says `no-store`, refused or not.
11. 2026-12-29: a collection is known by a lowercased key made in Go, not SQLite's NOCASE, which only
    folds ASCII. Writes answer with the shelf names as stored, so POST, PUT and GET agree.
12. 2026-12-29: a recipe and the list of cards are read in one transaction, so a read never mixes an
    old row with new parts.
