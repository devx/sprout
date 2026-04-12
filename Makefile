GO ?= go

.PHONY: bootstrap bootstrap-env test build tidy dev-up dev-down run-api run-agent openapi-validate \
       image-api image-site-agent image-cli images

bootstrap: bootstrap-env
	$(GO) mod download

bootstrap-env:
	@if [ ! -f .env ]; then cp .env.example .env; fi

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

IMAGE_REPO ?= sprout
IMAGE_TAG  ?= latest

image-api:
	docker build -f build/Containerfile.api -t $(IMAGE_REPO)/sprout-api:$(IMAGE_TAG) .

image-site-agent:
	docker build -f build/Containerfile.site-agent -t $(IMAGE_REPO)/sprout-site-agent:$(IMAGE_TAG) .

image-cli:
	docker build -f build/Containerfile.cli -t $(IMAGE_REPO)/sprout-cli:$(IMAGE_TAG) .

images: image-api image-site-agent image-cli
