# Verificación — T-PC1-10

Commit base: `d04b6561aab6a9769a665bf8cc7bf5c1e64c7d54` · Verificado sobre: `working tree (main)` · Fecha: 2026-12-03

> `git status`: 16 archivos modificados y archivos nuevos de `T-PC1-10` en `backend/`, `frontend/` y `docs/tareas/T-PC1-10/`; sin cambios en `docs/analisis-funcional.md`, `CHANGELOG.md`, `docs/decisiones/` ni `config/`. Se mantienen sin tocar los 5 archivos sin seguimiento preexistentes anotados en `ESTADO.md` (`backend/server` y 4 CSV `VENTAS_*` en `testdata/starpos/`).

## Comandos

| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ Go: 36 paquetes con pruebas, 557 pruebas principales y 1.991 subpruebas (2.548 `PASS` sin caché vía `go test -count=1 -json ./...`), 0 fallas, 0 omitidas · Vitest: 15 archivos, 649/649 pruebas en verde (894 ms) · `medir-ram_test.sh`: 9/9 `ok` |
| `make lint` | ✅ `go vet ./...`, `go vet -tags e2e ./cmd/server`, `go tool staticcheck ./...`, `go tool staticcheck -tags e2e ./cmd/server`, `CGO_ENABLED=0 go build ./...`, `eslint .` y `svelte-check --tsconfig ./tsconfig.json --fail-on-warnings` (0 errores, 0 advertencias) |
| `make test-e2e` | ✅ `go test -tags e2e -run E2ESemilla ./cmd/server` ok (`1.459s`) · Playwright: 24/24 pruebas en verde en `28.7s` (`caja-apertura.spec.ts` 10, `caja-ticket.spec.ts` 4, `conexion.spec.ts` 1, `emparejar.spec.ts` 3, `offline.spec.ts` 1, `prueba-ram.spec.ts` 1, `teclas.spec.ts` 4) |
| `python3 scripts/agentes/guardarrailes.py --base d04b6561aab6a9769a665bf8cc7bf5c1e64c7d54` | ✅ 54 archivos · 0 errores · 1 aviso preexistente (`backend/cmd/server/inicio.go:169`, loguea `dirSecretos`, no secretos) |
| `python3 scripts/agentes/trazabilidad.py --tarea T-PC1-10 --estricto` | ✅ Cubiertos: 10/10 (`RN-20`, `RF-60`, `RF-68`, `RF-05`, `RF-31`, `RF-01`, `RF-20`, `RF-63`, `CP-01`, `CP-02`) |

## Definición de terminado

### Requisitos
- [x] Cumple la descripción de la tarea y su criterio *Acepta*. — Evidencia: `backend/internal/pos/`, `backend/migrations/0006_ventas.sql`, `backend/internal/contabilidad/adaptadores/sqlite/ventas.go`, `frontend/src/views/CajaPC.svelte`, `frontend/src/stores/ticket.svelte.ts`, `frontend/src/components/{ModalGenericoImporte,ModalProductoRapido}.svelte`; probado en `backend/cmd/server/venta_test.go`, `backend/cmd/server/caja_test.go` y `frontend/e2e/caja-ticket.spec.ts` (4/4).
- [x] Escenarios Gherkin de la etapa en curso cumplidos (y solo esos). — Evidencia: `01-analisis.md` y `04-revision.md` (`revisor-alcance` APROBADO).
- [x] Cada RF/CP de la tarea tiene al menos una prueba que cita su ID (`trazabilidad.py --tarea`). — Evidencia: `Cubiertos: 10/10`.

