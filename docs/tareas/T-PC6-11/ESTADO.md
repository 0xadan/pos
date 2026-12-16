# Estado — T-PC6-11 Pruebas de fallas

| Campo | Valor |
| :--- | :--- |
| Fase actual | F4 — ronda 1 de correcciones (A1, P1–P3, F1–F4, S1–S2, T1–T4, D2–D4) |
| Próximo paso | terminar correcciones de 04-revision.md, make test + lint, re-revisión dirigida (ronda 2) |
| Plan aprobado | sí (Dueño delegado, 2026-12-15, tercera consulta; abogado del diablo resuelto) |
| Commit base | 8d94901ed223086891aa03515c2de5eb42fb7451 |
| Etapa | PC-6 |
| Marcas | ninguna |
| Modo | backend (nivel 4, autónomo, carril c2, motor claude) |
| Riesgo | alto (cobros y outbox, aunque solo pruebas) |
| Diseño | no aplica |
| Revisores previstos | alcance, verificador, pruebas, pagos, datos, fiscal, seguridad |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- (Dueño delegado) Corte entre commit del Z y RegistrarBackup es error: al arrancar, el último Z sin fila de backup se anota FALLIDO/fallo_crear (aviso BACKUP_NO_CREADO); rehacer el backup va a docs/ideas.md. Si anotar falla, log y el servidor arranca igual.
- (Dueño delegado) Impresión al menos una vez (ADR 0018); fiscal tras SIGKILL solo invariantes estructurales (el WSFE falso pierde numeración), el «una vez» fiscal en pruebas en proceso.
- (Dueño delegado) Reloj: solo lo garantizado (RNF-15, ADR 0018/0039); disco lleno con PRAGMA max_page_count; base bloqueada con BEGIN EXCLUSIVE.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-15 | Claude Code (motor claude, carril c2) | F0 | Inicio; rama tarea/T-PC6-11 desde main 8d94901 |
| 2026-12-15 | analista-requisitos, arquitecto | F1–F2 | 01-analisis.md y 02-plan.md |
| 2026-12-15 | Dueño delegado + abogado del diablo (fable) | F2 | Parada 1: vuelta 1 CAMBIOS (10 puntos), vuelta 2 CAMBIOS (Z sin backup), tercera consulta APROBADO |
| 2026-12-16 | qa-pruebas ×2, dev-backend | F3 | tanda 1 pruebas (rojo solo Z sin backup), tanda 2 AnotarZSinBackup; make test y make lint verdes |
