# Verificación — T-PC3-03

Commit base: `52a3a2e8217da4f6c5361630cf88cc623de1ba2f` · Verificado sobre: working tree limpio, HEAD `f47565c` (rama `tarea/T-PC3-03`) · Fecha: 2026-12-11

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ Go: 78 paquetes ok, 21 sin pruebas, 0 fallas (65 desde caché). Vitest: 52 archivos, 1708 pruebas, 0 fallas. `instalacion_test` ✅ |
| `make lint` | ✅ go vet (normal y e2e), staticcheck, build sin CGO, eslint, svelte-check (662 archivos, 0 errores, 0 avisos) |
| `make test-e2e` | no aplica (la tarea no toca la caja) |
| `go test -race -count=1 ./internal/fiscal/... ./internal/shared/outbox/... ./migrations/...` | ✅ todos ok, sin carreras (fiscal/servicio 151 s, outbox 116 s, migrations 279 s) |
| `guardarrailes.py --base 52a3a2e8…` | ✅ 30 archivos · 0 errores · 0 avisos |
| `trazabilidad.py --tarea T-PC3-03` | ✅ 2/2 cubiertos: RN-10 (11 archivos), CP-24 (6 archivos) |

## Definición de terminado
- [x] Cumple la descripción y el *Acepta* (CP-24): `servicio/emision_test.go` (`NumeroGuardadoAntesDeEnviar`, `NoExisteReenviaMismoNumero`, `RechazoEnReenvioConsultaAntesDeLiberar`), `migrations/comprobante_fiscal_test.go`.
- [x] Gherkin de etapa: N/A (el plan no lista escenarios `@PC-3` para esta tarea; el *Acepta* es CP-24).
- [x] Cada RF/CP con prueba que lo cita: trazabilidad 2/2.
- [x] Pruebas de dominio de tabla: `fiscal/dominio/emision_test.go`, `wsfe_test.go`.
- [x] Sistema externo con adaptador falso: `fiscal/adaptadores/falso/wsfe.go` y `wsfe_test.go`.
- [x] Tarea de riesgo alto con revisor-pruebas: `04-revision.md` ronda 2, 6/7 mutantes muertos, el 7.º con prueba agregada.
- [x] `make test` en verde (ver arriba).
- [x] `make lint` en verde.
- [x] `make test-e2e`: N/A, no toca la caja.
- [x] Ninguna prueba usa ARCA producción: `grep servicios1.afip` en `*_test.go` sin resultados.
- [x] Importes en centavos: sin `float` en el diff fiscal, outbox ni migraciones.
- [x] Operaciones externas idempotentes: número guardado antes de `SolicitarCAE` y `ConsultarComprobante` antes de liberar (`servicio/emision.go` líneas 152, 171, 184).
- [x] Efectos por outbox y manejadores idempotentes: `shared/outbox/cierre_test.go`, `servicio/manejador_test.go`.
- [~] Sin internet: N/A, el requisito es de ARCA y la cola de reintentos.
- [~] RN-21 y PIN: N/A, sin fila en `LOG_AUDITORIA` por decisión del Dueño delegado (`ESTADO.md`, `02-plan.md` l.96).
- [x] Tablas de registro solo de agregado: triggers y `UNIQUE` en `0019_comprobante_fiscal.sql`; `0019` no está en `main` (editable hasta el merge).
- [ ] Backend en 127.0.0.1: no verificado en esta pasada (`cmd/server/main.go` figura en el diff).
- [x] `guardarrailes.py` sin errores: ✅ arriba.
- [~] Atajos y ayuda `H`: N/A, no se tocó `config/atajos.json` ni el frontend.
- [ ] `CHANGELOG.md` con la entrada de T-PC3-03: **pendiente F6**.
- [ ] ADR 0039 (referenciado en `04-revision.md` fila 7): **pendiente F6**.
- [ ] Ninguna skill ni rol de `.agents/` contradice el ADR: pendiente de F6 (depende del ADR 0039).
- [x] Documento maestro sin cambios: no hay diff en `docs/analisis-funcional.md`.
- [x] Registro `docs/tareas/T-PC3-03/` completo hasta F4 (01–04, ESTADO); este 05 cierra F5.

Observado, no bloquea: `docs/tareas/AUTONOMO.md` figura en el diff de la rama; revisar que el cambio sea intencional al cerrar.

## Criterio *Acepta* — prueba manual para el Dueño
No aplica. El plan (`02-plan.md` l.68) no pide criterio manual ni [Persona]. La prueba contra homologación real de ARCA es T-PC3-10.

## [Persona] pendiente
- (ninguno)

## Veredicto
**NO LISTO:** técnicamente verde (tests, lint, race, guardarrailes, trazabilidad). Faltan `CHANGELOG.md` y ADR 0039 (F6, no fallas). Además, confirmar el ítem de 127.0.0.1 (no verificado).


## Actualización tras F6 (orquestador)
CHANGELOG, ADR 0039 y skills ya están (commit de F6): los tres pendientes quedaron resueltos. El listener de `cmd/server` no cambió en el diff (5 líneas de cableado). Veredicto: LISTO. Cierre aprobado por el Dueño delegado.
