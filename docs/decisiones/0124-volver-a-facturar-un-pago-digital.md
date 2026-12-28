# 0124 — Volver a facturar un pago digital cuya factura se anuló entera

- Estado: aceptada (2026-12-25; propuesta 0125, aprobada por el Dueño)
- Tarea: T-NUE-127
- Requisitos: RF-38, RF-89, RN-04, RN-09, RN-16, RN-21, HU-08, CP-83
- Cambia: ADR 0056, punto 4 (solo en los pagos de una venta). Completa: ADR 0040, 0093, 0109 y 0114

## Contexto
La «C» anulada con Nota de Crédito se podía volver a hacer (ADR 0109). La factura de una transferencia, un QR o una tarjeta, no: la base admitía una sola factura no descartada por pago, y la conciliación daba el pago por resuelto.

## Decisión
1. **La misma ruta.** `POST /api/ventas/{id}/factura-de-nuevo` acepta `pago_id`. Con él sale la factura de ese pago; sin él, la «C» de siempre. Comparten PIN, auditoría (`FACTURA_C_DE_NUEVO`, con `pago_id`) y emisión por el outbox.
2. **Cuándo:** la última factura del pago (la propia o la de su cobro recibido) está `AnuladaConNC` y no hay otra vigente. Con la nota en trámite o rechazada se dice por qué no. Con devoluciones, no se rehace.
3. **Cómo sale:** por el monto del pago, con el CUIT de la cuenta donde entró la plata y el punto de venta vigente. Otro `cuit` se rechaza (RN-16). El receptor es el de la última anulada o el corregido, validado como en «Reenviar» contra el tope congelado en la venta. Se acepta `99/0/5` para pasarla a Consumidor Final bajo el tope.
4. **Una sola vigente.** El índice único `comprobante_fiscal_pago` y el trigger de alta dejan de contar `AnuladaConNC` (migración `refacturar_pago`). Todo se vuelve a evaluar dentro de la transacción: repetir devuelve la que ya salió.
5. **Nada la rehace sola.** `yaTieneComprobante` sigue contando las anuladas: un evento viejo repetido no factura.
6. **Dudas de plata ya facturada:** el puerto `RevisorPagos`, que cumple `pagos`, aplica las mismas reglas que al anotar el pago (ADR 0114). Con duda, 409 `elegir_transferencia`. Sin el puerto conectado no se factura.
7. **Conciliación:** un pago de una venta confirmada con su factura anulada y sin otra es `anulada_sin_rehacer`. Rehecha, se compara contra la nueva; la anulada no cuenta como duplicada y su nota no tapa la que le falte a la nueva. Con devoluciones queda resuelta, como antes. Los cobros de cuenta y los cobros recibidos sin venta no cambian.
8. **Quien lee «la factura del pago»** toma la vigente: devoluciones, pagos anotados e impresión de la venta. La anulada y rehecha se imprime de a una desde `Alt+T`.

## Alternativas
- Una ruta propia para los pagos: duplicaba PIN, auditoría y emisión.
- Marcar la factura vieja como reemplazada: otra columna para algo que ya dice el estado.

## Consecuencias
- Al actualizar pueden aparecer en la conciliación facturas de pagos anuladas hace tiempo: son las que nunca se rehicieron.
- La vieja y su nota siguen en los totales y en la exportación: se compensan.

## Cómo se revierte
Revertir el código. La migración queda: solo afloja un índice.
