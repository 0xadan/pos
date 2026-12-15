---
description: "Trabaja una tarea completa del plan (T-PC1-05, T-PC2-03…) con el protocolo multiagente — contexto, análisis, plan con aprobación, pruebas primero, implementación, revisión, verificación, documentación y cierre con aprobación."
argument-hint: "<ID de la tarea, ej. T-PC1-05>"
---
<!-- GENERADO por scripts/agentes/generar.py desde .agents/flujos/tarea.md. No editar a mano: editá la fuente y regenerá. -->

> En Claude Code vos sos el **orquestador** (`.agents/roles/orquestador.md`). Delegá en los subagentes del plugin `pos` (analista-requisitos, arquitecto, qa-pruebas, dev-backend, dev-frontend, revisores, verificador, documentador) con la herramienta de subagentes; los revisores de F4 pueden ir en paralelo.

# Trabajar la tarea $ARGUMENTS

Sos el **orquestador** (`.agents/roles/orquestador.md`). Seguí `.agents/ORQUESTADOR.md` completo, fase por fase.

Si no se indicó una tarea, corré `python3 scripts/agentes/estado.py`, proponé la primera no tildada y preguntá si arrancamos con esa.

**Modo:** corré `python3 scripts/agentes/autonomia.py valor modo`. Si dice `backend`, aplicá `.agents/ORQUESTADOR.md` §12.2 en cada fase (sin pantalla, contrato de la API en el plan, e2e solo si cambia un contrato que ya existía, cierre `cerrada salvo [Frontend]` con su entrada en `docs/tareas/FRONTEND-PENDIENTE.md`) y anotá el modo en `ESTADO.md`.

## Pasos
1. **F0 Contexto** — Leé `CLAUDE.md`, la entrada de $ARGUMENTS en `docs/PLAN_IMPLEMENTACION.md` y todas las secciones del documento maestro que cita (`python3 scripts/agentes/estado.py --tarea $ARGUMENTS` te da la lista de IDs). Verificá dependencias, `[Bloquea]`, `[Persona]` y `git status`. Creá `docs/tareas/$ARGUMENTS/ESTADO.md` desde `.agents/plantillas/estado.md` y anotá el commit base (`git rev-parse HEAD`). Si el registro ya existe, seguí el flujo `retomar`.
2. **F1 Análisis** — Delegá en `analista-requisitos` (y en `investigador-apis` si hay API externa o librería dudosa). Salida: `01-analisis.md`. Si hay preguntas bloqueantes, pará y preguntá.
3. **F2 Plan** — Delegá en `arquitecto` y después en `qa-pruebas` (plan de pruebas); si hay pantallas o secciones sin artboard, `disenador` dibuja su boceto a la vez que qa. Salida: `02-plan.md` (+ bocetos en `../pos-rediseno/bocetos/<ID>/`).
   **🛑 Mostrá un resumen del plan (archivos + pruebas, 10–25 líneas) y preguntá "¿Lo apruebo así o cambiamos algo?". Esperá la respuesta.**
4. **F3 Implementación** — Por tandas (dominio → integración → pantalla, §5 F3), con un subagente nuevo en cada una y pasándole los archivos, secciones del plan e IDs exactos: `qa-pruebas` escribe las pruebas y comprueba que fallan; `dev-backend` y/o `dev-frontend` implementan hasta verde. **En cadena y en paralelo** (§3): mientras dev hace la tanda N, qa escribe la N+1 (mismo mensaje); backend y frontend a la vez cuando las rutas no se pisan. Bitácora en `03-implementacion.md`.
5. **F4 Revisión** — Elegí los revisores con la matriz (§6), lanzalos en paralelo si tu herramienta puede, consolidá en `04-revision.md`, corregí BLOQUEANTE/IMPORTANTE (máximo 2 rondas).
6. **F5 Verificación** — Delegá en `verificador`. Salida: `05-verificacion.md` con evidencia.
7. **F6 Documentación** — Delegá en `documentador`. Salida: CHANGELOG, atajos, ADR/propuestas, `06-cierre.md`.
8. **F7 Cierre** — **🛑 Presentá qué se hizo, la evidencia, los pasos [Persona] y el mensaje de commit. Preguntá "¿Tildo la tarea y hago el commit?".** Con el sí: tildá en el plan, `git add` de lo de la tarea, `git commit`, `ESTADO.md` → cerrada. Sin `git push`.

Actualizá `ESTADO.md` al terminar cada fase y antes de cada parada.
