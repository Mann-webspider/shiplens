.PHONY: test test-integration test-cluster test-e2e lint cover run build

GO ?= go

# Unit + contract only. CLAUDE.md §7.3 budgets this at under 5 seconds; it is
# the loop you run constantly, so integration tests gate themselves on -short.
test:
	$(GO) test -short ./...

test-integration:
	$(GO) test -tags integration ./internal/store/...

test-cluster:
	$(GO) test -tags cluster ./internal/adapters/...

test-e2e:
	$(GO) test -tags e2e ./test/e2e/...

lint:
	golangci-lint run

cover:
	./scripts/coverage.sh

run:
	$(GO) run ./cmd/shiplens demo --seed

build:
	$(GO) build -o bin/shiplens ./cmd/shiplens
