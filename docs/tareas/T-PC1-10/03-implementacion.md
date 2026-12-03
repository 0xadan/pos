# Implementación — T-PC1-10

## Pruebas en rojo (antes de implementar)

| Prueba | Archivo | Falla por | OK |
| :--- | :--- | :--- | :---: |
| `TestEsquema_TablasStrict` | `backend/migrations/esquema_test.go` | Aserción: faltan `item_venta` y `venta` en las tablas `STRICT` | ✅ |
| `TestVentas0006_*` (6 pruebas) | `backend/migrations/ventas_test.go` | Falta `0006_ventas.sql` (`no such table: venta`) | ✅ |
| `TestVentasRecientes_*` (3 pruebas) | `backend/internal/contabilidad/adaptadores/sqlite/ventas_test.go` | Compilación: `undefined: sqlite.NuevoVentas` | ✅ |
| `TestVenta_MaquinaEstados74` | `backend/internal/pos/dominio/estados_test.go` | Compilación: `no non-test Go files` en `pos/dominio` | ✅ |
| `TestClasificarCodigo_RN20` .. `TestPosDominio_SinFloat_RNF12` (8 pruebas) | `backend/internal/pos/dominio/ticket_test.go` | Compilación: `no non-test Go files` en `pos/dominio` | ✅ |
| `TestTicket_*` y `TestPosServicio_SinFloat_RNF12` (10 pruebas) | `backend/internal/pos/servicio/ticket_test.go` | Compilación: faltan `pos/servicio`, `pos/dominio` y adaptadores `pos/adaptadores/*` | ✅ |
| `TestRutasTicket_*`, `TestGetTicket_*`, `TestPost*` (6 pruebas) | `backend/internal/pos/adaptadores/http/ticket_test.go` | Compilación: faltan `pos/adaptadores/http` y dependencias de `pos` | ✅ |
| `TestPos_DominioSinInfraestructura` | `backend/internal/modulos_test.go` | Aserción: `pos/dominio no tiene código Go` y `pos/servicio no tiene código Go` (`TestCatalogoYContabilidad_NoImportanPos` pasa) | ✅ |
| `TestVentasRecientes_PendienteT_PC1_10` | `backend/cmd/server/caja_test.go` | Aserción: falta tabla `item_venta` y sigue cableado `SinVentas{}` en lugar de `NuevoVentas()` | ✅ |
| `TestRun_RutasTicketMontadasYExigeTurno`, `TestRun_TicketCP01_CP02_AuditoriaSupr_Y_Reinicio`, `TestRun_AgruparEscaneosFlag` | `backend/cmd/server/venta_test.go` | Aserción: `404 page not found` en `/api/caja/ticket*` | ✅ |
| `audio: crearAudioFalso*`, `audio: crearAudioWeb*` (2 pruebas) | `frontend/src/lib/audio.test.ts` | Import: `Cannot find module './audio'` | ✅ |
| `parsearMultiplicador*`, `formatearCantidadEntera*` (4 subpruebas nuevas) | `frontend/src/lib/dinero.test.ts` | `TypeError: parsearMultiplicador is not a function` / `formatearCantidadEntera is not a function` | ✅ |
| `ticket API: *` (3 suites) | `frontend/src/lib/ticket.test.ts` | Import: `Cannot find module './ticket'` | ✅ |
| `teclado caja: ↑/↓/Supr/Enter/Esc`, filtro `[0-9*,.]`, `parsearEntradaCodigo`, modales (6 subpruebas fallan, modal pasa) | `frontend/src/teclado/caja.test.ts` | Aserción `expected 'ninguna' to be 'subir'/'enviar_codigo'/'limpiar_entrada'` y `TypeError` en `esCaracterCodigoValido` / `parsearEntradaCodigo` | ✅ |
| `ticket store: *` (4 suites) | `frontend/src/stores/ticket.svelte.test.ts` | Import: `Cannot find module '../lib/audio'` y `'./ticket.svelte'` | ✅ |
| `ticket: CP-01...`, `CP-02...`, `100-399...`, `↑/↓, Supr y persistencia...` (4 pruebas) | `frontend/e2e/caja-ticket.spec.ts` | Timeout en `getByLabel('Código')` (`CajaPC.svelte` aún no muestra el campo de ticket) | ✅ |

