# Implementación — T-PC1-12 Caja III: genéricos, panel lateral y pesables

## F3a — Pruebas primero: Backend + vector compartido (`qa-pruebas`)
- **Vector creado:** `testdata/dinero/pesables.json` (`ImporteLinea`, `GramosPorImporte`, `/100 g`, `HU-02`, `CP-40`, bordes y desbordes).
- **Pruebas Go escritas:** `shared/dinero/dinero_test.go`, `catalogo/servicio/productos_test.go`, `catalogo/adaptadores/sqlite/respaldo_test.go`, `contabilidad/servicio/turno_test.go`, `pos/dominio/{panel_test,ticket_test}.go`, `pos/servicio/ticket_test.go`, `pos/adaptadores/http/ticket_test.go`, `cmd/server/venta_test.go`.
- **Estado rojo verificado (`cd backend && go test ./...`):** fallan `catalogo/servicio`, `contabilidad/servicio`, `pos/dominio`, `pos/servicio`, `pos/adaptadores/http` y `cmd/server` exactamente por los tipos, métodos y rutas faltantes. `trazabilidad.py --tarea T-PC1-12` ya cubre `6/6`.

## F3b — Implementación Backend (`dev-backend`)
- **Archivos tocados:**
  - `backend/internal/catalogo/servicio/{servicio.go, productos.go}` y `backend/internal/catalogo/adaptadores/sqlite/{productos.go, codigos.go}` (`ProductoParaVenta` con `RubroNombre`/`CategoriaNombre`, `ProductoPanel`, `BuscarActivoPorPLU`, `BuscarActivoPorID`, `ListarProductosPanel`, `LeerProductosPanelPorIDs`).
  - `backend/internal/contabilidad/servicio/turno.go` (`MasUsadosDeTurno(ctx, q, turnoID)` sin importar `catalogo`).
  - `backend/internal/pos/dominio/{errores.go, panel.go, ticket.go}` (`CodigoGenericoNoCargado`, `CodigoPLUNoCargado`, `CodigoPesableSinPrecio`, `GenericoNoCargado`, `PLUNoCargado`, `ErrPesableSinPrecio`, `ArmarPanelLateral`, `AgregarPesablePorGramos`, `AgregarPesablePorImporte` preservando exacto `ImporteCentavos` en `CP-40`, `SuprimirItem` completo en `PESABLE`/`GENERICO`).
  - `backend/internal/pos/servicio/{servicio.go, ticket.go}` y `backend/internal/pos/adaptadores/{catalogo, contabilidad, falso}/` (puertos `VerificadorTurno` y `Catalogo`, `PanelLateral`, `ConsultarCodigoCaja`, `AgregarPesable`, `AgregarProductoPorID` y soporte PLU en `EscanearCodigo`).
  - `backend/internal/pos/adaptadores/http/{rutas.go, ticket.go}` (`GET /api/caja/panel`, `GET /api/caja/ticket/codigo/{codigo}`, `POST /api/caja/ticket/pesables`, `POST /api/caja/ticket/productos`, `gramos_milesimas` en `escanear`, mapeo `404`/`409`).
- **Corrección de typo en prueba (`backend/cmd/server/venta_test.go`):** en `TestRun_PanelYPesablesCP40YReinicio_RF63` (líneas 545-546 y 560-561) el total esperado omitía los `$1.000` (`100_000`) de Hielo sumado justo antes (`450_000 + 300_000 + 100_000 + 150_000 + 100_000 + 1_800_000 = 2_900_000`, y tras suprimir `1_800_000` queda `1_100_000`, no `2_800_000` / `1_000_000`). Se corrigieron esos dos literales esperados.
- **Desvíos del plan:** ninguno en producción; `ProductoTicket` incorporó `RubroNombre`, `CategoriaNombre`, `CodigoGenerico`, `PLU` y `PrecioKgCentavos` para servir también a `ConsultarCodigoCaja` sin duplicar DTOs.
- **Verificación:**
  - `cd backend && go test -count=1 ./...`: todos los paquetes en verde (`PASS_CASES=595`, `FAIL_PKGS=0`), incluidos `modulos_test.go` y `cmd/server`.
  - `cd backend && go vet ./... && go tool staticcheck ./...`: sin hallazgos.
  - `gofmt -l backend/`: vacío.

