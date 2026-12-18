# Version comes from git tags (vX.Y.Z), see bin/release.sh.
# Untagged commits look like v0.42.0-3-gabc1234, local changes add -dirty.
# Override for builds without .git: make build VERSION=v1.0.0 COMMIT=abc1234
VERSION    ?= $(shell git describe --tags --match 'v[0-9]*' --always --dirty 2>/dev/null || echo dev)
COMMIT     ?= $(shell git rev-parse --short=8 HEAD 2>/dev/null || echo unknown)
BUILD_DATE ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

PKG     := github.com/shaninalex/today
LDFLAGS := -X $(PKG).Version=$(VERSION) -X $(PKG).Commit=$(COMMIT) -X $(PKG).BuildDate=$(BUILD_DATE)
COMPOSE := docker compose -f dev/docker-compose.yml

.PHONY: build build-backend version release up

build:
	$(MAKE) build-backend

build-backend:
	go build -ldflags "$(LDFLAGS)" -o bin/today ./app

version:
	@echo $(VERSION)

# make release BUMP=patch|minor|major (default: minor) or BUMP=1.2.3
release:
	./bin/release.sh $(or $(BUMP),minor)

up:
	$(COMPOSE) up -d --build --wait
