# Implementación — T-PC1-14 Tickets en espera

## Pruebas en rojo (antes de implementar — `qa-pruebas`, 2026-12-05)

### Archivos creados/modificados
- `backend/internal/pos/dominio/ticket_test.go` (M): `TestVenta_TieneItemsActivos`, `TestVenta_Pausar`, `TestVenta_Retomar`, `TestVenta_CancelarVacia` (`RF-02`, `RF-68`, `RNF-08`, `RNF-12`, `RNF-14`, `RNF-15`, `7.4`).
- `backend/internal/pos/servicio/espera_test.go` (N): `TestEspera_ExigeTurnoAbierto_Y_Dispositivo`, `TestEspera_PausarTicketVacio_Rechaza`, `TestEspera_PausarYRetomar_HU03`, `TestEspera_RetomarConEnCursoActivo_AutoPausa`, `TestEspera_RetomarConEnCursoVacioTrasSupr_SinBorrarFilas`, `TestEspera_RetomarErroresYAislamientoDispositivo`, `TestEspera_CorteDeLuz_CP30`, `TestEspera_MultiTurnoYMultiUsuario_RF20` (`RF-02`, `RF-05`, `RF-20`, `RF-68`, `RN-21`, `RNF-03`, `RNF-08`, `RNF-12`, `RNF-14`, `RNF-15`, `CP-30`, `@PC-1 HU-03`, `7.4`).
- `backend/internal/pos/adaptadores/http/espera_test.go` (N): `TestHTTP_Espera_SeguridadTurnoYListaVacia`, `TestHTTP_Espera_PausarListarRetomar_Y_Errores` (`RF-02`, `RF-20`, `RF-68`, `RN-21`, `RNF-04`, `RNF-09`, `RNF-12`, `RNF-15`, `7.4`).
- `backend/cmd/server/venta_test.go` (M): `TestRun_RutasEsperaMontadasYExigeSesionYTurno`, `TestRun_Espera_HU03_Y_ReinicioCP30` (`CP-30`, `@PC-1 HU-03`, `RF-02`, `RF-05`, `RF-20`, `RF-68`, `RN-21`, `RNF-03`, `RNF-04`, `RNF-09`, `RNF-12`, `RNF-14`, `RNF-15`, `7.4`).
- `frontend/src/lib/espera.test.ts` (N): `crearClienteEspera`, `formatearHoraEspera`, `resumenItemsEspera` (`RF-02`, `RF-05`, `RNF-03`, `RNF-09`, `RNF-12`, `RNF-15`).
- `frontend/src/stores/ticket.svelte.test.ts` (M): `establecerVenta`, `limpiarEntrada` y descarte de `cargar()` en vuelo (`RF-02`, `RF-05`, `RF-68`).
- `frontend/src/stores/espera.svelte.test.ts` (N): `crearEstadoEspera` (`RF-02`, `RF-05`, `RF-20`, `RF-31`, `RF-68`, `RNF-03`).
- `frontend/src/teclado/caja.test.ts` (M): actualización de `ACCIONES_IMPLEMENTADAS` (`enviar_espera`, `ver_espera`), baja de `q`/`F3` en no disponibles y suite de `F3`, `Q`, `esperaAbierta` (`↑`/`↓`/`Enter`/`Esc`/`Alt+V`) y ayuda `H` (`RF-02`, `RF-27`, `RN-15`, `CP-46`, `RNF-16`).
- `frontend/e2e/caja-espera.spec.ts` (N): flujo completo `@PC-1 HU-03`, `CP-30`, `RN-15`/`CP-37` en modal `Q`, auto-pausa, `Supr` vacío y `F3` vacío (`RF-02`, `RF-05`, `RF-27`, `RF-31`, `RF-68`, `RN-15`, `CP-30`, `CP-37`, `CP-46`, `RNF-01`, `RNF-03`, `RNF-12`, `RNF-14`, `RNF-15`, `RNF-16`, `@PC-1 HU-03`).

