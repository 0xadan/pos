# Verificación — T-PC6-11 Pruebas de fallas

Commit base: `8d94901` · Verificado sobre: `0912227` (HEAD, árbol limpio al inicio de F5) · Fecha: 2026-12-16

## Comandos
| Comando | Resultado |
| :--- | :--- |
| `make test` | ✅ exit 0. Go: 99 paquetes `ok`, 30 sin pruebas, 0 FAIL. Vitest: 122 archivos, 3669 pruebas OK. Kit de agentes (`unittest`): 71 pruebas OK en 57,9 s. Tiempo de pared 6 min 35 s |
| `make lint` | ✅ exit 0. `go vet` (con y sin `-tags e2e`), staticcheck, svelte-check: 924 archivos, 0 errores, 0 avisos. Tiempo 2 min 37 s |
| `make test-e2e` | no aplica: modo backend, ver justificación abajo |
| `guardarrailes.py --base 8d94901` | ✅ 27 archivos · 0 errores · 2 avisos (`fallas_ayudas_test.go` y `binario_compartido_test.go`: helpers sin `func Test`, no son pruebas de requisito) |
| `trazabilidad.py --tarea T-PC6-11` | ✅ 6/6 cubiertos: RNF-11, RNF-13, RNF-14, RN-07, RN-10, RN-12 |
| Pruebas de la tarea (`cmd/server`, `pos/servicio`, `fiscal/servicio`, `backups/servicio`, con `-run Fallas\|Restaurar\|Reloj\|Disco\|Bloqueo\|Anotar\|Arranque`) | ✅ 129 líneas PASS, 0 FAIL. Paquetes: 21,9 s, 21,6 s, 23,1 s y 3,1 s. Los `Kill9` son subpruebas paralelas (el padre marca 0,00 s, normal) |

**e2e no aplica:** modo backend (`autonomia.json`). El diff no toca `frontend/`, ni `backend/internal/*/adaptadores/http`, ni rutas, cuerpos, errores ni eventos de WebSocket (`02-plan.md`, «Contrato de la API»: sin cambios). Los cambios de producción son: `AnotarZSinBackup` en `backups/servicio` (solo lectura más una fila `FALLIDO` en `backup`), una consulta nueva en `backups/adaptadores/sqlite` y 4 líneas en `cmd/server/main.go` que llaman al arranque. La pantalla de caja no cambia.

## Verificaciones de alcance
- `docs/analisis-funcional.md`: 0 líneas tocadas en `8d94901..HEAD`.
- `frontend/`: 0 archivos tocados.
- `docs/tareas/FRONTEND-PENDIENTE.md`: sin entrada nueva. Corresponde: la tarea no tiene pantalla.
- Producción tocada: solo `backups/` y `cmd/server/main.go`. Sin `DELETE`, `UPDATE` ni `DROP`. Sin cambio de bind (sigue en `127.0.0.1`). Sin migración, sin eventos de outbox nuevos, sin estados nuevos.

## Definición de terminado (maestro §12 + `checklist/terminado.md`)
- [x] Acepta: tras cada corte, sin venta a medias ni duplicados (`TestFallas_Kill9_AMitadDeVenta`, `TestFallas_Kill9_CobroAbierto`, `TestFallas_Kill9_OutboxEntregando`); backup restaurado con totales iguales (`TestFallas_RestaurarCierreZEnCarpetaLimpia`).
- [x] Gherkin: la tarea no suma escenarios (01-analisis §3). N/A.
- [x] Trazabilidad 6/6 (guardarraíles arriba).
- [x] Dominio con prueba de tabla: `backups/servicio/arranque_test.go`.
- [x] Adaptador falso: `fallas_ayudas_test.go` aborta si algún `POS_*` no es `falso`; `TestFallas_BaseBloqueada`, `TestFallas_DiscoLleno_SinVentaAMedias`.
- [x] Riesgo alto: 8 mutaciones probadas, todas muertas (`04-revision.md`, ronda 1 y 2); 0 BLOQUEANTE, 0 IMPORTANTE abiertos.
- [x] `make test` verde (arriba). [x] `make lint` verde (arriba). [N/A] `make test-e2e` (ver arriba).
- [x] Ninguna prueba usa ARCA producción, MP real ni impresora real: los adaptadores del subproceso son falsos y el proxy apunta a `127.0.0.1:1`.
- [x] Importes, redondeo, reloj: sin cambios de lógica de dinero. Reloj: `fallas_reloj_test.go` (pos y fiscal).
- [x] Operaciones externas: sin cambios de idempotencia; las pruebas ya existentes siguen verdes.
- [N/A] Auditoría RN-21 y PIN: la tarea no agrega acciones de RN-21; `AnotarZSinBackup` solo anota el backup fallido.
- [x] Registros de solo agregado: el arreglo inserta una fila `FALLIDO` y no borra nada.
- [N/A] Teclas, ayuda `H`, ADR, `CLAUDE.md`: sin teclas nuevas, sin decisión técnica (`02-plan.md`, «Decisiones»).
- [x] `CHANGELOG.md`: entrada de T-PC6-11 (4 líneas).
- [x] Documento maestro sin cambios (0 líneas).
- [x] Registro `docs/tareas/T-PC6-11/`: 01, 02, 03, 04, 06 y ESTADO presentes; este archivo es el 05.

## Criterio *Acepta* — prueba manual para el Dueño
No hace falta ninguna prueba manual. El *Acepta* está cubierto por pruebas automáticas. La corte de luz real con la impresora y la UPS es [Persona] de T-PC6-17, no de esta tarea.

## [Persona] pendiente
- (ninguno de esta tarea)

## Veredicto
**LISTO PARA CERRAR.** Sin pendientes de F5. El tilde de la línea 242 de `docs/PLAN_IMPLEMENTACION.md` lo pone el orquestador al cerrar.
