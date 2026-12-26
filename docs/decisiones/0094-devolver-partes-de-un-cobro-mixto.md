# 0094 — Salir de un cobro mixto devolviendo lo ya cobrado

- Estado: aceptada (2026-12-23, el Dueño delegó: «gana el lienzo»). Cambia el ADR 0035: una venta con una parte cobrada ya se puede volver a editar, devolviendo antes esa parte.
- Tarea: T-NUE-17
- Requisitos: RF-06, RF-33, RN-12, RN-21

## Contexto
Antes de confirmar la venta solo tienen plata cobrada los intentos integrados aprobados (QR, Point, transferencia). El efectivo, el fiado y los medios a mano se registran recién al cerrar: no hay movimientos de caja ni `PAGO` que revertir. La venta todavía no tiene comprobantes, pero la plata de una transferencia sí puede tenerlo: Mercado Pago la informa también como cobro recibido y puede haber salido su Factura C (RN-23) antes de que la venta la tomara (corregido el 2026-12-23: este ADR decía que nunca había comprobante).

## Opciones
| Opción | A favor | En contra |
| :--- | :--- | :--- |
| A. Confirmar la venta y anularla con una devolución | Reusa RF-33 | Crea venta, pagos y facturas de algo que no se vendió |
| B. Registro propio de devolución por intento, sin confirmar la venta | No inventa pagos ni facturas; no toca las máquinas de estados | Tabla nueva |

## Decisión
Opción **B**.

- Tabla `devolucion_tramo` (migración 0079), de solo agregado: `PENDIENTE → DEVUELTA | A_MANO`, `A_MANO → HECHA_A_MANO`. `UNIQUE(intento_id)`: un cobro se devuelve una vez.
- El intento sigue `Aprobado` (su ID externo sigue usado, RN-12: no se factura solo ni cierra otra venta), pero deja de contar para la venta.
- En una transacción: filas, venta `EsperandoPago → EnCurso` (transición que ya existe), se anula la línea de recargo por cuotas de cada Point devuelto y se audita `PARTES_COBRO_DEVUELTAS` con PIN del Dueño.
- Después, fuera de la transacción: QR y Point se devuelven con `POST /v1/orders/{id}/refund` (total) y `X-Idempotency-Key` propia derivada del intento. Siempre se consulta la orden antes de pedirla. Sin respuesta queda `PENDIENTE`, sin reintento automático; si Mercado Pago la rechaza, `A_MANO`. La transferencia (sin orden) nace `A_MANO`.
- `PENDIENTE` no se puede marcar como hecha a mano: la devolución por API podría estar en curso y el cliente cobraría dos veces.

## Correcciones del 2026-12-23 (revisión, T-NUE-96)
- **Con factura no se sale.** Si la plata de una parte tiene una factura sin anular ni descartar (como cobro recibido), la salida se rechaza con `parte_facturada` sin cambiar nada: primero la Nota de Crédito (ADR 0048). La NC no se reserva en la misma transacción porque la de un cobro pide su propio PIN y motivo. Un pedido de factura en cola no emite nada: el worker omite la plata que ya cerró un intento o un cobro de cuenta.
- **Un solo pedido a la vez.** Candado por intento; si al grabar la fila ya no está `PENDIENTE`, se responde lo que dice la base.
- **Nunca `A_MANO` a ciegas.** Un error al consultar (también 400 o 404) deja `PENDIENTE`. Ante un rechazo del `refund` se consulta otra vez y pasa a `A_MANO` solo si sigue sin devolver. Un 202 de Point sin `refunded` queda `PENDIENTE`. Comparte la espera ante 429 y el candado por cuenta (ADR 0031) y no exige caja ni terminal.
- **Salida de una `PENDIENTE` trabada** (token revocado, cuenta desconectada): `POST /api/caja/devoluciones-tramo/{id}/no-salio` con PIN del Dueño, auditado (`PARTE_COBRO_DEVOLUCION_NO_SALIO`). Antes consulta si se puede; si figura devuelta queda `DEVUELTA`.

## Consecuencias
- El ticket queda libre aunque la plata todavía no haya vuelto: la caja avisa lo que falta (`GET /api/caja/devoluciones-tramo`).
- **[Persona]** El `refund` de órdenes QR y Point no está probado contra Mercado Pago real (ver ADR 0034): probarlo una vez con plata chica.

## Cómo se revierte
Sacar las rutas; la tabla queda como registro.
