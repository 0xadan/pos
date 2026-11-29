---
name: pos-decision
description: "Registra una decisión técnica como ADR numerado en docs/decisiones/ (contexto, opciones, decisión, consecuencias) y actualiza CLAUDE.md si la decisión lo cambia. Se invoca a pedido: /pos-decision (Antigravity), $pos-decision (Codex)."
---
<!-- GENERADO por scripts/agentes/generar.py desde .agents/flujos/decision.md. No editar a mano: editá la fuente y regenerá. -->

> **Argumento:** <tema de la decisión, ej. 'formato de fechas en SQLite'>. Es lo que el usuario escribió al invocar esta skill; donde dice `<argumento>`, usá ese valor. Si falta y hace falta, preguntalo (o usá `pos-siguiente`).

# Decisión: <argumento>

1. Listá `docs/decisiones/` y tomá el próximo número (`0001-interfaz-pc.md` ya está reservado por T-PC1-08).
2. Si hace falta, delegá en `investigador-apis` para las opciones vigentes.
3. Redactá con `.agents/plantillas/adr.md`: contexto (con IDs del documento), 2–4 opciones con pros/contras, decisión recomendada, consecuencias, cómo se revierte.
4. **🛑 Mostrá la recomendación y preguntá si la aprueba.** Una decisión no aprobada queda con `Estado: propuesta`.
5. Si la decisión cambia algo de `CLAUDE.md` (stack, versiones, comandos, rutas), actualizalo y corré `python3 scripts/agentes/generar.py` para sincronizar `AGENTS.md` y los adaptadores.
6. Entrada en `CHANGELOG.md` si es visible.
