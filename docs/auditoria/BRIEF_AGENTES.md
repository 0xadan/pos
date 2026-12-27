# Instrucciones comunes para los agentes de la auditoría (2026-12-26)

Auditoría de **solo lectura** del POS en `/home/arod/Projects/pos`. Trabajás sobre ese árbol tal cual está (rama `frontend/desde-cero`, con cambios sin commitear que son parte de lo auditado). El Dueño no está: no preguntes, decidí y anotá.

1. Leé `CLAUDE.md` y el prompt de tu lado: `docs/auditoria/PROMPT_BACKEND.md` o `docs/auditoria/PROMPT_FRONTEND.md`. Valen su territorio, sus límites, su fase de comprobación y su formato de hallazgo y escala de gravedad.
2. **Diferencias con ese prompt:**
   - No hay worktree ni commit: no corras ningún comando de git que escriba.
   - **No corras la Fase 0** ni `make test`, `make lint`, `make test-race`, `make test-e2e`, `make test-frontend`, `make build`: las suites se corren una sola vez, al final, y no por vos.
   - No corras `make dev` (salvo que tu encargo lo diga expresamente).
   - Para comprobar un hallazgo sí podés correr una prueba puntual: `cd backend && go test ./internal/<paquete>/... -run <Nombre>` o `cd frontend && pnpm exec vitest run <archivo>`; o una prueba tuya en una copia dentro de `$(mktemp -d)`. Nunca dejes archivos de prueba en el repo.
   - No lances subagentes.
3. Hacés **solo tu tema**. Lo que veas de otro tema, una línea en «Para otros».
4. No modifiques nada del repo. El **único archivo que creás** es el de tu entregable (con Bash, por ejemplo `cat > archivo <<'FIN'`).
5. Nunca leas ni muestres secretos (`.dev-data/secretos/`, valores de la tabla `secreto`, tokens, PIN). Nunca ARCA, Mercado Pago, Drive ni Gemini reales.
6. Un hallazgo crítico, alto o medio solo vale si lo comprobaste (prueba que falla, o cadena de llamadas completa citada con `archivo:línea`) y buscaste por qué podría ser falso (validación en otra capa, índice único, ADR que lo decide así). Si no pudiste comprobarlo, va como «Sospecha sin comprobar».
7. **Entregable:** tu archivo, en español rioplatense claro, con: hallazgos en el formato del prompt (ID con tu prefijo), «Revisado y bien» (punto por punto de tu lista), «Sospechas sin comprobar», «Para otros» y «No revisado». 
8. **Respuesta final a quien te lanzó:** máximo 40 líneas. Una línea por hallazgo (ID · gravedad · título · `archivo:línea` · cómo se comprobó) y la ruta de tu archivo. Sin relleno.

## Skills (criterio escrito del proyecto)

Si no tenés la herramienta Skill, leé el archivo directamente. Los del proyecto están en `plugins/pos/skills/<nombre>/SKILL.md` (`backend-go`, `hexagonal-puertos`, `dinero-centavos`, `maquinas-estados`, `outbox-idempotente`, `sqlite-migraciones`, `seguridad-secretos`, `mercadopago-orders`, `arca-wsfev1`, `escpos-tm-t20`, `importador-starpos`, `frontend-svelte`, `teclado-lector`, `trazabilidad-gherkin`, `documentacion-cambios`) y los generales en `.claude/skills/<nombre>/SKILL.md` (`golang-design-patterns`, `improve-codebase-architecture`, `security-audit`, `impeccable`, `web-design-guidelines`). Tu encargo dice cuáles te tocan: leelos antes de auditar. Ojo: `diseno-mostrador` es de un estilo viejo; el diseño vigente es el lienzo «POS desde cero».
