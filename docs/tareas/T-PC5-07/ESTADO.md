# Estado — T-PC5-07 Mermas y consumo interno

| Campo | Valor |
| :--- | :--- |
| Fase actual | F2 — plan de pantalla (modo frontend) |
| Próximo paso | aprobar el plan de pantalla (Dueño delegado) y seguir con la tanda 1 (backend `pesable`) |
| Commit base | 79da1fffdd64bb65ff66bc7d89aacb2ead08ceea |
| Plan aprobado | sí (Dueño delegado = el carril, decisiones conservadoras en 02-plan.md; sin subagentes) |
| Etapa | PC-5 |
| Modo | frontend (nivel 4, carril c2; backend antes: nivel 4) |
| Riesgo | normal (tabla nueva de solo agregado, costos en centavos; sin cobros ni fiscal) |
| Diseño | aprobado (Dueño, 2026-12-16) — 11 artboards, ../pos-rediseno/bocetos/T-PC5-07/; referencia para programar y comparar: ../pos-rediseno/almacen/project/ (estilo Almacén, mismo nombre) |
| Revisores | ninguno (sin subagentes). Si el Dueño quiere revisión: `/pos:revisar` |

## Decisiones tomadas (Dueño delegado)
- Solo Dueño (rutas vedadas al Cajero, muestran costos); sin PIN (no está en RN-21); sin turno obligatorio; no descuenta stock (RN-05).
- Migración 0043 reservada. Para probar en local se usaron archivos 0040–0042 vacíos, ya borrados.

## Bitácora
| Fecha | Agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-15 | Claude Code (c2) | F0–F7 | Dominio, SQLite, servicio, HTTP, 3 pruebas HTTP; contabilidad y permisos verdes |
| 2026-12-17 | Claude Code (carril c2, motor claude) | F2 | Retomada en modo frontend; CI de main verde; zona pantalla-mermas tomada; caja la tiene T-PC5-01 (tanda 3 espera) |
