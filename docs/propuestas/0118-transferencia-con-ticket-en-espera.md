# Propuesta 0118 — Transferencia que llega mientras el ticket está en espera

- Estado: aprobada por delegación del Dueño (2026-12-24); aplicada al maestro (v3.27)
- Requisitos: RF-08, RF-80, RN-03, RN-23
- Decisión técnica: ADR 0113

## Motivo
Con tickets en espera, el cliente A transfiere mientras se atiende a B. Al retomar su ticket la caja no encontraba la transferencia (solo miraba desde 3 minutos antes de cobrar), se anotaba a mano y, con la facturación automática, salían dos Facturas C por la misma plata.

## Cambio en RN-03, viñeta «Transferencia»
**Texto actual:** «se buscan pagos aprobados de transferencia en la cuenta elegida (con su token), con monto exacto, desde `transferencia_ventana.antes_min` minutos **antes** de abrir el cobro (el cliente suele transferir apenas escucha el total) y hasta `transferencia_ventana.despues_min` minutos después.»

**Texto nuevo:** «se buscan pagos aprobados de transferencia en la cuenta elegida (con su token), con monto exacto, desde que se creó el ticket (pudo estar en espera), con un tope de `transferencia_ventana.ticket_max_horas` (12) y nunca menos de `transferencia_ventana.antes_min` minutos antes de abrir el cobro, hasta `transferencia_ventana.despues_min` minutos después. La caja también ofrece los cobros recibidos que ya trajo, con quién pagó si se sabe y si ya tienen factura. Un pago confirmado a mano se une solo únicamente si hay un solo candidato y cae entre `antes_min` antes de cobrar y `despues_min` después de anotarlo.»

## Cambio en RN-23, punto 3
**Agregar antes de «La elección no pide PIN»:** «En una venta, los cobros del mismo monto se buscan desde que se creó el ticket (con el tope de RN-03): si alguno ya se facturó o quedó frenado por un ticket en espera y no se unió solo, la factura de la venta **espera** y se elige. Cuando llega un cobro cuyo monto es el total de un ticket en espera (o del abierto en la caja) creado antes del cobro, **no se factura solo**: queda **A revisar** y la caja avisa con la hora de cada ticket que coincide (sin el nombre de quien pagó). Si ese ticket se descarta, se cobra de otra forma o se cierra la caja, sigue A revisar hasta que una persona toca «Facturar» o «No es venta».»

## Cambio en RF-80
**Agregar al final:** «Un cobro que coincide con un ticket en espera avisa a la caja («Llegaron $ 8.500: coincide con el ticket en espera de las 11:20») y queda A revisar (RN-23).»

## Cambio en RF-08
**Agregar al final:** «La búsqueda de la transferencia de un ticket que estuvo en espera llega hasta que se creó (RN-03).»

## Riesgo aceptado
Un cobro frenado puede quedar olvidado sin facturar. Cuenta en «A revisar» y en Hoy como los demás.
