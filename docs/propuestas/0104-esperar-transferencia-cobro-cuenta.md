# Propuesta 0104 — Detectar la transferencia en el cobro de cuenta

- Estado: aprobada por delegación (2026-12-23); pendiente de aplicar al maestro
- Detectada en: rediseño «POS desde cero» (L-Cobrar-transferencia, T-NUE-45)
- Secciones del documento maestro: RF-21

## Motivo
La transferencia se detectaba sola en la caja, pero al cobrar una deuda había que anotarla a mano.

## Cambios

### RF-21

Texto actual:

```text
Cada cobro de cuenta corriente es un `PAGO` con su medio y turno (entra al arqueo si es efectivo).
```

Texto propuesto:

```text
Cada cobro de cuenta corriente es un `PAGO` con su medio y turno (entra al arqueo si es efectivo). Con la integración de Mercado Pago prendida, una transferencia se puede esperar: el sistema la busca como en la caja (RN-03) y el cajero la confirma; sin internet se anota en modo Manual.
```
