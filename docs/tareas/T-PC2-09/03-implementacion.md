# Implementación — T-PC2-09 Cobros recibidos

## Tanda 1 — Dominio Go
- Rojo → Verde: `migrations/cobros_recibidos_test.go`, `migrations/esquema_test.go`, `migrations/cuentas_mp_test.go`, `pagos/dominio/cobro_recibido_test.go`.
- Implementado: `0016_cobros_recibidos.sql`, `pagos/dominio/cobro_recibido.go`, campos `ExternalReference`/`OrderID` en `PagoMP` y `VerCobros`/`SonidoCobros` en `CuentaCobro`.

## Tanda 2 — Integración Go
- Rojo → Verde: `mercadopago/pagos_test.go`, `falso/pagos_test.go`, `sqlite/cobros_recibidos_test.go`, `pagos/servicio/cobros_recibidos_test.go`, `pos/servicio/poller_qr_test.go`, `http/cobros_recibidos_test.go`, `cmd/server/cobros_recibidos_test.go`.
- Implementado: adaptadores MP/falso/SQLite/HTTP, `ControlLimiteMP`, poller periódico `CorrerPollerCobros`, `CoordinadorCuentaMP` en `pos/servicio` (`poller_qr.go`, `cobro_qr.go`, `servicio.go`), `config/cobros_recibidos.json` y `cmd/server`.
- Desvío menor: la integración en `pos` se hizo en `pos/servicio/cobro_qr.go` y `pos/servicio/servicio.go` en lugar de `pos/adaptadores/pagos/qr.go` (sin impacto de contrato). En `falso/pagos.go` se usó `string(token)` en el hash para evitar `"[REDACTADO]"`.

## Tanda 3 — Frontend
- Rojo → Verde: `frontend/src/lib/cobrosRecibidos.test.ts` (13/13), `frontend/e2e/cobros-recibidos.spec.ts` (2/2).
- Implementado: `cobrosRecibidos.ts`, `cobrosRecibidos.svelte.ts`, `PanelCobrosRecibidos.svelte`, `CobrosRecibidos.svelte`, `ConfigCobrosRecibidos.svelte`, cambios en `CajaPC.svelte`, `CuentasCobro.svelte`, `Configuracion.svelte`, `conexion.svelte.ts`, `ruta.svelte.ts`, `App.svelte`.
- Estado: `go test ./...`, `go vet`, `staticcheck`, Vitest (50/50, 1601 tests), `eslint`, `svelte-check`, `vite build` y Playwright `cobros-recibidos` (2/2) en verde.
