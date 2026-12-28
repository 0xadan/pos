---
description: "Registra una decisión técnica como ADR numerado en docs/decisiones/ (contexto, opciones, decisión, consecuencias) y actualiza CLAUDE.md si la decisión lo cambia."
argument-hint: "<tema de la decisión, ej. 'formato de fechas en SQLite'>"
---
<!-- GENERADO por scripts/agentes/generar.py desde .agents/flujos/decision.md. No editar a mano: editá la fuente y regenerá. -->

> En Claude Code vos sos el **orquestador** (`.agents/roles/orquestador.md`). Delegá en los subagentes del plugin `pos` (analista-requisitos, arquitecto, qa-pruebas, dev-backend, dev-frontend, revisores, verificador, documentador) con la herramienta de subagentes; los revisores de F4 pueden ir en paralelo.

# Decisión: $ARGUMENTS

1. Listá `docs/decisiones/` y tomá el próximo número.
2. Si hace falta, delegá en `investigador-apis` para las opciones vigentes.
3. Redactá con `.agents/plantillas/adr.md`: contexto (con IDs del documento), 2–4 opciones con pros/contras, decisión recomendada, consecuencias, cómo se revierte.
4. **🛑 Mostrá la recomendación y preguntá si la aprueba.** Una decisión no aprobada queda con `Estado: propuesta`.
5. Si la decisión cambia una regla (stack, versiones, comandos, rutas), actualizá el archivo de su tema en `.claude/rules/` (y `CLAUDE.md` solo si cambia su línea), con el enlace al ADR: el detalle queda en el ADR.
6. Entrada en `CHANGELOG.md` si es visible.
