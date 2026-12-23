# Propuesta 0088 — «Efectivo en el cajón ahora», solo para el Dueño

- Estado: aprobada por delegación (2026-12-23); pendiente de aplicar al maestro
- Detectada en: lienzo «POS desde cero», láminas Z-Retiro, Z-Ingreso y Z-Pago-a-proveedor (T-NUE-21)
- Secciones del documento maestro: RF-20 y RN-21

## Motivo

Las láminas muestran «Efectivo en el cajón ahora» y «Queda después», que rompen el arqueo ciego si los ve el cajero.

## Cambios

### RF-20

Texto actual:

```text
arqueo ciego y cierre discriminado por medio y cuenta.
```

Texto propuesto:

```text
arqueo ciego y cierre discriminado por medio y cuenta. Fuera del cierre, el efectivo que debería haber en el cajón lo ve solo el Dueño (verificado o con su PIN) y queda auditado; al Cajero no se le muestra.
```

### RN-21 (fila nueva)

```text
  | Ver el efectivo que debería haber en el cajón fuera del cierre | Sí | Sí |
```
