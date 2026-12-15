# Estado — T-PC4-07 Antigüedad del fiado y saldo vencido

| Campo | Valor |
| :--- | :--- |
| Fase actual | F2 cerrada — plan aprobado; esperando la migración 0035 de T-PC4-02 antes de F3 |
| Próximo paso | Cuando T-PC4-02 integre en main (migración 0035), `git merge main` en tarea/T-PC4-07 y arrancar F3 (qa-pruebas primero) según 02-plan.md. Si T-PC4-02 no usa 0035, liberar la 0036 y reservar el número contiguo |
| Plan aprobado | sí (Dueño delegado, vuelta 2; abogado del diablo: 10 cambios aplicados) |
| Commit base | 7066a0f7894a6bab3c3e80e8751ea6567143eb0e |
| Etapa | PC-4 |
| Marcas | [Frontend] pendiente (modo backend) |
| Modo | backend |
| Riesgo | alto |
| Diseño | no aplica (modo backend) |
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
