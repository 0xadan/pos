# Estado — T-PC6-11 Pruebas de fallas

| Campo | Valor |
| :--- | :--- |
| Fase actual | F7 — cerrada |
| Próximo paso | ninguno (integrada a main con carril.sh integrar) |
| Plan aprobado | sí (Dueño delegado, 2026-12-15, tercera consulta; abogado del diablo resuelto) |
| Commit base | 8d94901ed223086891aa03515c2de5eb42fb7451 |
| Etapa | PC-6 |
| Marcas | ninguna |
| Modo | backend, nivel 4 (autónomo, carril c2, motor claude) |
| Riesgo | alto (cobros, outbox, fiscal; arreglo en backups) |
| Diseño | no aplica |
| Revisores | alcance, datos, pagos, fiscal, seguridad, pruebas (2 rondas), verificador; Dueño delegado + abogado del diablo en Parada 1; Dueño delegado en Parada 2 |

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
| 2026-12-16 | documentador | F6 | CHANGELOG, docs/ideas.md (2 ideas), 06-cierre.md; sin pantalla ni ADR |
| 2026-12-16 | revisores ×6, verificador, documentador | F4–F6 | 2 rondas de revisión sin abiertos; 8 mutaciones muertas; make test y lint verdes |
| 2026-12-16 | Dueño delegado (fable) | F7 | Parada 2: APROBADO; tarea tildada |
