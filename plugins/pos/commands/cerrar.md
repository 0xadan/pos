---
description: "Cierra una tarea verificada — documentación (CHANGELOG, atajos, ADR), parada de aprobación, tilde en el plan y commit con el ID de la tarea."
argument-hint: "<ID de la tarea>"
---
<!-- GENERADO por scripts/agentes/generar.py desde .agents/flujos/cerrar.md. No editar a mano: editá la fuente y regenerá. -->

> En Claude Code vos sos el **orquestador** (`.agents/roles/orquestador.md`). Delegá en los subagentes del plugin `pos` (analista-requisitos, arquitecto, qa-pruebas, dev-backend, dev-frontend, revisores, verificador, documentador) con la herramienta de subagentes; los revisores de F4 pueden ir en paralelo.

# Cerrar $ARGUMENTS

1. Comprobá que `docs/tareas/$ARGUMENTS/05-verificacion.md` dice `LISTO PARA CERRAR` y que no hubo cambios de código después (`git diff` contra lo verificado). Si no, corré antes el flujo `verificar`.
2. F6: `documentador` → CHANGELOG, atajos, ADR/propuestas, `06-cierre.md`.
3. **🛑 Presentá:** qué se hizo (3–6 líneas), evidencia (números), pasos [Persona] pendientes, cómo probar a mano, mensaje de commit. **"¿Tildo la tarea y hago el commit?"**
4. Con el sí:
   - Tildá `- [ ] **$ARGUMENTS` → `- [x] **$ARGUMENTS` en `docs/PLAN_IMPLEMENTACION.md` (si queda un [Persona] pendiente, no tildes: anotá `cerrada salvo [Persona]`).
   - `git status`, `git add` de los archivos de la tarea y del registro.
   - `git commit -m "<mensaje aprobado>"`.
   - `ESTADO.md` → `fase: cerrada`, con el hash del commit.
5. No hagas `git push`. Sugerí el próximo paso (`siguiente`).
