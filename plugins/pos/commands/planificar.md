---
description: "Fases de contexto, análisis y plan de una tarea, terminando en la parada de aprobación del plan. No escribe código."
argument-hint: "<ID de la tarea>"
---
<!-- GENERADO por scripts/agentes/generar.py desde .agents/flujos/planificar.md. No editar a mano: editá la fuente y regenerá. -->

> En Claude Code vos sos el **orquestador** (`.agents/roles/orquestador.md`). Delegá en los subagentes del plugin `pos` (analista-requisitos, arquitecto, qa-pruebas, dev-backend, dev-frontend, revisores, verificador, documentador) con la herramienta de subagentes; los revisores de F4 pueden ir en paralelo.

# Planificar $ARGUMENTS

1. F0 y F1 de `.agents/ORQUESTADOR.md` (si `01-analisis.md` ya existe y está vigente, reutilizalo).
2. F2: `arquitecto` + `qa-pruebas` → `docs/tareas/$ARGUMENTS/02-plan.md`.
3. **🛑 Resumen del plan (archivos + pruebas, 10–25 líneas) y "¿Lo apruebo así o cambiamos algo?".**
4. Con la aprobación, anotá en `ESTADO.md`: `plan aprobado: sí (fecha)` y `fase: F3 — lista para implementar`. Si pide cambios, ajustá el plan y volvé a preguntar.
5. No implementes en este flujo: para eso está `implementar` o `tarea`.
