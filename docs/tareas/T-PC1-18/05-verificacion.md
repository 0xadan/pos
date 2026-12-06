# Verificación — T-PC1-18

Commit base: `b699bc97e301ef95fbe8ff0ec3c839a23721fade` · Verificado sobre: working tree · Fecha: 2026-12-06

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ Go: 44 paquetes `ok` (16 sin archivos de prueba), 0 fallas (`go test -count=1 ./...` con 771 pruebas de nivel superior / 3.737 con subtests); Vitest: 1.171/1.171 (34 archivos); `scripts/interfaz/medir-ram_test.sh`: 9/9 `ok` |
| `make lint` | ✅ `go vet ./...`, `go vet -tags e2e ./cmd/server`, `go tool staticcheck ./...`, `go tool staticcheck -tags e2e ./cmd/server`, `CGO_ENABLED=0 go build ./...`, `gofmt -l .` (0 archivos), `eslint .` (0 errores), `svelte-check --fail-on-warnings` (0 errores, 0 avisos) |
| `make test-e2e` | ✅ `E2ESemilla` (`ok`, 1,183 s) + Playwright: 95/95 pasaron (0 fallas, 4,1 min), incluidas las 11 pruebas de `frontend/e2e/caja-cierre.spec.ts` |
| `python3 scripts/agentes/guardarrailes.py --base b699bc97e301ef95fbe8ff0ec3c839a23721fade` | ✅ 118 archivos · 0 errores · 0 avisos |
| `python3 scripts/agentes/trazabilidad.py --tarea T-PC1-18` | ✅ Cubiertos 8/8: `RN-22` (24), `RF-20` (53), `RF-50` (17), `RF-69` (16), `CP-15` (7), `CP-45` (12), `HU-18` (31), `HU-20` (23) |
| `git diff --stat b699bc97e301ef95fbe8ff0ec3c839a23721fade -- testdata/escpos/` | ✅ Sin salida (los 16 golden de T-PC1-17 intactos; solo 28 archivos nuevos sin seguimiento para retiro, ingreso, pago-proveedor, cierre-x, cierre-z-faltante, cierre-z-sobrante y cierre-z-reimpresion en 42 y 48 col.) |

## Definición de terminado

### Requisitos
- [x] Cumple la descripción de la tarea y su criterio *Acepta*: movimientos (`R`, `Alt+I`, `Y`), `F2`, `X`, `Z`, `F6`, esperado RN-22, tickets internos (11.1), tickets en espera al turno siguiente (CP-45), CP-15 retiro, HU-18, HU-20 y Z con diferencia calculada verificados en `backend/internal/contabilidad/servicio/{movimientos,cierres}_test.go`, `backend/internal/pos/servicio/espera_test.go`, `backend/cmd/server/cierre_test.go` y `frontend/e2e/caja-cierre.spec.ts` (11/11). Aprobado en `04-revision.md` (rondas 1 y 2).
- [x] Escenarios Gherkin de la etapa en curso cumplidos (y solo esos): `@PC-1` HU-18 ("Ingreso de valores"), `@PC-1` HU-20 ("Proveedor usado en el pago a proveedores") y parte de `@PC-1` HU-06 (retiro + Z) cubiertos en Go y Playwright (`caja-cierre.spec.ts`).
- [x] Cada RF/CP de la tarea tiene al menos una prueba que cita su ID (`trazabilidad.py --tarea T-PC1-18`): 8/8 cubiertos (`RN-22`, `RF-20`, `RF-50`, `RF-69`, `CP-15`, `CP-45`, `HU-18`, `HU-20`).

### Pruebas
- [x] Pruebas del dominio (de tabla): `backend/internal/contabilidad/dominio/movimiento_test.go` (`TestValidarMovimiento`, `TestErroresCaja_CodigosYMensajes`), `backend/internal/contabilidad/dominio/cierre_test.go` (`TestCalcularEsperado_RN22`, `TestDiferencia_ContadoMenosEsperado`), `backend/internal/contabilidad/dominio/clientes_test.go`, `backend/internal/hardware/dominio/{interno,cierre}_test.go`.
- [x] Si toca un sistema externo: pruebas con su adaptador falso (impresora): `FakeImpresora` y 28 golden nuevos en `testdata/escpos/` (`backend/internal/hardware/dominio/golden_test.go`, `backend/internal/hardware/servicio/manejadores_caja_test.go`, `backend/cmd/server/cierre_test.go`).
- [x] `make test` en verde: Go 44 paquetes `ok` (771 pruebas de nivel superior / 3.737 con subtests), Vitest 1.171/1.171, `medir-ram_test.sh` 9/9 `ok`.
- [x] `make lint` en verde: `go vet`, `staticcheck`, `CGO_ENABLED=0 go build`, `gofmt`, `eslint` y `svelte-check` con 0 errores y 0 avisos.
- [x] `make test-e2e` en verde si toca la caja (desde T-PC1-08): 95/95 Playwright en verde (11/11 en `frontend/e2e/caja-cierre.spec.ts`).
- [x] Ninguna prueba usa ARCA producción, credenciales reales de MP ni la impresora real: `TestCajaCierre_PuntaAPunta` y `TestCaja_Manejador_Imprime` usan `FakeImpresora` y `t.TempDir()`.

