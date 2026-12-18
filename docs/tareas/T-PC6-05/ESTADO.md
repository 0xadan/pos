# Estado — T-PC6-05 Vencimientos y precios desactualizados

| Campo | Valor |
| :--- | :--- |
| Fase actual | F2 — plan de pantalla aprobado (Dueño delegado); F3 tanda 1 |
| Próximo paso | Pantalla (modo diseño/frontend): ver entrada T-PC6-05 en docs/tareas/FRONTEND-PENDIENTE.md |
| Plan aprobado | sí (Dueño delegado, 2026-12-18, plan de pantalla) |
| Commit base | 5b4bf5e3dc68adbb364bbb5120800b172356e2a1 |
| Etapa | PC-6 |
| Marcas | ninguna |
| Modo | frontend · nivel 4, carril c2, motor claude · rama tarea/T-PC6-05-pantalla |
| Riesgo | alto (migración) |
| Diseño | aprobado (Dueño, 2026-12-16) — 14 artboards, ../pos-rediseno/bocetos/T-PC6-05/ |
| Revisores | revisor-alcance, revisor-datos, revisor-seguridad, revisor-pruebas (8 mutaciones), verificador; Dueño delegado + abogado del diablo |

## Preguntas abiertas
- (ninguna)

## Decisiones tomadas en la tarea
- Huecos 1–9 con la opción conservadora del análisis (Dueño delegado). La nota de vencimiento tiene el mismo permiso que editar el producto (Cajero y Dueño), sin PIN; la lista de desactualizados es solo del Dueño (Dueño delegado, ronda 1: CAMBIOS → aplicado).
- Migración provisoria 0050 (la renumera `carril.sh integrar`).

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-16 | Claude Code (motor claude, carril c2) | F0 | Inicio en modo autónomo |
| 2026-12-16 | Claude Code / analista-requisitos | F1 | 01-analisis.md: 9 huecos, todos con opción conservadora, ninguno bloqueante |
| 2026-12-16 | arquitecto | F2 | 02-plan.md; riesgo alto por migración |
| 2026-12-16 | Dueño delegado + abogado del diablo (fable) | Parada 1 | Ronda 1: CAMBIOS (permiso de la nota) / abogado APROBADO con 3 observaciones; ronda 2: APROBADO |
| 2026-12-16 | qa-pruebas + dev-backend | F3 | Tandas 1 y 2 en verde (catalogo, shared, migrations) |
| 2026-12-16 | revisores alcance, datos, seguridad, pruebas | F4 | Sin BLOQUEANTE ni IMPORTANTE; MENOR corregidos (updated_at en la nota, 2 pruebas) |
| 2026-12-16 | verificador + documentador | F5–F6 | make test (101 paquetes Go, 3669 Vitest, 71 Python) y make lint en verde; trazabilidad 3/3; CHANGELOG y FRONTEND-PENDIENTE |
| 2026-12-16 | Dueño delegado (fable) | Parada 2 | APROBADO; queda sin tildar (salvo [Frontend]); integrar con carril.sh |
