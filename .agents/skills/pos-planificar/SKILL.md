---
name: pos-planificar
description: "Fases de contexto, análisis y plan de una tarea, terminando en la parada de aprobación del plan. No escribe código. Se invoca a pedido: /pos-planificar (Antigravity), $pos-planificar (Codex)."
---
<!-- GENERADO por scripts/agentes/generar.py desde .agents/flujos/planificar.md. No editar a mano: editá la fuente y regenerá. -->

> **Argumento:** <ID de la tarea>. Es lo que el usuario escribió al invocar esta skill; donde dice `<argumento>`, usá ese valor. Si falta y hace falta, preguntalo (o usá `pos-siguiente`).

# Planificar <argumento>

1. F0 y F1 de `.agents/ORQUESTADOR.md` (si `01-analisis.md` ya existe y está vigente, reutilizalo).
2. F2: `arquitecto` + `qa-pruebas` → `docs/tareas/<argumento>/02-plan.md`.
3. **🛑 Resumen del plan (archivos + pruebas, 10–25 líneas) y "¿Lo apruebo así o cambiamos algo?".**
4. Con la aprobación, anotá en `ESTADO.md`: `plan aprobado: sí (fecha)` y `fase: F3 — lista para implementar`. Si pide cambios, ajustá el plan y volvé a preguntar.
5. No implementes en este flujo: para eso está `implementar` o `tarea`.
