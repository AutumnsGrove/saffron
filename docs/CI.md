# CI

`ci.yml` on pushes to `main` and pull requests: `go`, `web`, `e2e`, `guard`. `e2e` builds the app,
installs Chromium and runs Playwright with axe over a mocked API, in the two frames the mockups were
drawn in (390 and 1280 wide). `docker-publish.yml` on `main` builds both architectures, scans with
Trivy and only then moves `:latest`. `pi-review.yml` reviews pull requests and needs its API key
secret.

Public repo, public logs: synthetic data only. Actions are pinned by commit SHA.

Not there yet, against the house sheet: `coverage`, `drift`, `codeql`, `deps`.