### Reglas
- [x] Importes en centavos `int64`; redondeo solo en `shared/dinero`; precios calculados hacia arriba (RF-40); los cobros no se redondean: todos los importes de `contabilidad/dominio`, `hardware/dominio`, `cajaApi.ts` y `cierre.ts` operan en `dinero.Centavos` (`int64`) y enteros seguros; sin `float` en producción y aprobado por `revisor-dinero` en `04-revision.md`.
- [x] Operaciones externas idempotentes y "consultar antes de reintentar": dedup por evento en memoria y ventanas de reintento 60 s (cajón, solo `ErrNoEnviado`) / 120 s (impreso de caja) en `backend/internal/hardware/servicio/manejadores_caja_test.go` (`TestCaja_Idempotencia`, `TestCaja_Ventana`, `TestCajon_PayloadMovimiento`), aprobado por `revisor-pagos`.
- [x] Efectos posteriores por outbox; manejadores idempotentes: `RegistrarMovimiento`, `CierreX`, `CerrarZ` y `ReimprimirCierre` publican en el outbox dentro de la misma transacción SQLite (`backend/internal/contabilidad/servicio/{movimientos,cierres}.go`, `TestMovimiento_Atomicidad`, `TestCajaCierre_ReinicioConOutboxPendiente`).
- [x] Funciona sin internet si el requisito no depende de la red: probado en `TestCajaCierre_SinInternet` (`backend/cmd/server/cierre_test.go`) y `cierre: sin peticiones externas` (`frontend/e2e/caja-cierre.spec.ts`).
- [x] Acciones de RN-21 en `LOG_AUDITORIA`; PIN donde la tabla lo indica: las 6 acciones (`RETIRO_CAJA`, `INGRESO_CAJA`, `PAGO_PROVEEDOR`, `CIERRE_X`, `CIERRE_Z`, `CIERRE_REIMPRESO`) se auditan sin PIN en `contabilidad/servicio/servicio.go` y se prueban en `auditoria_caja_test.go` (`TestAcciones_IncluyeCaja`, `TestAuditoria_SinPIN_SeisAcciones`, `TestAuditoria_PreviaZ_NoAudita`); aprobado por `revisor-seguridad`.
- [x] Ningún secreto en repositorio, logs, API ni registro de la tarea: `guardarrailes.py` 0 errores, 0 avisos; aprobado por `revisor-seguridad`.
- [x] Tablas de registro de solo agregado: `backend/migrations/0008_movimiento_caja.sql` define triggers `movimiento_caja_sin_reemplazo`, `movimiento_caja_sin_update`, `movimiento_caja_sin_delete` y `caja_turno_cierre_valido`, verificados en `backend/migrations/movimiento_caja_test.go` (`TestMovimientoCaja_SoloAgregado`, `TestCajaTurno_CierreValido`) y `guardarrailes.py` (0 errores).
- [x] Backend en `127.0.0.1`: `backend/internal/shared/config/config.go` (`hostPermitido = "127.0.0.1"`) sin cambios y verificado por `config_test.go` y `main_test.go`.
- [x] `guardarrailes.py` sin errores: `118 archivos · 0 errores · 0 avisos`.

