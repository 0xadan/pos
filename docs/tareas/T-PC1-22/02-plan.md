# Plan — T-PC1-22 Consultar ventas e informe básico
Estado: **aprobado** (2026-12-07)

## Archivos
| Archivo (bajo backend/internal salvo aviso) | Para qué |
| :--- | :--- |
| `backend/migrations/0012_devolucion_items.sql` (nuevo) | `devolucion_item(id, devolucion_id, item_venta_id, cantidad_milesimas>0, monto_centavos, created_at)`, UNIQUE(devolucion,item), índice, triggers sin UPDATE/DELETE/REPLACE; monto admite negativos |
| `shared/dinero/formato.go` | `FormatearCSV`, `FormatearCantidadCSV` |
| `pos/dominio/informe.go` (nuevo) | `ArmarInforme` puro, usa `ProrratearItemsVenta` (RN-08) |
| `pos/servicio/informe.go` (nuevo) | Período: días locales a rango UTC, lectura con `EnLectura` |
| `pos/servicio/reimpresion.go` | `ReimprimirVenta(id)` con `desde_consulta` |
| `pos/servicio/{devolucion,servicio,eventos}.go` | Líneas en la misma transacción (suma = monto), puertos, payload |
| `pos/adaptadores/sqlite/{informe,devoluciones}.go` | Consultas en lote, insertar líneas, listar por fecha |
| `pos/adaptadores/http/{informe,rutas,devoluciones}.go` | API y CSV (`;`, BOM) |
| `hardware/servicio/manejadores.go` | Aviso "…desde Alt+T" |
| `frontend/src/lib/{informesApi,devolucionesApi}.ts` | Llamadas |
| `frontend/src/components/{FiltroPeriodo,ModalInformeVentas,ModalConsultarVentas}.svelte` | Pantallas |
| `frontend/src/teclado/{acciones,caja,mapa.test}.ts`, vista de caja | `Alt+Z` habilitada |
| `frontend/src-tauri/src/main.rs`, `tauri.conf.json` | Ventana en código con `on_download` a Descargas |
| ADR 0023, propuestas 0014 (RN-13) y 0015 (7.2), `CHANGELOG.md` | Documentación |

## Diseño
- Cuentan ventas Confirmada, DevueltaParcial y Anulada por `fecha_hora`; devoluciones de venta por su fecha. Rango `[desde 00:00, hasta+1 00:00)` Buenos Aires.
- Día: Tickets, Ventas, Devoluciones, Neto. Producto/Rubro: valor prorrateado menos devuelto; rubro de `item_venta`; "Sin rubro".
- Medio: pagos APROBADO menos reintegros (devolución de fiado resta de Fiado) y renglón "Señas y envases" negativo. Total = Neto.
- Devoluciones previas a 0012: no se rellenan; renglón "Devoluciones sin detalle" en Producto y Rubro.
- Reimpresión: `TicketImpresionPedida` (reimpresion, desde_consulta, vence ahora+120 s); manejador idempotente; auditoría `TICKET_REIMPRESO` sin PIN. 409 si la venta no fue confirmada.
- API: `GET /api/ventas?desde&hasta&numero_ticket&limite`; `POST /api/ventas/{id}/reimprimir` (202/404/409); `GET /api/informes/ventas?desde&hasta`; `GET /api/informes/ventas.csv?vista=dia|medio|producto|rubro`. 400 si el período es inválido o > 366 días.
- Modales en modo Modal (lector ignorado). `Alt+Z`: `←/→` cambia pestaña, botón "Descargar CSV".
- Sin dependencias nuevas.

## Pruebas (cada una cita sus IDs)
| T | Archivo | Qué prueba | IDs |
| :-- | :-- | :-- | :-- |
| 1 | `pos/dominio/informe_test.go` | 4 vistas con mismo Neto, estados, borde de día, mixto/fiado, prorrateo, pesables, sin detalle, seña/envase | RF-64, CP-42, RN-08, RF-35, HU-19 |
| 1 | `shared/dinero/formato_test.go` | Formato CSV | RF-64 |
| 2 | `backend/migrations/devolucion_item_test.go` | 0012 sobre base con datos, solo agregado | RF-64 |
| 2 | sqlite y `servicio/devolucion_test.go` | Líneas suman el monto, atómico | RF-64, RN-08 |
| 2 | `servicio/informe_test.go` | 59 ventas y una devolución, sin turno | CP-42 |
| 2 | `servicio/{reimpresion,ticket_impreso}_test.go` | Venta vieja, 120 s, auditoría, REIMPRESIÓN, aviso, golden | RF-47, RN-13, RN-21 |
| 2 | `http/informes_test.go`, `cmd/server/rn21_test.go` | Filtros, códigos, CSV = JSON | CP-42, RF-47, RN-21 |
| 3 | Vitest `teclado/*.test.ts`, `lib/informesApi.test.ts` | `Alt+Z`, modales, lector, URLs | RN-15, RF-64 |
| 3 | Playwright `consultar-ventas`, `informe-ventas`, `offline` | Flujos, CSV = pantalla, offline | CP-42, RF-47, RF-35 |

## Tandas
1. Dominio. 2. Integración (migración, sqlite, servicios, HTTP, aviso). 3. Pantalla y Tauri.

## Verificación y prueba manual
`make test`, `make lint`, `make test-e2e`. Manual: ventas mixta/fiada/con descuento, seña, devolución; comparar las 4 pestañas; abrir los CSV; reimprimir un ticket viejo (con y sin impresora); probar sin internet; pasar el lector con los modales abiertos.

## Revisores
alcance, verificador, dinero, datos, caja, seguridad.

## Riesgos
HDD con períodos largos; si `on_download` no dispara en WebKitGTK, plan B: el backend guarda en `<POS_DIR_DATOS>/exportaciones` (volver a preguntar).

## Fuera de alcance
NC/factura/wa.me, RF-48, RF-76, resumen diario, ganancia y margen, medios digitales.
