# 0093 — Nota de Crédito de una venta sin devolución

- Estado: aceptada (2026-12-23)
- Tarea: T-NUE-40
- Requisitos: RF-38, RN-21, RN-16; amplía ADR 0044 (donde la NC de una venta nacía solo con una devolución) y ADR 0048

## Contexto
El rediseño (F-Nota-de-credito y «Deshacer venta», tercera opción) corrige una factura cuando la plata está bien: no hay devolución de plata ni de mercadería.

## Decisión
- `POST /api/ventas/{id}/comprobantes/{cid}/nota-credito`, con PIN del Dueño, motivo, `clave_solicitud` y auditoría `NOTA_CREDITO_VENTA`.
- La NC se crea igual que en ADR 0044: `PendienteCAE` es la reserva del saldo, los triggers cuidan el tope, lleva el CUIT, punto de venta y receptor de la factura, sale por el outbox y la factura cambia de estado solo con su CAE. Mismos bloqueos (factura rechazada o en trámite, NC rechazada o pendiente).
- `nota_credito_venta` (solo agregado) guarda venta, factura, NC, monto, motivo y la clave, única. Repetir el mismo envío devuelve la primera NC; la clave con otros datos da 409.
- No mueve plata, stock ni cuenta corriente, y no cambia el estado de la venta. No necesita turno.
- **Devolución posterior.** Lo ya descontado sin devolución no vuelve a pedir NC: si lo que se devuelve de una factura supera su saldo pero no el saldo más lo descontado, la NC sale por el saldo (o ninguna si es cero). La plata se devuelve entera.
- **Conciliación.** Un medio con una NC sin devolución en la venta cuenta como devolución «con nota de crédito».

## Límites
- Una factura de un cobro recibido vinculado a la venta se puede corregir por esta ruta; la de un cobro sin venta sigue por ADR 0048.
- No hay forma de deshacer una NC emitida (es un comprobante fiscal).
