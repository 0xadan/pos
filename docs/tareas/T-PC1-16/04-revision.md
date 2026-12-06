# Revisión — T-PC1-16 Cobro en efectivo y fiado; máquina de estados

## Ronda 1 (2026-12-06)

| Revisor | Veredicto | Bloqueantes | Importantes | Menores |
| :--- | :--- | :---: | :---: | :---: |
| `revisor-alcance` | APROBADO | 0 | 0 | 0 |
| `revisor-dinero` | APROBADO | 0 | 0 | 0 |
| `revisor-datos` | APROBADO | 0 | 0 | 0 |
| `revisor-pagos` | CAMBIOS REQUERIDOS | 0 | 1 | 1 |
| `revisor-seguridad` | APROBADO | 0 | 0 | 1 |
| `revisor-caja` | APROBADO | 0 | 0 | 2 |

### Hallazgos consolidados

1. **[IMPORTANTE] `revisor-pagos` — `backend/internal/pos/servicio/cobro_test.go:800` y `backend/internal/pos/adaptadores/http/cobro_test.go`**
   - Falta la prueba de rechazo de doble confirmación/cobro (secuencial y concurrente) comprometida en `02-plan.md` ("rechazo de doble confirmación").
   - **Acción:** agregar en `TestCobrarTicket_FallasYAtomicidadYConcurrencia` (`pos/servicio/cobro_test.go`) dos subtests con SQLite real (doble cobro secuencial → `ErrTicketVacioCobro` sin duplicar `pago`/`movimiento_cc`/`outbox`; doble cobro concurrente → uno confirma y el otro rechaza con `ErrTicketModificado` manteniendo 1 venta `Confirmada` y sin duplicados), y agregar segundo `POST /api/caja/ticket/cobrar` (`409`) en `pos/adaptadores/http/cobro_test.go`.
2. **[MENOR] `revisor-seguridad` — `backend/internal/pos/adaptadores/http/cobro.go:23`**
   - `cobrarEntrada.PIN` está tipado como `*string` en lugar de `*registro.Secreto`.
   - **Acción:** cambiar a `PIN *registro.Secreto` para defensa en profundidad.
3. **[MENOR] `revisor-pagos` — `frontend/src/views/CajaPC.svelte:1531`**
   - Si una respuesta de cobro se corta por red y al reconectar el WS `ticket.cargar()` devuelve `{ venta: null }`, `cobroAbierto` / `cancelarAbierto` pueden quedar en `true` dejando la caja en `MODAL` sin diálogo visible.
   - **Acción:** agregar `$effect` en `CajaPC.svelte` que limpie `cobroAbierto = false`, `cobroPaso = 'selector'` y `cancelarAbierto = false` cuando `ticket.estado.venta === null && !ticket.estado.enviando`.
4. **[MENOR] `revisor-caja` — `frontend/src/views/CajaPC.svelte:1067-1070` y `frontend/src/components/ModalCobro.svelte:617,730`**
   - Al presionar `2`/`3`/`4` (o `5` con `fiado_enabled=false`) en `ModalCobro`, `avisoCaja` se muestra detrás del overlay del modal; y los botones `Combinar con Fiado (5)` / `Combinar con Efectivo (1)` muestran `(5)`/`(1)` que no son atajos activos en esos subpasos.
   - **Acción:** mostrar el aviso de medio no disponible dentro de `ModalCobro` cuando `cobroAbierto` está activo, y quitar `(5)` / `(1)` de esos dos botones.

## Resolución y Ronda 2 (2026-12-06)
- **Hallazgo 1 (`[IMPORTANTE]`, `revisor-pagos`):** resuelto por `qa-pruebas` en `backend/internal/pos/servicio/cobro_test.go` (subtests secuencial y concurrente con 2 goroutines sobre SQLite real) y `backend/internal/pos/adaptadores/http/cobro_test.go` (segundo `POST /api/caja/ticket/cobrar` → `409 ticket_vacio`).
- **Hallazgo 2 (`[MENOR]`, `revisor-seguridad`):** resuelto por `dev-backend` cambiando `cobrarEntrada.PIN` a `*registro.Secreto` en `backend/internal/pos/adaptadores/http/cobro.go`.
- **Hallazgo 3 (`[MENOR]`, `revisor-pagos`):** resuelto por `dev-frontend` agregando `$effect` en `frontend/src/views/CajaPC.svelte` para limpiar `cobroAbierto`, `cobroPaso` y `cancelarAbierto` cuando `ticket.estado.venta === null && !ticket.estado.enviando`.
- **Hallazgo 4 (`[MENOR]`, `revisor-caja`):** resuelto por `dev-frontend` agregando `mostrarAviso` dentro de `ModalCobro.svelte` para teclas de medio no disponibles y quitando `(5)`/`(1)` de los botones `Combinar con Fiado` / `Combinar con Efectivo`.
- **Re-revisión de `revisor-pagos` (ronda 2):** **APROBADO** sin hallazgos.

**Resultado final F4:** 6/6 revisores **APROBADO** (0 bloqueantes, 0 importantes, 0 pendientes).