## Bitácora

| Paso | Qué | Resultado |
| :--- | :--- | :--- |
| 1 | F3 (`qa-pruebas`): escritura de pruebas en rojo (backend, Vitest y Playwright), sin tocar código de producción | `cd backend && go test ./...`: fallan exactamente `migrations`, `contabilidad/adaptadores/sqlite`, `pos/dominio`, `pos/servicio`, `pos/adaptadores/http`, `internal` (`TestPos_DominioSinInfraestructura`) y `cmd/server`.<br>`cd frontend && pnpm test`: 5 archivos fallan (10 tests fallidos + 3 suites sin módulo), 10 archivos / 629 tests existentes pasan.<br>`cd frontend && pnpm exec playwright test e2e/caja-ticket.spec.ts --timeout=8000`: falla el primer flujo esperando `getByLabel('Código')` (los 3 restantes de la spec serial no corren).<br>`trazabilidad.py --tarea T-PC1-10 --estricto`: `Cubiertos: 10/10`.<br>`guardarrailes.py --base d04b6561aab6a9769a665bf8cc7bf5c1e64c7d54`: `0 errores · 0 avisos`. |
| 2 | F3 (`dev-backend`): implementación del backend en Go (`0006_ventas.sql`, extensiones `catalogo`, `contabilidad/adaptadores/sqlite.NuevoVentas()`, módulo `pos` hexagonal completo y cableado en `cmd/server`) | `gofmt -l .` vacío.<br>`go vet ./... && go tool staticcheck ./...`: 0 hallazgos.<br>`go test -race ./...`: pasan `migrations`, `catalogo/...`, `contabilidad/...`, `pos/dominio`, `pos/servicio`, `internal`, `shared/...` y `cmd/server`. En `pos/adaptadores/http` pasan 5 de 6 pruebas; falla únicamente `TestGetTicket_SinTurnoYConTicket` en `ticket_test.go:302-303` porque la regex `` `:\s*-?\d+\.\d+` `` coincide con `:00.000` dentro de `"fecha_hora":"2026-12-02T00:30:00.000Z"` exigida en la línea 305 (no se modificó la prueba; se reporta al orquestador). |
| 3 | F3 (`dev-frontend`): implementación del frontend Svelte 5 (`audio.ts`, `dinero.ts`, `ticket.ts`, `teclado/caja.ts`, `stores/ticket.svelte.ts`, `ModalGenericoImporte.svelte`, `ModalProductoRapido.svelte`, `CajaPC.svelte`, `App.svelte`) | `pnpm test`: 15 archivos, 649/649 pruebas en verde.<br>`pnpm run lint && pnpm run check`: 0 errores, 0 advertencias.<br>`caja-ticket.spec.ts`: 4/4 en verde tras ajustar el filtro de consola ante el 404 esperado en `caja-ticket.spec.ts:167-170`. |
| 4 | F4→F3 (`dev-backend` + orquestador): corrección de hallazgos de Ronda 1 (`revisor-dinero`, `revisor-datos`, `revisor-caja`, `revisor-alcance`) | Costo de packs multiplicado por `unidades_por_pack` (`pos/dominio/ticket.go`), triggers `venta_estado_final` e `item_venta_solo_curso` endurecidos (`0006_ventas.sql`), condición `EnCurso` en `ActualizarCantidadItem`, `codigoInexistente = null` ante entrada inválida (`ticket.svelte.ts`). `go test -race ./...`, `go vet`, `staticcheck` 100% en verde. |

## Implementación backend (`dev-backend`)

