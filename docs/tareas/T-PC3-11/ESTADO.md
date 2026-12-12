# Estado — T-PC3-11 Facturación automática de cobros recibidos

| Campo | Valor |
| :--- | :--- |
| Fase actual | F1 — análisis (en curso) |
| Próximo paso | Lanzar `analista-requisitos` → `01-analisis.md`; luego F2 (arquitecto + qa), Parada 1 con Dueño delegado + abogado del diablo (riesgo alto) |
| Plan aprobado | no |
| Commit base | 3665602 |
| Etapa | PC-3 |
| Marcas | ninguna (depende de T-PC2-09 cobros recibidos, T-PC2-07 vínculo, T-PC3-04 política, T-PC3-07 NC) |
| Revisores previstos | alcance, pruebas, fiscal, pagos, datos, dinero, seguridad, caja |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- (ninguna)

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-12 | Claude Code (autónomo) | F0 | Rama `tarea/T-PC3-11` desde `main` 3665602. Arrastres: no facturar cobros ya vinculados (ADR 0035), T-PC2-08 cerrada salvo [Persona] no bloquea. |
