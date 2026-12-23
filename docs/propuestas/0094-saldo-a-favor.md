# Propuesta 0094 — Pagar de más deja saldo a favor

- Estado: aprobada por delegación (2026-12-23); pendiente de aplicar al maestro
- Detectada en: rediseño «POS desde cero» (L-Cobrar-efectivo, T-NUE-44)
- Secciones del documento maestro: RF-21

## Motivo
El cliente redondea al pagar su cuenta y hoy el sistema rechaza el monto.

## Cambios

### RF-21

Texto actual:

```text
pagos parciales, búsqueda de cliente (`W`) y cobro (`Alt+W`).
```

Texto propuesto:

```text
pagos parciales, búsqueda de cliente (`W`) y cobro (`Alt+W`). Si paga más de lo que debe, el resto queda a favor y se descuenta del próximo fiado; lo que ya salió en una factura no se factura de nuevo.
```
