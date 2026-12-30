---
description: "Retoma una tarea que quedó a medias (en esta u otra herramienta o agente) leyendo su registro en docs/tareas/<ID>/ESTADO.md y continúa desde el próximo paso."
argument-hint: "<ID de la tarea>"
---
<!-- GENERADO por scripts/agentes/generar.py desde .agents/flujos/retomar.md. No editar a mano: editá la fuente y regenerá. -->

> En Claude Code vos sos el **orquestador** (`.agents/roles/orquestador.md`). Delegá en los subagentes del plugin `pos` (analista-requisitos, arquitecto, qa-pruebas, dev-backend, dev-frontend, revisores, verificador, documentador) con la herramienta de subagentes; los revisores de F4 pueden ir en paralelo.

# Retomar $ARGUMENTS

1. Leé `docs/tareas/$ARGUMENTS/ESTADO.md` y después solo lo que haga falta para la fase en curso: el archivo de la fase anterior en esa carpeta y el archivo de esa fase en `.agents/fases/` (el índice está en `.agents/ORQUESTADOR.md` §5).
2. Comprobá que el árbol coincide con el estado:
   - `git log --oneline <commit-base>..HEAD` y `git status`.
   - Si `ESTADO.md` dice F3 o posterior, corré `make test` para ver dónde está.
   - Si algo no coincide (archivos que el estado no menciona, pruebas que no deberían fallar), contalo y preguntá antes de seguir.
3. Agregá una línea a la bitácora de `ESTADO.md`: fecha, herramienta/agente, fase retomada.
4. Si la fase era una parada (plan o cierre esperando aprobación), volvé a mostrar el resumen y repetí la pregunta.
5. Si no, seguí el flujo `tarea` desde "Próximo paso".
