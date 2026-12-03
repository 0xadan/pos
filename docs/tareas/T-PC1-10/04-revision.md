# Revisión — T-PC1-10 Caja I: ticket y escaneo

## Ronda 1 (2026-12-02)

### Resumen de veredictos
| Revisor | Veredicto | Bloqueantes | Importantes | Menores |
| :--- | :--- | :---: | :---: | :---: |
| `revisor-alcance` | **APROBADO** | 0 | 0 | 1 |
| `revisor-caja` | **APROBADO** | 0 | 0 | 2 |
| `revisor-seguridad` | **APROBADO** | 0 | 0 | 0 |
| `revisor-dinero` | **CAMBIOS REQUERIDOS** | 0 | 1 | 2 |
| `revisor-datos` | **CAMBIOS REQUERIDOS** | 0 | 2 | 1 |

### Hallazgos a corregir (IMPORTANTE)
1. **[IMPORTANTE] `revisor-dinero` — `backend/internal/pos/dominio/ticket.go:299`**: en packs con `precio_pack_centavos != nil` (`RF-34`), `CostoUnitarioCentavos` guardaba `p.CostoCentavos` (1 unidad) en lugar de `p.CostoCentavos * unidadesPorPackLinea` con control de desborde (`RN-17`).
2. **[IMPORTANTE] `revisor-datos` — `backend/migrations/0006_ventas.sql:119-136`**: `item_venta_solo_curso` omitía proteger `descripcion`, `oferta_id`, `item_ajustado_id` y permitía cambiar `devuelto_milesimas` fuera de `Confirmada`/`DevueltaParcial` o decrementarlo.
3. **[IMPORTANTE] `revisor-datos` — `backend/migrations/0006_ventas.sql:66-82`**: `venta_estado_final` permitía mutar `fecha_hora`, `cliente_id`, `facturar_manual` y `motivo_cancelacion` en ventas `Confirmada`/`DevueltaParcial`.

### Hallazgos menores (resolución)
- `revisor-datos` (`pos/adaptadores/sqlite/repositorio.go:242-258`): sumar condición `EnCurso` en `ActualizarCantidadItem` → se corrige junto con backend.
- `revisor-dinero` (`pos/dominio/ticket.go:323,409` y `ticket_test.go:168`): separar mensaje de tope en `AgregarGenerico`, control de desborde en `Unidades()` y casos negativos/desborde en `ticket_test.go` → se corrige junto con backend.
- `revisor-caja` (`frontend/src/stores/ticket.svelte.ts:168-175`): limpiar `estado.codigoInexistente = null` cuando `parsed === null` → se corrige en frontend.
- `revisor-caja` (`ModalProductoRapido.svelte:112-118`): `Enter` sobre `<select>` confirma el modal → anotado para evaluar en `T-PC1-11` (`"General"` ya viene preseleccionada).
- `revisor-alcance` (`docs/tareas/T-PC1-10/03-implementacion.md:30,54,84`): actualizar bitácora con el estado verde final → se corrige.

## Ronda 2 (2026-12-03)

Solo re-revisaron quienes habían pedido cambios (`revisor-dinero` y `revisor-datos`), tras aplicar las correcciones de los 3 `[IMPORTANTE]` y los menores baratos.

| Revisor | Veredicto | Bloqueantes | Importantes | Menores |
| :--- | :--- | :---: | :---: | :---: |
| `revisor-dinero` | **APROBADO** | 0 | 0 | 0 |
| `revisor-datos` | **APROBADO** | 0 | 0 | 0 |

### Resultado final de F4
Todos los revisores convocados (`alcance`, `caja`, `seguridad`, `dinero`, `datos`) en **APROBADO**. Sin hallazgos bloqueantes ni importantes pendientes.
