# Shortcuts for local development. The containers are defined in compose.yaml,
# the settings in .env (created from .env.example on first use).

COMPOSE ?= podman compose
SQLC    ?= podman run --rm -v "$(CURDIR)":/src:Z -w /src docker.io/sqlc/sqlc:1.31.1
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

-include .env
export

.PHONY: help generate check-generated fmt vet db test run up down logs clean

help:
	@grep -E '^[a-z.-]+:.*## ' $(firstword $(MAKEFILE_LIST)) | awk -F':.*## ' '{printf "  %-16s %s\n", $$1, $$2}'

.env: ## Create .env from .env.example
	cp .env.example .env

generate: ## Regenerate internal/store from SQL (sqlc)
	$(SQLC) generate

check-generated: ## Fail if internal/store is out of date
	$(SQLC) diff

fmt: ## gofmt
	gofmt -w .

vet: ## go vet + gofmt check
	go vet ./...
	@test -z "$$(gofmt -l .)" || (gofmt -l . && echo "run: make fmt" && exit 1)

db: .env ## Start only PostgreSQL
	$(COMPOSE) up -d --wait postgres

test: db ## Unit + integration tests against the compose database
	go test -race ./...

run: db ## Run the API from source (reads .env)
	go run -ldflags "-X main.version=$(VERSION)" ./cmd/foreign7-api serve

up: .env ## Build the image and start PostgreSQL + API
	$(COMPOSE) up -d --build --wait

down: ## Stop the containers (data is kept)
	$(COMPOSE) down

logs: ## Follow the API logs
	$(COMPOSE) logs -f api

clean: ## Remove containers, the database volume, the image and build leftovers
	-$(COMPOSE) down --volumes
	-podman rmi localhost/foreign7-api:dev
	-podman image prune -f --filter label=foreign7.stage=build
	-podman image prune -f --filter label=org.opencontainers.image.title=foreign7-api
