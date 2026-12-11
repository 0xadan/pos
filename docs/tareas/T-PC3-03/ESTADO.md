# Estado — T-PC3-03 Cola por CUIT + PV e idempotencia

| Campo | Valor |
| :--- | :--- |
| Fase actual | F2 — plan v2 (esperando Dueño delegado) |
| Próximo paso | analista → 01-analisis.md; luego arquitecto + qa (F2), Parada 1 con Dueño delegado + abogado del diablo |
| Plan aprobado | no |
| Commit base | 52a3a2e8217da4f6c5361630cf88cc623de1ba2f |
| Etapa | PC-3 |
| Rama | tarea/T-PC3-03 |
| Riesgo | alto (fiscal, outbox) — abogado del diablo en Parada 1; revisor-pruebas en F4 |

## Preguntas abiertas
- (ninguna)

## Notas heredadas
- T-PC3-02 dejó para esta tarea: `ConWSFE` sin cablear, texto de ARCA en `RechazoARCA.Error()`, `http.Client` por llamada, XML en rechazo/incierto (ver docs/tareas/T-PC3-02/04-revision.md). Límite efectivo T-PC3-10 (AUTONOMO.md).

## Decisiones tomadas en la tarea
- (ninguna)

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-11 | Claude Code (autónomo) | F0 | Rama creada. |
| 2026-12-11 | Claude Code (autónomo) | F1-F2 | Análisis, plan; abogado del diablo: CAMBIOS (8 puntos) → plan v2 (sin error_codigo, RechazadaARCA mínimo, incidentes bloquean serie) |
