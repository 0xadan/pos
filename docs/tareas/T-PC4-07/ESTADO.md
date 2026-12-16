# Estado — T-PC4-07 Antigüedad del fiado y saldo vencido

| Campo | Valor |
| :--- | :--- |
| Fase actual | F7 — cerrada salvo [Frontend] (Dueño delegado) |
| Próximo paso | Pantalla diferida: ver docs/tareas/FRONTEND-PENDIENTE.md (T-PC4-07) |
| Plan aprobado | sí (Dueño delegado, vuelta 2; abogado del diablo: 10 cambios aplicados) |
| Commit base | 7066a0f7894a6bab3c3e80e8751ea6567143eb0e |
| Etapa | PC-4 |
| Marcas | [Frontend] pendiente (modo backend) |
| Modo | backend |
| Riesgo | alto |
| Diseño | aprobado (Dueño, 2026-12-15) — 11 artboards en ../pos-rediseno/bocetos/T-PC4-07/ |
| Revisores previstos | revisor-alcance, revisor-datos, revisor-dinero, revisor-pruebas, verificador |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- (ninguna)

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-14 | Claude Code (carril c2) | F0 | Inicio; T-PC4-02 y T-PC4-03 sin tildar (no son dependencia declarada de esta tarea) |
| 2026-12-14 | Claude Code (carril c2) | F1-F2 | Análisis, plan y aprobación delegada hecha. Bloqueo: el runner exige migraciones contiguas y la 0035 (T-PC4-02) no está en main |
| 2026-12-15 | Claude Code (carril c1) | F3-F7 | Pruebas, backend, revisión (1 ronda), docs, make test/lint verdes; integrada |
