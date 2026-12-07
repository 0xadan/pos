# Implementación — T-PC1-19

## Pruebas en rojo (antes de implementar)
| Prueba | Falla por | OK |
| :--- | :--- | :---: |
| `TestAjuste_PorcentajeImporteYSenas` | `undefined`: `PedidoAjuste`, `AjusteRecargo`, `AjusteDescuento`, `ModoImporte`, `ModoPorcentaje`, `PedidoSenaEnvase`, `AgregarAjuste`, `AgregarSenaOEnvase` | ✅ |
| `TestTicket_SuprCascadaAjustes` | `undefined: dominio.PedidoAjuste` / `AgregarAjuste` (y cascada `Supr` pendiente en `SuprimirItem`) | ✅ |
| `TestDevolucion_ProrrateoYLimites` | `undefined`: `ProrratearItemsVenta`, `PedidoDevolucion`, `ValidarDevolucion` (compilación en paquete `dominio_test`) | ✅ |
| `TestMigracion0009_Devoluciones` | `no such file`: falta `0009_devoluciones.sql` y tabla `devolucion` | ✅ |
| `TestAjustesYSenas_Servicio` | `[build failed]`: faltan `AccionDescuentoManual`, `AccionRecargoManual`, `AgregarAjuste`, `AgregarAjustePedido`, `AgregarSenaOEnvase` | ✅ |
| `TestDevolucion_EfectivoFiadoYTurno` / `SenaEnvaseSinTicket` | `[build failed]`: faltan `AccionDevolucionRegistrada`, `Devolucion`, `RegistrarDevolucion`, `DevolverSenaEnvaseSinTicket` | ✅ |
| `TestCajon_AbrirSinVenta_PIN` | `[build failed]`: falta `AbrirCajonSinVenta` en `pos/servicio` | ✅ |
| `TestSQLite_DevolucionesYContabilidad` | `[build failed]`: faltan métodos de devolución en `pos/sqlite` y `contabilidad/sqlite` | ✅ |
| `TestHTTP_AjustesDevolucionesCajon` | `404 page not found` en rutas nuevas (`ajustes`, `senas-envases`, `cajon/abrir`, `ventas`, `devoluciones`) | ✅ |
| `TestRN21_TablaCompletaPC1_19` | `404 page not found` en `RECARGO_MANUAL`, `DESCUENTO_MANUAL`, `DEVOLUCION_REGISTRADA`, `CAJON_ABIERTO`; sin fila en `log_auditoria` | ✅ |
| `teclado: E/D/G/Alt+T, H y RN-15` | Vitest rojo: `recargo`, `descuento`, `abrir_cajon`, `consultar_ventas` faltan en `ACCIONES_IMPLEMENTADAS` y `accionCaja` devuelve `no_disponible`/`ninguna` | ✅ |
| `e2e: ajustes, devoluciones, G y señas` | Escrito `frontend/e2e/ajustes-devoluciones.spec.ts` (sin ejecutar E2E; faltan modales/botones en `CajaPC.svelte`) | ✅ |

