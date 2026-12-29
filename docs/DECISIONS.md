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
13. 2026-12-29: a recipe without a photo shows a drawn stand-in cover. Its colours come from the
    recipe's name, so it keeps the same cover on every screen until a photo takes its place.
14. 2026-12-29: Fraunces and Figtree are self-hosted woff2 (OFL), not fetched from Google, because the
    app talks to nobody else and the CSP allows only its own files.
15. 2026-12-29: browser checks are Playwright with axe over a mocked API, run in their own CI job in
    the two frames the mockups were drawn in: a phone 390 wide and a computer 1280 wide.
16. 2026-12-29: the Plan and List tabs are in the tab bar from the start and say plainly that they are
    not built yet; an add button waits for slice 8 so no control is a dead end.
17. 2026-12-29: the add button goes straight to the write screen until reading a link exists. The sheet
    offering "Read the page" and "Write it yourself" arrives in slice 11, when both work.
18. 2026-12-29: an empty step is not saved, and saving opens the recipe. The write screen's ingredient
    section arrives with the picker in slice 9, so nothing on the screen is a dead end.
