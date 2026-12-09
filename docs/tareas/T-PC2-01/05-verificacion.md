# Verificación — T-PC2-01

Commit base: `aeaaeca9205ef8ed696918709ff28c5af600988f` · Verificado sobre: `working tree` · Fecha: 2026-12-08

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ 55 paq. Go, 44/1454 Vitest, 9/9 `medir-ram`, 4/4 `instalacion_test.sh` (0 fallas) |
| `make lint` | ✅ `go vet` (±e2e), `staticcheck` (±e2e), `CGO_ENABLED=0 build`, `eslint`, `svelte-check` (0 err/warn) |
| `make test-e2e` | N/A (tarea `[Persona]` + ADR; sin cambios en `backend/` ni `frontend/`) |
| `guardarrailes.py --base aeaaeca…` | ✅ 7 archivos · 0 errores · 0 avisos |
| `trazabilidad.py --tarea T-PC2-01` | ✅ Cubiertos: 0/0 (sin IDs automáticos en esta tarea; `0002` destraba `T-PC2-05`) |

## Definición de terminado
- [x] **Requisitos y *Acepta*:** `docs/decisiones/0002-deteccion-transferencias.md` documenta PoC positiva y filtros; sin `@PC-2` Gherkin en maestro; `trazabilidad.py` 0/0.
- [x] **Pruebas:** Sin código nuevo (dominio/adaptadores falsos N/A); `make test` y `make lint` en verde; e2e N/A; cero llamadas reales en `make test` (PoC manual aparte en `persona.md`).
- [x] **Reglas:** Dinero/idempotencia/outbox/RN-21/solo agregado/`127.0.0.1` N/A (criterios para `T-PC2-05` fijados en ADR `0002`: `int64`, `mp:<id>`, UTC); offline `RF-77` preservado; 0 secretos/PII en working tree (`rg` y `git status`); `guardarrailes.py` 0 errores.
- [ ] **Documentación (pendiente F6/F7):** ADR `0002` y `docs/decisiones/README.md` listos ✅; `docs/analisis-funcional.md` sin cambios ✅ (`git diff` vacío); atajos `H` N/A; faltan `CHANGELOG.md` (F6) y tilde en `docs/PLAN_IMPLEMENTACION.md` (F7).

## Criterio *Acepta* — prueba manual para el Dueño
1. PoC de `/v1/payments/search` **ya ejecutada** por el Dueño el 2026-12-08 (evidencia saneada en `docs/tareas/T-PC2-01/persona.md`).
2. Revisar `docs/decisiones/0002-deteccion-transferencias.md` (Opción A, filtros `account_fund`/`bank_transfer`/`cvu` y regla `mp:<id>`).
Debería ver: PoC positiva confirmada, filtros listos para `T-PC2-05` y ningún token ni dato personal en el repositorio.

## [Persona] pendiente
- **Diferido a `T-PC2-02` (por decisión del Dueño):** Paso 3 de `docs/tareas/T-PC2-01/persona.md` (alta de sucursal y caja v2 con `operating_mode: "pdv"` y `external_id` alfanumérico) en las cuentas MP definitivas del local.
- **Previo a `T-PC2-05`:** 1 verificación rápida MP→MP con el script saneado de `persona.md` (nota en ADR `0002`).

## Veredicto
**LISTO PARA F6 / CERRAR** (verificación técnica y de guardarraíles en verde; falta únicamente documentación de cierre en F6 y tilde del plan en F7 con aprobación del Dueño).