### Documentación
- [x] Atajos y ayuda `H` actualizados si hay teclas nuevas (las de etapas posteriores, deshabilitadas): `frontend/src/teclado/acciones.ts` suma las 7 acciones (`retiro`, `ingreso_valores`, `pago_proveedores`, `declaracion_caja`, `cierre_x`, `cierre_z`, `reimprimir_cierres`), `backend/internal/shared/atajos/catalogo.go` y `testdata/teclado/catalogo.json` actualizan `cierre_z` a `"Cierre Z"`, `G` (`abrir_cajon`) sigue deshabilitada (`frontend/src/teclado/mapa.test.ts` y `caja-cobro.spec.ts`).
- [ ] `CHANGELOG.md` con la entrada de la tarea: pendiente de F6.
- [ ] ADR si hubo decisión técnica; `CLAUDE.md` actualizado si la decisión lo cambia (y adaptadores regenerados): ADR `0019` y actualización de `CLAUDE.md` (regla del cajón tras aprobar propuesta `0009`) pendientes de F6.
- [x] Documento maestro sin cambios (o cambio aprobado por el Dueño, en commit aparte): `docs/analisis-funcional.md` sin cambios en `git diff`; propuestas `0009` y `0010` pendientes de F6.
- [ ] Registro `docs/tareas/<ID>/` completo: `ESTADO.md`, `01-analisis.md`, `02-plan.md`, `03-implementacion.md`, `04-revision.md` y este `05-verificacion.md` presentes; falta `06-cierre.md` (F6).

## Criterio *Acepta* — prueba manual para el Dueño
Con `make dev` (impresora falsa en `.dev-data/impresora-falsa.bin`) y entrando a `http://127.0.0.1:5173/`:
1. Abrir turno con `F` y fondo `$20.000`.
2. Apretar `Alt+I`, cargar `$10.000` con concepto `"Cambio del banco"` y confirmar (`Enter`). Apretar `F2`, ingresar `$30.000` → verificar `"Sin diferencia"` y cerrar con `Esc`.
3. Apretar `Y` → elegir `"Nuevo proveedor"`, crear `"Distribuidora Sur"`, ingresar `$40.000` y confirmar (`Enter`).
4. Apretar `X` → verificar que figura el ingreso `"Cambio del banco"`, el pago a `"Distribuidora Sur"` y que **no** muestra efectivo esperado ni diferencia; apretar `Enter` para imprimir.
5. Apretar `R`, cargar `$5.000` y confirmar (`Enter`). Verificar que `.dev-data/impresora-falsa.bin` creció con los tres movimientos (pulso de cajón + ticket interno) y el Cierre X.
6. Vender `$1.700` en efectivo pagando con `$2.000` (vuelto `$300`); luego armar otro ticket y ponerlo en espera con `F3`.
7. Apretar `Z` con un contado menor al esperado (por ejemplo `$1.000` menos) → verificar `"Faltante $…"` y el resumen; confirmar (`Enter` → `"¿Cerrar la caja? Después hay que abrirla con F."` → `Enter`) → verificar el aviso `"Hay 1 ticket en espera. Pasa al turno siguiente."` y que la caja pide abrir turno con `F`.
8. Abrir un turno nuevo con `F`, apretar `Q`, retomar el ticket en espera y cobrarlo en efectivo.
9. Apretar `F6`, seleccionar el último Cierre Z y apretar `Enter` → verificar que `.dev-data/impresora-falsa.bin` suma el Z con la línea `"REIMPRESIÓN"`.
10. Repetir `R` y `X` sin conexión a internet: deben funcionar igual.
Debería ver: movimientos reflejados en el arqueo y en `X`/`Z`, `X` sin esperado, `Z` con diferencia exacta y aviso del ticket en espera, `Q` retomando el ticket en el turno nuevo, `F6` reimprimiendo sin turno abierto o con turno nuevo, y operación 100 % offline.

## [Persona] pendiente
- (ninguno propio de T-PC1-18). Nota: la verificación física en la TM-T20II real de los tickets internos y cierres X/Z puede hacerse junto con la prueba `[Persona]` pendiente de T-PC1-17.

## Notas
- Archivos sin seguimiento en el working tree ajenos a la tarea (no incluir en el commit de cierre): `backend/server`, `backend/cmd/server/server`, `docs/propuestas/plan-respaldo-ia-agy.md`, `testdata/starpos/VENTAS_*.csv`.
- Queda pendiente confirmar en F7 con el Dueño la aprobación explícita de los desvíos menores anotados en `03-implementacion.md` (y las propuestas `0009` y `0010` que se redactan en F6).

## Veredicto
**LISTO PARA CERRAR** (en lo técnico/automático; restan únicamente F6 —`CHANGELOG.md`, ADR `0019`, propuestas `0009`/`0010`, actualización de `CLAUDE.md` al aprobar `0009` y `06-cierre.md`— y la parada de aprobación F7).
