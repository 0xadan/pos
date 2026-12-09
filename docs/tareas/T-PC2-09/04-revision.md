# Revisión — T-PC2-09 Cobros recibidos

## Ronda 1 (2026-12-09)
| Revisor | Veredicto | Bloqueantes | Importantes | Menores |
| :--- | :--- | :---: | :---: | :---: |
| `revisor-alcance` | APROBADO | 0 | 0 | 1 |
| `revisor-datos` | APROBADO | 0 | 0 | 1 |
| `revisor-dinero` | APROBADO | 0 | 0 | 1 |
| `revisor-seguridad` | APROBADO | 0 | 0 | 0 |
| `revisor-pagos` | CAMBIOS REQUERIDOS | 0 | 2 | 2 |
| `revisor-caja` | CAMBIOS REQUERIDOS | 0 | 1 | 2 |

### Hallazgos a corregir en Ronda 1
1. **[IMPORTANTE · `revisor-pagos`]** `backend/internal/pagos/servicio/cobros_recibidos.go`: pasar `dbCtx := context.WithoutCancel(ctx)` a los métodos de repo dentro de `EnLectura`/`EnTransaccion`; cortar con `if ctx.Err() != nil { return ctx.Err() }` al fallar `BuscarPagos` para no grabar `SIN_CONEXION` ni emitir WS en el apagado; usar `s.ahora()` en `lim.Registrar429` (menor). Sumar test de cancelación.
2. **[IMPORTANTE · `revisor-pagos`]** `backend/internal/pos/servicio/poller_qr.go`: en `avisarCruceManual`, resetear `c.manualAvisado = false` cuando `c != nil && !habilita` (si el poller de cobros cerró la racha 429). Sumar test en `poller_qr_test.go`.
3. **[IMPORTANTE · `revisor-caja`]** `frontend/src/components/PanelCobrosRecibidos.svelte`: en el `<select data-testid="filtro-cuenta-cobros">`, sumar `onkeydown` (`Escape` → blur + devolver foco) y `onblur` (`relatedTarget === null` → devolver foco) para no retener el foco en Caja.
4. **[MENOR · `revisor-caja`]** `frontend/src/views/CobrosRecibidos.svelte:180`: cambiar `"token"` por `"conexión"` (sin jerga técnica).
5. **[MENOR · `revisor-caja`]** `frontend/src/stores/cobrosRecibidos.svelte.ts:154-155`: mantener orden estable en `estado.cuentas` al recibir `cobros_recibidos_estado`.
6. **[MENOR · `revisor-alcance`]** `docs/tareas/T-PC2-09/03-implementacion.md`: cerrar bitácora de Tandas 2 y 3 en verde.
- Anotados (no bloquean): `revisor-dinero` (`> 0` en parser cliente), `revisor-datos` (4 casos extra en `cobros_recibidos_test.go`), `revisor-pagos` (documentar `money_transfer` en ADR 0033).

## Ronda 2 (2026-12-09)
- `revisor-pagos`: **APROBADO** (sin hallazgos; `dbCtx`, corte ante cancelación, `s.ahora()` en 429, reset `manualAvisado` + 2 tests nuevos en verde).
- `revisor-caja`: **APROBADO** (sin hallazgos; foco `<select>` con `Esc`/`blur`, mensaje `"conexión"` sin jerga y orden estable en `estado.cuentas`).
- **Resultado F4:** todos los revisores aprobados (0 bloqueantes, 0 importantes pendientes).
