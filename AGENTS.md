# Workflow

- **Commit often, very often**, including while planning. One commit, one idea; commit before stopping, the tree clean.
- One branch per piece, cut from `main`, one pull request. She merges in the UI.
- Test first: watch it fail for the right reason. Happy, bad and sad routes.
- `git config core.hooksPath .githooks` once. `make check` before a push.
- Conventional Commits, small, tests beside the code. Never `--no-verify`.
- Docs change in the same commit as the code. Decisions are appended to `docs/DECISIONS.md`.
- Do not push while pi-review is reading.
