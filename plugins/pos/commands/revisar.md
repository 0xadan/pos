---
description: "Revisión multiagente de los cambios (de una tarea, del working tree o de un rango git) con los revisores especialistas que correspondan según la matriz — dinero, datos, pagos, fiscal, seguridad, caja y alcance."
argument-hint: "[<ID de la tarea> | <rango git, ej. main..HEAD>] (vacío = cambios sin commitear)"
---
<!-- GENERADO por scripts/agentes/generar.py desde .agents/flujos/revisar.md. No editar a mano: editá la fuente y regenerá. -->

> En Claude Code vos sos el **orquestador** (`.agents/roles/orquestador.md`). Delegá en los subagentes del plugin `pos` (analista-requisitos, arquitecto, qa-pruebas, dev-backend, dev-frontend, revisores, verificador, documentador) con la herramienta de subagentes; los revisores de F4 pueden ir en paralelo.

# Revisar $ARGUMENTS

1. Determiná qué revisar:
   - Un ID de tarea → el diff desde el commit base de `docs/tareas/<ID>/ESTADO.md`.
   - Un rango git → ese rango.
   - Vacío → `git diff HEAD` (cambios sin commitear).
2. `git diff --name-only …` y aplicá la matriz de `.agents/ORQUESTADOR.md` §6. Siempre `revisor-alcance` (si hay tarea) y `revisor-seguridad` si hay algo de `shared`, `cmd`, `scripts` o config.
3. Lanzá los revisores (en paralelo si tu herramienta puede; si no, secuencial con `▶ Rol:`). A cada uno: el diff, el plan si existe, su checklist. No le pases tu opinión.
4. Consolidá en una tabla: severidad, archivo:línea, regla, propuesta, revisor. Si hay tarea, guardalo en `docs/tareas/<ID>/04-revision.md`.
5. Mostrá el resultado y preguntá si corrijo los BLOQUEANTE/IMPORTANTE (en el flujo `tarea` se corrigen sin preguntar).
