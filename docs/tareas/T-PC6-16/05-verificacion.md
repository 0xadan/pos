# Verificación — T-PC6-16

Commit base: `724fa2b` · Verificado sobre: HEAD `78e554e`, árbol limpio · 2026-12-16

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ exit 0: 99 paquetes Go «ok», 0 FAIL; 71 pruebas del kit OK |
| `make lint` | ✅ exit 0 (vet, staticcheck, eslint, svelte-check: 0 errores, 0 avisos) |
| `make test-e2e` | no aplica (modo backend): el diff de 26 archivos no toca rutas, respuestas ni permisos (0 líneas de `Handle` o permisos en `backend`) |
| `guardarrailes.py --base 724fa2b` | ✅ 26 archivos · 0 errores · 0 avisos |
| `trazabilidad.py --tarea T-PC6-16` | ✅ 3/3 (RF-09, RF-10, RF-11) |

## Checklist `terminado.md`
- [x] Descripción y *Acepta*: tabla de abajo. RF/CP con prueba que cita ID: trazabilidad 3/3.
- [x] Dominio de tabla: `dominio/entorno_test.go`. Revisor de pruebas (riesgo alto): `04-revision.md` ronda 2, mutaciones 6–8 mueren.
- [x] `make test` y `make lint` en verde (arriba).
- [x] Sin ARCA producción, MP, impresora ni Google en pruebas: grep de `afip.gov`, `wswhomo`, `servicios1`, `mercadopago`, `googleapis` en los 4 tests nuevos: 0 líneas.
- [x] Sin red ni llamadas externas: la verificación es una transacción local (`cmd/server/arca.go`); no consulta ARCA (ADR 0066 §7).
- [x] Solo agregado: `0046_entorno_arca.sql` solo hace `CREATE TABLE`; no toca `comprobante_fiscal` ni `outbox`.
- [x] `127.0.0.1` y secretos: `main.go` suma 6 líneas (solo la llamada); el log escribe modo y motivo, sin tokens.
- [x] `CHANGELOG.md` (+5), ADR 0066, `CLAUDE.md`, runbook paso 1, `docs/ideas.md`, skills y `AGENTS.md` alineados.
- [x] Documento maestro sin cambios (`git diff` vacío en `analisis-funcional.md`).
- [x] Registro `docs/tareas/T-PC6-16/` completo.
- [N/A] Gherkin, adaptador falso, e2e, importes, idempotencia externa, outbox, RN-21 (fijar el entorno es arranque), atajos y `H`: sin aplicación en esta tarea.

## Criterio *Acepta*
| Parte | Prueba Go | Prueba manual |
| :--- | :--- | :--- |
| Base con comprobantes o eventos de homologación/`falso` no arranca con `produccion`, con mensaje | `cmd/server/entorno_arca_test.go`: `A1`, `A3`, `A3b`; `sqlite/entorno_test.go`: `ComprobanteHaceNoVirgen`, `EventosDeFacturacionNoVirgen`; `TestMensajeEntornoARCA` | Pasos 1–3 |
| Base sin comprobantes arranca | `A2_BaseNuevaConFalsoQuedaFalso`; `sqlite`: `BaseVaciaRegistra`, `OtroEventoNoCuenta` | Pasos 4 y 5 |
| Base de producción no arranca en homologación | `sqlite`: `DistintoNoArrancaNiEscribe`; `A4` | Paso 6 |
| Paso 1 del runbook al día | Sin prueba (documento): `git diff 724fa2b -- docs/runbooks/produccion-arca.md` | Leer el paso 1 |

Pasos a mano, en copias de `$(mktemp -d)`, nunca en `/var/lib/pos`. Variables como en `make dev-backend` (Makefile, línea 46), con `POS_DIR_DATOS` en la copia; desde `backend/`, `go run ./cmd/server`.
1. Con `POS_ARCA=falso`, arrancar, esperar que escuche y cortar: la base queda con `falso`.
2. Sembrar un comprobante con `sqlite3` (siembra de `entorno_arca_test.go`).
3. Arrancar con `POS_ARCA=produccion`: debe decir «no arranca» con el motivo y no escuchar en 7070.
4. Arrancar con `POS_ARCA=falso`: arranca.
5. Base nueva con `POS_ARCA=produccion`: arranca y el log dice «entorno de ARCA fijado».
6. Sembrar un comprobante en esa base y arrancar con `POS_ARCA=falso`: no arranca.

## [Persona] pendiente
Ninguno.

## Veredicto
**LISTO PARA CERRAR.** Pendiente del cierre (no bloquea): commit `T-PC6-16: homologación separada de producción` y `[x]` en `docs/PLAN_IMPLEMENTACION.md` línea 236.
