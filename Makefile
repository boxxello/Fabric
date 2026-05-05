.DEFAULT_GOAL := help

.PHONY: \
	help all build build-go build-web check test test-go check-web \
	start stop restart status logs clean update-patterns \
	dev dev-full dev-detached dev-stop \
	docker-build docker-up docker-down docker-logs \
	docker-dev-build docker-dev-up docker-dev-down docker-dev-logs docker-dev-shell

GO_BIN ?= go
FABRIC_SRC ?= $(CURDIR)
FABRIC_BIN ?= $(FABRIC_SRC)/fabric
WEB_DIR ?= $(FABRIC_SRC)/web
API_PORT ?= 8080
WEB_PORT ?= 5173
FABRIC_CONFIG_DIR ?= $(HOME)/.config/fabric
HOST_UID ?= $(shell id -u)
HOST_GID ?= $(shell id -g)
DOCKER_COMPOSE ?= docker compose -f $(FABRIC_SRC)/scripts/docker/compose.yaml
DOCKER_COMPOSE_DEV ?= docker compose -f $(FABRIC_SRC)/scripts/docker/compose.dev.yaml

export FABRIC_CONFIG_DIR
export HOST_UID
export HOST_GID

all: build

help:
	@echo "Fabric Make targets"
	@echo ""
	@echo "  make dev              Start Docker dev stack attached (API :8080, web :5173)"
	@echo "  make dev-detached     Start Docker dev stack in the background"
	@echo "  make dev-stop         Stop Docker dev stack"
	@echo "  make logs             Tail Docker dev logs"
	@echo "  make status           Check API and web ports"
	@echo ""
	@echo "  make start            Start production Docker API stack"
	@echo "  make stop             Stop Docker stacks"
	@echo "  make restart          Restart Docker dev stack"
	@echo "  make build            Build production Docker image"
	@echo "  make clean            Stop stacks and remove Compose volumes"
	@echo ""
	@echo "  make test             Run Go tests and Svelte checks locally"
	@echo "  make build-go         Build local Go binary"
	@echo "  make build-web        Build local SvelteKit app"
	@echo ""
	@echo "  FABRIC_CONFIG_DIR=$(FABRIC_CONFIG_DIR)"
	@echo "  HOST_UID=$(HOST_UID) HOST_GID=$(HOST_GID)"

build: docker-build

build-go:
	cd $(FABRIC_SRC) && $(GO_BIN) build -buildvcs=false -o $(FABRIC_BIN) ./cmd/fabric/

build-web:
	cd $(WEB_DIR) && npm run build

check: test

test: test-go check-web

test-go:
	cd $(FABRIC_SRC) && $(GO_BIN) test ./...

check-web:
	cd $(WEB_DIR) && npm run check

dev: docker-dev-up

dev-full: docker-dev-up

dev-detached:
	@mkdir -p $(FABRIC_CONFIG_DIR)
	$(DOCKER_COMPOSE_DEV) up -d --build --remove-orphans

dev-stop: docker-dev-down

start: docker-up

stop:
	-$(DOCKER_COMPOSE_DEV) down --remove-orphans
	-$(DOCKER_COMPOSE) down --remove-orphans

restart:
	$(MAKE) --no-print-directory docker-dev-down
	$(MAKE) --no-print-directory docker-dev-up

status:
	@echo "=== Fabric services ==="
	@echo -n "  API :$(API_PORT)    " && curl -fsS --max-time 5 http://localhost:$(API_PORT)/config > /dev/null 2>&1 && echo "UP" || echo "DOWN"
	@echo -n "  Web :$(WEB_PORT)   " && curl -fsS --max-time 5 http://localhost:$(WEB_PORT)/@vite/client > /dev/null 2>&1 && echo "UP" || echo "DOWN"

logs: docker-dev-logs

update-patterns:
	$(DOCKER_COMPOSE) run --rm fabric --updatepatterns

clean: stop
	-$(DOCKER_COMPOSE_DEV) down --remove-orphans --volumes
	-$(DOCKER_COMPOSE) down --remove-orphans --volumes

docker-build:
	$(DOCKER_COMPOSE) build

docker-up:
	@mkdir -p $(FABRIC_CONFIG_DIR)
	$(DOCKER_COMPOSE) up -d --build --remove-orphans

docker-down:
	$(DOCKER_COMPOSE) down --remove-orphans

docker-logs:
	$(DOCKER_COMPOSE) logs -f

docker-dev-build:
	$(DOCKER_COMPOSE_DEV) build

docker-dev-up:
	@mkdir -p $(FABRIC_CONFIG_DIR)
	$(DOCKER_COMPOSE_DEV) up --build --remove-orphans

docker-dev-down:
	$(DOCKER_COMPOSE_DEV) down --remove-orphans

docker-dev-logs:
	$(DOCKER_COMPOSE_DEV) logs -f

docker-dev-shell:
	$(DOCKER_COMPOSE_DEV) run --rm --no-deps api sh
