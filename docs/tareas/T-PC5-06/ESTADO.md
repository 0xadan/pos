# Estado — T-PC5-06 Ranking, rentabilidad neta y mapa de productos

| Campo | Valor |
| :--- | :--- |
| Fase actual | F2 — plan aprobado; implementación esperando migraciones 0039 y 0040 |
| Próximo paso | cuando 0040 esté en main: merge main en tarea/T-PC5-06, F3 (tandas dominio → integración, migración 0041 reservada, ADR 0055 reservado) |
| Plan aprobado | sí (Dueño delegado: CAMBIOS aplicados 2026-12-15; abogado del diablo: 6 objeciones incorporadas) |
| Commit base | 14243c6 |
| Etapa | PC-5 |
| Marcas | ninguna |
| Modo | backend (nivel 4, carril c3) |
| Riesgo | alto (migración, dinero) |
| Diseño | no aplica (modo backend; pantalla diferida) |
| Revisores previstos | revisor-alcance, verificador, … |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- (ninguna)

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-15 | carril c3 autónomo | F0 | Inicio; rama tarea/T-PC5-06 desde main |
| 2026-12-15 | carril c3 | F1–F2 | 01-analisis.md y 02-plan.md aprobados con cambios (PIN+auditoría RN-21, costo por margen, devolución proporcional, vigencia retroactiva inicial). Bloqueada: el runner no admite huecos y 0039 (T-PC5-01) y 0040 (CIERRE-PC-4-H4) no están en main. |
