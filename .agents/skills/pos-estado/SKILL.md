---
name: pos-estado
description: "Tablero del proyecto — avance por etapa, tareas abiertas en docs/tareas con su fase, pendientes del documento maestro que bloquean tareas próximas, propuestas y decisiones sin resolver. Se invoca a pedido: /pos-estado (Antigravity)."
---
<!-- GENERADO por scripts/agentes/generar.py desde .agents/flujos/estado.md. No editar a mano: editá la fuente y regenerá. -->

> **Argumento:** (sin argumento). Es lo que el usuario escribió al invocar esta skill; donde dice `<argumento>`, usá ese valor. Si falta y hace falta, preguntalo (o usá `pos-siguiente`).

# Estado del proyecto

1. `python3 scripts/agentes/estado.py --completo`, `python3 scripts/agentes/autonomia.py ver` y `scripts/agentes/carril.sh estado` (corrida autónoma, si hay).
2. Listá `docs/propuestas/` y `docs/decisiones/` con `Estado: propuesta` (sin resolver).
3. Mostrá un tablero corto:
   - Avance por etapa.
   - Tareas abiertas y su fase / próximo paso.
   - Próximas 3 tareas con sus marcas `[Persona]` y `[Bloquea]`.
   - Pendientes del 10.6 del documento maestro que bloquean algo cercano.
   - Propuestas y decisiones esperando al Dueño (`docs/tareas/PARA-EL-DUENO.md` y «Para el Dueño» de la corrida).
   - Pantallas pendientes: cuántas entradas tiene `docs/tareas/FRONTEND-PENDIENTE.md`.
4. Recomendá una sola próxima acción.
