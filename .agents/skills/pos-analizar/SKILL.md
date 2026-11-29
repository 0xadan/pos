---
name: pos-analizar
description: "Solo la fase de análisis de una tarea — requisitos en alcance, escenarios, CP, reglas y huecos — sin planificar ni programar. Útil para revisar una tarea antes de decidir encararla. Se invoca a pedido: /pos-analizar (Antigravity), $pos-analizar (Codex)."
---
<!-- GENERADO por scripts/agentes/generar.py desde .agents/flujos/analizar.md. No editar a mano: editá la fuente y regenerá. -->

> **Argumento:** <ID de la tarea>. Es lo que el usuario escribió al invocar esta skill; donde dice `<argumento>`, usá ese valor. Si falta y hace falta, preguntalo (o usá `pos-siguiente`).

# Analizar <argumento>

1. F0 de `.agents/ORQUESTADOR.md` (contexto, sin exigir `git status` limpio).
2. Delegá en `analista-requisitos` (y en `investigador-apis` si aplica). Salida: `docs/tareas/<argumento>/01-analisis.md` y `ESTADO.md` con `fase: F1 — análisis hecho`.
3. Mostrá al Dueño: alcance en 5 líneas, fuera de alcance, y las preguntas (con opciones y tu recomendación).
4. No sigas a F2 salvo que lo pida.
