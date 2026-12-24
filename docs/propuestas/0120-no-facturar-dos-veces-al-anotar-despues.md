# Propuesta 0120 — No facturar dos veces al anotar el pago después, y avisos de «Facturar»

- Estado: aprobada por delegación del Dueño (2026-12-24); pendiente de aplicar al maestro
- Requisitos: RF-20, RF-81, RN-23
- Decisión técnica: ADR 0114

## Motivo
La revisión fiscal y de pagos encontró caminos que todavía sacaban dos facturas: anotar un pago por otra cuenta, con QR o tarjeta a mano, después de que el cobro recibido ya se había facturado; y «Facturar» a mano sin mirar lo mismo que el cierre.

## Cambio en RN-23, punto 3
**Texto actual:** «En un cobro de cuenta (`Alt+W`) alcanza con que haya un cobro del mismo monto exacto en los 7 días anteriores, facturado o no: el cliente suele transferir antes de avisar.»

**Agregar a continuación:** «Además, en una venta o un cobro de cuenta, al anotar un pago por Transferencia (en cualquier cuenta), QR a mano o tarjeta a mano, si hay un cobro recibido sin venta del mismo monto, de cualquier cuenta y de los 7 días anteriores, **ya facturado o con la factura pedida**, la factura de ese pago espera: se elige ese cobro (se unen y no se factura de nuevo) o «Ninguna de estas» (se factura).»

**Texto actual:** «"Facturar" a mano un cobro que puede ser un pago ya anotado pide una confirmación.»

**Texto nuevo:** «"Facturar" a mano avisa y pide confirmación por las mismas dudas que frenan la factura automática (pago anotado, ticket sin cobrar, transferencia esperada en la caja, ventas por otro monto a esa hora, devolución parcial), y además si el cobro es anterior a la última recuperación de una copia o Mercado Pago no lo muestra. Con toda la plata devuelta no se factura.»

## Cambio en RF-20
**Agregar:** «El cierre factura solo los cobros que se mostraron antes de confirmar; los que entraron después quedan para el próximo.»
