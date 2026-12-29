# Saffron

Your recipes, shopping list and meal plan in one place.

**Status:** the recipe box on screen. The server keeps recipes and collections in SQLite, and the app
lists them, searches, filters by collection, shows a recipe and takes one written by hand. Ingredient
pictures and reading a link come next. See [PLAN.md](PLAN.md).

## Run it
    make build
    ./bin/saffron            # http://127.0.0.1:8905

## Settings
| Variable | Default | What |
|---|---|---|
| `SAFFRON_ADDR` | `127.0.0.1:8905` | loopback only |
| `SAFFRON_DATA_DIR` | `data` | database and snapshots |
| `SAFFRON_UPDATE_DIR` | `update-signal` | the update handshake |
| `SAFFRON_ALLOWED_HOSTS` | none | names accepted besides loopback |
| `SAFFRON_FRAME_ORIGINS` | none | who may frame it, such as Atrium |

## Layout
| Path | What |
|---|---|
| `cmd/`, `internal/` | the Go server |
| `web/` | the SvelteKit app |
| `deploy/` | install script, update watcher, Meridian snippets |

## Check it
    make check
Needs Go, Node, pnpm and golangci-lint. MIT licence.
