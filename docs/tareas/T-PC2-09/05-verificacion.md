# Verificación — T-PC2-09 Cobros recibidos

Commit base: `cab705bdd6471c151cd82502b54e19299106ed93` · Verificado sobre: working tree · Fecha: 2026-12-09

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ 58 paq. Go ok (+18 sin tests), Vitest 50 arch. / 1601 tests, `medir-ram` 9 ok, `instalacion` 4 ok |
| `make lint` | ✅ `go vet`, `staticcheck` (normal y `-tags e2e`), `go build`, `gofmt`, `eslint`, `svelte-check` (0 err/warn) |
| `make test-e2e` | ✅ `E2ESemilla` ok + Playwright 160/160 en verde (`cobros-recibidos.spec.ts` 2/2) |
| `guardarrailes.py --base cab705b` | ✅ 54 archivos · 0 errores · 0 avisos |
| `trazabilidad.py --tarea T-PC2-09` | ✅ 2/2 cubiertos (`RF-80` 11 arch., `RN-23` 8 arch.) |

## Definición de terminado
- [x] Requisitos y *Acepta*: cumple `RF-80`, `RN-23.1` y `CP-51` (`cobro_recibido.go`, `PanelCobrosRecibidos.svelte`, `CobrosRecibidos.svelte`).
- [x] Escenarios Gherkin: N/A en PC-2 (no hay `@PC-2` en maestro); trazabilidad `2/2` (`trazabilidad.py`).
- [x] Pruebas de tabla y adaptador falso: `cobro_recibido_test.go`, `falso/pagos_test.go`, `httptest` (`mercadopago/pagos_test.go`); sin MP/ARCA/impresora real.
- [x] Suites completas: `make test`, `make lint`, `make test-e2e` en verde (0 fallas).
- [x] Dinero `int64`: `dinero.Centavos` en `cobro_recibido.go`, `monto_centavos` en SQLite/JSON sin `float`.
- [x] Idempotencia y red: `UNIQUE(id_externo)` (`0016_cobros_recibidos.sql`), `ControlLimiteMP` 429 (`limite_mp.go`), sin `payer` ni secretos.
- [x] Outbox: N/A en PC-2 (facturación automática queda para `T-PC3-11`).
- [x] Offline: `cobro_recibido_consulta` y vistas muestran guardados + última consulta (`cobros_recibidos_test.go`, `cobros-recibidos.spec.ts`).
- [x] RN-21 (PIN + auditoría) y solo agregado: `ConfigurarCobrosCuenta` y `config/cobros_recibidos.json` auditan `CONFIGURACION_CAMBIADA` con PIN; triggers anti-DELETE/inmutable en `0016`. Backend en `127.0.0.1` (`main.go`), `guardarrailes.py` 0 errores.
- [x] Atajos / ayuda `H`: N/A (sin teclas nuevas; `config/atajos.json` intacto).
- [x] Maestro y registro: `docs/analisis-funcional.md` sin cambios; `01-analisis.md` a `04-revision.md` y `ESTADO.md` completos.
- [ ] Documentación de cierre (**pendiente F6**): `CHANGELOG.md`, `docs/decisiones/0033-cobros-recibidos.md` y ajuste `CLAUDE.md` (Red).

## Criterio *Acepta* — prueba manual para el Dueño
1. Corré `make dev` (usa `POS_MP=falso`). Abrí Configuración → **Cuentas de cobro**, conectá 2 cuentas con tokens `TEST-usuario-101-recibidos` y `TEST-usuario-102-inicial`, activá **Ver cobros** en ambas (una con **Sonido** prendido y otra apagado) y tocá **Guardar cobros** con tu PIN.
2. Volvé a la caja (`#/`): esperá el intervalo (30 s, o tocá **Actualizar**) y verificá que entran 3 cobros ($3.500 CVU, $1.200 Envío MP, $800 Otro a revisar) una sola vez, con su cuenta visible y sin ninguna salida ($500 descartada).
3. Abrí el modal de cobro (`Espacio`): confirmá que nuevos cobros no suenan ni cortan el cobro; tocá **Ver todos** (`#/cobros-recibidos`) y verificá filtros y que escanear emite error sin agregar ítems.
4. Conectá una cuenta con token `TEST-usuario-103-corte` (o desconectá internet) y tocá **Actualizar**: debería verse el aviso sin conexión conservando los cobros ya traídos y la hora de la última consulta.

## [Persona] pendiente
- (ninguno para cerrar T-PC2-09; opcional fuera de esta tarea: validar 1 envío real MP→MP para confirmar `money_transfer` en ADR 0033).

## Veredicto
**LISTO PARA CERRAR** (pasa a F6 para CHANGELOG, ADR 0033, ajuste de `CLAUDE.md` y aprobación final).
