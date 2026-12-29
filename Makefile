SHELL := /usr/bin/env bash

.PHONY: hooks env-init up down dev-seed-admin demo-seed qa-up qa-down qa-seed qa-reset fe-qa fe-dev \
	test test-unit test-endpoint test-e2e test-all lint vulncheck build gen-api sqlc check-skills docs-screens

DEV_COMPOSE := docker compose --env-file .env.local
QA_COMPOSE := docker compose -p ringi-qa -f compose.qa.yaml --env-file .env.qa

# Install versioned Git hooks (runs `make lint` on pre-push)
hooks:
	chmod +x scripts/hooks/pre-push
	git config core.hooksPath scripts/hooks
	@echo "Installed git hooks (core.hooksPath=scripts/hooks)"

# Initialize gitignored .env.local and .env.qa from *.example and generate 256-bit SESSION_SECRET keys
env-init:
	@for pair in ".env.example:.env.local" ".env.qa.example:.env.qa"; do \
		src=$${pair%%:*}; dst=$${pair##*:}; \
		[ -f "$$dst" ] || cp "$$src" "$$dst"; \
		if grep -qE "^SESSION_SECRET=($$|.*placeholder-secret)" "$$dst"; then \
			secret=$$(openssl rand -hex 32); \
			sed -i.bak "s/^SESSION_SECRET=.*/SESSION_SECRET=$$secret/" "$$dst" && rm -f "$$dst.bak"; \
			echo "Generated 256-bit SESSION_SECRET in $$dst"; \
		fi; \
	done

# Dev stack (:8080 app, :5434 postgres, :8025 mailpit, :8081 shared swagger-ui)
up: env-init
	$(DEV_COMPOSE) up -d --build

# Seed exactly one system admin in development only (requires DEV_ADMIN_EMAIL & DEV_ADMIN_PASSWORD)
dev-seed-admin:
	$(DEV_COMPOSE) exec -T -e DEV_ADMIN_EMAIL -e DEV_ADMIN_PASSWORD app /ringi app:seed-dev-admin

# Seed multi-department US-23 demo personas and P1-P10 lifecycle scenarios into the local Dev stack (strictly blocked in APP_ENV=production)
demo-seed:
	$(DEV_COMPOSE) exec -T -e TESTDATA_ENABLED=on app /ringi app:generate-test-data --preset=demo

down:
	@if [ -f .env.local ]; then $(DEV_COMPOSE) down; else docker compose down; fi

# Isolated QA stack (ringi-qa: :8090 app, :5435 postgres, :8026/:1026 mailpit)
qa-up: env-init
	$(QA_COMPOSE) up -d --build
	@for i in $$(seq 1 40); do \
		if curl -fsS http://localhost:8090/readyz >/dev/null 2>&1; then \
			echo "QA stack ready at http://localhost:8090"; \
			exit 0; \
		fi; \
		sleep 0.5; \
	done; \
	echo "Timed out waiting for QA stack /readyz" >&2; \
	exit 1

qa-seed:
	$(QA_COMPOSE) exec -T app /ringi app:generate-test-data --preset=demo

qa-reset:
	$(QA_COMPOSE) stop app
	$(QA_COMPOSE) exec -T postgres psql -U ringi_qa -d postgres -c "DROP DATABASE IF EXISTS ringi_qa WITH (FORCE);"
	$(QA_COMPOSE) exec -T postgres psql -U ringi_qa -d postgres -c "CREATE DATABASE ringi_qa OWNER ringi_qa;"
	$(QA_COMPOSE) start app
	@for i in $$(seq 1 40); do \
		if curl -fsS http://localhost:8090/readyz >/dev/null 2>&1; then \
			break; \
		fi; \
		sleep 0.5; \
	done
	$(MAKE) qa-seed

qa-down:
	@if [ -f .env.qa ]; then $(QA_COMPOSE) down; fi

# Switch Vite dev proxy target (:8090 QA vs :8080 Dev) — same-origin relative /api/v1 paths (ADR-016)
fe-qa:
	printf "VITE_API_PROXY_TARGET=http://localhost:8090\n" > web/.env.local
	@echo "Vite proxy pointed at QA backend (http://localhost:8090)"

fe-dev:
	printf "VITE_API_PROXY_TARGET=http://localhost:8080\n" > web/.env.local
	@echo "Vite proxy pointed at Dev backend (http://localhost:8080)"

# Three-layer test automation pyramid
test-unit:
	go test -short -race ./...
	cd web && npm test

test-endpoint:
	go test -race ./...

test-e2e:
	cd web && rm -f e2e/.flaky-detected.json && npx playwright test --fail-on-flaky-tests && test ! -f e2e/.flaky-detected.json

# Capture JA/EN fixed-viewport (1280x800) screenshots against the seeded QA stack (:8090)
docs-screens:
	cd web && node scripts/capture-docs-screens.mjs

test-all: test-unit test-endpoint test-e2e

test: test-unit

check-skills:
	test -z "$$(gofmt -l .)"
	python3 .agents/skills/go-quality-gates/scripts/check_go_version.py .
	python3 .agents/skills/go-context/scripts/check_ctx.py .
	diff -u <(cd docs/en && find . -type f | sort) <(cd docs/jp && find . -type f | sort)
	cd web && npm run lint:tokens

# Enforces go-quality-gates strict sequence: gofmt -> go vet -> golangci-lint -> go test -race (+ bilingual & web gates)
# Keep golangci-lint version (v2.15.0) pinned in sync with .github/workflows/ci.yml (`lint` job).
lint:
	test -z "$$(gofmt -l .)"
	python3 .agents/skills/go-quality-gates/scripts/check_go_version.py .
	python3 .agents/skills/go-context/scripts/check_ctx.py .
	python3 scripts/check_config_docs.py .
	python3 -m unittest scripts/test_check_config_docs.py
	python3 scripts/check_screen_docs.py .
	go vet ./...
	go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 run ./...
	go test -short -race ./...
	diff -u <(cd docs/en && find . -type f | sort) <(cd docs/jp && find . -type f | sort)
	cd web && npm run lint:tokens && npm run types:check && npm test

vulncheck:
	go run golang.org/x/vuln/cmd/govulncheck@latest ./...

build:
	cd web && npm run build
	go build -o bin/ringi ./cmd/ringi

gen-api:
	cd web && npm run gen:api

sqlc:
	go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1 vet
	go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1 generate
