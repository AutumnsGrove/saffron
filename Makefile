# `make check` is the one command to remember. `make check-fast` is what the pre-commit hook runs.
GOFUMPT     := go run mvdan.cc/gofumpt@v0.12.0
STATICCHECK := go run honnef.co/go/tools/cmd/staticcheck@v0.8.2
GOVULNCHECK := go run golang.org/x/vuln/cmd/govulncheck@v1.9.0
EMBED       := internal/webui/dist
VERSION     ?= r$(shell git rev-list --count HEAD).$(shell git rev-parse --short HEAD)
LDFLAGS     := -s -w -X github.com/AutumnsGrove/saffron/internal/version.Version=$(VERSION)

.PHONY: check check-fast fmt fmt-check vet lint test vuln web web-check e2e guard watcher-test build docker clean

check: check-fast lint vuln build ## everything CI requires
check-fast: fmt-check vet test web-check guard watcher-test

fmt:
	$(GOFUMPT) -w cmd internal
	cd web && pnpm run format

fmt-check:
	@out="$$($(GOFUMPT) -l cmd internal)"; test -z "$$out" || { echo "not gofumpt-clean: $$out"; exit 1; }

vet:
	go vet ./cmd/... ./internal/...

lint:
	$(STATICCHECK) ./cmd/... ./internal/...
	golangci-lint run ./cmd/... ./internal/...

test:
	CGO_ENABLED=1 go test -race -shuffle=on -count=1 ./cmd/... ./internal/...

vuln:
	$(GOVULNCHECK) ./cmd/... ./internal/...

web-check:
	cd web && pnpm install --frozen-lockfile && pnpm run check && pnpm run lint && pnpm run format:check && pnpm run test:unit

e2e: web ## the screens in a browser: Playwright with axe
	cd web && pnpm exec playwright test

web:
	cd web && pnpm install --frozen-lockfile && pnpm run build
	rm -rf $(EMBED)
	mkdir -p $(EMBED)
	cp -R web/build/. $(EMBED)/
	touch $(EMBED)/.gitkeep

guard:
	bash scripts/guard.sh

watcher-test:
	bash deploy/watcher/test.sh

build: web
	CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags "$(LDFLAGS)" -o bin/saffron ./cmd/saffron

docker:
	docker build --build-arg VERSION=$(VERSION) -t saffron:dev .

clean:
	rm -rf bin web/build
	find $(EMBED) -mindepth 1 ! -name .gitkeep -delete
