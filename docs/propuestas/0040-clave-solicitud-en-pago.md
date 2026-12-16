# Propuesta 0040 — Clave por envío en `PAGO` (7.2)

- Estado: aprobada y aplicada (2026-12-16, Dueño; maestro v3.13)
- Detectada en: T-PC6-15 (ADR 0062)
- Sección del documento maestro: 7.2 (entidad `PAGO` y lista de unicidad); RF-21

## Motivo
La tarea pide una clave guardada con índice único para que un cobro de cuenta repetido no cree dos pagos. La columna ya existe en el código y 7.2 no la tiene.

## Texto actual
> `PAGO { … string cupon · int comision_real_centavos "NULL si MP no la informó; no cambia después" }`

> **Unicidad:** `PAGO.id_externo` (los `NULL` no chocan); en tarjeta Manual, `UNIQUE(cuenta_cobro_id, lote, cupon)`; …

## Texto propuesto
En la entidad `PAGO`, después de `comision_real_centavos`:
> `string clave_solicitud UK "clave por envío del cobro de cuenta corriente; NULL en los demás (ADR 0062)"`

En la lista de unicidad, después de `PAGO.id_externo (los NULL no chocan)`:
> `PAGO.clave_solicitud` (los `NULL` no chocan);

## Impacto
- Código: ninguno, ya está hecho. Sin requisitos ni estados nuevos.
- Si no se aprueba, el maestro queda por detrás del código en esa columna.
