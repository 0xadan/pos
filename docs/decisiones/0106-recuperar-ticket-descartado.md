# 0106: deshacer el descarte de un ticket en espera

**Estado:** aceptada (2026-12-23), backend (T-NUE-87).

## Decisión
- `POST /api/ventas/{id}/recuperar` no revive la venta: `Cancelada` es final (trigger `venta_estado_final`) y la venta es de solo agregado. Crea una venta nueva en `Pausada` con número nuevo y copia renglones activos (con sus ajustes), cliente, marca de factura y nota. El receptor y el tope no se copian: se validan al cobrar.
- Solo si la venta se descartó desde la espera (auditoría `TICKET_CANCELADO` con `en_espera`), del mismo dispositivo y turno, dentro de 10 minutos. Descartar ya exige que no haya cobro abierto ni aprobado, así que no hay plata que mover.
- El vínculo es la auditoría `TICKET_RECUPERADO` (`venta_id`, `venta_nueva_id`); no hace falta migración. Repetir el pedido devuelve el mismo ticket nuevo mientras siga en espera.
- Sin PIN: deshace una acción que tampoco lo pide.

## Consecuencias
El ticket descartado sigue contando como cancelado en los informes de control.