### Evidencia de rojo inicial
| Suite / Prueba | Falla por | OK |
| :--- | :--- | :---: |
| Go `pos/dominio` (`cd backend && go test ./...`) | `[build failed]` — faltan `TieneItemsActivos`, `Pausar`, `Retomar`, `CancelarVacia`, `ErrTicketVacio`, `CodigoTicketVacio` | ✅ |
| Go `pos/servicio` (`cd backend && go test ./...`) | `[build failed]` — faltan `PausarTicketEnCurso`, `ListarTicketsEnEspera`, `RetomarTicketEnEspera`, `dominio.ErrTicketVacio` | ✅ |
| Go `pos/adaptadores/http` (`TestHTTP_Espera_*`) | `404 page not found` en `/api/caja/espera`, `/api/caja/ticket/espera` y `/api/caja/espera/1/retomar` (esperaba `405`/`409`) | ✅ |
| Go `cmd/server` (`TestRun_RutasEspera*`, `TestRun_Espera_HU03*`) | `404 page not found` en las 3 rutas de espera (esperaba `409 sin_turno` / `200`) | ✅ |
| Vitest `src/lib/espera.test.ts` (`cd frontend && pnpm test`) | `Error: Cannot find module './espera'` | ✅ |
| Vitest `src/stores/espera.svelte.test.ts` | `Error: Cannot find module './espera.svelte'` | ✅ |
| Vitest `src/stores/ticket.svelte.test.ts` | 2 fallan: `TypeError: s.establecerVenta is not a function` | ✅ |
| Vitest `src/teclado/caja.test.ts` | 4 fallan: faltan `enviar_espera` y `ver_espera` en `ACCIONES_IMPLEMENTADAS`, `'no_disponible'` para `F3`/`q` y `'ninguna'` en `esperaAbierta` para `ArrowUp` | ✅ |

Controles adicionales ejecutados:
- `cd backend && go test ./...`: fallan exactamente los 4 paquetes esperados (`pos/dominio`, `pos/servicio`, `pos/adaptadores/http`, `cmd/server`); el resto de los paquetes Go pasan.
- `cd frontend && pnpm test`: `Test Files 4 failed | 23 passed (27)`, `Tests 6 failed | 960 passed (966)` (más las 2 suites que no cargan por módulo faltante).
- `cd frontend && pnpm exec eslint src/lib/espera.test.ts src/stores/ticket.svelte.test.ts src/stores/espera.svelte.test.ts src/teclado/caja.test.ts e2e/caja-espera.spec.ts`: 0 errores, 0 avisos (`exit 0`).
- `gofmt -l` en los 4 archivos Go tocados: sin diferencias.
- `python3 scripts/agentes/trazabilidad.py --tarea T-PC1-14 --estricto`: `Cubiertos: 3/3` (`RF-02`, `CP-30`, `HU-03`).
- `python3 scripts/agentes/guardarrailes.py --base 7058593c72704add4fc1e7a57bfcad4b4e1145b4 --estricto`: `18 archivos · 0 errores · 0 avisos`.

## Backend (verde — `dev-backend`, 2026-12-05)

### Archivos creados/modificados
- `backend/internal/pos/dominio/errores.go` (M): agrega `CodigoTicketVacio` (`"ticket_vacio"`) y `ErrTicketVacio` (`"No hay ítems en el ticket para enviar a espera."`).
- `backend/internal/pos/dominio/ticket.go` (M): agrega `TieneItemsActivos`, `Pausar`, `Retomar` y `CancelarVacia` sobre `EstadoVenta.Aplicar` con fechas UTC truncadas a milisegundos.
- `backend/internal/pos/servicio/servicio.go` (M): extiende `Repositorio` con `LeerPorID`, `ListarPausadas`, `ContarPausadas` y `ActualizarEstadoVenta`.
- `backend/internal/pos/servicio/espera.go` (N): implementa `PausarTicketEnCurso`, `ListarTicketsEnEspera` y `RetomarTicketEnEspera` (auto-pausa `EnCurso` con ítems activos o `CancelarVacia` sin motivo tras `Supr` dentro de la misma transacción SQLite; `ListarTicketsEnEspera` filtra solo por `dispositivo_id` y `estado = 'Pausada'`).
- `backend/internal/pos/adaptadores/sqlite/repositorio.go` (M): factoriza `escanearVenta`, `escanearItem`, `leerVenta` y `exigirUnaFila`, e implementa `LeerPorID`, `ListarPausadas` (carga batch de ítems activos `cantidad_milesimas > 0`), `ContarPausadas` y `ActualizarEstadoVenta` (`UPDATE ... WHERE id = ? AND estado = ?` verificando 1 fila).
- `backend/internal/pos/adaptadores/http/rutas.go` (M) y `backend/internal/pos/adaptadores/http/espera.go` (N): montan y atienden `GET /api/caja/espera`, `POST /api/caja/ticket/espera` y `POST /api/caja/espera/{id}/retomar` bajo `ProtegerOrigen` y `sesion.Exigir`.

