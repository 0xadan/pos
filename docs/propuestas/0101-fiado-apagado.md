# Propuesta 0101 — Con el fiado apagado solo se bloquea fiar

- Estado: aprobada por delegación (2026-12-23); pendiente de aplicar al maestro
- Detectada en: rediseño «POS desde cero» (L-Vacio-y-fiado-apagado, T-NUE-46)
- Secciones del documento maestro: RF-21

## Motivo
Con `fiado_enabled` en `false` no se podían cargar clientes (que también sirven para facturarles) ni cobrar deudas que ya existían.

## Cambios

### RF-21

Texto actual:

```text
Cada cobro de cuenta corriente es un `PAGO` con su medio y turno (entra al arqueo si es efectivo).
```

Texto propuesto:

```text
Cada cobro de cuenta corriente es un `PAGO` con su medio y turno (entra al arqueo si es efectivo). Con el fiado apagado (`fiado_enabled`) no se puede fiar ni cargar una deuda inicial; los clientes se cargan, editan y eligen igual, y las deudas que ya existen se cobran.
```
