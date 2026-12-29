# Plan

## Intake
- Name: Saffron
- One sentence: Your recipes, shopping list and meal plan in one place.
- Homelab doc: homelab/docs/saffron.md
- Port: 8905 (reserved 2026-12-28)
- Backend: Go
- Frontend: SvelteKit
- Data: recipes, collections, lists and plans in SQLite, and your own photos on disk: irreplaceable
- Backup: none yet, because there is nothing to lose. A bucket of its own before the first real data
  (house sheet 8.5)
- Exposure: loopback + tailscale serve
- Identity lock: Host + Origin. Revisit before real data
- Outbound calls: none yet; later the recipe page you paste, and Polaris on the same box as a
  fallback. The page fetch refuses private, loopback and tailnet addresses, including after redirects.
  The Polaris address comes from config only, never from anything pasted
- Secrets: none yet
- Models/providers: none of its own. The fallback reader is Polaris, which runs a model and has a cost
- Irreversible actions in the UI: deleting anything confirms first
- Limits: request timeouts 30 s (set); `mem_limit` 128m / `memswap_limit` 192m (a guess, measure on
  the box). Size limits: with the features
- Mockups: `mockups/`, drawn 2026-12-28
- Meridian: everyday, build stamp, restart/stop/start/update
- Installable app: yes (manifest, icons, shell worker)
- Post-boot check: check_docker_health + check_http http://localhost:8905/healthz
- Cloudflare Worker: no
- Licence: MIT

## What it is
A rebuild of what the Whisk app did before it became Samsung Food: save a recipe from any link
(title, photo, ingredients, method, servings), a recipe box with collections, a shopping list, a meal
planner that sends a week to the list, and a cook mode. Changing servings changes the shopping list.

You can also write a recipe in the app. Every ingredient has a small picture, and searching shows the
pictures as you type. Recipes and ingredients can take your own photos. The picture set is drawn for
this app, in batches, starting with what gets cooked most.

Its own code, look and art. Named Saffron on 2026-12-28; its working name, Whisk, belongs to
Samsung. Extra features wait until Autumn has used it.

## Reading a recipe from a link
1. Saffron fetches the page and reads its schema.org `Recipe` data. Plain Go, no model.
2. If there is none, it asks Polaris (`POST /api/ask`, as a ghost thread) for the recipe as JSON.
3. If both fail, you write it yourself, and the link is kept.

Whatever read it, you see "Check it over" before anything is saved.

Rules for step 2, from reading Polaris's code on 2026-12-28 (not tried against the running copy):
- The answer is ordinary text. Validate the JSON and treat anything else as a failure.
- It is a search agent and may find another page. Reject an answer that does not cite the pasted
  link. A citation still does not prove every line came from that page.
- Its page reader removes `script` tags, so it never sees the schema.org data. Step 1 stays in Saffron.

A small recipe endpoint in Polaris with a fixed reply would be cleaner. Not until step 1 is seen to
fail often.

Ingredient lines ("2 cloves garlic, minced") are split into amount, unit and food by simple rules,
which picks the picture. A line the rules miss stays as written, to be fixed by hand.

## Slices
| Slice | State |
|---|---|
| 0 Skeleton and rules | done |
| 1 A way in | written, not yet run on the box |
| 2 Update handshake and image publishing | written, not yet run on the box |
| 3 Data layer | empty database, snapshot and doctor |
| 4 Meridian and homelab | snippets and doc written, not installed |
| 5 Backups | before real data |
| Mockups | done |
| 6 The recipe box | done: recipes and collections in SQLite, and `/api/recipes` |
| 7 Recipes on the screen | done: the tab bar, the recipe list, collections, the empty state and a recipe's page |
| 8 Writing a recipe | done: the write screen for a recipe's name, serves, time and method |
| 9 Finding ingredients | next: the ingredient catalog, searching as you type, the pictures and adding them to a recipe |
| 10 Serves and cook mode | the stepper that scales amounts, step by step, and delete |
| 11 Reading a link | schema.org first, Polaris second, ingredient lines split into amount, unit and food, then check it over |
| 12 Your pictures | recipe and ingredient photos, framed and saved on disk |
| 13 Shopping list | the list, ticking off, amounts from a recipe |
| 14 Meal plan | the week, picking a meal, sending the week to the list |

## Open
- How the rest of the ingredient pictures are made and checked.
- How long a Polaris read may take, and what the screen says meanwhile.
- Sharing a shopping list or plan with someone else.
