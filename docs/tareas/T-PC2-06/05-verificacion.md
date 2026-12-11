# Verificación — T-PC2-06 MP Point

Commit base: `98ad07a59b6221e1e2803268fe0a5215cf5428b7` · Verificado sobre: working tree · Fecha: 2026-12-11

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ Go 71 paq. ok (+18 sin tests), Vitest 50 arch. / 1621 tests, `medir-ram` 9 ok, `instalacion` 4 ok |
| `make lint` | ✅ `go vet`, `staticcheck` (normal y `-tags e2e`), `go build`, `gofmt`, `eslint`, `svelte-check` (0 err/warn) |
| `make test-e2e` | ✅ `E2ESemilla` ok + Playwright 166/166 en verde (11.3m; `cobro-point.spec.ts` y `cuentas-mp.spec.ts`) |
| `guardarrailes.py --base 98ad07a59b6221e1e2803268fe0a5215cf5428b7` | ✅ 74 archivos · 0 errores · 0 avisos |
| `trazabilidad.py --tarea T-PC2-06` | ✅ 3/3 cubiertos (`RF-53` 32 arch., `RN-14` 12 arch., `CP-22` 6 arch.) |

## Definición de terminado
- [x] Requisitos y *Acepta*: cumple `RF-53`, `RN-14` y `CP-22` (`terminal.go`, `point.go`, `cobro_point.go`, `EsperaPoint.svelte`, `cobro-point.spec.ts`).
- [x] Escenarios Gherkin: N/A en PC-2 (no hay `@PC-2` en maestro); trazabilidad `3/3` (`trazabilidad.py`).
- [x] Pruebas de tabla, adaptador falso y suites: `terminal_test.go`, `clientes_test.go`, `falso/point_test.go`, `httptest` (`mercadopago/point_test.go`); sin MP/ARCA/impresora real; `make test`, `make lint` y `make test-e2e` en verde.
- [x] Dinero `int64` sin `float`: recargo PB en `shared/dinero` (`terminal_test.go`, `ajustes.go`), `ParsearPuntoExacto` en `point.go`, sin redondeo de cobros.
- [x] Idempotencia, outbox y red: `external_reference` + `X-Idempotency-Key`, `Consultar` obligatorio (`CP-22`), `UNIQUE(id_externo)`, `EventoVentaConfirmada` en tx (`cobro_point.go`), `ControlLimiteMP` 429, backend en `127.0.0.1` (`config.go`), `guardarrailes.py` 0 errores.
- [x] Offline, RN-21 y solo agregado: carga Manual sigue offline (`ModalCobro.svelte`); `PUT /mp/terminal` (`CONFIGURACION_CAMBIADA`) con PIN y pase manual (`COBRO_POINT_MANUAL`) auditados; sin migración nueva ni secretos en repo/logs.
- [x] Atajos y maestro/registro: sin teclas nuevas (`config/atajos.json` intacto; lector bloqueado `CP-37`); `docs/analisis-funcional.md` sin cambios; `01-analisis.md` a `04-revision.md` y `ESTADO.md` completos.
- [ ] Documentación de cierre (**pendiente F6**): `CHANGELOG.md`, `docs/decisiones/0034-mp-point-orders.md`, `CLAUDE.md`/`AGENTS.md` y `06-cierre.md`.

## Criterio *Acepta* — prueba manual para el Dueño
1. Corré `make dev` (`POS_MP=falso`). En **Configuración → Opciones**, activá la integración MP y **Mercado Pago Point**, y guardá con tu PIN.
2. En **Configuración → Cuentas de cobro**, conectá una cuenta con tarjeta usando el token `TEST-point-ok-manual`, elegí la terminal `TERM-1` y guardá con tu PIN.
3. En la caja (`#/`), agregá un producto, tocá `Espacio` → `4`, cargá cuotas/recargo y tocá **Cobrar con Point (Enter)**: tras ~10 s confirma `PAGO TARJETA` sin abrir el cajón.
4. Repetí con token `TEST-point-timeout-ok-cp22`: el primer envío da timeout y **Verificar ahora** (o el poller) recupera la aprobación por `Consultar` sin segundo cobro (`CP-22`).
5. Repetí con token `TEST-point-caido-rn14`: habilita **Pasar a Manual**, vuelve al monto original sin recargo y permite cargar marca, lote y cupón (`RN-14`).

## [Persona] pendiente
- (ninguno para cerrar T-PC2-06; opcional fuera de esta tarea: probar cobro/devolución real con terminal Point física en modo PDV sin guardar credenciales en el repo).

## Veredicto
**LISTA PARA DOCUMENTAR** (pasa a F6 para CHANGELOG, ADR 0034, actualización de `CLAUDE.md`/`AGENTS.md` y `06-cierre.md`).
