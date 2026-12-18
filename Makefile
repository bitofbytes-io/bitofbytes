.DEFAULT_GOAL := check
.PHONY: run local build-github lint test check vuln js-check js-test

# Pinned to match the sibling repos (dined, noted); never @latest.
GOVULNCHECK_VERSION ?= v1.7.0

REGISTRY ?= registry.tail209cfc.ts.net
IMAGE_NAME ?= $(REGISTRY)/bob
IMAGE_TAG ?= $(shell git rev-parse --short HEAD)
IMAGE = $(IMAGE_NAME):$(IMAGE_TAG)
VERSION ?= $(IMAGE_TAG)
REVISION ?= $(shell git rev-parse HEAD)
SOURCE_URL ?= https://github.com/bitofbytes-io/bitofbytes
LOG_LEVEL ?= warn

# The app reads only the process environment. `run` exports an optional .env
# (copied from .env.template); `local` does the same on each launch via .air.toml.
# Values in .env override variables already set in the shell.
# Production gets its environment from the Swarm stack.
run:
	@set -ea; if [ -f .env ]; then . ./.env; fi; set +a; exec go run ./cmd/bob

local:
	@exec air

# CI: build the arm64 image and push it in one step. METADATA_FILE, when set,
# receives buildx's build metadata; CI reads the pushed digest from it.
build-github:
	echo ">> Building and pushing $(IMAGE)"
	docker buildx inspect >/dev/null 2>&1 || docker buildx create --use
	docker buildx build -f Docker/Dockerfile --platform=linux/arm64/v8 \
		--build-arg LOG_LEVEL="$(LOG_LEVEL)" --build-arg VERSION="$(VERSION)" \
		--build-arg REVISION="$(REVISION)" --build-arg SOURCE_URL="$(SOURCE_URL)" \
		$(if $(METADATA_FILE),--metadata-file "$(METADATA_FILE)") -t "$(IMAGE)" --push .

# Linters (including govet) and the gofmt/goimports formatters are configured in .golangci.yml;
# `golangci-lint fmt` applies the formatting fixes.
lint:
	golangci-lint run

test:
	go test -race ./...

# Fails on reachable vulnerabilities. Needs network access for the vulnerability database.
vuln:
	go run golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION) ./...

# Parse each static/*.js file as a classic browser script (needs Node on PATH).
js-check:
	node scripts/check-classic-script.js static/*.js

js-test:
	node --test scripts/nocturne.test.js

# Mirrors the PR checks job (golangci-lint with govet and gofmt/goimports, race tests, build).
# `make vuln` is a separate PR check step and is not part of this target.
check: lint test
	go build ./cmd/bob
