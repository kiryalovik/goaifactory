# Makefile for goaifactory — Go WebSocket backend + React/Vite frontend
# Usage: make [target]

SHELL := bash
.ONESHELL:
.SHELLFLAGS := -eu -o pipefail -c
.DELETE_ON_ERROR:
MAKEFLAGS += --warn-undefined-variables
MAKEFLAGS += --no-builtin-rules

# --- Project ---
PROJECT   ?= goaifactory
MODULE    := $(shell head -1 go.mod | awk '{print $$2}')
GO        ?= go
GOFLAGS   ?=
NPM       ?= npm
WEB_DIR   := web
LDFLAGS   ?= -s -w

# --- Git ---
VERSION    ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT     ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_TIME := $(shell date -u '+%Y-%m-%dT%H:%M:%SZ')

# --- Build ---
BIN_DIR  := bin
RUN_DIR  := .run
MAIN_PKG ?= ./cmd/server
BINARY   := $(BIN_DIR)/$(PROJECT)

# --- Tools ---
GOTEST      ?= $(GO) test
GOTESTFLAGS ?= -race -count=1

ifneq (,$(wildcard .env))
include .env
export
endif

.DEFAULT_GOAL := help

##@ Development

.PHONY: install
install: ## Install Go and frontend dependencies
	$(GO) mod download
	cd $(WEB_DIR) && $(NPM) install

.PHONY: build
build: build-backend ## Build frontend assets and backend binary (embedded frontend)

.PHONY: build-web
build-web: ## Build frontend production bundle (web/dist)
	cd $(WEB_DIR) && $(NPM) run build

.PHONY: build-backend
build-backend: build-web ## Build Go server binary with embedded frontend (bin/goaifactory)
	@mkdir -p $(BIN_DIR)
	$(GO) build $(GOFLAGS) -ldflags '$(LDFLAGS)' -o $(BINARY) $(MAIN_PKG)

.PHONY: run
run: build ## Build everything and run server in foreground (Ctrl-C or make stop)
	@mkdir -p $(RUN_DIR); \
	$(BINARY) & \
	server_pid=$$!; \
	echo $$server_pid > $(RUN_DIR)/server.pid; \
	trap 'rm -f $(RUN_DIR)/server.pid' EXIT; \
	if wait $$server_pid; then run_status=0; else run_status=$$?; fi; \
	if [ $$run_status -eq 130 ] || [ $$run_status -eq 143 ]; then exit 0; fi; \
	exit $$run_status

.PHONY: start
start: build ## Build everything and run server in background (logs: .run/server.log)
	@mkdir -p $(RUN_DIR); \
	if [ -f $(RUN_DIR)/server.pid ] && kill -0 $$(cat $(RUN_DIR)/server.pid) 2>/dev/null; then \
		echo "Server already running (PID $$(cat $(RUN_DIR)/server.pid))."; \
	else \
		nohup $(BINARY) > $(RUN_DIR)/server.log 2>&1 & \
		server_pid=$$!; \
		echo $$server_pid > $(RUN_DIR)/server.pid; \
		echo "Server started (PID $$server_pid). Logs: $(RUN_DIR)/server.log"; \
	fi

.PHONY: stop
stop: ## Stop backend/frontend started by make run, start, or dev
	@stop_tree() { \
		local parent="$$1" child; \
		for child in $$(pgrep -P "$$parent" 2>/dev/null || true); do stop_tree "$$child"; done; \
		kill "$$parent" 2>/dev/null || true; \
	}; \
	stopped=0; \
	for name in server frontend; do \
		pidfile="$(RUN_DIR)/$${name}.pid"; \
		if [ -f "$$pidfile" ]; then \
			pid=$$(cat "$$pidfile"); \
			if kill -0 "$$pid" 2>/dev/null; then \
				stop_tree "$$pid"; \
				echo "Stopped $$name (PID $$pid)."; \
				stopped=1; \
			fi; \
			rm -f "$$pidfile"; \
		fi; \
	done; \
	if [ "$$stopped" -eq 0 ]; then echo "No Makefile-managed process is running."; fi

.PHONY: dev
dev: ## Run backend and Vite dev server (Ctrl-C or make stop stops both)
	@mkdir -p $(RUN_DIR); \
	echo "Backend: http://localhost:$${PORT:-8080}  Frontend: http://localhost:5173"; \
	backend_pid=""; frontend_pid=""; \
	cleanup() { \
		rm -f $(RUN_DIR)/server.pid $(RUN_DIR)/frontend.pid; \
		if [ -n "$$backend_pid" ]; then kill "$$backend_pid" 2>/dev/null || true; fi; \
		if [ -n "$$frontend_pid" ]; then kill "$$frontend_pid" 2>/dev/null || true; fi; \
	}; \
	trap cleanup EXIT INT TERM; \
	$(GO) run $(MAIN_PKG) & \
	backend_pid=$$!; echo $$backend_pid > $(RUN_DIR)/server.pid; \
	(cd $(WEB_DIR) && $(NPM) run dev) & \
	frontend_pid=$$!; echo $$frontend_pid > $(RUN_DIR)/frontend.pid; \
	wait

.PHONY: dev-backend
dev-backend: ## Run Go backend only (go run ./cmd/server)
	$(GO) run $(MAIN_PKG)

.PHONY: dev-frontend
dev-frontend: ## Run Vite dev server only
	cd $(WEB_DIR) && $(NPM) run dev

##@ Testing

.PHONY: test
test: test-backend test-frontend ## Run backend and frontend tests

.PHONY: test-backend
test-backend: ## Run Go tests with race detector
	$(GOTEST) $(GOTESTFLAGS) ./...

.PHONY: test-frontend
test-frontend: ## Run frontend Vitest suite
	cd $(WEB_DIR) && $(NPM) test

.PHONY: test-cover
test-cover: ## Run Go tests with HTML coverage report
	$(GOTEST) $(GOTESTFLAGS) -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

##@ Code Quality

.PHONY: lint
lint: vet typecheck ## Run Go vet and frontend TypeScript typecheck

.PHONY: vet
vet: ## Run go vet
	$(GO) vet ./...

.PHONY: typecheck
typecheck: ## Type-check frontend TypeScript
	cd $(WEB_DIR) && npx tsc --noEmit

.PHONY: fmt
fmt: ## Format Go code
	$(GO) fmt ./...

.PHONY: tidy
tidy: ## Tidy and verify go.mod
	$(GO) mod tidy
	$(GO) mod verify

##@ CI

.PHONY: ci
ci: lint test build ## Run full CI pipeline

##@ Cleanup

.PHONY: clean
clean: ## Remove build artifacts (keeps web/dist/.gitkeep)
	rm -rf $(BIN_DIR) coverage.out coverage.html
	@if [ -d $(WEB_DIR)/dist ]; then find $(WEB_DIR)/dist -mindepth 1 ! -name '.gitkeep' -delete; fi

##@ Help

.PHONY: help
help: ## Show this help
	@awk 'BEGIN {FS = ":.*##"; printf "Usage:\n  make \033[36m<target>\033[0m\n"} \
		/^[a-zA-Z_-]+:.*?## / {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2} \
		/^##@/ {printf "\n\033[1m%s\033[0m\n", substr($$0, 5)}' $(MAKEFILE_LIST)
