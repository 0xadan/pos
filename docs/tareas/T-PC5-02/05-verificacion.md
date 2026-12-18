# Verificación — T-PC5-02

Commit base: `91ca488` (orden de F5; `ESTADO.md` dice `7924ead`, corregir el registro) · Verificado sobre: working tree de `tarea/T-PC5-02` (HEAD `43e2054`, limpio) · Fecha: 2026-12-15

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ exit 0. Vitest 122 archivos, 3669 pruebas; Go 96 paquetes `ok`, 0 `FAIL`; agentes 26 OK |
| `make lint` | ✅ exit 0. go vet, staticcheck, build sin CGO, eslint, svelte-check: 924 archivos, 0 errores, 0 avisos |
| `make test-e2e` | no aplica (modo backend: rutas nuevas, sin cambios en rutas, respuestas ni permisos existentes; `frontend/` sin cambios) |
| `guardarrailes.py --base 91ca488` | ✅ 18 archivos · 0 errores · 0 avisos |
| `trazabilidad.py --tarea T-PC5-02` | ✅ 4/4: RF-57 (4 archivos), RF-73 (4), HU-11 (15), HU-22 (3) |

Diff contra `91ca488`: 18 archivos, +1063 / −9, sin migración nueva. Existentes tocados: `cmd/server/main.go` (cableado y alineación), `ofertas/servicio/servicio.go`, `shared/permisos/rutas.go` (solo agrega dos entradas), `ofertas/adaptadores/http/rutas.go`.

## Definición de terminado (`.agents/checklists/terminado.md`)
- [x] Descripción y *Acepta*: `ofertas/adaptadores/http/publicacion.go`; `cmd/server/ofertas_publicacion_test.go` (`TestRun_PublicacionOferta`).
- [x] Gherkin de PC-5 (HU-11, HU-22): citados por pruebas de backend; la pantalla queda en `FRONTEND-PENDIENTE.md`.
- [x] Cada RF/CP con prueba que lo cita: `trazabilidad.py` 4/4.
- [x] Dominio de tabla: `ofertas/dominio/publicacion_test.go`.
- [x] Sistema externo: N/A (ninguno en la tarea).
- [x] Riesgo alto: N/A (riesgo normal). Revisión ronda 1 sin pendientes (`04-revision.md`).
- [x] `make test` y `make lint` en verde.
- [x] Ninguna prueba usa ARCA, MP, impresora ni Open Food Facts reales.
- [x] Importes en centavos `int64` (`precio_centavos` y similares); sin redondeo nuevo.
- [x] Idempotencia y outbox: N/A (sin llamadas externas ni efectos posteriores). `POST publicada` sin PIN, según `02-plan.md`.
- [x] RN-21 y permisos: Cajero 403 `sin_permiso`, Dueño 200 (`shared/permisos/publicacion_test.go`).
- [x] Secretos: ninguno nuevo. Backend en `127.0.0.1`: sin cambios.
- [x] Registros de solo agregado: `publicada_en` es un UPDATE sobre `oferta`; FINALIZADA da 409 por el trigger de 0039.
- [x] Ayuda `H` y atajos: N/A (`FRONTEND-PENDIENTE`: «Teclas: ninguna»).
- [x] `CHANGELOG.md`: entrada agregada por el documentador (F6).
- [x] ADR: N/A (sin decisión técnica nueva). Documento maestro sin cambios (no aparece en el diff).
- [x] Registro `docs/tareas/T-PC5-02/`: 01 a 04, ESTADO y este 05.
- [x] `FRONTEND-PENDIENTE.md`: entrada de T-PC5-02 (línea 135).

## Contrato de la API vs código
`GET /api/ofertas/{id}/publicacion` y `POST /api/ofertas/{id}/publicada` están en `ofertas/adaptadores/http/rutas.go` (líneas 42-43) y en `shared/permisos/rutas.go`, como en `02-plan.md`.

## Criterio *Acepta* — prueba manual para el Dueño
1. Con `make dev`, entrar como Dueño y crear una oferta con un producto que tenga foto.
2. Pedir `GET /api/ofertas/{id}/publicacion`. Debería ver 200 con `titulo`, `precio_centavos`, `vigente` y `texto_propuesto`.
3. Pedir `POST /api/ofertas/{id}/publicada` y luego el GET. Debería ver 200 con `publicada_en` y esa fecha en el GET.
4. Finalizar la oferta y repetir el POST. Debería ver 409 `oferta_finalizada`.

## [Persona] pendiente
- Ninguno (`02-plan.md`: «[Persona]: no aplica»).

## Veredicto
**LISTO PARA CERRAR** en lo técnico. Faltan solo `CHANGELOG.md` (documentador, F6) y la prueba en pantalla de HU-11 y HU-22, diferida por modo backend.

## Pantalla (2026-12-17)
Verificación de cierre de la tanda de pantalla (modo frontend), HEAD `5c3e9336`, base `main`.

- `make test`: OK. Go 105 paquetes `ok`, 0 FAIL; kit de agentes 77 tests OK; Vitest 167 archivos y 4289 tests pasan.
- `make lint`: OK. `go vet`, staticcheck, build sin CGO; eslint sin errores; svelte-check 1063 archivos, 0 errores, 0 avisos.
- `specs_afectadas.py main T-PC5-02`: `TODAS`, así que corre la suite entera.
- `make test-e2e` (suite entera, 3 partes): partes 2/3 OK (173 y 192 passed); parte 1 OK al repetirla sola (210 passed). La primera corrida de la parte 1 no ejecutó ninguna spec: el puerto 7171 lo tenía un `pos-server-e2e` de otro worktree. Total 575 specs pasadas, 0 fallas reales.
- `guardarrailes.py --base main`: OK. 56 archivos, 0 errores, 0 avisos.
- `trazabilidad.py --tarea T-PC5-02`: 4/4 cubiertos (RF-57, RF-73, HU-11, HU-22).
- HU-11 y HU-22 @PC-5 en `frontend/e2e/publicar.spec.ts` (líneas 134-135 y 172-173): presentes y ejecutadas en verde dentro de la suite.
- CHANGELOG: no se cuenta como falla (se hace en F6).
