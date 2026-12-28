---
description: "Dibuja en el lienzo «POS desde cero» (rol disenador) una pantalla o un estado que todavía no tiene lámina, se lo muestra al Dueño y anota su aprobación o los cambios que pide. Ninguna pantalla nueva se programa sin su lámina aprobada."
argument-hint: "<pantalla o ID de tarea; o «<pantalla> cambios: …»>"
---
<!-- GENERADO por scripts/agentes/generar.py desde .agents/flujos/disenar.md. No editar a mano: editá la fuente y regenerá. -->

> En Claude Code vos sos el **orquestador** (`.agents/roles/orquestador.md`). Delegá en los subagentes del plugin `pos` (analista-requisitos, arquitecto, qa-pruebas, dev-backend, dev-frontend, revisores, verificador, documentador) con la herramienta de subagentes; los revisores de F4 pueden ir en paralelo.

# Diseñar $ARGUMENTS

Regla (`.agents/ORQUESTADOR.md` §11): **primero el diseño, después el código.** Caja, cobro, ofertas y cierre los aprueba solo el Dueño.

## A. Dibujar
1. Buscá si la pantalla ya tiene lámina: `../pos-rediseno/desde-cero/RF-PANTALLA.md` y `project/`. Si la tiene, no se dibuja otra: se programa esa.
2. Delegá en `disenador`: una lámina por **cada estado** que haga falta (con datos, vacío, cargando, error, sin red, PIN, confirmación), con las piezas de `SISTEMA.md` y la skill `diseno-pantallas`. Datos de ejemplo creíbles de un almacén, importes con el formato `$1.250,50`, textos en rioplatense.
3. Mirá cada PNG al lado de una lámina parecida ya aprobada: si se distingue del estilo del lienzo, vuelve al `disenador`. Máximo 2 vueltas.
4. Si es de una tarea, escribí `docs/tareas/<ID>/diseno.md` (≤ 40 líneas): láminas con su estado, en cuál se basó cada una, decisiones que tomó el diseñador y preguntas para el Dueño.

## B. Mostrar y aprobar
1. Mostrá los PNG (leelos y dá su ruta completa), qué se puede hacer ahí en 3 líneas, las decisiones del diseñador y sus preguntas. Si el Dueño quiere verlo en Claude Design, publicá la lámina en el lienzo «POS desde cero».
2. Preguntá una vez por pantalla: **aprobar**, **cambios** (cuáles) o **después**.
3. Aprobada: sumá la fila a `RF-PANTALLA.md` y anotá `Diseño | aprobado (Dueño, <fecha>)` en el `ESTADO.md` de la tarea. Con cambios: corregí la lámina que ya existe, sin empezar de cero, y volvé a mostrar.
4. Un cambio que toca el comportamiento o una regla del documento maestro no es de diseño: va como propuesta (flujo `proponer-cambio`).
