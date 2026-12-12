# 0048 — Nota de Crédito de un cobro recibido

- Estado: aceptada (2026-12-12)
- Tarea: T-PC3-11
- Requisitos: RF-81, RF-38, RN-23, RN-21, RN-16; CP-49; ADR 0044 (NC por devolución), ADR 0035 (vínculo), ADR 0047 (facturación de cobros)

## Contexto
Una factura de cobro recibido (ADR 0047) puede estar mal: envío entre cuentas propias (ENVIO_MP), cobro que no era venta, o monto a corregir. Hace falta anularla o reducirla desde la pantalla de cobros, sin pasar por una devolución de venta. ADR 0044 ya define la NC por devolución con reserva de saldo por inserción, tope Σ NC ≤ monto, `CbtesAsoc` obligatorio y mismo CUIT, PV y receptor. Hay que aplicar esas reglas a la factura de un cobro (`cobro_recibido_id`) sin venta, y decidir qué pasa cuando el cobro está vinculado a una venta.

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. NC de cobro con su propia reserva y su propio camino | Una sola regla de saldo por factura (ADR 0044), sin cruce entre caminos | Hay que cubrir la NC por devolución de un cobro vinculado (P1) |
| B. Dos reservas (cobro y venta) con comparación cruzada | Ninguna | Dos caminos pueden pasarse el saldo; el cruce es difícil de probar; se descarta (P2 de la revisión) |
| C. NC automática al devolver una venta con cobro vinculado | Menos clics | Cambia ADR 0044 (límite aceptado: NC automática fuera de alcance) |

## Decisión
**Opción A.**
- **Quién la emite.** La NC de un cobro recibido se pide desde la pantalla de cobros (`POST /api/fiscal/cobros-recibidos/{id}/nota-credito`, `{monto_centavos?, pin}`). Requiere PIN del Dueño y audita `NOTA_CREDITO_COBRO` (RN-21). Sin PIN, la NC no se crea.
- **Qué factura.** Solo comprobantes tipo 11 con `cobro_recibido_id` (no `venta_id`). Si la factura es de la venta (la que lleva `pago_id`, ADR 0035), la NC sale **solo por la devolución** (ADR 0044): la pantalla lo bloquea con el mensaje «La factura es de la venta de ese cobro: la nota de crédito sale por la devolución» (`nc_por_devolucion`).
- **Vinculados (P1, ronda 1).** Un cobro `AFacturar` vinculado después a una venta conserva su factura con `cobro_recibido_id` (ADR 0047). Si esa venta se devuelve, `LeerNC` la encuentra por el `pago_id` de la venta, y la NC de devolución (ADR 0044) sale con `cobro_recibido_id` copiado. Antes de la corrección, la devolución no veía esa factura y se devolvía la plata sin anular la Factura C. Hay prueba de integración cobro facturado → vínculo → devolución (`nota_credito_cobro_devolucion_test.go`).
- **Monto.** `monto_centavos` ausente o `0` = total (el saldo que queda). Si viene, debe ser `> 0` y `≤ saldo`. La pantalla pide solo el total; la NC parcial queda **solo por API** (decisión de alcance: sin botón de NC parcial; anotado como pendiente de pantalla, F5).
- **Saldo (reserva por inserción).** La NC se inserta en la transacción de la devolución o del pedido, con `cbte_asociado_id` = la factura. El tope de la base (trigger `comprobante_fiscal_nc_alta`, recreado en `0031` para aceptar `cobro_recibido_id` con el mismo tope por `cbte_asociado_id`) impide Σ NC > monto de la factura. `InsertarNC` copia `cobro_recibido_id`. Una NC `RechazadaARCA` libera su saldo, no se descarta (ADR 0045).
- **Bloqueos (ADR 0044).** No se hace NC con factura en trámite (`PendienteCAE`) ni rechazada, ni con otra NC pendiente. Una factura `Descartado` no admite NC.
- **Estado de la factura.** La factura cambia de estado solo con el CAE de la NC, en la misma transacción (`AplicarNC`): `FacturadaCAE → ConNCParcial | AnuladaConNC` por el trigger 0025. La NC se emite por el worker fiscal (ADR 0039, cola por CUIT + PV). Nunca se llama a ARCA dentro de la transacción.
- **CbtesAsoc.** Obligatorio y con el mismo CUIT, PV y receptor que la factura (ADR 0044). Como el receptor de un cobro es siempre Consumidor Final 99/0/5 (ADR 0047), la NC lleva el mismo.
- **Cobro.** El estado del cobro no cambia con la NC: `AFacturar` es final (ADR 0047) y lo que cambia es el comprobante (`ConNCParcial` o `AnuladaConNC`). Nunca se vuelve a facturar el mismo cobro desde la pantalla (`yaTieneComprobante`).
- **Pantalla.** Muestra el monto y el número de la factura en el modal de PIN (C2 de la revisión, ya corregido). Si la NC falla por otro motivo que el PIN, el modal se cierra y el error queda en un aviso fijo (`sticky`) arriba de la tabla, visible aunque la lista esté desplazada (C3).

## Consecuencias
- Una sola regla de saldo para venta y cobro (ADR 0044). No hay reserva cruzada.
- Sin atajos nuevos. Botón «Nota de crédito» por fila con PIN (ADR 0028).
- Sin dependencias nuevas. Sin puertos nuevos (ARCA ya existe).
- Cambios en `CLAUDE.md`: una línea en «Facturación de cobros recibidos» que cita ADR 0047 y 0048.
- Límites conocidos: NC parcial sin pantalla (solo API); el trigger de NC de la base queda con dos caminos de alta (venta y cobro) que deben seguir probados juntos (`TestNCCobroRecibido`, `TestMigracion0031`).

## Cómo se revierte
- Código: revertir el commit de la tarea. Las NC ya emitidas son registro (RN-19): no se borran; se anulan con otra NC si hace falta.
- Base: el trigger de NC se recrea con una migración hacia adelante. No se edita `0031` (checksum).
- Datos: ninguno.
