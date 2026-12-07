.PHONY: up down test lint build gen-api sqlc check-skills

up:
	docker compose up -d postgres mailpit swagger-ui

down:
	docker compose down

check-skills:
	test -z "$$(gofmt -l .)"
	python3 .agents/skills/go-quality-gates/scripts/check_go_version.py .
	python3 .agents/skills/go-context/scripts/check_ctx.py .
	cd web && npm run lint:tokens

lint: check-skills
	go vet ./...
	cd web && npm run types:check

test:
	go test -race ./...
	cd web && npm test

build:
	cd web && npm run build
	go build -o bin/ringi ./cmd/ringi

gen-api:
	cd web && npm run gen:api

sqlc:
	go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1 vet
	go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1 generate
