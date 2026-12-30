<!-- GENERADO por scripts/agentes/generar.py desde CLAUDE.md y .agents/. No editar a mano: editá las fuentes y regenerá. -->
# AGENTS.md — POS a medida

Instrucciones para **cualquier agente de código** (Cursor, Copilot, OpenCode…). Claude Code lee `CLAUDE.md` y el plugin `pos`. **Antes de tocar nada, leé `CLAUDE.md` (las reglas del proyecto), `docs/sistema/README.md` (cómo está hecho) y el archivo de `.claude/rules/` del tema que vas a tocar: valen para cualquier agente.** Claude Code carga esas reglas solo; con otra herramienta hay que leerlas a mano. Acá no se copian, para que haya una sola versión.

## Cómo se trabaja en este repositorio

1. **Una tarea del plan por sesión**, siguiendo `.agents/ORQUESTADOR.md` y, en cada fase, su archivo de `.agents/fases/` (contexto → análisis → plan 🛑 → pruebas primero → implementación → revisión → verificación → documentación → cierre 🛑).
2. **Flujos** (`.agents/flujos/<nombre>.md`; en Claude Code, `/pos:<nombre>`): `tarea`, `estado`, `retomar`, `corregir`, `auditar`, `migracion`, `disenar`, `decision`, `proponer-cambio`, `persona`, `cierre-etapa`.
3. **Roles** (`.agents/roles/<rol>.md`; delegar en subagentes si hay, si no modo secuencial `▶ Rol: <rol>`):
   - Editan (de a uno): `dev-backend`, `dev-frontend`, `disenador`, `documentador`, `orquestador`, `qa-pruebas`.
   - Solo lectura: `analista-requisitos`, `arquitecto`, `auditor-etapa`, `cajero-simulado`, `investigador-apis`, `revisor-alcance`, `revisor-caja`, `revisor-datos`, `revisor-dinero`, `revisor-fiscal`, `revisor-pagos`, `revisor-pruebas`, `revisor-rendimiento`, `revisor-seguridad`, `verificador`.
4. **Skills de dominio** (`.agents/skills/<skill>/SKILL.md`; leer solo las que apliquen a la tarea): `arca-wsfev1`, `backend-go`, `dinero-centavos`, `diseno-pantallas`, `documentacion-cambios`, `escpos-tm-t20`, `frontend-svelte`, `hexagonal-puertos`, `importador-starpos`, `maquinas-estados`, `mercadopago-orders`, `outbox-idempotente`, `seguridad-secretos`, `sqlite-migraciones`, `teclado-lector`, `trazabilidad-gherkin`.
5. **Registro** en `docs/tareas/<ID>/` (`ESTADO.md` es el traspaso entre agentes y herramientas).
6. **Scripts**: `python3 scripts/agentes/guardarrailes.py --base <commit-base>`, `trazabilidad.py --tarea <ID>`, `estado.py`, `suite.py <comando>` (corre una suite y muestra solo resumen y fallas).
7. **Nunca**: editar `docs/analisis-funcional.md` (proponer en `docs/propuestas/`), ampliar alcance, saltear paradas, `git push` sin pedido, secretos en repo/logs.
