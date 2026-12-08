# Cierre — T-PC1-23 Cuentas de cobro y medios en modo Manual

## Qué se hizo
- Migración `0013_cuentas_cobro_manual.sql`: `cuit_monotributo`, `cuenta_cobro` (`admite_*`, `deleted_at`), `conciliacion_lote` (solo agregado) y FK de `pago.cuenta_cobro_id`.
- Módulo `pagos`: entidades CUIT/cuenta, puerto `TerminalTarjeta` (`POS_TERMINAL` `manual` | `falso`), `TerminalManual` síncrono, `TerminalFalsa` y API `/api/cuits` y `/api/cuentas-cobro` con PIN (`CONFIGURACION_CAMBIADA`, sin exponer `token_cifrado`).
- Cobros (`pos`): medios `2` Transferencia, `3` QR y `4` Tarjeta Manual, pagos mixtos `1`–`5`, recargo por cuotas como `AJUSTE` en `item_venta` dentro de tx, unicidad `(cuenta_cobro_id, lote, cupon)` (`409 ErrCuponRepetido` con rollback completo), `COBRO_DIGITAL_MANUAL` sin PIN en PC-1, cajón solo con efectivo y devoluciones `2`/`3`/`4` en `Alt+T`.
- Arqueo e impresos (`contabilidad`, `hardware`): totales por cuenta en `X`/`F2`/`Z`/`F6` y conciliación de lotes por `(cuenta, lote)` en `Z` sin bloquear el cierre.
- Pantalla (`ModalCobro`, `ModalDeclaracion`, `ResumenCierre`, `ModalConsultarVentas`, `teclado/caja.ts`): subpaneles `2`/`3`/`4`, mixtos `1`–`5`, recargo con `BigInt` y lector bloqueado en todos los subpasos.
- Documentación: ADR `docs/decisiones/0024-cuentas-cobro-manual-recargo-lotes.md`, propuesta `0016`, índices y `CHANGELOG.md`.
- Verificación (05): `make test` (52 paq. Go, 1384 Vitest, 9 shell), `make lint` y `make test-e2e` (126/126 Playwright) en verde; guardarraíles (0 errores) y trazabilidad (5/5) OK.

## Qué quedó fuera
- Pantalla de Configuración UI para ABM de CUITs y cuentas → `T-PC1-24`.
- `INTENTO_COBRO`, `EsperandoPago`, QR dinámico, MP Point y transferencias automáticas → `PC-2`.
- Factura C por pago digital, `CUIT_RUBRO` y `C` → `PC-3`; PIN de Cajero en manual → `PC-4`; Payway → `PC-6`.

## Entrada de CHANGELOG
```markdown
- T-PC1-23: ya podés cobrar con **Transferencia (`2`)**, **QR (`3`)** y **Tarjeta (`4`)** en **modo Manual**, combinar todos los medios (`1`–`5`) en el mismo ticket, ver el arqueo por cuenta y conciliar los lotes de tarjeta en el Cierre Z, todo sin internet.
```
(Entrada completa en `CHANGELOG.md`, sección «Sin publicar».)

## Mensaje de commit propuesto
```text
T-PC1-23: cuentas de cobro y medios en modo Manual
```

## Pasos para el Dueño
1. Correr `make dev` (y `make dev-pin` si falta PIN) y emparejar en `http://127.0.0.1:5173/`.
2. Cargar un CUIT (`POST /api/cuits`) y dos cuentas `MANUAL` (`POST /api/cuentas-cobro`, una transf/QR y otra tarjeta) con PIN.
3. Abrir caja (`F`): cobrar $13.000 con `Espacio` → `2` (sin cajón), y $20.000 mixto (`1` + `3`, con cajón); revisar desglose por cuenta en `X`.
4. Cobrar con `4` (marca, cuotas > 1, % recargo, lote, cupón), reintentar el mismo cupón y verificar rechazo `409`, devolver en `Alt+T` y cerrar `Z` conciliando el lote (sin bloquear).
5. Revisar la propuesta `docs/propuestas/0016-cuentas-cobro-manual-conciliacion-lote.md`.

## Aprobación
- Dueño aprobó: pendiente