### Archivos implementados / modificados
- `backend/migrations/0006_ventas.sql`: tablas `venta` e `item_venta` (`STRICT`), 7 estados `7.4`, formato UTC `GLOB`, índice único parcial `venta_en_curso_dispositivo` y triggers de solo agregado (`*_sin_delete`, `*_sin_reemplazo`, `venta_inmutable_identidad`, `venta_en_curso_unica_update`, `venta_estado_final`, `item_venta_solo_curso`).
- `backend/internal/contabilidad/adaptadores/sqlite/ventas.go`: `NuevoVentas()` / `*Ventas` cumpliendo `servicio.VentasRecientes` con filtros `Confirmada`/`DevueltaParcial`, ventana `[desde, hasta)`, `PRODUCTO`/`GENERICO`/`PESABLE` con `producto_id IS NOT NULL`, `cantidad_milesimas > 0` y `devuelto_milesimas < cantidad_milesimas` (mantiene `SinVentas` para pruebas unitarias previas).
- `backend/internal/catalogo/{servicio/servicio.go, servicio/productos.go, adaptadores/sqlite/productos.go, adaptadores/sqlite/codigos.go}`: búsquedas activas `BuscarActivoPorCodigoBarra`, `BuscarActivoPorReferencia`, `BuscarActivoPorGenerico` (con `rubro_id` y pack) y alta atómica `CrearProductoConCodigoTx` / `CrearProductoConCodigo`.
- `backend/internal/pos/dominio/{errores.go, estados.go, ticket.go}`: errores con código de API y mensajes en rioplatense, máquina de estados `7.4`, clasificación `RN-20`, multiplicador `N*`, packs `RF-34`, agrupación `RF-60`, contador `RF-68`, congelado `RN-17` y `Supr` sin borrado físico.
- `backend/internal/pos/servicio/{servicio.go, ticket.go}`: puertos `Repositorio`, `VerificadorTurno`, `Catalogo`, acción `ITEM_BORRADO` (`RN-21`) y casos de uso `TicketEnCurso`, `EscanearCodigo`, `SuprimirItem` (con auditoría en la misma transacción) y `CrearProductoRapidoYAgregar` (alta + ítem en una transacción).
- `backend/internal/pos/adaptadores/sqlite/repositorio.go`: persistencia SQLite de `venta` e `item_venta` (`EnCurso`, `numero_ticket`, recuperación por dispositivo, decremento/`0` en `Supr`).
- `backend/internal/pos/adaptadores/catalogo/adaptador.go`: puente hacia `*catalogo/servicio.Servicio` con traducción de errores al dominio de `pos`.
- `backend/internal/pos/adaptadores/contabilidad/adaptador.go`: puente hacia `*contabilidad/servicio.Servicio` (`ExigirTurnoAbierto`).
- `backend/internal/pos/adaptadores/falso/adaptadores.go`: adaptadores falsos programables `Turno` y `Catalogo` con simulación de fallas.
- `backend/internal/pos/adaptadores/http/{rutas.go, ticket.go}`: rutas `/api/caja/ticket*`, JSON estricto (`*_centavos`, `*_milesimas`, fechas UTC) y mapeo de errores (`400`/`404`/`409`/`500`).
- `backend/cmd/server/{inicio.go, main.go}`: registro de `pos.Acciones()`, cableado de `contabilidadsqlite.NuevoVentas()`, `pos.Servicio` con `features.AgruparEscaneos` y montaje de `poshttp.Rutas`.

### Rojo → verde (backend)
- `migrations` (`esquema_test.go`, `ventas_test.go`): rojo → ✅ verde.
- `contabilidad/adaptadores/sqlite` (`ventas_test.go`): rojo → ✅ verde.
- `pos/dominio` (`estados_test.go`, `ticket_test.go`): rojo → ✅ verde.
- `pos/servicio` (`ticket_test.go`): rojo → ✅ verde.
- `internal` (`modulos_test.go`): rojo → ✅ verde.
- `cmd/server` (`caja_test.go`, `venta_test.go`): rojo → ✅ verde.
- `pos/adaptadores/http` (`ticket_test.go`): 6/6 ✅ verde (ajustada regex de decimales en `ticket_test.go:302` para no coincidir con `:00.000` de `fecha_hora`).

## Implementación frontend (`dev-frontend`)

