# Estado — T-PC6-01 IA de listas de corredores

| Campo | Valor |
| :--- | :--- |
| Fase actual | F2 (pantalla) — plan de pantalla escrito, rama `tarea/T-PC6-01-pantalla`; Parada 1 APROBADA (Dueño delegado, 2026-12-18); en T1-T5 |
| Próximo paso | Parada 1 → T1..T5 de `02-plan-pantalla.md`. Antes: pantalla «Listas de corredores» cuando el Dueño pase a `modo: diseno`/`frontend` (ver `docs/tareas/FRONTEND-PENDIENTE.md`); propuesta 0042 espera al Dueño |
| Plan de pantalla | sí (Dueño delegado, 2026-12-18) |
| Plan aprobado | sí (Dueño delegado, 2.ª vuelta, 2026-12-15; abogado del diablo: 7 hallazgos aplicados o derivados a ideas.md) |
| Números | migración 0049 (provisoria), ADR 0067, propuesta 0042 |
| Commit base | 605c6593a8bf72c3f19620b183616379d00c57cc |
| Etapa | PC-6 |
| Marcas | ninguna |
| Modo | backend (nivel 4, autonomia.json) |
| Riesgo | alto |
| Diseño | aprobado (Dueño, 2026-12-16) — 29 artboards, ../pos-rediseno/bocetos/T-PC6-01/ |
| Revisores | alcance, datos, dinero, seguridad, pruebas (2 rondas, 14 mutaciones), rendimiento; verificador; Dueño delegado (plan y cierre) y abogado del diablo (plan) |

## Preguntas abiertas
- (ninguna; las 6 definiciones conservadoras de `01-analisis.md` quedan propuestas en `02-plan.md` para validación del Dueño delegado en Parada 1)

## Decisiones tomadas en la tarea
- Confirmar lista guarda cotizaciones en `lista_proveedor_carga` / `lista_proveedor_item` sin pisar `producto.costo_centavos` ni precios de venta (RN-17).
- PDF (`application/pdf`) + JPG/PNG directo a Gemini Interactions (`type: "document"` para PDF, `type: "image"` para JPG/PNG, ≤ 10 MiB, `store: false`), sin nuevas dependencias en `go.mod`.
- Historial conservado por `vigencia_desde`; comparación normalizada a costo unitario en `shared/dinero` (`unidades_por_pack`).
- Tope diario y registro solo agregado en `lectura_lista*`; archivos pendientes en `<POS_DIR_DATOS>/listas/pendientes/` (0600, purga 24 h, fuera del backup).
- Campo `cantidad` no requerido en listas de corredores; propuesta al maestro prevista en F6.
- Riesgo clasificado como **alto** (§6 del orquestador: migración nueva, dinero en `shared/dinero`, permisos e IA externa con datos hostiles): derivada a `solo-claude` al cerrar F2.

## Bitácora
| Fecha | Herramienta / agente | Fase | Nota |
| :--- | :--- | :--- | :--- |
| 2026-12-15 | Antigravity (`agy`, carril `c3`) | F0 | Inicio en `tarea/T-PC6-01` desde `605c659` (modo backend, nivel 4) |
| 2026-12-15 | Antigravity (`agy`, `analista-requisitos` + `investigador-apis`) | F1 | `01-analisis.md` listo; verificado Gemini Interactions `type:"document"` para PDF |
| 2026-12-15 | Antigravity (`agy`, `arquitecto` + `qa-pruebas`) | F2 | `02-plan.md` listo con contrato de API completo y plan de pruebas por tandas; `Riesgo: alto` → `cola.py solo-claude T-PC6-01` |
| 2026-12-15 | Claude Code (`claude`, carril `c3`) | F2 | Parada 1: delegado CAMBIOS (5) + abogado del diablo (7 hallazgos) → plan corregido («Cambios de la Parada 1») → delegado APROBADO |
| 2026-12-16 | Claude Code (`claude`, `dev-backend`) | F3 | Tanda 1 b8045ce + tanda 2 0b0ff23; make test y make lint en verde |
| 2026-12-16 | Claude Code (`claude`, 6 revisores) | F4 | Ronda 1: 1 bloqueante + 4 importantes → abb00b9; ronda 2 limpia |
| 2026-12-16 | Claude Code (`claude`, carril `c3`) | F5–F7 | Verificación e337479 en verde; Parada 2: Dueño delegado APROBADO; cerrada salvo [Frontend] |
