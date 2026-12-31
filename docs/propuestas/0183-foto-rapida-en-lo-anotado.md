# Propuesta 0183 — La foto rápida entre lo anotado en el celular (7.2)

- Estado: aprobada por delegación del Dueño (2026-12-30); aplicada al maestro (v3.59)
- Detectada en: T-AND3-01 (plan)
- Secciones del documento maestro: 7.2 (modelo de datos)

## Motivo

RF-56 pide la foto rápida en el celular. La foto pasa por la misma cola que lo anotado sin conexión (RN-29), para que una
respuesta perdida no la repita. 7.2 enumera los tipos de esa cola y le falta este.

## Cambio

- **Texto actual:** `string tipo "FALTANTE | ETIQUETA | COSTO_VISTO | NOTA | COMPRA_RESPUESTA | COMPRA_TERMINADA"`
- **Texto propuesto:** `string tipo "FALTANTE | ETIQUETA | COSTO_VISTO | NOTA | COMPRA_RESPUESTA | COMPRA_TERMINADA | FOTO"`

## Impacto
- Requisitos / CP: ninguna regla cambia. Respalda RF-56 y RN-29.
- Tareas del plan: T-AND3-01.
- Código: sin migración; la columna no tiene lista cerrada.

## Alternativas
- Subir la foto sin clave: si se pierde la respuesta, al repetirla podría pisar una más nueva.
