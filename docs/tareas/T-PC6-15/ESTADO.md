# Estado — T-PC6-15 Cobro de cuenta corriente sin pagos dobles

| Campo | Valor |
| :--- | :--- |
| Fase actual | F7 — cerrada salvo [Frontend] |
| Próximo paso | ninguno: la pantalla de Alt+W manda `clave_solicitud` (FRONTEND-PENDIENTE.md) |
| Plan aprobado | sí (Dueño delegado, 2026-12-15) |
| Commit base | 605c659 |
| Etapa | PC-6 |
| Marcas | ninguna |
| Modo | backend (nivel 4) |
| Riesgo | alto (cobros, migración) |
| Diseño | aprobado (Dueño, 2026-12-16) — 8 artboards, ../pos-rediseno/bocetos/T-PC6-15/ |
| Revisores | alcance, datos, pagos, dinero, fiscal, pruebas (2 rondas, 0 importantes) |
| Cierre | APROBADO (Dueño delegado, 2026-12-15) |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- F1 y F2 los hizo la sesión principal (modo B); los revisores, el delegado y el abogado del diablo van como subagentes.
- Clave opcional hasta que la pantalla la mande; después, obligatoria (Dueño delegado).
- Abogado del diablo, 1 cambio aplicado: la clave es por cobro sin resolver, no por apertura del modal. También: la clave se busca antes de «fiado habilitado».

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-15 | Claude Code (motor claude), carril c4 | F0–F2 | Inicio, análisis y plan |
| 2026-12-15 | Claude Code (motor claude), carril c4 | F3 | Servicio, migración 0046, HTTP, ADR 0062 y propuesta 0040 |
| 2026-12-15 | Claude Code (motor claude), carril c4 | F4–F7 | Revisión 2 rondas, verificación, cierre aprobado |
