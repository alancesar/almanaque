SHELL := /usr/bin/env bash
.DEFAULT_GOAL := help

COMPOSE ?= docker compose
GO      ?= go
NPM     ?= npm

BACKEND_DIR  := backend
FRONTEND_DIR := frontend
ADMIN_DIR    := admin

-include .env
export OTEL_EXPORTER_OTLP_ENDPOINT OTEL_EXPORTER_OTLP_HEADERS OTEL_USER OTEL_PASSWORD
export OIDC_ISSUER OIDC_CLIENT_ID OIDC_CLIENT_SECRET OIDC_REDIRECT_URL OIDC_ADMIN_GROUP SESSION_SECRET

# Local runs skip the admin login (there is no Pocket ID on a laptop). Set
# ADMIN_AUTH_DISABLED=false in .env, with the OIDC_* variables, to test the real login.
ADMIN_AUTH_DISABLED ?= true

DB_USER ?= fifa
DB_NAME ?= fifa

.PHONY: help up dev start down reset \
	docker-up docker-down docker-reset docker-ps docker-logs db-wait db-wait-postgres db-psql redis-cli \
	backend api worker frontend admin \
	install install-backend install-frontend install-admin \
	build build-backend build-frontend build-admin \
	test test-all test-frontend test-admin \
	lint lint-backend lint-frontend lint-admin \
	check check-all

##@ Geral

help: ## Exibe esta ajuda com os comandos e URLs do projeto
	@awk 'BEGIN {FS = ":.*## "; printf "\nUso:\n  make <alvo>\n"} \
		/^##@/ { printf "\n%s\n", substr($$0, 5) } \
		/^[a-zA-Z0-9_-]+:.*?## / { printf "  %-18s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)
	@printf "\nURLs locais:\n"
	@printf "  %-18s %s\n" "Frontend:"   "http://localhost:5173"
	@printf "  %-18s %s\n" "Admin:"      "http://localhost:5174"
	@printf "  %-18s %s\n" "API:"        "http://localhost:8080  (/healthz, /api/*)"
	@printf "  %-18s %s\n" "Worker:"     "http://localhost:2112/metrics"
	@printf "\n"

##@ Stack Completa

up: docker-up $(FRONTEND_DIR)/node_modules $(ADMIN_DIR)/node_modules ## Sobe Docker e inicia backend (api + worker), frontend e admin
	@printf "\n==> Projeto iniciado! Pressione Ctrl+C para encerrar os servicos da aplicacao.\n"
	@printf "    Frontend:   http://localhost:5173\n"
	@printf "    Admin:      http://localhost:5174\n"
	@printf "    API:        http://localhost:8080\n"
	@printf "    Worker:     http://localhost:2112/metrics\n\n"
	@pids=""; \
	kill_tree() { \
		local pid=$$1; \
		local child; \
		for child in $$(pgrep -P "$$pid" 2>/dev/null); do \
			kill_tree "$$child"; \
		done; \
		kill -TERM "$$pid" 2>/dev/null || true; \
	}; \
	cleanup() { \
		trap - INT TERM; \
		printf "\n==> Encerrando servicos da aplicacao...\n"; \
		for pid in $$pids; do \
			kill_tree "$$pid"; \
		done; \
		wait 2>/dev/null || true; \
		printf "==> Servicos encerrados. (Containers Docker continuam ativos; use 'make down' para para-los.)\n"; \
	}; \
	trap cleanup INT TERM; \
	( (cd $(BACKEND_DIR) && $(GO) run ./cmd/api) 2>&1 | awk '{print "[api]      " $$0; fflush()}' ) & pids="$$pids $$!"; \
	( (cd $(BACKEND_DIR) && $(GO) run ./cmd/worker) 2>&1 | awk '{print "[worker]   " $$0; fflush()}' ) & pids="$$pids $$!"; \
	( (cd $(FRONTEND_DIR) && $(NPM) run dev) 2>&1 | awk '{print "[frontend] " $$0; fflush()}' ) & pids="$$pids $$!"; \
	( (cd $(ADMIN_DIR) && $(NPM) run dev) 2>&1 | awk '{print "[admin]    " $$0; fflush()}' ) & pids="$$pids $$!"; \
	wait 2>/dev/null || true

dev: up ## Alias para 'up'

start: up ## Alias para 'up'

down: docker-down ## Para os containers Docker

reset: docker-reset ## Para containers e apaga volumes (recria banco e migrations no proximo start)

##@ Docker e Infraestrutura

docker-up: ## Sobe os containers (Postgres, Redis) e aguarda ficarem prontos
	@echo "==> Subindo containers Docker..."
	$(COMPOSE) up -d
	@$(MAKE) --no-print-directory db-wait

docker-down: ## Para e remove os containers Docker
	$(COMPOSE) down

docker-reset: ## Remove containers e volumes Docker (apaga dados do Postgres)
	$(COMPOSE) down -v

docker-ps: ## Mostra o status dos containers Docker
	$(COMPOSE) ps

docker-logs: ## Acompanha os logs dos containers Docker
	$(COMPOSE) logs -f

db-wait-postgres:
	@echo "==> Aguardando PostgreSQL..."
	@for i in $$(seq 1 30); do \
		if $(COMPOSE) exec -T postgres pg_isready -h localhost -U $(DB_USER) -d $(DB_NAME) >/dev/null 2>&1; then \
			break; \
		fi; \
		if [ "$$i" -eq 30 ]; then \
			echo "Erro: PostgreSQL nao ficou pronto em 30s." >&2; \
			exit 1; \
		fi; \
		sleep 1; \
	done

