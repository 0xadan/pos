---
description: "Compuerta de diseño del Dueño — dibuja en estilo Mostrador (rol disenador) las pantallas pendientes de docs/tareas/FRONTEND-PENDIENTE.md, las publica en el lienzo de Claude Design, se las muestra al Dueño y anota su aprobación o los cambios que pide. Ninguna pantalla se programa sin su diseño aprobado."
argument-hint: "(vacío = todo lo que espera; o un ID, ej. T-PC4-03; o «<ID> cambios: …»)"
---
<!-- GENERADO por scripts/agentes/generar.py desde .agents/flujos/disenar.md. No editar a mano: editá la fuente y regenerá. -->

> En Claude Code vos sos el **orquestador** (`.agents/roles/orquestador.md`). Delegá en los subagentes del plugin `pos` (analista-requisitos, arquitecto, qa-pruebas, dev-backend, dev-frontend, revisores, verificador, documentador) con la herramienta de subagentes; los revisores de F4 pueden ir en paralelo.

# Diseño de pantallas $ARGUMENTS

Regla (`.agents/ORQUESTADOR.md` §12.3): **primero el diseño, después el código.** Caja, cobro, ofertas y cierre los aprueba **solo el Dueño**. Las demás pantallas las puede aprobar también el Dueño delegado desde el nivel 3 (decisión del Dueño, 2026-12-15). El estado vive en la fila `Diseño` del `ESTADO.md` de la tarea: `sin diseño` → `para aprobar` → `aprobado (Dueño, <fecha>)` o `aprobado (Dueño delegado, <fecha>)`, o `cambios pedidos: …`.

## A. Dibujar (lo hace un carril en `modo: diseno`, o esta sesión si el Dueño lo pide para una pantalla)
1. Leé la entrada de la tarea en `docs/tareas/FRONTEND-PENDIENTE.md` y el «Contrato de la API» de su `02-plan.md`. Si la fila `Diseño` dice `cambios pedidos`, leé esos cambios: se corrige el boceto que ya existe, no se empieza de cero.
2. Delegá en `disenador` (trabajo B, modelo `fable`): un artboard por **cada estado** que lista la entrada (con datos, vacío, cargando, error, sin red, PIN, confirmación), en 1366×768, y la pantalla principal también en 1920×1080. En `../pos-rediseno/bocetos/<ID>/project/<Nombre>.dc.html`, con la guía `docs/diseno/GUIA-MOSTRADOR.md` y el artboard más parecido del lienzo. Datos de ejemplo creíbles de un almacén, importes con el formato `$1.250,50`, textos en rioplatense.
3. Renderizá: `make lienzo LIENZO=../pos-rediseno/bocetos/<ID> PANTALLAS="…"`. Mirá cada PNG al lado del artboard en que se basó: si se distingue del estilo del lienzo, vuelve al `disenador`. Máximo 2 vueltas.
4. Escribí `docs/tareas/<ID>/diseno.md` (≤ 40 líneas): lista de artboards con su estado y su PNG, artboard base de cada uno, patrones de la guía usados, **decisiones que tomó el diseñador** (lo que la entrada no definía) y preguntas para el Dueño.
5. `ESTADO.md` → fila `Diseño`: `para aprobar (<n> artboards, ../pos-rediseno/bocetos/<ID>/)`.
6. En un carril: rama `diseno/<ID>`, commit `<ID>: diseño de la pantalla para aprobar` e integrar con `scripts/agentes/carril.sh integrar diseno/<ID> "Merge <ID>: diseño para aprobar"`. **No se toca `frontend/`** (lo frena un hook). Si ningún artboard es de caja, cobro, ofertas ni cierre y el nivel es 3 o 4, antes de integrar pedile el veredicto al Dueño delegado (flujo `autonomo`, sección 4, «Diseño»): con `APROBADO`, fila `Diseño` → `aprobado (Dueño delegado, <fecha>)` y los artboards quedan igual listados para que el Dueño los vea.

## B. Mostrar y aprobar (sesión con el Dueño)
1. Listá primero lo que aprobó el Dueño delegado desde la última vez (puede reabrirlo) y después lo que espera: tareas con `Diseño | para aprobar` (`grep -l "| Diseño | para aprobar" docs/tareas/*/ESTADO.md`).
2. Publicá los artboards en el lienzo de Claude Design del Dueño (artefacto «Mostrador»; pedile el enlace si no lo tenés): una sección por tarea, con el título de la pantalla y un artboard por estado. Si no hay herramienta para publicar, mostrá los PNG con su ruta completa.
3. Por cada pantalla mostrá: los PNG (leelos y mostralos), qué puede hacer el Dueño ahí en 3 líneas, las decisiones del diseñador y sus preguntas. Preguntá una vez por pantalla: **aprobar**, **cambios** (cuáles) o **después**.
4. Anotá la respuesta en `ESTADO.md` de la tarea y hacé el commit en `main`:
   - Aprobada: `Diseño | aprobado (Dueño, <fecha>)`. Commit `Docs: diseño de <ID> aprobado por el Dueño`. Copiá los `.dc.html` aprobados a `../pos-rediseno/lienzo/project/` para que valgan como artboards del lienzo.
   - Cambios: `Diseño | cambios pedidos: <lista corta>` y el detalle en `diseno.md` → «Cambios pedidos por el Dueño». Si es algo chico y el Dueño está presente, hacé la parte A ahora y volvé a mostrar; si no, queda para la próxima corrida en `modo: diseno`.
   - Un cambio que toca el comportamiento, un texto o una regla del documento maestro no es de diseño: va como propuesta (flujo `proponer-cambio`).
5. Al terminar: cuántas quedaron aprobadas, con cambios y sin ver. Con todas aprobadas, ofrecé pasar a programar: `python3 scripts/agentes/autonomia.py poner modo frontend` y `make autonomo`.
