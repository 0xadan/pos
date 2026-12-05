# Revisión — T-PC1-15 Clientes y cuenta corriente

## Ronda 1

| Revisor | Veredicto | Bloqueantes | Importantes | Menores |
| :--- | :--- | :---: | :---: | :---: |
| `revisor-alcance` | APROBADO | 0 | 0 | 0 |
| `revisor-datos` | CAMBIOS REQUERIDOS | 1 | 2 | 0 |
| `revisor-dinero` | APROBADO | 0 | 0 | 0 |
| `revisor-pagos` | APROBADO | 0 | 0 | 0 |
| `revisor-seguridad` | APROBADO | 0 | 0 | 0 |
| `revisor-caja` | APROBADO | 0 | 0 | 2 |

### Hallazgos a resolver (Ronda 1)
- **[BLOQUEANTE] `revisor-datos` (`backend/migrations/0007_clientes_cc_pagos.sql:156-178`):** `pago_inmutable` permite vincular `id_externo` cuando `OLD.id_externo IS NULL AND OLD.aprobado_manual = 1` sin verificar unicidad contra otras filas, por lo que `UPDATE OR REPLACE pago SET id_externo = '<existente>' WHERE id = <pago_manual>` con `PRAGMA recursive_triggers = 0` borra físicamente la fila `pago` que tenía ese `id_externo` burlando `pago_sin_delete`.
  - *Resolución prevista:* agregar la verificación de unicidad `OR (NEW.id_externo IS NOT NULL AND NEW.id_externo IS NOT OLD.id_externo AND EXISTS (SELECT 1 FROM pago WHERE id_externo = NEW.id_externo AND id <> OLD.id))` en `pago_inmutable`.
- **[IMPORTANTE] `revisor-datos` (`backend/migrations/0007_clientes_cc_pagos.sql:42-46`):** falta trigger `BEFORE UPDATE OF doc_nro, activo ON cliente` (`cliente_doc_unico_update`) que aborte colisiones de `doc_nro` entre activos ante `UPDATE OR REPLACE cliente` con `PRAGMA recursive_triggers = 0`.
  - *Resolución prevista:* agregar `cliente_doc_unico_update` con `RAISE(ABORT, 'cliente: doc_nro repetido')`.
- **[IMPORTANTE] `revisor-datos` (`backend/migrations/clientes_cc_pagos_test.go:318-346`):** sumar pruebas desde conexión con `recursive_triggers = 0` para `UPDATE OR REPLACE pago` (colisión `id_externo`), `UPDATE OR REPLACE cliente` (`doc_nro` activo y reactivación), `INSERT OR IGNORE` en `cliente`/`movimiento_cc`/`pago`, `REPLACE` sin `id` sobre `pago` por `id_externo` y `(cuenta_cobro_id, lote, cupon)` y `UPSERT` (`ON CONFLICT DO UPDATE`).
- **[MENOR] `revisor-caja` (`frontend/src/views/CajaPC.svelte:164`):** filtrar `'asignar_cliente'` y `'cobro_cuenta_corriente'` de `filasAyuda` cuando `!fiadoHabilitado`.
- **[MENOR] `revisor-caja` (`frontend/src/components/ModalCobroCC.svelte:109-119`):** agregar `if (cargando) return` al inicio de `confirmar()`.

## Ronda 2

| Revisor | Veredicto | Bloqueantes | Importantes | Menores |
| :--- | :--- | :---: | :---: | :---: |
| `revisor-datos` | APROBADO | 0 | 0 | 0 |

### Resumen de resoluciones
- `0007_clientes_cc_pagos.sql`: agregada verificación de unicidad en `pago_inmutable` y nuevo trigger `cliente_doc_unico_update`.
- `clientes_cc_pagos_test.go`: cubiertos los 29 subcasos bloqueados desde conexión con `PRAGMA recursive_triggers = 0` (`UPDATE OR REPLACE`, `REPLACE` sin `id`, `INSERT OR IGNORE`, `UPSERT`, `DELETE`) con verificación de integridad de filas originales.
- `CajaPC.svelte` y `ModalCobroCC.svelte`: resueltos los 2 hallazgos menores de `revisor-caja` (`accionesHabilitadas` con `!fiadoHabilitado` y `if (cargando) return`).

**Resultado final F4:** 6/6 revisores aprobados (`alcance`, `datos`, `dinero`, `pagos`, `seguridad`, `caja`), 0 bloqueantes, 0 importantes, 0 menores pendientes.
