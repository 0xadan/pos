# Estado — Corrección C1 de PC-3 (`CAJERO-PC-3.md`, tabla en `AUDITORIA-PC-3.md`)

| Campo | Valor |
| :--- | :--- |
| Fase actual | cerrada |
| Próximo paso | Ninguno. Mergeada a `main`. Sigue: C2 (`corregir/pc-3-2`) |
| Rama | `corregir/pc-3-1` |
| Commit base | `316b6e5` |
| Riesgo | medio (cobro con fiado y marca `C`; sin cambio de datos ni de estados) |
| Requisitos | RN-04, CP-07, ADR 0040 (`C` factura efectivo y fiado) |
| Tarea de origen | T-PC3-04 (marca `C`) |

## Qué era y por qué pasaba
`PUT /api/caja/ticket/factura` devolvía la venta con `cliente_id` puesto y `cliente: null`, porque `AlternarFactura` (`backend/internal/pos/servicio/factura_manual.go`) no llamaba a `hidratarCliente` como sí lo hacen las demás operaciones del ticket. La caja reemplaza el ticket con esa respuesta: el panel «Cliente: …» desaparecía y el cobro con Fiado decía «Sin cliente asignado». Al abrir el cobro con la `C` marcada, la caja repite el `PUT` y volvía a perderlo.

## Arreglo
Tres líneas: `hidratarCliente` dentro de la transacción de `AlternarFactura`, antes de devolver la venta (solo lectura). No cambia cobro, fiado, facturación ni outbox. Revisé las demás respuestas de ticket del servicio: todas ya hidratan el cliente.

## Pruebas
- Go: `TestHTTP_AlternarFactura_ConservaCliente` (`backend/internal/pos/adaptadores/http/factura_test.go`), con `facturar` true y false: cliente_id, id, nombre y saldo. Rojo antes del arreglo (`"cliente":null`), verde después.
- e2e: «facturación: C1 de PC-3 — marcar la factura con cliente asignado conserva el cliente y permite cobrar con Fiado» (`frontend/e2e/facturacion.spec.ts`). Sin el arreglo: 4 passed, 1 failed (el panel del cliente no se ve). Con el arreglo: `make test-e2e SPEC="e2e/facturacion.spec.ts"` 5/5.
- `make lint` ok; `make test` ok (Go sin FAIL, Vitest 1978/1978). La suite e2e entera se corre una vez en el paso 6 del cierre de PC-3, después de las 4 correcciones.

## Revisión (ronda 1)
- `revisor-alcance`: 0 bloqueantes, 0 importantes. Menores: faltaba el CHANGELOG (hecho); nombre del test sin la ruta (sin cambio).
- `revisor-pagos`: 0 bloqueantes, 0 importantes. Menor: si `ObtenerCliente` falla se revierte la marca, igual que el resto del ticket (sin cambio).

## Cierre
- Veredicto del Dueño delegado (cierre): **APROBADO**. Comprobó por su cuenta que `TestHTTP_AlternarFactura_ConservaCliente` pasa. Sin dudas de negocio.

## Bitácora
| Fecha | Agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-12 | autónomo | reproducir | Prueba Go en rojo (`cliente: null`). |
| 2026-12-12 | autónomo / qa-pruebas | arreglar | Arreglo de 3 líneas; e2e nuevo rojo sin arreglo, verde con él. |
| 2026-12-12 | revisores | revisar | alcance y pagos sin bloqueantes ni importantes. |
| 2026-12-12 | Dueño delegado | cierre | APROBADO. Commit y merge `--no-ff` a `main`. |