### Correcciones a pruebas con errores genuinos (avisadas al orquestador)
1. `backend/internal/pos/servicio/espera_test.go:556`: `coca.RubroID` no existía en `catalogo/dominio.Producto` (`[build failed]`); se reemplazó por `e.rubroPorNombre("Almacén")`.
2. `backend/internal/pos/servicio/espera_test.go:247`: `TestEspera_PausarYRetomar_HU03` siembra en el setup un pack con `PrecioPackCentavos` mediante `e.cat.AgregarCodigo` (que audita `PRECIO_PACK_CAMBIADO`), por lo que se excluyó `PRECIO_PACK_CAMBIADO` junto a `TURNO_ABIERTO` e `ITEM_BORRADO` al verificar que `espera` no genera entradas en `log_auditoria`.
3. `backend/cmd/server/venta_test.go:848-851`: `TestRun_Espera_HU03_Y_ReinicioCP30` esperaba `log_auditoria = 2` filas, omitiendo `PIN_DUENO_CONFIGURADO` (`fijarPINPrevio`) y `PRECIO_PACK_CAMBIADO` (`sembrarNormalPorAPI` con `precioPack`); se actualizó la aserción esperada a `4` filas.

### Evidencia en verde
- `cd backend && go test -count=1 ./...`: **37** paquetes con pruebas `ok` (123 tests de nivel superior en `internal/pos/...` y `cmd/server`, incluidos los 16 casos de `T-PC1-14`).
- `cd backend && go vet ./...` + `go vet -tags e2e ./cmd/server`: **0 errores**.
- `cd backend && go tool staticcheck ./...` + `go tool staticcheck -tags e2e ./cmd/server`: **0 avisos**.
- `cd backend && CGO_ENABLED=0 go build ./...` + `gofmt -l .`: limpio.
- `python3 scripts/agentes/trazabilidad.py --tarea T-PC1-14 --estricto`: `Cubiertos: 3/3` (`RF-02`, `CP-30`, `HU-03`).
- `python3 scripts/agentes/guardarrailes.py --base 7058593c72704add4fc1e7a57bfcad4b4e1145b4 --estricto`: `26 archivos · 0 errores · 0 avisos`.

## Frontend (verde — `dev-frontend`, 2026-12-05)

