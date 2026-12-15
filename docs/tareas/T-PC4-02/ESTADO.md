# Estado — T-PC4-02 Usuarios Cajero, roles y cambio de operador

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 terminada (tandas 1 a 3). Falta F4 (revisión), F5 (verificación), F6 (docs) y F7 (cierre) |
| Próximo paso | F4: revisores (alcance, seguridad, datos, pagos, dinero, fiscal, pruebas; riesgo alto → abogado del diablo no aplica, el plan ya pasó) sobre `git diff b929cb7`. Luego F5 (`make test`, `make lint`, `make test-e2e` ENTERA: cambian contratos), F6 (ADR 0052 `docs/decisiones/0052-usuarios-cajero-operador.md`, CHANGELOG, entrada en `docs/tareas/FRONTEND-PENDIENTE.md` con el borrador de 02-plan.md, tildar plan, cierre) y F7 (`carril.sh integrar`). Reservado: migración 0035, ADR 0052, zona cobro tomada |
| Plan aprobado | sí (Dueño, 2026-12-14) |
| Commit base | b929cb730fb86216e77d3b288cce22d06139bead |
| Etapa | PC-4 |
| Marcas | ninguna |
| Modo | backend (autonomía nivel 2: el plan lo aprueba el Dueño) |
| Riesgo | (se anota al terminar F2) |
| Revisores previstos | revisor-alcance, verificador, revisor-seguridad, revisor-datos |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- (Dueño) Plan aprobado con los supuestos 1 a 15 tal como están. La sección «Plan de pruebas» de 02-plan.md estaba vacía: qa-pruebas la completa al empezar F3, antes de implementar.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-14 | Claude Code (carril c1, modo autónomo) | F0 | Inicio. Rama `tarea/T-PC4-02` desde main `b929cb7`. Sin dependencias pendientes ni marcas. |
| 2026-12-14 | carril c1 | F3 | Tanda 1 hecha: pruebas + implementación en verde (go test ./...). 3 pruebas viejas ajustadas (servicio_test x2, esquema_test). Plan de pruebas completo en 02-plan.md. |
| 2026-12-14 | carril c1 | F3 | Tanda 2 hecha: usuarios/http.go, shared/permisos (vedadas, filtro de costos, prueba de todos los patrones del mux), SiemprePIN/OlvidarVerificacion/429 en sesion, cableado en main.go. go build/vet y go test shared+cmd/server en verde. Falta make lint/test completos al cerrar tanda 3. |
| 2026-12-15 | carril c1 | F3 | Tanda 3 hecha (commit 452a5f3): `operador.ID(ctx, …)` en pos, contabilidad, pagos, fiscal, catalogo, backups, compras_ia y configuración; `autorizarDueno` en pos y `DuenoVerificado` en los puertos de pos/pagos/fiscal; PIN del Cajero para cobro digital manual (`/api/caja/ticket/cobrar` y `/api/clientes/{id}/pagos`, `contabilidad.ConPIN`); `usuarios.ResponderBloqueado` (429 + Retry-After) en todos los manejadores; `CambiarPINDueno` ahora con `SiemprePIN` (lo encontró la prueba). Pruebas nuevas: `cmd/server/operador_modulos_test.go` (HU-03 x2, Dueño verificado, bloqueo 429, cobro manual). `make lint` en verde. |
| 2026-12-15 | carril c1 | F4 | Lanzados revisores (alcance, seguridad, datos, pagos, pruebas) en paralelo; resultados pendientes. |
| 2026-12-15 | carril c1 | F4 | Llegaron alcance, datos, pagos, seguridad (falta pruebas). Corregido: filtro de costos sin distinguir mayúsculas (bloqueante, con prueba), reimpresión con operador, `pago.autorizado_por` en cobro de cuenta digital, `operador.ID` con 0. Pendiente: pruebas de reimpresión/pago, resultado de revisor-pruebas, 04-revision.md, 03-implementacion.md. Riesgo aceptado a documentar en ADR 0052: bloqueo de PIN por sujeto (Cajero/Dueño) permite bloquear al Dueño desde `U`/emparejar y multiplica intentos por Cajero. |
| 2026-12-15 | carril c1 | F3 | `make test`: todo verde salvo 3 que no son de la tarea: `TestRunCreaYMigraLaBase` y `TestRunApagadoOrdenado` (quedó `pos.db-wal`; fallan también en main, intermitentes) y `TestCien_CortesOutboxCeroDuplicados` (27 s contra 20 s, carga de la máquina). Avisar al Dueño en la nota. |

## Notas del entorno
- `/tmp` (tmpfs de 7,3 GB) se llenó (`/tmp/mut-pc3-11-r2`, 4,3 GB de una revisión vieja; el kit bloquea `rm -rf`). Se trabajó con `TMPDIR=GOTMPDIR=/home/arod/.cache/tmp-c1`. Para el Dueño: borrar a mano `/tmp/mut-pc3-11-r2`.
