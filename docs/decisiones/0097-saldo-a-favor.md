# 0097 — Saldo a favor en la cuenta corriente

- Estado: aceptada (2026-12-23)
- Tarea: T-NUE-44
- Requisitos: RF-21, RF-86, RN-01, RN-04; amplía ADR 0040 y 0042, que no admitían cobrar más que la deuda

## Decisión
- El cobro de cuenta acepta un monto mayor que la deuda solo con `a_favor: true`. Sin deuda no se cobra por adelantado (`sin_deuda`).
- La pantalla no manda `a_favor` sin avisar: si el monto supera la deuda, muestra «Queda a favor $X» y pide confirmar otra vez (T-NUE-105).
- El sobrante queda como abono sin imputar (saldo negativo) y se imputa FIFO cuando nace el próximo fiado.
- **Factura.** Si el cobro se factura (digital, o efectivo con factura pedida), sale por todo lo pagado, sobrante incluido (RN-04). `cobro_cc_excedente` (solo agregado) lo anota.
- **Una sola vez.** El sobrante ya facturado se imputa al fiado nuevo como facturable: el cargo queda marcado y la «C» de esa venta se descuenta esa parte. Lo facturable de un cobro son sus imputaciones facturables (sin contar las que hizo después su sobrante ya facturado) más ese sobrante.
- Una devolución de una venta cubierta con anticipo no pide Nota de Crédito por la parte adelantada.

## Devolución de un fiado ya facturado (ADR 0109)
El ajuste que queda como saldo a favor hereda como «ya facturado» lo que el cargo devuelto tenía imputado como facturado: al cubrir un fiado nuevo no se factura de nuevo (salvo que la factura de ese cobro se haya anulado con Nota de Crédito).