### Archivos creados/modificados
- `frontend/src/lib/ticket.ts` (M): exporta `VentaJSON` y `mapearVenta` para reutilizar el mapeo de ventas sin duplicarlo en espera.
- `frontend/src/lib/espera.ts` (N): implementa `crearClienteEspera` (`listar`, `pausar`, `retomar`), `formatearHoraEspera` (UTC → `America/Argentina/Buenos_Aires` con `HH:mm` mismo día BA o `dd/MM HH:mm` otro día) y `resumenItemsEspera` (sin punto flotante, pesables en `kg` y truncado `+N más`).
- `frontend/src/stores/ticket.svelte.ts` (M): agrega `establecerVenta(v)` incrementando la secuencia `lectura`, limpiando `cargando`/entrada/errores/avisos y delegando `limpiar()` en `establecerVenta(null)`.
- `frontend/src/stores/espera.svelte.ts` (N): implementa `crearEstadoEspera` con runas Svelte 5 (`cargar`, `limpiar`, `alCambiarEstadoTurno`, `alCambiarConexion`, `abrir`, `cerrar`, `moverSeleccion`, `seleccionar`, `pausar`, `retomarSeleccionado`, `retomar`) y bloqueo de doble envío.
- `frontend/src/teclado/acciones.ts` (M): agrega `'ver_espera'` y `'enviar_espera'` a `ACCIONES_IMPLEMENTADAS`.
- `frontend/src/teclado/caja.ts` (M): suma `'enviar_espera'`, `'ver_espera'`, `'espera_anterior'` y `'espera_siguiente'` a `AccionCaja`, `esperaAbierta` en `ContextoCaja`, navegación con `↑`/`↓` (`repeat` permitido), `Enter` (`!repeat`) → `'confirmar'`, `Esc`/`Alt+V` → `'cancelar'` y letras → `'ninguna'` dentro del modal.
- `frontend/src/components/ModalEspera.svelte` (N): modal `"Tickets en espera"` enfocable (`tabindex="-1"`), lista `espera-fila` con `aria-selected`, vista previa `espera-vista-previa` con detalle completo del ticket seleccionado, estado vacío `"No hay tickets en espera."` y manejo de error/carga.
- `frontend/src/views/CajaPC.svelte` (M): integra `F3` y `Q`, indicador `"En espera: N (Q)"` (`data-testid="indicador-espera"`), `ModalEspera`, sincronización con turno/WS, limpieza de entrada/multiplicador, espera de `colaLecturas` (con `operandoEspera` + `ticket.estado.enviando` sin descartar `F3` tras ráfaga) y protección ADR 0013 en `alLeer` cuando `esperaAbierta || ayudaAbierta`.

### Evidencia en verde
- `cd frontend && pnpm test`: **27** archivos / **980** pruebas en verde (incluye `lib/espera.test.ts`, `stores/ticket.svelte.test.ts`, `stores/espera.svelte.test.ts` y `teclado/caja.test.ts`).
- `cd frontend && pnpm run lint`: `eslint .` — **0 errores, 0 avisos**.
- `cd frontend && pnpm run check`: `svelte-check --tsconfig ./tsconfig.json --fail-on-warnings` — **0 errors and 0 warnings**.
- `make test-e2e`: **70 passed (70)** en Playwright (incluidos los 4 casos de `e2e/caja-espera.spec.ts` en `24.0s` y las demás suites de caja sin regresiones).
- `python3 scripts/agentes/trazabilidad.py --tarea T-PC1-14 --estricto`: `Cubiertos: 3/3` (`RF-02`, `CP-30`, `HU-03`).
- `python3 scripts/agentes/guardarrailes.py --base 7058593c72704add4fc1e7a57bfcad4b4e1145b4 --estricto`: `34 archivos · 0 errores · 0 avisos`.

## Bitácora
| Paso | Qué | Resultado |
| :--- | :--- | :--- |
| 1 | Pruebas primero (Go dominio/servicio/http/proceso, Vitest y Playwright E2E) (`qa-pruebas`) | Rojo verificado en Go (4 paquetes) y Vitest (4 archivos / 6 casos + 2 módulos faltantes); trazabilidad `3/3`; guardarraíles `0/0` |
| 2 | Implementación backend (`dev-backend`) | Go `37` paquetes en verde (`go test -count=1 ./...`), `go vet` y `staticcheck` limpios; 3 errores genuinos en pruebas de setup corregidos y avisados |
| 3 | Implementación frontend (`dev-frontend`) | Vitest `27/27` (`980` tests), `eslint`, `svelte-check` y Playwright `70/70` (`make test-e2e`) en verde; trazabilidad `3/3`; guardarraíles `0/0` |

## Desvíos del plan
| Desvío | Motivo | ¿Visible para el Dueño? | Aprobado |
| :--- | :--- | :--- | :--- |
| Exportar `VentaJSON` y `mapearVenta` en `frontend/src/lib/ticket.ts` | Reutilizar el mapeo de ventas en `frontend/src/lib/espera.ts` sin duplicar lógica | No | — |
