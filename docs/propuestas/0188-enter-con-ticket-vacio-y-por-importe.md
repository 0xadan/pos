# Propuesta 0188 — Dos aclaraciones: `Enter` con el ticket vacío (CP-98) y `por_importe` (7.2)

- Estado: aprobada por delegación del Dueño (2026-12-30, lista de decisiones para la corrida nocturna); aplicada al maestro (v3.63, 2026-12-31)
- Detectada en: T-NUE-128 y T-NUE-135
- Sección del documento maestro: CP-98 y 7.2 (`ITEM_VENTA`)

## Motivo
- **CP-98:** con productos en el ticket, `Enter` lo guarda en espera sin necesitar la lista. Solo con el ticket vacío tiene que esperarla.
- **7.2:** la columna existe desde la migración 0120 y el modelo no la nombra.

## Texto actual
CP-98:
> `Enter` antes de cargar la lista no hace nada;

`ITEM_VENTA`, después de `devuelto_milesimas`: nada.

## Texto propuesto
CP-98:
> con el ticket vacío, `Enter` antes de cargar la lista no hace nada;

`ITEM_VENTA`, después de `devuelto_milesimas`:
> `boolean por_importe "PESABLE cargado por importe o con una etiqueta que ya lo trae (RN-18); no cambia"`

## Impacto
Ninguno en el código: el sistema ya funciona así.
