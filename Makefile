.PHONY: check test test-http test-provider test-browser up down

# HTTP tests provision isolated PostgreSQL containers and race-enabled binaries.
# Go's ten-minute package default can terminate this growing integration suite.
GO_TEST_TIMEOUT ?= 30m

check:
	go vet ./...
	cd web && npm run typecheck

test-http:
	go test -race ./... -count=1 -timeout=$(GO_TEST_TIMEOUT)

test-provider:
	go test -race ./internal/shopeepaycontract ./internal/provider/shopeepay -count=1

test-browser:
	node web/scripts/test-stack.mjs

test: check test-http test-browser

up:
	docker compose up --build --detach --wait

down:
	docker compose down
