---
name: pos-revisar
description: "Revisión multiagente de los cambios (de una tarea, del working tree o de un rango git) con los revisores especialistas que correspondan según la matriz — dinero, datos, pagos, fiscal, seguridad, caja y alcance. Se invoca a pedido: /pos-revisar (Antigravity), $pos-revisar (Codex)."
---
<!-- GENERADO por scripts/agentes/generar.py desde .agents/flujos/revisar.md. No editar a mano: editá la fuente y regenerá. -->

> **Argumento:** [<ID de la tarea> | <rango git, ej. main..HEAD>] (vacío = cambios sin commitear). Es lo que el usuario escribió al invocar esta skill; donde dice `<argumento>`, usá ese valor. Si falta y hace falta, preguntalo (o usá `pos-siguiente`).

# Revisar <argumento>

1. Determiná qué revisar:
   - Un ID de tarea → el diff desde el commit base de `docs/tareas/<ID>/ESTADO.md`.
   - Un rango git → ese rango.
   - Vacío → `git diff HEAD` (cambios sin commitear).
2. `git diff --name-only …` y aplicá la matriz de `.agents/ORQUESTADOR.md` §6. Siempre `revisor-alcance` (si hay tarea) y `revisor-seguridad` si hay algo de `shared`, `cmd`, `scripts` o config.
3. Lanzá los revisores (en paralelo si tu herramienta puede; si no, secuencial con `▶ Rol:`). A cada uno: el diff, el plan si existe, su checklist. No le pases tu opinión.
4. Consolidá en una tabla: severidad, archivo:línea, regla, propuesta, revisor. Si hay tarea, guardalo en `docs/tareas/<ID>/04-revision.md`.
5. Mostrá el resultado y preguntá si corrijo los BLOQUEANTE/IMPORTANTE (en el flujo `tarea` se corrigen sin preguntar).
