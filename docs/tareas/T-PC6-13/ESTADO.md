# Estado — T-PC6-13 Pendientes menores de PC-3, PC-4 y PC-5

| Campo | Valor |
| :--- | :--- |
| Fase actual | F7 — cerrada |
| Próximo paso | Ninguno |
| Plan aprobado | sí (Dueño delegado, ronda 2, 2026-12-15) |
| Commit base | 605c6593a8bf72c3f19620b183616379d00c57cc (rama); merge-base con main al cerrar 0efa0f4 |
| Etapa | PC-6 |
| Marcas | ninguna (va antes de T-PC6-08) |
| Modo | backend (nivel 4; F0–F2 carril c3 motor agy; desde Parada 1 carril c4 motor claude) |
| Riesgo | alto (toca `shared/dinero`, cobro `pos`/`pagos`, `fiscal`, migración nueva y `permisos`/`gemini`/`slog`; §6) |
| Diseño | aprobado (Dueño, 2026-12-16) — 5 artboards, ../pos-rediseno/bocetos/T-PC6-13/ |
| Revisores | alcance, datos, dinero, pagos, fiscal, seguridad, pruebas (9 mutaciones); + seguridad y datos sobre T-PC5-05/07 (PC-5 H3) |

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
| 2026-12-15 | Dueño delegado (fable) | F2 | Parada 1 ronda 2: **APROBADO**. Condiciones: (1) dejar escrita la excepción de redondeo hacia arriba de `CostoEstimado` (Precisión en ADR 0055, línea en CLAUDE.md, CHANGELOG); (2) si se rompe CP-66/67/58/61 por más que 1 centavo de borde, parar. Reservas: migración 0050 (provisoria), propuesta 0041. |
| 2026-12-16 | dev-backend ×4 (claude, carril c4) | F3 | Tandas A–D en paralelo; `reloj.ZonaAR()` previa. |
| 2026-12-16 | 7 revisores (claude) | F4 | Sin bloqueantes; 5 importantes corregidos o aceptados con motivo (`04-revision.md`). |
| 2026-12-16 | documentador | F6 | CHANGELOG, ADR 0055/0056/0034/0039/0047, propuesta 0041, auditorías, FRONTEND-PENDIENTE. |
| 2026-12-16 | Claude (carril c4) | F5 | Dos merges de main (T-PC6-16/T-PC6-01) con conflictos aditivos; migración 0047 → 0050 por `migraciones.py`. `make test` y `make lint` en verde (`05-verificacion.md`). |
| 2026-12-17 | Claude (carril c3, motor claude) | F3–F7 pantalla | La pantalla ya estaba hecha en T-PC5-04 y T-PC5-08 (5 artboards cubiertos); sin código nuevo. `make test-frontend` verde (Vitest 5142, eslint, svelte-check) y e2e productos-foto + conciliacion-diseno 21/21. Se tilda. |
