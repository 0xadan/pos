# Estado — T-PC6-16 Homologación separada de producción

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 — implementación |
| Próximo paso | Tandas 1 (dominio) y 2 (integración): qa-pruebas → dev-backend |
| Plan aprobado | sí (Dueño delegado, 2026-12-15, 2 vueltas; abogado del diablo: VentaConfirmada pendiente cuenta como no virgen) |
| Commit base | 724fa2b39a11261136b710857cad0b70b0c5dd25 |
| Etapa | PC-6 |
| Marcas | ninguna |
| Modo | backend (nivel 4) |
| Riesgo | alto (migración y fiscal) |
| Diseño | no aplica (sin pantalla: solo arranque) |
| Revisores previstos | alcance, datos, fiscal, seguridad, pruebas, verificador |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- Ver «Huecos» de 01-analisis.md (Dueño delegado).
- Reservas: ADR 0066, migración 0046 (provisoria).
- Límite conocido para el ADR: datos de prueba sin rastro fiscal (efectivo, fiado, cobros sin facturar) se podrían facturar a mano en producción; ampliarlo es alcance nuevo → docs/ideas.md.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-15 | Claude Code (motor claude, carril c1) | F0–F2 | Análisis y plan por el orquestador (modo B), con el código a la vista |
| 2026-12-15 | Claude Code (motor claude, carril c1) | F2 | Dueño delegado APROBADO (ronda 2) tras CAMBIOS del abogado del diablo |
