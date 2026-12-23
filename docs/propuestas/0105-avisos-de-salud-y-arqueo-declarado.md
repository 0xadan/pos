# Propuesta 0105 — Más avisos de salud y arqueo declarado

- Estado: aprobada por delegación (2026-12-23); pendiente de aplicar al maestro
- Detectada en: lienzo «POS desde cero», láminas Z-Salud y Z-Contar (T-NUE-22 y T-NUE-24)
- Secciones del documento maestro: RF-75 y RF-20

## Motivo

Las láminas muestran filas de impresora, tope anual y facturas rechazadas, y dicen que «Declarar» deja anotado el conteo.

## Cambios

### RF-75

Texto actual:

```text
| **RF-75** | Avisos de salud en pantalla y en el Cierre Z: backup fallido, disco casi lleno, certificado ARCA por vencer, comprobantes `PendienteCAE`. | Should | PC-4 | OBJ-07 |
```

Texto propuesto:

```text
| **RF-75** | Avisos de salud en pantalla y en el Cierre Z: backup fallido, disco casi lleno, certificado ARCA por vencer, comprobantes `PendienteCAE`, facturas rechazadas por ARCA, impresora que no responde y CUIT cerca de su tope anual (RN-02). | Should | PC-4 | OBJ-07 |
```

### RF-20

Texto actual:

```text
arqueo ciego y cierre discriminado por medio y cuenta.
```

Texto propuesto (se combina con el de la propuesta 0088):

```text
arqueo ciego y cierre discriminado por medio y cuenta. Se puede declarar el efectivo contado sin cerrar el turno: queda auditado y se sigue vendiendo.
```
