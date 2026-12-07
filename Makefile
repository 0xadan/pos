# POS — comandos del proyecto (CLAUDE.md, sección Comandos).
# Frontend (desde T-PC1-08): pnpm en frontend/ (Node lo baja pnpm según
# devEngines de package.json). Primero: make frontend-deps.

.DEFAULT_GOAL := help

BACKEND  := backend
FRONTEND := frontend
DIST     := $(CURDIR)/dist
DEV_DATA := $(CURDIR)/.dev-data
VERSION  ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

.PHONY: help frontend-deps verificar-deps dev dev-backend dev-pin dev-ia-clave test test-e2e lint fmt build build-frontend build-tauri paquete-medicion

help: ## Lista los objetivos disponibles
	@grep -hE '^[a-zA-Z_-]+:.*## ' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*## "}; {printf "  %-16s %s\n", $$1, $$2}'

frontend-deps: ## Instala las dependencias del frontend (versiones fijas del lockfile)
	cd $(FRONTEND) && pnpm install --frozen-lockfile

verificar-deps:
	@test -d $(FRONTEND)/node_modules || { echo "Faltan las dependencias del frontend: corré make frontend-deps"; exit 1; }

dev: verificar-deps ## Backend (127.0.0.1:7070, datos en ./.dev-data, IA falsa) + Vite; entrar por http://127.0.0.1:5173/
	@trap 'kill 0' EXIT INT TERM; \
		$(MAKE) --no-print-directory dev-backend & \
		cd $(FRONTEND) && pnpm dev

dev-backend: ## Solo el backend en modo desarrollo (datos en ./.dev-data, config del repo, IA, impresora y EAN falsos, 127.0.0.1:7070)
	@mkdir -p -m 0700 $(DEV_DATA)/secretos
	@chmod 0700 $(DEV_DATA) $(DEV_DATA)/secretos
	cd $(BACKEND) && \
		POS_DIR_DATOS=$(DEV_DATA) \
		POS_DIR_CONFIG=$(CURDIR)/config \
		POS_LOG_FORMATO=texto \
		POS_LOG_NIVEL=debug \
		POS_LLM=falso \
		POS_IMPRESORA=falso \
		POS_EAN=falso \
		go run ./cmd/server

dev-pin: ## Carga el PIN del Dueño en ./.dev-data (pide el PIN dos veces, sin eco)
	@mkdir -p -m 0700 $(DEV_DATA)/secretos
	@chmod 0700 $(DEV_DATA) $(DEV_DATA)/secretos
	cd $(BACKEND) && \
		POS_DIR_DATOS=$(DEV_DATA) \
		POS_DIR_CONFIG=$(CURDIR)/config \
		POS_LOG_FORMATO=texto \
		POS_LOG_NIVEL=info \
		go run ./cmd/server dueno-pin

dev-ia-clave: ## Carga la clave de la IA en ./.dev-data (pide clave y PIN, sin eco; ARGS=borrar para borrarla)
	@mkdir -p -m 0700 $(DEV_DATA)/secretos
	@chmod 0700 $(DEV_DATA) $(DEV_DATA)/secretos
	cd $(BACKEND) && \
		POS_DIR_DATOS=$(DEV_DATA) \
		POS_DIR_CONFIG=$(CURDIR)/config \
		POS_LOG_FORMATO=texto \
		POS_LOG_NIVEL=info \
		go run ./cmd/server llm-clave $(ARGS)

test: verificar-deps ## Pruebas unitarias y de integración (Go + Vitest + medir-ram.sh con /proc falso)
	cd $(BACKEND) && go test ./...
	cd $(FRONTEND) && pnpm test
	bash scripts/interfaz/medir-ram_test.sh

test-e2e: verificar-deps ## Playwright contra el backend con -tags e2e (datos temporales, 127.0.0.1:7171) + e2e-semilla
	cd $(BACKEND) && go test -tags e2e -run E2ESemilla ./cmd/server
	cd $(FRONTEND) && pnpm exec playwright test

lint: verificar-deps ## go vet, staticcheck, gofmt, compilación sin CGO, eslint y svelte-check
	cd $(BACKEND) && go vet ./...
	cd $(BACKEND) && go vet -tags e2e ./cmd/server
	cd $(BACKEND) && go tool staticcheck ./...
	cd $(BACKEND) && go tool staticcheck -tags e2e ./cmd/server
	cd $(BACKEND) && CGO_ENABLED=0 go build ./...
	@cd $(BACKEND) && fuera=$$(gofmt -l .); \
		if [ -n "$$fuera" ]; then echo "Archivos sin gofmt:"; echo "$$fuera"; exit 1; fi
	cd $(FRONTEND) && pnpm lint
	cd $(FRONTEND) && pnpm check

fmt: ## Formatea el código Go
	cd $(BACKEND) && gofmt -w .

build-frontend: verificar-deps ## Compila la interfaz (Vite) y la copia a la carpeta que embebe el binario
	cd $(FRONTEND) && pnpm build
	$(FRONTEND)/scripts/copiar-interfaz.sh

build: build-frontend ## Compila la interfaz y el binario (un solo archivo) en dist/pos-server
	@mkdir -p $(DIST)
	cd $(BACKEND) && CGO_ENABLED=0 go build -trimpath \
		-ldflags "-s -w -X main.version=$(VERSION)" \
		-o $(DIST)/pos-server ./cmd/server

build-tauri: verificar-deps ## Ventana Tauri (.deb y AppImage; compilar en Mint o Ubuntu 24.04, necesita Rust y webkit2gtk-4.1)
	cd $(FRONTEND) && pnpm tauri build --bundles deb,appimage

paquete-medicion: build ## Carpeta dist/pos-medicion para medir RAM y teclas en la PC del local (ADR 0001)
	scripts/interfaz/paquete.sh

include scripts/agentes/Makefile.agentes
