---
name: analizar
description: Solo la fase de análisis de una tarea — requisitos en alcance, escenarios, CP, reglas y huecos — sin planificar ni programar. Útil para revisar una tarea antes de decidir encararla.
argumento: "<ID de la tarea>"
---

# Analizar {{ARGUMENTOS}}

1. F0 de `.agents/ORQUESTADOR.md` (contexto, sin exigir `git status` limpio).
2. Delegá en `analista-requisitos` (y en `investigador-apis` si aplica). Salida: `docs/tareas/{{ARGUMENTOS}}/01-analisis.md` y `ESTADO.md` con `fase: F1 — análisis hecho`.
3. Mostrá al Dueño: alcance en 5 líneas, fuera de alcance, y las preguntas (con opciones y tu recomendación).
4. No sigas a F2 salvo que lo pida.
