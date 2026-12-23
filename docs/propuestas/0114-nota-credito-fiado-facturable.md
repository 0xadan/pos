# Propuesta 0114 — Qué vuelve a ser facturable tras una Nota de Crédito

- Estado: aprobada por delegación (2026-12-23); pendiente de aplicar al maestro
- Requisitos: RF-38, RN-04
- Decisión técnica: ADR 0109

## Motivo
Anulada la «C» de un fiado, el pago posterior no se facturaba; y la factura de un cobro de cuenta no se podía anular.

## Cambio en RF-38
**Texto actual (última oración):** «También se puede hacer sin devolución, para corregir solo la factura (total o por una parte, con motivo y PIN): no devuelve plata ni mercadería, y una devolución posterior no la repite.»

**Texto nuevo:** «También se puede hacer sin devolución, para corregir solo la factura (total o por una parte, con motivo y PIN): no devuelve plata ni mercadería, y una devolución posterior no la repite. Vale también para la factura de un cobro de cuenta corriente. Autorizada la Nota de Crédito sobre la factura de un fiado, lo anulado vuelve a ser facturable: se factura con el pago posterior (RN-04) o se vuelve a emitir la factura de la venta por ese monto, con PIN.»

## Cambio en RN-04
**Agregar al final:** «Lo que ya se facturó al cobrar no se factura de nuevo, aunque la mercadería se devuelva y la plata quede como saldo a favor. Lo anulado con Nota de Crédito sí vuelve a ser facturable (RF-38).»
