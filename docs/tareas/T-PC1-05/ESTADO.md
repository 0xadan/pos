# Estado — T-PC1-05 Catálogo y proveedores

| Campo | Valor |
| :--- | :--- |
| Fase actual | parte a cerrada; falta parte b |
| Próximo paso | parte b desde F3: qa-pruebas (códigos de barras y proveedores). Antes, preguntar si el precio de pack va al historial (06-cierre.md, pendiente 1) |
| Plan aprobado | sí (2026-11-30, con las resoluciones 1–14 de 02-plan.md) |
| Commit base | 8fb6c91e43d13b556fe0f95b372ed1e9f4355feb |
| Etapa | PC-1 |
| Marcas | ninguna |
| Revisores previstos | revisor-alcance, verificador, revisor-datos, revisor-dinero, revisor-seguridad (a confirmar en F2) |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- Dueño 2026-11-30: rubros Almacén, Fiambrería, Panadería y Verdulería; una categoría homónima en cada uno más "General" en Almacén.
- Dueño: genéricos 01–06 con margen estimado 30% (3000 pb) provisorio. Rubros: 01 Fiambrería; 02, 03 Panadería; 04 Verdulería; 05, 06 Almacén.
- Dueño: `referencia` opcional.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-11-30 | Claude Code | F0 | Inicio. T-PC1-01 a 04 tildadas; árbol limpio. |
| 2026-11-30 | Claude Code | F1 | 01-analisis.md (resumen del analista). Parada por 3 preguntas. |
| 2026-11-30 | Claude Code | F2 | Preguntas respondidas; arranca el plan. |
| 2026-11-30 | Claude Code | F2 | 02-plan.md completo. Parada 1. |
| 2026-11-30 | Claude Code | F3 | Plan aprobado por el Dueño. Empieza parte a. |
| 2026-11-30 | dev-backend | F3 | Parte a implementada (retomada después del corte por límite de uso). `make test` y `make lint` en verde. Bitácora en 03-implementacion.md. |
| 2026-11-30 | Claude Code | F4 | Parte a implementada (make test y lint en verde). Arranca la revisión. |
| 2026-11-30 | Claude Code | F4 | Alcance: 1 IMPORTANTE (falta_dueno no mira pin_hash). Dinero: 1 IMPORTANTE (CambiarPrecios pisa el costo). Faltan datos y seguridad. |
| 2026-11-30 | dev-backend | F3 | Correcciones de la revisión de la parte a, ronda 1 (hallazgos 1, 2 y 4–8), con la prueba en rojo primero. `make test` y `make lint` en verde. |
| 2026-11-30 | Claude Code | F5 | Revisión cerrada en 2 rondas. |
| 2026-11-30 | Claude Code | F7 | Parte a verificada y documentada. Parada 2. |
| 2026-11-30 | Claude Code | F7 | Dueño aprobó. Commit de la parte a, sin tildar. |
