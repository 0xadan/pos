# Estado — T-PC6-13 Pendientes menores de PC-3, PC-4 y PC-5

| Campo | Valor |
| :--- | :--- |
| Fase actual | F2 — Parada 1, ronda 2 |
| Próximo paso | Un carril con Claude retoma `tarea/T-PC6-13`: Parada 1 (Dueño delegado + abogado del diablo), reservar migración y propuesta, y ejecutar F3–F7 |
| Plan aprobado | no |
| Commit base | 605c6593a8bf72c3f19620b183616379d00c57cc |
| Etapa | PC-6 |
| Marcas | ninguna (va antes de T-PC6-08) |
| Modo | backend (nivel 4; F0–F2 carril c3 motor agy; desde Parada 1 carril c4 motor claude) |
| Riesgo | alto (toca `shared/dinero`, cobro `pos`/`pagos`, `fiscal`, migración nueva y `permisos`/`gemini`/`slog`; §6) |
| Diseño | no aplica (modo backend; actualizaciones diferidas en `T-PC5-04` y `T-PC5-08` de `FRONTEND-PENDIENTE.md`) |
| Revisores previstos | revisor-alcance, verificador, revisor-dinero, revisor-datos, revisor-pagos, revisor-fiscal, revisor-seguridad, revisor-pruebas |

## Preguntas abiertas
- 5 huecos delegables documentados en `01-analisis.md` y con recomendación conservadora en `02-plan.md` → Decisiones (a confirmar en Parada 1 por el Dueño delegado).

## Decisiones tomadas en la tarea
- Al terminar F2 se confirmó `Riesgo: alto` (§6 del orquestador). Siguiendo `.agents/flujos/autonomo.md` («Motor que no es Claude»), el carril `c3` (`agy`) no implementa la tarea: deja el registro F0–F2 commiteado en `tarea/T-PC6-13` y la entrega a `solo-claude`.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-15 | Antigravity (agy, carril c3, autónomo) | F0 | Inicio en rama `tarea/T-PC6-13` desde `main` (`605c659`). Tag `backend-pc-5` presente. |
| 2026-12-15 | analista-requisitos (subagente, agy) | F1 | `01-analisis.md` listo (53 líneas). Clasifica PC-3/4/5 + «Quitar fondo» solo Dueño y tope diario; detecta riesgo alto (§6). |
| 2026-12-15 | arquitecto + qa-pruebas (subagentes, agy) | F2 | `02-plan.md` listo (T1 y T2, contrato API, 22 pruebas trazadas, destino de cada hallazgo). Confirmado `Riesgo: alto` → `cola.py solo-claude T-PC6-13`. |
| 2026-12-15 | Claude (carril c4, motor claude) | F2 | Retoma. Parada 1 ronda 1: Dueño delegado `CAMBIOS` (recortes y precisiones) + abogado del diablo (4 objeciones). Ajustes en `02-plan.md` § «Ajustes de la Parada 1». |