db-wait: db-wait-postgres ## Aguarda PostgreSQL e Redis aceitarem conexoes
	@echo "==> Aguardando Redis..."
	@for i in $$(seq 1 30); do \
		if $(COMPOSE) exec -T redis redis-cli ping 2>/dev/null | grep -q PONG; then \
			break; \
		fi; \
		if [ "$$i" -eq 30 ]; then \
			echo "Erro: Redis nao ficou pronto em 30s." >&2; \
			exit 1; \
		fi; \
		sleep 1; \
	done

db-psql: ## Abre terminal psql no banco Postgres
	$(COMPOSE) exec postgres psql -U $(DB_USER) -d $(DB_NAME)

redis-cli: ## Abre terminal redis-cli no container Redis
	$(COMPOSE) exec redis redis-cli

##@ Servicos Individuais

backend: docker-up ## Sobe Docker e inicia API (:8080) e Worker (:2112) juntos
	@printf "\n==> Backend iniciado! Pressione Ctrl+C para encerrar.\n"
	@printf "    API:      http://localhost:8080\n"
	@printf "    Worker:   http://localhost:2112/metrics\n\n"
	@pids=""; \
	kill_tree() { \
		local pid=$$1; \
		local child; \
		for child in $$(pgrep -P "$$pid" 2>/dev/null); do \
			kill_tree "$$child"; \
		done; \
		kill -TERM "$$pid" 2>/dev/null || true; \
	}; \
	cleanup() { \
		trap - INT TERM; \
		printf "\n==> Encerrando backend...\n"; \
		for pid in $$pids; do \
			kill_tree "$$pid"; \
		done; \
		wait 2>/dev/null || true; \
	}; \
	trap cleanup INT TERM; \
	( (cd $(BACKEND_DIR) && $(GO) run ./cmd/api) 2>&1 | awk '{print "[api]      " $$0; fflush()}' ) & pids="$$pids $$!"; \
	( (cd $(BACKEND_DIR) && $(GO) run ./cmd/worker) 2>&1 | awk '{print "[worker]   " $$0; fflush()}' ) & pids="$$pids $$!"; \
	wait 2>/dev/null || true

api: ## Inicia apenas a HTTP API Go (:8080)
	cd $(BACKEND_DIR) && ADMIN_AUTH_DISABLED=$(ADMIN_AUTH_DISABLED) $(GO) run ./cmd/api

worker: ## Inicia apenas o worker de ingestao Go (:2112/metrics)
	cd $(BACKEND_DIR) && $(GO) run ./cmd/worker

frontend: $(FRONTEND_DIR)/node_modules ## Inicia apenas o Frontend Web Explorer (:5173)
	cd $(FRONTEND_DIR) && $(NPM) run dev

admin: $(ADMIN_DIR)/node_modules ## Inicia apenas a interface Admin (:5174)
	cd $(ADMIN_DIR) && $(NPM) run dev

##@ Dependencias

install: install-backend install-frontend install-admin ## Instala dependencias do backend, frontend e admin

install-backend: ## Baixa modulos Go do backend
	cd $(BACKEND_DIR) && $(GO) mod download

install-frontend: ## Instala dependencias npm do frontend
	cd $(FRONTEND_DIR) && $(NPM) install

install-admin: ## Instala dependencias npm do admin
	cd $(ADMIN_DIR) && $(NPM) install

$(FRONTEND_DIR)/node_modules:
	@$(MAKE) --no-print-directory install-frontend

$(ADMIN_DIR)/node_modules:
	@$(MAKE) --no-print-directory install-admin

##@ Build, Testes e Lint

build: build-backend build-frontend build-admin ## Compila backend, frontend e admin

build-backend: ## Compila os pacotes e comandos Go do backend
	cd $(BACKEND_DIR) && $(GO) build ./...

build-frontend: $(FRONTEND_DIR)/node_modules ## Gera build de producao do frontend
	cd $(FRONTEND_DIR) && $(NPM) run build

build-admin: $(ADMIN_DIR)/node_modules ## Gera build de producao do admin
	cd $(ADMIN_DIR) && $(NPM) run build

test: ## Executa testes unitarios do backend (sem Postgres)
	cd $(BACKEND_DIR) && $(GO) test -race -short ./...

test-frontend: $(FRONTEND_DIR)/node_modules ## Executa os testes unitarios do frontend (vitest)
	cd $(FRONTEND_DIR) && $(NPM) test

test-admin: $(ADMIN_DIR)/node_modules ## Executa os testes unitarios do admin (vitest)
	cd $(ADMIN_DIR) && $(NPM) test

test-all: ## Sobe Postgres e executa toda a suite de testes do backend (com integracao)
	$(COMPOSE) up -d postgres
	@$(MAKE) --no-print-directory db-wait-postgres
	cd $(BACKEND_DIR) && $(GO) test -race ./...

lint: lint-backend lint-frontend lint-admin ## Executa todos os linters (backend, frontend e admin)

lint-backend: ## Executa golangci-lint e o analisador de layout no backend
	cd $(BACKEND_DIR) && golangci-lint run ./...
	cd $(BACKEND_DIR) && $(GO) run ./cmd/layout ./...

lint-frontend: $(FRONTEND_DIR)/node_modules ## Executa oxlint no frontend
	cd $(FRONTEND_DIR) && $(NPM) run lint

lint-admin: $(ADMIN_DIR)/node_modules ## Executa oxlint no admin
	cd $(ADMIN_DIR) && $(NPM) run lint

check: lint test test-frontend test-admin build ## Executa toda verificacao rapida (lint, testes unitarios, vitest e build)

check-all: lint test-all test-frontend test-admin build ## Executa verificacao completa (inclui testes de integracao com Postgres)
