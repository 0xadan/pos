# Verificación — T-PC1-24

Commit base: `e808216` · Verificado sobre: working tree · Fecha: 2026-12-08

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | OK, exit 0, sin FAIL |
| `make lint` | OK, exit 0 (svelte-check: 631 archivos, 0 errores, 0 avisos) |
| `make test-e2e` | OK: 132 passed, exit 0 (4,7 min) |
| `guardarrailes.py --base e808216` | OK: 72 archivos, 0 errores, 0 avisos |
| `trazabilidad.py --tarea T-PC1-24` | NO CONCLUYENTE: 0/0. La entrada de `PLAN_IMPLEMENTACION.md` no cita IDs; `02-plan.md` sí |

Trazabilidad manual (`--id`, pruebas que citan cada ID):
RF-26 `pos/dominio/cobro_test.go` · RF-27 `catalogo/dominio/busqueda_test.go` · RF-39 `hardware/hardware_test.go` · RF-47 `hardware/hardware_test.go` · RF-59 `catalogo/dominio/producto_test.go` · RN-15 `shared/atajos/edicion_test.go` · RN-17 `migrations/ventas_test.go` · RN-20 `migrations/catalogo_test.go` · RN-21 `migrations/reemplazo_test.go` · CP-46 `shared/atajos/edicion_test.go`.
Auditoría (RN-21): `shared/configuracion/servicio_test.go:164` lee `log_auditoria` (`CONFIGURACION_CAMBIADA`).
Acepta: `frontend/e2e/configuracion.spec.ts` "impresion_modo preguntar → siempre con PIN rige en el cobro y persiste" (pasa).

## Definición de terminado
- [x] Acepta cubierto por e2e (ver arriba).
- [x] `make test`, `make lint`, `make test-e2e` en verde.
- [x] `guardarrailes.py` sin errores.
- [x] `config/` sin cambios: `git diff e808216 -- config/` vacío; `git status -- config/` vacío. `config/atajos.json` sin cambios, así que no hay teclas nuevas (ayuda `H` N/A).
- [x] Registro `docs/tareas/T-PC1-24/`: 01 a 04, ESTADO y 05.
- [ ] Trazabilidad automática: 0/0 (ver arriba).
- [ ] CHANGELOG: no hay entrada de T-PC1-24. La línea 17 (de T-PC1-23) dice que la pantalla "llega en la próxima tarea" y quedó desactualizada.
- [ ] ADR 0013 línea 53 dice "No hay edición desde la pantalla". El Dueño decidió lo contrario y `docs/decisiones/` no tiene cambios.
- [ ] Ronda 2 (`04-revision.md`): queda abierto el menor del error de atajos que muestra `[retiro]`.
- [ ] Sin verificar en esta corrida: escenarios Gherkin PC-1, backend solo en 127.0.0.1, pruebas sin ARCA/MP/impresora real, documento maestro sin cambios.

## Criterio Acepta — prueba manual para el Dueño
Preparación: `make dev-pin` (cargar el PIN de prueba, dos veces), luego `make dev`. Abrir http://127.0.0.1:5173/#/configuracion.
1. En "Impresión", cambiar "Modo de impresión" de `preguntar` a `siempre` y tocar Guardar. Debería aparecer el pedido de PIN; ingresarlo; debería ver "Guardado.".
2. Ir a la caja, agregar un producto y cobrar en efectivo con `Espacio`. Debería ver que no aparece la pregunta "Confirmar e imprimir (P)" y que el ticket sale sin preguntar (en desarrollo, los bytes quedan en `.dev-data/impresora-falsa.bin`).
3. Con un visor de SQLite: `SELECT * FROM log_auditoria WHERE accion='CONFIGURACION_CAMBIADA' ORDER BY id DESC LIMIT 1;` sobre `.dev-data/pos.db`. Debería ver una fila por el cambio del paso 1.
4. Volver a `preguntar` (con PIN). Al cobrar de nuevo debería aparecer la pregunta.

## [Persona] pendiente
- Ninguno en esta tarea.

## Veredicto
**NO LISTO**. Falta:
1. Entrada en `CHANGELOG.md` para T-PC1-24 y corregir la línea 17.
2. Actualizar `docs/decisiones/0013` (línea 53) con la edición de atajos desde la pantalla, al reiniciar.
3. Trazabilidad 0/0: agregar los IDs (RF-05, RF-26, RF-27, RF-39, RF-47, RF-59, RN-15, RN-17, RN-20, RN-21, CP-46) a la entrada de `PLAN_IMPLEMENTACION.md`, o aceptar el 0/0 con motivo.
4. Corregir el menor abierto de la ronda 2 (`[retiro]` en el error de atajos).
5. Verificar los puntos sin evidencia del checklist.