## F3c — Pruebas primero: Frontend Vitest + Playwright E2E (`qa-pruebas`)
- **Pruebas Vitest escritas/actualizadas:**
  - `frontend/src/lib/dinero.test.ts` (vectores compartidos `testdata/dinero/pesables.json`, `importeLinea`, `gramosPorImporte` incluyendo `CP-40`, `precioCada100g`, `parsearGramosEnteros`, `formatearKg`, `centavosAEntrada` y guardia sin `float`).
  - `frontend/src/lib/panel.test.ts` (nuevo: `GET /api/caja/panel`, `GET /api/caja/ticket/codigo/{codigo}`, errores `404 generico_no_cargado`/`plu_no_cargado`, `409 pesable_sin_precio`/`sin_turno`, sin reintentos).
  - `frontend/src/lib/ticket.test.ts` (`agregarPesable` con solo `gramos_milesimas` o solo `importe_centavos` `CP-40`, `agregarProducto` con `multiplicador`, enteros estrictos, sin reintentos).
  - `frontend/src/stores/panel.svelte.test.ts` (nuevo: ciclo de turno, recarga WS `RNF-03`, `seleccionarPestana` `Alt+1`..`Alt+5` y adicionales `> 5`, índices fuera de rango).
  - `frontend/src/stores/ticket.svelte.test.ts` (`clienteFalso` actualizado + `consultarCodigo`, `07`/`199` sin alta rápida, `3*101` rechazado, `agregarPesable`, `agregarProductoPanel`, `suprimirSeleccionado` borrando `PESABLE` completo).
  - `frontend/src/teclado/caja.test.ts` (`ACCIONES_IMPLEMENTADAS` con `panel_pestana_1`..`5`, `Alt+1`..`Alt+5` en Escaneo con turno `CP-46` e ignorados sin turno/modal/búsqueda/ráfaga, `esCodigoPLU`).
- **Pruebas E2E Playwright escritas/actualizadas:**
  - `frontend/e2e/caja-ticket.spec.ts` (caso `101` actualizado a `"No hay un pesable cargado con el PLU 101."` sin alta rápida + `"07"` `"No hay un genérico cargado con el código 07."`, asegurando ausencia de PLU `101` activo al iniciar).
  - `frontend/e2e/caja-pesables.spec.ts` (nuevo: `HU-02` completo, `CP-40` con reload y borde `$1 → 0 g`, `RF-60` no agrupa pesables, `HU-18` contador `4`, `Supr` completo en `1,500 kg`, genérico `02 — Pan` con `2*`, `N*` rechazado en pesable, `Más usados` `Alt+1` con `NORMAL` sin código e inactivo deshabilitado, `> 5` pestañas, `RN-15` ráfaga en `ModalPesable`, ayuda `H` con `Alt+1`..`Alt+5` habilitadas, 0 externas, y baja final de PLU `101`).
- **Estado rojo verificado (`cd frontend && pnpm test`):** `Test Files 6 failed | 17 passed (23)` (`50 failed | 849 passed (899)`): fallan exclusivamente `src/lib/panel.test.ts` y `src/stores/panel.svelte.test.ts` (módulos por crear), `src/lib/dinero.test.ts` (35 casos nuevos sin implementar), `src/lib/ticket.test.ts` (4 casos nuevos sin `agregarPesable`/`agregarProducto`), `src/stores/ticket.svelte.test.ts` (6 casos nuevos sin `consultarCodigo`/`agregarPesable`/`agregarProductoPanel`), y `src/teclado/caja.test.ts` (5 casos nuevos/actualizados por `panel_pestana_1..5`, `cambiar_pestana` y `esCodigoPLU`). ESLint sobre los 8 archivos de prueba pasó sin hallazgos (`exit 0`).

