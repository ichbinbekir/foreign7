# Local development with podman. Everything these targets create is removed by `make clean`:
#   container foreign7-postgres, volume foreign7-pgdata, network foreign7,
#   container foreign7-api, image localhost/foreign7-api:dev (+ its intermediate build image)
# Base images that get pulled (remove with `podman rmi` if wanted):
#   $(PG_IMAGE), $(SQLC_IMAGE), golang (from Dockerfile)

PODMAN     ?= podman
PG_IMAGE   ?= docker.io/library/postgres:19
SQLC_IMAGE ?= docker.io/sqlc/sqlc:1.31.1
IMAGE      ?= localhost/foreign7-api:dev
VERSION    ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
PG_PORT    ?= 5432
API_PORT   ?= 8080

NETWORK      = foreign7
DB_CONTAINER = foreign7-postgres
DB_VOLUME    = foreign7-pgdata
API_CONTAINER = foreign7-api
PG_CREDS     = foreign7:foreign7

DATABASE_URL      ?= postgres://$(PG_CREDS)@localhost:$(PG_PORT)/foreign7?sslmode=disable
TEST_DATABASE_URL ?= postgres://$(PG_CREDS)@localhost:$(PG_PORT)/foreign7_test?sslmode=disable
# Local development only. Production must set its own: `openssl rand -base64 48`.
JWT_SECRET        ?= dev-only-insecure-jwt-secret-do-not-use-in-production

SQLC = $(PODMAN) run --rm -v "$(CURDIR)":/src:Z -w /src $(SQLC_IMAGE)

.PHONY: help generate check-generated fmt vet test run db-up db-down db-reset psql \
        image image-run image-stop clean

help:
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk -F':.*## ' '{printf "  %-16s %s\n", $$1, $$2}'

generate: ## Regenerate internal/store from SQL (sqlc)
	$(SQLC) generate

check-generated: ## Fail if internal/store is out of date
	$(SQLC) diff

fmt: ## gofmt
	gofmt -w .

vet: ## go vet + gofmt check
	go vet ./...
	@test -z "$$(gofmt -l .)" || (gofmt -l . && echo "run: make fmt" && exit 1)

test: db-up ## Unit + integration tests against the local database
	TEST_DATABASE_URL="$(TEST_DATABASE_URL)" go test -race ./...

run: db-up ## Run the API from source on :$(API_PORT)
	DATABASE_URL="$(DATABASE_URL)" JWT_SECRET="$(JWT_SECRET)" LISTEN_ADDR=":$(API_PORT)" LOG_FORMAT=text \
		go run -ldflags "-X main.version=$(VERSION)" ./cmd/foreign7-api serve

db-up: ## Start PostgreSQL (container + volume) and create the test database
	@$(PODMAN) network exists $(NETWORK) || $(PODMAN) network create $(NETWORK) >/dev/null
	@if ! $(PODMAN) container exists $(DB_CONTAINER); then \
		$(PODMAN) run -d --name $(DB_CONTAINER) --network $(NETWORK) \
			-e POSTGRES_USER=foreign7 -e POSTGRES_PASSWORD=foreign7 -e POSTGRES_DB=foreign7 \
			-v $(DB_VOLUME):/var/lib/postgresql \
			-p 127.0.0.1:$(PG_PORT):5432 $(PG_IMAGE) >/dev/null; \
	else \
		$(PODMAN) start $(DB_CONTAINER) >/dev/null; \
	fi
	@for i in $$(seq 30); do \
		$(PODMAN) exec $(DB_CONTAINER) pg_isready -q -U foreign7 -d foreign7 && break; sleep 1; \
	done
	@$(PODMAN) exec $(DB_CONTAINER) psql -q -U foreign7 -d foreign7 -tc \
		"SELECT 1 FROM pg_database WHERE datname = 'foreign7_test'" | grep -q 1 || \
		$(PODMAN) exec $(DB_CONTAINER) createdb -U foreign7 foreign7_test
	@echo "postgres ready on localhost:$(PG_PORT)"

db-down: ## Stop PostgreSQL (data kept in the volume)
	-$(PODMAN) stop $(DB_CONTAINER)

db-reset: ## Delete PostgreSQL and its data
	-$(PODMAN) rm -f $(DB_CONTAINER)
	-$(PODMAN) volume rm $(DB_VOLUME)

psql: db-up ## Open psql on the dev database
	$(PODMAN) exec -it $(DB_CONTAINER) psql -U foreign7 -d foreign7

image: ## Build the container image (same Dockerfile as CI)
	$(PODMAN) build --build-arg VERSION=$(VERSION) -t $(IMAGE) .

image-run: db-up image ## Run the built image against the local database on :$(API_PORT)
	-$(PODMAN) rm -f $(API_CONTAINER) >/dev/null 2>&1
	$(PODMAN) run -d --name $(API_CONTAINER) --network $(NETWORK) -p 127.0.0.1:$(API_PORT):8080 \
		-e DATABASE_URL="postgres://$(PG_CREDS)@$(DB_CONTAINER):5432/foreign7?sslmode=disable" \
		-e JWT_SECRET="$(JWT_SECRET)" \
		$(IMAGE)
	@echo "API on http://localhost:$(API_PORT)  (logs: $(PODMAN) logs -f $(API_CONTAINER))"

image-stop: ## Stop and remove the API container
	-$(PODMAN) rm -f $(API_CONTAINER)

clean: image-stop db-reset ## Remove everything the targets above created
	-$(PODMAN) rmi $(IMAGE)
	-$(PODMAN) image prune -f --filter label=foreign7.stage=build
	-$(PODMAN) image prune -f --filter label=org.opencontainers.image.title=foreign7-api
	-$(PODMAN) network rm $(NETWORK)
