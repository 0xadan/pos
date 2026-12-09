# Verificación — T-PC2-04
Commit base: `bbb879e` · Verificado sobre: working tree · Fecha: 2026-12-09

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ Go: todos los paquetes `ok`, 0 FAIL. Vitest: 49 archivos, 1550 pruebas, 0 fallas |
| `make lint` | ✅ vet, staticcheck, build sin CGO, eslint, svelte-check: 643 archivos, 0 errores |
| `make test-e2e` | ✅ 151 passed, 0 fallas (7.9 min). `cobro-qr` 13/13 |
| `guardarrailes.py --base bbb879e` | ✅ 38 archivos · 0 errores · 1 aviso (`pagos/adaptadores/pagos/adaptador_test.go`: sin IDs) |
| `trazabilidad.py --tarea T-PC2-04` | ✅ 0/0 (no hay RF/CP nuevos, esperado) |

*Acepta* (sin caché, con `-race`): `TestPoller_DosCobrosMismaCuenta_UnSoloPoller` ✅ y `TestPoller_AlCerrarUltimoCobro_SeDetiene` ✅.

## Definición de terminado
Requisitos
- [x] *Acepta*: pruebas arriba en verde.
- [x] Gherkin PC-2: N/A, la tarea no agrega escenarios `@PC-2`.
- [x] RF/CP con prueba que cita ID: N/A, `trazabilidad.py` da 0/0.

Pruebas
- [x] Dominio de tabla: `TestEsperaLimite_Tabla`, `TestLimiteHastaManual_Tabla`.
- [x] Adaptador falso: poller con `PagosQR` falso; MP con `httptest`.
- [x] `make test`, `make lint` y `make test-e2e` en verde.
- [x] Sin ARCA, MP real ni impresora real en pruebas nuevas (grep sin hits; `cliente_test.go` solo compara la constante).

Reglas
- [x] Dinero: N/A, el diff no calcula importes (`04-revision.md`).
- [x] Idempotencia y consultar antes de reintentar: `TestPoller_429_IntentoVence_CancelaYConsultaAntesDeCerrar`, `TestPoller_429_EnPOSTCreacion_NoEsRechazoNiReenvioCiego`, `TestIniciarCobroQR_TxDeshecha_SueltaElLock_M3`.
- [x] Outbox, sin internet, RN-21, tablas de solo agregado: N/A o sin cambios (`01-analisis.md` l.46; sin migraciones nuevas).
- [x] Backend en `127.0.0.1`: `config.go` (`DireccionPorDefecto`, `ValidarDireccion`).

Documentación (pendiente a propósito para F6, no es falla)
- [x] Atajos y `H`: sin teclas nuevas (`03-implementacion.md` l.100).
- [x] Maestro sin cambios: `docs/analisis-funcional.md` fuera de `git status`.
- [ ] `CHANGELOG.md`: pendiente F6.
- [ ] ADR 0031: pendiente F6 (`docs/decisiones/` termina en 0030).
- [ ] `CLAUDE.md` regla «Red» y `scripts/agentes/generar.py`: pendiente F6.
- [ ] Registro completo: falta el cierre de F6 en `ESTADO.md`.

## Criterio *Acepta* — prueba manual para el Dueño
No hace falta prueba manual: las dos pruebas automáticas cubren el *Acepta*. Con el backend en modo falso no hay dos cobros abiertos en la misma cuenta (índice 0015), así que la prueba de dos cobros usa `PagosQR` falso.
1. `cd backend && go test -count=1 -race -run 'TestPoller_DosCobrosMismaCuenta_UnSoloPoller|TestPoller_AlCerrarUltimoCobro_SeDetiene' -v ./internal/pos/servicio/`
Debería ver: dos `--- PASS` y `ok pos/backend/internal/pos/servicio`.

## [Persona] pendiente
- (ninguno: el plan no marca pasos [Persona] en T-PC2-04)

## Veredicto
**NO LISTO todavía, solo por documentación de F6** (sin fallas de código ni de pruebas): ADR 0031, regla «Red» en `CLAUDE.md` + `generar.py`, `CHANGELOG.md` y cierre de `ESTADO.md`. Cuando F6 esté hecha, pasa a **LISTO PARA CERRAR**.
