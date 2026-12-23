# Propuesta 0070 — Clave por envío en las devoluciones

- Estado: aprobada y aplicada en la v3.20 (2026-12-22, el Dueño la autorizó como D4 de la auditoría)
- Detectada en: auditoría del backend, hallazgo M3 (`docs/auditorias/2026-12-22-backend.md`)
- Sección del documento maestro: 7.2 (`DEVOLUCION`) y lista de unicidad

## Motivo

Un doble toque o una respuesta cortada al devolver parte de una venta, una seña o un envase sacaba la plata dos veces. El cobro de cuenta (`Alt+W`) ya lo resuelve con una clave por envío (ADR 0062).

## Cambio

1. En 7.2, `DEVOLUCION` suma `string clave_solicitud UK "clave por envío; NULL en las anteriores (ADR 0084)"`.
2. En «Unicidad», después de `PAGO.clave_solicitud (los NULL no chocan)`, se agrega `DEVOLUCION.clave_solicitud (los NULL no chocan)`.

## Impacto

Migración 0067. La API de devoluciones exige `clave_solicitud`; la pantalla la manda sola. No cambia ninguna regla de RF-33 ni RF-35.
