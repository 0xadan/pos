# 0097 — Saldo a favor en la cuenta corriente

- Estado: aceptada (2026-12-23)
- Tarea: T-NUE-44
- Requisitos: RF-21, RF-86, RN-01, RN-04; amplía ADR 0040 y 0042, que no admitían cobrar más que la deuda

## Decisión
- El cobro de cuenta acepta un monto mayor que la deuda solo con `a_favor: true`. Sin deuda no se cobra por adelantado (`sin_deuda`).
- El sobrante queda como abono sin imputar (saldo negativo) y se imputa FIFO cuando nace el próximo fiado.
- **Factura.** Si el cobro se factura (digital, o efectivo con factura pedida), sale por todo lo pagado, sobrante incluido (RN-04). `cobro_cc_excedente` (solo agregado) lo anota.
- **Una sola vez.** El sobrante ya facturado se imputa al fiado nuevo como facturable: el cargo queda marcado y la «C» de esa venta se descuenta esa parte. Lo facturable de un cobro son sus imputaciones facturables (sin contar las que hizo después su sobrante ya facturado) más ese sobrante.
- Una devolución de una venta cubierta con anticipo no pide Nota de Crédito por la parte adelantada.

## Límite conocido
Al devolver una venta fiada cuya plata ya se había facturado al cobrarla, el ajuste queda como saldo a favor sin marca de facturado (igual que antes de esta decisión): si cubre un fiado nuevo vendido con «C», se factura de nuevo. La factura del cobro se corrige a mano.
