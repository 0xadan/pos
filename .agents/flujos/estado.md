---
name: estado
description: Tablero del proyecto — próxima tarea del plan y si está bloqueada, avance por etapa, tareas a medio hacer, y propuestas y decisiones que esperan al Dueño; ofrece arrancar.
argumento: "(sin argumento)"
---

# Estado del proyecto

1. `python3 scripts/agentes/estado.py --completo`.
2. Listá `docs/propuestas/` y `docs/decisiones/` con `Estado: propuesta` (sin resolver).
3. Mostrá un tablero corto:
   - Avance por etapa.
   - Tareas abiertas con su fase y próximo paso. Si hay alguna, recomendá `retomar` antes de empezar otra.
   - Próxima tarea sin tildar: ID, título, criterio *Acepta* y marcas: `[Persona]` (qué tiene que hacer el Dueño) y `[Bloquea: pendiente N]` (texto del pendiente en 10.6 del documento maestro y si parece resuelto).
   - Lo que espera al Dueño: propuestas, decisiones y `docs/tareas/PARA-EL-DUENO.md`.
4. Recomendá una sola próxima acción y preguntá: "¿Arrancamos con <ID>?". Si dice que sí, seguí el flujo `tarea` con ese ID.
