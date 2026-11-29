---
name: pos-verificar
description: "Verificación de la definición de terminado de una tarea — make test, make lint, make test-e2e, guardarraíles, trazabilidad de RF/CP y checklist — con evidencia en 05-verificacion.md. Se invoca a pedido: /pos-verificar (Antigravity), $pos-verificar (Codex)."
---
<!-- GENERADO por scripts/agentes/generar.py desde .agents/flujos/verificar.md. No editar a mano: editá la fuente y regenerá. -->

> **Argumento:** <ID de la tarea>. Es lo que el usuario escribió al invocar esta skill; donde dice `<argumento>`, usá ese valor. Si falta y hace falta, preguntalo (o usá `pos-siguiente`).

# Verificar <argumento>

1. Delegá en `verificador` (`.agents/roles/verificador.md`) con el ID y el commit base de `docs/tareas/<argumento>/ESTADO.md`.
2. Mostrá el veredicto: `LISTO PARA CERRAR` o `NO LISTO` con lo que falta, y el criterio manual para que el Dueño pruebe a mano.
3. Actualizá `ESTADO.md`.
