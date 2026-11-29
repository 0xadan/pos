---
description: "Solo la fase de análisis de una tarea — requisitos en alcance, escenarios, CP, reglas y huecos — sin planificar ni programar. Útil para revisar una tarea antes de decidir encararla."
argument-hint: "<ID de la tarea>"
---
<!-- GENERADO por scripts/agentes/generar.py desde .agents/flujos/analizar.md. No editar a mano: editá la fuente y regenerá. -->

> En Claude Code vos sos el **orquestador** (`.agents/roles/orquestador.md`). Delegá en los subagentes del plugin `pos` (analista-requisitos, arquitecto, qa-pruebas, dev-backend, dev-frontend, revisores, verificador, documentador) con la herramienta de subagentes; los revisores de F4 pueden ir en paralelo.

# Analizar $ARGUMENTS

1. F0 de `.agents/ORQUESTADOR.md` (contexto, sin exigir `git status` limpio).
2. Delegá en `analista-requisitos` (y en `investigador-apis` si aplica). Salida: `docs/tareas/$ARGUMENTS/01-analisis.md` y `ESTADO.md` con `fase: F1 — análisis hecho`.
3. Mostrá al Dueño: alcance en 5 líneas, fuera de alcance, y las preguntas (con opciones y tu recomendación).
4. No sigas a F2 salvo que lo pida.
