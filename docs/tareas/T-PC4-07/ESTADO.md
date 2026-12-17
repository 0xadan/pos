# Estado — T-PC4-07 Antigüedad del fiado y saldo vencido

| Campo | Valor |
| :--- | :--- |
| Fase actual | F7 — cerrada |
| Próximo paso | (ninguno: pantalla cerrada, tildada e integrada) |
| Plan aprobado | sí (Dueño delegado, vuelta 2; abogado del diablo: 10 cambios aplicados) |
| Commit base | 7066a0f7894a6bab3c3e80e8751ea6567143eb0e |
| Etapa | PC-4 |
| Marcas | (ninguna) |
| Modo | frontend (nivel 4) |
| Riesgo | alto |
| Diseño | aprobado (Dueño, 2026-12-15): 11 artboards en ../pos-rediseno/bocetos/T-PC4-07/; referencia para programar y comparar: ../pos-rediseno/almacen/project/ (estilo Almacén, mismo nombre) |
| Revisores | alcance, caja, pruebas (6 mutaciones, 3 vivas → cubiertas), disenador (comparación, 1 ronda), verificador; cierre APROBADO (Dueño delegado) |

## Preguntas abiertas
- (ninguna de la tarea)
- Diferencia fuera de alcance (nota en «Para el Dueño»): el marco de gestión (BarraGestion, CabeceraGestion, .boton-gestion-primario, AvisoGestion) sigue en Mostrador; es compartido y no lo toca esta tarea.

## Decisiones tomadas en la tarea
- Texto wa.me del recordatorio con vencido aprobado (Dueño delegado): «Hola Juan Pérez, te recordamos tu saldo actual en cuenta corriente: $6.000. Tu cuenta tiene $3.000 vencidos.»

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-14 | Claude Code (carril c2) | F0 | Inicio; T-PC4-02 y T-PC4-03 sin tildar (no son dependencia declarada de esta tarea) |
| 2026-12-14 | Claude Code (carril c2) | F1-F2 | Análisis, plan y aprobación delegada hecha. Bloqueo: el runner exige migraciones contiguas y la 0035 (T-PC4-02) no está en main |
| 2026-12-15 | Claude Code (carril c1) | F3-F7 | Pruebas, backend, revisión (1 ronda), docs, make test/lint verdes; integrada |
| 2026-12-17 | Claude Code (carril c3, motor claude) | F2 | Retomada en modo frontend; zona pantalla-clientes tomada; caja (T-PC4-02) y pantalla-configuracion (T-PC4-03) ocupadas: tandas 2 y 3 esperan |
| 2026-12-17 | Claude Code (carril c3) | F2 | Plan de pantalla aprobado (Dueño delegado, CAMBIOS → 3 puntos aplicados, aprobado sin otra vuelta; texto wa.me aprobado). Abogado del diablo: 8 puntos aplicados (plan v2) |
| 2026-12-17 | Claude Code (carril c3) | F3 | Tanda 1 verde: Vitest 3746, e2e de 3 specs 17/17. Comparación (disenador, fable) contra almacen/: 6 correcciones aplicadas. Capturas en $TMPDIR (se pierden; rehacer en la comparación final) |
| 2026-12-17 | Claude Code (carril c3) | F3 | Espera zona caja (T-PC4-02); después necesita pantalla-configuracion (T-PC4-03) |
| 2026-12-17 | Claude Code (carril c3, motor claude) | F3 | Main traído a la rama. Tanda 3 (plazo en Opciones) verde: Vitest 4022, e2e configuracion 7/7 y gestion-diseno-c 8/8; comparación ConfigOpcionesPlazo con 1 corrección. Zona caja la tiene T-PC4-04: se espera |
| 2026-12-17 | Claude Code (carril c3, motor claude) | F3 | Zona caja tomada; main traído. Tanda 2 verde: Vitest 4073, e2e 18/18 (caja-cliente-vencido, caja-clientes, clientes-vencido) |
| 2026-12-17 | Claude Code (carril c3, motor claude) | F4-F7 | Revisión 1 ronda (3 importantes corregidos), comparación OK; make test (Go 105, Vitest 4079) y lint verdes, e2e entera 543/543 (1.ª corrida de make test falló sin log, 2.ª y la del delegado verdes); cierre APROBADO (Dueño delegado) |
