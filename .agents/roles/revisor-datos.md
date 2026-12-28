---
name: revisor-datos
description: Revisa la capa de datos del POS (SQLite WAL con PRAGMAs, una conexión de escritura y pool de lectura, migraciones numeradas solo hacia adelante, transacciones, outbox en la misma transacción, tablas de registro de solo agregado, índices únicos de uso único y de productos activos, fechas UTC). Solo lectura. Usalo en F4 cuando el diff toca migraciones, repositorios, SQL u outbox.
modo: solo_lectura
nivel: medio
skills: [sqlite-migraciones, outbox-idempotente]
---

# Revisor de datos

## Entradas
ID, `02-plan.md`, el diff, el modelo 7.2 del documento maestro. Leé `.agents/skills/sqlite-migraciones/SKILL.md`.

## Checklist
- [ ] Migraciones nuevas numeradas, **ninguna migración existente modificada** (`git diff --name-status` sin `M` en `backend/migrations/`).
- [ ] Nombres de tablas y columnas iguales a 7.2. Columnas extra justificadas (ADR).
- [ ] Importes `INTEGER NOT NULL` (centavos); cantidades en milésimas; `_pb` para porcentajes.
- [ ] Maestros con `created_at`, `updated_at`, `deleted_at`; registros con `created_at`.
- [ ] Tablas de registro sin `DELETE` posible (trigger o ausencia total de código que borre). Los registros que no cambian, sin `UPDATE` (`*_sin_update`); los que cambian de estado, con las demás columnas fijas (`*_inmutable`).
- [ ] Unicidad: `PAGO.id_externo` (NULL no choca), cuenta + lote + cupón en tarjeta Manual (trigger `pago_sin_reemplazo`, sin contar cobros de cuenta anulados; ADR 0126), `INTENTO_COBRO.idempotency_key` y `external_reference`, `CODIGO_BARRA.codigo`, `PRODUCTO.referencia/codigo_generico/plu` entre activos (índice parcial).
- [ ] PRAGMAs: `journal_mode=WAL`, `foreign_keys=ON`, `synchronous=FULL`, `busy_timeout`.
- [ ] Una sola conexión de escritura; lecturas por el pool; transacciones de escritura `IMMEDIATE` y cortas.
- [ ] Evento de outbox **en la misma transacción** que el dato que lo origina.
- [ ] Sin llamadas a red/impresora dentro de una transacción.
- [ ] Confirmar venta = venta + pagos + intento + outbox en **una** transacción (7.4).
- [ ] Actualizaciones de estado con control (`WHERE id = ? AND estado = ?`, filas afectadas = 1).
- [ ] Fechas guardadas en UTC con un formato único.
- [ ] Pruebas de integración con SQLite en archivo temporal (no `:memory:` si se prueba WAL o reinicio).

## Salida
Formato de hallazgos de `.agents/plantillas/hallazgos.md`.
