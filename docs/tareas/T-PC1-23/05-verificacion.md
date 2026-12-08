# Verificación — T-PC1-23

Commit base: `0bac34bdf75d8b6cfd930734d0da16dc4a5c32d8` · Sobre: `working tree` · Fecha: 2026-12-08

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ 52 paq. Go, 41 arch. / 1384 Vitest, 9 `medir-ram_test.sh`; 0 fallas |
| `make lint` | ✅ `go vet`, `staticcheck`, `CGO_ENABLED=0 build`, `gofmt`, `eslint`, `svelte-check` (0/0) |
| `make test-e2e` | ✅ `E2ESemilla` ok + 126/126 Playwright (5.4m) |
| `guardarrailes.py --base 0bac34...` | ✅ 86 archivos, 0 errores, 1 aviso previo (`inicio.go:173`) |
| `trazabilidad.py --tarea T-PC1-23` | ✅ 5/5 cubiertos (`RF-07`, `RF-53`, `RF-77`, `CP-39`, `HU-16`) |

## Definición de terminado
- [x] Descripción, *Acepta* y Gherkin `@PC-1` (HU-16, CP-39): `cobro_test.go`, `cierres_test.go`, `caja-cobro.spec.ts`, `caja-cierre.spec.ts`.
- [x] Trazabilidad: `trazabilidad.py --tarea T-PC1-23` → 5/5.
- [x] Pruebas dominio (tabla) y adaptador falso: `entidades_test.go`, `cobro_test.go`, `devolucion_test.go`, `cierre_test.go`, `dinero/cobro.test.ts`, `TerminalFalsa`, `TerminalManual`.
- [x] Suites y sin credenciales reales: `make test`, `make lint` y `make test-e2e` en verde; `POS_TERMINAL` manual/falso, `offline.spec.ts`.
- [x] Dinero e idempotencia: `int64` y redondeo solo en `shared/dinero` / `BigInt` (`dinero.ts`); sin redondear cobros; `pago_cupon_manual` y `TerminalTarjeta.Consultar`.
- [x] Outbox y tx: `TerminalTarjeta.Cobrar` fuera de `EnTransaccion`; `VentaConfirmada` en tx (`pos/servicio/cobro.go`).
- [x] Offline, RN-21, secretos y solo agregado: sin red en Manual; `CONFIGURACION_CAMBIADA` (PIN) y `COBRO_DIGITAL_MANUAL` (PC-1 sin PIN); `token_cifrado` oculto; `conciliacion_lote` solo agregado (`0013`); `127.0.0.1` (`config.go`); `guardarrailes.py` 0 errores.
- [x] Atajos/H y doc maestro: `config/atajos.json` ya tenía `1`–`5`; `docs/analisis-funcional.md` sin cambios.
- [ ] Doc F6 pendiente: `CHANGELOG.md`, ADR `0024` y propuesta `0016` se redactan en F6.

## Criterio *Acepta* — prueba manual para el Dueño
1. Correr `make dev` (y `make dev-pin` si falta PIN) y emparejar en `http://127.0.0.1:5173/`.
2. Crear un CUIT (`POST /api/cuits`) y dos cuentas `MANUAL` (`POST /api/cuentas-cobro`, una transf/QR y otra tarjeta) con PIN.
3. Abrir turno (`F`), cobrar $13.000 con `Espacio` → `2` (Transferencia) sin pulso de cajón, y $20.000 mixto (`1` Efectivo + `3` QR) con pulso de cajón; revisar cuenta en `X`.
4. Cobrar con `4` (Tarjeta: marca, cuotas > 1, % recargo, lote, cupón); reintentar mismo `(cuenta, lote, cupón)` y verificar rechazo `409`.
5. Probar devolución en `Alt+T` y conciliar lotes en `Z` (sin bloquear); revisar totales por cuenta y lotes en `Z`/`F6`.
Debería ver: cuentas filtradas por medio en `2`/`3`/`4`, recargo `AJUSTE` en ticket, arqueo por cuenta en `X`/`Z`, lotes en `Z` sin bloqueo y cajón solo con efectivo.

## [Persona] pendiente
- (ninguno)

## Veredicto
**LISTO PARA CERRAR** (pasa a F6 para `CHANGELOG.md`, ADR `0024` y propuesta `0016`).
