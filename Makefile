.PHONY: dev db-up db-down migrate api web

dev:
	./scripts/dev.sh

db-up:
	docker compose up -d

db-down:
	docker compose down

migrate:
	cd apps/api && GOCACHE=/tmp/weekpilot-go-build-cache GOPATH=/tmp/weekpilot-go go run ./cmd/migrate up

api:
	cd apps/api && GOCACHE=/tmp/weekpilot-go-build-cache GOPATH=/tmp/weekpilot-go go run ./cmd/server

web:
	cd apps/web && npm run dev

