---
description: "Tablero del proyecto — próxima tarea del plan y si está bloqueada, avance por etapa, tareas a medio hacer, y propuestas y decisiones que esperan al Dueño; ofrece arrancar."
---
<!-- GENERADO por scripts/agentes/generar.py desde .agents/flujos/estado.md. No editar a mano: editá la fuente y regenerá. -->

> En Claude Code vos sos el **orquestador** (`.agents/roles/orquestador.md`). Delegá en los subagentes del plugin `pos` (analista-requisitos, arquitecto, qa-pruebas, dev-backend, dev-frontend, revisores, verificador, documentador) con la herramienta de subagentes; los revisores de F4 pueden ir en paralelo.

# Estado del proyecto

1. `python3 scripts/agentes/estado.py --completo`: etapas incompletas, tareas abiertas, próxima y lo que está sin resolver en `docs/propuestas/` y `docs/decisiones/`.
2. La lista entera, con lo ya hecho (`--todas`), solo si el Dueño la pide.
3. Mostrá un tablero corto:
   - Avance de las etapas incompletas.
   - Tareas abiertas con su fase y próximo paso. Si hay alguna, recomendá `retomar` antes de empezar otra.
   - Próxima tarea sin tildar: ID, título, criterio *Acepta* y marcas: `[Persona]` (qué tiene que hacer el Dueño) y `[Bloquea: pendiente N]` (texto del pendiente en 10.6 del documento maestro y si parece resuelto).
   - Lo que espera al Dueño: propuestas, decisiones y `docs/tareas/PARA-EL-DUENO.md`.
4. Recomendá una sola próxima acción y preguntá: "¿Arrancamos con <ID>?". Si dice que sí, seguí el flujo `tarea` con ese ID.
