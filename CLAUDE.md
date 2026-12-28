# Notes for agents

`saffron`: Your recipes, shopping list and meal plan in one place. The house standard is `homelab/docs/project-start.md`; this file adds what is
specific here and wins over `AGENTS.md` if they disagree.

## Start here, in this order
`PLAN.md`, then `docs/STANDARDS.md`, `docs/TESTING.md`, `docs/CI.md`.

## Hard constraints
- Loopback only. No accounts. Keep the Host and Origin guards.
- `/healthz` returns exactly `status` and `version`.
- Components never call `fetch`; `web/src/lib/api.ts` is the client. `internal/invariants` enforces it.
- Never cache `/api` or `/healthz`. The worker is `@autumnsgrove/shell`, never hand-written.
- Migrations are append only.
- Public repo: synthetic data only, and no real hostnames, logins or secrets.
- Autumn is she/her, in docs, commits, comments and summaries.
- UI copy: no em dashes, no emoji, second person, present tense, plain words.
- Commit as `Autumn Brown <autumn@grove.place>`.
- **Commit often, very often**, including while planning. One commit, one idea; never squash or rewrite planning history.
