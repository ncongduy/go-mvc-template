GOBIN := $(CURDIR)/bin
COMPOSE := docker compose

.PHONY: init fmt fmt-check vet lint vuln build run test test-integration test-e2e docs docs-check check compose-up compose-down

init: ## install dev tools into ./bin, git hooks, e2e deps
	git config core.hooksPath .githooks
	GOBIN=$(GOBIN) go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest
	GOBIN=$(GOBIN) go install golang.org/x/vuln/cmd/govulncheck@latest
	@if [ -d tests/e2e ]; then cd tests/e2e && npm install && npx playwright install chromium; fi

fmt:
	gofmt -w .

fmt-check:
	@out="$$(gofmt -l .)"; if [ -n "$$out" ]; then echo "$$out"; echo "unformatted files — run 'make fmt'"; exit 1; fi

vet:
	go vet ./...

lint:
	$(GOBIN)/golangci-lint run ./...

vuln:
	$(GOBIN)/govulncheck ./...

build:
	go build ./...

run:
	go run ./cmd/server

test:
	go test ./... -count=1

test-integration:
	@if [ ! -d tests/integration ]; then echo "test-integration: nothing yet, skipping"; exit 0; fi; \
	$(COMPOSE) up -d --wait db mailpit && \
	go test -tags=integration ./tests/integration/... -count=1

test-e2e:
	@if [ ! -d tests/e2e ]; then echo "test-e2e: nothing yet, skipping"; exit 0; fi; \
	$(COMPOSE) --profile full up -d --build --wait && \
	(cd tests/e2e && npx playwright test); \
	status=$$?; \
	$(COMPOSE) --profile full down; \
	exit $$status

docs:
	@if [ -x scripts/gen-docs.sh ]; then ./scripts/gen-docs.sh; else echo "docs: no generator yet, skipping"; fi

docs-check: docs
	@if [ -d docs/reference ] && ! git diff --quiet -- docs/reference; then \
		echo "Generated docs are stale — 'make docs' changed docs/reference/. Stage the result."; exit 1; fi

check: fmt-check vet lint vuln test test-integration test-e2e docs-check
	@echo "ALL CHECKS PASSED"

compose-up:
	$(COMPOSE) up -d --wait db mailpit

compose-down:
	$(COMPOSE) --profile full down
