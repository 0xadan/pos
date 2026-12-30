# F0 — Contexto (orquestador)

Parte de `.agents/ORQUESTADOR.md`; los § son los de su índice.

1. Correr `python3 scripts/agentes/estado.py --tarea <ID>` para ubicar la tarea (título, descripción, *Acepta*, marcas e IDs citados) y el estado del registro. **No leer todavía** `docs/analisis-funcional.md`: ese análisis lo hace `analista-requisitos` en F1 (evita leer el documento maestro dos veces).
2. Comprobar precondiciones:
   - Todas las tareas anteriores del plan están tildadas (dependencias). Si no, avisar y preguntar.
   - Regla de oro: la etapa anterior cerró su criterio (sección 9 del documento maestro).
   - `[Bloquea: pendiente N]`: leer solo ese pendiente en 10.6. Si no está resuelto → **parada** (motivo B).
   - `[Persona]`: anotar qué parte hace el Dueño; nunca simularla.
   - `git status` limpio (si no, preguntar qué hacer con los cambios).
3. Crear `docs/tareas/<ID>/ESTADO.md` desde la plantilla (o leerlo si ya existe → ver flujo `retomar`).