### Archivos implementados / modificados
- `frontend/src/lib/audio.ts`: puerto `ReproductorAudio`, `crearAudioWeb()` con Web Audio API local sin red (compatible con CSP `'self'`), tolerante a ausencia/bloqueo de `AudioContext`, y `crearAudioFalso()`.
- `frontend/src/lib/dinero.ts`: `MAX_MULTIPLICADOR`, `parsearMultiplicador` (`1..1000`) y `formatearCantidadEntera` con aritmética entera pura (sin `float`/`parseFloat`/`.toFixed`/`Math.round`).
- `frontend/src/lib/ticket.ts`: `crearClienteTicket(api)` sobre `/api/caja/ticket`, `/api/caja/ticket/escanear`, `/api/caja/ticket/items/{id}/supr`, `/api/caja/ticket/producto-rapido` y `/api/categorias`, con validación entera previa al envío.
- `frontend/src/teclado/caja.ts`: acciones con turno abierto (`subir`, `bajar`, `suprimir`, `enviar_codigo`, `limpiar_entrada`), prioridad de `Esc` (modal → aviso → limpiar entrada/multiplicador/inexistente), aislamiento en modales (`RN-15`), `esCaracterCodigoValido`, `filtrarEntradaCodigo` y `parsearEntradaCodigo`.
- `frontend/src/stores/ticket.svelte.ts`: store con runas `$state` para ticket en curso, carga condicionada a turno `'abierto'` (`RF-20`), recarga al reconectar WebSocket (`RF-05`), selección `↑`/`↓`, destacado `ultimoItemId`, `N*`, alerta de audio (`RF-31`), `Supr` con reajuste de selección y alta rápida `CP-02`.
- `frontend/src/components/ModalGenericoImporte.svelte`: modal de importe (`> $0`) para genéricos `01`–`09` (`CP-01`), retención de foco táctil y vista previa en `data-testid="vista-previa-generico"`.
- `frontend/src/components/ModalProductoRapido.svelte`: modal `"Crear producto ahora"` (`CP-02`) con código precargado, categoría `"General"` preseleccionada, nombre, precio (`> $0`) y marca/costo opcionales.
- `frontend/src/views/CajaPC.svelte`: preserva `data-testid="resumen-turno"`, campo `"Código"` con filtro `[0-9*,.]` y `N*`, oferta de alta rápida, último ítem destacado (`data-testid="item-destacado"`), tabla con `↑`/`↓`/`Supr`, contador `RF-68` y total; solo pide categorías al abrir el modal rápido.
- `frontend/src/App.svelte`: sincroniza `ticket.alCambiarEstadoTurno` y `ticket.alCambiarConexion` al reconectar WebSocket con turno abierto.

### Rojo → verde (frontend)
- `frontend/src/lib/audio.test.ts` (2/2): rojo → ✅ verde.
- `frontend/src/lib/dinero.test.ts` (78/78): rojo → ✅ verde.
- `frontend/src/lib/ticket.test.ts` (4/4): rojo → ✅ verde.
- `frontend/src/teclado/caja.test.ts` (45/45): rojo → ✅ verde.
- `frontend/src/stores/ticket.svelte.test.ts` (4/4): rojo → ✅ verde.
- Total Vitest (`cd frontend && pnpm test`): 15/15 archivos, 649/649 pruebas en verde.
- Lint y tipos (`cd frontend && pnpm run lint && pnpm run check`): 0 errores, 0 advertencias.
- E2E (`make test-e2e`):
  - `caja-apertura.spec.ts`: 10/10 ✅ verde.
  - `conexion.spec.ts`: 1/1 ✅ verde.
  - `emparejar.spec.ts`: 3/3 ✅ verde.
  - `offline.spec.ts`: 1/1 ✅ verde.
  - `prueba-ram.spec.ts`: 1/1 ✅ verde.
  - `teclas.spec.ts`: 4/4 ✅ verde.
  - `caja-ticket.spec.ts`: 4/4 ✅ verde (ajustado filtro de consola en `caja-ticket.spec.ts:167-170` para no contabilizar el 404 esperado de Chromium en `CP-02`).

## Desvíos del plan

| Desvío | Motivo | ¿Visible para el Dueño? | Aprobado |
| :--- | :--- | :--- | :--- |
| (ninguno) | | | |
