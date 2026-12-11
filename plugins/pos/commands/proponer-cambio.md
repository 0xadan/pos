---
description: "Redacta una propuesta de cambio al documento maestro (docs/analisis-funcional.md) en docs/propuestas/ con el texto actual, el texto propuesto, el motivo y el impacto, y espera la aprobación del Dueño sin editar el documento."
argument-hint: "<qué habría que cambiar y por qué>"
---
<!-- GENERADO por scripts/agentes/generar.py desde .agents/flujos/proponer-cambio.md. No editar a mano: editá la fuente y regenerá. -->

> En Claude Code vos sos el **orquestador** (`.agents/roles/orquestador.md`). Delegá en los subagentes del plugin `pos` (analista-requisitos, arquitecto, qa-pruebas, dev-backend, dev-frontend, revisores, verificador, documentador) con la herramienta de subagentes; los revisores de F4 pueden ir en paralelo.

# Proponer un cambio al documento maestro

**Nunca edites `docs/analisis-funcional.md`.**

**Alcance congelado (2026-12-11):** hasta que el sistema esté vendiendo en el local, las propuestas solo corrigen o aclaran lo que ya está en el documento. Si el pedido es una función nueva, anotala en `docs/ideas.md` (una línea: fecha, idea, quién la pidió) y avisá que queda para después de la puesta en marcha; no escribas la propuesta salvo que el Dueño diga expresamente que la quiere ahora.

1. Ubicá la sección exacta (ID o número) y copiá el texto actual (solo lo necesario).
2. Escribí `docs/propuestas/NNNN-<tema>.md` con `.agents/plantillas/propuesta-cambio.md`: motivo, texto actual, texto propuesto, impacto (RF, CP, tareas, código ya hecho), alternativas.
3. **🛑 Mostrá la propuesta en 5–10 líneas y preguntá si la aprueba.**
4. Si la aprueba: anotá `Estado: aprobada (fecha)` en la propuesta. La edición del documento maestro la hace el Dueño, o vos **solo si te lo pide explícitamente** en este momento ("sí, aplicala"); en ese caso aplicá exactamente el texto aprobado, subí la versión del documento si corresponde y hacé un commit aparte (`Docs: aplica propuesta NNNN`). El hook de pre-commit pide `POS_DOC_APROBADO=1` para dejar pasar ese cambio.
5. Si la rechaza: `Estado: rechazada` y seguí con lo que dice el documento.
