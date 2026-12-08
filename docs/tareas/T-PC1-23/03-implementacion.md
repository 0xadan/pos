# Implementación — T-PC1-23 Cuentas de cobro y medios en modo Manual

## Tanda 1 — Dominio (Go tabla y vectores compartidos)
**Estado:** en verde (`make test` y `cd backend && go vet ./...` sin errores).

- `backend/internal/pagos/dominio/{errores,entidades,terminal}.go`: errores, `CuitMonotributo`, `CuentaCobro` (`AdmiteMedio`), `TerminalTarjeta`.
- `backend/internal/pos/dominio/{cobro,devolucion}.go`: medios `2`/`3`/`4`, `CalcularRecargoCuotas`, `ValidarCobroConCuentas` y devoluciones manuales.
- `backend/internal/contabilidad/dominio/cierre.go`: `LoteTarjetaEsperado`, `DeclaracionLote`, `ConciliacionLote`, `ConciliarLotes`.
- Desvíos: ninguno.

## Tanda 2 — Integración (SQLite, HTTP, Terminal, outbox, RN-21 y golden ESC/POS)
**Estado:** en verde (`make test` y `cd backend && go test ./...` 100% en verde; `go vet` y `staticcheck` sin errores).

- `backend/migrations/0013_cuentas_cobro_manual.sql` y `shared/config/config.go`: `cuit_monotributo`, `cuenta_cobro` (`admite_*`, `CHECK >= 1`), `conciliacion_lote` (solo agregado + `turno_abierto`), FK `pago.cuenta_cobro_id` y flag `POS_TERMINAL` (`manual` | `falso`).
- `backend/internal/pagos/{servicio,adaptadores/{manual,falso,sqlite,usuarios,http}}/*`: CRUD CUITs/cuentas con PIN + `CONFIGURACION_CAMBIADA`, sin exponer `token_cifrado`, `TerminalManual` y `TerminalFalsa`.
- `backend/internal/pos/{dominio/errores,servicio/{servicio,cobro,devolucion},adaptadores/{pagos,contabilidad,sqlite,http}}/*`: `CobrarTicket` `2`/`3`/`4` y mixtos `1`–`5` con `TerminalTarjeta` fuera de tx, `AJUSTE` de recargo dentro de tx mientras sigue `EnCurso`, rollback ante `ErrCuponRepetido`, `COBRO_DIGITAL_MANUAL` sin PIN, devolución heredando `cuenta_cobro_id` con `lote/cupon` `NULL`, y `VentaParaTicket`.
- `backend/internal/contabilidad/{dominio,servicio,adaptadores/{sqlite,http}}/*`: campos tarjeta/cuenta en `Pago`, `ErrCuponRepetido`, `VentasPorCuenta`/`LotesTarjeta`, `CerrarZConLotes` no bloqueante y `conciliacion_lote`.
- `backend/internal/hardware/{dominio,adaptadores/{pos,contabilidad}}/*`: `NombreMedioTicket`, `VentasPorCuenta` y `LotesTarjeta` en X/Z/F6 (28 golden files intactos).
- `backend/cmd/server/{main,inicio}.go`: inyección de `pagos`, `POS_TERMINAL` y rutas `/api/cuits`, `/api/cuentas-cobro`.
- Desvíos: `migrations/esquema_test.go` (+3 tablas de `0013`) y `migrations/clientes_cc_pagos_test.go` (siembra `cuenta_cobro` id=1 por nuevo trigger FK); `config_test.go` (campo `Terminal`); `contabilidad/servicio/cierres.go` (`CierreX` exige `outbox` solo si `imprimir`); `contabilidad/adaptadores/http/turno_test.go:420` (`a.reloj.Avanzar(time.Minute)`).

| Prueba | Archivo | Resultado |
| :--- | :--- | :--- |
| `TestMigracion0013_RestriccionesYTriggers` | `shared/db/migrar_test.go` | Verde |
| `TestPagos_TerminalManualYFalsaYCrudPIN` | `pagos/adaptadores/{manual,falso,http}/*_test.go` | Verde |
| `TestCobroManual_MixtoOutboxYOffline`, `TestTarjetaManual_CuponUnicoYRollback` | `pos/{servicio,adaptadores/http}/cobro_test.go` | Verde |
| `TestRepositorio_PagoTarjetaManual_CuponUnicoYDevolucionNull` | `contabilidad/adaptadores/sqlite/ventas_test.go` | Verde |
| `TestDevolucionManual_SinChoqueUnicidad` | `pos/servicio/devolucion_test.go` | Verde |
| `TestArqueoPorCuentaYConciliacionZ` (SQLite) | `contabilidad/adaptadores/sqlite/cierres_test.go` | Verde |
| `TestArqueoPorCuentaYConciliacionZ` (HTTP) | `contabilidad/adaptadores/http/turno_test.go` | Verde |
| `TestImpresion_TicketYCierresCuentaLote` | `hardware/dominio/golden_test.go` | Verde |
| `TestPagos_DominioSinInfraestructura` | `internal/modulos_test.go` | Verde |

## Tanda 3 — Pantalla (Vitest y Playwright)
**Estado:** en verde (`make test`, `pnpm lint`, `pnpm check` y `make test-e2e` en verde).

- `frontend/src/lib/dinero.ts`: `calcularRecargoCuotas` (`BigInt`, mitad lejos de cero) y `parsearPuntosBasicosNoNegativo`.
- `frontend/src/lib/cuentasApi.ts`: cliente HTTP `GET /api/cuentas-cobro` (`CuentaCobro`, `MedioCuenta`).
- `frontend/src/lib/cobro.ts`: `cuentasParaMedio` y `validarCobro` para medios `1`–`5`, mixtos, cuentas compatibles y tarjeta manual.
- `frontend/src/lib/{ticket,cajaApi}.ts`: cobro `1`–`5`, `recargo_tarjeta_centavos`, `ventas_por_cuenta`, `lotes_tarjeta` y `conciliaciones_lote`.
- `frontend/src/teclado/caja.ts`: teclas `2`/`3`/`4` en `ModalCobro`, inhibición de `P`/`J` con `enCampoTexto` y bloqueo de lector en `2`/`3`/`4`.
- `frontend/src/components/{ModalCobro,ResumenCierre,ModalDeclaracion,ModalConsultarVentas}.svelte` y `frontend/src/views/CajaPC.svelte`: subpaneles `2`/`3`/`4`, mixtos `1`–`5`, recargo en vivo, arqueo por cuenta, conciliación de lotes en `Z` sin bloquear y devoluciones `2`/`3`/`4` en `Alt+T`.
- Desvíos: en `ResumenCierre.svelte` se evitó el texto "esperado" para preservar el arqueo ciego de Cierre X (`caja-cierre.spec.ts`); `cajaApi.ts` y `ticket.ts` omiten campos opcionales si no llegan en JSON para mantener igualdad estricta de pruebas previas.

| Prueba | Archivo | Resultado |
| :--- | :--- | :--- |
| `recargoCuotasYValidacionManual` | `frontend/src/lib/{dinero,cobro}.test.ts` | Verde (149 + 47) |
| `tecladoCobroManualYLector` | `frontend/src/teclado/caja.test.ts` | Verde (166) |
| `cobroManualYMixto_HU16_CP39`, `tarjetaConciliadaEnZ_YDevolucion` | `frontend/e2e/{caja-cobro,caja-cierre,ajustes-devoluciones}.spec.ts` | Verde |
