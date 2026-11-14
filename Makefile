.PHONY: check test test-http test-provider test-browser up down

check:
	go vet ./...
	cd web && npm run typecheck

test-http:
	go test -race ./... -count=1

test-provider:
	go test -race ./internal/shopeepaycontract ./internal/provider/shopeepay -count=1

test-browser:
	node web/scripts/test-stack.mjs

test: check test-http test-browser

up:
	docker compose up --build --detach --wait

down:
	docker compose down