### Pruebas
- [x] Pruebas del dominio (de tabla). — Evidencia: `estados_test.go` y `ticket_test.go` en `backend/internal/pos/dominio/`.
- [x] Si toca un sistema externo: pruebas con su adaptador falso. — Evidencia: `pos/adaptadores/falso/adaptadores.go` y `frontend/src/lib/audio.ts` (`crearAudioFalso()`).
- [x] `make test` en verde. — Evidencia: Go 36 paquetes / 2.548 `PASS`, Vitest 649/649, `medir-ram_test.sh` 9/9.
- [x] `make lint` en verde. — Evidencia: 0 errores y 0 advertencias.
- [x] `make test-e2e` en verde si toca la caja. — Evidencia: Playwright 24/24 en `28.7s`.
- [x] Ninguna prueba usa ARCA producción, credenciales reales de MP ni la impresora real.

### Reglas
- [x] Importes en centavos `int64`; redondeo solo en `shared/dinero`; precios calculados hacia arriba (RF-40); los cobros no se redondean. — Evidencia: `revisor-dinero` Ronda 2 APROBADO.
- [x] Operaciones externas idempotentes y "consultar antes de reintentar". — N/A sistemas externos; `POST` sin reintentos automáticos en `ticket.ts`.
- [x] Efectos posteriores por outbox; manejadores idempotentes. — N/A en `T-PC1-10` (`Confirmada` en `T-PC1-16`).
- [x] Funciona sin internet si el requisito no depende de la red. — Evidencia: `offline.spec.ts` (1/1) y `caja-ticket.spec.ts` (0 peticiones externas).
- [x] Acciones de RN-21 en `LOG_AUDITORIA`; PIN donde la tabla lo indica. — Evidencia: `ITEM_BORRADO` sin PIN en la misma transacción (`TestTicket_SuprimirItemAuditado_RN21`).
- [x] Ningún secreto en repositorio, logs, API ni registro de la tarea. — Evidencia: `revisor-seguridad` APROBADO, `guardarrailes.py` 0 errores.
- [x] Tablas de registro de solo agregado. — Evidencia: `0006_ventas.sql`, `ventas_test.go`, `revisor-datos` Ronda 2 APROBADO.
- [x] Backend en `127.0.0.1`.
- [x] `guardarrailes.py` sin errores.

### Documentación
- [x] Atajos y ayuda `H` actualizados si hay teclas nuevas. — N/A (`T-PC1-11`).
- [ ] `CHANGELOG.md` con la entrada de la tarea. — Pendiente de F6 (`documentador`).
- [ ] ADR si hubo decisión técnica. — ADR `0012-ventas-ticket-escaneo.md` en F6 (`documentador`).
- [x] Documento maestro sin cambios.
- [x] Registro `docs/tareas/T-PC1-10/` completo.

## Criterio *Acepta* — prueba manual para el Dueño

1. Levantá el entorno local con `make dev` (si nunca configuraste el PIN del Dueño en la base de desarrollo, corré antes `make dev-pin`) y abrí `http://127.0.0.1:5173/`.
2. Emparejá la pantalla si lo pide y abrí la caja tocando `F` (por ejemplo, fondo fijo `20000` + `Enter`).
3. **Probar `CP-01`:** escribí `3*<codigo>` + `Enter`, luego `02` + `Enter` + `1500` + `Enter`, luego `<codigo>` + `Enter` → una sola línea agrupada `x4`, línea `Pan $1.500`, último ítem destacado en grande, contador en `5` unidades y total actualizado al instante (`< 300 ms`).
4. **Probar `CP-02`:** escribí un código inexistente (ej. `7799999000088`) + `Enter` → alerta sonora, mensaje `Ese código no existe.` + botón **Crear producto ahora** sin borrar el ticket; creá el producto y confirmá con `Enter` → se agrega al ticket.
5. **Probar `↑`/`↓` y `Supr`:** mové la selección y tocá `Supr` → resta de a 1 unidad (o desaparece si era `x1`) y queda auditado.
6. **Probar recuperación (`RF-05`):** recargá la página o reiniciá `make dev` con el ticket `EnCurso` → al volver, el ticket sigue intacto.

## [Persona] pendiente
- (ninguno)

## Veredicto
**LISTO PARA CERRAR** *(resta F6 `documentador` antes de la Parada 2).*
