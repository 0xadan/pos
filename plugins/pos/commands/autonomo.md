---
description: "Trabaja las tareas del plan en serie sin el Dueño presente (pensado para /loop) — un Dueño delegado con Fable aprueba plan y cierre, cada tarea se mergea a main local y el loop se detiene en el límite o ante algo que solo el Dueño puede resolver."
argument-hint: "<ID de la última tarea a hacer, ej. T-PC3-05; vacío = la que diga docs/tareas/AUTONOMO.md>"
---
<!-- GENERADO por scripts/agentes/generar.py desde .agents/flujos/autonomo.md. No editar a mano: editá la fuente y regenerá. -->

> En Claude Code vos sos el **orquestador** (`.agents/roles/orquestador.md`). Delegá en los subagentes del plugin `pos` (analista-requisitos, arquitecto, qa-pruebas, dev-backend, dev-frontend, revisores, verificador, documentador) con la herramienta de subagentes; los revisores de F4 pueden ir en paralelo.

# Modo autónomo — una tarea por iteración

Autorización del Dueño (2026-12-11): trabajar sin él "hasta donde diga", con un **Dueño delegado** (subagente con el modelo `fable`) que reemplaza sus respuestas en las paradas 1 y 2, y merge a `main` local después de cada cierre aprobado. Todo lo demás de `.agents/ORQUESTADOR.md` sigue igual: pruebas primero, revisores, `make test`/`lint`/`test-e2e` en verde, máximo 2 rondas de revisión, sin `git push`, sin editar el documento maestro.

**Nunca uses AskUserQuestion ni esperes una respuesta en el chat.** El Dueño no está.

## 0. Control (cada iteración)
1. Leé `docs/tareas/AUTONOMO.md`. Si `Estado` dice `PARAR` → paso 6 (terminar).
2. Límite = `Límite` de ese archivo si no está vacío; si no, `$ARGUMENTS`. Sin ninguno de los dos → terminá avisando que falta el límite.

## 1. Elegir la tarea
1. `python3 scripts/agentes/estado.py`.
2. Si hay un registro abierto en `docs/tareas/<ID>/ESTADO.md` (fase distinta de `cerrada`), retomalo (flujo `retomar`).
3. Si no, la primera tarea no tildada del plan. Si está después del límite en el orden del plan → paso 6.
4. Dependencias: una tarea anterior `cerrada salvo [Persona]` cuenta como hecha, **salvo** que la tarea nueva necesite el resultado de ese paso (por ejemplo una medición o un criterio de etapa). Si hay duda, preguntale al Dueño delegado.

## 2. Preparar el árbol
- Debés estar en `main` con `git status` limpio, o en `tarea/<ID>` de la tarea que retomás.
- Si hay cambios sin commitear que no son de la tarea en curso → **parar** (motivo F).
- Tarea nueva: `git switch -c tarea/<ID>` desde `main`.

## 3. Trabajar la tarea
Seguí el flujo `tarea` (`.agents/ORQUESTADOR.md`, F0 a F7) en **modo A**, con estos reemplazos:

- **Contexto liviano:** delegá todo el trabajo pesado en subagentes (analista, arquitecto, qa, dev, revisores, verificador, documentador). En tu propio contexto quedan solo resúmenes cortos y `ESTADO.md`.
- **Parada 1 (plan) y Parada 2 (cierre)** → consultá al Dueño delegado (sección 4). Anotá en `ESTADO.md` el veredicto y que lo dio el Dueño delegado.
  - `APROBADO` → seguí.
  - `CAMBIOS` → aplicalos (nuevo arquitecto o vuelta a F3) y volvé a consultar. Máximo 2 vueltas por parada; a la tercera → `PARAR`.
  - `PARAR` → paso 5.
- **Motivo A (falta información en el maestro):** pedile al Dueño delegado que elija. Él toma la opción más conservadora y compatible con el maestro, sin ampliar el alcance. Anotala en `ESTADO.md` → "Decisiones tomadas en la tarea" con la marca `(Dueño delegado)` y en `AUTONOMO.md` → "Para revisar". Si la única salida es cambiar el maestro → motivo G.
- **Riesgo alto** (definición en `.agents/ORQUESTADOR.md` §6: dinero, cobros, fiscal, estados, outbox, migraciones, cripto). No se frena, pero se mira dos veces:
  - En la Parada 1, además del Dueño delegado, lanzá un segundo subagente `general-purpose` con `model: "fable"` como **abogado del diablo**: lee solo `01-analisis.md`, `02-plan.md` y las secciones del maestro citadas, y tiene que buscar la forma en que ese plan pierde dinero, duplica un cobro o una factura, o rompe una regla de `CLAUDE.md`. Si encuentra una concreta (con el ID de la regla), cuenta como `CAMBIOS`.
  - En F4 participa siempre `revisor-pruebas`.
  - Al cerrar, anotá la tarea en `AUTONOMO.md` → "Para revisar" con la marca `riesgo alto` y, en una línea, qué decidió el Dueño delegado.
