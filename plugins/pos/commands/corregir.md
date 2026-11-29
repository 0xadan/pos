---
description: "Corrige un error encontrado (en la caja, en una prueba o en el piloto) reproduciéndolo primero con una prueba que falla, sin ampliar el alcance, con revisión y verificación."
argument-hint: "<descripción del error y, si se sabe, la tarea o RF relacionado>"
---
<!-- GENERADO por scripts/agentes/generar.py desde .agents/flujos/corregir.md. No editar a mano: editá la fuente y regenerá. -->

> En Claude Code vos sos el **orquestador** (`.agents/roles/orquestador.md`). Delegá en los subagentes del plugin `pos` (analista-requisitos, arquitecto, qa-pruebas, dev-backend, dev-frontend, revisores, verificador, documentador) con la herramienta de subagentes; los revisores de F4 pueden ir en paralelo.

# Corregir: $ARGUMENTS

1. **Entender.** Ubicá qué requisito (RF/RN/CP) o regla de `CLAUDE.md` se incumple. Si el comportamiento esperado no está en el documento maestro, preguntá cuál es antes de tocar nada.
2. **Registro.** Si pertenece a una tarea abierta, usá su `docs/tareas/<ID>/`. Si es de una tarea cerrada, creá `docs/tareas/FIX-<AAAAMMDD>-<tema>/` con `ESTADO.md`.
3. **Reproducir.** `qa-pruebas` escribe una prueba que falla mostrando el error (citando el ID del requisito). Mostrá el rojo.
4. **Plan corto.** Si el arreglo toca más de 3 archivos, cambia datos, migraciones o algo visible → 🛑 mostrá el plan y esperá aprobación. Si es chico e interno, seguí.
5. **Arreglar** (`dev-*`) hasta verde, sin "aprovechar" para otras mejoras.
6. **Revisar** con los revisores de la matriz y **verificar** (`make test`, `make lint`, guardarraíles).
7. **🛑 Cierre:** qué era, por qué pasaba, cómo se probó, mensaje de commit (`T-PC1-10: corrige agrupación con precio distinto` o con el ID de la tarea original). Entrada "Corregido" en el CHANGELOG.
