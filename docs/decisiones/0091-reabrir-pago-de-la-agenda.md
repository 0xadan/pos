# ADR 0091 — Volver a pendiente un pago de la agenda

- Estado: aceptada (2026-12-23, T-NUE-08)
- Requisitos: RF-43, RF-65, RN-21; propuesta 0078

## Contexto

`pago_pendiente_proveedor` solo admite `PENDIENTE → PAGADO | ANULADO` (candado de la migración 0051) y es de solo agregado. Un «Marcar pagado» tocado por error no tenía vuelta. El maestro (7.2) ya dice que «revertir es crear otro pendiente».

## Decisión

- El candado no cambia y el pagado no se edita. Reabrir anota una fila `PENDIENTE` nueva con `reabre_pago_id` (migración 0078) y los mismos datos; un índice único impide dos reemplazos del mismo pago.
- Un pago reemplazado es derivado: deja de listarse y de contar para su compra. Verlo por id lo muestra con `reabierto_como_id`.
- El índice único por compra pasa a valer solo para el pago original; las reaperturas heredan `compra_id`.
- Pagos mensuales: el del mes siguiente que ya se anotó queda como está. Antes de anotar otro se mira toda la cadena de reaperturas, así que volver a pagar no lo duplica, aunque el siguiente esté pagado o anulado.
- Queda en auditoría (`PAGO_PENDIENTE_REABIERTO`), solo el Dueño, sin PIN (igual que marcar pagado). No mueve caja: un movimiento de caja hecho con `Y` no se revierte acá.

## Descartado

- Aflojar el candado para permitir `PAGADO → PENDIENTE`: pierde quién y cuándo lo había marcado.
- Una tabla de reversiones con estado derivado: el pago original seguiría `PAGADO` y el candado impediría volver a marcarlo pagado.