## F3d — Implementación Frontend (`dev-frontend`)
- **Archivos creados/modificados:**
  - `frontend/src/lib/dinero.ts`: `MAX_GRAMOS_PESABLE`, `importeLinea`, `gramosPorImporte`, `precioCada100g`, `parsearGramosEnteros`, `formatearKg`, `centavosAEntrada` con aritmética entera `BigInt` (sin `parseFloat`, `toFixed`, `Math.round` ni divisiones flotantes).
  - `frontend/src/lib/panel.ts` (nuevo): tipos `TipoProductoPanel`, `ProductoPanel`, `CategoriaPanel`, `PanelLateral`, `ProductoCodigoCaja`, `ClientePanel` y `crearClientePanel(api)` (`GET /api/caja/panel`, `GET /api/caja/ticket/codigo/{codigo}`).
  - `frontend/src/lib/ticket.ts`: `PedidoAgregarPesable`, `PedidoAgregarProducto` y métodos `agregarPesable` (`POST /api/caja/ticket/pesables`) y `agregarProducto` (`POST /api/caja/ticket/productos`).
  - `frontend/src/stores/panel.svelte.ts` (nuevo): `crearEstadoPanel`, `clientePanel`, `panel` con ciclo de turno, recarga WS (`RNF-03`), `seleccionarPestana` y descarte de respuestas cruzadas tras `limpiar()`.
  - `frontend/src/stores/ticket.svelte.ts`: parámetro opcional `panel?: Pick<ClientePanel, 'consultarCodigo'>` en `crearEstadoTicket` (`clientePanel` en `ticket`), métodos `consultarCodigo`, `agregarPesable`, `agregarProductoPanel` y `rechazarMultiplicadorPesable`.
  - `frontend/src/teclado/{acciones.ts, caja.ts}`: `panel_pestana_1`…`panel_pestana_5` en `ACCIONES_IMPLEMENTADAS`, `'cambiar_pestana'` en `AccionCaja`, `pestanaDeAccion`, `esCodigoPLU`, `EntradaCodigo.esPLU`.
  - `frontend/src/components/PanelGenericos.svelte` (nuevo): `data-testid="panel-lateral"`, pestañas `role="tab"` (`aria-selected`, `tabindex="-1"`), `role="tabpanel"`, botones `data-testid="boton-panel"` con `tabindex="-1"`, precios `/kg`, `/100 g` en `Fiambrería`, precio unitario en `NORMAL`, inactivos `disabled`, preparado para foto opcional (`fotosPorProducto`) y aviso corto sin `role="alert"` cuando no hay pesables cargados.
  - `frontend/src/components/ModalPesable.svelte` (nuevo): `role="dialog"`, foco inicial en `Gramos`, `Tab`/`Shift+Tab` alternan con `Importe`, `ultimoEditado` decide qué enviar (`CP-40`), `data-testid="vista-previa-pesable"`, borde `< 1 g` muestra `role="alert"` (`"Ese importe da menos de 1 gramo."`) sin cerrar, `Enter` confirma y `Esc`/`Alt+V` cancelan.
  - `frontend/src/components/ModalGenericoImporte.svelte`: prop opcional `nombre?: string | null` para mostrar `"{codigo} — {nombre}"`.
  - `frontend/src/App.svelte`: suscripción de `panel.alCambiarEstadoTurno` y `panel.alCambiarConexion` al ciclo de turno y WS.
  - `frontend/src/views/CajaPC.svelte`: layout 2 columnas con `<PanelGenericos />` en turno abierto, `pesablePendiente !== null` → `tipoModal = 'pesable'` (`RN-15`), formato `PESABLE` como `formatearKg` sin `"x"` y `${formatearPantalla(...)}/kg`, `ticket.consultarCodigo` para `01`–`09` y `100`–`399` por teclado, rechazo de `N*` en pesables del panel y foco preservado en `#campo-codigo`.
