GO ?= go

.PHONY: test build tidy dev-up dev-down run-api run-agent openapi-validate

test:
	$(GO) test ./...

build:
	$(GO) build ./cmd/sprout-api
	$(GO) build ./cmd/sprout-site-agent
	$(GO) build ./cmd/sprout-cli

tidy:
	$(GO) mod tidy

dev-up:
	docker compose up -d postgres nats keycloak

dev-down:
	docker compose down -v

run-api:
	$(GO) run ./cmd/sprout-api

run-agent:
	$(GO) run ./cmd/sprout-site-agent

openapi-validate:
	yq e '.' api/openapi.yaml >/dev/null
