# Estado — T-DIS-01 Partir los archivos grandes de la caja

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 — implementación (tanda 4d) |
| Próximo paso | Tanda 4d: componentes de plantilla components/caja/ (Cabecera, ResumenTurno, Ticket, AccionesTicket, SinTurno); script de CajaPC 669 → ≤ 560 |
| Plan aprobado | sí (Dueño, 2026-12-12; stores solo con fábrica, sin singleton) |
| Commit base | 1c8e6bcd31291a96c69155d7bb30e724bd05935f |
| Etapa | Rediseño (entre PC-3 y PC-4; ver docs/ideas.md H9/H11) |
| Marcas | refactor sin cambio de comportamiento; riesgo alto; no entra en una sesión (tandas 0-4, cada una commiteable); ninguna [Persona] |
| Revisores previstos | revisor-alcance, revisor-caja, revisor-pruebas, revisor-rendimiento, revisor-dinero, revisor-fiscal, verificador |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- Dueño (2026-12-12): el diseño en Claude Design está terminado; se empieza partiendo los archivos grandes antes de aplicarlo.
- Adoptadas las recomendaciones del análisis (preguntas 1-6): se agregan pruebas nuevas (no se editan las existentes), capturas pixel a pixel con máscara, tope ~600 líneas de script también para componentes nuevos, stores con fábrica y singleton, sin dependencias nuevas de prueba de DOM.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-12 | Claude Code | F0 | Inicio; entrada nueva en el plan (no estaba) |
| 2026-12-12 | Claude Code | F1 | 01-analisis.md sin preguntas bloqueantes |
| 2026-12-12 | Claude Code | F2 | 02-plan.md con plan de pruebas (arquitecto + qa-pruebas). Esperando aprobación |
| 2026-12-12 | Claude Code | F2 | Plan aprobado por el Dueño |
| 2026-12-12 | Claude Code | F3 | Tanda 0 verde: make test, make lint, e2e 325 (141+77+107); línea base medida (latencia p95 21,9 ms; JS gzip 183.654 B). src/ sin cambios |
| 2026-12-12 | Claude Code | F3 | Tanda 0 commiteada |
| 2026-12-12 | Claude Code | F3 | Tanda 1 verde (test, lint, e2e 325) y commiteada |
| 2026-12-12 | Claude Code | F3 | Tanda 2 verde (test, lint, e2e 325, capturas 112 OK) y commiteada |
| 2026-12-12 | Claude Code | F3 | Tanda 3 verde y commiteada (script ModalCobro 575; latencia y JS dentro del tope) |
| 2026-12-12 | Claude Code | F3 | Tanda 4a verde (e2e 325, capturas 112 OK; make test/lint raíz rojos por T-PC4-03 de otra sesión). Commit por ruta |
| 2026-12-12 | Claude Code | F3 | Tanda 4b verde (e2e en worktree, 2 flakes de caracterización que pasan 3/3 solas; capturas 112 OK) y commiteada por ruta |
| 2026-12-13 | Claude Code | F3 | Tanda 4c verde (make test, lint, e2e 325; capturas con base repetida 13/12) y commiteada por ruta |
