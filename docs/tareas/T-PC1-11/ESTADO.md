# Estado — T-PC1-11 Caja II: modos de teclado y lector

| Campo | Valor |
| :--- | :--- |
| Fase actual | cerrada |
| Próximo paso | (tarea cerrada; próxima del plan: T-PC1-12) |
| Plan aprobado | sí |
| Commit base | 0c383270024d0f5be5f50471557b613fa999e982 |
| Etapa | PC-1 |
| Marcas | ninguna |
| Revisores previstos | revisor-alcance, revisor-caja, revisor-seguridad, verificador |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
1. (Dueño) CP-25: `A`/`M`/`B` abren el modo Búsqueda vacío; resultados en T-PC1-13.
2. (Dueño) CP-37: se prueba con genérico y fondo fijo + Vitest del tipo `cobro`; T-PC1-16 suma el E2E con cobro real.
3. (Dueño, Parada 1) Huecos 3–18 de `01-analisis.md`: se adopta la recomendación.
4. (Dueño, Parada 1) Se suma la protección para códigos con letras: una letra a menos del umbral del carácter anterior no es comando.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-03 | Claude Code | F0 | Inicio. T-PC1-01..10 tildadas. Sin `[Persona]` ni `[Bloquea]`. 5 archivos sin seguimiento preexistentes (`backend/server` y 4 CSV en `testdata/starpos/`) que no se tocan ni se commitean. |
| 2026-12-03 | Claude Code (`analista-requisitos`) | F1 | `01-analisis.md` generado. 2 preguntas bloqueantes. |
| 2026-12-03 | Dueño | F1 | Respondió los huecos 1 y 2 (opciones recomendadas). |
| 2026-12-03 | Claude Code (`arquitecto`, `qa-pruebas`) | F2 | `02-plan.md` con diseño y plan de pruebas. Parada 1. |
| 2026-12-03 | Dueño | F2 | Plan aprobado, sumando la protección para códigos con letras. |
| 2026-12-03 | Claude Code (`qa-pruebas`, `dev-backend`, `dev-frontend`) | F3 | Pruebas en rojo y luego en verde: `make test`, `make lint`, `make test-e2e` (34/34). Desvíos en `03-implementacion.md`. |
| 2026-12-03 | Claude Code (revisores) | F4 | Ronda 1: seguridad APROBADO; alcance y caja con cambios (1 BLOQUEANTE). Corregido; ronda 2 de caja APROBADO (`04-revision.md`). |
| 2026-12-03 | Claude Code (`verificador`) | F5 | Todo en verde (`05-verificacion.md`): Go 2635, Vitest 848, Playwright 41/41, lint y guardarraíles ok, trazabilidad 5/5. |
| 2026-12-03 | Claude Code (`documentador`) | F6 | CHANGELOG, ADR 0013, propuesta 0004 y `06-cierre.md`. Parada 2. |
| 2026-12-03 | Dueño / Claude Code | F7 | Cierre y propuesta 0004 aprobados. Tarea tildada y commit. |
