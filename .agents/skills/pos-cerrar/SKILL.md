---
name: pos-cerrar
description: "Cierra una tarea verificada — documentación (CHANGELOG, atajos, ADR), parada de aprobación, tilde en el plan y commit con el ID de la tarea. Se invoca a pedido: /pos-cerrar (Antigravity), $pos-cerrar (Codex)."
---
<!-- GENERADO por scripts/agentes/generar.py desde .agents/flujos/cerrar.md. No editar a mano: editá la fuente y regenerá. -->

> **Argumento:** <ID de la tarea>. Es lo que el usuario escribió al invocar esta skill; donde dice `<argumento>`, usá ese valor. Si falta y hace falta, preguntalo (o usá `pos-siguiente`).

# Cerrar <argumento>

1. Comprobá que `docs/tareas/<argumento>/05-verificacion.md` dice `LISTO PARA CERRAR` y que no hubo cambios de código después (`git diff` contra lo verificado). Si no, corré antes el flujo `verificar`.
2. F6: `documentador` → CHANGELOG, atajos, ADR/propuestas, `06-cierre.md`.
3. **🛑 Presentá:** qué se hizo (3–6 líneas), evidencia (números), pasos [Persona] pendientes, cómo probar a mano, mensaje de commit. **"¿Tildo la tarea y hago el commit?"**
4. Con el sí:
   - Tildá `- [ ] **<argumento>` → `- [x] **<argumento>` en `docs/PLAN_IMPLEMENTACION.md` (si queda un [Persona] pendiente, no tildes: anotá `cerrada salvo [Persona]`).
   - `git status`, `git add` de los archivos de la tarea y del registro.
   - `git commit -m "<mensaje aprobado>"`.
   - `ESTADO.md` → `fase: cerrada`, con el hash del commit.
5. No hagas `git push`. Sugerí el próximo paso (`siguiente`).
