# Revisión — T-PC1-19 Ajustes, devoluciones y anulaciones

## Ronda 1 (2026-12-06)
- `revisor-datos`: **APROBADO** (0 hallazgos).
- `revisor-pagos`: **APROBADO** (0 hallazgos).
- `revisor-caja`: **APROBADO** (0 hallazgos).
- `revisor-alcance`: **CAMBIOS REQUERIDOS** — 1 IMPORTANTE, 1 MENOR (docs de F6).
- `revisor-seguridad`: **CAMBIOS REQUERIDOS** — 1 IMPORTANTE (mismo de alcance), 1 MENOR.
- `revisor-dinero`: **CAMBIOS REQUERIDOS** — 2 IMPORTANTE, 1 MENOR.

### Hallazgos a corregir (vuelve a F3)
1. `[IMPORTANTE]` (`alcance`, `seguridad`) `backend/cmd/server/rn21_test.go`: sumar `CONFIGURACION_CAMBIADA` (con PIN, `PUT /api/ia/clave`, `PIN_RECHAZADO` 4 → 5) y `PRECIO_PACK_CAMBIADO` (sin PIN, código con `precio_pack_centavos`).
2. `[IMPORTANTE]` (`dinero`) `backend/internal/pos/dominio/devolucion.go`: en devolución parcial (`!req.Total`), rechazar si `montoDevolver == remanenteVenta && !completaTodo` pidiendo devolución total, para no bloquear la transición a `Anulada` + prueba en `devolucion_test.go`.
3. `[IMPORTANTE]` (`dinero`) `frontend/src/lib/dinero.test.ts`: agregar pruebas unitarias para `parsearPuntosBasicos` y `parsearCantidadMilesimas`.
4. `[MENOR]` (`seguridad`) `backend/cmd/server/rn21_test.go`: comprobar también que `log_auditoria.detalle_json` no contiene `pinBueno` ni `pinMalo`.
5. `[MENOR]` (`dinero`) `frontend/src/components/ModalConsultarVentas.svelte:248`: en reparto mixto, omitir también `'0,00'`/`'0.00'` (`c === 0`) igual que `'0'`.

*(Nota: el `[MENOR]` de `alcance` sobre `CHANGELOG.md`, ADR `0020` y propuesta `0011` se resuelve en F6.)*

## Ronda 2 (2026-12-06)
- Corregidos los 3 IMPORTANTE y 2 MENOR en `rn21_test.go` (18 acciones + sin secretos en `detalle_json`), `devolucion.go` + `devolucion_test.go`, `dinero.test.ts` y `ModalConsultarVentas.svelte`.
- `revisor-seguridad`: **APROBADO**.
- `revisor-dinero`: **APROBADO**.
- `revisor-alcance`: **APROBADO** (solo `[MENOR]` de docs para F6).
- **Veredicto final F4: 6/6 APROBADOS.**
