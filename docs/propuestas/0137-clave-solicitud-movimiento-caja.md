# Propuesta 0137 — Clave por envío en los movimientos de caja

- Estado: aprobada (2026-12-25); aplicada al maestro (v3.28)
- Detectada en: T-NUE-111 (punto M6 de la auditoría del 2026-12-25)
- Sección del documento maestro: 7.2 (`MOVIMIENTO_CAJA`) y lista de unicidad
- Decisión técnica: ADR 0019, «Clave por envío»

## Motivo

Si el sistema guardaba un retiro, un ingreso o un pago a proveedor y se cortaba antes de contestar, al reintentar quedaba anotado dos veces. El Dueño aprobó el arreglo (M6): cada envío lleva una clave, como en el cobro de cuenta (ADR 0062) y en las devoluciones (ADR 0084). La columna nueva no figura en el modelo de datos.

## Texto actual

En 7.2, `MOVIMIENTO_CAJA` termina en `string concepto` y `datetime fecha_hora`. En «Unicidad»: «`DEVOLUCION.clave_solicitud` (los `NULL` no chocan);».

## Texto propuesto

1. En 7.2, `MOVIMIENTO_CAJA` suma `string clave_solicitud UK "clave por envío; NULL en los anteriores (ADR 0019)"`.
2. En «Unicidad», después de `DEVOLUCION.clave_solicitud (los NULL no chocan)`, se agrega `MOVIMIENTO_CAJA.clave_solicitud (los NULL no chocan)`.

## Impacto

Migración `movimiento_caja_clave` (0111, salvo que se renumere al integrar). La API de movimientos de caja exige `clave_solicitud`; la pantalla la manda sola. No cambia RF-50, RF-69 ni RN-22.

## Respuesta del Dueño (2026-12-25)

Sin preguntas: se aprobó el texto tal como está (2026-12-25).
