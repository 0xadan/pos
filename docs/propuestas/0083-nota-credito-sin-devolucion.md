# Propuesta 0083 — Nota de Crédito de una venta sin devolución

- Estado: aprobada por delegación (2026-12-23); pendiente de aplicar al maestro
- Detectada en: rediseño «POS desde cero» (F-Nota-de-credito, C-Deshacer, T-NUE-40)
- Secciones del documento maestro: RF-38 y RN-21

## Motivo
Cuando la plata está bien pero la factura no, hoy la única forma de hacer la Nota de Crédito es registrar una devolución que no ocurrió.

## Cambios

### RF-38

Texto actual:

```text
| **RF-38** | Nota de Crédito C en 1 clic (total o parcial) asociada al comprobante del pago que se devuelve; si la venta tiene varios comprobantes, el operador elige cuál. El monto de la NC no puede superar el del comprobante asociado. | Must | PC-3 | OBJ-03 |
```

Texto propuesto:

```text
| **RF-38** | Nota de Crédito C en 1 clic (total o parcial) asociada al comprobante del pago que se devuelve; si la venta tiene varios comprobantes, el operador elige cuál. El monto de la NC no puede superar el del comprobante asociado. También se puede hacer sin devolución, para corregir solo la factura (total o por una parte, con motivo y PIN): no devuelve plata ni mercadería, y una devolución posterior no la repite. | Must | PC-3 | OBJ-03 |
```

### RN-21 (fila nueva después de «Nota de Crédito de un cobro recibido»)

Texto actual:

```text
  | Nota de Crédito de un cobro recibido | Sí | Sí |
```

Texto propuesto:

```text
  | Nota de Crédito de un cobro recibido | Sí | Sí |
  | Nota de Crédito de una venta sin devolución (RF-38, con motivo) | Sí | Sí |
```
