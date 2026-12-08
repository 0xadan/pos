# Implementación — T-PC1-22

## F3 tanda 1 (dominio): pruebas en rojo
| Prueba | Motivo del fallo |
| :--- | :--- |
| `pos/dominio/informe_test.go` (`TestInforme_*`, 8) | no compila: faltan `ArmarInforme`, `DatosInforme`, `VentaInforme`, `DevolucionInforme`, `Informe` |
| `shared/dinero/formato_test.go` (`TestFormatearCSV_RF64`, `TestFormatearCantidadCSV_RF64`) | no compila: faltan `FormatearCSV`, `FormatearCantidadCSV` |

Sin stubs. La API está en el encabezado de `informe_test.go`.

## F3 tanda 1 (dominio): verde
- `pos/dominio/informe.go` (`ArmarInforme`) y `FormatearCSV` / `FormatearCantidadCSV` en `shared/dinero/formato.go`. `make test` y `make lint` en verde.
- Desvíos: ninguno. Decisiones: si las líneas de una devolución no explican todo el monto, la diferencia va a "Devoluciones sin detalle"; medios en $0 no se listan.
- Orden: días por fecha; medios por código (señas y envases al final); producto y rubro por importe descendente.
- Pendiente tanda 2: mensaje de hardware.

## F3 tanda 2 (integración): pruebas en rojo
| Prueba | Motivo del fallo |
| :--- | :--- |
| `migrations/devolucion_item_test.go` | falta `0012_devolucion_items.sql` |
| `pos/servicio/{informe,reimpresion_venta,devolucion_lineas}_test.go` | no compila: faltan `InformeVentas`, `ReimprimirVenta`, `ErrVentaNoReimprimible`, `FilaProductoInforme.Unidad`; luego falta `devolucion_item` |
| `hardware/servicio/reimpresion_consulta_test.go` | el aviso sigue diciendo "apretá P" |
| `pos/adaptadores/http/informes_test.go` | rutas 404 y `/api/ventas` ignora `desde`/`hasta` |
| `cmd/server/rn21_test.go` (`TICKET_REIMPRESO#01`) | `POST /api/ventas/{id}/reimprimir` 404 |

API en los encabezados. A cubrir además: `DatosTicket` acepta DevueltaParcial y Anulada; `Unidad` se suma al dominio.

## F3 tanda 2 (integración): verde
- Migración `0012_devolucion_items.sql`, `pos/servicio/informe.go`, `ReimprimirVenta`, líneas de devolución, `pos/adaptadores/{sqlite,http}/informe.go`, filtros de `/api/ventas` y aviso "desde Alt+T". `make test` y `make lint` en verde; falta `test-e2e` (tanda 3).
- Prueba existente tocada: `migrations/esquema_test.go` (suma `devolucion_item` a la lista de tablas).
- Decisiones: el reintegro de fiado es el monto de la devolución menos sus pagos (el AJUSTE no guarda la devolución); CSV con CRLF y `'` delante de nombres que empiezan con `= + - @`.
- Columna Medio del CSV: `Efectivo`, `Transferencia`, `QR`, `Tarjeta`, `Fiado`, `Señas y envases`.

## F3 tanda 3 (pantalla): pruebas en rojo
| Prueba | Motivo del fallo |
| :--- | :--- |
| `teclado/{caja,mapa}.test.ts` (Alt+Z) | `no_disponible`; `reportes` no implementada |
| `lib/informesApi.test.ts` | no existe `./informesApi` (ni `reimprimirVenta` ni filtro por fecha) |
| `e2e/consultar-ventas` | Alt+T sin campo "Desde" |
| `e2e/informe-ventas`, `e2e/offline` (2.º caso) | no existe el diálogo "Informe de ventas" |

Los casos de `lector.test.ts` ya pasan (modo `ignorar`). Cambio a propósito: `caja-modos` y `caja-cobro` usan `C` como tecla pendiente en vez de `Alt+Z`. Selectores en el encabezado de cada spec.

## F3 tanda 3 (pantalla): verde
- `informesApi`, `ModalInformeVentas`, `FiltroPeriodo`, filtro y reimpresión en `ModalConsultarVentas`, `Alt+Z`. Tauri: ventana en código (`create: false`) con `on_download`; wry ya apunta a Descargas sin pisar archivos; solo se aceptan URLs de 127.0.0.1. `cargo check` OK; falta probar la descarga a mano en la ventana Tauri (Mint).
- `make test`, `make lint` y `make test-e2e` (121) en verde.
- Pruebas ajustadas: `caja.test.ts` (lista de acciones) y `caja-modos` (reportes ya no dice "Próximamente").
- Decisiones: Alt+T abre con las ventas de hoy (antes, las últimas 25), tope 200; el Nº de ticket se busca dentro del período; "Ver últimas" pasa a "Quitar número".

## Correcciones de revisión
- 0012 (sin commitear): índice parcial `item_venta_ajustado`; la consulta de ítems del informe ya no hace `SCAN aj`.
- `sanitizarCeldaCSV` pasó a `shared/csvseguro.Celda`; la usan catálogo e informe (cubre espacios iniciales).
- `make test` y `make lint` en verde.
- Revisión (pantalla): con número no se manda el período; no se consulta con año < 2000; aviso del tope 200; `P` sobre la venta elegida y foco en la fila tras Reimprimir; `on_download` exige el origen de la URL de la ventana (`cargo check` OK). `make test`, `make lint` y `make test-e2e` en verde.
