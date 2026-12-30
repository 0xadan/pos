# Estado — T-AND2-03 Compra encargada

| Campo | Valor |
| :--- | :--- |
| Fase actual | cerrada salvo [Persona] |
| Próximo paso | [Persona]: compra de prueba con un celular real (`docs/tareas/PARA-EL-DUENO.md`) |
| Plan aprobado | sí (delegado, 2026-12-30) |
| Commit base | a1e72597e1d5e1cf08912448b9768a186d98366a |
| Etapa | AND-2 |
| Marcas | ninguna |
| Riesgo | alto |
| Diseño | láminas del comprador y del Dueño en `docs/diseno/android/04-pantallas.html` y `04b-pantallas.html`; `04m` y `04n-pantallas.html` aprobadas (delegado); las de la PC (`propuestas-2026-12-30-compra-encargada/`) son 8 y están aprobadas (delegado) |
| Revisores previstos | alcance, datos, dinero, seguridad, caja, pruebas, disenador, verificador |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- Las de `01-analisis.md`.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-30 | Claude Code | F0–F2 | Análisis y plan aprobados por delegación |
| 2026-12-30 | Claude Code | F3 | Tanda 1 (backend) hecha y commiteada; `make test` y `make lint` en verde. Faltan tandas 2 (quien compra), 3 (celular del Dueño) y 4 (PC), y después F4 a F7: revisores, propuesta 0182 (maestro 7.2, v3.58), reglas, CHANGELOG |
| 2026-12-30 | Claude Code | F3 | Tanda 2 (celular de quien compra) hecha y commiteada. Faltan las tandas 3 y 4, y F4 a F7 |
| 2026-12-30 | Claude Code | F3 | Tanda 3 (celular del Dueño) hecha y commiteada. Faltan la tanda 4 y F4 a F7 |
| 2026-12-30 | Claude Code | F3 | Tanda 4 (PC) hecha y commiteada; F3 terminada. Faltan F4 (revisores), F5 (suite e2e entera), F6 (propuesta 0182, reglas, CHANGELOG) y F7 |
| 2026-12-30 | Claude Code | F4 | Ronda 1 hecha, siete revisores; hallazgos en `04-revision.md` |
| 2026-12-30 | Claude Code | F4 | Ronda 2 hecha; hallazgos resueltos o anotados. `make lint` en verde |
| 2026-12-30 | Claude Code | F5–F7 | Suites en verde, propuesta 0182 aplicada y cierre aprobado por delegación |
