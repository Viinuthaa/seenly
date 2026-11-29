-include .env
export

.PHONY: db-up db-down run test

db-up:
	docker compose up -d postgres

db-down:
	docker compose down

run:
	cd backend && go run ./cmd/server

test:
	cd backend && go test ./...
