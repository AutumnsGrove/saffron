# CI

`ci.yml` on pushes to `main` and pull requests: `go`, `web`, `guard`. `docker-publish.yml` on `main`
builds both architectures, scans with Trivy and only then moves `:latest`. `pi-review.yml` reviews
pull requests and needs its API key secret.

Public repo, public logs: synthetic data only. Actions are pinned by commit SHA.

Not there yet, against the house sheet: `e2e`, `coverage`, `drift`, `codeql`, `deps`.
