# POS — comandos del proyecto (CLAUDE.md, sección Comandos).
# Frontend (desde T-PC1-08): pnpm en frontend/ (Node lo baja pnpm según
# devEngines de package.json). Primero: make frontend-deps.

.DEFAULT_GOAL := help

BACKEND  := backend
FRONTEND := frontend
DIST     := $(CURDIR)/dist
DEV_DATA := $(CURDIR)/.dev-data
DEV_CONFIG := $(DEV_DATA)/config
VERSION  ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)

# Lo que no puede correr dos veces a la vez en la PC aunque haya varios
# worktrees: Playwright (puertos 7171+) y make dev (7070 y 5173). El candado vive
# en el directorio común de git (scripts/agentes/candado.sh).
CANDADO := bash $(CURDIR)/scripts/agentes/candado.sh

.PHONY: capturas-diseno comparar-capturas lienzo
.PHONY: test-race help dev-config frontend-deps verificar-deps dev dev-celular dev-backend dev-pin dev-ia-clave test test-go test-instalacion test-frontend test-e2e test-e2e-directo lint fmt build build-frontend build-tauri paquete-medicion paquete-release

help: ## Lista los objetivos disponibles
	@grep -hE '^[a-zA-Z_-]+:.*## ' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*## "}; {printf "  %-16s %s\n", $$1, $$2}'

frontend-deps: ## Instala las dependencias del frontend (versiones fijas del lockfile)
	cd $(FRONTEND) && pnpm install --frozen-lockfile

verificar-deps:
	@test -d $(FRONTEND)/node_modules || { echo "Faltan las dependencias del frontend: corré make frontend-deps"; exit 1; }

