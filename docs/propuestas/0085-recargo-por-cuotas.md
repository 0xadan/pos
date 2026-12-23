# Propuesta 0085 — El recargo por cuotas lo fija el Dueño

- Estado: aprobada por delegación (2026-12-23); pendiente de aplicar al maestro
- Detectada en: lienzo «POS desde cero», láminas K-Tarjeta-a-mano y K-Tarjeta-Point (T-NUE-15)
- Secciones del documento maestro: RF-53

## Motivo

Las láminas dicen «Recargo por 3 cuotas: 12 % · lo fija el Dueño en Configuración». Hoy el porcentaje lo manda la caja con cada cobro.

## Cambios

### RF-53 (se agrega al final del requisito)

Texto actual:

```text
adaptadores: **Manual** (PC-1; sirve para cualquier terminal) y **MP Point** por API de Orders (PC-2).
```

Texto propuesto:

```text
adaptadores: **Manual** (PC-1; sirve para cualquier terminal) y **MP Point** por API de Orders (PC-2). El recargo por cantidad de cuotas lo fija el Dueño en Configuración (tabla cuotas → recargo, con PIN y auditado) y rige para las dos; la caja ofrece las cuotas de la tabla y el backend rechaza otras o un recargo distinto. Mientras el Dueño no cargue la tabla, el recargo se indica en cada cobro.
```

## Qué no cambia

- El recargo sigue siendo un ajuste del ticket y la factura lo incluye (RN-04, RN-08). Redondeo en `shared/dinero`.
