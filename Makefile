.PHONY: check test test-deployment test-deployment-smoke test-http test-provider test-browser test-device-bridge test-capacity-fixture test-capacity up down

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

test-deployment:
	node --test tests/deployment.test.mjs

# Opt-in: disposable real Traefik and external-DB simulation, never live servers.
test-deployment-smoke:
	node tests/deployment-smoke.mjs

test-browser:
	node web/scripts/test-stack.mjs

test-device-bridge:
	node --test browser/shopee-device-bridge/bridge.test.mjs browser/shopee-device-bridge/background.test.mjs
	node web/scripts/test-shopee-device-extension.mjs

test-capacity-fixture:
	node --test tests/capacity/provider.test.mjs

# Deliberately opt-in: three timed 1000-payment profiles on an isolated stack.
test-capacity: test-capacity-fixture
	node tests/capacity/run.mjs

test: check test-deployment test-capacity-fixture test-device-bridge test-http test-browser

up:
	docker compose up --build --detach --wait

down:
	docker compose down
