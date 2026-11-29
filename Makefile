# Boond developer tasks.
#
# Requires Go 1.27+ and GNU make. Docker is only needed for the compose-* and
# dev-db targets. Recipes stay shell-agnostic: cmd.exe on Windows, sh on Unix.

ifeq ($(OS),Windows_NT)
EXE    := .exe
MKDIR  := if not exist bin mkdir bin
RMDIR  := if exist bin rmdir /s /q bin
else
EXE    :=
MKDIR  := mkdir -p bin
RMDIR  := rm -rf bin
endif

GO      ?= go
COMPOSE ?= docker compose
PWSH    ?= pwsh
BIN     := bin/boond$(EXE)
CMD     := ./cmd/boond

.DEFAULT_GOAL := help
.PHONY: help build test test-integration run migrate fmt vet compose-up compose-down dev-db clean

help:
	@echo Boond targets:
	@echo   build         Compile $(BIN)
	@echo   test          Run all Go tests
	@echo   test-integration  Run embedded-Postgres integration tests
	@echo   run           Start the API server from source
	@echo   migrate       Apply database migrations from source
	@echo   fmt           Format Go sources
	@echo   vet           Run go vet
	@echo   compose-up    Build and start the full stack
	@echo   compose-down  Stop the stack; volumes are kept
	@echo   dev-db        Start only Postgres and wait until healthy
	@echo   clean         Remove build output

build:
	@$(MKDIR)
	$(GO) build -trimpath -o $(BIN) $(CMD)

test:
	$(GO) test ./...

test-integration:
	$(GO) test -tags=integration ./internal/store ./internal/httpapi

run:
	$(GO) run $(CMD) serve

migrate:
	$(GO) run $(CMD) migrate

fmt:
	$(GO) fmt ./...

vet:
	$(GO) vet ./...

compose-up:
	$(COMPOSE) up -d --build

compose-down:
	$(COMPOSE) down

dev-db:
	$(PWSH) -NoProfile -File scripts/dev-db.ps1

clean:
	@$(RMDIR)
