# Estado — T-PC6-21 Modelos de etiqueta del Dueño

| Campo | Valor |
| :--- | :--- |
| Fase actual | F3 — implementación (tandas 1-2 backend hechas; tanda 3 pantalla próxima) |
| Próximo paso | F3 tanda 3 (selector en ColaEtiquetas) y 4 (modales de modelos); después ADR 0077 (reservado), CHANGELOG, CLAUDE.md Hardware, F4 |
| Plan aprobado | sí (Dueño delegado, 2.ª vuelta, 2026-12-18; abogado del diablo aplicado) |
| Commit base | 96f3c7203c58fef6bfcaa9655be714e5122512b5 |
| Etapa | PC-6 |
| Marcas | ninguna (tarea nueva, backend + pantalla; antes de T-PC6-08) |
| Modo | frontend (carril c2, motor claude) |
| Riesgo | alto (migración, SVG de afuera) |
| Diseño | aprobado (Dueño delegado, 2026-12-18; boceto en ../pos-rediseno/bocetos/T-PC6-21/) |
| Revisores previstos | alcance, datos, seguridad, caja, pruebas, disenador |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- (ninguna)

## Hecho
- Tandas 1-2 (backend): dominio, validador SVG, migración 0059 (provisoria), repo, servicio, HTTP, permisos, golden `testdata/escpos/etiqueta-modelo.bin`. Pruebas de catalogo, hardware, permisos y migraciones en verde (2026-12-18).

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-18 | Claude Code (carril c2, motor claude) | F0 | Inicio |
