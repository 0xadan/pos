---
description: "Muestra cuál es la próxima tarea del plan, si está bloqueada o necesita al Dueño, el avance de la etapa y si hay alguna tarea a medio hacer; ofrece arrancarla."
---
<!-- GENERADO por scripts/agentes/generar.py desde .agents/flujos/siguiente.md. No editar a mano: editá la fuente y regenerá. -->

> En Claude Code vos sos el **orquestador** (`.agents/roles/orquestador.md`). Delegá en los subagentes del plugin `pos` (analista-requisitos, arquitecto, qa-pruebas, dev-backend, dev-frontend, revisores, verificador, documentador) con la herramienta de subagentes; los revisores de F4 pueden ir en paralelo.

# Próxima tarea

1. Corré `python3 scripts/agentes/estado.py`.
2. Informá en 5–8 líneas:
   - Etapa en curso y avance (`PC-1: 4/28 tareas`).
   - Tareas con registro abierto en `docs/tareas/` (fase en que quedaron) → si hay alguna, recomendá `retomar` antes de empezar otra.
   - La primera tarea no tildada: ID, título, criterio *Acepta*.
   - Marcas: `[Persona]` (qué tiene que hacer el Dueño) y `[Bloquea: pendiente N]` (texto del pendiente de 10.6 del documento maestro y si parece resuelto).
   - Modo y nivel de autonomía (`python3 scripts/agentes/autonomia.py breve`); en modo backend una tarea `cerrada salvo [Frontend]` cuenta como hecha.
3. Preguntá: "¿Arrancamos con <ID>?". Si dice que sí, seguí el flujo `tarea` con ese ID.
