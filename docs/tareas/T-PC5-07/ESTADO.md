# Estado — T-PC5-07 Mermas y consumo interno

| Campo | Valor |
| :--- | :--- |
| Fase actual | F7 — cerrada salvo [Frontend] |
| Próximo paso | la pantalla (docs/tareas/FRONTEND-PENDIENTE.md). Migración 0043 integrada tras la 0042 |
| Plan aprobado | sí (Dueño delegado = el carril, decisiones conservadoras en 02-plan.md; sin subagentes) |
| Etapa | PC-5 |
| Modo | backend (nivel 4, carril c2) |
| Riesgo | normal (tabla nueva de solo agregado, costos en centavos; sin cobros ni fiscal) |
| Diseño | aprobado (Dueño, 2026-12-16) — 11 artboards, ../pos-rediseno/bocetos/T-PC5-07/ |
| Revisores | ninguno (sin subagentes). Si el Dueño quiere revisión: `/pos:revisar` |

## Decisiones tomadas (Dueño delegado)
- Solo Dueño (rutas vedadas al Cajero, muestran costos); sin PIN (no está en RN-21); sin turno obligatorio; no descuenta stock (RN-05).
- Migración 0043 reservada. Para probar en local se usaron archivos 0040–0042 vacíos, ya borrados.

## Bitácora
| Fecha | Agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-15 | Claude Code (c2) | F0–F7 | Dominio, SQLite, servicio, HTTP, 3 pruebas HTTP; contabilidad y permisos verdes |
