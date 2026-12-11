# Estado — T-PC3-03 Cola por CUIT + PV e idempotencia

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 — implementación (plan aprobado v2.1) |
| Próximo paso | F3: T1 hecha (migración 0019 verde, commit). T2 en curso (qa escribe pruebas dominio/adaptadores → dev). Luego T3 repo+Emisor, T4 manejador/cableado/CP-24. Ver 03-implementacion.md |
| Plan aprobado | sí (Dueño delegado, 2.ª consulta, plan v2.1) |
| Commit base | 52a3a2e8217da4f6c5361630cf88cc623de1ba2f |
| Etapa | PC-3 |
| Rama | tarea/T-PC3-03 |
| Riesgo | alto (fiscal, outbox) — abogado del diablo en Parada 1; revisor-pruebas en F4 |

## Preguntas abiertas
- (ninguna)

## Notas heredadas
- T-PC3-02 dejó para esta tarea: `ConWSFE` sin cablear, texto de ARCA en `RechazoARCA.Error()`, `http.Client` por llamada, XML en rechazo/incierto (ver docs/tareas/T-PC3-02/04-revision.md). Límite efectivo T-PC3-10 (AUTONOMO.md).

## Decisiones tomadas en la tarea
- (Dueño delegado) Sin columna `error_codigo`: rechazo usa `PendienteCAE→RechazadaARCA` (ya en 7.4); incidentes bloquean la serie y se resuelven en T-PC3-08 (pendiente del Dueño); triggers y UNIQUE(pago_id) como red de datos; sin auditoría de incidentes.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-11 | Claude Code (autónomo) | F0 | Rama creada. |
| 2026-12-11 | Claude Code (autónomo) | F1-F2 | Análisis, plan; abogado del diablo: CAMBIOS (8 puntos) → plan v2 (sin error_codigo, RechazadaARCA mínimo, incidentes bloquean serie) |
| 2026-12-11 | Claude Code (autónomo) | F2 | Dueño delegado: CAMBIOS (5) → v2.1 incorporado, aprobado |