# Copia config/ a .dev-data/config: lo que se guarda desde la pantalla de
# Configuración no toca el repo. No pisa los archivos que ya estén.
dev-config:
	@mkdir -p -m 0700 $(DEV_DATA)/secretos $(DEV_CONFIG)
	@chmod 0700 $(DEV_DATA) $(DEV_DATA)/secretos
	@for f in $(CURDIR)/config/*.json; do \
		destino="$(DEV_CONFIG)/$$(basename "$$f")"; \
		test -e "$$destino" || cp "$$f" "$$destino"; \
	done

dev: verificar-deps ## Backend (127.0.0.1:7070, datos en ./.dev-data, IA falsa) + Vite; entrar por http://127.0.0.1:5173/
	@$(CANDADO) dev bash -c "trap 'kill 0' EXIT INT TERM; \
		$(MAKE) --no-print-directory dev-backend & \
		cd $(FRONTEND) && pnpm dev"

# T-AND1-01: la entrada de celulares va en 127.0.0.1:7071 (sin Tailscale). El código se pide en la caja
# (http://127.0.0.1:5173/) y la app se abre en http://127.0.0.1:5174/.
dev-celular: verificar-deps ## Como make dev, más la app del celular en http://127.0.0.1:5174/
	@$(CANDADO) dev bash -c "trap 'kill 0' EXIT INT TERM; \
		POS_DIRECCION_REMOTA=127.0.0.1:7071 POS_ORIGEN_REMOTO=http://127.0.0.1:7071 $(MAKE) --no-print-directory dev-backend & \
		cd $(FRONTEND) && { pnpm dev & pnpm dev --mode celular; }"

dev-backend: dev-config ## Solo el backend en modo desarrollo (datos en ./.dev-data, copia de config/, IA, impresora, EAN y Mercado Pago falsos, 127.0.0.1:7070)
	cd $(BACKEND) && \
		POS_DIR_DATOS=$(DEV_DATA) \
		POS_DIR_CONFIG=$(DEV_CONFIG) \
		POS_LOG_FORMATO=texto \
		POS_LOG_NIVEL=debug \
		POS_LLM=falso \
		POS_IMPRESORA=falso \
		POS_EAN=falso \
		POS_MP=falso \
		POS_DRIVE=falso \
		POS_ARCA=falso \
		go run ./cmd/server

dev-pin: dev-config ## Carga el PIN del Dueño en ./.dev-data (pide el PIN dos veces, sin eco)
	cd $(BACKEND) && \
		POS_DIR_DATOS=$(DEV_DATA) \
		POS_DIR_CONFIG=$(DEV_CONFIG) \
		POS_LOG_FORMATO=texto \
		POS_LOG_NIVEL=info \
		go run ./cmd/server dueno-pin

dev-ia-clave: dev-config ## Carga la clave de la IA en ./.dev-data (pide clave y PIN, sin eco; ARGS=borrar para borrarla)
	cd $(BACKEND) && \
		POS_DIR_DATOS=$(DEV_DATA) \
		POS_DIR_CONFIG=$(DEV_CONFIG) \
		POS_LOG_FORMATO=texto \
		POS_LOG_NIVEL=info \
		go run ./cmd/server llm-clave $(ARGS)

# Procesos en que se reparte cmd/server dentro de make test (scripts/agentes/pruebas-go.sh).
GO_PARTES ?= 4

test: verificar-deps ## Pruebas unitarias y de integración (Go con temporales en memoria + Vitest + medir-ram.sh + instalacion_test.sh + kit de agentes)
	@$(MAKE) --no-print-directory -j2 --output-sync=target test-go test-instalacion
	cd $(FRONTEND) && pnpm test
	bash scripts/interfaz/medir-ram_test.sh
	python3 -B -m unittest discover -s scripts/agentes -p '*_test.py'
	python3 -B -m unittest discover -s scripts/documentacion -p '*_test.py'

# Las dos largas de make test; corren a la vez y cada una muestra su salida entera al terminar.
test-go:
	cd $(BACKEND) && bash $(CURDIR)/scripts/agentes/tmp-rapido.sh bash $(CURDIR)/scripts/agentes/pruebas-go.sh $(GO_PARTES) -timeout 20m

test-instalacion:
	bash scripts/mint/instalacion_test.sh

test-frontend: verificar-deps ## Solo el frontend: Vitest, eslint y svelte-check (tandas de pantalla; make test completo va al cierre)
	cd $(FRONTEND) && pnpm test
	cd $(FRONTEND) && pnpm lint
	cd $(FRONTEND) && pnpm check

test-race: ## Compuerta -race de fiscal, pos y pagos (lenta; sin tope de reloj en las pruebas)
	cd $(BACKEND) && go test -race -timeout 45m ./internal/fiscal/... ./internal/pos/... ./internal/pagos/...

# Partes en paralelo de make test-e2e (cada una con su backend y su puerto).
# En CI va de a una. SPEC corre solo esas specs, en un proceso:
#   make test-e2e SPEC="e2e/caja-cobro.spec.ts e2e/cobro-qr.spec.ts"
E2E_PARTES ?= $(if $(CI),1,4)
SPEC ?=

test-e2e: verificar-deps ## Playwright contra el backend con -tags e2e (datos temporales, 127.0.0.1:7171+) + e2e-semilla; E2E_PARTES=N partes en paralelo, SPEC=archivos para correr solo esas specs. Espera si ya hay otra corriendo
	@$(CANDADO) e2e $(MAKE) --no-print-directory test-e2e-directo

test-e2e-directo: verificar-deps
	cd $(BACKEND) && go test -tags e2e -run E2ESemilla ./cmd/server
ifneq ($(strip $(SPEC)),)
	cd $(FRONTEND) && pnpm exec playwright test $(SPEC)
else ifeq ($(E2E_PARTES),1)
	cd $(FRONTEND) && pnpm exec playwright test
else
	cd $(FRONTEND) && bash e2e/paralelo.sh $(E2E_PARTES)
endif

capturas-diseno: verificar-deps ## Capturas de todas las pantallas para el rediseño (1366×768 y 1920×1080, datos de ejemplo, adaptadores falsos); CAPTURAS=carpeta (por defecto ../pos-rediseno/capturas)
	cd $(FRONTEND) && POS_CAPTURAS_DIR=$(if $(CAPTURAS),$(abspath $(CAPTURAS)),$(abspath ../pos-rediseno/capturas)) $(CANDADO) e2e pnpm exec playwright test --config diseno/playwright.config.ts

lienzo: verificar-deps ## Renderiza láminas del lienzo «POS desde cero» a PNG para comparar lado a lado: PANTALLAS="C-Venta-1920 K-Efectivo-1920" (vacío = lista los disponibles); LIENZO=carpeta (por defecto docs/diseno/desde-cero), SALIDA=carpeta (por defecto LIENZO/render)
	cd $(FRONTEND) && node diseno/lienzo.ts $(abspath $(or $(LIENZO),docs/diseno/desde-cero)) $(abspath $(or $(SALIDA),$(or $(LIENZO),docs/diseno/desde-cero)/render)) $(PANTALLAS)

comparar-capturas: verificar-deps ## Compara capturas pixel a pixel con máscara de ruido: ANTES1=… ANTES2=… DESPUES=… (exit ≠ 0 si hay diferencias)
	@test -n "$(ANTES1)" -a -n "$(ANTES2)" -a -n "$(DESPUES)" || { echo "Uso: make comparar-capturas ANTES1=… ANTES2=… DESPUES=…"; exit 2; }
	cd $(FRONTEND) && node diseno/comparar.ts $(abspath $(ANTES1)) $(abspath $(ANTES2)) $(abspath $(DESPUES))

lint: verificar-deps ## go vet, staticcheck, gofmt, compilación sin CGO, eslint, svelte-check y documentación al día
	python3 -B scripts/documentacion/generar.py --check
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

paquete-release: build ## Paquete dist/pos-<version>.tar.gz + .sha256 para actualizar la PC del local (RF-74)
	scripts/empaquetar-release.sh --version $(VERSION) --binario $(DIST)/pos-server --salida $(DIST)

include scripts/agentes/Makefile.agentes
