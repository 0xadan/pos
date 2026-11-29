---
description: "Verificación de la definición de terminado de una tarea — make test, make lint, make test-e2e, guardarraíles, trazabilidad de RF/CP y checklist — con evidencia en 05-verificacion.md."
argument-hint: "<ID de la tarea>"
---
<!-- GENERADO por scripts/agentes/generar.py desde .agents/flujos/verificar.md. No editar a mano: editá la fuente y regenerá. -->

> En Claude Code vos sos el **orquestador** (`.agents/roles/orquestador.md`). Delegá en los subagentes del plugin `pos` (analista-requisitos, arquitecto, qa-pruebas, dev-backend, dev-frontend, revisores, verificador, documentador) con la herramienta de subagentes; los revisores de F4 pueden ir en paralelo.

# Verificar $ARGUMENTS

1. Delegá en `verificador` (`.agents/roles/verificador.md`) con el ID y el commit base de `docs/tareas/$ARGUMENTS/ESTADO.md`.
2. Mostrá el veredicto: `LISTO PARA CERRAR` o `NO LISTO` con lo que falta, y el criterio manual para que el Dueño pruebe a mano.
3. Actualizá `ESTADO.md`.
