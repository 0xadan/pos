# F6 — Documentación (documentador)

Parte de `.agents/ORQUESTADOR.md`; los § son los de su índice. Si delegás: `delegar.md` (§3).

- Entrada en `CHANGELOG.md` (sección "Sin publicar") con el ID de la tarea.
- Ayuda `H` / `config/atajos.json` si la tarea agrega teclas (las de etapas posteriores, deshabilitadas).
- ADR en `docs/decisiones/NNNN-*.md` si hubo una decisión técnica. Si la decisión cambia una regla, actualizar el archivo de su tema en `.claude/rules/` (y `CLAUDE.md` solo si cambia su línea), con el enlace al ADR.
- **Skills al día:** si hubo ADR o propuesta aplicada, buscar en `.agents/skills/` y `.agents/roles/` lo que la contradiga (`grep` por los términos que cambiaron) y corregirlo en el mismo cierre. Una skill vieja hace que la próxima tarea arranque mal.
- Propuestas al documento maestro en `docs/propuestas/` (nunca editarlo).
- `06-cierre.md` con el mensaje de commit propuesto.
