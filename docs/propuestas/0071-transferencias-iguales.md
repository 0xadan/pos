# Propuesta 0071 — Transferencias iguales: elegir antes de facturar

- Estado: aprobada y aplicada en la v3.20 (2026-12-22, el Dueño eligió «Retener y avisar» como D2 de la auditoría)
- Detectada en: auditoría del backend, hallazgo M18 (`docs/auditorias/2026-12-22-backend.md`)
- Sección del documento maestro: RN-23.3 y 7.2

## Motivo

Con dos transferencias del mismo monto casi a la misma hora, ya facturadas por «Cobros recibidos», el sistema no puede saber cuál es la de una venta confirmada a mano. No vinculaba ninguna y emitía otra factura: la misma plata quedaba facturada dos veces.

## Cambio

1. En RN-23.3, al final: «Si hay más de un cobro igual y alguno ya se facturó, no se adivina: la factura de la venta (o del cobro de cuenta) **espera** y Facturas pendientes pide elegir a cuál corresponde, o «Ninguna de estas». Mientras tanto esa venta no se puede devolver. La elección no pide PIN y queda auditada (`TRANSFERENCIA_ELEGIDA`).»
2. En 7.2, entidad nueva `TRANSFERENCIA_A_ELEGIR` (`pago_id` PK y FK, `created_at`, `ninguna_en`), con su relación con `PAGO` y en la lista de registros de solo agregado.

## Impacto

Migración 0068. Los demás pagos de la venta se facturan igual. El detalle técnico está en el ADR 0084, sección 5.