- **Fin de etapa:** cuando la tarea cerrada es la última de su etapa, la iteración siguiente corre el flujo `cierre-etapa` (con el Dueño delegado en lugar del Dueño) antes de empezar la etapa nueva. Los hallazgos `BLOQUEANTE` e `IMPORTANTE` de la auditoría se corrigen con el flujo `corregir`, una corrección por iteración, con commits `T-<etapa>-NN` de la tarea que originó el problema.
- **Ideas nuevas:** no se proponen requisitos nuevos (alcance congelado, `.agents/ORQUESTADOR.md` §8): se anotan en `docs/ideas.md`.
- **Motivos B, D, E, F y G** (sección 8 del orquestador) → paso 5. Para G, antes escribí la propuesta en `docs/propuestas/` (flujo `proponer-cambio`).
- **Pasos `[Persona]`:** hacé todo lo automatizable, cerrá como `cerrada salvo [Persona]` (sin tildar) y anotá en `AUTONOMO.md` → "Para el Dueño" qué tiene que hacer y cómo (flujo `persona`).
- **Cierre (F7), con `APROBADO`:**
  1. Tildá la tarea en el plan (salvo `[Persona]` pendiente), `git add` de lo de la tarea y `git commit` en `tarea/<ID>` con el mensaje de `06-cierre.md`.
  2. `git switch main && git merge --no-ff tarea/<ID> -m "Merge <ID>: <título corto>"` y `git branch -d tarea/<ID>`.
  3. Si el merge tiene conflictos → `git merge --abort` y paso 5.
  4. Fila en la bitácora de `AUTONOMO.md`: fecha, tarea, resultado, commit, pruebas (números) y decisiones del Dueño delegado.
- Al terminar la tarea → paso 7 (siguiente iteración). Si alcanzaste el límite → paso 6.

## 4. Dueño delegado
Lanzá un subagente `general-purpose` con `model: "fable"` y un prompt nuevo (sin tu razonamiento) que diga:

> Sos el **Dueño delegado** del POS (lee `CLAUDE.md`). El Dueño real duerme y te autorizó a aprobar en su lugar. Solo leés; no editás nada. Tarea `<ID>`, registro en `docs/tareas/<ID>/`. Te toca: `<plan | cierre | elegir entre opciones>`.
> - **Plan:** leé la entrada de la tarea en `docs/PLAN_IMPLEMENTACION.md`, `01-analisis.md`, `02-plan.md` y las secciones del maestro (`docs/analisis-funcional.md`) que citan. Aprobá solo si hace exactamente lo que pide la tarea (ni más ni menos), cada escenario `@<etapa>` y CP en alcance tiene prueba, respeta las reglas de `CLAUDE.md` (centavos, idempotencia, outbox, secretos, auditoría, offline, interfaz gráfica, ADR 0028) y no inventa requisitos.
> - **Cierre:** leé `03`–`06`, `git diff --stat <commit-base>` y lo que haga falta del diff. Aprobá solo si `05-verificacion.md` muestra `make test`, `make lint` (y `make test-e2e` si toca la caja) en verde con números, sin bloqueantes ni importantes abiertos en `04-revision.md`, con `CHANGELOG` actualizado y sin el maestro tocado. Comprobá por tu cuenta al menos una afirmación de la evidencia.
> - **Elegir:** elegí la opción más conservadora y compatible con el maestro; si ninguna lo es sin cambiar el maestro, `PARAR`.
> Respondé en ≤ 20 líneas: `VEREDICTO: APROBADO | CAMBIOS | PARAR`, el motivo con los IDs y la regla que citás y, si es `CAMBIOS`, la lista concreta. Ante una duda real de negocio que el Dueño vería, `PARAR`: es mejor frenar que inventar.

## 5. Parar sin el Dueño
1. `ESTADO.md` de la tarea: fase, motivo y la pregunta exacta, con opciones.
2. `AUTONOMO.md`: fila en la bitácora y la pregunta en "Para el Dueño".
3. Dejá el trabajo commiteado en `tarea/<ID>` con un commit `<ID>: avance parcial (F<n>)` si hay cambios. No lo mergees.
4. Paso 6.

## 6. Terminar el loop
Escribí en `AUTONOMO.md` → "Resumen" (tareas cerradas, paradas, qué revisar a la mañana) y llamá a `ScheduleWakeup` con `stop: true`. Mostrá ese resumen en el chat.

## 7. Siguiente iteración
`ScheduleWakeup` con `delaySeconds: 60`, `noop: false` y el mismo prompt del `/loop`.
