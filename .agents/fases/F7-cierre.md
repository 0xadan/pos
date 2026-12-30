# F7 — Cierre

Parte de `.agents/ORQUESTADOR.md`; los § son los de su índice.

**🛑 PARADA 2 — Cierre.** Presentar al Dueño:
- Qué se hizo (3–6 líneas) y qué quedó fuera.
- Evidencia: pruebas y comandos en verde (números).
- Pasos `[Persona]` pendientes y cómo probar a mano el criterio *Acepta*.
- Mensaje de commit propuesto: `T-PC1-05: catálogo y proveedores por API`.
- "¿Tildo la tarea y hago el commit?"

Con el "sí":
1. Tildar la tarea en `docs/PLAN_IMPLEMENTACION.md` (`- [ ]` → `- [x]`). Si queda un paso `[Persona]` pendiente, no se tilda: se anota en `ESTADO.md` como `cerrada salvo [Persona]`.
2. `git add` de los archivos de la tarea (nunca `git add -A` a ciegas: revisar `git status`).
3. `git commit` con el mensaje aprobado (en español, imperativo, con el ID).
4. `ESTADO.md` → `fase: cerrada`.
5. **Nunca `git push`** salvo que el Dueño lo pida.
