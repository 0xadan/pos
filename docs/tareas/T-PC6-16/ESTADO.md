# Estado — T-PC6-16 Homologación separada de producción

| Campo | Valor |
| :--- | :--- |
| Fase actual | F7 — cerrada |
| Próximo paso | Ninguno (sin pantalla ni [Persona]; tildada en el plan). Sigue T-PC6-17 (instalador) |
| Plan aprobado | sí (Dueño delegado, 2026-12-15, 2 vueltas; abogado del diablo: VentaConfirmada pendiente cuenta como no virgen) |
| Commit base | 724fa2b39a11261136b710857cad0b70b0c5dd25 |
| Etapa | PC-6 |
| Marcas | ninguna |
| Modo | backend (nivel 4) |
| Riesgo | alto (migración y fiscal) |
| Diseño | no aplica (sin pantalla: solo arranque) |
| Revisores | alcance, datos, fiscal, seguridad, pruebas (2 rondas, 9 mutaciones, 1 viva en ronda 1 → corregida); verificador; cierre: Dueño delegado APROBADO |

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
| 2026-12-15 | Claude Code (motor claude, carril c1) | F3 | Dos tandas en verde; make test y make lint en verde |
| 2026-12-15 | Claude Code (motor claude, carril c1) | F4 | Ronda 1: IMPORTANTE fiscal (cobros/intentos pendientes) y BLOQUEANTE de pruebas (orden del arranque) corregidos; ronda 2 resuelta |
| 2026-12-16 | Claude Code (motor claude, carril c1) | F5–F7 | Verificación verde; Dueño delegado APROBADO; tildada (sin pantalla) |
