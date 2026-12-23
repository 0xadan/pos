# Propuesta 0078 — Deshacer un pago marcado pagado

- Estado: aprobada por delegación (2026-12-23, el Dueño delegó la decisión); **pendiente de aplicar al maestro**
- Detectada en: lienzo «POS desde cero», N17 (T-NUE-08), hallazgo F75
- Secciones del documento maestro: RF-43, RN-21 y 7.2
- Decisiones técnicas: ADR 0091

## Motivo

Un clic equivocado en «Marcar pagado» no tiene vuelta.

## Cambios

### RF-43 (se agrega al final del texto)

```text
Un pago marcado «Pagado» por error se puede volver a pendiente (solo el Dueño; queda auditado, `PAGO_PENDIENTE_REABIERTO`). El registro pagado no se edita: se anota un pendiente nuevo que lo reemplaza, y la compra ligada vuelve a «Se debe». No mueve la caja. Si el pago era mensual, el del mes siguiente queda como está y no se anota otro al volver a pagarlo.
```

### RN-21

Sumar «volver a pendiente un pago pagado de la agenda (`PAGO_PENDIENTE_REABIERTO`)» a las acciones que quedan auditadas sin PIN.

### 7.2

En la nota de estados, donde dice «`PAGADO` y `ANULADO` son finales (revertir es crear otro pendiente)», agregar: «ese pendiente guarda cuál reemplaza y el reemplazado deja de listarse».

## Qué no cambia

No se agregan estados ni se editan registros. 7.4 no cambia.
