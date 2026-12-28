# Plan

## Intake
- Name: Whisk
- One sentence: Your recipes, shopping list and meal plan in one place.
- Homelab doc: homelab/docs/whisk.md
- Port: 8905 (reserved 2026-12-28)
- Backend: Go
- Frontend: SvelteKit
- Data: recipes, collections, lists and plans in SQLite: irreplaceable
- Backup: none yet, because there is nothing to lose. A bucket of its own before the first real data
  (house sheet 8.5)
- Exposure: loopback + tailscale serve
- Identity lock: Host + Origin. Revisit before real data
- Outbound calls: none yet; later the recipe page you paste. That fetch refuses private, loopback and tailnet addresses, including after redirects
- Secrets: none yet
- Models/providers: none
- Irreversible actions in the UI: deleting anything confirms first
- Limits: request timeouts 30 s (set); `mem_limit` 128m / `memswap_limit` 192m (a guess, measure on
  the box). Size limits: with the features
- Mockups: none yet. They come before the first screen
- Meridian: everyday, build stamp, restart/stop/start/update
- Installable app: yes (manifest, icons, shell worker)
- Post-boot check: check_docker_health + check_http http://localhost:8905/healthz
- Cloudflare Worker: no
- Licence: MIT

## What it is
A rebuild of what the Whisk app did before it became Samsung Food: save a recipe from any link
(title, photo, ingredients, method, servings), a recipe box with collections, a shopping list, a meal
planner that sends a week to the list, and a cook mode. Changing servings changes the shopping list.

Its own code, look and art. "Whisk" is a working name: it belongs to Samsung, so it wants replacing
if this is ever more than a home app. Extra features wait until Autumn has used it.

## Slices
| Slice | State |
|---|---|
| 0 Skeleton and rules | done |
| 1 A way in | written, not yet run on the box |
| 2 Update handshake and image publishing | written, not yet run on the box |
| 3 Data layer | empty database, snapshot and doctor |
| 4 Meridian and homelab | snippets and doc written, not installed |
| 5 Backups | before real data |
| Mockups | next |
| 6 The product | |

## Open
- How to read a recipe page: its structured data first, and what to do when it has none.
- Whether a model helps with messy pages or ingredient parsing.
- Sharing a shopping list or plan with someone else.
