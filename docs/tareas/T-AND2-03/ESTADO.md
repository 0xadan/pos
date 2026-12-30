# Estado — T-AND2-03 Compra encargada

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 — tanda 3 (celular del Dueño) |
| Próximo paso | Programar la tanda 3 con pruebas primero: lista sugerida con motivo, «Mandar la compra» y «Queda poco» en el celular del Dueño (ver «Para las tandas 3 y 4» en `03-implementacion.md`) |
| Plan aprobado | sí (delegado, 2026-12-30) |
| Commit base | a1e72597e1d5e1cf08912448b9768a186d98366a |
| Etapa | AND-2 |
| Marcas | ninguna |
| Riesgo | alto |
| Diseño | láminas del comprador y del Dueño en `docs/diseno/android/04-pantallas.html` y `04b-pantallas.html`; `04m-pantallas.html` aprobada (delegado); las de la PC (`propuestas-2026-12-30-compra-encargada/`) están dibujadas y sin aprobar |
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
