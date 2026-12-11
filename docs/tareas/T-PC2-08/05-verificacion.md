# Verificación — T-PC2-08

Commit base: `18ad8b9` (main) · Verificado sobre: HEAD `679c314` + 8 archivos staged sin commit (ronda 1) · Fecha: 2026-12-11
Nota: mientras verificaba, F6 modificó `CHANGELOG.md` y `docs/PLAN_IMPLEMENTACION.md` (sin commit) y aparecieron `06-cierre.md` y `persona.md`. Son solo docs; los comandos corrieron antes.

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ exit 0 · Go: 71 paquetes ok · Vitest: 50 archivos, 1660 pruebas ok |
| `make lint` | ✅ exit 0 · vet, staticcheck, build sin CGO, eslint, svelte-check: 656 archivos, 0 errores, 0 avisos |
| `make test-e2e` | ✅ exit 0 · 173 pasaron, 0 fallas (12,4 min) · incluye `cobro-qr-serie.spec.ts` (5 cobros, 60,0 s) |
| `POS_MEDIR=1 go test -run TestMedicionIndices -v` | ✅ PASS (38 s) |
| `go test -race -run TestSerieQR` | ✅ 10 pruebas PASS · 0 `DATA RACE` |
| `guardarrailes.py --base 18ad8b9` | ✅ 21 archivos · 0 errores · 0 avisos |
| `trazabilidad.py --tarea T-PC2-08` | ⚠️ 0/0: el script no toma los IDs de esta tarea |
| `trazabilidad.py --id RF-08 / CP-05 / CP-21 / CP-36` | ✅ los cuatro citados por pruebas de esta tarea (`serie_qr_test.go`, `serie_qr_dobles_test.go`, `pago_unico_test.go`, `cobro-qr-serie.spec.ts`) |

## Condiciones de PC-2 (maestro §9)
1. **Prueba de concepto de transferencias** ✅ `docs/decisiones/0002-deteccion-transferencias.md` (aceptada 2026-12-08). T-PC2-01 `06-cierre.md`: 2 transferencias reales al CVU ($12,34 y $10) aparecieron en `/v1/payments/search`. No se re-ejecutó aquí.
2. **Serie base de 50 sin intervención + defensas** ✅ parcial. `TestSerieQR_50SinIntervencion_PC2` PASS (también con `-race`): 50 ventas `Confirmada`, 50 intentos `Aprobado`, 1 `pago` y 1 evento de outbox por venta, referencias y claves únicas, suma de montos exacta. Defensas PASS: `TestSerieQR_MismoPagoDosVentas_CP21`, `..._SoloIndice_CP21`, `pago_unico_test.go`. ⚠️ No se demostró que fallen al quitar el chequeo o el índice (mutación en copia, pedida en `02-plan.md`): **hecho en F3**: qa-pruebas y revisor-pruebas la probaron a mano en copia y en rojo: `PagoExternoUsado` siempre falso → falla `MismoPagoDosVentas_CP21`; sin `cancelarOrden` → fallan `VenceCancelaYConsulta` y `PagaAlVencer`; sin índice `pago_id_externo` o `pago_intento_cobro` → falla `PagoUnico_IndicesUNIQUE_RN12`; anular la guarda `mp_limite` → falla la prueba nueva de 429 al cancelar (ronda 1). Todas revertidas.
3. **0 `id_externo` en más de una venta** ✅ resultado `0` (aserción de la serie, `serie_qr_test.go:76`):
   ```sql
   SELECT count(*) FROM (SELECT id_externo FROM pago GROUP BY id_externo HAVING count(DISTINCT venta_id) > 1)
   ```
   Caveat: la base temporal no queda guardada. La versión sobre corrida real está en `persona.md` (paso 5).

## Consultas por cuenta y SQLITE_BUSY
- Intervalo ≥ 2 s entre consultas por cuenta: aserción con reloj falso en la serie de 50 (PASS). La cantidad de consultas no se loguea.
- `SQLITE_BUSY`/`LOCKED`: **0** (`serie_qr_test.go:452`: "SQLITE_BUSY medidos: 0 (cobros: 12)", 3 cuentas en paralelo, `-race`).

## Índices: EXPLAIN y tiempos (ADR 0036)
Mediana de 20 corridas, PC de desarrollo. Migración 0017 aplicada (índice `intento_cobro_id_externo` con CAST; sin índice `venta_creado`).

| Consulta (10.000 filas) | Antes (ADR 0036) | Ahora | Plan ahora |
| :--- | ---: | ---: | :--- |
| cobrosSinVinculo | ~108 s (SCAN) | 65,5 ms | SEARCH `cobro_recibido_cuenta_fecha` + `intento_cobro_id_externo` |
| pagosPendientes | ~82 ms | 83,3 ms | SEARCH `pago_cuenta_cobro`; intento por `venta_id` |
| PagoExternoUsado | 14 ms (SCAN) | 0,07 ms | COVERING `pago_id_externo`; `intento_cobro_id_externo` |

Con 50 filas, las tres quedan entre 0,06 y 0,63 ms. "Antes" es del ADR (no re-medido).

**Decisión de índices.** Con 10.000 pendientes sintéticas, cobrosSinVinculo (65 ms) y pagosPendientes (83 ms) superan 50 ms aun con 0017. Cada consulta devuelve miles de filas (~5.000 y 10.000); la búsqueda por ID bajó a 0,07 ms. Por eso ADR 0036 no lo considera incumplido. Se midió en PC de desarrollo, no en el HDD del local: **queda para `revisor-rendimiento` en el cierre de PC-2**. Aviso: el veredicto que imprime la medición (`medicion_indices_test.go:173`) dice "hace falta migración 0017", texto desactualizado.

## Corrida real de 50 cobros
**SIN VERIFICAR** ([Persona] opcional, `persona.md`, resultado pendiente). PC-2 no se marca.

## Definición de terminado (checklist)
- ✅ Trazabilidad RF-08/CP-05/CP-21/CP-36 · ✅ adaptadores falsos (MP y reloj) · ✅ e2e con `POS_MP=falso`.
- ✅ Centavos `int64`; cobros sin redondeo; ✅ claves UUID 50/50 únicas; ✅ 1 evento de outbox por venta.
- ✅ Sin secretos (`APP_USR` en el diff: 0) · ✅ maestro sin cambios (diff vacío) · ✅ ADR 0036 y nota en ADR 0035.
- ✅ Sin teclas nuevas (`H` N/A) · N/A red, auditoría y PIN (sin acciones nuevas).
- ✅ `revisor-pruebas`: 5 mutaciones, 1 sobrevivió (M5, 429 al cancelar) y se cubrió en la ronda 1.
- ❌ Cambios de la ronda 1 (8 archivos) staged, sin commit.
- ❌ CHANGELOG y checkbox: en el árbol de trabajo (F6 en curso), sin commit.

## [Persona] pendiente
- T-PC2-08 `persona.md`: corrida real de 50 cobros (opcional). Criterio manual para el Dueño: ninguno requerido (`02-plan.md`).

## Veredicto
**LISTO PARA CIERRE (cerrada salvo [Persona])**. Commit y CHANGELOG hechos en F6/F7; mutación de defensas registrada arriba (F3 + ronda 1).
Punto para el Dueño (anotado en `AUTONOMO.md`): con 10.000 filas pendientes sintéticas, `cobrosSinVinculo` 65 ms y `pagosPendientes` 83 ms superan el umbral de 50 ms por devolver miles de filas (ADR 0036); en uso real habrá pocas. Se vuelve a mirar en el HDD del local con `revisor-rendimiento` al cerrar PC-2.