- **Desvíos / ajustes menores:**
  - En `frontend/src/stores/panel.svelte.test.ts` (línea 94) se agregó `if (r === undefined) throw new Error('cliente falso sin respuesta')` para satisfacer `strict: true` en `svelte-check` (`respuestas.shift()` infiere `| undefined`) sin alterar ningún caso de prueba.
  - Se agregó el método `rechazarMultiplicadorPesable()` en `EstadoTicket` para unificar el sonido de error y mensaje al tocar un pesable del panel lateral con `N*` activo (`ticket.svelte.ts`), y la prop opcional `fotosPorProducto?: ReadonlyMap<number, string>` en `PanelGenericos.svelte` para dejar lista la foto de `PC-5` sin alterar el contrato `toEqual` de `ProductoPanel` en `panel.test.ts`.
  - Se conectó `panel.alCambiarEstadoTurno` y `panel.alCambiarConexion` en `frontend/src/App.svelte` (junto con `ticket`) para sincronizar la carga del panel ante apertura de turno y reconexión WebSocket.
- **Verificación:**
  - `make test`: Go (`backend` completo en verde), Vitest `23/23` archivos (`907/907` pruebas en verde), `medir-ram_test.sh` en verde.
  - `make lint`: `go vet`, `staticcheck`, `go build`, `eslint .` y `svelte-check` (`0 errors and 0 warnings`).
  - `make test-e2e`: `45 passed` (`caja-apertura`, `caja-modos`, `caja-pesables`, `caja-ticket`, `conexion`, `emparejar`, `offline`, `prueba-ram`, `teclas`).

### Correcciones F4 Ronda 1 — Frontend (`dev-frontend`)
- **`PanelGenericos.svelte`:** trata `precioKgCentavos === null || precioKgCentavos <= 0` como `"Sin precio/kg"` (sin mostrar `$0/kg` ni `$0 / 100 g`); recibe `mapa` desde `CajaPC.svelte` y resuelve `<kbd>` con `teclaDe(mapa, 'panel_pestana_1')`…`teclaDe(mapa, 'panel_pestana_5')` (con fallback a `'Alt+1'` / `cat.atajo` cuando `mapa === null`).
- **`CajaPC.svelte`:** exige `precioKgCentavos !== null && precioKgCentavos > 0` antes de abrir `ModalPesable` tanto al consultar PLU como al elegir desde el panel (si no, suena `audio.error()` y muestra `"Ese pesable no tiene precio por kilo cargado."` sin abrir el modal); pasa `mapa={teclado.estado.mapa}` a `<PanelGenericos />`.
- **`ModalPesable.svelte`:** protege todas las llamadas a `importeLinea`, `gramosPorImporte`, `precioCada100g` y `formatearPantalla` mediante `precioKgValido` (`Number.isSafeInteger(precioKgCentavos) && precioKgCentavos > 0`); quita el tope `g > MAX_GRAMOS_PESABLE` en confirmación por importe para alinear con `AgregarPesablePorImporte` del backend; preserva `textoGramos`, `textoImporte`, `ultimoEditado` y `errorLocal` cuando `lectorDom` restaura el input tras una ráfaga ignorada (`esDeRafaga` + `!ev.isTrusted`).
- **`frontend/e2e/caja-pesables.spec.ts`:** agrega prueba de regresión para pesable con `precio_kg_centavos = 0` (`"Sin precio/kg"` y rechazo sin modal ni errores de consola), venta por importe `> 1.000 kg`, `<kbd>` del panel desde `/api/caja/teclado` y preservación de `ultimoEditado = 'importe'` ante ráfaga ignorada (`CP-40`).
- **Desvíos:** ninguno.
- **Verificación tras correcciones:** `make test` (Go + Vitest `23/23` archivos, `907/907` pruebas + `medir-ram_test.sh`), `make lint` (`go vet`, `staticcheck`, `go build`, `eslint .`, `svelte-check` con 0 errores y 0 advertencias) y `make test-e2e` (`46 passed`) en verde.
