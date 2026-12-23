# Propuesta 0077 — Pagos de la agenda que se repiten todos los meses

- Estado: aprobada por delegación (2026-12-23, el Dueño delegó la decisión); **pendiente de aplicar al maestro**
- Detectada en: lienzo «POS desde cero», N9 (T-NUE-07)
- Secciones del documento maestro: RF-43

## Motivo

Alquiler, luz, contador e internet son los mismos todos los meses y hoy hay que anotarlos a mano.

## Cambio

### RF-43 (se agrega al final del texto)

```text
Un pago anotado puede marcarse «Se repite: todos los meses». Al marcarlo «Pagado» se anota solo, en la misma operación, el del mes siguiente, con el mismo proveedor, concepto e importe y el mismo día del mes (el último si ese mes es más corto). Anularlo corta la repetición. Con el proveedor dado de baja no se anota el siguiente.
```

## Qué no cambia

El pago de la agenda sigue sin mover la caja. No suma estados ni acciones de RN-21.
