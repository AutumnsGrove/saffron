# Saffron

Your recipes, shopping list and meal plan in one place.

**Status:** the skeleton. It serves a page, keeps an empty database, and can update itself. The
features are not built yet: see [PLAN.md](PLAN.md).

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
| `SAFFRON_FRAME_ORIGINS` | none | who may frame it, such as the desktop |

## Layout
| Path | What |
|---|---|
| `cmd/`, `internal/` | the Go server |
| `web/` | the SvelteKit app |
| `deploy/` | install script, update watcher, Meridian snippets |

## Check it
    make check
Needs Go, Node, pnpm and golangci-lint. MIT licence.
