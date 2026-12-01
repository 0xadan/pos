# POS — comandos del proyecto (CLAUDE.md, sección Comandos).
# Hasta T-PC1-08 no hay frontend: test y lint corren solo la parte de Go.

.DEFAULT_GOAL := help

BACKEND  := backend
DIST     := $(CURDIR)/dist
DEV_DATA := $(CURDIR)/.dev-data
VERSION  ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

.PHONY: help dev dev-pin dev-ia-clave test test-e2e lint fmt build

help: ## Lista los objetivos disponibles
	@grep -hE '^[a-zA-Z_-]+:.*## ' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*## "}; {printf "  %-16s %s\n", $$1, $$2}'

dev: ## Backend en modo desarrollo (datos en ./.dev-data, config del repo, IA falsa, 127.0.0.1:7070)
	@mkdir -p -m 0700 $(DEV_DATA)/secretos
	@chmod 0700 $(DEV_DATA) $(DEV_DATA)/secretos
	cd $(BACKEND) && \
		POS_DIR_DATOS=$(DEV_DATA) \
		POS_DIR_CONFIG=$(CURDIR)/config \
		POS_LOG_FORMATO=texto \
		POS_LOG_NIVEL=debug \
		POS_LLM=falso \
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

test: ## Pruebas unitarias y de integración (Go)
	cd $(BACKEND) && go test ./...

test-e2e: ## Flujos de caja con Playwright (llega en T-PC1-08)
	@echo "test-e2e todavía no existe: llega con el frontend en T-PC1-08."

lint: ## go vet, staticcheck, gofmt y compilación sin CGO
	cd $(BACKEND) && go vet ./...
	cd $(BACKEND) && go tool staticcheck ./...
	cd $(BACKEND) && CGO_ENABLED=0 go build ./...
	@cd $(BACKEND) && fuera=$$(gofmt -l .); \
		if [ -n "$$fuera" ]; then echo "Archivos sin gofmt:"; echo "$$fuera"; exit 1; fi

fmt: ## Formatea el código Go
	cd $(BACKEND) && gofmt -w .

build: ## Compila el binario en dist/pos-server
	@mkdir -p $(DIST)
	cd $(BACKEND) && CGO_ENABLED=0 go build -trimpath \
		-ldflags "-s -w -X main.version=$(VERSION)" \
		-o $(DIST)/pos-server ./cmd/server

include scripts/agentes/Makefile.agentes