## Bitácora
| Paso | Qué | Resultado |
| :--- | :--- | :--- |
| Tanda 1 (rojo) | `cd backend && go test ./internal/pos/dominio/...` | `[build failed]` (`undefined: dominio.PedidoAjuste`, …) |
| Tanda 1 (impl) | Implementados `ajustes.go`, `devolucion.go`, `SuprimirItem` en `ticket.go`, `PINRequerido` en `errores.go`; `go build ./internal/pos/dominio` | Compila limpio; `go test` bloqueado por 2 errores de tipo en `ajustes_test.go:463` y `ticket_test.go:1526` |
| Tanda 1 (verde) | Corregidos 2 casts en `ajustes_test.go:463` y `ticket_test.go:1526`; corridos `go test -v ./internal/pos/dominio/...` y `make test` | `pos/backend/internal/pos/dominio` ok (`0.020s`); `make test` en verde (Go + 34 archivos / 1171 tests Vitest + `medir-ram_test.sh`) |
| Tanda 2 (rojo) | `cd backend && go test ./migrations/... ./internal/pos/... ./internal/contabilidad/... ./cmd/server/...` | En rojo esperado: 3 `[build failed]` (`pos/servicio`, `pos/sqlite`, `contabilidad/sqlite`) y 3 `FAIL` (`migrations`, `pos/http`, `cmd/server`) |
| Tanda 2 (impl) | Implementados `0009_devoluciones.sql`, `contabilidad`, `pos/servicio` (`ajustes.go`, `devolucion.go`, `cajon.go`, `servicio.go`, `ticket.go`, `eventos.go`), `pos/adaptadores/{sqlite,contabilidad,falso,http}`, `hardware/servicio/manejadores.go` | Verde en `contabilidad/...`, `hardware/...`, `pos/adaptadores/http`, `cmd/server` y `TestMigracion0009_Devoluciones`; quedaron 3 bugs en `*_test.go` + conteo `PIN_RECHAZADO` |
| Tanda 2 (verde) | Corregidos `devolucion_test.go` (`ObtenerCliente`), `sqlite/devoluciones_test.go` (`caja_turno`), `esquema_test.go` (`devolucion`), `ajustes_test.go` y `cajon_test.go` (`PIN_RECHAZADO=2`); corridos `make test`, `go vet ./...`, `go tool staticcheck ./...` | Todo en verde: Go (`migrations`, `pos/...`, `contabilidad/...`, `cmd/server`), 34 archivos / 1171 tests Vitest, `medir-ram_test.sh`, `go vet` y `staticcheck` limpios |
| Tanda 3 (rojo) | Actualizados `caja.test.ts`, `mapa.test.ts`, `lector.test.ts` y creado `ajustes-devoluciones.spec.ts`; corrido `cd frontend && pnpm test` y `eslint` | Vitest en rojo esperado (`2 failed`: 14 en `caja.test.ts`, 1 en `mapa.test.ts`; 1180 passed); `eslint` limpio |
| Tanda 3 (impl/verde) | Habilitados `E`/`D`/`G`/`Alt+T` en `teclado/{acciones,caja}.ts`, clientes HTTP en `lib/{ticket,devolucionesApi}.ts`, parseos enteros en `lib/dinero.ts`, acciones en `stores/ticket.svelte.ts`, 4 modales (`ModalAjuste`, `ModalAbrirCajon`, `ModalConsultarVentas`, `ModalSenaEnvase`), integración en `CajaPC.svelte` (incl. espera de `cargando` en `retomarTicket`) y corrección de bugs reales en specs/tests heredados (`caja.test.ts`, `mapa.test.ts`, `ajustes-devoluciones.spec.ts`, `caja-cobro.spec.ts`, `caja-modos.spec.ts`) | `make lint` (`go vet`, `staticcheck`, `go build`, `eslint`, `svelte-check` 0/0), `make test` (Go + 34 archivos / 1195 Vitest + `medir-ram_test.sh`) y `make test-e2e` (101/101 Playwright, incl. 6/6 en `ajustes-devoluciones.spec.ts`) en verde |

## Desvíos del plan
| Desvío | Motivo | ¿Visible para el Dueño? | Aprobado |
| :--- | :--- | :--- | :--- |
| Correcciones puntuales en `caja.test.ts`, `mapa.test.ts`, `ajustes-devoluciones.spec.ts`, `caja-cobro.spec.ts` y `caja-modos.spec.ts` + espera de `espera.estado.cargando` en `CajaPC.retomarTicket` | Aserciones heredadas contradictorias con T-PC1-19 (`G`/`E` ya implementados, `etiquetas` en PC-1), colisión de EAN/nombre/turno en `ajustes-devoluciones.spec.ts` (y `$5.250` real por 10% sobre neto `$2.500`), y race al pulsar `Q` + `Enter` | No | Pendiente |
