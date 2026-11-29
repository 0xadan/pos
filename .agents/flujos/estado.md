---
name: estado
description: Tablero del proyecto — avance por etapa, tareas abiertas en docs/tareas con su fase, pendientes del documento maestro que bloquean tareas próximas, propuestas y decisiones sin resolver.
argumento: "(sin argumento)"
---

# Estado del proyecto

1. `python3 scripts/agentes/estado.py --completo`.
2. Listá `docs/propuestas/` y `docs/decisiones/` con `Estado: propuesta` (sin resolver).
3. Mostrá un tablero corto:
   - Avance por etapa.
   - Tareas abiertas y su fase / próximo paso.
   - Próximas 3 tareas con sus marcas `[Persona]` y `[Bloquea]`.
   - Pendientes del 10.6 del documento maestro que bloquean algo cercano.
   - Propuestas y decisiones esperando al Dueño.
4. Recomendá una sola próxima acción.
