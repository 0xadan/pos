---
name: verificar
description: Verificación de la definición de terminado de una tarea — make test, make lint, make test-e2e, guardarraíles, trazabilidad de RF/CP y checklist — con evidencia en 05-verificacion.md.
argumento: "<ID de la tarea>"
---

# Verificar {{ARGUMENTOS}}

1. Delegá en `verificador` (`.agents/roles/verificador.md`) con el ID y el commit base de `docs/tareas/{{ARGUMENTOS}}/ESTADO.md`.
2. Mostrá el veredicto: `LISTO PARA CERRAR` o `NO LISTO` con lo que falta, y el criterio manual para que el Dueño pruebe a mano.
3. Actualizá `ESTADO.md`.
