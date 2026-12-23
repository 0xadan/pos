# 0096 — Factura de un cobro de cuenta en efectivo

- Estado: aceptada (2026-12-23)
- Tarea: T-NUE-42
- Requisitos: RF-21, RN-01, RN-04, RN-16; amplía ADR 0040 y 0042

## Contexto
ADR 0040 factura en el cobro de cuenta solo los pagos digitales. La pantalla suma «Hacer factura por este pago» en efectivo (el equivalente a la tecla `C`).

## Decisión
- `facturar: true` en el cobro en efectivo. Lo facturable es lo mismo que en un cobro digital (cargos sin facturar, FIFO): la regla de qué se factura no cambia.
- El CUIT sale como con `C` (RN-16): uno solo apto se usa; con varios hay que mandarlo en `cuit_factura`. Queda en `cobro_cc_factura` (solo agregado).
- Receptor, tope, comprobante y emisión: los de ADR 0042, con el evento `CobroCCFacturacionPedida`.
- Sin nada para facturar no se cobra (409 `nada_para_facturar`): la pantalla lo sabe antes por `cobro-previa`.
- En conciliación esa factura cuenta como «C» (efectivo).
