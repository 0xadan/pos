# Propuesta 0092 — «Hacer factura por este pago» en efectivo

- Estado: aprobada por delegación (2026-12-23); pendiente de aplicar al maestro
- Detectada en: rediseño «POS desde cero» (L-Cobrar-efectivo, T-NUE-42)
- Secciones del documento maestro: RF-21

## Motivo
El cliente que paga su cuenta en efectivo puede pedir factura.

## Cambios

### RF-21

Texto actual (final del requisito):

```text
Cada cobro de cuenta corriente es un `PAGO` con su medio y turno (entra al arqueo si es efectivo).
```

Texto propuesto:

```text
Cada cobro de cuenta corriente es un `PAGO` con su medio y turno (entra al arqueo si es efectivo). En efectivo se puede pedir «Hacer factura por este pago»: se factura lo que el pago cubre de compras sin facturar, igual que un cobro digital.
```
