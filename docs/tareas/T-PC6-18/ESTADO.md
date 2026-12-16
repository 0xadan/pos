# Estado — T-PC6-18 Carteles de ofertas con los modelos del Dueño

| Campo | Valor |
| :--- | :--- |
| Fase actual | F1 — análisis |
| Próximo paso | Análisis de requisitos (RF-16 según propuesta 0043, ADR 0068) |
| Plan aprobado | no |
| Commit base | 0efa0f42ac69b6e72869ded7ebf68facea5f47ca |
| Etapa | PC-6 |
| Marcas | [Bloquea]: la tarea depende de aplicar la propuesta 0043 al maestro (lo hace el Dueño) |
| Modo | backend (nivel 4, autonomia.json) |
| Riesgo | (se anota al terminar F2) |
| Diseño | no aplica (modo backend; la pantalla es T-PC5-03) |
| Revisores previstos | revisor-alcance, verificador, … |

## Preguntas abiertas
- Propuesta 0043 aprobada por el Dueño (2026-12-16) pero **sin aplicar** al maestro (sigue v3.11; RF-16 dice solo A4/PDF). El plan de la tarea dice «Depende de aplicar la propuesta 0043 al maestro». Los agentes no editan el maestro.

## Decisiones tomadas en la tarea
- (ninguna)

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-16 | Claude Code (`claude`, carril `c3`) | F0 | Inicio en `tarea/T-PC6-18` desde `0efa0f4` (modo backend, nivel 4). Propuesta 0043 sin aplicar al maestro: se hacen F1–F2 y se bloquea antes de F3 |
