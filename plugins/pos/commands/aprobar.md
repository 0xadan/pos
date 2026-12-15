---
description: "Muestra juntos los planes que la corrida autónoma dejó esperando al Dueño (nivel 2) y las tareas bloqueadas con una pregunta, anota sus respuestas y las devuelve a la cola."
argument-hint: (vacío = todo lo que espera; o un ID)
---
<!-- GENERADO por scripts/agentes/generar.py desde .agents/flujos/aprobar.md. No editar a mano: editá la fuente y regenerá. -->

> En Claude Code vos sos el **orquestador** (`.agents/roles/orquestador.md`). Delegá en los subagentes del plugin `pos` (analista-requisitos, arquitecto, qa-pruebas, dev-backend, dev-frontend, revisores, verificador, documentador) con la herramienta de subagentes; los revisores de F4 pueden ir en paralelo.

# Aprobar lo que espera al Dueño $ARGUMENTS

1. `python3 scripts/agentes/cola.py estado` y `scripts/agentes/carril.sh estado`: las líneas `bloqueada: <ID> — plan para aprobar` son planes; las demás `bloqueada:` traen una pregunta.
2. Para cada **plan** (rama `tarea/<ID>`; leé sin cambiar de rama: `git show tarea/<ID>:docs/tareas/<ID>/02-plan.md` y `…/01-analisis.md`):
   - Resumen de 10 a 15 líneas: qué va a poder hacer el Dueño, archivos y pruebas, el contrato de la API si es modo backend, riesgo, huecos y la opción que tomó el analista.
   - Si son varios, mostralos todos y preguntá una vez: aprobar todos, aprobar algunos o cambiar algo.
3. Para cada **pregunta**: mostrala con sus opciones y la que recomienda el agente (está en `ESTADO.md` de la rama).
4. Con cada respuesta, en un worktree limpio o con `git switch tarea/<ID>` si el árbol principal está limpio y no hay corrida usando esa rama:
   - Plan aprobado: `ESTADO.md` → `Plan aprobado: sí (Dueño, <fecha>)` y fase `F2 — plan aprobado`; `02-plan.md` → `Estado: aprobado (<fecha>)`.
   - Cambios pedidos: anotalos en `ESTADO.md` → «Decisiones tomadas en la tarea»; el plan se rehace en la próxima iteración.
   - Respuesta a una pregunta: en `ESTADO.md` → «Decisiones tomadas en la tarea», con la marca `(Dueño)`.
   - Commit en la rama: `<ID>: plan aprobado por el Dueño` (o `<ID>: decisión del Dueño`). Volvé a `main`.
5. `python3 scripts/agentes/cola.py desbloquear <ID>` por cada una resuelta. Si la corrida terminó (`make autonomo-estado` dice TERMINADO o no hay carriles corriendo), avisá que sigue con `make autonomo`.
6. Lo que el Dueño no quiera decidir ahora queda bloqueado: no frena al resto.
