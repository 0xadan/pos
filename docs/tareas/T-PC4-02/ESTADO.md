# Estado — T-PC4-02 Usuarios Cajero, roles y cambio de operador

| Campo | Valor |
| :--- | :--- |
| Fase actual | F7 — cerrada (pantalla; cierre aprobado por el Dueño delegado, 2026-12-17) |
| Próximo paso | Nada. |
| Plan aprobado | sí (Dueño, 2026-12-14) |
| Commit base | b929cb730fb86216e77d3b288cce22d06139bead |
| Etapa | PC-4 |
| Marcas | ninguna |
| Modo | backend (nivel 2) para la API; frontend (nivel 4, delegado) para la pantalla |
| Riesgo | medio (permisos y PIN; sin dinero ni migraciones en la pantalla) |
| Revisores | API: alcance, seguridad, datos, pagos, pruebas · Pantalla: alcance, caja, seguridad, comparación de diseño (2 rondas) |
| Diseño | aprobado (Dueño, 2026-12-15) — 22 artboards en ../pos-rediseno/bocetos/T-PC4-02/, con los textos acortados |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- (Dueño delegado, 2026-12-17) Plan de pantalla APROBADO. Elecciones: Dueño sin verificar no ve «Usuarios»; «Facturación pendiente» visible al Cajero; línea única del PIN solo en ventanas de caja; ficha de producto de solo lectura para el Cajero (POST/PUT exigen costo); textos de `sin_permiso` y `nombre_repetido` los del dibujo (por código). Precisiones F3: (a) Playwright con Cajero para tanda 3 (sin Compras, sin Aumento, ficha sin costo/margen/historial/Guardar, alta rápida sin costo); (b) e2e CP-20 verifica que la acción se completó con PIN del Dueño; (c) otros códigos con texto del contrato; (d) decisiones 4 y 5 como diferencias deliberadas en el cierre.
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

| 2026-12-17 | Claude Code (motor claude, carril c1, modo frontend) | F0–F2 | Rama `tarea/T-PC4-02` desde main `ff03550e`. Zonas `caja` y `config-atajos` tomadas; `pantalla-configuracion` la tiene T-PC4-03 (va última). Plan de pantalla escrito por arquitecto en 02-plan.md. |
| 2026-12-17 | carril c1 | F3 | Pruebas tanda 1 (49287ece, en rojo). Lanzados dev-frontend tanda 1 y qa tandas 2–3 en paralelo. Zonas tomadas: caja, config-atajos, cobro, pantalla-productos. |
| 2026-12-17 | carril c1 | F3 | Tanda 1 hecha (153b820e): e2e operador 5/5, Vitest de la tanda en verde. Pruebas tandas 2–3 en b57f0d55 (rojas a propósito). Capturas tanda 1 en $TMPDIR/capturas-t1. |
| 2026-12-17 | Claude Code (motor claude, carril c1) | F3 | Tandas 2 y 3 hechas (cambios de la sesión cortada + correcciones): operador-cajero.spec 8/8, operador/ajustes-devoluciones/marco-modal/modales-diseno-b/gestion-marco en verde; make test-frontend 3837/3837. Corregido: la ficha del Cajero fallaba porque el backend le saca `costo_centavos`/`costo_real`/`margen_objetivo_pb` y `productosApi` los exigía (prueba nueva en productosApi.test.ts); el historial de precios se pide solo con el rol Dueño ya cargado (al recargar en la ficha daba 403). Zona `pantalla-configuracion` la tiene T-PC4-03: queda esperando. |
| 2026-12-17 | Claude Code (motor claude, carril c1) | F3 | Main (con T-PC4-03) mergeado; zona `pantalla-configuracion` tomada. Tanda 4 hecha (e76e7dc7 pruebas, 0b7a56a2): Usuarios, modales, ConfigCajero; `generico()` tolera falta de margen. Corrección e5158ac0: `ModalPIN` directo con el Dueño verificado (plan §2) y Genéricos de solo lectura para el Cajero (no pisa el margen con 0). make test-frontend 3909 verde; specs usuarios/configuracion/gestion-marco/backup-drive/operador/operador-cajero 34 ok, 1 salteada (ajena). |
| 2026-12-17 | carril c1 | F4–F7 | Capturas (9475cc59) y comparación 2 rondas; revisores alcance, caja, seguridad: 7 importantes corregidos (311eecce, e5158ac0); ajustes visuales 9b4f0965; e2e viejas al día e8c40daf. make test verde (Vitest 3918), lint verde, e2e completa 502/502. Cierre: Dueño delegado. |

## Notas del entorno
- `/tmp` (tmpfs de 7,3 GB) se llenó (`/tmp/mut-pc3-11-r2`, 4,3 GB de una revisión vieja; el kit bloquea `rm -rf`). Se trabajó con `TMPDIR=GOTMPDIR=/home/arod/.cache/tmp-c1`. Para el Dueño: borrar a mano `/tmp/mut-pc3-11-r2`.
