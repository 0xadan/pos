---
paths:
  - "**/*_test.go"
  - "**/*.test.ts"
  - "frontend/e2e/**"
  - "frontend/playwright.config.ts"
  - "backend/internal/shared/redpruebas/**"
  - "testdata/**"
  - "Makefile"
  - "scripts/agentes/**"
  - ".github/workflows/**"
---
# Pruebas y comandos en detalle

Se carga sola al leer o editar un archivo de este tema: qué puede tocar una prueba y cómo corren las suites. Índice de reglas: `docs/sistema/README.md`.

## Lo que una prueba nunca toca

- **Pruebas automáticas** (`make test`, `make test-e2e`): nunca ARCA producción, nunca credenciales reales de Mercado Pago, nunca la impresora real, nunca las fuentes de códigos reales, Open Food Facts y Precios Claros, ni sus fotos (se usa `POS_EAN=falso` o `httptest`), nunca Google Drive real (`POS_DRIVE=falso` o `httptest`), nunca Gemini real (`POS_LLM=falso` o `httptest`). Se usan homologación o adaptadores falsos; las pruebas de `cmd/server` corren con un transporte solo-loopback (ADR 0049). Las pruebas manuales que el plan marca **[Persona]** (impresión real en T-PC1-17, transferencias reales en T-PC2-01) las hace el Dueño, fuera de `make test`, y sus credenciales nunca entran al repositorio.
- **Tailscale** (ADR 0142): nunca Tailscale real ni `tailscale serve` real. Las pruebas usan un `tailscale` simulado (`scripts/mint/instalacion_test.sh`) y listeners en puerto 0 con el origen `https://pc.prueba.ts.net`.

## Cómo se prueba

- Go: pruebas de tabla para el dominio; pruebas de integración con SQLite en un archivo temporal y adaptadores falsos.
- **La base de una prueba se abre con `dbtest.Abrir(ctx, ruta)`** (`shared/db/dbtest`): copia una base ya migrada en vez de aplicar todas las migraciones, que tarda más de 0,5 s por prueba. En `cmd/server`, `envMigrada(t)`. `db.Abrir` y `envBase(t)` quedan para lo que prueba las migraciones, el primer arranque, la PC sin datos o una actualización.
- Frontend: Vitest para lógica (modos de teclado, detección del lector, cálculo de pesables) y Playwright para flujos de caja.
- Cada requisito que se cierra tiene al menos una prueba que cita su ID (`// RF-63`) y cubre los `CP-XX` relacionados.
- Datos de prueba de StarPOS en `testdata/starpos/` (CSV en Windows-1252, separadores `,` y `;`).

## Comandos en detalle

- `python3 scripts/agentes/suite.py <comando>` (por ejemplo `make test`): guarda la salida entera en un archivo, muestra solo el resumen y las fallas y sale con el mismo código.
- `make dev`: backend + frontend en modo desarrollo con adaptadores falsos (incluidos `POS_EAN=falso`, `POS_MP=falso` y `POS_DRIVE=falso`: en desarrollo y en e2e no se consulta Open Food Facts, Mercado Pago ni Google Drive). Para probar con un token real de Mercado Pago, el backend se levanta sin `POS_MP` (ver `docs/tareas/T-PC2-02/05-verificacion.md`).
- `make test`: pruebas unitarias y de integración (Go + Vitest + pruebas del kit de agentes). Tiene que pasar antes de cerrar una tarea. Las de Go usan temporales en memoria (`scripts/agentes/tmp-rapido.sh`; `POS_TMP_DISCO=1` los deja en disco) y corren con `scripts/agentes/pruebas-go.sh`: todos los paquetes juntos y, a la vez, `cmd/server` repartido en 4 procesos (`GO_PARTES=N`), porque usa globales y no admite `t.Parallel`. Una prueba nueva entra sola en alguna parte. A la vez que las de Go corre `scripts/mint/instalacion_test.sh`; `make test-go` y `make test-instalacion` corren cada una sola.
- `make test-frontend`: solo Vitest, eslint y svelte-check. En las tandas de pantalla reemplaza a `make test`, que junto con `make lint` se corre una vez, al cierre de la tarea (decisión del Dueño, 2026-12-17; `.agents/fases/F3-implementacion.md`). En el cierre de una pantalla la e2e es la de las specs afectadas (`scripts/agentes/specs_afectadas.py <commit-base> <ID>`, o la suite entera si dice `TODAS`); la suite entera la corren el CI en cada `main` integrado y el cierre de etapa (decisión del Dueño, 2026-12-17).
- `make test-e2e`: flujos de caja con Playwright (más lentos). Tiene que pasar antes de cerrar una tarea que toque la caja. Reparte las specs en 4 partes en paralelo que tardan parecido, cada una con su backend y su puerto desde `127.0.0.1:7171` (`E2E_PARTES=N`; en CI, 3 partes, cada una en su máquina). El reparto sale de `frontend/e2e/duraciones.json` (`scripts/agentes/partes_e2e.py`); si las partes quedan desparejas, `POS_E2E_MEDIR=1 make test-e2e` lo rehace; `make test-e2e SPEC="e2e/<archivo>.spec.ts"` corre solo esas specs. Nunca corren dos a la vez: un candado compartido entre worktrees (`scripts/agentes/candado.sh`) hace esperar a la segunda (igual con `make dev`). Cada corrida de Playwright (cada parte, y `make capturas-diseno`) tiene un tope de 30 min (`globalTimeout`; `POS_E2E_TOPE_MIN` lo cambia, 0 = sin tope; en CI, 45 min): una prueba colgada falla en vez de trabar el candado.
- **Auditoría de dependencias**: `.github/workflows/auditoria-dependencias.yml` corre cada lunes (govulncheck, `pnpm audit`, `cargo audit`). Avisa; no entra en `make test` ni frena cambios.
- Antes de la primera prueba del frontend: `make frontend-deps` (y una vez `pnpm exec playwright install chromium` en `frontend/`). `make dev` corre el backend en `127.0.0.1:7070` y Vite en `http://127.0.0.1:5173/`; `make test` suma Vitest y `scripts/interfaz/medir-ram_test.sh`; `make lint` suma eslint y svelte-check. Para medir la interfaz en la PC del local: `make paquete-medicion` (y `make build-tauri` en Mint).
