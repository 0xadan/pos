# Propuesta 0119 — La factura automática de los cobros recibidos sale al Cierre Z

- Estado: aprobada por el Dueño (2026-12-24); pendiente de aplicar al maestro
- Requisitos: RF-20, RF-81, RN-23
- Decisión técnica: ADR 0114

## Motivo
Facturar al instante sacaba dos facturas cuando esa plata era de una venta que se anotaba después.

## Cambio en RF-81
**Texto actual:** «Cada cobro que cumple RN-23 genera una Factura C a Consumidor Final por su monto.»

**Texto nuevo:** «Cada cobro que cumple RN-23 genera una Factura C a Consumidor Final por su monto **al confirmar el Cierre Z**, no al llegar. Antes de cerrar se ve cuáles se van a facturar (con el aviso del tope, RN-02) y cuáles quedan «A revisar» con su motivo.»

## Cambio en RF-20
**Agregar al final:** «Al cerrar se piden, en la misma transacción, las facturas de los cobros recibidos sin ninguna duda de duplicado (RN-23); el cierre no espera a ARCA.»

## Cambio en RN-23, punto 2
**Agregar:** «La factura automática se pide al Cierre Z y abarca los cobros sin resolver de cualquier día desde que se activó.»

## Cambio en RN-23, punto 3
**Agregar antes de «La elección no pide PIN»:** «Al cierre no se factura solo, y queda **A revisar**, un cobro que: puede ser un pago digital anotado a mano (monto igual hasta 7 días antes, o parecido el mismo día, de cualquier cuenta, en ventas o cobros de cuenta); coincide con el total o el saldo de un ticket sin cobrar; es el que la caja o la cuenta corriente están esperando; o tiene plata devuelta en Mercado Pago, o Mercado Pago no lo muestra. Lo que queda A revisar pasa al día siguiente y nunca se factura solo.»

## Cambio en RN-23, punto 4
**Texto actual:** «y los cobros de más de 5 días (RN-19).»

**Texto nuevo:** «y los cobros de más de 5 días (RN-19) sin Cierre Z que los facture.»

## Diagrama 7.4 (cobro recibido)
Sin estados nuevos. En la flecha «Recibido --> AFacturar», cambiar «automático o a mano» por «Cierre Z o a mano».
